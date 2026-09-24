package main

// main.go — CLI for the data-driven site build.
//
//	go run ./tools build [--check | --round-trip | --stdout [--only slug]] [--date YYYY-MM-DD]
//	go run ./tools validate [--data] [--external-links [--workers n] [--timeout d]] [index.html]
//	go run ./tools export [--out path]
//
// python3-free port of the original Python toolchain (tools/*.py, removed).
// The one-time HTML->JSON migration extractor was retired with the 2026-09
// redesign: data/ is the only source of truth.

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

const usage = `yotld build tools — data-driven generator for index.html

Usage:
  go run ./tools build [--check | --round-trip | --stdout [--only slug]] [--date YYYY-MM-DD]
  go run ./tools validate [--data] [--external-links [--workers n] [--timeout d]] [index.html]
  go run ./tools export [--out path]

Commands:
  build     validate data/**/*.json, render it, splice it into index.html
            between the GENERATED markers and stamp stats; the Updated
            date is stamped only when the page changes (or with --date).
            Nothing is written unless everything validates.
              --check       validate; report whether index.html is current
              --round-trip  fail unless index.html equals a fresh build
              --stdout      print the Apps tables (--only slug: just one)
  validate  data-schema + rendered-HTML + whole-document checks
            (--external-links: probe all external http(s) links and
            Flathub app ids instead)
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
		code = cmdBuild()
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

	s, err := loadSite(root)
	if err != nil {
		return fatal(err)
	}
	for _, r := range s.validateSite() {
		report(r.title, r.problems)
	}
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
