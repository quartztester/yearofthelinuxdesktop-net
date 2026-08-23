package main

// main_test.go — unit tests for the build tools.
// Run from the repo root: go test ./tools

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestMain arms the image-dimension resolver at the repo root so golden
// round-trip tests render the same width/height attributes the committed
// index.html carries.
func TestMain(m *testing.M) {
	wd, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	setImgRoot(filepath.Dir(wd))
	os.Exit(m.Run())
}

// ---------- splice ----------

const spliceFixture = "A\n" +
	"    <!-- GENERATED:APPS-TOC:BEGIN -->\nold-toc\n    <!-- GENERATED:APPS-TOC:END -->\n" +
	"B\n" +
	"    <!-- GENERATED:APPS:BEGIN -->\nold\n    <!-- GENERATED:APPS:END -->\n" +
	"C\n"

func TestSpliceHappyPath(t *testing.T) {
	out, err := spliceIntoIndex("NEW-SECTION", "NEW-TOC", spliceFixture)
	if err != nil {
		t.Fatal(err)
	}
	want := "A\n" +
		"    <!-- GENERATED:APPS-TOC:BEGIN -->\nNEW-TOC\n    <!-- GENERATED:APPS-TOC:END -->\n" +
		"B\n" +
		"    <!-- GENERATED:APPS:BEGIN -->\nNEW-SECTION\n    <!-- GENERATED:APPS:END -->\n" +
		"C\n"
	if out != want {
		t.Fatalf("splice mismatch:\n--- got ---\n%s\n--- want ---\n%s", out, want)
	}
}

func TestSpliceMissingMarkers(t *testing.T) {
	if _, err := spliceRegion("x\ny\n", markerApps[0], markerApps[1], "z"); err == nil {
		t.Fatal("expected error on missing markers")
	}
}

func TestSpliceUnbalanced(t *testing.T) {
	bad := markerApps[1] + "\nx\n" + markerApps[0] + "\n"
	if _, err := spliceRegion(bad, markerApps[0], markerApps[1], "z"); err == nil {
		t.Fatal("expected error on unbalanced markers")
	}
}

func TestSpliceDuplicateMarkers(t *testing.T) {
	dup := markerApps[0] + "\n" + markerApps[0] + "\n" + markerApps[1] + "\n"
	if _, err := spliceRegion(dup, markerApps[0], markerApps[1], "z"); err == nil {
		t.Fatal("expected error on duplicate markers")
	}
}

// ---------- slug / copy-box derivation ----------

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Vivaldi":            "vivaldi",
		"KDE Spectacle":      "kde-spectacle",
		"1Password":          "1password",
		"Ungoogled Chromium": "ungoogled-chromium",
	}
	for in, want := range cases {
		if got := slugify(in); got != want {
			t.Errorf("slugify(%q) = %q, want %q", in, got, want)
		}
	}
}

// ---------- golden round-trip (pilot) ----------

// TestPilotRoundTrip is the migration gate: the web-browsers table rendered
// from data/apps/web-browsers.json must be byte-identical to the source block
// in index.html.
func TestPilotRoundTrip(t *testing.T) {
	var table Table
	if err := readJSON("../data/apps/web-browsers.json", &table); err != nil {
		t.Fatal(err)
	}
	lines, err := renderBoxTable(&table, 3, nil)
	if err != nil {
		t.Fatal(err)
	}
	indexBytes, err := os.ReadFile("../index.html")
	if err != nil {
		t.Fatal(err)
	}
	source, err := findBoxTableBlock(string(indexBytes), "apps-web-browsers")
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(lines, "\n"); got != source {
		t.Fatalf("round-trip mismatch: %s", firstDiff(source, got))
	}
}

// TestExtractPilotByteEqual checks the extractor against the committed data
// file: extract -> marshal must reproduce the Python-compatible JSON exactly.
func TestExtractPilotByteEqual(t *testing.T) {
	indexBytes, err := os.ReadFile("../index.html")
	if err != nil {
		t.Fatal(err)
	}
	table, err := extractTable(string(indexBytes), "apps-web-browsers")
	if err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir() + "/web-browsers.json"
	if err := writeJSON(tmp, table); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(tmp)
	want, err := os.ReadFile("../data/apps/web-browsers.json")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Fatalf("extracted JSON differs from data/apps/web-browsers.json:\n%.400s", firstDiff(string(want), string(got)))
	}
}

// ---------- validator negative tests ----------

func TestValidateHTMLNegatives(t *testing.T) {
	broken := `
<a id="dup" href="#missing-anchor">x</a>
<a id="dup">y</a>
<img src="include/img/does-not-exist.avif">
<a href="https://example.com" target="_blank">no noopener</a>
<div class="copy-box" onclick="copy('flatpak-ghost')"><input type="text" readonly id="flatpak-other" value="x"></div>
<item><tags></item>
`
	problems := validateHTML(broken, "..", true)
	for _, want := range []string{"duplicate id", "anchor target missing", "local file not found", "noopener", "no matching input id", "imbalance"} {
		if !anyContains(problems, want) {
			t.Errorf("expected a violation containing %q, got %v", want, problems)
		}
	}
}

func TestValidateDataNegatives(t *testing.T) {
	url := "ftp://x"
	tables := []Table{{
		ID: "apps-bad", Name: "Bad",
		Items: []Block{
			{Type: "app", App: &AppItem{Type: "app", Name: "X", NameColor: "purpl", Detail: "d",
				Icon: "missing.avif", FlatpakID: "not-a-rdnn!!", Website: &url, WebsiteSet: true}},
			{Type: "app", App: &AppItem{Type: "app", Name: "X", Detail: "d",
				Icon: "include/img/icons/apps/vivaldi.avif", FlatpakID: "com.x.Y",
				Website: strp("https://x"), WebsiteSet: true}},
		},
	}}
	problems := validateSection(tables, "..", true)
	for _, want := range []string{"palette", "reverse-DNS", "not http", "file not found", "collides"} {
		if !anyContains(problems, want) {
			t.Errorf("expected a violation containing %q, got %v", want, problems)
		}
	}
}

func strp(s string) *string { return &s }

func anyContains(list []string, sub string) bool {
	for _, s := range list {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

// ---------- new variants (state bars/status, galleries, regions) ----------

func TestBarRender(t *testing.T) {
	lines, err := renderBlock(Block{Type: "bar", Bar: &BarBlock{
		Type: "bar", Label: "Gaming", Icon: "bx bx-joystick", Color: "winblows", Percent: 90,
	}}, 5, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"                    <item>",
		`                        <bar-wrapper class="bg hollow winblows">`,
		`                            <bar class="bg winblows" style="width: 90%;"><name><i class='bx bx-joystick' ></i> Gaming</name><per>90</per></bar>`,
		"                        </bar-wrapper>",
		"                    </item>",
	}
	if strings.Join(lines, "\n") != strings.Join(want, "\n") {
		t.Fatalf("bar render mismatch:\n%s", strings.Join(lines, "\n"))
	}
}

func TestStatusRender(t *testing.T) {
	lines, err := renderBlock(Block{Type: "status", Status: &StatusBlock{
		Type: "status", Icon: "bxf bx-check-circle color terminal",
		Name: "HDR", NameColor: "neutron", Detail: "HDR Display Support",
	}}, 5, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"                    <item>",
		`                        <pre-status><i class='bxf bx-check-circle color terminal'></i></pre-status>`,
		"                        <item-meta>",
		`                            <name class="color neutron">HDR</name>`,
		"                            <detail>HDR Display Support</detail>",
		"                        </item-meta>",
		"                        <tags>",
		"                        </tags>",
		"                    </item>",
	}
	if strings.Join(lines, "\n") != strings.Join(want, "\n") {
		t.Fatalf("status render mismatch:\n%s", strings.Join(lines, "\n"))
	}
}

// TestRegionsRoundTrip is the post-cutover golden gate: every body region in
// index.html must be byte-identical to the rendering of its data files.
func TestRegionsRoundTrip(t *testing.T) {
	indexBytes, err := os.ReadFile("../index.html")
	if err != nil {
		t.Fatal(err)
	}
	for _, def := range regionDefs {
		_, blocks, err := loadBody("../data/" + def.name)
		if err != nil {
			t.Fatalf("%s: %s", def.name, err)
		}
		oc := roundTripRegion(def, blocks, string(indexBytes))
		if !oc.ident || len(oc.failures) > 0 {
			t.Errorf("%s: not byte-identical: %v", def.name, oc.failures)
		}
	}
}

func TestGalleryHyprlandVideo(t *testing.T) {
	_, blocks, err := loadBody("../data/desktops")
	if err != nil {
		t.Fatal(err)
	}
	var g *GalleryBlock
	for _, b := range blocks {
		if b.Type == "gallery" && b.Gallery.Summary == "Hyprland" {
			g = b.Gallery
		}
	}
	if g == nil {
		t.Fatal("hyprland gallery not found")
	}
	if g.Video == nil || g.Video.ID != "hyprland-video" || g.Video.Poster == "" || g.Video.Src == "" {
		t.Fatalf("hyprland video not extracted: %+v", g.Video)
	}
	if len(g.Shots) != 3 {
		t.Fatalf("expected 3 hyprland shots, got %d", len(g.Shots))
	}
	for _, f := range []string{g.Video.Poster, g.Video.Src} {
		if _, err := os.Stat("../" + f); err != nil {
			t.Errorf("video file missing: %s", f)
		}
	}
}

func TestValidateBodyNegatives(t *testing.T) {
	blocks := []BodyBlock{
		{Type: "gallery", Gallery: &GalleryBlock{
			Type: "gallery", Summary: "X",
			Table: Table{Name: "T", Items: []Block{{Type: "app", App: &AppItem{
				Type: "app", Name: "A", Detail: "d", Icon: "include/img/icons/apps/vivaldi.avif",
				Website: strp("https://x"), WebsiteSet: true}}}},
			Shots: []Shot{{Src: "missing-shot.avif", Alt: "a", Class: "full"}},
			Video: &Video{ID: "v", Poster: "missing-poster.avif", Src: "missing.webm", Type: "video/webm", Fallback: "f"},
		}},
		{Type: "notice", Notice: &NoticeBlock{Type: "notice", Style: "bogus", HeadingHTML: "h", ContentHTML: "c"}},
		{Type: "raw", Raw: &RawBlock{Type: "raw"}},
	}
	problems := validateBody(blocks, "..")
	for _, want := range []string{"screenshot file not found", "video file not found", "not info|warn", "raw block missing html"} {
		if !anyContains(problems, want) {
			t.Errorf("expected violation %q, got %v", want, problems)
		}
	}
}
