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

// ---------- whole-page golden ----------

// TestPageUpToDate: the committed index.html must be exactly what a fresh
// build of the committed data produces (the Updated date aside, which the
// build keeps as-is when nothing changed). Fails when data was edited without
// running `go run ./tools build`.
func TestPageUpToDate(t *testing.T) {
	s, err := loadSite("..")
	if err != nil {
		t.Fatal(err)
	}
	indexBytes, err := os.ReadFile("../index.html")
	if err != nil {
		t.Fatal(err)
	}
	current := string(indexBytes)
	page, problems, err := s.assemblePage(current, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) > 0 {
		t.Errorf("assembled page has problems: %v", problems)
	}
	if page != current {
		t.Errorf("index.html is out of date; run `go run ./tools build`:\n%s", strings.Join(regionDiffs(current, page), "\n"))
	}
}

func TestSiteDataValid(t *testing.T) {
	s, err := loadSite("..")
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range s.validateSite() {
		if len(r.problems) > 0 {
			t.Errorf("%s: %v", r.title, r.problems)
		}
	}
}

// writeFiles creates files (path -> content) under a fresh temp root.
func writeFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, content := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

const minimalTable = `{"id": "apps-x", "name": "X", "items": []}`

// A broken data file anywhere must stop the build, never be skipped.
func TestLoadSiteErrorsAreFatal(t *testing.T) {
	cases := map[string]map[string]string{
		"bad gaming-apps JSON": {
			"data/apps/x.json":        minimalTable,
			"data/gaming-apps/y.json": `{"id": "apps-y", "name": "Y", "items": [`,
		},
		"missing gaming-apps dir": {
			"data/apps/x.json": minimalTable,
		},
		"unknown field": {
			"data/apps/x.json":        `{"id": "apps-x", "name": "X", "items": [], "name_color": "halt"}`,
			"data/gaming-apps/y.json": minimalTable,
		},
		"missing region": {
			"data/apps/x.json":        minimalTable,
			"data/gaming-apps/y.json": minimalTable,
		},
	}
	for name, files := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := loadSite(writeFiles(t, files)); err == nil {
				t.Fatal("expected loadSite to fail")
			}
		})
	}
}

func TestStrictDecoding(t *testing.T) {
	root := writeFiles(t, map[string]string{
		"t.json": `{"id": "apps-x", "name": "X", "items": [{"type": "app", "name": "A", "detail": "d", "website": null, "name_colour": "x"}]}`,
	})
	var table Table
	err := readJSON(filepath.Join(root, "t.json"), &table)
	if err == nil || !strings.Contains(err.Error(), "name_colour") {
		t.Fatalf("expected an unknown-field error naming name_colour, got %v", err)
	}
}

// `build --only` without --stdout would splice one table over the whole
// Apps region; the guard must refuse before touching anything.
func TestBuildOnlyNeedsStdout(t *testing.T) {
	saved := os.Args
	defer func() { os.Args = saved }()
	os.Args = []string{"tools", "build", "--only", "web-browsers"}
	if code := cmdBuild(); code != 2 {
		t.Fatalf("cmdBuild(--only without --stdout) = %d, want 2", code)
	}
}

func TestRegionDiffsNamesRegion(t *testing.T) {
	page := "a\n" + markerApps[0] + "\nold\n" + markerApps[1] + "\n<span data-stat=\"apps\">1</span>\n"
	diffs := regionDiffs(page, strings.Replace(page, "old", "new", 1))
	if len(diffs) != 1 || !strings.HasPrefix(diffs[0], "APPS differs") || !strings.Contains(diffs[0], "index.html:3") {
		t.Errorf("regionDiffs = %v", diffs)
	}
	diffs = regionDiffs(page, strings.Replace(page, ">1<", ">2<", 1))
	if len(diffs) != 1 || !strings.HasPrefix(diffs[0], "outside the generated regions") {
		t.Errorf("regionDiffs = %v", diffs)
	}
}

// ---------- validator negative tests ----------

func TestValidateHTMLNegatives(t *testing.T) {
	broken := `
<a id="dup" href="#missing-anchor">x</a>
<a id="dup">y</a>
<img src="include/img/does-not-exist.avif">
<a href="https://example.com" target="_blank">no noopener</a>
<button type="button" class="btn cmd-copy" id="flatpak-ghost"></button>
<section class="shelf"><article class="pkg"></section>
<i class='bxl bx-windows'></i>
`
	problems := validateHTML(broken, "..", true)
	for _, want := range []string{"duplicate id", "anchor target missing", "local file not found", "noopener", "without a data-command", "imbalance", "does not exist in the bxl family"} {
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
			{Type: "app", App: &AppItem{Type: "app", Name: "X", Detail: "d",
				Icon: "missing.avif", FlatpakID: "not-a-rdnn!!", Website: &url, WebsiteSet: true,
				Tags: []Tag{{Text: "RECOMMENDED", Caution: true}}}},
			{Type: "app", App: &AppItem{Type: "app", Name: "X", Detail: "d",
				Icon: "include/img/icons/apps/vivaldi.avif", FlatpakID: "com.x.Y",
				Website: strp("https://x"), WebsiteSet: true}},
		},
	}}
	problems := validateSection(tables, "..", true)
	for _, want := range []string{"reverse-DNS", "not an http", "file not found", "collides", "can't carry an href or caution"} {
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

func TestEaseRender(t *testing.T) {
	table := &Table{
		Name:   "Readiness",
		Legend: []ChartLegend{{Color: "winblows", Label: "Great Linux apps", Icon: "bx bx-star"}},
		Scale: []ChartTick{
			{Value: 0, Label: "Not possible", Color: "halt"},
			{Value: 75, Label: "Usable with caveats", Color: "loonix"},
			{Value: 90, Label: "Nearly ready", Color: "winblows", Icon: "bxf bx-circle-half"},
			{Value: 100, Label: "Ready", Color: "terminal"},
		},
		Items: []Block{{Type: "bar", Bar: &BarBlock{Type: "bar", Label: "Gaming", Icon: "bx bx-joystick", Color: "winblows",
			Percent: 90, Short: "Gaming", Note: "Most games run.", Links: []Link{{Text: "Launchers", Href: "#apps-game-launchers"}}}}},
	}
	got := strings.Join(renderEaseBody(table, 0), "\n")
	for _, want := range []string{
		`<li class="rung" data-tone="blue">`,
		`<p class="ladder-empty"><i class='bx bx-check-circle' aria-hidden="true"></i>Nothing is rated Ready, Usable with caveats, or Not possible.</p>`,
		`<a href="#ease-gaming"><i class='bx bx-joystick' aria-hidden="true"></i>Gaming</a>`,
		`<article class="task" id="ease-gaming" data-tone="blue">`,
		`<span class="tier-badge"><i class='bxf bx-circle-half' aria-hidden="true"></i>Nearly ready</span>`,
		`<p class="task-avail"><i class='bx bx-star' aria-hidden="true"></i>Great Linux apps</p>`,
		`<ul class="task-links" aria-label="Apps for Gaming"><li><a href="#apps-game-launchers">Launchers</a></li></ul>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("ease render missing %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, `class="rung is-empty"`) {
		t.Errorf("empty tiers should not render as rungs:\n%s", got)
	}
	if easeTier(table.Scale, 74) != 0 || easeTier(table.Scale, 100) != 3 {
		t.Errorf("easeTier thresholds wrong")
	}
}

func TestStatusRender(t *testing.T) {
	lines := renderStatus(&StatusBlock{
		Type: "status", Status: "partial", Name: "VRR", Detail: "Variable refresh rate",
		Note: "GNOME keeps it behind a flag", Checked: "2026-08",
		Sources: []Tag{{Text: "Arch Wiki", Icon: "bx bx-link", Href: "https://wiki.archlinux.org"}},
	}, 0)
	got := strings.Join(lines, "\n")
	for _, want := range []string{
		`<li class="status-row" data-status="partial">`,
		`<i class='bxf bx-circle-half status-icon' aria-hidden="true"></i>`,
		`<h5 class="status-name">VRR</h5>`,
		`<p class="sr-only">Works, needs more development</p>`,
		`<p class="status-note">GNOME keeps it behind a flag</p>`,
		`<li class="chip chip-link"><a href="https://wiki.archlinux.org" target="_blank" rel="noopener"><i class='bx bx-link' aria-hidden="true"></i>Arch Wiki</a></li>`,
		`<li class="checked">Checked <time datetime="2026-08">Aug 2026</time></li>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("status render missing %q in:\n%s", want, got)
		}
	}
}

func TestItemBadgesAndFlags(t *testing.T) {
	lines, err := renderItem(&AppItem{
		Type: "app", Name: "Vivaldi", Detail: "Web browser", FlatpakID: "com.vivaldi.Vivaldi",
		Tags: []Tag{{Text: "RECOMMENDED"}, {Text: "Mike's Pick"}, {Text: "ADVANCED"}, {Text: "Chromium"},
			{Text: "Proprietary", Href: "https://example.com/license"}, {Text: "Google Services", Caution: true}},
		Website: strp("https://vivaldi.com"), WebsiteSet: true,
	}, 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Join(lines, "\n")
	for _, want := range []string{
		`<article class="pkg" data-flags="rec pick flatpak">`,
		`<li class="badge badge-rec" title="A great experience"><i class='bxf bx-star' aria-hidden="true"></i>Recommended</li>`,
		`<li class="badge badge-pick" title="What Mike uses"><i class='bxf bx-badge-check' aria-hidden="true"></i>Mike's pick</li>`,
		`<li class="badge badge-adv" title="For advanced users">`,
		`<p class="pkg-traits">Chromium, <a href="https://example.com/license" target="_blank" rel="noopener">Proprietary</a></p>`,
		`<p class="pkg-warn"><i class='bx bx-alert-circle' aria-hidden="true"></i>Google Services</p>`,
		`id="flatpak-vivaldi" data-command="flatpak install flathub com.vivaldi.Vivaldi"`,
		`<a href="appstream://com.vivaldi.Vivaldi" class="btn btn-sm btn-primary">Install</a>`,
		`<a href="https://vivaldi.com" class="btn btn-sm" target="_blank" rel="noopener">Website</a>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("item render missing %q in:\n%s", want, got)
		}
	}
}

// TestItemInstallVariants covers each install / copy-button combination.
func TestItemInstallVariants(t *testing.T) {
	cases := []struct {
		name      string
		item      AppItem
		want, not []string
	}{
		{"command only",
			AppItem{Name: "Av1an", Command: "cargo install av1an", Slug: "av1an"},
			[]string{`<article class="pkg">`, `id="cmd-av1an" data-command="cargo install av1an"`},
			[]string{"appstream://", "btn-primary"}},
		{"explicit copy_id",
			AppItem{Name: "Av1an", Command: "cargo install av1an", CopyID: "cargo-av1an"},
			[]string{`id="cargo-av1an"`}, nil},
		{"unavailable with hint",
			AppItem{Name: "Sims", CopyBox: &CopyBox{State: "unavailable", Value: "Runs through Steam"}},
			[]string{`<p class="pkg-note"><i class='bx bx-info-circle' aria-hidden="true"></i>Runs through Steam</p>`},
			[]string{"cmd-copy", "btn-primary"}},
		{"unavailable hint hidden by an install link",
			AppItem{Name: "Tool", CopyBox: &CopyBox{State: "unavailable", Value: "Download it"},
				Install: &Install{Label: "Install", Href: "https://example.com/dl"}},
			[]string{`<a href="https://example.com/dl" class="btn btn-sm btn-primary" target="_blank" rel="noopener">Install</a>`},
			[]string{"pkg-note", "cmd-copy"}},
		{"'Flatpak unavailable' placeholder is not shown",
			AppItem{Name: "Tool", CopyBox: &CopyBox{State: "unavailable", Value: "Flatpak unavailable"}},
			nil, []string{"pkg-note"}},
		{"install unavailable",
			AppItem{Name: "Tool", FlatpakID: "org.x.Tool", Install: &Install{State: "unavailable"}},
			[]string{`id="flatpak-tool"`}, []string{"btn-primary"}},
		{"launch label",
			AppItem{Name: "Web", Install: &Install{Label: "Launch", Href: "https://example.com/app"}},
			[]string{`target="_blank" rel="noopener">Launch</a>`}, nil},
		{"preview",
			AppItem{Name: "GNOME", Preview: "include/img/none.avif"},
			[]string{`<article class="pkg pkg--showcase">`, `<figure class="pkg-shot"><img loading="lazy" decoding="async" alt="GNOME desktop screenshot" src="include/img/none.avif"></figure>`}, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			c.item.Type, c.item.Detail = "app", "d"
			lines, err := renderItem(&c.item, 0, nil)
			if err != nil {
				t.Fatal(err)
			}
			got := strings.Join(lines, "\n")
			for _, w := range c.want {
				if !strings.Contains(got, w) {
					t.Errorf("missing %q in:\n%s", w, got)
				}
			}
			for _, n := range c.not {
				if strings.Contains(got, n) {
					t.Errorf("unexpected %q in:\n%s", n, got)
				}
			}
		})
	}
	if _, err := renderItem(&AppItem{Name: "X", Install: &Install{Label: "Install"}}, 0, nil); err == nil {
		t.Error("expected an error for an install button with neither href nor flatpak_id")
	}
	used := map[string]string{}
	a := &AppItem{Name: "Same", Command: "x"}
	if _, err := renderItem(a, 0, used); err != nil {
		t.Fatal(err)
	}
	if _, err := renderItem(a, 0, used); err == nil {
		t.Error("expected a copy-id collision error")
	}
}

func TestTocAndNav(t *testing.T) {
	tables := []Table{
		{ID: "apps-web", Name: "Web Browsers", TocLabel: "Browsers", Icon: "bx bx-globe", Items: []Block{
			{Type: "app", App: &AppItem{Name: "A"}},
			{Type: "details", Details: &DetailsBlock{Items: []Block{{Type: "app", App: &AppItem{Name: "B"}}}}},
		}},
		{ID: "apps-notes", Name: "Notes"},
	}
	sec := &Section{ExtraTocLinks: []TocLink{{Label: "Gaming", Anchor: "#gaming-apps"}}}
	toc := strings.Join(renderTocItems(sec, tables, 0), "\n")
	for _, want := range []string{
		`<li><a class="cat" href="#apps-web"><i class='bx bx-globe' aria-hidden="true"></i><span class="cat-name">Browsers</span><span class="cat-n">2</span></a></li>`,
		`<li><a class="cat" href="#apps-notes"><i class='bx bx-grid' aria-hidden="true"></i><span class="cat-name">Notes</span><span class="cat-n">0</span></a></li>`,
		`<li><a class="cat" href="#gaming-apps"><i class='bx bx-link' aria-hidden="true"></i><span class="cat-name">Gaming</span></a></li>`,
	} {
		if !strings.Contains(toc, want) {
			t.Errorf("toc missing %q in:\n%s", want, toc)
		}
	}
	nav := renderNavItems(tables, 0)
	if len(nav) != 2 || nav[0] != `<li><a href="#apps-web">Browsers</a></li>` || nav[1] != `<li><a href="#apps-notes">Notes</a></li>` {
		t.Errorf("nav = %q", nav)
	}
}

func TestComputeStats(t *testing.T) {
	app := func(flatpak string) Block {
		return Block{Type: "app", App: &AppItem{Name: "A", FlatpakID: flatpak}}
	}
	apps := []Table{
		{ID: "apps-a", Items: []Block{app("org.a.A"), app(""), {Type: "heading", Heading: &HeadingBlock{Text: "h"}}}},
		{ID: "apps-b", Items: []Block{app("org.b.B"),
			{Type: "details", Details: &DetailsBlock{Items: []Block{app("org.c.C")}}}}},
	}
	gaming := []Table{{ID: "apps-g", Items: []Block{app("com.valvesoftware.Steam")}}}
	scale := []ChartTick{{Value: 0, Label: "Not possible"}, {Value: 90, Label: "Nearly ready"}}
	region := []BodyBlock{
		{Type: "table", Table: &Table{Scale: scale, Items: []Block{
			{Type: "bar", Bar: &BarBlock{Label: "Gaming", Percent: 92}},
			{Type: "bar", Bar: &BarBlock{Label: "CAD", Percent: 40}},
		}}},
		{Type: "table", Table: &Table{Items: []Block{
			{Type: "status", Status: &StatusBlock{Status: "works"}},
			{Type: "status", Status: &StatusBlock{Status: "partial"}},
		}}},
	}
	got := computeStats(apps, gaming, [][]BodyBlock{region})
	want := map[string]string{
		"apps": "3", "gaming-apps": "1", "catalog": "4", "flatpaks": "3", "categories": "2",
		"features": "2", "features-works": "1",
		"ease:Gaming": "92", "tier:Gaming": "Nearly ready", "ease:CAD": "40", "tier:CAD": "Not possible",
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("stat %q = %q, want %q", k, got[k], v)
		}
	}
}

func TestStatsStamp(t *testing.T) {
	page := `<p><span data-stat="apps">0</span> apps, gaming <span data-stat="ease:Gaming">?</span>%</p><span data-stat="nope">x</span>`
	out, unknown := stampStats(page, map[string]string{"apps": "417", "ease:Gaming": "90"})
	if !strings.Contains(out, `<span data-stat="apps">417</span>`) || !strings.Contains(out, `<span data-stat="ease:Gaming">90</span>`) {
		t.Errorf("stats not stamped: %s", out)
	}
	if len(unknown) != 1 || unknown[0] != "nope" {
		t.Errorf("unknown keys = %v, want [nope]", unknown)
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
	if len(g.Shots) == 0 {
		t.Fatal("expected hyprland screenshots")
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
			Shots: []Shot{{Src: "missing-shot.avif", Alt: "a"}},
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

func TestValidateStatusGroups(t *testing.T) {
	status := func(st, name string) Block {
		return Block{Type: "status", Status: &StatusBlock{Type: "status", Status: st, Name: name, Detail: "d"}}
	}
	heading := func(text string) Block {
		return Block{Type: "heading", Heading: &HeadingBlock{Type: "heading", Text: text}}
	}
	table := Table{ID: "features", Name: "Features", Items: []Block{
		heading("Works"), status("works", "A"), status("works", "B"),
		heading("Partly"), status("partial", "C"), status("works", "D"),
		{Type: "app", App: &AppItem{Type: "app", Name: "E", Detail: "d", Website: nil, WebsiteSet: true, Tags: []Tag{{Text: "t"}}}},
	}}
	problems := validateTable(&table, "..", false)
	for _, want := range []string{`group "Partly" mixes statuses "partial" and "works" (D)`, `only hold heading and status blocks, not "app"`} {
		if !anyContains(problems, want) {
			t.Errorf("expected %q, got %v", want, problems)
		}
	}
	if anyContains(problems, `group "Works"`) {
		t.Errorf("uniform group flagged: %v", problems)
	}
}

func TestValidateEaseNegatives(t *testing.T) {
	table := Table{ID: "ease", Name: "Ease",
		Legend: []ChartLegend{{Color: "purpl", Label: "Apps"}},
		Scale:  []ChartTick{{Value: 0, Label: "Not possible", Color: "halt"}, {Value: 0, Label: "", Color: "halt"}},
		Items:  []Block{{Type: "bar", Bar: &BarBlock{Type: "bar", Label: "X", Icon: "bx bx-joystick", Color: "winblows", Percent: 50}}},
	}
	problems := validateTable(&table, "..", false)
	for _, want := range []string{"palette", "listed twice", "missing label"} {
		if !anyContains(problems, want) {
			t.Errorf("expected a violation containing %q, got %v", want, problems)
		}
	}
}

func TestValidateCatalogAndSectionMeta(t *testing.T) {
	if p := validateCatalog([]Table{{ID: "web", Name: "Web"}, {ID: "apps-ok", Name: "OK"}}); len(p) != 1 || !strings.Contains(p[0], `"web"`) {
		t.Errorf("validateCatalog = %v", p)
	}
	dir := writeFiles(t, map[string]string{"a.json": "{}", "b.json": "{}", "_notes.json": "{}"})
	p := validateSectionMeta(dir, &Section{Order: []string{"a"}, ExtraTocLinks: []TocLink{{Label: "X", Anchor: "nohash"}}})
	for _, want := range []string{"b.json is not listed", "needs a label and a #anchor"} {
		if !anyContains(p, want) {
			t.Errorf("expected %q, got %v", want, p)
		}
	}
	if anyContains(p, "_notes.json") {
		t.Errorf("_-prefixed files must be ignored: %v", p)
	}
}
