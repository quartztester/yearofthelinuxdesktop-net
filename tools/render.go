package main

// render.go — render app-entry JSON data to the site's box-table HTML.
// Port of lib_entries.py; output is byte-identical to the Python renderer
// (verified by the --round-trip gate). See tools/README.md for the schema.

import (
	"fmt"
	"regexp"
	"strings"
)

const indentUnit = "    "

// palette is the set of theme color classes used across the site.
var palette = []string{"winblows", "terminal", "halt", "firefox", "loonix", "nebula", "neutron"}

// statusIcons maps a status enum value to its pre-status icon class.
var statusIcons = map[string]string{
	"works":   "bxf bx-check-circle color terminal",
	"partial": "bxf bx-check-circle color winblows",
	"dev":     "bxf bx-minus-circle color loonix",
	"broken":  "bxf bx-x-circle color halt",
}

func ind(n int) string { return strings.Repeat(indentUnit, n) }

var nonAlnum = regexp.MustCompile(`[^a-z0-9]+`)

// slugify derives a copy-box slug from an app name.
func slugify(name string) string {
	return strings.Trim(nonAlnum.ReplaceAllString(strings.ToLower(name), "-"), "-")
}

// copyBoxID is the copy-box element id for an item. An explicit full
// "copy_id" wins (non-flatpak prefixes like cargo-*); otherwise the id is
// "flatpak-" + explicit slug, or "flatpak-" + name-derived slug.
func copyBoxID(item *AppItem) string {
	if item.CopyID != "" {
		return item.CopyID
	}
	slug := item.Slug
	if slug == "" {
		slug = slugify(item.Name)
	}
	return "flatpak-" + slug
}

// copyCommand is the copy-box input value (default: flathub install command).
func copyCommand(item *AppItem) string {
	if item.Command != "" {
		return item.Command
	}
	return "flatpak install flathub " + item.FlatpakID
}

func imgLine(src string, n int) string {
	return fmt.Sprintf(`%s<img loading="lazy" decoding="async"%s class="app-icon" alt="" src="%s">`, ind(n), imgAttrs(src), src)
}

func renderTag(tag Tag, n int) string {
	cls := ""
	if tag.Class != "" {
		cls = fmt.Sprintf(` class="%s"`, tag.Class)
	}
	inner := ""
	if tag.Icon != "" {
		inner = fmt.Sprintf("<i class='%s' ></i> ", tag.Icon)
	}
	text := tag.Text
	if tag.Href != "" {
		text = fmt.Sprintf(`<a href="%s">%s</a>`, tag.Href, text)
	}
	return fmt.Sprintf("%s<tag%s>%s%s</tag>", ind(n), cls, inner, text)
}

// registerID records a generated element id, failing on collisions.
func registerID(used map[string]string, cid, name string) error {
	if used == nil {
		return nil
	}
	if prev, ok := used[cid]; ok {
		return fmt.Errorf("copy-box id collision: %q used by both %q and %q — set an explicit \"slug\" on one of them", cid, prev, name)
	}
	used[cid] = name
	return nil
}

// renderItem renders one <item> block (all variants) at indent level n.
func renderItem(item *AppItem, n int, used map[string]string) ([]string, error) {
	var lines []string
	add := func(s string) { lines = append(lines, s) }

	add(ind(n) + "<item>")
	if item.Icon != "" {
		add(imgLine(item.Icon, n+1))
	}
	if item.PreX != "" {
		add(fmt.Sprintf(`%s<pre-x class="color %s">%s</pre-x>`, ind(n+1), item.PreXColor, item.PreX))
	}
	if item.Icon2 != "" {
		add(imgLine(item.Icon2, n+1))
	}

	nameCls := ""
	if item.NameColor != "" {
		nameCls = fmt.Sprintf(` class="color %s"`, item.NameColor)
	}
	add(ind(n+1) + "<item-meta>")
	add(fmt.Sprintf("%s<name%s>%s</name>", ind(n+2), nameCls, item.Name))
	add(fmt.Sprintf("%s<detail>%s</detail>", ind(n+2), item.Detail))
	add(ind(n+1) + "</item-meta>")

	// <tags>: description one-liner (V-LINK) | chip list | empty block.
	switch {
	case item.Description != nil:
		add(fmt.Sprintf("%s<tags>%s</tags>", ind(n+1), *item.Description))
	case len(item.Tags) == 0:
		add(ind(n+1) + "<tags>")
		add(ind(n+1) + "</tags>")
	default:
		add(ind(n+1) + "<tags>")
		for _, tag := range item.Tags {
			add(renderTag(tag, n+2))
		}
		add(ind(n+1) + "</tags>")
	}

	// Copy-box.
	box := item.CopyBox
	wired := box == nil && (item.FlatpakID != "" || item.Command != "")
	if wired {
		cid := copyBoxID(item)
		if err := registerID(used, cid, item.Name); err != nil {
			return nil, err
		}
		add(fmt.Sprintf(`%s<div class="copy-box" onclick="copy('%s')">`, ind(n+1), cid))
		add(fmt.Sprintf(`%s<input type="text" readonly id="%s" value="%s">`, ind(n+2), cid, copyCommand(item)))
		add(fmt.Sprintf(`%s<button><i class='bx bx-copy' ></i></button>`, ind(n+2)))
		add(ind(n+2) + "<span>Copy Command</span>")
		add(ind(n+1) + "</div>")
	} else if box != nil {
		if box.State != "unavailable" {
			return nil, fmt.Errorf("copy_box.state must be 'unavailable' (item %q)", item.Name)
		}
		idPart := ""
		if box.Slug != "" {
			cid := "flatpak-" + box.Slug
			if err := registerID(used, cid, item.Name); err != nil {
				return nil, err
			}
			idPart = fmt.Sprintf(`id="%s" `, cid)
		}
		btnCls := ""
		if box.ButtonUnavailable {
			btnCls = ` class="unavailable"`
		}
		add(fmt.Sprintf(`%s<div class="copy-box unavailable">`, ind(n+1)))
		add(fmt.Sprintf(`%s<input type="text" readonly %svalue="%s">`, ind(n+2), idPart, box.Value))
		add(fmt.Sprintf(`%s<button%s><i class='bx bx-copy' ></i></button>`, ind(n+2), btnCls))
		add(ind(n+1) + "</div>")
	}

	// Install / Launch button. Absent key => appstream default when flatpak.
	inst := item.Install
	switch {
	case inst == nil:
		if item.FlatpakID != "" && box == nil {
			add(fmt.Sprintf(`%s<a href="appstream://%s" class="install button small hollow winblows">Install</a>`, ind(n+1), item.FlatpakID))
		}
	case inst.State == "unavailable":
		add(fmt.Sprintf(`%s<a class="install button small hollow winblows unavailable">Install</a>`, ind(n+1)))
	case inst.Href != "":
		label := inst.Label
		if label == "" {
			label = "Install"
		}
		kind := "install"
		if label == "Launch" {
			kind = "launch"
		}
		add(fmt.Sprintf(`%s<a href="%s" class="%s button small hollow winblows" target="_blank" rel="noopener">%s</a>`, ind(n+1), inst.Href, kind, label))
	case item.FlatpakID != "":
		add(fmt.Sprintf(`%s<a href="appstream://%s" class="install button small hollow winblows">Install</a>`, ind(n+1), item.FlatpakID))
	default:
		return nil, fmt.Errorf("install button without href or flatpak_id (item %q)", item.Name)
	}

	// Website button (nil website => unavailable button).
	label := item.WebsiteText
	if label == "" {
		label = "Website"
	}
	if item.Website != nil && *item.Website != "" {
		add(fmt.Sprintf(`%s<a href="%s" class="button small hollow terminal" target="_blank" rel="noopener">%s</a>`, ind(n+1), *item.Website, label))
	} else {
		add(fmt.Sprintf(`%s<a class="button small hollow terminal unavailable">%s</a>`, ind(n+1), label))
	}

	add(ind(n) + "</item>")
	return lines, nil
}

// renderBlock renders one <items>-level block to a list of lines.
func renderBlock(block Block, n int, used map[string]string) ([]string, error) {
	switch block.Type {
	case "app":
		return renderItem(block.App, n, used)
	case "heading":
		h := block.Heading
		var lines []string
		if h.Divider {
			lines = append(lines, ind(n)+`<div class="divider"></div>`)
		}
		cls := ""
		if h.Color != "" {
			cls = fmt.Sprintf(` class="color %s"`, h.Color)
		}
		lines = append(lines, fmt.Sprintf(`%s<h5%s style="padding-left: 10px;">%s</h5>`, ind(n), cls, h.Text))
		return lines, nil
	case "divider":
		return []string{ind(n) + `<div class="divider"></div>`}, nil
	case "notice":
		nb := block.Notice
		return []string{
			ind(n) + "<notices>",
			fmt.Sprintf(`%s<notice class="%s">`, ind(n+1), nb.Style),
			fmt.Sprintf("%s<heading>%s</heading>", ind(n+2), nb.HeadingHTML),
			ind(n+2) + "<content>",
			nb.ContentHTML,
			ind(n+2) + "</content>",
			ind(n+1) + "</notice>",
			ind(n) + "</notices>",
		}, nil
	case "details":
		d := block.Details
		lines := []string{
			ind(n) + "<details>",
			fmt.Sprintf("%s<summary>%s</summary>", ind(n+1), d.Summary),
			ind(n+1) + "<content>",
			"",
		}
		var blocks []string
		for _, sub := range d.Items {
			bl, err := renderBlock(sub, n+2, used)
			if err != nil {
				return nil, err
			}
			blocks = append(blocks, strings.Join(bl, "\n"))
		}
		lines = append(lines, strings.Join(blocks, "\n\n"))
		lines = append(lines, "", ind(n+1)+"</content>", ind(n)+"</details>")
		return lines, nil
	case "raw":
		return []string{block.Raw.HTML}, nil
	case "bar":
		b := block.Bar
		return []string{
			ind(n) + "<item>",
			fmt.Sprintf(`%s<bar-wrapper class="bg hollow %s">`, ind(n+1), b.Color),
			fmt.Sprintf(`%s<bar class="bg %s" style="width: %d%%;"><name><i class='%s' ></i> %s</name><per>%d</per></bar>`,
				ind(n+2), b.Color, b.Percent, b.Icon, b.Label, b.Percent),
			ind(n+1) + "</bar-wrapper>",
			ind(n) + "</item>",
		}, nil
	case "status":
		s := block.Status
		icon := s.Icon
		if icon == "" {
			icon = statusIcons[s.Status]
		}
		nameCls := ""
		if s.NameColor != "" {
			nameCls = fmt.Sprintf(` class="color %s"`, s.NameColor)
		}
		lines := []string{
			ind(n) + "<item>",
			fmt.Sprintf(`%s<pre-status><i class='%s'></i></pre-status>`, ind(n+1), icon),
			ind(n+1) + "<item-meta>",
			fmt.Sprintf("%s<name%s>%s</name>", ind(n+2), nameCls, s.Name),
			fmt.Sprintf("%s<detail>%s</detail>", ind(n+2), s.Detail),
		}
		if s.Note != "" {
			lines = append(lines, fmt.Sprintf("%s<note>%s</note>", ind(n+2), s.Note))
		}
		lines = append(lines, ind(n+1)+"</item-meta>")
		if len(s.Sources) == 0 && s.Checked == "" {
			lines = append(lines, ind(n+1)+"<tags>", ind(n+1)+"</tags>")
		} else {
			lines = append(lines, ind(n+1)+"<tags>")
			for _, src := range s.Sources {
				lines = append(lines, renderTag(src, n+2))
			}
			if s.Checked != "" {
				lines = append(lines, fmt.Sprintf(`%s<tag class="muted">checked %s</tag>`, ind(n+2), s.Checked))
			}
			lines = append(lines, ind(n+1)+"</tags>")
		}
		lines = append(lines, ind(n)+"</item>")
		return lines, nil
	}
	return nil, fmt.Errorf("unknown block type %q", block.Type)
}

// renderBoxTable renders a whole <box-table> at indent level n.
func renderBoxTable(table *Table, n int, used map[string]string) ([]string, error) {
	var attrs string
	switch {
	case table.Class != "" && table.ID != "" && table.ClassFirst:
		attrs = fmt.Sprintf(` class="%s" id="%s"`, table.Class, table.ID)
	case table.Class != "" && table.ID != "":
		attrs = fmt.Sprintf(` id="%s" class="%s"`, table.ID, table.Class)
	case table.Class != "":
		attrs = fmt.Sprintf(` class="%s"`, table.Class)
	case table.ID != "":
		attrs = fmt.Sprintf(` id="%s"`, table.ID)
	}

	lines := []string{
		fmt.Sprintf("%s<box-table%s>", ind(n), attrs),
		ind(n+1) + "<box-meta>",
		fmt.Sprintf("%s<name>%s</name>", ind(n+2), table.Name),
	}
	if table.HasBackToTop() {
		lines = append(lines, ind(n+2)+`<a href="#apps" class="button small hollow terminal"><i class='bx bx-arrow-to-top' ></i> Apps List</a>`)
	}
	lines = append(lines, ind(n+1)+"</box-meta>", ind(n+1)+"<items>", "")

	var blocks []string
	for _, b := range table.Items {
		bl, err := renderBlock(b, n+2, used)
		if err != nil {
			return nil, err
		}
		blocks = append(blocks, strings.Join(bl, "\n"))
	}
	lines = append(lines, strings.Join(blocks, "\n\n"))

	lines = append(lines, "", ind(n+1)+"</items>")
	if table.NotesHTML != nil {
		title := "Notes"
		if table.NotesTitle != nil {
			title = *table.NotesTitle
		}
		lines = append(lines,
			ind(n+1)+"<box-notes>",
			ind(n+2)+"<notes>")
		if title != "" {
			lines = append(lines, fmt.Sprintf("%s<h4>%s</h4>", ind(n+3), title))
		}
		lines = append(lines,
			*table.NotesHTML,
			ind(n+2)+"</notes>",
			ind(n+1)+"</box-notes>")
	}
	lines = append(lines, ind(n)+"</box-table>")
	return lines, nil
}

// renderTables renders all box-tables joined by a single blank line,
// enforcing global copy-box id uniqueness. No trailing newline.
func renderTables(tables []Table, n int) (string, error) {
	used := map[string]string{}
	var rendered []string
	for i := range tables {
		s, err := renderBoxTable(&tables[i], n, used)
		if err != nil {
			return "", err
		}
		rendered = append(rendered, strings.Join(s, "\n"))
	}
	return strings.Join(rendered, "\n\n"), nil
}

// renderTocItems renders the <li> lines of the Apps table-of-contents.
func renderTocItems(section *Section, tables []Table, n int) []string {
	var lines []string
	for _, link := range section.ExtraTocLinks {
		lines = append(lines, fmt.Sprintf("%s<li><i class='bxf bx-chevron-right'></i><a href=\"%s\">%s</a></li>", ind(n), link.Anchor, link.Label))
	}
	for _, t := range tables {
		label := t.TocLabel
		if label == "" {
			label = t.Name
		}
		lines = append(lines, fmt.Sprintf("%s<li><i class='bxf bx-chevron-right'></i><a href=\"#%s\">%s</a></li>", ind(n), t.ID, label))
	}
	return lines
}

// renderGallery renders a per-DE / per-distro-family expandable <details>
// block (summary + nested box-table + optional Screenshots section).
func renderGallery(g *GalleryBlock, n int, used map[string]string) ([]string, error) {
	lines := []string{
		ind(n) + "<details>",
		fmt.Sprintf("%s<summary><span><i class='bx bx-list-ul' ></i> %s</span></summary>", ind(n+1), g.Summary),
		ind(n+1) + "<content>",
	}
	tableLines, err := renderBoxTable(&g.Table, n+2, used)
	if err != nil {
		return nil, err
	}
	lines = append(lines, strings.Join(tableLines, "\n"))
	if len(g.Shots) > 0 || g.Video != nil {
		lines = append(lines, "",
			ind(n+2)+`<div class="divider"></div>`, "",
			fmt.Sprintf(`%s<h4 class="color neutron" style="padding-left: 10px;">Screenshots</h4>`, ind(n+2)), "")
		if g.Video != nil {
			v := g.Video
			lines = append(lines,
				fmt.Sprintf(`%s<video id="%s" controls preload="none" poster="%s" onclick="playVid('%s')">`, ind(n+2), v.ID, v.Poster, v.ID),
				fmt.Sprintf(`%s<source src="%s" type="%s">`, ind(n+3), v.Src, v.Type),
				ind(n+3)+v.Fallback,
				ind(n+2)+"</video>")
		}
		for _, s := range g.Shots {
			lines = append(lines, fmt.Sprintf(`%s<img loading="lazy" decoding="async"%s class="%s" src="%s" alt="%s">`, ind(n+2), imgAttrs(s.Src), s.Class, s.Src, s.Alt))
		}
		lines = append(lines, "")
		lines = append(lines, ind(n+1)+"</content>")
	} else {
		lines = append(lines, ind(n+1)+"</content>")
	}
	lines = append(lines, ind(n)+"</details>")
	return lines, nil
}

// renderBody renders a whole generated section body (tables, galleries,
// notices, raw blocks) at indent level n, blocks joined by one blank line.
func renderBody(blocks []BodyBlock, n int) (string, error) {
	used := map[string]string{}
	var rendered []string
	for _, b := range blocks {
		var lines []string
		var err error
		switch b.Type {
		case "table":
			lines, err = renderBoxTable(b.Table, n, used)
		case "gallery":
			lines, err = renderGallery(b.Gallery, n, used)
		case "notice":
			lines, err = renderBlock(Block{Type: "notice", Notice: b.Notice}, n, used)
		case "raw":
			lines = []string{b.Raw.HTML}
		default:
			err = fmt.Errorf("unknown body block type %q", b.Type)
		}
		if err != nil {
			return "", err
		}
		rendered = append(rendered, strings.Join(lines, "\n"))
	}
	return strings.Join(rendered, "\n\n"), nil
}
