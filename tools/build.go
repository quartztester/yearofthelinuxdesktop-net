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
)

var (
	markerTOC  = [2]string{"<!-- GENERATED:APPS-TOC:BEGIN -->", "<!-- GENERATED:APPS-TOC:END -->"}
	markerApps = [2]string{"<!-- GENERATED:APPS:BEGIN -->", "<!-- GENERATED:APPS:END -->"}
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

// roundTrip compares each rendered table against its source block.
// Returns per-table failure messages (empty = all byte-identical).
func roundTrip(tables []Table, indexText string) []string {
	var failures []string
	for i := range tables {
		t := &tables[i]
		source, err := findBoxTableBlock(indexText, t.ID)
		if err != nil {
			failures = append(failures, fmt.Sprintf("%s: %s", t.ID, err))
			continue
		}
		lines, err := renderBoxTable(t, 3, nil)
		if err != nil {
			failures = append(failures, fmt.Sprintf("%s: render failed: %s", t.ID, err))
			continue
		}
		rendered := strings.Join(lines, "\n")
		if rendered != source {
			failures = append(failures, fmt.Sprintf("%s: %s", t.ID, firstDiff(source, rendered)))
		}
	}
	return failures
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
	fs.parse()

	root, err := findRoot()
	if err != nil {
		return fatal(err)
	}
	section, tables, err := loadSection(root + "/data/apps")
	if err != nil {
		return fatal(err)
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
	problems := validateSection(tables, root, true)
	// 2. render + validate the generated HTML itself
	problems = append(problems, validateRenderedTables(tables, root)...)
	if len(problems) > 0 {
		fmt.Printf("build: %d validation violation(s)\n", len(problems))
		for i, p := range problems {
			fmt.Printf("  %2d. %s\n", i+1, p)
		}
		return 1
	}

	used := map[string]string{}
	var renderedTables []string
	nItems := 0
	for i := range tables {
		lines, err := renderBoxTable(&tables[i], 3, used)
		if err != nil {
			return fatal(err)
		}
		renderedTables = append(renderedTables, strings.Join(lines, "\n"))
		for _, b := range tables[i].Items {
			if b.Type == "app" {
				nItems++
			}
		}
	}
	sectionHTML := strings.Join(renderedTables, "\n\n")
	tocHTML := strings.Join(renderTocItems(section, tables, 6), "\n")
	summary := fmt.Sprintf("%d tables, %d items, %d copy-boxes", len(tables), nItems, len(used))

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
		failures := roundTrip(tables, indexText)
		if len(failures) > 0 {
			fmt.Printf("round-trip: %d table(s) differ (%s)\n", len(failures), summary)
			for _, f := range failures {
				fmt.Println("---", f)
			}
			return 1
		}
		fmt.Printf("round-trip: BYTE-IDENTICAL (%s)\n", summary)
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
	fmt.Printf("build: index.html updated (%s)\n", summary)
	return 0
}
