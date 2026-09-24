# Site build tools (data-driven page generator)

**Every table on the site (app catalogs, desktops, distros, the State
section, resources, hardware) is generated from JSON data files.** Edit data,
not HTML; one command validates and rebuilds. Written in Go, stdlib only.
`go.mod` sits at the repo root so every command below works from the repo
root. The data contract (every field) lives in
[../data/README.md](../data/README.md).

```
go.mod                        # module yotld (whole toolchain = ./tools)
data/apps/                    # 31 Apps tables + _section.json (order, extra category links)
data/gaming-apps/             # 5 Gaming-apps tables + _section.json
data/state/                   # ease (readiness), features (status cards), notice, raw
                              #   + _sources.json (agent watch list, never rendered)
data/gaming/                  # gaming-resources, gaming-desktops, gaming-distros
data/desktops/                # main DE table + 6 gallery blocks (kde-plasma…hyprland)
data/distros/                 # main distro table + 5 family gallery blocks
data/resources/               # the resources table (main.json)
data/hardware/                # laptops (main.json) + desktops, handhelds & consoles (desktops.json)
tools/main.go                 # CLI: build / validate / export
tools/build.go                # load all data, validate, assemble the page in memory, write
tools/data.go                 # JSON data model + strict loading
tools/render.go               # JSON -> HTML renderer (component map at the top)
tools/regions.go              # GENERATED marker pairs for the body regions
tools/validate.go             # data-schema + rendered/whole-document HTML checks
tools/imgsize.go              # image dimension sniffer (emits width/height attrs)
tools/date.go                 # the "Updated" date stamp
tools/links.go                # external-link + Flathub id checker (validate --external-links)
tools/export.go               # catalog JSON for external consumers
tools/*_test.go               # unit tests; testdata/ holds image fixtures + the export golden
include/yotld/css/themes.css  # theme tokens: one block per theme per appearance
include/yotld/css/site.css    # layout + components (reads only theme roles)
include/yotld/js/site.js      # themes, sidebar, search/filters, copy, quiz, chmod
include/yotld/fonts/          # Inter + JetBrains Mono variable fonts (OFL)
```

**Never hand-edit between the GENERATED markers** — the next build overwrites
it (loudly, in git diff). Everything outside the markers is hand-edited.
Every pair must appear exactly once; a missing or duplicated pair fails the
build. Generated regions:

```
<!-- GENERATED:APPS-NAV:BEGIN/END -->       (the Apps categories in the sidebar)
<!-- GENERATED:STATE:BEGIN/END -->          (readiness ladder + tasks, feature cards, notices)
<!-- GENERATED:DESKTOPS:BEGIN/END -->       (main DE table + 6 expandable galleries)
<!-- GENERATED:DISTROS:BEGIN/END -->        (main distro table + 5 family galleries)
<!-- GENERATED:GAMING:BEGIN/END -->         (gaming-resources, -desktops, -distros)
<!-- GENERATED:GAMING-APPS:BEGIN/END -->    (5 gaming-apps tables)
<!-- GENERATED:APPS-TOC:BEGIN/END -->       (the Apps category strip)
<!-- GENERATED:APPS:BEGIN/END -->           (31 Apps tables)
<!-- GENERATED:RESOURCES:BEGIN/END -->      (resources table)
<!-- GENERATED:HARDWARE:BEGIN/END -->       (laptops + desktops/handhelds tables)
```

The build also fills two kinds of placeholders in the hand-written markup:

- `<time data-stamp="updated" datetime="…">…</time>`: the "Updated" date
  (every such element: the hero terminal and the footer). It is stamped only
  when the page actually changes, or with `--date`.
- `<span data-stat="key">…</span>`: numbers derived from the data so the hero
  readout and section leads never drift. Keys: `apps` and `categories` (Apps
  section), `gaming-apps` (gaming-apps section), `catalog` and `flatpaks`
  (both together; entries inside folds such as the Steam how-to aren't
  counted), `features` and `features-works` (feature status rows),
  `ease:<bar label>` (an ease percentage), `tier:<bar label>` (that item's
  readiness tier name). An unknown key fails the build.

Every rendered `<img>` gets real `width`/`height` attributes sniffed from the
image file at build time (tools/imgsize.go — avif/webp/png/jpg/gif/svg). This
reserves layout space so `loading="lazy"` images don't reflow the page and
break in-page anchor jumps. An image that can't be dimension-sniffed **fails
the build**; hand-written `<img>` tags outside the markers must carry
width/height by hand.

## Daily workflow

1. Edit `data/<section>/*.json` — add an entry object, tweak a field, reorder
   objects (order in file = order on page).
2. `go run ./tools build` — validates all data, renders every region,
   assembles the full page in memory, validates it, and only then writes
   `index.html`. Any violation = nothing written. "already up to date" = no
   data change reached the page.
3. Open `index.html`, eyeball, publish.

- Add an app/distro/DE: copy an existing entry in the right file and edit it.
- Remove: delete its JSON object, rebuild. Reorder: move objects, rebuild.
- Add a screenshot to a DE gallery: add a `shots` entry (`src`, `alt`) in
  `data/desktops/<de>.json`. Give a desktop entry a card image with
  `"preview": "include/img/…"`.
- New Apps category: a new file in `data/apps/` with an `apps-` id, listed in
  `_section.json` `order` (an unlisted file is a validation error), with an
  `"icon"` (a Boxicons class) and a short `"toc_label"` for its category tile
  and sidebar entry.
- Data files are decoded strictly: a misspelt or retired field is an error
  naming the field, never silently ignored.

## What the renderer emits

See the component map at the top of `tools/render.go`; styles live in
`include/yotld/css/site.css`. In short: a table is a `<section class="shelf">`
window (title bar + tile grid + optional notes); an app entry is an
`<article class="pkg">` tile.

- Rating tags (`HIGHLY RECOMMENDED`, `RECOMMENDED`, `Mike's Pick`, `ADVANCED`,
  `ALPHA STATUS`, `BETA STATUS`, `NOT RECOMMENDED`, …; the `badges` map in
  render.go) become badges. Every other tag joins one quiet comma-separated
  traits line, except tags flagged `"caution": true` (e.g. "Google
  Services"), which get a highlighted warning line. Nothing is ever a warning
  because of its colour.
- The install command is not printed: it rides on the tile's copy button
  (`<button class="cmd-copy" data-command="…">`) and the page shows a toast
  with the command when copied. Button ids: `flatpak-<slug>` for Flatpak
  installs, `cmd-<slug>` for other commands, or an explicit `copy_id`.
- A `copy_box` value is shown as a "how to get it" note only when the tile
  has no Install button and the value isn't the generic "Flatpak
  unavailable". There are no disabled buttons: a missing install path or
  website simply has no button.
- Tiles carry `data-flags` (`rec pick flatpak`) for the Apps filters.
- The ease table (all `bar` items) renders as a readiness ladder — only the
  tiers something is rated in, best first, each task on its rung, then one
  line naming the empty tiers — followed by one card per task. A table with
  `status` rows renders as feature cards grouped under their headings, with a
  summary bar.

Palette names in the data are a contract and map to theme hues:
`winblows`=blue, `terminal`=green, `halt`=red, `firefox`=orange,
`loonix`=yellow, `nebula`=purple, `neutron`=neutral. Themes change the hues;
the data never names a hex colour. Palette names are used only by the ease
table (`legend`, `scale`, bar `color`).

## Commands (from the repo root)

```
go run ./tools build                    # validate + render + write index.html
                                        #   (stamps the "Updated" date to today
                                        #    when the page changes)
go run ./tools build --date 2026-08-01  # stamp this date; forces the stamp even
                                        #   when nothing else changed
go run ./tools build --check            # full validation + "is index.html current?"; writes nothing
go run ./tools build --round-trip       # fail unless index.html == a fresh build (CI gate)
go run ./tools build --stdout [--only web-browsers]   # print Apps tables; writes nothing
go run ./tools validate                 # validate data dirs + whole index.html
go run ./tools validate --data          # data files only
go run ./tools validate index.html      # one HTML file only
go run ./tools validate --external-links [--workers n] [--timeout 20s]   # probe links + Flathub ids
go run ./tools export [--out path]      # catalog JSON for external consumers
go test ./tools                         # unit tests (incl. "index.html is current")
go vet ./tools                          # static checks
```

`--only` works only with `--stdout`: a partial build would splice one table
over the whole Apps region. Prefer a binary? `go build -o tools/yotld ./tools`
then `tools/yotld build`.

## What the validator catches

Data (schema): unknown fields, required fields, `apps-` ids for catalog
tables, files missing from `_section.json` `order`, palette names, Boxicons
classes whose glyph doesn't exist in that family (they render blank),
`flatpak_id` shape, slug/`copy_id` shape, copy-box/install consistency,
http(s)-only URLs, rating tags used as links or cautions, status values and
status groups (one status per heading group), `checked` stamps
(`YYYY-MM`), ease legend/scale consistency, gallery/shot/video entries and
their files. Site-wide: duplicate table ids and copy-button ids.

HTML (rendered tables and the whole page): duplicate ids, unresolved or empty
`href="#…"` anchors, missing local files (icons, screenshots, video
posters/sources, any `src=`/`poster=`), `target="_blank"` without
`rel="noopener"`, copy buttons without a `data-command`, unknown Boxicons
glyphs, tag imbalance for the structural elements (section, article, div, p,
ul/ol/li, details, …), unsniffable images.

`--round-trip` (and `TestPageUpToDate`) compares the committed `index.html`
byte for byte with a fresh build of the committed data (keeping its date) and
names each generated region that differs, with the first differing line.

## External link check

`go run ./tools validate --external-links` collects every unique http(s)
href from the data files (website/install/tag/status-source URLs plus hrefs
embedded in any HTML field: details, descriptions, notes, notices, raw
blocks) and from the hand-written parts of `index.html` (GENERATED marker
regions are stripped first, so generated links aren't double-reported), then
probes them all concurrently: `--workers` (default 16), HEAD first with a GET
retry on any HEAD failure (transport error, redirect loop) or HEAD-refusal
status (400/403/405/501) — GET is ground truth; redirects followed,
`--timeout` (default 12s), browser-like User-Agent. Nothing is cached.

Results are grouped into OK (2xx/3xx), UNCERTAIN (suspected bot-shielding —
403/406/429 from Cloudflare/Akamai/Fastly/Sucuri/Incapsula fronts, the
non-standard 999, any 403/429 from linkedin.com, or an HTTP/2 stream reset
with INTERNAL_ERROR before any response (Akamai bot-manager); verify by
hand), and BROKEN (other 4xx/5xx, DNS/connect/timeout failures).

It then checks every `flatpak_id` against the Flathub API (at most 6
connections): an id Flathub doesn't know (`/api/v2/summary/<id>` 404) or one
that is end-of-life there (`/api/v2/eol/message/<id>`, with the replacement
id from Flathub's rebase map when there is one) is BROKEN; an unreachable API
is UNCERTAIN.

Exit code: 0 when nothing is BROKEN (UNCERTAIN only warns), 1 otherwise.
