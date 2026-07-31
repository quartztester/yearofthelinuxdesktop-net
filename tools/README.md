# Apps-section build tools

The Apps section of `index.html` (29 box-tables + its table-of-contents) and
the Gaming-apps block (4 box-tables) are **generated from JSON data files**.
Edit data, not HTML; one command rebuilds and validates. Written in Go,
stdlib only. `go.mod` sits at the repo root so every command below works
from the repo root.

```
go.mod                        # module yotld (whole toolchain = ./tools)
data/apps/_section.json       # apps section config: file order, TOC, legend
data/apps/<slug>.json         # one file per box-table (29 tables)
data/gaming-apps/_section.json
data/gaming-apps/<slug>.json  # the 4 gaming-apps tables
tools/main.go                 # CLI: build / extract / validate
tools/render.go               # JSON -> HTML renderer
tools/extract.go              # ONE-TIME migration extractor (positioned HTML parser)
tools/validate.go             # data-schema + rendered/whole-document HTML checks
tools/build.go                # render + splice + round-trip gate
tools/data.go                 # JSON data model + loading
tools/main_test.go            # unit tests (splice, validator, golden round-trip)
```

**Never hand-edit between the GENERATED markers** — the next build overwrites
it (loudly, in git diff). Everything outside the markers is hand-edited as
before. The generated regions are:

```
<!-- GENERATED:APPS-TOC:BEGIN/END -->        (the <li> lines of the Apps TOC)
<!-- GENERATED:GAMING-APPS:BEGIN/END -->     (4 box-tables, Gaming section)
<!-- GENERATED:APPS:BEGIN/END -->            (29 box-tables, Apps section)
```

## Daily workflow

1. Edit `data/apps/*.json` (or `data/gaming-apps/*.json`) — add an app object,
   tweak a field, reorder objects in the `items` array.
2. `go run ./tools build` — regenerates the HTML, splices it into `index.html`
   between the markers, then validates the whole file. No diff in git = the
   file was already up to date.
3. Open `index.html`, eyeball, publish as today.

- Add an app: copy an existing entry in the right table file and edit it.
- Remove an app: delete its JSON object, rebuild.
- Reorder apps: move the JSON objects, rebuild.
- Move an app to another table: move its object to the other file, rebuild.

## Adding an app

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
`flatpak-<slug>` id, and the `appstream://` Install href all derive from it.
Copy-box ids must be unique site-wide — on a collision the build fails and
asks for an explicit `"slug": "firefox-2"` on one entry.

Common variations (every variant on the site is representable):

- **No flatpak** (download page instead):
  `"copy_box": {"state": "unavailable", "value": "flatpak unavailable"},
   "install": {"label": "Install", "href": "https://…"}`
- **Web app**: same, with `"label": "Launch"`.
- **No install at all**: `"install": {"label": "Install", "state": "unavailable"}`.
- **No copy-box, no install**: omit `flatpak_id`/`copy_box`/`install` entirely.
- **Copy command override** (e.g. a `.flatpakref` URL): `"command": "flatpak install https://…"`.
- **Non-flatpak copy-box id** (e.g. cargo): `"copy_id": "cargo-av1an",
  "command": "cargo install av1an"`.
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
`back_to_top` (the "Apps List" button, default true — `false` for gaming-apps
tables), `toc_label` (when the TOC text differs from `name`), `items`,
`notes_html` (raw inner HTML of the notes box — the escape hatch for rich
notes; omit for no notes box).

Palette colors for `*_color`/tag classes: `winblows terminal halt firefox
loonix nebula neutron`. Tag classes are `bg hollow <color>` (chip) or
`color <color>` (text-only chip). Icon classes are full Boxicons classes,
e.g. `bxf bx-star` or `bxf bx-star color loonix`.

## Commands (from the repo root)

```
go run ./tools build                    # render + splice into index.html + validate
go run ./tools build --check            # validate only, write nothing (pre-commit)
go run ./tools build --only web-browsers --stdout   # render one table to stdout
go run ./tools build --round-trip [-v]  # byte-diff rendered tables vs index.html
                                        # (-v prints every deviation hunk)
go run ./tools validate                 # validate data dirs + whole index.html
go run ./tools validate --data          # data files only
go run ./tools validate index.html      # one HTML file only
go run ./tools extract --list           # list table ids in index.html
go run ./tools extract apps-office      # (re-)extract one table (migration tool)
go test ./tools                         # unit tests
go vet ./tools                          # static checks
```

Prefer a binary? `go build -o tools/yotld ./tools` then `tools/yotld build`
(plain `go build ./tools` can't write its `tools` binary next to the `tools/`
directory — always pass `-o`).

## What the validator catches

Duplicate ids (document-wide), unresolved `href="#…"` anchors, missing local
`src=`/`poster=` files, `target="_blank"` without `rel="noopener"`,
`copy('id')` without a matching input id, custom-element tag imbalance,
schema violations (missing required fields, off-palette colors, malformed
`flatpak_id`, copy-box/install inconsistencies, missing icon files), and
copy-box slug collisions across tables.

The `--round-trip` gate compares every rendered table against the live
`index.html` block and classifies any difference into known intentional
categories (icon-spacing, blank-lines, line-wrap, copy-box-id-fix,
copy-command-fix, href-fix, stray-</items>-dropped). After a clean build it
must report all tables byte-identical; anything else means the data and the
generated region have drifted.
