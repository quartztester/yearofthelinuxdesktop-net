package main

// main.go — CLI for the Apps-section build system.
//
//	go run ./tools build [--check] [--only slug] [--stdout] [--round-trip]
//	go run ./tools extract <table-id>... | --all | --list [--dir out]
//	go run ./tools validate [--data] [--external-links [--workers n] [--timeout d]] [index.html]
//	go run ./tools export [--out path]
//
// python3-free port of the original Python toolchain (tools/*.py, removed).

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const usage = `yotld build tools — Apps-section generator for index.html

Usage:
  go run ./tools build [--check] [--only slug] [--stdout] [--round-trip]
  go run ./tools extract <table-id>... | --all | --list [--dir out]
  go run ./tools validate [--data] [--external-links [--workers n] [--timeout d]] [index.html]
  go run ./tools export [--out path]

Commands:
  build     render data/apps/*.json, validate, and splice into index.html
            (splice runs only once the GENERATED:APPS markers exist)
  extract   ONE-TIME migration: parse box-table HTML from index.html to JSON
  validate  data-schema + rendered-HTML + whole-document checks
            (--external-links: probe all external http(s) links instead)
  export    aggregate all data dirs into one JSON document for external
            consumers (schema: data/README.md; default stdout)
`

// flagSet wraps flag.FlagSet with silent error handling (we print our own).
type flagSet struct{ *flag.FlagSet }

func newFlagSet(name string, args []string) *flagSet {
	f := flag.NewFlagSet(name, flag.ContinueOnError)
	f.SetOutput(io.Discard)
	return &flagSet{f}
}

func (f *flagSet) parse() {
	if err := f.FlagSet.Parse(os.Args[2:]); err != nil {
		fmt.Fprintf(os.Stderr, "error: %s\n%s", err, usage)
		os.Exit(2)
	}
}

func fatal(err error) int {
	fmt.Fprintln(os.Stderr, "error:", err)
	return 2
}

func main() {
	if len(os.Args) < 2 {
		fmt.Print(usage)
		os.Exit(2)
	}
	var code int
	switch os.Args[1] {
	case "build":
		code = cmdBuild(nil)
	case "extract":
		code = cmdExtract(os.Args[2:])
	case "validate":
		code = cmdValidate(os.Args[2:])
	case "export":
		code = cmdExport(os.Args[2:])
	default:
		fmt.Print(usage)
		code = 2
	}
	os.Exit(code)
}

// cmdExtract implements: extract <table-id>... | --all | --list | --regions [--dir out]
func cmdExtract(args []string) int {
	fs := flag.NewFlagSet("extract", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	all := fs.Bool("all", false, "extract every apps-* table")
	list := fs.Bool("list", false, "list extractable table ids")
	regions := fs.Bool("regions", false, "extract the 5 body regions (state/gaming/desktops/distros/resources)")
	dir := fs.String("dir", "", "output directory (default <root>/data/apps)")
	if err := fs.Parse(args); err != nil {
		fmt.Fprintf(os.Stderr, "error: %s\n", err)
		return 2
	}

	root, err := findRoot()
	if err != nil {
		return fatal(err)
	}
	srcBytes, err := os.ReadFile(filepath.Join(root, "index.html"))
	if err != nil {
		return fatal(err)
	}
	src := string(srcBytes)
	outDir := *dir
	if outDir == "" {
		outDir = filepath.Join(root, "data", "apps")
	}

	if *regions {
		for _, def := range regionDefs {
			blocks, err := extractRegion(src, def)
			if err != nil {
				return fatal(err)
			}
			dirPath := filepath.Join(root, "data", def.name)
			var order []string
			for i, b := range blocks {
				slug := bodyBlockSlug(b, i)
				if err := writeJSON(filepath.Join(dirPath, slug+".json"), b); err != nil {
					return fatal(err)
				}
				order = append(order, slug)
				fmt.Printf("extracted %-12s %-36s (%s)\n", def.name, slug, b.Type)
			}
			sec := Section{SectionID: def.name, Order: order}
			if err := writeJSON(filepath.Join(dirPath, "_section.json"), sec); err != nil {
				return fatal(err)
			}
		}
		for _, note := range normalizations {
			fmt.Fprintln(os.Stderr, "NORMALIZE:", note)
		}
		for _, dev := range deviations {
			fmt.Fprintln(os.Stderr, "DEVIATION:", dev)
		}
		return 0
	}

	if *list {
		for _, id := range listTables(src) {
			fmt.Println(id)
		}
		return 0
	}

	ids := fs.Args()
	if *all {
		ids = nil
		for _, id := range listTables(src) {
			if strings.HasPrefix(id, "apps-") {
				ids = append(ids, id)
			}
		}
	}
	if len(ids) == 0 {
		fmt.Fprintln(os.Stderr, "error: give a table id, --all, or --list")
		return 2
	}

	for _, id := range ids {
		table, err := extractTable(src, id)
		if err != nil {
			return fatal(err)
		}
		path := filepath.Join(outDir, tableSlug(id)+".json")
		if err := writeJSON(path, table); err != nil {
			return fatal(err)
		}
		nItems := 0
		for _, b := range table.Items {
			if b.Type == "app" {
				nItems++
			}
		}
		rel, _ := filepath.Rel(root, path)
		fmt.Printf("extracted %-28s %2d items -> %s\n", id, nItems, rel)
	}
	for _, note := range normalizations {
		fmt.Fprintln(os.Stderr, "NORMALIZE:", note)
	}
	for _, dev := range deviations {
		fmt.Fprintln(os.Stderr, "DEVIATION:", dev)
	}
	return 0
}

// cmdValidate implements: validate [--data] [--external-links [--workers n] [--timeout d]] [index.html]
func cmdValidate(args []string) int {
	fs := flag.NewFlagSet("validate", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	dataOnly := fs.Bool("data", false, "validate data files only")
	external := fs.Bool("external-links", false, "probe every external http(s) link (network) instead of the static checks")
	timeout := fs.Duration("timeout", 12*time.Second, "per-request timeout (with --external-links)")
	workers := fs.Int("workers", 16, "concurrent probes (with --external-links)")
	if err := fs.Parse(args); err != nil {
		fmt.Fprintf(os.Stderr, "error: %s\n", err)
		return 2
	}

	root, err := findRoot()
	if err != nil {
		return fatal(err)
	}
	if *external {
		return cmdExternalLinks(root, *workers, *timeout)
	}
	setImgRoot(root)
	failed := false
	report := func(title string, problems []string) {
		if len(problems) > 0 {
			fmt.Printf("%s: %d violation(s)\n", title, len(problems))
			for i, p := range problems {
				fmt.Printf("  %2d. %s\n", i+1, p)
			}
			failed = true
		} else {
			fmt.Printf("%s: OK\n", title)
		}
	}

	if file := fs.Arg(0); file != "" {
		data, err := os.ReadFile(file)
		if err != nil {
			return fatal(err)
		}
		report(file, validateHTML(string(data), filepath.Dir(file), true))
		if failed {
			return 1
		}
		return 0
	}

	dataDir := filepath.Join(root, "data", "apps")
	var allTables []Table
	if _, err := os.Stat(dataDir); err == nil {
		_, tables, err := loadSection(dataDir)
		if err != nil {
			return fatal(err)
		}
		report("data/apps (schema)", validateSection(tables, root, true))
		report("data/apps (rendered HTML)", validateRenderedTables(tables, root))
		allTables = append(allTables, tables...)
	}
	gamingDir := filepath.Join(root, "data", "gaming-apps")
	if _, err := os.Stat(gamingDir); err == nil {
		_, tables, err := loadSection(gamingDir)
		if err == nil && len(tables) > 0 {
			report("data/gaming-apps (schema)", validateSection(tables, root, true))
			report("data/gaming-apps (rendered HTML)", validateRenderedTables(tables, root))
			allTables = append(allTables, tables...)
		}
	}
	for _, def := range regionDefs {
		dir := filepath.Join(root, "data", def.name)
		if _, err := os.Stat(filepath.Join(dir, "_section.json")); err != nil {
			continue
		}
		_, blocks, err := loadBody(dir)
		if err != nil {
			return fatal(err)
		}
		report("data/"+def.name+" (body)", validateBody(blocks, root))
		allTables = append(allTables, bodyTables(blocks)...)
	}
	if len(allTables) > 1 {
		report("cross-section (slug uniqueness)", validateSection(allTables, root, false))
	}
	report("image dimensions", imgSizeProblems())
	if *dataOnly {
		if failed {
			return 1
		}
		return 0
	}
	indexBytes, err := os.ReadFile(filepath.Join(root, "index.html"))
	if err != nil {
		return fatal(err)
	}
	report("index.html", validateHTML(string(indexBytes), root, true))
	if failed {
		return 1
	}
	return 0
}
