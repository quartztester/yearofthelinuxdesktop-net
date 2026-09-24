package main

// export.go — `go run ./tools export`: aggregate every app/desktop/distro
// entry from data/ into a single JSON document for EXTERNAL consumption
// (e.g. the future Linux-desktop installer app). This output is a public
// contract: field names are snake_case and stable. See data/README.md for
// the schema and its versioning rules.

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// exportSchemaVersion is the export document schema version. Bump per the
// rules in data/README.md: additive new fields = minor (no bump needed
// beyond documenting), renames/removals/meaning changes = major (bump).
// v2: icon is the entry's own logo (a distro's, not its desktop's), new
// desktop/desktop_icon, how-to folds are no longer exported as entries.
const exportSchemaVersion = 2

// Preset selection sets the future installer filters on.
const (
	setTheMikeWay     = "the_mike_way"
	setAllRecommended = "all_recommended"
)

// exportDirs lists the data directories to aggregate, in document order.
// "apps"/"gaming-apps" are table sections (loadSection); the rest are
// section bodies (loadBody). Directories with no app entries (state today)
// simply contribute no categories.
var exportDirs = []string{"apps", "gaming-apps", "state", "gaming", "desktops", "distros", "resources", "hardware"}

// ExportDoc is the top-level export document.
type ExportDoc struct {
	SchemaVersion int              `json:"schema_version"`
	GeneratedFrom string           `json:"generated_from"`
	Categories    []ExportCategory `json:"categories"`
}

// ExportCategory is one data file's table of entries (id "<dir>/<file-slug>").
type ExportCategory struct {
	ID      string        `json:"id"`
	Name    string        `json:"name"`
	Entries []ExportEntry `json:"entries"`
}

// ExportEntry is one normalized app/desktop/distro/resource entry.
type ExportEntry struct {
	Slug        string   `json:"slug"` // explicit slug or name-derived; always present
	Name        string   `json:"name"`
	Detail      string   `json:"detail"`
	Description string   `json:"description,omitempty"`  // resources rows: prose instead of tags
	Website     *string  `json:"website"`                // null = no website (key always present)
	Icon        string   `json:"icon,omitempty"`         // repo-relative image path of the entry's own logo
	Desktop     string   `json:"desktop,omitempty"`      // distro rows: the default desktop's name
	DesktopIcon string   `json:"desktop_icon,omitempty"` // distro rows: that desktop's icon
	FlatpakID   string   `json:"flatpak_id,omitempty"`   // the installable unit, when present
	Appstream   string   `json:"appstream,omitempty"`    // "appstream://<flatpak_id>", derived
	Tags        []string `json:"tags"`                   // raw tag texts, may be empty
	Recommended bool     `json:"recommended"`
	MikesPick   bool     `json:"mikes_pick"`
	Alpha       bool     `json:"alpha"`
	Beta        bool     `json:"beta"`
	Advanced    bool     `json:"advanced"`
	WebApp      bool     `json:"web_app"`
	Unavailable bool     `json:"unavailable"`
	Sets        []string `json:"sets"` // preset selections: the_mike_way, all_recommended
}

// buildExport aggregates all data dirs under root into the export document.
func buildExport(root string) (*ExportDoc, error) {
	doc := &ExportDoc{
		SchemaVersion: exportSchemaVersion,
		GeneratedFrom: "yearofthelinuxdesktop.net",
	}
	for _, dir := range exportDirs {
		cats, err := exportDir(filepath.Join(root, "data", dir), dir)
		if err != nil {
			return nil, err
		}
		doc.Categories = append(doc.Categories, cats...)
	}
	return doc, nil
}

// exportDir loads one data directory (section or body, auto-detected) and
// returns one category per table that contains at least one app entry.
func exportDir(path, dirName string) ([]ExportCategory, error) {
	// Body dirs hold _section.json + body-block files (table/gallery/notice/
	// raw); apps-style dirs hold plain table files. Both load through
	// loadBody: a plain table file parses as a typeless body block.
	_, blocks, err := loadBody(path)
	if err != nil {
		return nil, err
	}
	order, err := bodyOrder(path)
	if err != nil {
		return nil, err
	}
	var cats []ExportCategory
	for i, b := range blocks {
		var t *Table
		switch b.Type {
		case "table":
			t = b.Table
		case "gallery":
			t = &b.Gallery.Table
		default: // notice / raw — prose, not entries
			continue
		}
		cat := ExportCategory{ID: dirName + "/" + order[i], Name: t.Name}
		cat.Entries = exportItems(t.Items)
		if len(cat.Entries) > 0 {
			cats = append(cats, cat)
		}
	}
	return cats, nil
}

// bodyOrder returns the file-slug order loadBody used: the configured
// section order, or sorted *.json files (minus _*) when order is empty.
func bodyOrder(dataDir string) ([]string, error) {
	section := &Section{}
	secPath := filepath.Join(dataDir, "_section.json")
	if _, err := os.Stat(secPath); err == nil {
		if err := readJSON(secPath, section); err != nil {
			return nil, err
		}
	}
	if len(section.Order) > 0 {
		return section.Order, nil
	}
	entries, err := os.ReadDir(dataDir)
	if err != nil {
		return nil, err
	}
	var order []string
	for _, e := range entries {
		name := e.Name()
		if strings.HasSuffix(name, ".json") && !strings.HasPrefix(name, "_") {
			order = append(order, strings.TrimSuffix(name, ".json"))
		}
	}
	sort.Strings(order)
	return order, nil
}

// exportItems flattens app entries out of a table's items, recursing into
// details blocks (desktops/distros "Other Options" groups), in file order.
// How-to folds (details "howto": true, e.g. per-distro Steam install
// commands) hold instructions, not entries, and are skipped.
func exportItems(items []Block) []ExportEntry {
	var out []ExportEntry
	for _, b := range items {
		switch b.Type {
		case "app":
			out = append(out, exportEntry(b.App))
		case "details":
			if !b.Details.Howto {
				out = append(out, exportItems(b.Details.Items)...)
			}
		}
	}
	return out
}

// exportEntry normalizes one AppItem into the stable export shape.
func exportEntry(a *AppItem) ExportEntry {
	slug := a.Slug
	if slug == "" {
		slug = slugify(a.Name)
	}
	e := ExportEntry{
		Slug:    slug,
		Name:    a.Name,
		Detail:  a.Detail,
		Website: a.Website,
		Icon:    a.Icon,
		Tags:    []string{},
		Sets:    []string{},
	}
	// distro rows carry the distro logo in icon2 and the desktop's in icon
	if a.Icon2 != "" {
		e.Icon = a.Icon2
		e.DesktopIcon = a.Icon
	}
	if a.PreX != "" {
		e.Desktop = plain(a.PreX)
	}
	if a.Description != nil {
		e.Description = *a.Description
	}
	if a.FlatpakID != "" {
		e.FlatpakID = a.FlatpakID
		e.Appstream = "appstream://" + a.FlatpakID
	}
	if a.Install != nil && a.Install.State == "unavailable" {
		e.Unavailable = true
	}
	for _, tag := range a.Tags {
		e.Tags = append(e.Tags, tag.Text)
		switch tag.Text {
		case "RECOMMENDED", "HIGHLY RECOMMENDED":
			e.Recommended = true
		case "Mike's Pick":
			e.MikesPick = true
		case "ALPHA STATUS":
			e.Alpha = true
		case "BETA STATUS":
			e.Beta = true
		case "ADVANCED":
			e.Advanced = true
		case "Web App", "Web App Option":
			e.WebApp = true
		}
	}
	if e.MikesPick {
		e.Sets = append(e.Sets, setTheMikeWay)
	}
	if e.Recommended {
		e.Sets = append(e.Sets, setAllRecommended)
	}
	return e
}

// marshalExport renders the document with a 2-space indent, no HTML
// escaping and a trailing newline, so output is byte-stable.
func marshalExport(doc *ExportDoc) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(doc); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// cmdExport implements: export [--out path] (default: stdout).
func cmdExport(args []string) int {
	fs := flag.NewFlagSet("export", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	out := fs.String("out", "", "write to file instead of stdout")
	if err := fs.Parse(args); err != nil {
		fmt.Fprintf(os.Stderr, "error: %s\n", err)
		return 2
	}
	root, err := findRoot()
	if err != nil {
		return fatal(err)
	}
	doc, err := buildExport(root)
	if err != nil {
		return fatal(err)
	}
	data, err := marshalExport(doc)
	if err != nil {
		return fatal(err)
	}
	if *out == "" {
		_, err = os.Stdout.Write(data)
	} else {
		err = os.WriteFile(*out, data, 0o644)
	}
	if err != nil {
		return fatal(err)
	}
	entries, flatpak := 0, 0
	sets := map[string]int{}
	for _, c := range doc.Categories {
		for _, e := range c.Entries {
			entries++
			if e.FlatpakID != "" {
				flatpak++
			}
			for _, s := range e.Sets {
				sets[s]++
			}
		}
	}
	fmt.Fprintf(os.Stderr, "exported %d entries in %d categories (%d with flatpak_id; %s=%d, %s=%d)\n",
		entries, len(doc.Categories), flatpak, setTheMikeWay, sets[setTheMikeWay], setAllRecommended, sets[setAllRecommended])
	return 0
}
