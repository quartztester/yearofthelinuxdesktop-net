# Site build tools (box-table generator)

**Every box-table on the site is generated from JSON data files.** Edit data,
not HTML; one command rebuilds and validates. Written in Go, stdlib only.
`go.mod` sits at the repo root so every command below works from the repo root.

```
go.mod                        # module yotld (whole toolchain = ./tools)
data/apps/                    # 30 Apps tables + _section.json (order, TOC, legend)
data/gaming-apps/             # 5 Gaming-apps tables + _section.json
data/state/                   # ease (bar table), features (status table), notice, raw
                              #   + _sources.json (agent watch list, never rendered)
data/gaming/                  # gaming-desktops, gaming-distros
data/desktops/                # main DE table + 6 gallery blocks (kde-plasma…hyprland)
data/distros/                 # main distro table + 5 family gallery blocks
data/resources/               # the resources table (main.json)
data/hardware/                # the hardware table (main.json)
tools/main.go                 # CLI: build / extract / validate
tools/render.go               # JSON -> HTML renderer
tools/imgsize.go              # image dimension sniffer (emits width/height attrs)
tools/extract.go              # ONE-TIME migration extractor (positioned HTML parser)
tools/validate.go             # data-schema + rendered/whole-document HTML checks
tools/build.go                # render + splice + round-trip gate
tools/data.go                 # JSON data model + loading
tools/links.go                # external-link checker (validate --external-links)
tools/main_test.go            # unit tests (splice, validator, golden round-trips)
tools/imgsize_test.go         # unit tests (dimension sniffers)
tools/links_test.go           # unit tests (link extraction, classifier, probing)
```

**Never hand-edit between the GENERATED markers** — the next build overwrites
it (loudly, in git diff). Everything outside the markers is hand-edited as
before. Generated regions:

```
<!-- GENERATED:STATE:BEGIN/END -->          (ease + features tables, notices, legend)
<!-- GENERATED:DESKTOPS:BEGIN/END -->       (main DE table + 6 expandable galleries)
<!-- GENERATED:DISTROS:BEGIN/END -->        (main distro table + 5 family galleries)
<!-- GENERATED:GAMING:BEGIN/END -->         (gaming-desktops + gaming-distros)
<!-- GENERATED:GAMING-APPS:BEGIN/END -->    (4 gaming-apps tables)
<!-- GENERATED:APPS-TOC:BEGIN/END -->       (the <li> lines of the Apps TOC)
<!-- GENERATED:APPS:BEGIN/END -->           (30 Apps tables)
<!-- GENERATED:RESOURCES:BEGIN/END -->      (resources table)
<!-- GENERATED:HARDWARE:BEGIN/END -->       (hardware table)
```

Every rendered `<img>` gets real `width`/`height` attributes sniffed from the
image file at build time (tools/imgsize.go — avif/webp/png/jpg/gif/svg). This
reserves layout space so `loading="lazy"` images don't reflow the page and
break in-page anchor jumps. An image that can't be dimension-sniffed **fails
the build**; hand-written `<img>` tags outside the markers must carry
width/height by hand.

## Daily workflow

1. Edit `data/<section>/*.json` — add an entry object, tweak a field, reorder
   objects (order in file = order on page).
2. `go run ./tools build` — regenerates the HTML, splices it into `index.html`
   between the markers, then validates the whole file. No git diff = already
   up to date.
3. Open `index.html`, eyeball, publish as today.

- Add an app/distro/DE: copy an existing entry in the right file and edit it.
- Remove: delete its JSON object, rebuild. Reorder: move objects, rebuild.
- Add a screenshot to a DE gallery: add a `shots` entry in
  `data/desktops/<de>.json` (class `"full"` for the first, `"full space-top"`
  after).

## App entries (data/apps, data/gaming-apps, data/gaming, nested gallery tables)

```json
{
  "type": "app",
  "name": "Firefox",
  "name_color": "firefox",
  "detail": "Open Source",
  "icon": "include/img/icons/apps/firefox.avif",
  "tags": [
    {"text": "RECOMMENDED", "class": "bg hollow winblows", "icon": "bxf bx-star"},
    {"text": "Firefox"}
  ],
  "flatpak_id": "org.mozilla.firefox",
  "website": "https://firefox.com"
}
```

`flatpak_id` is the single source of truth: copy-box command, `flatpak-<slug>`
id, and `appstream://` href all derive from it. Ids must be unique site-wide —
on collision the build fails and asks for an explicit `"slug"`.

Common variations: `"copy_box": {"state": "unavailable", "value": "…"}` +
`"install": {"label": "Install"|"Launch", "href": "…"}` (download/web app) or
`{"state": "unavailable"}` (no install); omit install keys for no copy-box;
`"command"` / `"copy_id"` (e.g. `cargo-av1an`) / `"slug"` overrides;
`"website": null` (unavailable button); tag `"href"`; `"description"` instead
of tags (resource rows); `"pre_x"`/`"icon2"` (distro rows).

Non-app `items[]` blocks: `{"type": "heading", "text", "color"?, "divider"?}`,
`{"type": "divider"}`, `{"type": "notice", "style", "heading_html",
"content_html"}`, `{"type": "details", "summary", "items"}` (collapsible
group), `{"type": "raw", "html"}`.

**State-section item types** (data/state):

```json
{"type": "bar", "label": "Gaming", "icon": "bx bx-joystick", "color": "winblows", "percent": 90}
{"type": "status", "status": "works", "name": "HDR", "name_color": "neutron", "detail": "HDR Display Support"}
{"type": "status", "status": "partial", "name": "HDR Gaming", "detail": "HDR in Games (Gamescope/Proton)",
 "note": "one-line in-the-works detail", "checked": "2026-08",
 "sources": [{"text": "Arch Wiki", "class": "bg hollow terminal", "icon": "bx bx-link", "href": "https://…"}]}
```

`status` is `works|partial|dev|broken` and derives the icon; explicit `"icon"`
still works. `note`/`sources`/`checked` are optional. Refresh workflow for the
features table lives in `data/state/_sources.json` (agent-facing, not rendered).

**Gallery blocks** (data/desktops, data/distros — one file per expandable
section):

```json
{
  "type": "gallery",
  "summary": "Hyprland",
  "table": { "name": "Debian/Ubuntu Distros", "class": "nebula",
             "back_to_top": false, "items": [ …app entries… ], "notes_html": "<p></p>" },
  "video": {"id": "hyprland-video", "poster": "include/img/Hyprland/hyprland.webm.avif",
            "src": "include/img/Hyprland/hyprland.webm", "type": "video/webm",
            "fallback": "Your browser doesn't support playing back this AV1 Webm video."},
  "shots": [{"src": "include/img/Hyprland/aylur.webp", "alt": "Hyprland screenshot",
             "class": "full space-top"}]
}
```

Table fields: `id` (optional), `name`, `class` + `class_first`, `back_to_top`
(default true — `false` for non-Apps tables), `toc_label`, `items`,
`notes_title` (default "Notes"; `"Legend"`; `""` = no h4 line), `notes_html`
(raw inner HTML of the notes box; omit for no notes).

Palette: `winblows terminal halt firefox loonix nebula neutron`. Tag classes:
`bg hollow <color>` or `color <color>`. Icon classes are full Boxicons classes.

## Commands (from the repo root)

```
go run ./tools build                    # render + splice into index.html + validate
                                        #   (also stamps the "Updated:" date at the top
                                        #    of the page to today whenever it writes)
go run ./tools build --date 2026-08-01  # override the stamped date; forces the stamp
                                        #   even when content is unchanged
go run ./tools build --check            # validate only, write nothing (pre-commit)
go run ./tools build --only web-browsers --stdout   # render one apps table
go run ./tools build --round-trip [-v]  # byte-diff all tables + regions vs index.html
go run ./tools validate                 # validate data dirs + whole index.html
go run ./tools validate --data          # data files only
go run ./tools validate index.html      # one HTML file only
go run ./tools validate --external-links [--workers n] [--timeout 20s]   # probe all external links
go run ./tools extract --list           # list table ids in index.html
go run ./tools extract --regions        # (migration) re-extract the 5 body regions
go run ./tools extract apps-office      # (migration) re-extract one apps table
go test ./tools                         # unit tests
go vet ./tools                          # static checks
```

Prefer a binary? `go build -o tools/yotld ./tools` then `tools/yotld build`.

## What the validator catches

Duplicate ids (document-wide), unresolved `href="#…"` anchors, missing local
files (icons, screenshots, video posters/sources, any `src=`/`poster=`),
`target="_blank"` without `rel="noopener"`, `copy('id')` without a matching
input id, custom-element tag imbalance, schema violations (required fields,
palette colors, `flatpak_id` shape, copy-box/install consistency), copy-box
slug collisions site-wide, and malformed gallery/shot/video entries.

The `--round-trip` gate compares every rendered table and region against the
live `index.html` content and classifies differences into known intentional
categories (icon-spacing, blank-lines, line-wrap, copy-box-id-fix,
copy-command-fix, href-fix, stray-</items>-dropped). After a clean build it
must report everything byte-identical; anything else means data and generated
HTML have drifted.

## External link check

`go run ./tools validate --external-links` collects every unique http(s)
href from the data files (website/install/tag URLs plus hrefs embedded in
`notes_html`, notice `content_html` and raw blocks) and from the hand-written
parts of `index.html` (GENERATED marker regions are stripped first, so
generated links aren't double-reported), then probes them all concurrently:
`--workers` (default 16), HEAD first with a GET retry on any HEAD failure
(transport error, redirect loop) or HEAD-refusal status (400/403/405/501) —
GET is ground truth; redirects followed, `--timeout` (default 12s),
browser-like User-Agent. Nothing is cached.

Results are grouped into OK (2xx/3xx), UNCERTAIN (suspected bot-shielding —
403/406/429 from Cloudflare/Akamai/Fastly/Sucuri/Incapsula fronts, the
non-standard 999, any 403/429 from linkedin.com, or an HTTP/2 stream reset
with INTERNAL_ERROR before any response (Akamai bot-manager); verify by
hand), and BROKEN (other 4xx/5xx, DNS/connect/timeout failures). Exit code:
0 when nothing is BROKEN (UNCERTAIN only warns), 1 when BROKEN > 0.
