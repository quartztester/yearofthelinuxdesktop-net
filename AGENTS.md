# yearofthelinuxdesktop.net

<!-- ATLAS:BEGIN -->
## Atlas tracker

This project is tracked by Atlas (status: **active**). Dashboard: http://atlas.dev.lan (slug `yearofthelinuxdesktop-yearofthelinuxdesktop.net`).

Update via the `atlas` CLI (`atlas status`, `atlas task`, `atlas heartbeat`) or the API.
TRACKING.md is generated — do not hand-edit it.
<!-- ATLAS:END -->

## Commands

Site content is data-driven — edit `data/**.json`, never the GENERATED regions
of `index.html`. See `tools/README.md` and `data/README.md` for the full contract.

```
go run ./tools build          # render data -> splice into index.html + validate (stamps Updated: date)
go run ./tools build --check  # validate only (pre-commit)
go run ./tools validate       # data + whole index.html validation
go run ./tools validate --external-links   # probe every external link (slow, network)
go test ./tools               # unit tests incl. golden round-trips
```

## Conventions

- Every rendered `<img>` gets real `width`/`height` from `tools/imgsize.go`
  (avif/webp/png/jpg/gif/svg) so lazy-loading never reflows the page; an
  unsniffable image fails the build. Hand-written images outside the GENERATED
  markers must carry width/height by hand. The global `img { height: auto; }`
  rule in yotld.css is load-bearing: without it Firefox/WebKit pin the
  attribute height while `max-width: 44px` clamps the width (stretched icons).
- New body sections = `data/<name>/` + entry in `regionDefs` (tools/extract.go)
  + marker pair in index.html + `exportDirs` (tools/export.go).
- `_`-prefixed JSON files are never loaded; `data/state/_sources.json` is the
  agent-facing news watch list for the features table (update the table from
  it, bump `checked` stamps, rebuild).
- Features-table status rows take `status: works|partial|dev|broken` (icon is
  derived), plus optional `note`, `sources` chips, `checked` stamp.
- Never recommend Flatpak for Steam on this site; native package manager only.
