package main

// extract.go — ONE-TIME migration tool: parse the hand-written box-table HTML
// in index.html into data/apps/*.json (the inverse of render.go).
// Port of extract_apps.py. Uses a small positioned HTML parser (stdlib only):
// the markup is line-oriented and well-formed, and source offsets are needed
// for verbatim raw slicing of notes/notices (which x/net/html cannot give).

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

var voidTags = map[string]bool{
	"img": true, "input": true, "br": true, "hr": true, "meta": true,
	"link": true, "source": true, "area": true, "base": true,
}

// ---------- positioned DOM ----------

type attr struct{ key, val string }

type node struct {
	tag        string
	attrs      []attr
	children   []any // *node | string
	start      int   // offset of '<' of the start tag
	openEnd    int   // offset just past '>' of the start tag
	closeStart int   // offset of '<' of the end tag
	end        int   // offset just past '>' of the end tag
}

func (n *node) attrVal(key string) (string, bool) {
	for _, a := range n.attrs {
		if a.key == key {
			return a.val, true
		}
	}
	return "", false
}

func (n *node) attrOr(key, def string) string {
	if v, ok := n.attrVal(key); ok {
		return v
	}
	return def
}

// elements returns direct child elements matching tag ("" = all).
func (n *node) elements(tag string) []*node {
	var out []*node
	for _, c := range n.children {
		if el, ok := c.(*node); ok && (tag == "" || el.tag == tag) {
			out = append(out, el)
		}
	}
	return out
}

// walk returns all descendant elements matching tag, in document order.
func (n *node) walk(tag string) []*node {
	var out []*node
	for _, c := range n.children {
		if el, ok := c.(*node); ok {
			if tag == "" || el.tag == tag {
				out = append(out, el)
			}
			out = append(out, el.walk(tag)...)
		}
	}
	return out
}

// text returns the raw inner source between the start and end tags.
func (n *node) text(src string) string {
	if n.openEnd == 0 || n.closeStart == 0 || n.closeStart < n.openEnd {
		return ""
	}
	return src[n.openEnd:n.closeStart]
}

var wsCollapse = regexp.MustCompile(`\s+`)

// plainText returns inner text with tags stripped and whitespace collapsed.
// <i> icon elements are dropped entirely (as in the Python extractor).
func (n *node) plainText(src string) string {
	var sb strings.Builder
	for _, c := range n.children {
		switch v := c.(type) {
		case string:
			sb.WriteString(v)
		case *node:
			if v.tag != "i" {
				sb.WriteString(v.plainText(src))
			}
		}
	}
	return strings.TrimSpace(wsCollapse.ReplaceAllString(sb.String(), " "))
}

var attrRe = regexp.MustCompile(`([^\s=/>]+)(?:\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+)))?`)

// parseTagEnd finds the offset just past the '>' of a tag starting at '<',
// skipping over quoted attribute values.
func parseTagEnd(src string, i int) int {
	var quote byte
	for j := i + 1; j < len(src); j++ {
		c := src[j]
		if quote != 0 {
			if c == quote {
				quote = 0
			}
		} else if c == '"' || c == '\'' {
			quote = c
		} else if c == '>' {
			return j + 1
		}
	}
	return len(src)
}

// parseHTML builds a positioned DOM. Unmatched end tags are ignored (e.g. the
// stray </items> at index.html:4571); end tags implicitly close anything left
// open above them. Comments and <!...> declarations are skipped.
func parseHTML(src string) *node {
	root := &node{tag: "#root", end: len(src)}
	stack := []*node{root}
	top := func() *node { return stack[len(stack)-1] }

	i := 0
	for i < len(src) {
		if src[i] != '<' {
			j := strings.IndexByte(src[i:], '<')
			if j < 0 {
				j = len(src) - i
			}
			top().children = append(top().children, src[i:i+j])
			i += j
			continue
		}
		switch {
		case strings.HasPrefix(src[i:], "<!--"):
			j := strings.Index(src[i+4:], "-->")
			if j < 0 {
				i = len(src)
			} else {
				i += 4 + j + 3
			}
		case strings.HasPrefix(src[i:], "<!"):
			i = parseTagEnd(src, i)
		case i+1 < len(src) && src[i+1] == '/':
			// end tag
			end := parseTagEnd(src, i)
			gt := strings.IndexByte(src[i:], '>')
			name := strings.ToLower(strings.TrimSpace(src[i+2 : i+gt]))
			for k := len(stack) - 1; k >= 1; k-- {
				if stack[k].tag == name {
					for len(stack) > k {
						n := stack[len(stack)-1]
						stack = stack[:len(stack)-1]
						n.closeStart = i
						n.end = end
					}
					break
				}
			}
			i = end
		default:
			// start tag
			end := parseTagEnd(src, i)
			tagText := src[i+1 : end-1]
			selfClose := strings.HasSuffix(strings.TrimSpace(tagText), "/")
			gt := strings.IndexAny(tagText, " \t\r\n/>")
			var name, attrText string
			if gt < 0 {
				name = strings.ToLower(strings.TrimRight(tagText, "/"))
			} else {
				name = strings.ToLower(tagText[:gt])
				attrText = tagText[gt:]
			}
			n := &node{tag: name, start: i, openEnd: end, closeStart: end, end: end}
			for _, m := range attrRe.FindAllStringSubmatch(attrText, -1) {
				val := m[2]     // double-quoted
				if m[3] != "" { // single-quoted
					val = m[3]
				}
				if m[4] != "" { // unquoted
					val = m[4]
				}
				n.attrs = append(n.attrs, attr{key: strings.ToLower(m[1]), val: val})
			}
			top().children = append(top().children, n)
			if !voidTags[name] && !selfClose {
				n.closeStart = 0
				n.end = 0
				stack = append(stack, n)
			}
			i = end
		}
	}
	return root
}

// stripTrailingBlank trims leading/trailing blank lines from a raw inner-HTML
// capture, preserving interior blank lines and all indentation.
func stripTrailingBlank(raw string) string {
	lines := strings.Split(raw, "\n")
	for len(lines) > 0 && strings.TrimSpace(lines[0]) == "" {
		lines = lines[1:]
	}
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	return strings.Join(lines, "\n")
}

// ---------- conversion ----------

// normalizations logs whitespace normalizations applied during extraction.
var normalizations []string

// deviations logs intentional content fixes applied during extraction
// (e.g. dead copy-box ids re-derived from the item name).
var deviations []string

var tagInnerRe = regexp.MustCompile(`(?s)^(?:<i class='([^']*)'\s?></i>\s?)?(.*?)$`)
var colorClassRe = regexp.MustCompile(`\bcolor (\w+)`)

func convertTag(tagNode *node, src string) Tag {
	raw := tagNode.text(src)
	m := tagInnerRe.FindStringSubmatch(raw)
	icon, body := m[1], m[2]
	if icon != "" && raw != fmt.Sprintf("<i class='%s' ></i> %s", icon, body) {
		normalizations = append(normalizations, "icon-spacing: "+strings.TrimSpace(raw))
	}
	tag := Tag{Text: body}
	if a := tagNode.elements("a"); len(a) > 0 {
		tag.Text = a[0].plainText(src)
		tag.Href = a[0].attrOr("href", "")
	}
	tag.Class = tagNode.attrOr("class", "")
	tag.Icon = icon
	return tag
}

var copyOnclickRe = regexp.MustCompile(`^copy\('([^']+)'\)$`)
var flathubCmdRe = regexp.MustCompile(`^flatpak install flathub (\S+)$`)

func convertCopyBox(div *node, src string, item *AppItem) error {
	cls := div.attrOr("class", "")
	onclick := div.attrOr("onclick", "")
	inp := div.elements("input")[0]
	btn := div.elements("button")[0]
	value := inp.attrOr("value", "")
	inputID, hasID := inp.attrVal("id")
	slug := ""
	if hasID {
		slug = strings.TrimPrefix(inputID, "flatpak-")
	}

	if strings.Contains(cls, "unavailable") {
		box := &CopyBox{State: "unavailable", Value: value}
		if hasID {
			// Dead id on a disabled copy-box (no onclick references it):
			// re-derive from the item name instead of preserving it, so
			// stale copy-paste ids (e.g. TurboTax's flatpak-zohoworkplace)
			// are fixed by construction. Logged as an intentional deviation.
			derived := slugify(item.Name)
			box.Slug = derived
			if slug != derived {
				deviations = append(deviations, fmt.Sprintf(
					"dead-id-fix: copy-box id flatpak-%s -> flatpak-%s (%s)",
					slug, derived, item.Name))
			}
		}
		if strings.Contains(btn.attrOr("class", ""), "unavailable") {
			box.ButtonUnavailable = true
		}
		item.CopyBox = box
		return nil
	}

	m := copyOnclickRe.FindStringSubmatch(onclick)
	if m == nil {
		return fmt.Errorf("wired copy-box without copy('...') onclick: %q", onclick)
	}
	fullID := m[1]
	if fullID != inputID {
		return fmt.Errorf("onclick/id mismatch: %q vs %q", onclick, inputID)
	}
	if !strings.HasPrefix(fullID, "flatpak-") {
		// non-flatpak wired copy-box (e.g. cargo-av1an): keep id + command verbatim
		item.CopyID = fullID
		item.Command = value
		return nil
	}
	if slug != slugify(item.Name) {
		item.Slug = slug
	}
	if fm := flathubCmdRe.FindStringSubmatch(value); fm != nil {
		item.FlatpakID = fm[1]
	} else {
		item.Command = value // e.g. the 1Password .flatpakref command
	}
	return nil
}

func convertItem(n *node, src string) (*AppItem, error) {
	item := &AppItem{Type: "app"}
	var anchors []*node
	for _, c := range n.children {
		child, ok := c.(*node)
		if !ok {
			continue
		}
		switch child.tag {
		case "img":
			if item.Icon == "" {
				item.Icon = child.attrOr("src", "")
			} else {
				item.Icon2 = child.attrOr("src", "")
			}
		case "pre-x":
			item.PreX = child.plainText(src)
			if m := colorClassRe.FindStringSubmatch(child.attrOr("class", "")); m != nil {
				item.PreXColor = m[1]
			}
		case "item-meta":
			nameEl := child.elements("name")[0]
			item.Name = nameEl.plainText(src)
			if m := colorClassRe.FindStringSubmatch(nameEl.attrOr("class", "")); m != nil {
				item.NameColor = m[1]
			}
			if d := child.elements("detail"); len(d) > 0 {
				item.Detail = d[0].plainText(src)
			}
		case "tags":
			if tagEls := child.elements("tag"); len(tagEls) > 0 {
				for _, t := range tagEls {
					item.Tags = append(item.Tags, convertTag(t, src))
				}
			} else if desc := child.plainText(src); desc != "" {
				item.Description = &desc
			}
		case "div":
			if strings.Contains(child.attrOr("class", ""), "copy-box") {
				if err := convertCopyBox(child, src, item); err != nil {
					return nil, err
				}
			}
		case "a":
			anchors = append(anchors, child)
		}
	}

	for _, a := range anchors {
		cls := a.attrOr("class", "")
		href, hasHref := a.attrVal("href")
		label := a.plainText(src)
		if strings.Contains(cls, "install") || strings.Contains(cls, "launch") {
			switch {
			case strings.Contains(cls, "unavailable"):
				item.Install = &Install{Label: label, State: "unavailable"}
			case hasHref && strings.HasPrefix(href, "appstream://"):
				fid := strings.TrimPrefix(href, "appstream://")
				if item.FlatpakID != "" && item.FlatpakID != fid {
					fmt.Fprintf(os.Stderr, "WARN: flatpak_id %q != appstream %q (%s)\n", item.FlatpakID, fid, item.Name)
				}
				if item.FlatpakID == "" {
					item.FlatpakID = fid
				}
			default:
				inst := &Install{Label: label}
				if hasHref {
					inst.Href = href
				}
				item.Install = inst
			}
		} else { // website button
			item.WebsiteSet = true
			if strings.Contains(cls, "unavailable") {
				item.Website = nil
			} else {
				h := href
				item.Website = &h
			}
			if label != "Website" {
				item.WebsiteText = label
			}
		}
	}
	return item, nil
}

func convertNotice(notices *node, src string) *NoticeBlock {
	notice := notices.elements("notice")[0]
	heading := notice.elements("heading")[0]
	content := notice.elements("content")[0]
	return &NoticeBlock{
		Type:        "notice",
		Style:       notice.attrOr("class", "info"),
		HeadingHTML: strings.TrimSpace(heading.text(src)),
		ContentHTML: stripTrailingBlank(content.text(src)),
	}
}

func convertBlock(n *node, src string, pendingDivider bool) (Block, error) {
	switch n.tag {
	case "item":
		if bw := n.elements("bar-wrapper"); len(bw) > 0 {
			return convertBar(n, src)
		}
		if ps := n.elements("pre-status"); len(ps) > 0 {
			return convertStatus(n, src)
		}
		item, err := convertItem(n, src)
		if err != nil {
			return Block{}, err
		}
		return Block{Type: "app", App: item}, nil
	case "h5":
		h := &HeadingBlock{Type: "heading", Text: n.plainText(src), Divider: pendingDivider}
		if m := colorClassRe.FindStringSubmatch(n.attrOr("class", "")); m != nil {
			h.Color = m[1]
		}
		return Block{Type: "heading", Heading: h}, nil
	case "notices":
		return Block{Type: "notice", Notice: convertNotice(n, src)}, nil
	case "details":
		var summary string
		if s := n.elements("summary"); len(s) > 0 {
			summary = s[0].plainText(src)
		}
		d := &DetailsBlock{Type: "details", Summary: summary}
		content := n.elements("content")
		if len(content) > 0 {
			for _, ch := range content[0].children {
				el, ok := ch.(*node)
				if !ok {
					continue
				}
				if el.tag == "div" && el.attrOr("class", "") == "divider" {
					d.Items = append(d.Items, Block{Type: "divider"})
					continue
				}
				b, err := convertBlock(el, src, false)
				if err != nil {
					return Block{}, err
				}
				d.Items = append(d.Items, b)
			}
		}
		return Block{Type: "details", Details: d}, nil
	}
	return Block{}, fmt.Errorf("unexpected <items> child <%s>", n.tag)
}

var h5NextRe = regexp.MustCompile(`^\s*<h5`)

var barColorRe = regexp.MustCompile(`\bbg hollow (\w+)`)
var barWidthRe = regexp.MustCompile(`width: (\d+)%`)

// convertBar converts a bar-wrapper <item> (State #ease table).
func convertBar(n *node, src string) (Block, error) {
	bw := n.elements("bar-wrapper")[0]
	bar := bw.elements("bar")[0]
	color := ""
	if m := barColorRe.FindStringSubmatch(bw.attrOr("class", "")); m != nil {
		color = m[1]
	}
	percent := 0
	if m := barWidthRe.FindStringSubmatch(bar.attrOr("style", "")); m != nil {
		fmt.Sscanf(m[1], "%d", &percent)
	}
	icon := ""
	nameEl := bar.elements("name")[0]
	if is := nameEl.elements("i"); len(is) > 0 {
		icon = is[0].attrOr("class", "")
	}
	label := nameEl.plainText(src)
	// normalize icon spacing inside the bar name (same canonical form as tags)
	if icon != "" {
		raw := nameEl.text(src)
		if raw != fmt.Sprintf("<i class='%s' ></i> %s", icon, label) {
			normalizations = append(normalizations, "icon-spacing: "+strings.TrimSpace(raw))
		}
	}
	return Block{Type: "bar", Bar: &BarBlock{
		Type: "bar", Label: label, Icon: icon, Color: color, Percent: percent,
	}}, nil
}

// convertStatus converts a pre-status <item> (State features table).
func convertStatus(n *node, src string) (Block, error) {
	ps := n.elements("pre-status")[0]
	icon := ""
	if is := ps.elements("i"); len(is) > 0 {
		icon = is[0].attrOr("class", "")
	}
	s := &StatusBlock{Type: "status", Icon: icon}
	if meta := n.elements("item-meta"); len(meta) > 0 {
		nameEl := meta[0].elements("name")[0]
		s.Name = nameEl.plainText(src)
		if m := colorClassRe.FindStringSubmatch(nameEl.attrOr("class", "")); m != nil {
			s.NameColor = m[1]
		}
		if d := meta[0].elements("detail"); len(d) > 0 {
			s.Detail = d[0].plainText(src)
		}
	}
	return Block{Type: "status", Status: s}, nil
}

// extractTable extracts one box-table from the full index.html source.
func extractTable(src, tableID string) (*Table, error) {
	root := parseHTML(src)
	var target *node
	for _, bt := range root.walk("box-table") {
		if id, _ := bt.attrVal("id"); id == tableID {
			target = bt
			break
		}
	}
	if target == nil {
		return nil, fmt.Errorf("no <box-table> with id %q", tableID)
	}
	return convertBoxTable(target, src)
}

// convertBoxTable converts one parsed <box-table> element into a Table.
func convertBoxTable(target *node, src string) (*Table, error) {
	tableID := target.attrOr("id", "")
	table := &Table{ID: tableID}
	meta := target.elements("box-meta")[0]
	table.Name = meta.elements("name")[0].plainText(src)
	back := false
	for _, c := range meta.children {
		if el, ok := c.(*node); ok && strings.Contains(el.plainText(src), "Apps List") {
			back = true
		}
	}
	if !back {
		f := false
		table.BackToTop = &f
	}
	if cls, ok := target.attrVal("class"); ok {
		table.Class = cls
		// attribute order quirk: <box-table class="nebula" id=...> (gaming tables)
		classIdx, idIdx := -1, -1
		for i, a := range target.attrs {
			switch a.key {
			case "class":
				classIdx = i
			case "id":
				idIdx = i
			}
		}
		if classIdx >= 0 && idIdx >= 0 && classIdx < idIdx {
			table.ClassFirst = true
		}
	}

	itemsEl := target.elements("items")[0]
	pendingDivider := false
	for _, c := range itemsEl.children {
		ch, ok := c.(*node)
		if !ok {
			continue
		}
		if ch.tag == "div" && ch.attrOr("class", "") == "divider" {
			// A divider immediately followed (next line, no blank line) by an
			// h5 is the heading's divider flag; otherwise it stands alone.
			rest := src[ch.end:min(ch.end+200, len(src))]
			following := strings.SplitN(rest, "\n", 3)
			if len(following) > 1 && h5NextRe.MatchString(following[1]) {
				pendingDivider = true
			} else {
				table.Items = append(table.Items, Block{Type: "divider"})
			}
			continue
		}
		block, err := convertBlock(ch, src, pendingDivider)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", tableID, err)
		}
		pendingDivider = false
		table.Items = append(table.Items, block)
	}

	if notes := target.elements("box-notes"); len(notes) > 0 {
		notesEl := notes[0].elements("notes")[0]
		if h4s := notesEl.elements("h4"); len(h4s) > 0 {
			h4 := h4s[0]
			if title := h4.plainText(src); title != "Notes" {
				table.NotesTitle = &title
			}
			nh := stripTrailingBlank(src[h4.end:notesEl.closeStart])
			table.NotesHTML = &nh
		} else {
			// notes without an <h4> heading (e.g. the features table)
			noTitle := ""
			table.NotesTitle = &noTitle
			nh := stripTrailingBlank(notesEl.text(src))
			table.NotesHTML = &nh
		}
	}
	return table, nil
}

// tableSlug maps a table id to its data-file slug.
func tableSlug(tableID string) string {
	return strings.TrimPrefix(tableID, "apps-")
}

// listTables returns all box-table ids in the source, in document order.
func listTables(src string) []string {
	var ids []string
	for _, bt := range parseHTML(src).walk("box-table") {
		if id, ok := bt.attrVal("id"); ok {
			ids = append(ids, id)
		}
	}
	return ids
}

// ---------- region extraction (state/gaming/desktops/distros/resources) ----------

// regionDef describes one generated body region of index.html.
type regionDef struct {
	name    string // data dir name under data/
	markers [2]string
}

var regionDefs = []regionDef{
	{"state", [2]string{"<!-- GENERATED:STATE:BEGIN -->", "<!-- GENERATED:STATE:END -->"}},
	{"gaming", [2]string{"<!-- GENERATED:GAMING:BEGIN -->", "<!-- GENERATED:GAMING:END -->"}},
	{"desktops", [2]string{"<!-- GENERATED:DESKTOPS:BEGIN -->", "<!-- GENERATED:DESKTOPS:END -->"}},
	{"distros", [2]string{"<!-- GENERATED:DISTROS:BEGIN -->", "<!-- GENERATED:DISTROS:END -->"}},
	{"resources", [2]string{"<!-- GENERATED:RESOURCES:BEGIN -->", "<!-- GENERATED:RESOURCES:END -->"}},
	{"hardware", [2]string{"<!-- GENERATED:HARDWARE:BEGIN -->", "<!-- GENERATED:HARDWARE:END -->"}},
}

// markerRegion returns the content span (start, end offsets) between a marker
// pair: start = first byte after the BEGIN line, end = offset of the END
// marker's line start. The content includes its trailing newline.
func markerRegion(src, begin, end string) (int, int, error) {
	bi := strings.Index(src, begin)
	if bi < 0 {
		return 0, 0, fmt.Errorf("marker %q not found", begin)
	}
	nl := strings.IndexByte(src[bi:], '\n')
	if nl < 0 {
		return 0, 0, fmt.Errorf("marker %q not followed by newline", begin)
	}
	start := bi + nl + 1
	ei := strings.Index(src[start:], end)
	if ei < 0 {
		return 0, 0, fmt.Errorf("marker %q not found", end)
	}
	endOff := start + ei
	// back off to the start of the line containing the END marker, so the
	// span excludes the marker line's own indentation
	for endOff > start && src[endOff-1] != '\n' {
		endOff--
	}
	return start, endOff, nil
}

// collectTopLevel gathers elements fully inside [lo, hi) whose parent is not.
func collectTopLevel(n *node, lo, hi int, out *[]*node) {
	for _, c := range n.children {
		e, ok := c.(*node)
		if !ok {
			continue
		}
		if e.start >= lo && e.end <= hi {
			*out = append(*out, e)
		} else if e.start < hi && e.end > lo {
			collectTopLevel(e, lo, hi, out)
		}
	}
}

// convertGallery converts a per-DE / per-distro-family <details> block.
func convertGallery(d *node, src string) (*GalleryBlock, error) {
	g := &GalleryBlock{Type: "gallery"}
	if s := d.elements("summary"); len(s) > 0 {
		g.Summary = s[0].plainText(src)
	}
	content := d.elements("content")
	if len(content) == 0 {
		return nil, fmt.Errorf("gallery %q: no <content>", g.Summary)
	}
	bts := content[0].elements("box-table")
	if len(bts) != 1 {
		return nil, fmt.Errorf("gallery %q: expected 1 nested box-table, got %d", g.Summary, len(bts))
	}
	t, err := convertBoxTable(bts[0], src)
	if err != nil {
		return nil, err
	}
	g.Table = *t
	for _, c := range content[0].children {
		el, ok := c.(*node)
		if !ok {
			continue
		}
		switch el.tag {
		case "img":
			if el.attrOr("class", "") == "app-icon" {
				continue
			}
			g.Shots = append(g.Shots, Shot{
				Src:   el.attrOr("src", ""),
				Alt:   el.attrOr("alt", ""),
				Class: el.attrOr("class", ""),
			})
		case "video":
			v := &Video{ID: el.attrOr("id", ""), Poster: el.attrOr("poster", "")}
			for _, vc := range el.children {
				switch x := vc.(type) {
				case *node:
					if x.tag == "source" {
						v.Src = x.attrOr("src", "")
						v.Type = x.attrOr("type", "")
					}
				case string:
					v.Fallback += x
				}
			}
			v.Fallback = strings.TrimSpace(v.Fallback)
			g.Video = v
		}
	}
	return g, nil
}

// extractRegion parses the content between a marker pair into body blocks.
func extractRegion(src string, def regionDef) ([]BodyBlock, error) {
	lo, hi, err := markerRegion(src, def.markers[0], def.markers[1])
	if err != nil {
		return nil, err
	}
	root := parseHTML(src)
	var tops []*node
	collectTopLevel(root, lo, hi, &tops)
	var blocks []BodyBlock
	var rawGroup []*node
	flush := func() {
		if len(rawGroup) == 0 {
			return
		}
		raw := stripTrailingBlank(src[rawGroup[0].start:rawGroup[len(rawGroup)-1].end])
		if strings.TrimSpace(raw) != "" {
			blocks = append(blocks, BodyBlock{Type: "raw", Raw: &RawBlock{Type: "raw", HTML: raw}})
		}
		rawGroup = nil
	}
	for _, e := range tops {
		switch e.tag {
		case "box-table":
			flush()
			t, err := convertBoxTable(e, src)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", def.name, err)
			}
			blocks = append(blocks, BodyBlock{Type: "table", Table: t})
		case "notices":
			flush()
			blocks = append(blocks, BodyBlock{Type: "notice", Notice: convertNotice(e, src)})
		case "details":
			flush()
			g, err := convertGallery(e, src)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", def.name, err)
			}
			blocks = append(blocks, BodyBlock{Type: "gallery", Gallery: g})
		default:
			rawGroup = append(rawGroup, e)
		}
	}
	flush()
	return blocks, nil
}

// bodyBlockSlug derives a file slug for an extracted body block.
func bodyBlockSlug(b BodyBlock, seq int) string {
	switch b.Type {
	case "table":
		if b.Table.ID != "" {
			return tableSlug(b.Table.ID)
		}
		return slugify(b.Table.Name)
	case "gallery":
		return slugify(b.Gallery.Summary)
	case "notice":
		return fmt.Sprintf("notice-%d", seq)
	default:
		return fmt.Sprintf("raw-%d", seq)
	}
}
