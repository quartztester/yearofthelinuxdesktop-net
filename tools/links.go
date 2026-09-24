package main

// links.go — external-link checker (validate --external-links).
//
// Collects every unique http(s) href from the data files — website/install/
// tag/status-source URLs plus hrefs embedded in any HTML field (details,
// descriptions, notes, notices, raw blocks) — and from the hand-written parts
// of index.html (GENERATED marker regions are stripped first so generated
// links are not double-reported), then probes them concurrently and
// classifies each as OK / UNCERTAIN / BROKEN. Every flatpak_id is checked
// against the Flathub API too: an id that isn't on Flathub, or is
// end-of-life there, is BROKEN (its Install button and copy command would
// fail or install an abandoned build). net/http only; nothing is cached.

import (
	"encoding/json"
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

// toolUserAgent is the honest fallback: some bot walls refuse anything that
// claims to be a browser but doesn't look like one (inkscape.org answers
// 403, xfce.org resets the HTTP/2 stream), while plain tools get the page.
const toolUserAgent = "yotld-linkcheck/1 (+https://yearofthelinuxdesktop.net)"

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
// details groups): structured URL fields plus hrefs in every HTML field.
func blockLinks(b Block, out *[]string) {
	html := func(fragments ...string) {
		for _, f := range fragments {
			*out = append(*out, htmlHrefs(f)...)
		}
	}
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
		html(a.Detail, a.PreX)
		if a.Description != nil {
			html(*a.Description)
		}
		if a.CopyBox != nil {
			html(a.CopyBox.Value)
		}
	case "status":
		for _, src := range b.Status.Sources {
			addLink(out, src.Href)
		}
		html(b.Status.Detail, b.Status.Note)
	case "bar":
		html(b.Bar.Note)
	case "notice":
		html(b.Notice.HeadingHTML, b.Notice.ContentHTML)
	case "raw":
		html(b.Raw.HTML)
	case "details":
		for _, sub := range b.Details.Items {
			blockLinks(sub, out)
		}
	}
}

// tableLinks collects external URLs from one table: its items plus hrefs
// embedded in notes_html and the ease scale's tier details.
func tableLinks(t *Table) []string {
	var out []string
	for _, item := range t.Items {
		blockLinks(item, &out)
	}
	if t.NotesHTML != nil {
		out = append(out, htmlHrefs(*t.NotesHTML)...)
	}
	for _, tick := range t.Scale {
		out = append(out, htmlHrefs(tick.Detail)...)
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
	out := [][2]string{markerTOC, markerNav, markerApps, markerGaming}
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
	tables, bodies, err := loadLinkSources(root)
	if err != nil {
		return nil, err
	}
	for i := range tables {
		add(tableLinks(&tables[i]))
	}
	for _, blocks := range bodies {
		add(bodyLinks(blocks))
	}
	indexBytes, err := os.ReadFile(filepath.Join(root, "index.html"))
	if err != nil {
		return nil, err
	}
	add(htmlHrefs(stripGenerated(string(indexBytes))))
	return sortedKeys(seen), nil
}

// collectFlatpakIDs returns the sorted unique flatpak_ids in the data.
func collectFlatpakIDs(root string) ([]string, error) {
	tables, bodies, err := loadLinkSources(root)
	if err != nil {
		return nil, err
	}
	for _, blocks := range bodies {
		tables = append(tables, bodyTables(blocks)...)
	}
	seen := map[string]bool{}
	for _, t := range tables {
		walkApps(t.Items, func(a *AppItem) {
			if a.FlatpakID != "" {
				seen[a.FlatpakID] = true
			}
		})
	}
	return sortedKeys(seen), nil
}

// loadLinkSources loads the catalog tables and body regions that exist
// (missing directories are validate's business, not the link checker's;
// a data file that fails to load is an error).
func loadLinkSources(root string) ([]Table, [][]BodyBlock, error) {
	var tables []Table
	for _, dir := range []string{"apps", "gaming-apps"} {
		d := filepath.Join(root, "data", dir)
		if _, err := os.Stat(d); err != nil {
			continue
		}
		_, ts, err := loadSection(d)
		if err != nil {
			return nil, nil, err
		}
		tables = append(tables, ts...)
	}
	var bodies [][]BodyBlock
	for _, def := range regionDefs {
		d := filepath.Join(root, "data", def.name)
		if _, err := os.Stat(filepath.Join(d, "_section.json")); err != nil {
			continue
		}
		_, blocks, err := loadBody(d)
		if err != nil {
			return nil, nil, err
		}
		bodies = append(bodies, blocks)
	}
	return tables, bodies, nil
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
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
// Redirects are followed by the client. Anything short of 2xx/3xx is retried
// once with the honest tool User-Agent: any 2xx/3xx means the page exists.
func probe(client *http.Client, rawurl string) linkResult {
	r := linkResult{url: rawurl}
	u, err := url.Parse(rawurl)
	if err != nil {
		r.class, r.detail = linkBroken, "unparsable URL: "+err.Error()
		return r
	}
	ua := linkUserAgent
	do := func(method string) (int, http.Header, error) {
		req, err := http.NewRequest(method, rawurl, nil)
		if err != nil {
			return 0, nil, err
		}
		req.Header.Set("User-Agent", ua)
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
	if err != nil || status < 200 || status >= 400 {
		ua = toolUserAgent
		if s2, h2, err2 := do(http.MethodGet); err2 == nil && s2 >= 200 && s2 < 400 {
			status, header, err = s2, h2, nil
		}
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

// ---------- Flathub app ids ----------

// flathubAPI is the Flathub API base (a var so tests can point it at a stub).
var flathubAPI = "https://flathub.org/api/v2"

// flathubRebases fetches Flathub's end-of-life rename map, inverted to
// old id -> new id. Best effort: on failure there are just no suggestions.
func flathubRebases(client *http.Client) map[string]string {
	out := map[string]string{}
	resp, err := client.Get(flathubAPI + "/eol/rebase")
	if err != nil {
		return out
	}
	defer resp.Body.Close()
	var byNew map[string][]string
	if resp.StatusCode != http.StatusOK || json.NewDecoder(resp.Body).Decode(&byNew) != nil {
		return out
	}
	for newID, olds := range byNew {
		for _, old := range olds {
			out[old] = newID
		}
	}
	return out
}

// probeFlathub checks one app id: /summary/<id> 404 means it isn't on
// Flathub; a non-null /eol/message/<id> means it's end-of-life (the rebase
// map names the replacement when there is one). Anything else unexpected
// (network, 5xx) is UNCERTAIN.
func probeFlathub(client *http.Client, id string, rebases map[string]string) linkResult {
	r := linkResult{url: id}
	get := func(path string) (int, []byte, error) {
		req, err := http.NewRequest(http.MethodGet, flathubAPI+path+url.PathEscape(id), nil)
		if err != nil {
			return 0, nil, err
		}
		req.Header.Set("User-Agent", linkUserAgent)
		resp, err := client.Do(req)
		if err != nil {
			return 0, nil, err
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		return resp.StatusCode, body, err
	}
	status, _, err := get("/summary/")
	switch {
	case err != nil:
		r.class, r.detail = linkUncertain, errDetail(err)
		return r
	case status == http.StatusNotFound:
		r.class, r.status, r.detail = linkBroken, status, "not on Flathub"
		return r
	case status != http.StatusOK:
		r.class, r.status, r.detail = linkUncertain, status, fmt.Sprintf("summary HTTP %d", status)
		return r
	}
	status, body, err := get("/eol/message/")
	if err != nil || status != http.StatusOK {
		r.class, r.detail = linkUncertain, "eol check failed"
		if err != nil {
			r.detail += ": " + errDetail(err)
		}
		return r
	}
	var msg *string
	if json.Unmarshal(body, &msg) != nil {
		r.class, r.detail = linkUncertain, "eol check: unexpected response"
		return r
	}
	if msg != nil {
		r.class, r.detail = linkBroken, "end-of-life on Flathub: "+strings.TrimSpace(*msg)
		if newID := rebases[id]; newID != "" {
			r.detail += " (replaced by " + newID + ")"
		}
		return r
	}
	r.class = linkOK
	return r
}

// checkFlathub probes all ids with a worker pool, results in input order.
func checkFlathub(ids []string, workers int, timeout time.Duration) []linkResult {
	client := &http.Client{Timeout: timeout}
	rebases := flathubRebases(client)
	out := make([]linkResult, len(ids))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range min(workers, len(ids)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				out[i] = probeFlathub(client, ids[i], rebases)
			}
		}()
	}
	for i := range ids {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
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
	ids, err := collectFlatpakIDs(root)
	if err != nil {
		return fatal(err)
	}
	// net/http's h2 transport log.Printfs about misbehaving servers (e.g.
	// DATA frames on HEAD responses); that noise is not a link result.
	log.SetOutput(io.Discard)
	fmt.Printf("external links: probing %d unique http(s) URL(s) and %d Flathub app id(s) (%d workers, %s timeout)\n", len(urls), len(ids), workers, timeout)
	failed := printLinkResults("", checkLinks(urls, workers, timeout))
	// Flathub is one host: keep it to a polite handful of connections
	if printLinkResults("Flathub ", checkFlathub(ids, min(workers, 6), timeout)) {
		failed = true
	}
	if failed {
		return 1
	}
	return 0
}

// printLinkResults prints an OK / UNCERTAIN / BROKEN report; true when
// anything is BROKEN.
func printLinkResults(prefix string, results []linkResult) bool {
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
		if r.detail != "" {
			return r.detail
		}
		return fmt.Sprintf("HTTP %d", r.status)
	}
	fmt.Printf("%sOK: %d\n", prefix, len(ok))
	fmt.Printf("%sUNCERTAIN: %d (bot-shielding or network trouble — verify by hand)\n", prefix, len(uncertain))
	for _, r := range uncertain {
		fmt.Printf("  %s  [%s]\n", r.url, describe(r))
	}
	fmt.Printf("%sBROKEN: %d\n", prefix, len(broken))
	for _, r := range broken {
		fmt.Printf("  %s  [%s]\n", r.url, describe(r))
	}
	return len(broken) > 0
}
