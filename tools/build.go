package main

// build.go — load and validate all data, render it, splice the HTML into
// index.html between the GENERATED marker pairs, stamp data-derived stats
// and the "Updated" date, and validate the whole page before writing.
//
// Every mode assembles the complete page in memory with the same code
// (assemblePage), so `build --check` and `build --round-trip` see exactly
// what `build` would write.
//
// Marker pairs owned by the build (each must appear exactly once):
//
//	GENERATED:APPS-TOC  Apps category strip       GENERATED:APPS-NAV  sidebar categories
//	GENERATED:APPS      Apps tables               GENERATED:GAMING-APPS  gaming-apps tables
//	plus one pair per body region in regionDefs (state, gaming, desktops, …)

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var (
	markerTOC    = [2]string{"<!-- GENERATED:APPS-TOC:BEGIN -->", "<!-- GENERATED:APPS-TOC:END -->"}
	markerApps   = [2]string{"<!-- GENERATED:APPS:BEGIN -->", "<!-- GENERATED:APPS:END -->"}
	markerGaming = [2]string{"<!-- GENERATED:GAMING-APPS:BEGIN -->", "<!-- GENERATED:GAMING-APPS:END -->"}
	markerNav    = [2]string{"<!-- GENERATED:APPS-NAV:BEGIN -->", "<!-- GENERATED:APPS-NAV:END -->"}
)

// spliceRegion replaces the lines strictly between the begin/end marker
// lines. Marker lines keep their position and indentation; everything outside
// the pair is preserved byte-for-byte. Fails loudly if the pair is missing,
// duplicated, or unbalanced.
func spliceRegion(text, begin, end, newContent string) (string, error) {
	lines := strings.Split(text, "\n")
	var begins, ends []int
	for i, l := range lines {
		switch strings.TrimSpace(l) {
		case begin:
			begins = append(begins, i)
		case end:
			ends = append(ends, i)
		}
	}
	if len(begins) != 1 || len(ends) != 1 {
		return "", fmt.Errorf("marker pair %s .. %s found %d/%d times — refusing to splice", begin, end, len(begins), len(ends))
	}
	b, e := begins[0], ends[0]
	if e <= b {
		return "", fmt.Errorf("marker pair %s .. %s is unbalanced (end before begin)", begin, end)
	}
	return strings.Join(lines[:b+1], "\n") + "\n" + newContent + "\n" + strings.Join(lines[e:], "\n"), nil
}

// spliceIntoIndex splices the Apps tables and category strip into index.html.
func spliceIntoIndex(sectionHTML, tocHTML, indexText string) (string, error) {
	out, err := spliceRegion(indexText, markerTOC[0], markerTOC[1], tocHTML)
	if err != nil {
		return "", err
	}
	return spliceRegion(out, markerApps[0], markerApps[1], sectionHTML)
}

// ---------- loading + validating all data ----------

// loadedRegion is one body region (state, gaming, desktops, …) and its blocks.
type loadedRegion struct {
	def     regionDef
	section *Section
	blocks  []BodyBlock
}

// site is every data directory, loaded.
type site struct {
	root          string
	appsSection   *Section
	apps          []Table
	gamingSection *Section
	gaming        []Table
	regions       []loadedRegion
}

// loadSite loads every data directory. Any load error is fatal: a data file
// that doesn't parse must never be silently skipped.
func loadSite(root string) (*site, error) {
	s := &site{root: root}
	var err error
	if s.appsSection, s.apps, err = loadSection(filepath.Join(root, "data", "apps")); err != nil {
		return nil, err
	}
	if s.gamingSection, s.gaming, err = loadSection(filepath.Join(root, "data", "gaming-apps")); err != nil {
		return nil, err
	}
	for _, def := range regionDefs {
		dir := filepath.Join(root, "data", def.name)
		if _, err := os.Stat(filepath.Join(dir, "_section.json")); err != nil {
			return nil, fmt.Errorf("data/%s/_section.json: %w", def.name, err)
		}
		sec, blocks, err := loadBody(dir)
		if err != nil {
			return nil, err
		}
		s.regions = append(s.regions, loadedRegion{def, sec, blocks})
	}
	return s, nil
}

// report is one titled group of violations.
type report struct {
	title    string
	problems []string
}

// validateSite runs every data-level check, grouped for display. Each check
// runs exactly once: per-table schema here, id uniqueness once site-wide.
func (s *site) validateSite() []report {
	root := s.root
	var out []report
	add := func(title string, problems []string) { out = append(out, report{title, problems}) }
	schema := func(tables []Table) []string {
		var problems []string
		for i := range tables {
			problems = append(problems, validateTable(&tables[i], root, true)...)
		}
		return problems
	}
	for _, sec := range []struct {
		name   string
		meta   *Section
		tables []Table
	}{{"apps", s.appsSection, s.apps}, {"gaming-apps", s.gamingSection, s.gaming}} {
		problems := append(schema(sec.tables), validateCatalog(sec.tables)...)
		problems = append(problems, validateSectionMeta(filepath.Join(root, "data", sec.name), sec.meta)...)
		add("data/"+sec.name+" (schema)", problems)
		add("data/"+sec.name+" (rendered HTML)", validateRenderedTables(sec.tables, root))
	}
	all := append(append([]Table{}, s.apps...), s.gaming...)
	for _, rg := range s.regions {
		tables := bodyTables(rg.blocks)
		all = append(all, tables...)
		problems := append(schema(tables), validateSectionMeta(filepath.Join(root, "data", rg.def.name), rg.section)...)
		add("data/"+rg.def.name, append(problems, validateBody(rg.blocks, root)...))
	}
	add("site-wide (unique ids)", validateUniqueness(all))
	add("image dimensions", imgSizeProblems())
	return out
}

// ---------- data-driven stats stamped into hand-written markup ----------

// statRe matches <span data-stat="key">value</span> placeholders.
var statRe = regexp.MustCompile(`(<span data-stat="([^"]+)">)[^<]*(</span>)`)

// computeStats derives the numbers the hand-written parts of the page quote
// (hero readout, section leads) from the data, so they never drift:
//
//	apps, categories             Apps section: top-level entries, tables
//	gaming-apps                  gaming-apps: top-level entries
//	catalog, flatpaks            both together: entries, and those with a Flatpak
//	                             (folds hold install how-tos and extras, not counted)
//	features, features-works     feature-status rows (all / fully working)
//	ease:<label>                 percent of the ease item with that label
//	tier:<label>                 its readiness tier name (e.g. "Nearly ready")
func computeStats(apps, gaming []Table, regionBlocks [][]BodyBlock) map[string]string {
	stats := map[string]string{}
	nApps, nCatalog, nFlatpaks := 0, 0, 0
	for i, t := range append(append([]Table{}, apps...), gaming...) {
		for _, b := range t.Items {
			if b.Type != "app" {
				continue
			}
			nCatalog++
			if i < len(apps) {
				nApps++
			}
			if b.App.FlatpakID != "" && b.App.CopyBox == nil {
				nFlatpaks++
			}
		}
	}
	stats["apps"] = fmt.Sprint(nApps)
	stats["gaming-apps"] = fmt.Sprint(nCatalog - nApps)
	stats["catalog"] = fmt.Sprint(nCatalog)
	stats["flatpaks"] = fmt.Sprint(nFlatpaks)
	stats["categories"] = fmt.Sprint(len(apps))
	nFeatures, nWorks := 0, 0
	for _, blocks := range regionBlocks {
		for _, t := range bodyTables(blocks) {
			for _, b := range t.Items {
				switch b.Type {
				case "status":
					nFeatures++
					if b.Status.Status == "works" {
						nWorks++
					}
				case "bar":
					stats["ease:"+b.Bar.Label] = fmt.Sprint(b.Bar.Percent)
					if i := easeTier(t.Scale, b.Bar.Percent); i >= 0 {
						stats["tier:"+b.Bar.Label] = t.Scale[i].Label
					}
				}
			}
		}
	}
	stats["features"] = fmt.Sprint(nFeatures)
	stats["features-works"] = fmt.Sprint(nWorks)
	return stats
}

// stampStats fills every data-stat placeholder; unknown keys are returned.
func stampStats(text string, stats map[string]string) (string, []string) {
	var unknown []string
	out := statRe.ReplaceAllStringFunc(text, func(m string) string {
		sub := statRe.FindStringSubmatch(m)
		v, ok := stats[sub[2]]
		if !ok {
			unknown = append(unknown, sub[2])
			return m
		}
		return sub[1] + v + sub[3]
	})
	return out, unknown
}

// ---------- assembling the page ----------

// renderTableGroup renders tables joined by blank lines with site-wide
// copy-id uniqueness enforced through used.
func renderTableGroup(ts []Table, used map[string]string) (string, error) {
	var rendered []string
	for i := range ts {
		lines, err := renderBoxTable(&ts[i], 3, used)
		if err != nil {
			return "", err
		}
		rendered = append(rendered, strings.Join(lines, "\n"))
	}
	return strings.Join(rendered, "\n\n"), nil
}

// assemblePage renders every generated region, splices them into indexText,
// and stamps stats. When date is non-nil the "Updated" date is stamped too;
// otherwise the page keeps its current date. Problems are data or page
// violations; err is for failures that stop assembly outright.
func (s *site) assemblePage(indexText string, date *time.Time) (string, []string, error) {
	used := map[string]string{}
	appsHTML, err := renderTableGroup(s.apps, used)
	if err != nil {
		return "", nil, err
	}
	gamingHTML, err := renderTableGroup(s.gaming, used)
	if err != nil {
		return "", nil, err
	}
	splices := []struct {
		marker [2]string
		html   string
	}{
		{markerTOC, strings.Join(renderTocItems(s.appsSection, s.apps, 6), "\n")},
		{markerNav, strings.Join(renderNavItems(s.apps, 7), "\n")},
		{markerApps, appsHTML},
		{markerGaming, gamingHTML},
	}
	var regionBlocks [][]BodyBlock
	for _, rg := range s.regions {
		html, err := renderBody(rg.blocks, 3)
		if err != nil {
			return "", nil, fmt.Errorf("%s: %w", rg.def.name, err)
		}
		splices = append(splices, struct {
			marker [2]string
			html   string
		}{rg.def.markers, html})
		regionBlocks = append(regionBlocks, rg.blocks)
	}
	text := indexText
	for _, sp := range splices {
		if text, err = spliceRegion(text, sp.marker[0], sp.marker[1], sp.html); err != nil {
			return "", nil, err
		}
	}
	var problems []string
	text, unknown := stampStats(text, computeStats(s.apps, s.gaming, regionBlocks))
	for _, k := range unknown {
		problems = append(problems, fmt.Sprintf("index.html: unknown data-stat key %q (see computeStats)", k))
	}
	if date != nil {
		var ok bool
		if text, ok = stampUpdatedDate(text, *date); !ok {
			problems = append(problems, `index.html: no <time data-stamp="updated"> element to stamp`)
		}
	}
	for _, p := range validateHTML(text, s.root, true) {
		problems = append(problems, "index.html: "+p)
	}
	if probs := imgSizeProblems(); len(probs) > 0 {
		problems = append(problems, probs...)
	}
	return text, problems, nil
}

// regionDiffs names which generated regions differ between the current page
// and a fresh build, and whether anything outside them does (stats, date).
func regionDiffs(current, fresh string) []string {
	markers := [][2]string{markerTOC, markerNav, markerApps, markerGaming}
	for _, d := range regionDefs {
		markers = append(markers, d.markers)
	}
	var out []string
	outsideC, outsideF := current, fresh
	for _, m := range markers {
		clo, chi, err1 := markerRegion(current, m[0], m[1])
		flo, fhi, err2 := markerRegion(fresh, m[0], m[1])
		if err1 != nil || err2 != nil {
			continue
		}
		outsideC = strings.Replace(outsideC, current[clo:chi], "", 1)
		outsideF = strings.Replace(outsideF, fresh[flo:fhi], "", 1)
		if current[clo:chi] != fresh[flo:fhi] {
			name := strings.TrimSuffix(strings.TrimPrefix(m[0], "<!-- GENERATED:"), ":BEGIN -->")
			line := strings.Count(current[:clo], "\n")
			out = append(out, name+" differs: "+firstDiff(current[clo:chi], fresh[flo:fhi], line))
		}
	}
	if outsideC != outsideF {
		out = append(out, "outside the generated regions (data-stat values): "+firstDiff(outsideC, outsideF, -1))
	}
	return out
}

// firstDiff describes the first differing line between two texts, showing
// the neighbourhood of the first differing byte. offset turns region-relative
// line numbers into index.html line numbers (-1: don't report a line).
func firstDiff(a, b string, offset int) string {
	al, bl := strings.Split(a, "\n"), strings.Split(b, "\n")
	for i := 0; i < len(al) && i < len(bl); i++ {
		if al[i] != bl[i] {
			col := 0
			for col < len(al[i]) && col < len(bl[i]) && al[i][col] == bl[i][col] {
				col++
			}
			where := ""
			if offset >= 0 {
				where = fmt.Sprintf(" at index.html:%d", offset+i+1)
			}
			return fmt.Sprintf("first diff%s:\n  current: %s\n  fresh:   %s", where, window(al[i], col), window(bl[i], col))
		}
	}
	return fmt.Sprintf("line count differs (%d vs %d)", len(al), len(bl))
}

// window returns up to 100 bytes of s around byte col, trimmed of indentation.
func window(s string, col int) string {
	lead := len(s) - len(strings.TrimLeft(s, " \t"))
	lo := max(lead, col-40)
	hi := min(len(s), lo+100)
	out := s[lo:hi]
	if lo > lead {
		out = "…" + out
	}
	if hi < len(s) {
		out += "…"
	}
	return out
}

func printProblems(title string, problems []string) {
	fmt.Printf("%s: %d violation(s)\n", title, len(problems))
	for i, p := range problems {
		fmt.Printf("  %2d. %s\n", i+1, p)
	}
}

// cmdBuild implements: build [--check | --round-trip | --stdout [--only t]] [--date d]
func cmdBuild() int {
	fs := newFlagSet("build", nil)
	check := fs.Bool("check", false, "validate everything and report whether index.html is current; write nothing")
	only := fs.String("only", "", "with --stdout: render only the named Apps table (slug or id)")
	stdout := fs.Bool("stdout", false, "print the rendered Apps tables to stdout; write nothing")
	rt := fs.Bool("round-trip", false, "fail unless index.html is byte-identical to a fresh build (date aside)")
	dateFlag := fs.String("date", "", "stamp this 'Updated' date (YYYY-MM-DD), even when nothing else changed")
	fs.parse()

	if *only != "" && !*stdout {
		return fatal(fmt.Errorf("--only only works with --stdout (a partial build would drop the other tables from index.html)"))
	}
	var stampDate *time.Time
	if *dateFlag != "" {
		parsed, err := time.Parse("2006-01-02", *dateFlag)
		if err != nil {
			return fatal(fmt.Errorf("--date: %v", err))
		}
		stampDate = &parsed
	}

	root, err := findRoot()
	if err != nil {
		return fatal(err)
	}
	setImgRoot(root)
	s, err := loadSite(root)
	if err != nil {
		return fatal(err)
	}

	if *stdout {
		tables := s.apps
		if *only != "" {
			var filtered []Table
			for _, t := range s.apps {
				if t.ID == "apps-"+*only || t.ID == *only {
					filtered = append(filtered, t)
				}
			}
			if len(filtered) == 0 {
				return fatal(fmt.Errorf("no Apps table matching --only %q", *only))
			}
			tables = filtered
		}
		html, err := renderTableGroup(tables, map[string]string{})
		if err != nil {
			return fatal(err)
		}
		fmt.Println(html)
		return 0
	}

	failed := false
	for _, r := range s.validateSite() {
		if len(r.problems) > 0 {
			printProblems(r.title, r.problems)
			failed = true
		}
	}
	if failed {
		fmt.Println("build: fix the data violations above; nothing written")
		return 1
	}

	indexPath := filepath.Join(root, "index.html")
	indexBytes, err := os.ReadFile(indexPath)
	if err != nil {
		return fatal(err)
	}
	current := string(indexBytes)
	// assemble keeping the page's current date: equal to the page means the
	// page is up to date with the data
	page, problems, err := s.assemblePage(current, nil)
	if err != nil {
		return fatal(err)
	}
	nItems := 0
	for _, t := range append(append([]Table{}, s.apps...), s.gaming...) {
		nItems += countApps(t.Items)
	}
	summary := fmt.Sprintf("%d+%d tables, %d entries; %d regions", len(s.apps), len(s.gaming), nItems, len(s.regions))
	if len(problems) > 0 {
		printProblems("index.html (assembled)", problems)
		fmt.Println("build: nothing written")
		return 1
	}

	switch {
	case *rt:
		if page != current {
			fmt.Println("round-trip: index.html does not match a fresh build:")
			for _, d := range regionDiffs(current, page) {
				fmt.Println("  " + strings.ReplaceAll(d, "\n", "\n  "))
			}
			return 1
		}
		fmt.Printf("round-trip: index.html is byte-identical to a fresh build (%s)\n", summary)
		return 0
	case *check:
		if page != current {
			fmt.Printf("build --check: OK, but index.html is out of date; run `go run ./tools build` (%s)\n", summary)
			for _, d := range regionDiffs(current, page) {
				fmt.Println("  " + strings.ReplaceAll(d, "\n", "\n  "))
			}
			return 0
		}
		fmt.Printf("build --check: OK, index.html is current (%s)\n", summary)
		return 0
	}

	if page == current && stampDate == nil {
		fmt.Printf("build: index.html already up to date (%s)\n", summary)
		return 0
	}
	// content changed (or --date given): stamp the Updated date and write
	date := time.Now()
	if stampDate != nil {
		date = *stampDate
	}
	page, problems, err = s.assemblePage(current, &date)
	if err != nil {
		return fatal(err)
	}
	if len(problems) > 0 {
		printProblems("index.html (assembled)", problems)
		fmt.Println("build: nothing written")
		return 1
	}
	if err := os.WriteFile(indexPath, []byte(page), 0o644); err != nil {
		return fatal(err)
	}
	fmt.Printf("build: index.html updated (%s); Updated: %s\n", summary, formatSiteDate(date))
	return 0
}
