# Apps-section build tools

The Apps section of `index.html` is generated from JSON data files. Edit data,
not HTML; one command rebuilds and validates. Written in Go (stdlib only —
no third-party dependencies). `go.mod` sits at the repo root so every command
below works from the repo root.

```
go.mod                     # module yotld (whole toolchain = ./tools)
data/apps/_section.json    # section config: file order, TOC title, extra TOC links, legend
data/apps/<slug>.json      # one file per <box-table> (e.g. web-browsers.json)
tools/main.go              # CLI: build / extract / validate subcommands
tools/render.go            # JSON -> HTML renderer
tools/extract.go           # ONE-TIME migration extractor (positioned HTML parser)
tools/validate.go          # data-schema + rendered/whole-document HTML checks
tools/build.go             # render + splice + round-trip gate
tools/data.go              # JSON data model + loading
tools/main_test.go         # unit tests (splice, validator, golden round-trip)
```

## Daily workflow (after cutover)

1. Edit `data/apps/*.json` — add an app object, tweak a field, reorder objects.
2. `go run ./tools build` — regenerates the HTML, splices it into `index.html`
   between the `<!-- GENERATED:APPS:BEGIN/END -->` markers, then validates the
   whole file. (`build --check` validates without writing — pre-commit hook.)
3. Open `index.html`, eyeball, publish as today.

**Never hand-edit between the GENERATED markers** — the next build overwrites
it (loudly, in git diff).

Prefer a binary? `go build -o tools/yotld ./tools` then `tools/yotld build`
(plain `go build ./tools` can't write its `tools` binary next to the `tools/`
directory — always pass `-o`).

## Adding an app

Add an object to the table's `items` array in `data/apps/<slug>.json`:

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

`flatpak_id` is the single source of truth: the copy-box command, its
`flatpak-<slug>` id, and the `appstream://` Install href are all derived from
it. Copy-box ids must be unique across the whole section — on a collision the
build fails and asks for an explicit `"slug": "firefox-2"` on one entry.

Common variations (all observed site variants are representable):

- **No flatpak** (download page instead):
  `"copy_box": {"state": "unavailable", "value": "flatpak unavailable"},
   "install": {"label": "Install", "href": "https://…"}`
- **Web app**: same, with `"label": "Launch"`.
- **No install at all**: `"install": {"label": "Install", "state": "unavailable"}`.
- **No copy-box, no install**: omit `flatpak_id`/`copy_box`/`install` entirely.
- **Copy command override** (e.g. a `.flatpakref` URL): `"command": "flatpak install https://…"`.
- **Copy-box id override**: `"slug": "gimp-2"`.
- **Unavailable website button**: `"website": null`.
- **Tag with link**: `{"text": "…", "class": "bg hollow halt", "href": "https://…"}`.
- **Description row instead of tags** (resource links): `"description": "Sentence…"`
  and no `icon`.
- **Subgroup heading** between items: `{"type": "heading", "text": "Screenshots",
  "color": "winblows", "divider": true}`.
- **Raw divider**: `{"type": "divider"}`.
- **Warning/info box**: `{"type": "notice", "style": "warn",
  "heading_html": "…", "content_html": "…"}`.
- **Collapsible group**: `{"type": "details", "summary": "More Tools",
  "items": [ …app objects… ]}`.
- **Last-resort passthrough**: `{"type": "raw", "html": "…"}`.

Table-level fields: `id`, `name`, `class` + `class_first` (gaming tables),
`back_to_top` (the "Apps List" button, default true — set `false` for gaming
tables), `toc_label` (when the TOC text differs from `name`), `items`,
`notes_html` (raw inner HTML of the notes box — the escape hatch for rich
notes; omit for no notes box).

Palette colors for `*_color`/tag classes: `winblows terminal halt firefox
loonix nebula neutron`. Tag classes are `bg hollow <color>` (chip) or
`color <color>` (text-only chip). Icon classes are full Boxicons classes,
e.g. `bxf bx-star` or `bxf bx-star color loonix`.

## Commands (from the repo root)

```
go run ./tools build                    # render + validate + splice (if markers exist)
go run ./tools build --check            # validate only, write nothing
go run ./tools build --only web-browsers --stdout   # render one table to stdout
go run ./tools build --round-trip       # byte-diff rendered tables vs index.html
go run ./tools validate                 # validate data/apps + whole index.html
go run ./tools validate --data          # data files only
go run ./tools validate index.html      # one HTML file only
go run ./tools extract --list           # list table ids in index.html
go run ./tools extract apps-office      # (re-)extract one table to data/apps/
go test ./tools                         # unit tests
go vet ./tools                          # static checks
```

## What the validator catches

Duplicate ids (document-wide), unresolved `href="#…"` anchors, missing local
`src=`/`poster=` files, `target="_blank"` without `rel="noopener"`,
`copy('id')` without a matching input id, custom-element tag imbalance,
schema violations (missing required fields, off-palette colors, malformed
`flatpak_id`, copy-box/install inconsistencies, missing icon files), and
copy-box slug collisions across tables.
