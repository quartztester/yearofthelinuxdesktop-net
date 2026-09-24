package main

// validate.go — validation for the site generator: data-schema checks,
// rendered-HTML checks, and whole-document checks. All functions return
// violation strings; empty = OK.

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var (
	tableIDRe      = regexp.MustCompile(`^[a-z0-9-]+$`)
	catalogIDRe    = regexp.MustCompile(`^apps-[a-z0-9-]+$`)
	slugRe         = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	flatpakIDRe    = regexp.MustCompile(`^[a-z][a-z0-9_]*(\.[A-Za-z0-9_-]+)+$`)
	urlRe          = regexp.MustCompile(`^https?://[^\s"'<>]+$`)
	iconClassRe    = regexp.MustCompile(`^bx[fl]? bx-[a-z0-9-]+$`)
	checkedStampRe = regexp.MustCompile(`^\d{4}-(0[1-9]|1[0-2])$`)
)

// balancedTags must have as many closing as opening tags in any rendered
// fragment and in the whole page (a cheap guard for hand-edited markup).
var balancedTags = []string{
	"section", "article", "header", "footer", "nav", "main", "aside",
	"div", "p", "ul", "ol", "li", "dl", "details", "summary", "figure",
	"table", "a", "button", "code", "time", "video", "span",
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

func checkIcon(v *violations, where, field, icon string) {
	if icon != "" && !iconClassRe.MatchString(icon) {
		v.add(where, "%s %q is not a Boxicons class like \"bx bx-name\"", field, icon)
	}
}

// validateAppTag checks an app trait tag: text, optional http(s) href.
// App tags render as text (or badges), so an icon would never show.
func validateAppTag(tag Tag, where string, v *violations) {
	if strings.TrimSpace(tag.Text) == "" {
		v.add(where, "tag missing text")
	}
	if tag.Icon != "" {
		v.add(where, "tag %q has an icon, but app tags render as text; remove it", tag.Text)
	}
	if tag.Href != "" && !urlRe.MatchString(tag.Href) {
		v.add(where, "tag href %q not an http(s) URL", tag.Href)
	}
	if _, isBadge := badges[strings.TrimSpace(tag.Text)]; isBadge && (tag.Href != "" || tag.Caution) {
		v.add(where, "rating tag %q renders as a badge, which can't carry an href or caution", tag.Text)
	}
}

// validateSource checks a status source link chip.
func validateSource(tag Tag, where string, v *violations) {
	if strings.TrimSpace(tag.Text) == "" || tag.Href == "" {
		v.add(where, "source chip needs text and href")
	}
	if tag.Href != "" && !urlRe.MatchString(tag.Href) {
		v.add(where, "source href %q not an http(s) URL", tag.Href)
	}
	if tag.Caution {
		v.add(where, "source chip %q can't be a caution", tag.Text)
	}
	checkIcon(v, where, "source icon", tag.Icon)
}

func validateBlock(item Block, where string, v *violations, root string, checkFiles bool) {
	switch item.Type {
	case "heading":
		if item.Heading.Text == "" {
			v.add(where, "heading missing text")
		}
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
			if sub.Type == "bar" || sub.Type == "status" {
				v.add(where, "%s blocks can't go inside details", sub.Type)
			}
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
		if b.Icon == "" {
			v.add(where, "bar %q missing icon", b.Label)
		}
		checkIcon(v, where, "bar icon", b.Icon)
		checkColor(v, where, "bar color", b.Color)
		if b.Percent < 0 || b.Percent > 100 {
			v.add(where, "bar percent %d out of range", b.Percent)
		}
		for _, l := range b.Links {
			if l.Text == "" || len(l.Href) < 2 || l.Href[0] != '#' {
				v.add(where, "bar %q link needs text and an in-page #anchor href", b.Label)
			}
		}
	case "status":
		s := item.Status
		if s.Name == "" {
			v.add(where, "status missing name")
		}
		if s.Detail == "" {
			v.add(where, "status missing detail")
		}
		if _, ok := statusIcons[s.Status]; !ok {
			v.add(where, "status %q: status %q not one of works|partial|dev|broken", s.Name, s.Status)
		}
		checkIcon(v, where, "status icon", s.Icon)
		for _, src := range s.Sources {
			validateSource(src, fmt.Sprintf("%s (status %s)", where, s.Name), v)
		}
		if s.Checked != "" && !checkedStampRe.MatchString(s.Checked) {
			v.add(where, "status %q checked stamp %q malformed (want YYYY-MM)", s.Name, s.Checked)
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
	if item.Detail == "" {
		v.add(where, "app missing detail")
	}
	if item.Icon == "" && item.PreX == "" && item.Description == nil && len(item.Tags) == 0 {
		v.add(where, "app has neither icon, pre_x, description nor tags")
	}
	for _, f := range []string{item.Icon, item.Icon2, item.Preview} {
		if f != "" && checkFiles {
			if _, err := os.Stat(filepath.Join(root, f)); err != nil {
				v.add(where, "image file not found: %s", f)
			}
		}
	}
	if item.Slug != "" && !slugRe.MatchString(item.Slug) {
		v.add(where, "slug %q must be lowercase words joined by hyphens", item.Slug)
	}
	if item.CopyID != "" && !slugRe.MatchString(item.CopyID) {
		v.add(where, "copy_id %q must be lowercase words joined by hyphens", item.CopyID)
	}
	if item.Description != nil && len(item.Tags) > 0 {
		v.add(where, "app has both description and tags")
	}
	for _, tag := range item.Tags {
		validateAppTag(tag, where, v)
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
		if item.Command != "" {
			v.add(where, "copy_box unavailable but command present")
		}
	}
	if item.Command != "" && fid != "" && item.Command != "flatpak install flathub "+fid {
		v.add(where, "command %q inconsistent with flatpak_id %q", item.Command, fid)
	}

	if inst := item.Install; inst != nil {
		if inst.State == "unavailable" {
			if inst.Href != "" {
				v.add(where, "install is unavailable but has an href")
			}
		} else if inst.Href != "" {
			if !urlRe.MatchString(inst.Href) {
				v.add(where, "install href %q not an http(s) URL", inst.Href)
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
		v.add(where, "website %q not an http(s) URL", *item.Website)
	}
	if !item.WebsiteSet {
		v.add(where, "app missing website (use null when there is none)")
	}
}

func orQ(s string) string {
	if s == "" {
		return "?"
	}
	return s
}

// validateTable validates one table; returns violation strings.
func validateTable(table *Table, root string, checkFiles bool) []string {
	v := &violations{}
	tid := table.ID
	if tid == "" {
		tid = table.Name // id-less tables (features, DE main, resources…)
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
	checkIcon(v, tid, "table icon", table.Icon)
	for _, c := range strings.Fields(table.Class) {
		if _, isPalette := paletteHue[c]; isPalette || !tableIDRe.MatchString(c) {
			v.add(tid, "table class word %q: use a plain modifier word (colour classes aren't rendered)", c)
		}
	}
	if table.NotesHTML != nil && plain(*table.NotesHTML) == "" {
		v.add(tid, "notes_html has no text; remove the key instead")
	}
	validateEase(table, tid, v)
	validateStatusTable(table, tid, v)
	return v.list
}

// validateEase checks the readiness table: bars only in an all-bar table,
// every bar lands in a scale tier, bar colours are legend keys.
func validateEase(t *Table, tid string, v *violations) {
	bars := 0
	for _, b := range t.Items {
		if b.Type == "bar" {
			bars++
		}
	}
	if bars == 0 {
		if len(t.Legend) > 0 || len(t.Scale) > 0 {
			v.add(tid, "legend/scale only apply to tables of bar items")
		}
		return
	}
	if bars != len(t.Items) {
		v.add(tid, "a table with bar items can't hold other block types")
	}
	legend := map[string]bool{}
	for _, l := range t.Legend {
		checkColor(v, tid, "legend color", l.Color)
		if l.Label == "" {
			v.add(tid, "legend entry %q missing label", l.Color)
		}
		if legend[l.Color] {
			v.add(tid, "legend color %q listed twice", l.Color)
		}
		legend[l.Color] = true
		checkIcon(v, tid, "legend icon", l.Icon)
	}
	seen := map[int]bool{}
	for _, sc := range t.Scale {
		if sc.Value < 0 || sc.Value > 100 {
			v.add(tid, "scale value %d out of range", sc.Value)
		}
		if seen[sc.Value] {
			v.add(tid, "scale value %d listed twice", sc.Value)
		}
		seen[sc.Value] = true
		if sc.Label == "" {
			v.add(tid, "scale tier %d missing label", sc.Value)
		}
		checkColor(v, tid, "scale color", sc.Color)
		checkIcon(v, tid, "scale icon", sc.Icon)
	}
	for _, b := range t.Items {
		if b.Type != "bar" {
			continue
		}
		if len(t.Scale) > 0 && easeTier(t.Scale, b.Bar.Percent) < 0 {
			v.add(tid, "bar %q percent %d is below every scale tier, so it would not render", b.Bar.Label, b.Bar.Percent)
		}
		if len(t.Legend) > 0 && !legend[b.Bar.Color] {
			v.add(tid, "bar %q color %q is not a legend key", b.Bar.Label, b.Bar.Color)
		}
	}
}

// validateStatusTable checks the feature board: only heading/status blocks,
// and every status in a heading group shares one status (the group header
// shows it).
func validateStatusTable(t *Table, tid string, v *violations) {
	statuses := 0
	for _, b := range t.Items {
		if b.Type == "status" {
			statuses++
		}
	}
	if statuses == 0 {
		return
	}
	group, groupStatus := "(before the first heading)", ""
	for _, b := range t.Items {
		switch b.Type {
		case "heading":
			group, groupStatus = b.Heading.Text, ""
		case "status":
			if groupStatus == "" {
				groupStatus = b.Status.Status
			} else if b.Status.Status != groupStatus {
				v.add(tid, "group %q mixes statuses %q and %q (%s); split it under its own heading", group, groupStatus, b.Status.Status, b.Status.Name)
			}
		default:
			v.add(tid, "a status table can only hold heading and status blocks, not %q", b.Type)
		}
	}
}

// validateCatalog checks rules specific to the Apps and gaming-apps
// sections: every table needs an "apps-" id (anchors, category strip, and
// search all key on it).
func validateCatalog(tables []Table) []string {
	v := &violations{}
	for _, t := range tables {
		if !catalogIDRe.MatchString(t.ID) {
			v.add(orQ(t.Name), "catalog table id %q must match %s", t.ID, catalogIDRe.String())
		}
	}
	return v.list
}

// validateSectionMeta checks a _section.json: every data file is listed in
// order (unlisted files would be silently skipped) and extra category links
// are well formed.
func validateSectionMeta(dir string, sec *Section) []string {
	v := &violations{}
	listed := map[string]bool{}
	for _, o := range sec.Order {
		listed[o] = true
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		v.add(dir, "%s", err)
		return v.list
	}
	var missing []string
	for _, e := range entries {
		name := e.Name()
		if strings.HasSuffix(name, ".json") && !strings.HasPrefix(name, "_") && len(sec.Order) > 0 && !listed[strings.TrimSuffix(name, ".json")] {
			missing = append(missing, name)
		}
	}
	sort.Strings(missing)
	for _, m := range missing {
		v.add(dir, "%s is not listed in _section.json order, so it would be skipped", m)
	}
	for _, l := range sec.ExtraTocLinks {
		if l.Label == "" || len(l.Anchor) < 2 || l.Anchor[0] != '#' {
			v.add(dir, "extra_toc_links entry needs a label and a #anchor")
		}
		checkIcon(v, dir, "extra_toc_links icon", l.Icon)
	}
	return v.list
}

// validateBody validates body-level blocks (galleries incl. shots/video,
// section notices, raw blocks) and the rendered body HTML. Schema checks for
// the nested tables are schema-checked per table by validateSite.
func validateBody(blocks []BodyBlock, root string) []string {
	v := &violations{}
	for _, b := range blocks {
		switch b.Type {
		case "table":
			// see validateSite
		case "gallery":
			g := b.Gallery
			where := "gallery " + g.Summary
			if g.Summary == "" {
				v.add(where, "gallery missing summary")
			}
			for _, s := range g.Shots {
				if s.Src == "" || s.Alt == "" {
					v.add(where, "shot needs src and alt")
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

// validateSection validates each table's schema plus uniqueness within the
// given tables.
func validateSection(tables []Table, root string, checkFiles bool) []string {
	var out []string
	for i := range tables {
		out = append(out, validateTable(&tables[i], root, checkFiles)...)
	}
	return append(out, validateUniqueness(tables)...)
}

// validateUniqueness checks table ids and copy-button ids are unique across
// the given tables (run over every section together for site-wide checks).
func validateUniqueness(tables []Table) []string {
	v := &violations{}
	seenTables := map[string]bool{}
	seenCopyIDs := map[string]string{}
	for i := range tables {
		t := &tables[i]
		tid := t.ID
		if tid != "" {
			if seenTables[tid] {
				v.add(tid, "duplicate table id")
			}
			seenTables[tid] = true
		}
		walkApps(t.Items, func(item *AppItem) {
			if item.CopyBox != nil || (item.FlatpakID == "" && item.Command == "") {
				return
			}
			cid := copyBoxID(item)
			if prev, ok := seenCopyIDs[cid]; ok {
				v.add(orQ(tid), "copy button id %s (%s) collides with %s; set an explicit \"slug\"", cid, item.Name, prev)
			}
			seenCopyIDs[cid] = fmt.Sprintf("%s (%s)", orQ(tid), item.Name)
		})
	}
	return v.list
}

// ---------- HTML validation (rendered fragments or whole index.html) ----------

var (
	// preceded by whitespace so data-id / data-href don't match
	idRe        = regexp.MustCompile(`\sid="([^"]+)"`)
	anchorRe    = regexp.MustCompile(`\shref=["']#([^"']*)["']`)
	localSrcRe  = regexp.MustCompile(`\b(?:src|poster)="([^"]+)"`)
	anchorTagRe = regexp.MustCompile(`<a\b[^>]*>`)
	copyCmdRe   = regexp.MustCompile(`<button[^>]*class="[^"]*\bcmd-copy\b[^"]*"[^>]*>`)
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
			if a == "" {
				if !done[a] {
					v.add("", `empty anchor href="#" (a link to nowhere)`)
				}
			} else if !done[a] && !idset[a] {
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

	for _, m := range copyCmdRe.FindAllString(text, -1) {
		if !strings.Contains(m, `data-command="`) || strings.Contains(m, `data-command=""`) {
			s := m
			if len(s) > 120 {
				s = s[:120]
			}
			v.add("", "copy button without a data-command: %s", s)
		}
	}

	for _, p := range missingIcons(text, root) {
		v.add("", "%s", p)
	}

	for _, tag := range balancedTags {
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

// ---------- icon names ----------

// boxiconFamilies maps a Boxicons family class to its stylesheet.
var boxiconFamilies = map[string]string{
	"bx":  "include/boxicons/3.0.8/fonts/basic/boxicons.min.css",
	"bxf": "include/boxicons/3.0.8/fonts/filled/boxicons-filled.min.css",
	"bxl": "include/boxicons/3.0.8/fonts/brands/boxicons-brands.min.css",
}

var (
	iconUseRe = regexp.MustCompile(`class=['"](bx[fl]?) (bx-[a-z0-9-]+)`)
	iconDefRe = regexp.MustCompile(`\.(bx-[a-z0-9-]+):before`)
	iconSets  = map[string]map[string]map[string]bool{} // root -> family -> names
)

// missingIcons reports <i class="bx… bx-name"> uses whose glyph does not
// exist in that family's stylesheet (they render as blank space). Skipped
// when the stylesheets are not found under root.
func missingIcons(text, root string) []string {
	sets, ok := iconSets[root]
	if !ok {
		sets = map[string]map[string]bool{}
		for fam, rel := range boxiconFamilies {
			css, err := os.ReadFile(filepath.Join(root, rel))
			if err != nil {
				continue
			}
			names := map[string]bool{}
			for _, m := range iconDefRe.FindAllStringSubmatch(string(css), -1) {
				names[m[1]] = true
			}
			sets[fam] = names
		}
		iconSets[root] = sets
	}
	var out []string
	seen := map[string]bool{}
	for _, m := range iconUseRe.FindAllStringSubmatch(text, -1) {
		names, ok := sets[m[1]]
		key := m[1] + " " + m[2]
		if !ok || names[m[2]] || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, fmt.Sprintf("icon %q does not exist in the %s family", key, m[1]))
	}
	return out
}
