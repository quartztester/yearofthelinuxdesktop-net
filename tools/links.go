package main

// links.go — external-link checker (validate --external-links).
//
// Collects every unique http(s) href from the data files — website/install/
// tag URLs plus hrefs embedded in notes_html, notice content_html and raw
// blocks — and from the hand-written parts of index.html (GENERATED marker
// regions are stripped first so generated links are not double-reported),
// then probes them concurrently and classifies each as OK / UNCERTAIN /
// BROKEN. net/http only; nothing is cached.

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// linkUserAgent is a real browser UA: many sites answer obvious bots with
// 403s, which would flood the report with false BROKENs.
const linkUserAgent = "Mozilla/5.0 (X11; Linux x86_64; rv:128.0) Gecko/20100101 Firefox/128.0"

type linkClass int

const (
	linkOK linkClass = iota
	linkUncertain
	linkBroken
)

// linkResult is the probe outcome for one URL.
type linkResult struct {
	url    string
	class  linkClass
	status int    // HTTP status code, 0 on transport error
	detail string // transport error text (status == 0)
}

// ---------- classification ----------

// uncertainStatuses are the codes bot-shield fronts use to refuse
// non-browser agents — UNCERTAIN only when such a front is detected,
// otherwise plain BROKEN.
var uncertainStatuses = map[int]bool{403: true, 406: true, 429: true}

// botShieldFronts are the CDN/bot-shield products we recognize in the
// Server header (lowercase substrings).
var botShieldFronts = []string{"cloudflare", "akamai", "fastly", "sucuri", "incapsula"}

// botShield reports whether the response came from a known bot-shield front.
func botShield(h http.Header) bool {
	if h.Get("cf-ray") != "" { // Cloudflare stamps this on every response
		return true
	}
	server := strings.ToLower(h.Get("Server"))
	for _, front := range botShieldFronts {
		if strings.Contains(server, front) {
			return true
		}
	}
	return false
}

// classifyStatus maps a probe outcome to OK / UNCERTAIN / BROKEN. The
// UNCERTAIN list is deliberately short and documented — anti-bot patterns we
// actually expect, not a general "maybe" bucket:
//   - 403/406/429 served by a bot-shield front (Cloudflare, Akamai, Fastly,
//     Sucuri, Incapsula — via cf-ray or the Server header): the front refuses
//     non-browser agents; a real browser usually gets through.
//   - 999: non-standard code used by LinkedIn (and some nginx bot-blocks) to
//     refuse non-browser agents.
//   - any 403/429 from linkedin.com: LinkedIn refuses every non-browser agent.
//   - (transport level, in classifyProbeError) an HTTP/2 stream reset with
//     INTERNAL_ERROR before any response: Akamai's bot-manager signature.
//
// 2xx/3xx = OK (the client follows redirects); anything else = BROKEN.
// Transport errors (DNS, refused, timeout) are BROKEN at the caller.
func classifyStatus(status int, h http.Header, host string) linkClass {
	if status >= 200 && status < 400 {
		return linkOK
	}
	host = strings.ToLower(host)
	linkedin := host == "linkedin.com" || strings.HasSuffix(host, ".linkedin.com")
	switch {
	case status == 999:
		return linkUncertain
	case linkedin && (status == 403 || status == 429):
		return linkUncertain
	case uncertainStatuses[status] && botShield(h):
		return linkUncertain
	}
	return linkBroken
}

// ---------- extraction ----------

var hrefAttrRe = regexp.MustCompile(`(?i)\bhref\s*=\s*(?:"([^"]*)"|'([^']*)')`)

// htmlHrefs returns the external http(s) href values in an HTML fragment,
// entity-decoded (&amp; -> &).
func htmlHrefs(html string) []string {
	var out []string
	for _, m := range hrefAttrRe.FindAllStringSubmatch(html, -1) {
		u := m[1]
		if u == "" {
			u = m[2]
		}
		u = strings.ReplaceAll(u, "&amp;", "&")
		if urlRe.MatchString(u) {
			out = append(out, u)
		}
	}
	return out
}

func addLink(out *[]string, u string) {
	if urlRe.MatchString(u) {
		*out = append(*out, u)
	}
}

// blockLinks collects external URLs from one items[] block (recursing into
// details groups).
func blockLinks(b Block, out *[]string) {
	switch b.Type {
	case "app":
		a := b.App
		if a.Website != nil {
			addLink(out, *a.Website)
		}
		if a.Install != nil {
			addLink(out, a.Install.Href)
		}
		for _, tag := range a.Tags {
			addLink(out, tag.Href)
		}
	case "notice":
		*out = append(*out, htmlHrefs(b.Notice.HeadingHTML)...)
		*out = append(*out, htmlHrefs(b.Notice.ContentHTML)...)
	case "raw":
		*out = append(*out, htmlHrefs(b.Raw.HTML)...)
	case "details":
		for _, sub := range b.Details.Items {
			blockLinks(sub, out)
		}
	}
}

// tableLinks collects external URLs from one table: structured fields plus
// hrefs embedded in notes_html / notice / raw HTML.
func tableLinks(t *Table) []string {
	var out []string
	for _, item := range t.Items {
		blockLinks(item, &out)
	}
	if t.NotesHTML != nil {
		out = append(out, htmlHrefs(*t.NotesHTML)...)
	}
	return out
}

// bodyLinks collects external URLs from section body blocks (top-level and
// gallery-nested tables, notices, raw passthroughs).
func bodyLinks(blocks []BodyBlock) []string {
	var out []string
	for _, b := range blocks {
		switch b.Type {
		case "table":
			out = append(out, tableLinks(b.Table)...)
		case "gallery":
			out = append(out, tableLinks(&b.Gallery.Table)...)
		case "notice":
			out = append(out, htmlHrefs(b.Notice.HeadingHTML)...)
			out = append(out, htmlHrefs(b.Notice.ContentHTML)...)
		case "raw":
			out = append(out, htmlHrefs(b.Raw.HTML)...)
		}
	}
	return out
}

// generatedMarkers lists every marker pair the build owns; the content
// between them comes from the data files.
func generatedMarkers() [][2]string {
	out := [][2]string{markerTOC, markerApps, markerGaming}
	for _, def := range regionDefs {
		out = append(out, def.markers)
	}
	return out
}

// stripGenerated removes every GENERATED marker region from index.html
// source, leaving only the hand-written parts. Missing pairs are skipped.
func stripGenerated(indexText string) string {
	var spans [][2]int
	for _, m := range generatedMarkers() {
		if lo, hi, err := markerRegion(indexText, m[0], m[1]); err == nil {
			spans = append(spans, [2]int{lo, hi})
		}
	}
	// remove back-to-front so earlier offsets stay valid
	sort.Slice(spans, func(i, j int) bool { return spans[i][0] > spans[j][0] })
	out := indexText
	for _, sp := range spans {
		out = out[:sp[0]] + out[sp[1]:]
	}
	return out
}

// collectExternalLinks returns the sorted unique external http(s) URLs from
// the data dirs plus the hand-written parts of index.html.
func collectExternalLinks(root string) ([]string, error) {
	seen := map[string]bool{}
	add := func(us []string) {
		for _, u := range us {
			seen[u] = true
		}
	}
	for _, dir := range []string{"apps", "gaming-apps"} {
		d := filepath.Join(root, "data", dir)
		if _, err := os.Stat(d); err != nil {
			continue
		}
		_, tables, err := loadSection(d)
		if err != nil {
			return nil, err
		}
		for i := range tables {
			add(tableLinks(&tables[i]))
		}
	}
	for _, def := range regionDefs {
		d := filepath.Join(root, "data", def.name)
		if _, err := os.Stat(filepath.Join(d, "_section.json")); err != nil {
			continue
		}
		_, blocks, err := loadBody(d)
		if err != nil {
			return nil, err
		}
		add(bodyLinks(blocks))
	}
	indexBytes, err := os.ReadFile(filepath.Join(root, "index.html"))
	if err != nil {
		return nil, err
	}
	add(htmlHrefs(stripGenerated(string(indexBytes))))

	out := make([]string, 0, len(seen))
	for u := range seen {
		out = append(out, u)
	}
	sort.Strings(out)
	return out, nil
}

// ---------- probing ----------

// headFallbackStatuses are the codes servers commonly use to refuse HEAD
// requests while serving GET fine (400/403: naive bot filters; 405/501: HEAD
// not implemented). GET is ground truth, HEAD is just the cheap first try.
var headFallbackStatuses = map[int]bool{400: true, 403: true, 405: true, 501: true}

// h2StreamResetRe matches Akamai's bot-manager signature: the HTTP/2 stream
// is reset with INTERNAL_ERROR before any response arrives, for curl and
// browser User-Agents alike, while real browsers get through. No response
// headers means classifyStatus never runs, so it is detected here. Counted
// UNCERTAIN (documented in classifyStatus's heuristic list).
var h2StreamResetRe = regexp.MustCompile(`stream error: stream ID \d+; INTERNAL_ERROR`)

// probe checks one URL: HEAD first, then GET as ground truth when HEAD fails
// (transport error, redirect loop) or returns a HEAD-refusal status.
// Redirects are followed by the client.
func probe(client *http.Client, rawurl string) linkResult {
	r := linkResult{url: rawurl}
	u, err := url.Parse(rawurl)
	if err != nil {
		r.class, r.detail = linkBroken, "unparsable URL: "+err.Error()
		return r
	}
	do := func(method string) (int, http.Header, error) {
		req, err := http.NewRequest(method, rawurl, nil)
		if err != nil {
			return 0, nil, err
		}
		req.Header.Set("User-Agent", linkUserAgent)
		req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
		req.Header.Set("Accept-Language", "en-US,en;q=0.5")
		resp, err := client.Do(req)
		if err != nil {
			return 0, nil, err
		}
		status, header := resp.StatusCode, resp.Header
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))
		resp.Body.Close()
		return status, header, nil
	}
	status, header, err := do(http.MethodHead)
	if (err == nil && headFallbackStatuses[status]) || err != nil {
		status, header, err = do(http.MethodGet)
	}
	if err != nil {
		r.class, r.detail = classifyProbeError(err)
		return r
	}
	r.status = status
	r.class = classifyStatus(status, header, u.Hostname())
	return r
}

// classifyProbeError maps a transport failure (after both HEAD and GET) to
// BROKEN, plus the one documented UNCERTAIN pattern (h2StreamResetRe).
func classifyProbeError(err error) (linkClass, string) {
	if h2StreamResetRe.MatchString(err.Error()) {
		return linkUncertain, "h2 stream reset (Akamai bot-block?)"
	}
	return linkBroken, errDetail(err)
}

// errDetail shortens transport errors for the report.
func errDetail(err error) string {
	var nerr net.Error
	if errors.As(err, &nerr) && nerr.Timeout() {
		return "timeout"
	}
	var uerr *url.Error
	if errors.As(err, &uerr) {
		return uerr.Err.Error()
	}
	return err.Error()
}

// checkLinks probes all URLs with a worker pool and returns the results in
// input order.
func checkLinks(urls []string, workers int, timeout time.Duration) []linkResult {
	client := &http.Client{Timeout: timeout}
	jobs := make(chan string)
	resCh := make(chan linkResult, len(urls))
	var wg sync.WaitGroup
	for range min(workers, len(urls)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for u := range jobs {
				resCh <- probe(client, u)
			}
		}()
	}
	for _, u := range urls {
		jobs <- u
	}
	close(jobs)
	wg.Wait()
	close(resCh)
	byURL := make(map[string]linkResult, len(urls))
	for r := range resCh {
		byURL[r.url] = r
	}
	out := make([]linkResult, 0, len(urls))
	for _, u := range urls {
		out = append(out, byURL[u])
	}
	return out
}

// ---------- command ----------

// cmdExternalLinks implements: validate --external-links [--workers n] [--timeout d]
func cmdExternalLinks(root string, workers int, timeout time.Duration) int {
	if workers < 1 {
		workers = 1
	}
	urls, err := collectExternalLinks(root)
	if err != nil {
		return fatal(err)
	}
	// net/http's h2 transport log.Printfs about misbehaving servers (e.g.
	// DATA frames on HEAD responses); that noise is not a link result.
	log.SetOutput(io.Discard)
	fmt.Printf("external links: probing %d unique http(s) URL(s) (%d workers, %s timeout)\n", len(urls), workers, timeout)
	results := checkLinks(urls, workers, timeout)
	var ok, uncertain, broken []linkResult
	for _, r := range results {
		switch r.class {
		case linkOK:
			ok = append(ok, r)
		case linkUncertain:
			uncertain = append(uncertain, r)
		default:
			broken = append(broken, r)
		}
	}
	describe := func(r linkResult) string {
		if r.status > 0 {
			return fmt.Sprintf("HTTP %d", r.status)
		}
		return r.detail
	}
	fmt.Printf("OK: %d\n", len(ok))
	fmt.Printf("UNCERTAIN: %d (suspected bot-shielding — verify by hand)\n", len(uncertain))
	for _, r := range uncertain {
		fmt.Printf("  %s  [%s]\n", r.url, describe(r))
	}
	fmt.Printf("BROKEN: %d\n", len(broken))
	for _, r := range broken {
		fmt.Printf("  %s  [%s]\n", r.url, describe(r))
	}
	if len(broken) > 0 {
		return 1
	}
	return 0
}
