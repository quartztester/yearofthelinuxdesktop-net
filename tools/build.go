package main

// build.go — generate the Apps section HTML from data/apps/*.json, splice it
// into index.html between marker comments (once the cutover adds them), and
// verify round-trip fidelity. Port of build.py.
//
// Marker contract (the splice owns exactly two regions of index.html):
//
//	<!-- GENERATED:APPS-TOC:BEGIN --> ... <!-- GENERATED:APPS-TOC:END -->
//	<!-- GENERATED:APPS:BEGIN -->     ... <!-- GENERATED:APPS:END -->

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"
)

var (
	markerTOC    = [2]string{"<!-- GENERATED:APPS-TOC:BEGIN -->", "<!-- GENERATED:APPS-TOC:END -->"}
	markerApps   = [2]string{"<!-- GENERATED:APPS:BEGIN -->", "<!-- GENERATED:APPS:END -->"}
	markerGaming = [2]string{"<!-- GENERATED:GAMING-APPS:BEGIN -->", "<!-- GENERATED:GAMING-APPS:END -->"}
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

// spliceIntoIndex splices both generated regions into index.html text.
func spliceIntoIndex(sectionHTML, tocHTML, indexText string) (string, error) {
	out, err := spliceRegion(indexText, markerTOC[0], markerTOC[1], tocHTML)
	if err != nil {
		return "", err
	}
	return spliceRegion(out, markerApps[0], markerApps[1], sectionHTML)
}

// findBoxTableBlock returns the exact source text of one box-table block.
func findBoxTableBlock(text, tableID string) (string, error) {
	lines := strings.Split(text, "\n")
	pat := regexp.MustCompile(`<box-table\b[^>]*\bid="` + regexp.QuoteMeta(tableID) + `"`)
	start := -1
	for i, l := range lines {
		if pat.MatchString(l) {
			start = i
			break
		}
	}
	if start < 0 {
		return "", fmt.Errorf("no <box-table> with id %q", tableID)
	}
	depth := 0
	for i := start; i < len(lines); i++ {
		depth += strings.Count(lines[i], "<box-table") - strings.Count(lines[i], "</box-table>")
		if depth == 0 {
			return strings.Join(lines[start:i+1], "\n"), nil
		}
	}
	return "", fmt.Errorf("unbalanced <box-table> at line %d", start+1)
}

// ---------- classified round-trip gate ----------

// diffLine is one line of an aligned diff: kind is ' ' (context), '-' (source
// only) or '+' (rendered only).
type diffLine struct {
	kind byte
	text string
}

// lcsDiff aligns two line slices via longest common subsequence.
func lcsDiff(a, b []string) []diffLine {
	n, m := len(a), len(b)
	// dp[i][j] = LCS length of a[i:], b[j:]
	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i] == b[j] {
				dp[i][j] = dp[i+1][j+1] + 1
			} else if dp[i+1][j] >= dp[i][j+1] {
				dp[i][j] = dp[i+1][j]
			} else {
				dp[i][j] = dp[i][j+1]
			}
		}
	}
	var out []diffLine
	i, j := 0, 0
	for i < n && j < m {
		switch {
		case a[i] == b[j]:
			out = append(out, diffLine{' ', a[i]})
			i++
			j++
		case dp[i+1][j] >= dp[i][j+1]:
			out = append(out, diffLine{'-', a[i]})
			i++
		default:
			out = append(out, diffLine{'+', b[j]})
			j++
		}
	}
	for ; i < n; i++ {
		out = append(out, diffLine{'-', a[i]})
	}
	for ; j < m; j++ {
		out = append(out, diffLine{'+', b[j]})
	}
	return out
}

// hunk is a maximal run of non-context diff lines.
type hunk struct{ minus, plus []string }

func hunks(d []diffLine) []hunk {
	var out []hunk
	var cur hunk
	open := false
	for _, l := range d {
		if l.kind == ' ' {
			if open {
				out = append(out, cur)
				cur, open = hunk{}, false
			}
			continue
		}
		open = true
		if l.kind == '-' {
			cur.minus = append(cur.minus, l.text)
		} else {
			cur.plus = append(cur.plus, l.text)
		}
	}
	if open {
		out = append(out, cur)
	}
	return out
}

var iconSpaceRe = regexp.MustCompile(`<i class='([^']*)' ?\s?></i> ?`)

func canonIconSpacing(s string) string {
	return iconSpaceRe.ReplaceAllString(s, "<i class='$1' ></i> ")
}

func allBlank(lines []string) bool {
	for _, l := range lines {
		if strings.TrimSpace(l) != "" {
			return false
		}
	}
	return len(lines) > 0
}

// classifyHunk assigns a hunk to a known intentional-deviation category.
// Returns "" when the hunk is NOT explainable (a real round-trip failure).
func classifyHunk(h hunk) string {
	// ignore blank-only lines on both sides
	var minus, plus []string
	for _, l := range h.minus {
		if strings.TrimSpace(l) != "" {
			minus = append(minus, l)
		}
	}
	for _, l := range h.plus {
		if strings.TrimSpace(l) != "" {
			plus = append(plus, l)
		}
	}
	if len(minus) == 0 && len(plus) == 0 {
		return "blank-lines"
	}
	// stray duplicated </items> dropped by the parser
	if len(plus) == 0 {
		stray := len(minus) > 0
		for _, l := range minus {
			if strings.TrimSpace(l) != "</items>" {
				stray = false
			}
		}
		if stray {
			return "stray-</items>-dropped"
		}
	}
	if len(minus) == len(plus) && len(minus) > 0 {
		iconOnly, idFix, cmdFix, hrefFix := true, true, true, true
		for k := range minus {
			if canonIconSpacing(minus[k]) != canonIconSpacing(plus[k]) {
				iconOnly = false
			}
			if stripFlatpakID(minus[k]) != stripFlatpakID(plus[k]) {
				idFix = false
			}
			if stripFlathubCmd(minus[k]) != stripFlathubCmd(plus[k]) {
				cmdFix = false
			}
			if stripHREF(minus[k]) != stripHREF(plus[k]) {
				hrefFix = false
			}
		}
		switch {
		case iconOnly:
			return "icon-spacing"
		case idFix:
			return "copy-box-id-fix"
		case cmdFix:
			return "copy-command-fix"
		case hrefFix:
			return "href-fix"
		}
	}
	// wrapped source element collapsed to one line (e.g. <name>…\n</name>)
	if collapseJoin(canonLines(minus)) == collapseJoin(canonLines(plus)) {
		return "line-wrap"
	}
	return ""
}

func collapseJoin(lines []string) string {
	s := strings.Join(strings.Fields(strings.Join(lines, " ")), " ")
	return strings.ReplaceAll(s, " </", "</")
}

func canonLines(lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = canonIconSpacing(l)
	}
	return out
}

var flatpakIDInLineRe = regexp.MustCompile(`flatpak-[a-z0-9-]+`)
var flathubCmdInLineRe = regexp.MustCompile(`flathub \S+`)
var hrefInLineRe = regexp.MustCompile(`href="[^"]*"`)

func stripFlatpakID(s string) string  { return flatpakIDInLineRe.ReplaceAllString(s, "flatpak-X") }
func stripFlathubCmd(s string) string { return flathubCmdInLineRe.ReplaceAllString(s, "flathub X") }
func stripHREF(s string) string       { return hrefInLineRe.ReplaceAllString(s, `href="X"`) }

// rtOutcome is the per-table round-trip result.
type rtOutcome struct {
	table    string
	ident    bool           // byte-identical
	devs     map[string]int // deviation category -> hunk count (when not identical)
	hunks    []devHunk      // classified deviation hunks (evidence)
	failures []string       // unexplained hunks
}

type devHunk struct {
	cat         string
	minus, plus []string
}

// classifyDiff compares source vs rendered text; returns deviation hunks and
// unexplained failures (empty both = byte-identical).
func classifyDiff(source, rendered string) (ident bool, devs map[string]int, devHunks []devHunk, failures []string) {
	devs = map[string]int{}
	if rendered == source {
		return true, devs, nil, nil
	}
	for _, h := range hunks(lcsDiff(strings.Split(source, "\n"), strings.Split(rendered, "\n"))) {
		if cat := classifyHunk(h); cat != "" {
			devs[cat]++
			devHunks = append(devHunks, devHunk{cat, h.minus, h.plus})
		} else {
			failures = append(failures, fmt.Sprintf(
				"unexplained hunk:\n  - %s\n  + %s",
				strings.Join(h.minus, "\n  - "), strings.Join(h.plus, "\n  + ")))
		}
	}
	return false, devs, devHunks, failures
}

// roundTrip compares each rendered table against its source block, classifying
// every diff hunk into known intentional-deviation categories.
func roundTrip(tables []Table, indexText string) []rtOutcome {
	var out []rtOutcome
	for i := range tables {
		t := &tables[i]
		oc := rtOutcome{table: t.ID, devs: map[string]int{}}
		out = append(out, oc)
		res := &out[len(out)-1]
		source, err := findBoxTableBlock(indexText, t.ID)
		if err != nil {
			res.failures = append(res.failures, err.Error())
			continue
		}
		lines, err := renderBoxTable(t, 3, nil)
		if err != nil {
			res.failures = append(res.failures, "render failed: "+err.Error())
			continue
		}
		res.ident, res.devs, res.hunks, res.failures = classifyDiff(source, strings.Join(lines, "\n"))
	}
	return out
}

// roundTripRegion compares one rendered body region against the current
// content between its marker pair.
func roundTripRegion(def regionDef, blocks []BodyBlock, indexText string) rtOutcome {
	oc := rtOutcome{table: def.name, devs: map[string]int{}}
	lo, hi, err := markerRegion(indexText, def.markers[0], def.markers[1])
	if err != nil {
		oc.failures = append(oc.failures, err.Error())
		return oc
	}
	source := strings.TrimRight(indexText[lo:hi], "\n")
	rendered, err := renderBody(blocks, 3)
	if err != nil {
		oc.failures = append(oc.failures, "render failed: "+err.Error())
		return oc
	}
	oc.ident, oc.devs, oc.hunks, oc.failures = classifyDiff(source, rendered)
	return oc
}

// firstDiff describes the first differing line between two texts.
func firstDiff(a, b string) string {
	al, bl := strings.Split(a, "\n"), strings.Split(b, "\n")
	for i := 0; i < len(al) && i < len(bl); i++ {
		if al[i] != bl[i] {
			return fmt.Sprintf("first diff at line %d:\n  source:   %s\n  rendered: %s", i+1, trunc(al[i]), trunc(bl[i]))
		}
	}
	return fmt.Sprintf("line count differs (%d vs %d)", len(al), len(bl))
}

func trunc(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 100 {
		return s[:100] + "…"
	}
	return s
}

// cmdBuild implements: build [--check] [--only slug] [--stdout] [--round-trip]
func cmdBuild(args []string) int {
	fs := newFlagSet("build", args)
	check := fs.Bool("check", false, "validate data + rendered output; write nothing")
	only := fs.String("only", "", "process only the named table (slug or id)")
	stdout := fs.Bool("stdout", false, "print rendered HTML to stdout")
	rt := fs.Bool("round-trip", false, "byte-compare rendered tables against index.html source blocks")
	verbose := fs.Bool("v", false, "with --round-trip: print every deviation hunk")
	dateFlag := fs.String("date", "", "override the 'Updated:' date (YYYY-MM-DD); also stamps even when content is unchanged")
	fs.parse()

	buildDate := time.Now()
	if *dateFlag != "" {
		parsed, err := time.Parse("2006-01-02", *dateFlag)
		if err != nil {
			return fatal(fmt.Errorf("--date: %v", err))
		}
		buildDate = parsed
	}

	root, err := findRoot()
	if err != nil {
		return fatal(err)
	}
	setImgRoot(root)
	section, tables, err := loadSection(root + "/data/apps")
	if err != nil {
		return fatal(err)
	}
	_, gamingTables, gerr := loadSection(root + "/data/gaming-apps")
	hasGaming := gerr == nil && len(gamingTables) > 0
	// body regions (state/gaming/desktops/distros/resources)
	type loadedRegion struct {
		def    regionDef
		blocks []BodyBlock
		render string
	}
	var regions []loadedRegion
	for _, def := range regionDefs {
		dir := root + "/data/" + def.name
		if _, err := os.Stat(dir + "/_section.json"); err != nil {
			continue
		}
		_, blocks, err := loadBody(dir)
		if err != nil {
			return fatal(err)
		}
		rendered, err := renderBody(blocks, 3)
		if err != nil {
			return fatal(err)
		}
		regions = append(regions, loadedRegion{def, blocks, rendered})
	}
	if *only != "" {
		var filtered []Table
		for _, t := range tables {
			if t.ID == "apps-"+*only || t.ID == *only {
				filtered = append(filtered, t)
			}
		}
		if len(filtered) == 0 {
			return fatal(fmt.Errorf("no table matching --only %q", *only))
		}
		tables = filtered
	}

	// 1. data validation (schema + cross-table uniqueness)
	allTables := append(append([]Table{}, tables...), gamingTables...)
	for _, rg := range regions {
		allTables = append(allTables, bodyTables(rg.blocks)...)
	}
	problems := validateSection(allTables, root, true)
	// 2. render + validate the generated HTML itself
	problems = append(problems, validateRenderedTables(append(append([]Table{}, tables...), gamingTables...), root)...)
	for _, rg := range regions {
		problems = append(problems, validateBody(rg.blocks, root)...)
	}
	if len(problems) > 0 {
		fmt.Printf("build: %d validation violation(s)\n", len(problems))
		for i, p := range problems {
			fmt.Printf("  %2d. %s\n", i+1, p)
		}
		return 1
	}

	renderGroup := func(ts []Table) (string, int, error) {
		used := map[string]string{}
		var rendered []string
		nItems := 0
		for i := range ts {
			lines, err := renderBoxTable(&ts[i], 3, used)
			if err != nil {
				return "", 0, err
			}
			rendered = append(rendered, strings.Join(lines, "\n"))
			for _, b := range ts[i].Items {
				if b.Type == "app" {
					nItems++
				}
			}
		}
		return strings.Join(rendered, "\n\n"), nItems, nil
	}
	sectionHTML, nItems, err := renderGroup(tables)
	if err != nil {
		return fatal(err)
	}
	gamingHTML, nGamingItems, err := renderGroup(gamingTables)
	if err != nil {
		return fatal(err)
	}
	tocHTML := strings.Join(renderTocItems(section, tables, 6), "\n")
	// every rendered <img> must have resolved dimensions by now — an
	// unsniffable image means the page reflows as it lazy-loads
	if probs := imgSizeProblems(); len(probs) > 0 {
		fmt.Printf("build: %d image(s) without resolvable dimensions:\n", len(probs))
		for i, p := range probs {
			fmt.Printf("  %2d. %s\n", i+1, p)
		}
		return 1
	}
	nRegionItems := 0
	for _, rg := range regions {
		for _, t := range bodyTables(rg.blocks) {
			for _, b := range t.Items {
				if b.Type == "app" || b.Type == "bar" || b.Type == "status" {
					nRegionItems++
				}
			}
		}
	}
	summary := fmt.Sprintf("%d+%d tables, %d items", len(tables), len(gamingTables), nItems+nGamingItems)
	if len(regions) > 0 {
		summary += fmt.Sprintf("; %d regions, %d items", len(regions), nRegionItems)
	}

	if *stdout {
		fmt.Println(sectionHTML)
		return 0
	}

	indexPath := root + "/index.html"
	indexBytes, err := os.ReadFile(indexPath)
	if err != nil {
		return fatal(err)
	}
	indexText := string(indexBytes)

	if *rt {
		outcomes := roundTrip(append(append([]Table{}, tables...), gamingTables...), indexText)
		for _, rg := range regions {
			outcomes = append(outcomes, roundTripRegion(rg.def, rg.blocks, indexText))
		}
		nIdent, nDeviated, failed := 0, 0, false
		for _, oc := range outcomes {
			switch {
			case oc.ident:
				nIdent++
			case len(oc.failures) == 0:
				nDeviated++
				var cats []string
				for cat, n := range oc.devs {
					cats = append(cats, fmt.Sprintf("%s×%d", cat, n))
				}
				fmt.Printf("  DEVIATIONS %-26s %s\n", oc.table, strings.Join(cats, ", "))
				if *verbose {
					for _, h := range oc.hunks {
						fmt.Printf("      [%s]\n", h.cat)
						for _, l := range h.minus {
							fmt.Printf("      - %s\n", trunc(l))
						}
						for _, l := range h.plus {
							fmt.Printf("      + %s\n", trunc(l))
						}
					}
				}
			default:
				failed = true
				fmt.Printf("  FAIL %-26s\n", oc.table)
				for _, f := range oc.failures {
					fmt.Println("    " + strings.ReplaceAll(f, "\n", "\n    "))
				}
			}
		}
		fmt.Printf("round-trip: %d byte-identical, %d with documented deviations (%s)\n", nIdent, nDeviated, summary)
		if failed {
			return 1
		}
		return 0
	}

	if *check {
		fmt.Printf("build --check: OK (%s)\n", summary)
		return 0
	}

	// 3. splice — only once the marker pairs exist in index.html
	markersPresent := strings.Contains(indexText, markerApps[0]) && strings.Contains(indexText, markerApps[1]) &&
		strings.Contains(indexText, markerTOC[0]) && strings.Contains(indexText, markerTOC[1])
	if !markersPresent {
		fmt.Printf("build: rendered + validated OK (%s)\n", summary)
		fmt.Println("build: GENERATED:APPS markers not in index.html — splice skipped")
		return 0
	}

	newText, err := spliceIntoIndex(sectionHTML, tocHTML, indexText)
	if err != nil {
		return fatal(err)
	}
	if hasGaming && strings.Contains(newText, markerGaming[0]) {
		newText, err = spliceRegion(newText, markerGaming[0], markerGaming[1], gamingHTML)
		if err != nil {
			return fatal(err)
		}
	}
	for _, rg := range regions {
		if !strings.Contains(newText, rg.def.markers[0]) {
			continue
		}
		newText, err = spliceRegion(newText, rg.def.markers[0], rg.def.markers[1], rg.render)
		if err != nil {
			return fatal(err)
		}
	}
	// stamp the "Updated:" date whenever the build writes index.html
	// (an explicit --date forces a stamp even when content is unchanged)
	stamped := false
	if newText != indexText || *dateFlag != "" {
		var ok bool
		newText, ok = stampUpdatedDate(newText, buildDate)
		if !ok {
			fmt.Println("build: warning: <updated><date> element not found; date not stamped")
		} else {
			stamped = true
		}
	}
	if newText == indexText {
		fmt.Printf("build: index.html already up to date (%s)\n", summary)
		return 0
	}
	if err := os.WriteFile(indexPath, []byte(newText), 0o644); err != nil {
		return fatal(err)
	}
	// 4. post-splice whole-file validation
	problems = validateHTML(newText, root, true)
	if len(problems) > 0 {
		fmt.Printf("build: spliced, but post-validation found %d violation(s):\n", len(problems))
		for i, p := range problems {
			fmt.Printf("  %2d. %s\n", i+1, p)
		}
		return 1
	}
	if stamped {
		fmt.Printf("build: index.html updated (%s); Updated: %s\n", summary, formatSiteDate(buildDate))
	} else {
		fmt.Printf("build: index.html updated (%s)\n", summary)
	}
	return 0
}
