package main

// validate.go — validation for the Apps-section build system.
// Port of lib_validate.py: data-schema checks, rendered-HTML checks, and
// whole-document checks. All functions return violation strings; empty = OK.

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	tableIDRe      = regexp.MustCompile(`^[a-z0-9-]+$`)
	flatpakIDRe    = regexp.MustCompile(`^[a-z][a-z0-9_]*(\.[A-Za-z0-9_-]+)+$`)
	urlRe          = regexp.MustCompile(`^https?://`)
	tagClassRe     *regexp.Regexp
	iconClassRe    *regexp.Regexp
	checkedStampRe *regexp.Regexp
)

func init() {
	colors := strings.Join(palette, "|")
	tagClassRe = regexp.MustCompile(`^(bg hollow|color) (` + colors + `)$`)
	iconClassRe = regexp.MustCompile(`^bx[fl]? bx-[a-z0-9-]+( color (` + colors + `))?$`)
	checkedStampRe = regexp.MustCompile(`^\d{4}-\d{2}$`)
}

var customTags = []string{
	"box-table", "box-meta", "items", "item", "item-meta", "name",
	"detail", "tags", "tag", "box-notes", "notes", "notices",
	"notice", "heading", "content", "pre-x", "summary",
	"bar-wrapper", "bar", "per", "pre-status", "video", "details",
}

// violations collects "where: message" strings.
type violations struct{ list []string }

func (v *violations) add(where, format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	if where != "" {
		msg = where + ": " + msg
	}
	v.list = append(v.list, msg)
}

// ---------- data validation ----------

func checkColor(v *violations, where, field, value string) {
	if value == "" {
		return
	}
	for _, c := range palette {
		if value == c {
			return
		}
	}
	v.add(where, "%s %q not in palette %v", field, value, palette)
}

func validateTag(tag Tag, where string, v *violations) {
	if tag.Text == "" {
		v.add(where, "tag missing text")
	}
	if tag.Class != "" && !tagClassRe.MatchString(tag.Class) {
		v.add(where, "tag class %q not a known chip class", tag.Class)
	}
	if tag.Icon != "" && !iconClassRe.MatchString(tag.Icon) {
		v.add(where, "tag icon class %q malformed", tag.Icon)
	}
	if tag.Href != "" && !urlRe.MatchString(tag.Href) {
		v.add(where, "tag href %q not http(s)", tag.Href)
	}
}

func validateBlock(item Block, where string, v *violations, root string, checkFiles bool) {
	switch item.Type {
	case "heading":
		h := item.Heading
		if h.Text == "" {
			v.add(where, "heading missing text")
		}
		checkColor(v, where, "heading color", h.Color)
	case "divider":
	case "notice":
		nb := item.Notice
		if nb.Style != "info" && nb.Style != "warn" {
			v.add(where, "notice style %q not info|warn", nb.Style)
		}
		if nb.HeadingHTML == "" {
			v.add(where, "notice missing heading_html")
		}
		if nb.ContentHTML == "" {
			v.add(where, "notice missing content_html")
		}
	case "details":
		d := item.Details
		if d.Summary == "" {
			v.add(where, "details missing summary")
		}
		if len(d.Items) == 0 {
			v.add(where, "details has no items")
		}
		for _, sub := range d.Items {
			validateBlock(sub, where+" > details", v, root, checkFiles)
		}
	case "raw":
		if item.Raw.HTML == "" {
			v.add(where, "raw block missing html")
		}
	case "bar":
		b := item.Bar
		if b.Label == "" {
			v.add(where, "bar missing label")
		}
		if b.Icon == "" || !iconClassRe.MatchString(b.Icon) {
			v.add(where, "bar icon class %q malformed", b.Icon)
		}
		checkColor(v, where, "bar color", b.Color)
		if b.Percent < 0 || b.Percent > 100 {
			v.add(where, "bar percent %d out of range", b.Percent)
		}
	case "status":
		s := item.Status
		if s.Name == "" {
			v.add(where, "status missing name")
		}
		if s.Detail == "" {
			v.add(where, "status missing detail")
		}
		if s.Icon != "" {
			if !iconClassRe.MatchString(s.Icon) {
				v.add(where, "status icon class %q malformed", s.Icon)
			}
		} else if _, ok := statusIcons[s.Status]; !ok {
			v.add(where, "status %q has no icon and unknown status enum %q", s.Name, s.Status)
		}
		checkColor(v, where, "status name_color", s.NameColor)
		for _, src := range s.Sources {
			if src.Text == "" || src.Href == "" {
				v.add(where, "status %q source chip needs text and href", s.Name)
			}
		}
		if s.Checked != "" && !checkedStampRe.MatchString(s.Checked) {
			v.add(where, "status checked stamp %q malformed (want YYYY-MM)", s.Checked)
		}
	case "app":
		validateApp(item.App, where, v, root, checkFiles)
	default:
		v.add(where, "unknown item type %q", item.Type)
	}
}

func validateApp(item *AppItem, where string, v *violations, root string, checkFiles bool) {
	if item.Name == "" {
		v.add(where, "app missing name")
	}
	where = fmt.Sprintf("%s (%s)", where, orQ(item.Name))
	checkColor(v, where, "name_color", item.NameColor)
	if item.Detail == "" {
		v.add(where, "app missing detail")
	}
	if item.Icon == "" && item.PreX == "" && item.Description == nil && len(item.Tags) == 0 {
		v.add(where, "app has neither icon, pre_x, description nor tags")
	}
	for _, f := range []string{item.Icon, item.Icon2} {
		if f != "" && checkFiles {
			if _, err := os.Stat(filepath.Join(root, f)); err != nil {
				v.add(where, "icon file not found: %s", f)
			}
		}
	}
	if item.PreX != "" && item.PreXColor == "" {
		v.add(where, "pre_x without pre_x_color")
	}
	checkColor(v, where, "pre_x_color", item.PreXColor)

	if item.Description != nil && len(item.Tags) > 0 {
		v.add(where, "app has both description and tags")
	}
	for _, tag := range item.Tags {
		validateTag(tag, where, v)
	}

	fid := item.FlatpakID
	box := item.CopyBox
	if fid != "" && !flatpakIDRe.MatchString(fid) {
		v.add(where, "flatpak_id %q not reverse-DNS shaped", fid)
	}
	if box != nil {
		if box.State != "unavailable" {
			v.add(where, "copy_box.state must be 'unavailable'")
		}
		if box.Value == "" {
			v.add(where, "copy_box missing placeholder value")
		}
		if fid != "" {
			v.add(where, "copy_box unavailable but flatpak_id present")
		}
	}
	if item.Command != "" && fid != "" && item.Command != "flatpak install flathub "+fid {
		v.add(where, "command %q inconsistent with flatpak_id %q", item.Command, fid)
	}

	if inst := item.Install; inst != nil {
		if inst.State == "unavailable" {
			// disabled button: no href needed
		} else if inst.Href != "" {
			if !urlRe.MatchString(inst.Href) {
				v.add(where, "install href %q not http(s)", inst.Href)
			}
		} else if fid == "" {
			v.add(where, "install button needs href or flatpak_id")
		}
		label := inst.Label
		if label == "" {
			label = "Install"
		}
		if label != "Install" && label != "Launch" {
			v.add(where, "install label %q not Install|Launch", inst.Label)
		}
	}
	if item.Website != nil && *item.Website != "" && !urlRe.MatchString(*item.Website) {
		v.add(where, "website %q not http(s)", *item.Website)
	}
	if !item.WebsiteSet {
		v.add(where, "app missing website (use null for unavailable button)")
	}
}

func orQ(s string) string {
	if s == "" {
		return "?"
	}
	return s
}

// validateTable validates one table dict; returns violation strings.
func validateTable(table *Table, root string, checkFiles bool) []string {
	v := &violations{}
	tid := table.ID
	if tid == "" {
		tid = table.Name // id-less tables (state features, DE main, resources…)
	} else if !tableIDRe.MatchString(tid) {
		v.add(tid, "table id %q should match %s", tid, tableIDRe.String())
	}
	if table.Name == "" {
		v.add(tid, "table missing name")
	}
	if len(table.Items) == 0 {
		v.add(tid, "table has no items")
	}
	for _, item := range table.Items {
		validateBlock(item, tid, v, root, checkFiles)
	}
	if table.NotesHTML != nil && strings.TrimSpace(*table.NotesHTML) == "" {
		v.add(tid, "notes_html present but empty — use null for no box-notes")
	}
	return v.list
}

// validateBody validates body-level blocks (galleries incl. shots/video,
// section notices, raw blocks) and the rendered body HTML. Schema checks for
// the nested tables are done separately via validateSection(bodyTables(...)).
func validateBody(blocks []BodyBlock, root string) []string {
	v := &violations{}
	for _, b := range blocks {
		switch b.Type {
		case "table":
			// covered by validateSection
		case "gallery":
			g := b.Gallery
			where := "gallery " + g.Summary
			if g.Summary == "" {
				v.add(where, "gallery missing summary")
			}
			for _, s := range g.Shots {
				if s.Src == "" || s.Alt == "" || s.Class == "" {
					v.add(where, "shot needs src, alt and class")
				}
				if s.Src != "" {
					if _, err := os.Stat(filepath.Join(root, s.Src)); err != nil {
						v.add(where, "screenshot file not found: %s", s.Src)
					}
				}
			}
			if g.Video != nil {
				if g.Video.ID == "" || g.Video.Poster == "" || g.Video.Src == "" || g.Video.Type == "" {
					v.add(where, "video needs id, poster, src and type")
				}
				for _, f := range []string{g.Video.Poster, g.Video.Src} {
					if f != "" {
						if _, err := os.Stat(filepath.Join(root, f)); err != nil {
							v.add(where, "video file not found: %s", f)
						}
					}
				}
			}
		case "notice":
			if b.Notice.Style != "info" && b.Notice.Style != "warn" {
				v.add("notice", "style %q not info|warn", b.Notice.Style)
			}
			if b.Notice.HeadingHTML == "" || b.Notice.ContentHTML == "" {
				v.add("notice", "notice needs heading_html and content_html")
			}
		case "raw":
			if b.Raw.HTML == "" {
				v.add("raw", "raw block missing html")
			}
		default:
			v.add("", "unknown body block type %q", b.Type)
		}
	}
	// rendered-body HTML sanity (tag balance, anchors, local files, ids)
	rendered, err := renderBody(blocks, 3)
	if err != nil {
		v.add("", "render failed: %s", err)
		return v.list
	}
	for _, p := range validateHTML(rendered, root, false) {
		v.add("", "%s", p)
	}
	return v.list
}

// walkApps yields every app block, recursing into details groups.
func walkApps(blocks []Block, yield func(*AppItem)) {
	for _, b := range blocks {
		switch b.Type {
		case "app":
			yield(b.App)
		case "details":
			walkApps(b.Details.Items, yield)
		}
	}
}

// validateSection validates per-table schema + cross-table uniqueness.
func validateSection(tables []Table, root string, checkFiles bool) []string {
	v := &violations{}
	seenTables := map[string]bool{}
	seenCopyIDs := map[string]string{}
	for i := range tables {
		t := &tables[i]
		v.list = append(v.list, validateTable(t, root, checkFiles)...)
		tid := t.ID
		if tid != "" {
			if seenTables[tid] {
				v.add(tid, "duplicate table id")
			}
			seenTables[tid] = true
		}
		walkApps(t.Items, func(item *AppItem) {
			var cid string
			switch {
			case item.CopyBox == nil && (item.FlatpakID != "" || item.Command != ""):
				cid = copyBoxID(item)
			case item.CopyBox != nil && item.CopyBox.Slug != "":
				cid = "flatpak-" + item.CopyBox.Slug
			default:
				return
			}
			if prev, ok := seenCopyIDs[cid]; ok {
				v.add(tid, "copy-box id %s (%s) collides with %s — set an explicit \"slug\"", cid, item.Name, prev)
			}
			seenCopyIDs[cid] = fmt.Sprintf("%s (%s)", tid, item.Name)
		})
	}
	return v.list
}

// ---------- HTML validation (rendered fragments or whole index.html) ----------

var (
	idRe         = regexp.MustCompile(`\bid="([^"]+)"`)
	anchorRe     = regexp.MustCompile(`\bhref="#([^"]+)"`)
	localSrcRe   = regexp.MustCompile(`\b(?:src|poster)="([^"]+)"`)
	anchorTagRe  = regexp.MustCompile(`<a\b[^>]*>`)
	copyOnclickV = regexp.MustCompile(`onclick="copy\('([^']+)'\)"`)
)

func isRemoteRef(s string) bool {
	return strings.HasPrefix(s, "http:") || strings.HasPrefix(s, "https:") ||
		strings.HasPrefix(s, "data:") || strings.HasPrefix(s, "//") ||
		strings.HasPrefix(s, "appstream:")
}

// validateHTML validates rendered HTML. root is the base for local file checks.
func validateHTML(text, root string, anchorsMustExist bool) []string {
	v := &violations{}

	ids := idRe.FindAllStringSubmatch(text, -1)
	seen := map[string]bool{}
	idset := map[string]bool{}
	for _, m := range ids {
		if seen[m[1]] {
			v.add("", "duplicate id %q", m[1])
		}
		seen[m[1]] = true
		idset[m[1]] = true
	}

	if anchorsMustExist {
		done := map[string]bool{}
		for _, m := range anchorRe.FindAllStringSubmatch(text, -1) {
			a := m[1]
			if !done[a] && !idset[a] {
				v.add("", "anchor target missing: href=\"#%s\"", a)
			}
			done[a] = true
		}
	}

	done := map[string]bool{}
	for _, m := range localSrcRe.FindAllStringSubmatch(text, -1) {
		s := m[1]
		if isRemoteRef(s) || done[s] {
			continue
		}
		done[s] = true
		if _, err := os.Stat(filepath.Join(root, s)); err != nil {
			v.add("", "local file not found: %s", s)
		}
	}

	for _, m := range anchorTagRe.FindAllString(text, -1) {
		if strings.Contains(m, `target="_blank"`) && !strings.Contains(m, `rel="noopener"`) {
			s := m
			if len(s) > 120 {
				s = s[:120]
			}
			v.add("", `target="_blank" without rel="noopener": %s`, s)
		}
	}

	for _, m := range copyOnclickV.FindAllStringSubmatch(text, -1) {
		if !idset[m[1]] {
			v.add("", "onclick copy('%s') has no matching input id", m[1])
		}
	}

	for _, tag := range customTags {
		opens := len(regexp.MustCompile(`<`+tag+`[\s>]`).FindAllString(text, -1))
		closes := len(regexp.MustCompile(`</`+tag+`>`).FindAllString(text, -1))
		if opens != closes {
			v.add("", "tag imbalance: <%s> %d opens vs %d closes", tag, opens, closes)
		}
	}
	return v.list
}

// validateRenderedTables renders tables in-memory and validates the fragments.
func validateRenderedTables(tables []Table, root string) []string {
	v := &violations{}
	for i := range tables {
		t := &tables[i]
		lines, err := renderBoxTable(t, 3, nil)
		if err != nil {
			v.add(t.ID, "render failed: %s", err)
			continue
		}
		for _, p := range validateHTML(strings.Join(lines, "\n"), root, false) {
			v.add(t.ID, "%s", p)
		}
	}
	return v.list
}
