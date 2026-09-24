package main

// render.go — render the JSON data files to the site's HTML components.
//
// Component map (styles live in include/yotld/css/site.css):
//
//	table            <section class="shelf">  header + .shelf-grid (+ notes)
//	  all-bar table  .shelf--ease    readiness ladder (tiers from the scale) + task cards
//	  status table   .shelf--status  feature status cards with a summary bar
//	app entry        <article class="pkg">   icon, badges, traits line, actions (+ copy-command button)
//	heading          <h4 class="shelf-sub">
//	divider          <hr class="shelf-rule">
//	notice           <aside class="callout">
//	details          <details class="fold">
//	gallery          <details class="gallery"> screenshot strip + nested shelf
//
// See tools/README.md and data/README.md for the schema.

import (
	"fmt"
	"html"
	"regexp"
	"sort"
	"strings"
)

const indentUnit = "    "

// palette is the set of legacy colour names the data files use. Each maps to
// a theme hue token (see paletteHue); the names are part of the data contract.
var palette = []string{"winblows", "terminal", "halt", "firefox", "loonix", "nebula", "neutron"}

// paletteHue maps a palette name to the theme hue it renders as. "neutron"
// is the neutral (no tint).
var paletteHue = map[string]string{
	"winblows": "blue",
	"terminal": "green",
	"halt":     "red",
	"firefox":  "orange",
	"loonix":   "yellow",
	"nebula":   "purple",
	"neutron":  "",
}

// statusIcons maps a status enum value to its icon class.
var statusIcons = map[string]string{
	"works":   "bxf bx-check-circle",
	"partial": "bxf bx-circle-half",
	"dev":     "bxf bx-hard-hat",
	"broken":  "bxf bx-x-circle",
}

// statusOrder and statusLabels drive the feature-status summary and legend.
var statusOrder = []string{"works", "partial", "dev", "broken"}

var statusLabels = map[string]string{
	"works":   "Fully works",
	"partial": "Works, needs more development",
	"dev":     "Under active development",
	"broken":  "Doesn't work",
}

// badgeDef is a recognised rating tag rendered as a badge instead of a chip.
type badgeDef struct {
	kind, label, icon, flag, hint string
}

// badges maps exact tag texts (see data/README.md, "Recognized status tag
// texts") to their badge rendering. Order of appearance follows the data.
var badges = map[string]badgeDef{
	"HIGHLY RECOMMENDED": {"rec-high", "Highly recommended", "bxf bx-star", "rec", "A great experience"},
	"RECOMMENDED":        {"rec", "Recommended", "bxf bx-star", "rec", "A great experience"},
	"Mike's Pick":        {"pick", "Mike's pick", "bxf bx-badge-check", "pick", "What Mike uses"},
	"ADVANCED":           {"adv", "Advanced", "bxf bx-alert-triangle", "", "For advanced users"},
	"ALPHA STATUS":       {"alpha", "Alpha", "bxf bx-flask-round", "", "Unstable or feature incomplete"},
	"BETA STATUS":        {"beta", "Beta", "bxf bx-flask-round", "", "Mostly stable, feature incomplete"},
	"NOT RECOMMENDED":    {"not", "Not recommended", "bxf bx-alert-triangle", "", "A poor experience"},
}

func ind(n int) string { return strings.Repeat(indentUnit, n) }

var nonAlnum = regexp.MustCompile(`[^a-z0-9]+`)

// slugify derives a copy-box slug from an app name.
func slugify(name string) string {
	return strings.Trim(nonAlnum.ReplaceAllString(strings.ToLower(name), "-"), "-")
}

// attr escapes a value for a double-quoted HTML attribute.
func attr(s string) string {
	return strings.NewReplacer(`&`, "&amp;", `"`, "&quot;", `<`, "&lt;", `>`, "&gt;").Replace(s)
}

var tagRe = regexp.MustCompile(`<[^>]*>`)

// plain reduces an HTML fragment to its text: tags stripped, entities
// decoded, whitespace collapsed (for aria labels and emptiness checks; pass
// the result through attr() before putting it in an attribute).
func plain(s string) string {
	return strings.Join(strings.Fields(html.UnescapeString(tagRe.ReplaceAllString(s, " "))), " ")
}

// copyBoxID is the copy button's element id. An explicit full "copy_id"
// wins; otherwise "flatpak-<slug>" for Flatpak installs and "cmd-<slug>"
// for other commands (slug: explicit, or derived from the name).
func copyBoxID(item *AppItem) string {
	if item.CopyID != "" {
		return item.CopyID
	}
	slug := item.Slug
	if slug == "" {
		slug = slugify(item.Name)
	}
	if item.FlatpakID == "" {
		return "cmd-" + slug
	}
	return "flatpak-" + slug
}

// copyCommand is the command text (default: flathub install command).
func copyCommand(item *AppItem) string {
	if item.Command != "" {
		return item.Command
	}
	return "flatpak install flathub " + item.FlatpakID
}

func toneAttr(tone string) string {
	if tone == "" {
		return ""
	}
	return fmt.Sprintf(` data-tone="%s"`, tone)
}

func iconTag(icon string) string {
	if icon == "" {
		return ""
	}
	return fmt.Sprintf(`<i class='%s' aria-hidden="true"></i>`, icon)
}

func imgTag(src, class string) string {
	return fmt.Sprintf(`<img loading="lazy" decoding="async"%s class="%s" alt="" src="%s">`, imgAttrs(src), class, src)
}

// renderChip renders one status source (a link chip) or plain chip <li>.
func renderChip(tag Tag, n int) string {
	text := strings.TrimSpace(tag.Text)
	inner := iconTag(tag.Icon) + text
	if tag.Href != "" {
		return fmt.Sprintf(`%s<li class="chip chip-link"><a href="%s" target="_blank" rel="noopener">%s</a></li>`, ind(n), attr(tag.Href), inner)
	}
	return fmt.Sprintf(`%s<li class="chip">%s</li>`, ind(n), inner)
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

// renderItem renders one app / desktop / distro / resource entry as a
// <article class="pkg"> tile at indent level n. Rating tags become badges;
// every other tag joins one quiet traits line, except tags flagged
// "caution", which get their own warning line. The install command is
// carried by the copy button (data-command), not printed on every tile.
func renderItem(item *AppItem, n int, used map[string]string) ([]string, error) {
	var lines []string
	add := func(s string) { lines = append(lines, s) }

	var badgeLines, traits, cautions []string
	flags := map[string]bool{}
	for _, tag := range item.Tags {
		text := strings.TrimSpace(tag.Text)
		if b, ok := badges[text]; ok {
			badgeLines = append(badgeLines, fmt.Sprintf(`%s<li class="badge badge-%s" title="%s">%s%s</li>`, ind(n+2), b.kind, b.hint, iconTag(b.icon), b.label))
			if b.flag != "" {
				flags[b.flag] = true
			}
			continue
		}
		if tag.Href != "" {
			text = fmt.Sprintf(`<a href="%s" target="_blank" rel="noopener">%s</a>`, attr(tag.Href), text)
		}
		if tag.Caution {
			cautions = append(cautions, text)
		} else {
			traits = append(traits, text)
		}
	}
	box := item.CopyBox
	wired := box == nil && (item.FlatpakID != "" || item.Command != "")
	if wired && item.FlatpakID != "" {
		flags["flatpak"] = true
	}

	cls := "pkg"
	if item.Preview != "" {
		cls += " pkg--showcase"
	}
	var flagList []string
	// data-flags drive the Apps filter buttons (site.js)
	for _, f := range []string{"rec", "pick", "flatpak"} {
		if flags[f] {
			flagList = append(flagList, f)
		}
	}
	flagAttr := ""
	if len(flagList) > 0 {
		flagAttr = fmt.Sprintf(` data-flags="%s"`, strings.Join(flagList, " "))
	}
	add(fmt.Sprintf(`%s<article class="%s"%s>`, ind(n), cls, flagAttr))

	if item.Preview != "" {
		add(fmt.Sprintf(`%s<figure class="pkg-shot"><img loading="lazy" decoding="async"%s alt="%s desktop screenshot" src="%s"></figure>`,
			ind(n+1), imgAttrs(item.Preview), attr(item.Name), item.Preview))
	}

	// identity row: main icon (distro rows carry the distro logo in icon2 and
	// the desktop's icon in icon), name, one-line detail
	mainIcon := item.Icon
	if item.Icon2 != "" {
		mainIcon = item.Icon2
	}
	add(ind(n+1) + `<div class="pkg-top">`)
	if mainIcon != "" {
		add(ind(n+2) + imgTag(mainIcon, "pkg-icon"))
	}
	add(ind(n+2) + `<div class="pkg-id">`)
	add(fmt.Sprintf(`%s<h4 class="pkg-name">%s</h4>`, ind(n+3), item.Name))
	add(fmt.Sprintf(`%s<p class="pkg-detail">%s</p>`, ind(n+3), item.Detail))
	add(ind(n+2) + `</div>`)
	add(ind(n+1) + `</div>`)

	if len(badgeLines) > 0 {
		add(ind(n+1) + `<ul class="badges">`)
		lines = append(lines, badgeLines...)
		add(ind(n+1) + `</ul>`)
	}
	if item.PreX != "" {
		deIcon := ""
		if item.Icon2 != "" && item.Icon != "" {
			deIcon = imgTag(item.Icon, "pkg-de-icon")
		}
		add(fmt.Sprintf(`%s<p class="pkg-de">%s<span>%s</span></p>`, ind(n+1), deIcon, item.PreX))
	}
	if item.Description != nil {
		add(fmt.Sprintf(`%s<p class="pkg-desc">%s</p>`, ind(n+1), *item.Description))
	}
	if len(traits) > 0 {
		add(fmt.Sprintf(`%s<p class="pkg-traits">%s</p>`, ind(n+1), strings.Join(traits, ", ")))
	}
	if len(cautions) > 0 {
		add(fmt.Sprintf(`%s<p class="pkg-warn"><i class='bx bx-alert-circle' aria-hidden="true"></i>%s</p>`, ind(n+1), strings.Join(cautions, ", ")))
	}

	// actions: Install / Launch, Website, copy-command
	var actions []string
	inst := item.Install
	switch {
	case inst == nil:
		if item.FlatpakID != "" && box == nil {
			actions = append(actions, fmt.Sprintf(`<a href="appstream://%s" class="btn btn-sm btn-primary">Install</a>`, item.FlatpakID))
		}
	case inst.State == "unavailable":
		// no install path; the note below says how to get it
	case inst.Href != "":
		label := inst.Label
		if label == "" {
			label = "Install"
		}
		actions = append(actions, fmt.Sprintf(`<a href="%s" class="btn btn-sm btn-primary" target="_blank" rel="noopener">%s</a>`, attr(inst.Href), label))
	case item.FlatpakID != "":
		actions = append(actions, fmt.Sprintf(`<a href="appstream://%s" class="btn btn-sm btn-primary">Install</a>`, item.FlatpakID))
	default:
		return nil, fmt.Errorf("install button without href or flatpak_id (item %q)", item.Name)
	}
	hasInstall := len(actions) > 0
	label := item.WebsiteText
	if label == "" {
		label = "Website"
	}
	if item.Website != nil && *item.Website != "" {
		actions = append(actions, fmt.Sprintf(`<a href="%s" class="btn btn-sm" target="_blank" rel="noopener">%s</a>`, attr(*item.Website), label))
	}
	if wired {
		cid := copyBoxID(item)
		if err := registerID(used, cid, item.Name); err != nil {
			return nil, err
		}
		cmd := copyCommand(item)
		actions = append(actions, fmt.Sprintf(`<button type="button" class="btn btn-sm cmd-copy" id="%s" data-command="%s" title="Copy: %s" aria-label="Copy the install command for %s: %s"><i class='bx bx-terminal' aria-hidden="true"></i></button>`,
			cid, attr(cmd), attr(cmd), attr(item.Name), attr(cmd)))
	} else if box != nil {
		if box.State != "unavailable" {
			return nil, fmt.Errorf("copy_box.state must be 'unavailable' (item %q)", item.Name)
		}
		// "how to get it" hint, only when there's no install button to say it
		if !hasInstall && !strings.EqualFold(strings.TrimSpace(box.Value), "flatpak unavailable") {
			add(fmt.Sprintf(`%s<p class="pkg-note"><i class='bx bx-info-circle' aria-hidden="true"></i>%s</p>`, ind(n+1), box.Value))
		}
	}
	if len(actions) > 0 {
		add(fmt.Sprintf(`%s<div class="pkg-actions">%s</div>`, ind(n+1), strings.Join(actions, "")))
	}

	add(ind(n) + "</article>")
	return lines, nil
}

// countApps counts app entries, including those nested in details groups.
func countApps(blocks []Block) int {
	n := 0
	walkApps(blocks, func(*AppItem) { n++ })
	return n
}

// renderBlock renders one items[]-level block to a list of lines.
func renderBlock(block Block, n int, used map[string]string) ([]string, error) {
	switch block.Type {
	case "app":
		return renderItem(block.App, n, used)
	case "heading":
		h := block.Heading
		var lines []string
		if h.Divider {
			lines = append(lines, ind(n)+`<hr class="shelf-rule">`)
		}
		lines = append(lines, fmt.Sprintf(`%s<h4 class="shelf-sub">%s</h4>`, ind(n), h.Text))
		return lines, nil
	case "divider":
		return []string{ind(n) + `<hr class="shelf-rule">`}, nil
	case "notice":
		nb := block.Notice
		return []string{
			fmt.Sprintf(`%s<aside class="callout" data-tone="%s">`, ind(n), nb.Style),
			fmt.Sprintf(`%s<p class="callout-title">%s</p>`, ind(n+1), strings.TrimSpace(nb.HeadingHTML)),
			ind(n+1) + `<div class="callout-body">`,
			nb.ContentHTML,
			ind(n+1) + `</div>`,
			ind(n) + `</aside>`,
		}, nil
	case "details":
		d := block.Details
		lines := []string{
			ind(n) + `<details class="fold">`,
			fmt.Sprintf(`%s<summary><span class="fold-label">%s</span><span class="fold-count">%d</span></summary>`, ind(n+1), d.Summary, countApps(d.Items)),
			ind(n+1) + `<div class="shelf-grid">`,
		}
		for _, sub := range d.Items {
			bl, err := renderBlock(sub, n+2, used)
			if err != nil {
				return nil, err
			}
			lines = append(lines, bl...)
		}
		lines = append(lines, ind(n+1)+"</div>", ind(n)+"</details>")
		return lines, nil
	case "raw":
		return []string{block.Raw.HTML}, nil
	case "bar":
		return renderTask(block.Bar, &Table{}, n), nil
	case "status":
		return renderStatus(block.Status, n), nil
	}
	return nil, fmt.Errorf("unknown block type %q", block.Type)
}

// easeTier returns the readiness tier (index into scale) for a percent:
// the tier with the highest minimum value that the percent reaches.
func easeTier(scale []ChartTick, percent int) int {
	best := -1
	for i, t := range scale {
		if percent >= t.Value && (best < 0 || t.Value > scale[best].Value) {
			best = i
		}
	}
	return best
}

func easeAnchor(label string) string { return "ease-" + slugify(label) }

// joinOr joins labels as "A", "A or B", "A, B, or C".
func joinOr(v []string) string {
	switch len(v) {
	case 0:
		return ""
	case 1:
		return v[0]
	case 2:
		return v[0] + " or " + v[1]
	}
	return strings.Join(v[:len(v)-1], ", ") + ", or " + v[len(v)-1]
}

// renderTask renders one ease item as a task card: tier badge, app
// availability (from the legend), what to know, and app-category links.
func renderTask(b *BarBlock, t *Table, n int) []string {
	tierHTML, tone := "", ""
	if i := easeTier(t.Scale, b.Percent); i >= 0 {
		tk := t.Scale[i]
		tone = paletteHue[tk.Color]
		tierHTML = fmt.Sprintf(`<span class="tier-badge">%s%s</span>`, iconTag(tk.Icon), tk.Label)
	}
	lines := []string{
		fmt.Sprintf(`%s<article class="task" id="%s"%s>`, ind(n), easeAnchor(b.Label), toneAttr(tone)),
		fmt.Sprintf(`%s<div class="task-top">%s<h4 class="task-name">%s</h4>%s</div>`, ind(n+1), iconTag(b.Icon), b.Label, tierHTML),
	}
	for _, l := range t.Legend {
		if l.Color == b.Color {
			lines = append(lines, fmt.Sprintf(`%s<p class="task-avail">%s%s</p>`, ind(n+1), iconTag(l.Icon), l.Label))
		}
	}
	if b.Note != "" {
		lines = append(lines, fmt.Sprintf(`%s<p class="task-note">%s</p>`, ind(n+1), b.Note))
	}
	if len(b.Links) > 0 {
		var links []string
		for _, l := range b.Links {
			links = append(links, fmt.Sprintf(`<li><a href="%s">%s</a></li>`, l.Href, l.Text))
		}
		lines = append(lines, fmt.Sprintf(`%s<ul class="task-links" aria-label="Apps for %s">%s</ul>`, ind(n+1), attr(plain(b.Label)), strings.Join(links, "")))
	}
	return append(lines, ind(n)+`</article>`)
}

// formatChecked renders a YYYY-MM stamp as "Aug 2026".
func formatChecked(stamp string) string {
	months := []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}
	var y, m int
	if _, err := fmt.Sscanf(stamp, "%d-%d", &y, &m); err != nil || m < 1 || m > 12 {
		return stamp
	}
	return fmt.Sprintf("%s %d", months[m-1], y)
}

// renderStatus renders one feature-status row.
func renderStatus(s *StatusBlock, n int) []string {
	icon := s.Icon
	if icon == "" {
		icon = statusIcons[s.Status]
	}
	statusAttr := ""
	if s.Status != "" {
		statusAttr = fmt.Sprintf(` data-status="%s"`, s.Status)
	}
	label := statusLabels[s.Status]
	lines := []string{
		fmt.Sprintf(`%s<li class="status-row"%s>`, ind(n), statusAttr),
		fmt.Sprintf(`%s<i class='%s status-icon' aria-hidden="true"></i>`, ind(n+1), icon),
		ind(n+1) + `<div class="status-body">`,
		fmt.Sprintf(`%s<h5 class="status-name">%s</h5>`, ind(n+2), s.Name),
		fmt.Sprintf(`%s<p class="status-detail">%s</p>`, ind(n+2), s.Detail),
	}
	if label != "" {
		lines = append(lines, fmt.Sprintf(`%s<p class="sr-only">%s</p>`, ind(n+2), label))
	}
	if s.Note != "" {
		lines = append(lines, fmt.Sprintf(`%s<p class="status-note">%s</p>`, ind(n+2), s.Note))
	}
	if len(s.Sources) > 0 || s.Checked != "" {
		lines = append(lines, ind(n+2)+`<ul class="chips status-meta">`)
		for _, src := range s.Sources {
			lines = append(lines, renderChip(src, n+3))
		}
		if s.Checked != "" {
			lines = append(lines, fmt.Sprintf(`%s<li class="checked">Checked <time datetime="%s">%s</time></li>`, ind(n+3), s.Checked, formatChecked(s.Checked)))
		}
		lines = append(lines, ind(n+2)+`</ul>`)
	}
	lines = append(lines, ind(n+1)+`</div>`, ind(n)+`</li>`)
	return lines
}

// tableKind classifies a table by its items: "ease" (all bars), "status"
// (has status rows) or "" (entries).
func tableKind(t *Table) string {
	bars, statuses := 0, 0
	for _, b := range t.Items {
		switch b.Type {
		case "bar":
			bars++
		case "status":
			statuses++
		}
	}
	switch {
	case bars > 0 && bars == len(t.Items):
		return "ease"
	case statuses > 0:
		return "status"
	}
	return ""
}

// renderBoxTable renders a whole table as a <section class="shelf"> at
// indent level n. (Name kept from the box-table era for the build API.)
func renderBoxTable(table *Table, n int, used map[string]string) ([]string, error) {
	kind := tableKind(table)
	classes := []string{"shelf"}
	if kind != "" {
		classes = append(classes, "shelf--"+kind)
	}
	for _, c := range strings.Fields(table.Class) {
		if _, isPalette := paletteHue[c]; !isPalette {
			classes = append(classes, "shelf--"+c)
		}
	}
	attrs := fmt.Sprintf(` class="%s"`, strings.Join(classes, " "))
	titleID := ""
	if table.ID != "" {
		titleID = table.ID + "-title"
		attrs = fmt.Sprintf(` id="%s"%s aria-labelledby="%s"`, table.ID, attrs, titleID)
	} else {
		attrs += fmt.Sprintf(` aria-label="%s"`, attr(plain(table.Name)))
	}

	lines := []string{
		fmt.Sprintf("%s<section%s>", ind(n), attrs),
		ind(n+1) + `<header class="shelf-head">`,
	}
	idAttr := ""
	if titleID != "" {
		idAttr = fmt.Sprintf(` id="%s"`, titleID)
	}
	lines = append(lines, fmt.Sprintf(`%s<h3 class="shelf-title"%s>%s%s</h3>`, ind(n+2), idAttr, iconTag(table.Icon), table.Name))
	if table.HasBackToTop() {
		count := countApps(table.Items)
		lines = append(lines,
			fmt.Sprintf(`%s<p class="shelf-count">%d apps</p>`, ind(n+2), count),
			ind(n+2)+`<a href="#apps" class="shelf-back"><i class='bx bx-grid' aria-hidden="true"></i>All categories</a>`)
	}
	lines = append(lines, ind(n+1)+"</header>")

	var body []string
	var err error
	switch kind {
	case "ease":
		body = renderEaseBody(table, n+1)
	case "status":
		body = renderStatusBody(table, n+1)
	default:
		body, err = renderGrid(table.Items, n+1, used)
	}
	if err != nil {
		return nil, err
	}
	lines = append(lines, body...)

	if table.NotesHTML != nil && plain(*table.NotesHTML) != "" {
		title := "Notes"
		if table.NotesTitle != nil {
			title = *table.NotesTitle
		}
		lines = append(lines, ind(n+1)+`<div class="shelf-notes">`)
		if title != "" {
			lines = append(lines, fmt.Sprintf("%s<h4 class=\"shelf-notes-title\">%s</h4>", ind(n+2), title))
		}
		lines = append(lines, *table.NotesHTML, ind(n+1)+"</div>")
	}
	lines = append(lines, ind(n)+"</section>")
	return lines, nil
}

// renderGrid renders entry blocks into a .shelf-grid.
func renderGrid(items []Block, n int, used map[string]string) ([]string, error) {
	lines := []string{ind(n) + `<div class="shelf-grid">`}
	for _, b := range items {
		bl, err := renderBlock(b, n+1, used)
		if err != nil {
			return nil, err
		}
		lines = append(lines, bl...)
	}
	return append(lines, ind(n)+`</div>`), nil
}

// renderEaseBody renders the readiness overview: a ladder of the tiers that
// have tasks (best first, each task on its rung), a line naming the tiers
// nothing landed in, then one card per task, best tier first.
func renderEaseBody(t *Table, n int) []string {
	order := make([]int, len(t.Scale))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool { return t.Scale[order[a]].Value > t.Scale[order[b]].Value })
	byTier := map[int][]*BarBlock{}
	for _, b := range t.Items {
		i := easeTier(t.Scale, b.Bar.Percent)
		byTier[i] = append(byTier[i], b.Bar)
	}

	lines := []string{ind(n) + `<div class="ease">`}
	if len(t.Scale) > 0 {
		var empty []string
		lines = append(lines, ind(n+1)+`<ol class="ladder" aria-label="Readiness, best first">`)
		for _, i := range order {
			tk := t.Scale[i]
			tasks := byTier[i]
			if len(tasks) == 0 {
				empty = append(empty, tk.Label)
				continue
			}
			lines = append(lines,
				fmt.Sprintf(`%s<li class="rung"%s>`, ind(n+2), toneAttr(paletteHue[tk.Color])),
				fmt.Sprintf(`%s<p class="rung-head">%s<span class="rung-name">%s</span><span class="rung-n">%d</span></p>`, ind(n+3), iconTag(tk.Icon), tk.Label, len(tasks)))
			if tk.Detail != "" {
				lines = append(lines, fmt.Sprintf(`%s<p class="rung-detail">%s</p>`, ind(n+3), tk.Detail))
			}
			var items []string
			for _, b := range tasks {
				label := b.Short
				if label == "" {
					label = b.Label
				}
				items = append(items, fmt.Sprintf(`<li><a href="#%s">%s%s</a></li>`, easeAnchor(b.Label), iconTag(b.Icon), label))
			}
			lines = append(lines, fmt.Sprintf(`%s<ul class="rung-tasks">%s</ul>`, ind(n+3), strings.Join(items, "")), ind(n+2)+`</li>`)
		}
		lines = append(lines, ind(n+1)+`</ol>`)
		// empty tiers collapse into one reassuring line instead of empty columns
		if len(empty) > 0 {
			lines = append(lines, fmt.Sprintf(`%s<p class="ladder-empty"><i class='bx bx-check-circle' aria-hidden="true"></i>Nothing is rated %s.</p>`, ind(n+1), joinOr(empty)))
		}
	}
	lines = append(lines, ind(n+1)+`<div class="tasks">`)
	for _, i := range order {
		for _, b := range byTier[i] {
			lines = append(lines, renderTask(b, t, n+2)...)
		}
	}
	if len(t.Scale) == 0 {
		for _, b := range t.Items {
			lines = append(lines, renderTask(b.Bar, t, n+2)...)
		}
	}
	lines = append(lines, ind(n+1)+`</div>`)
	return append(lines, ind(n)+`</div>`)
}

// renderStatusBody renders the feature board: a part-to-whole summary bar
// with legend, then one group per heading.
func renderStatusBody(t *Table, n int) []string {
	counts := map[string]int{}
	total := 0
	for _, b := range t.Items {
		if b.Type == "status" {
			counts[b.Status.Status]++
			total++
		}
	}
	var aria []string
	for _, s := range statusOrder {
		if counts[s] > 0 {
			aria = append(aria, fmt.Sprintf("%d %s", counts[s], strings.ToLower(statusLabels[s])))
		}
	}
	lines := []string{
		ind(n) + `<div class="status-summary">`,
		fmt.Sprintf(`%s<p class="status-hero"><span class="status-hero-n">%d</span> of %d tracked features fully work on Linux today</p>`, ind(n+1), counts["works"], total),
		fmt.Sprintf(`%s<div class="status-bar" role="img" aria-label="%s">`, ind(n+1), attr(strings.Join(aria, ", "))),
	}
	for _, s := range statusOrder {
		if counts[s] > 0 {
			lines = append(lines, fmt.Sprintf(`%s<span class="status-seg" data-status="%s" style="flex-grow: %d" title="%s: %d"></span>`, ind(n+2), s, counts[s], statusLabels[s], counts[s]))
		}
	}
	lines = append(lines, ind(n+1)+`</div>`, ind(n+1)+`<ul class="status-legend">`)
	for _, s := range statusOrder {
		if counts[s] > 0 {
			lines = append(lines, fmt.Sprintf(`%s<li data-status="%s"><i class='%s' aria-hidden="true"></i>%s<b>%d</b></li>`, ind(n+2), s, statusIcons[s], statusLabels[s], counts[s]))
		}
	}
	lines = append(lines, ind(n+1)+`</ul>`, ind(n)+`</div>`, ind(n)+`<div class="status-groups">`)

	open := false
	closeGroup := func() {
		if open {
			lines = append(lines, ind(n+2)+`</ul>`, ind(n+1)+`</section>`)
			open = false
		}
	}
	for i, b := range t.Items {
		switch b.Type {
		case "heading":
			closeGroup()
			// the group's status is that of its first row
			status := ""
			for _, nb := range t.Items[i+1:] {
				if nb.Type == "status" {
					status = nb.Status.Status
					break
				}
			}
			lines = append(lines,
				fmt.Sprintf(`%s<section class="status-group" data-status="%s">`, ind(n+1), status),
				fmt.Sprintf(`%s<h4 class="status-group-title">%s%s</h4>`, ind(n+2), iconTag(statusIcons[status]), b.Heading.Text),
				ind(n+2)+`<ul class="status-list">`)
			open = true
		case "status":
			if !open {
				lines = append(lines, ind(n+1)+`<section class="status-group">`, ind(n+2)+`<ul class="status-list">`)
				open = true
			}
			lines = append(lines, renderStatus(b.Status, n+3)...)
		}
	}
	closeGroup()
	return append(lines, ind(n)+`</div>`)
}

// renderTables renders all tables joined by a single blank line,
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

// renderTocItems renders the Apps category strip (sticky, scrollable):
// one chip per table (icon, short label, entry count) plus any extra links.
func renderTocItems(section *Section, tables []Table, n int) []string {
	var lines []string
	for _, t := range tables {
		label := t.TocLabel
		if label == "" {
			label = t.Name
		}
		icon := t.Icon
		if icon == "" {
			icon = "bx bx-grid"
		}
		lines = append(lines, fmt.Sprintf(`%s<li><a class="cat" href="#%s">%s<span class="cat-name">%s</span><span class="cat-n">%d</span></a></li>`, ind(n), t.ID, iconTag(icon), label, countApps(t.Items)))
	}
	for _, link := range section.ExtraTocLinks {
		icon := link.Icon
		if icon == "" {
			icon = "bx bx-link"
		}
		lines = append(lines, fmt.Sprintf(`%s<li><a class="cat" href="%s">%s<span class="cat-name">%s</span></a></li>`, ind(n), link.Anchor, iconTag(icon), link.Label))
	}
	return lines
}

// renderNavItems renders the Apps categories for the sidebar sub-list.
func renderNavItems(tables []Table, n int) []string {
	var lines []string
	for _, t := range tables {
		label := t.TocLabel
		if label == "" {
			label = t.Name
		}
		lines = append(lines, fmt.Sprintf(`%s<li><a href="#%s">%s</a></li>`, ind(n), t.ID, label))
	}
	return lines
}

// renderGallery renders a per-DE / per-distro-family expandable block:
// summary, screenshot strip (video first), then the nested table.
func renderGallery(g *GalleryBlock, n int, used map[string]string) ([]string, error) {
	var meta []string
	if c := countApps(g.Table.Items); c > 0 {
		noun := "distros"
		if c == 1 {
			noun = "distro"
		}
		meta = append(meta, fmt.Sprintf("%d %s", c, noun))
	}
	if len(g.Shots) > 0 {
		noun := "screenshots"
		if len(g.Shots) == 1 {
			noun = "screenshot"
		}
		meta = append(meta, fmt.Sprintf("%d %s", len(g.Shots), noun))
	}
	if g.Video != nil {
		meta = append(meta, "video")
	}
	lines := []string{
		ind(n) + `<details class="gallery">`,
		fmt.Sprintf(`%s<summary><span class="gallery-title">%s</span><span class="gallery-meta">%s</span></summary>`, ind(n+1), g.Summary, strings.Join(meta, ", ")),
		ind(n+1) + `<div class="gallery-body">`,
	}
	if len(g.Shots) > 0 || g.Video != nil {
		lines = append(lines, fmt.Sprintf(`%s<div class="shots" aria-label="%s screenshots">`, ind(n+2), attr(g.Summary)))
		if g.Video != nil {
			v := g.Video
			lines = append(lines,
				fmt.Sprintf(`%s<video class="shot shot-video" id="%s" controls preload="none" poster="%s">`, ind(n+3), v.ID, v.Poster),
				fmt.Sprintf(`%s<source src="%s" type="%s">`, ind(n+4), v.Src, v.Type),
				ind(n+4)+v.Fallback,
				ind(n+3)+"</video>")
		}
		for _, s := range g.Shots {
			lines = append(lines, fmt.Sprintf(`%s<a class="shot" href="%s" target="_blank" rel="noopener"><img loading="lazy" decoding="async"%s src="%s" alt="%s"></a>`,
				ind(n+3), s.Src, imgAttrs(s.Src), s.Src, attr(s.Alt)))
		}
		lines = append(lines, ind(n+2)+`</div>`)
	}
	tableLines, err := renderBoxTable(&g.Table, n+2, used)
	if err != nil {
		return nil, err
	}
	lines = append(lines, tableLines...)
	lines = append(lines, ind(n+1)+`</div>`, ind(n)+`</details>`)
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
