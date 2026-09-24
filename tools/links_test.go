package main

// links_test.go — tests for the external-link checker (links.go):
// URL extraction (structured fields + hrefs in raw HTML), GENERATED-region
// stripping, the classifier, and live probing against httptest servers.

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// ---------- extraction ----------

func TestTableLinks(t *testing.T) {
	table := &Table{
		Name: "T",
		Items: []Block{
			{Type: "app", App: &AppItem{
				Type: "app", Name: "A", Detail: "d",
				Website: strp("https://example.com"),
				Install: &Install{Label: "Install", Href: "https://example.com/download"},
				Tags:    []Tag{{Text: "docs", Href: "https://docs.example.com"}, {Text: "plain"}},
			}},
			{Type: "notice", Notice: &NoticeBlock{Type: "notice", Style: "info",
				HeadingHTML: `see <a href="https://notice.example.com">x</a>`,
				ContentHTML: `<p><a href='https://content.example.com'>y</a> and <a href="#local">z</a></p>`}},
			{Type: "raw", Raw: &RawBlock{Type: "raw", HTML: `<a href="https://raw.example.com">r</a>`}},
			{Type: "details", Details: &DetailsBlock{Type: "details", Summary: "s", Items: []Block{
				{Type: "app", App: &AppItem{Type: "app", Name: "B", Detail: "d", Website: strp("https://nested.example.com")}},
			}}},
		},
		NotesHTML: strp(`<a href="https://notes.example.com">notes</a>`),
	}
	got := tableLinks(table)
	for _, want := range []string{
		"https://example.com", "https://example.com/download", "https://docs.example.com",
		"https://notice.example.com", "https://content.example.com", "https://raw.example.com",
		"https://nested.example.com", "https://notes.example.com",
	} {
		if !slices.Contains(got, want) {
			t.Errorf("missing %s in %v", want, got)
		}
	}
	for _, notWant := range []string{"#local", "", "plain"} {
		if slices.Contains(got, notWant) {
			t.Errorf("unexpected %q in %v", notWant, got)
		}
	}
}

func TestHTMLHrefs(t *testing.T) {
	html := `
	<a href="https://a.example.com">a</a>
	<a href='http://b.example.com'>b</a>
	<a href="https://c.example.com/?x=1&amp;y=2">c</a>
	<a href="#anchor">local</a>
	<a href="mailto:x@y.z">mail</a>
	<a href="relative/page.html">rel</a>
	<a href="appstream://org.x.Y">appstream</a>
	`
	got := htmlHrefs(html)
	want := []string{"https://a.example.com", "http://b.example.com", "https://c.example.com/?x=1&y=2"}
	if !slices.Equal(got, want) {
		t.Fatalf("htmlHrefs = %v, want %v", got, want)
	}
}

func TestStripGenerated(t *testing.T) {
	index := strings.Join([]string{
		`<a href="https://hand.example.com">hand</a>`,
		markerApps[0],
		`<a href="https://gen.example.com">gen</a>`,
		markerApps[1],
		`mid`,
		regionDefs[0].markers[0],
		`<a href="https://gen2.example.com">gen2</a>`,
		regionDefs[0].markers[1],
		`<a href="https://footer.example.com">foot</a>`,
	}, "\n")
	got := htmlHrefs(stripGenerated(index))
	want := []string{"https://hand.example.com", "https://footer.example.com"}
	if !slices.Equal(got, want) {
		t.Fatalf("hrefs after strip = %v, want %v", got, want)
	}
}

func TestCollectExternalLinks(t *testing.T) {
	root := t.TempDir()
	write := func(rel, content string) {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("data/apps/_section.json", `{"order":["t"]}`)
	write("data/apps/t.json", `{"name":"T","items":[
		{"type":"app","name":"A","detail":"d","website":"https://w.example.com","flatpak_id":"org.example.A"},
		{"type":"raw","html":"<a href=\"https://raw.example.com\">r</a>"}]}`)
	write("index.html", strings.Join([]string{
		`<a href="https://hand.example.com">hand</a>`,
		markerApps[0],
		`<a href="https://w.example.com">dup of data link</a>`,
		markerApps[1],
	}, "\n"))
	got, err := collectExternalLinks(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"https://hand.example.com", "https://raw.example.com", "https://w.example.com"}
	if !slices.Equal(got, want) {
		t.Fatalf("collectExternalLinks = %v, want %v", got, want)
	}
	ids, err := collectFlatpakIDs(root)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(ids, []string{"org.example.A"}) {
		t.Fatalf("collectFlatpakIDs = %v", ids)
	}
}

func TestStatusAndNoteLinks(t *testing.T) {
	table := &Table{Name: "T", Items: []Block{
		{Type: "status", Status: &StatusBlock{Type: "status", Status: "works", Name: "S",
			Detail: `see <a href="https://detail.example.com">x</a>`, Note: `<a href="https://note.example.com">n</a>`,
			Sources: []Tag{{Text: "src", Href: "https://source.example.com"}}}},
		{Type: "bar", Bar: &BarBlock{Type: "bar", Label: "B", Note: `<a href="https://bar.example.com">b</a>`,
			Links: []Link{{Text: "in page", Href: "#apps-x"}}}},
		{Type: "app", App: &AppItem{Type: "app", Name: "A", Description: strp(`<a href="https://desc.example.com">d</a>`),
			CopyBox: &CopyBox{State: "unavailable", Value: `<a href="https://box.example.com">get it</a>`}}},
	}}
	got := tableLinks(table)
	for _, want := range []string{"https://detail.example.com", "https://note.example.com", "https://source.example.com",
		"https://bar.example.com", "https://desc.example.com", "https://box.example.com"} {
		if !slices.Contains(got, want) {
			t.Errorf("missing %s in %v", want, got)
		}
	}
	if slices.Contains(got, "#apps-x") {
		t.Errorf("in-page link collected: %v", got)
	}
}

func TestProbeFlathub(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/summary/org.gone.App":
			http.NotFound(w, r)
		case "/summary/org.flaky.App":
			w.WriteHeader(http.StatusBadGateway)
		case "/eol/message/org.old.App":
			w.Write([]byte(`"This application is end-of-life."`))
		case "/eol/message/org.good.App":
			w.Write([]byte(`null`))
		case "/eol/rebase":
			w.Write([]byte(`{"org.new.App": ["org.old.App"]}`))
		default:
			w.Write([]byte(`{}`))
		}
	}))
	defer srv.Close()
	saved := flathubAPI
	flathubAPI = srv.URL
	defer func() { flathubAPI = saved }()

	results := checkFlathub([]string{"org.good.App", "org.gone.App", "org.old.App", "org.flaky.App"}, 2, 5*time.Second)
	want := []struct {
		class  linkClass
		detail string
	}{
		{linkOK, ""},
		{linkBroken, "not on Flathub"},
		{linkBroken, "end-of-life on Flathub: This application is end-of-life. (replaced by org.new.App)"},
		{linkUncertain, "summary HTTP 502"},
	}
	for i, w := range want {
		if results[i].class != w.class || results[i].detail != w.detail {
			t.Errorf("%s: got (%v, %q), want (%v, %q)", results[i].url, results[i].class, results[i].detail, w.class, w.detail)
		}
	}
}

// ---------- classification ----------

func TestClassifyStatus(t *testing.T) {
	cf := http.Header{"Server": {"cloudflare"}}
	cfRay := http.Header{"Cf-Ray": {"abc123-FRA"}}
	plain := http.Header{"Server": {"nginx"}}
	cases := []struct {
		name   string
		status int
		h      http.Header
		host   string
		want   linkClass
	}{
		{"ok", 200, plain, "example.com", linkOK},
		{"redirect-survivor", 301, plain, "example.com", linkOK},
		{"not-found", 404, plain, "example.com", linkBroken},
		{"server-error", 500, plain, "example.com", linkBroken},
		{"plain-403", 403, plain, "example.com", linkBroken},
		{"cloudflare-403", 403, cf, "example.com", linkUncertain},
		{"cf-ray-429", 429, cfRay, "example.com", linkUncertain},
		{"akamai-406", 406, http.Header{"Server": {"AkamaiGHost"}}, "example.com", linkUncertain},
		{"linkedin-999", 999, plain, "www.linkedin.com", linkUncertain},
		{"linkedin-403", 403, plain, "www.linkedin.com", linkUncertain},
		{"other-999", 999, plain, "example.com", linkUncertain}, // 999 is never a legit response
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := classifyStatus(c.status, c.h, c.host); got != c.want {
				t.Errorf("classifyStatus(%d, %v, %s) = %d, want %d", c.status, c.h, c.host, got, c.want)
			}
		})
	}
}

// ---------- probing ----------

func testMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/ok", func(w http.ResponseWriter, r *http.Request) {})
	mux.HandleFunc("/missing", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(404) })
	mux.HandleFunc("/no-head", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			w.WriteHeader(405)
			return
		}
		w.WriteHeader(200)
	})
	mux.HandleFunc("/no-head-400", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			w.WriteHeader(400)
			return
		}
		w.WriteHeader(200)
	})
	mux.HandleFunc("/no-head-403", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			w.WriteHeader(403)
			return
		}
		w.WriteHeader(200)
	})
	mux.HandleFunc("/loop", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			http.Redirect(w, r, "/loop", http.StatusFound) // redirect loop on HEAD
			return
		}
		w.WriteHeader(200)
	})
	mux.HandleFunc("/cf", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Server", "cloudflare")
		w.WriteHeader(403)
	})
	mux.HandleFunc("/li", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(999) })
	mux.HandleFunc("/browser-wall", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.UserAgent(), "Mozilla/") {
			w.WriteHeader(403) // refuses "browsers" that can't run its challenge
		}
	})
	mux.HandleFunc("/forbidden", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(403) })
	mux.HandleFunc("/redirect", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/ok", http.StatusFound)
	})
	mux.HandleFunc("/slow", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
	})
	return mux
}

func TestProbe(t *testing.T) {
	srv := httptest.NewServer(testMux())
	defer srv.Close()
	client := &http.Client{Timeout: 5 * time.Second}
	cases := []struct {
		url  string
		want linkClass
	}{
		{srv.URL + "/ok", linkOK},
		{srv.URL + "/redirect", linkOK},      // followed to /ok
		{srv.URL + "/no-head", linkOK},       // GET fallback after HEAD 405
		{srv.URL + "/no-head-400", linkOK},   // GET fallback after HEAD 400
		{srv.URL + "/no-head-403", linkOK},   // GET fallback after HEAD 403
		{srv.URL + "/loop", linkOK},          // GET fallback after HEAD redirect loop
		{srv.URL + "/missing", linkBroken},   // 404
		{srv.URL + "/cf", linkUncertain},     // cloudflare 403
		{srv.URL + "/li", linkUncertain},     // 999
		{srv.URL + "/browser-wall", linkOK},  // 403 for browsers, 200 for the tool UA
		{srv.URL + "/forbidden", linkBroken}, // 403 for everyone
		{"http://127.0.0.1:1/", linkBroken},  // connection refused
	}
	for _, c := range cases {
		if got := probe(client, c.url); got.class != c.want {
			t.Errorf("probe(%s) = class %d (status %d, %q), want %d", c.url, got.class, got.status, got.detail, c.want)
		}
	}
}

func TestClassifyProbeError(t *testing.T) {
	akamai := &url.Error{Op: "Get", URL: "https://x", Err: errors.New("stream error: stream ID 1; INTERNAL_ERROR; received from peer")}
	if class, _ := classifyProbeError(akamai); class != linkUncertain {
		t.Errorf("h2 stream reset = class %d, want UNCERTAIN", class)
	}
	refused := &url.Error{Op: "Get", URL: "https://x", Err: errors.New("dial tcp 127.0.0.1:1: connect: connection refused")}
	if class, _ := classifyProbeError(refused); class != linkBroken {
		t.Errorf("connection refused = class %d, want BROKEN", class)
	}
}

func TestProbeTimeout(t *testing.T) {
	srv := httptest.NewServer(testMux())
	defer srv.Close()
	client := &http.Client{Timeout: 50 * time.Millisecond}
	got := probe(client, srv.URL+"/slow")
	if got.class != linkBroken || got.detail != "timeout" {
		t.Errorf("probe(/slow) = class %d, detail %q — want BROKEN/timeout", got.class, got.detail)
	}
}

func TestCheckLinksPool(t *testing.T) {
	srv := httptest.NewServer(testMux())
	defer srv.Close()
	urls := []string{srv.URL + "/missing", srv.URL + "/ok", srv.URL + "/cf"}
	got := checkLinks(urls, 4, 5*time.Second)
	if len(got) != 3 {
		t.Fatalf("got %d results, want 3", len(got))
	}
	// results must come back in input order
	want := []linkClass{linkBroken, linkOK, linkUncertain}
	for i, r := range got {
		if r.url != urls[i] || r.class != want[i] {
			t.Errorf("result %d = %s class %d, want %s class %d", i, r.url, r.class, urls[i], want[i])
		}
	}
	if got := checkLinks(nil, 4, time.Second); len(got) != 0 {
		t.Errorf("empty input: got %d results", len(got))
	}
}
