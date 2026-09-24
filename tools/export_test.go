package main

// export_test.go — tests for the export document (public contract).
// Run from the repo root: go test ./tools

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"testing"
)

var updateGolden = flag.Bool("update", false, "rewrite golden export testdata")

func mustBuildExport(t *testing.T) *ExportDoc {
	t.Helper()
	doc, err := buildExport("..")
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

// TestExportDeterministic: two independent builds must be byte-identical.
func TestExportDeterministic(t *testing.T) {
	a, err := marshalExport(mustBuildExport(t))
	if err != nil {
		t.Fatal(err)
	}
	b, err := marshalExport(mustBuildExport(t))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Fatal("export output is not deterministic")
	}
}

// TestExportGoldenWebBrowsers pins one known category byte-for-byte.
func TestExportGoldenWebBrowsers(t *testing.T) {
	doc := mustBuildExport(t)
	var cat *ExportCategory
	for i := range doc.Categories {
		if doc.Categories[i].ID == "apps/web-browsers" {
			cat = &doc.Categories[i]
		}
	}
	if cat == nil {
		t.Fatal("category apps/web-browsers not found in export")
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(cat); err != nil {
		t.Fatal(err)
	}
	golden := "testdata/export-apps-web-browsers.golden.json"
	if *updateGolden {
		if err := os.WriteFile(golden, buf.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(buf.Bytes(), want) {
		t.Fatalf("apps/web-browsers export differs from %s (go test ./tools -run Golden -update to refresh)", golden)
	}
}

// TestExportFlatpakEntriesHaveSlugAndName: every installable entry must be
// addressable — flatpak_id implies slug and name.
func TestExportFlatpakEntriesHaveSlugAndName(t *testing.T) {
	doc := mustBuildExport(t)
	for _, c := range doc.Categories {
		for _, e := range c.Entries {
			if e.FlatpakID == "" {
				continue
			}
			if e.Slug == "" || e.Name == "" {
				t.Errorf("%s: entry with flatpak_id %q missing slug (%q) or name (%q)",
					c.ID, e.FlatpakID, e.Slug, e.Name)
			}
		}
	}
}

// TestExportSetsMatchFlags: set membership must be exactly the boolean
// flags — the_mike_way == mikes_pick, all_recommended == recommended.
func TestExportSetsMatchFlags(t *testing.T) {
	doc := mustBuildExport(t)
	inSet := func(e ExportEntry, set string) bool {
		for _, s := range e.Sets {
			if s == set {
				return true
			}
		}
		return false
	}
	for _, c := range doc.Categories {
		for _, e := range c.Entries {
			if inSet(e, setTheMikeWay) != e.MikesPick {
				t.Errorf("%s/%s: the_mike_way membership != mikes_pick", c.ID, e.Slug)
			}
			if inSet(e, setAllRecommended) != e.Recommended {
				t.Errorf("%s/%s: all_recommended membership != recommended", c.ID, e.Slug)
			}
		}
	}
}

// TestExportShape pins the v2 semantics: how-to folds aren't entries, and
// distro rows export their own logo with the desktop's alongside.
func TestExportShape(t *testing.T) {
	entries := exportItems([]Block{
		{Type: "app", App: &AppItem{Name: "Fedora KDE", Icon: "kde.avif", Icon2: "fedora.avif", PreX: "KDE Plasma"}},
		{Type: "details", Details: &DetailsBlock{Howto: true, Items: []Block{{Type: "app", App: &AppItem{Name: "Arch Family"}}}}},
		{Type: "details", Details: &DetailsBlock{Items: []Block{{Type: "app", App: &AppItem{Name: "Other", Icon: "o.avif"}}}}},
	})
	if len(entries) != 2 {
		t.Fatalf("got %d entries, want 2 (how-to fold skipped): %+v", len(entries), entries)
	}
	if e := entries[0]; e.Icon != "fedora.avif" || e.DesktopIcon != "kde.avif" || e.Desktop != "KDE Plasma" {
		t.Errorf("distro row = %+v", e)
	}
	if e := entries[1]; e.Icon != "o.avif" || e.DesktopIcon != "" {
		t.Errorf("plain row = %+v", e)
	}
	if doc := mustBuildExport(t); doc.SchemaVersion != 2 {
		t.Errorf("schema_version = %d", doc.SchemaVersion)
	}
}
