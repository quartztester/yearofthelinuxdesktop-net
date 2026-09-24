# yearofthelinuxdesktop.net

<!-- ATLAS:BEGIN -->
## Atlas tracker

This project is tracked by Atlas (status: **active**). Dashboard: this host (slug `yearofthelinuxdesktop-yearofthelinuxdesktop.net`).

Update via the `atlas` CLI (`atlas status`, `atlas task`, `atlas heartbeat`) or the API.
TRACKING.md is generated — do not hand-edit it.
<!-- ATLAS:END -->

## Commands

Site content is data-driven — edit `data/**.json`, never the GENERATED regions
of `index.html`. See `tools/README.md` and `data/README.md` for the full contract.

```
go run ./tools build          # validate, assemble the page, write index.html (stamps Updated: when it changes)
go run ./tools build --check  # full validation + "is index.html current?"; writes nothing (pre-commit)
go run ./tools build --round-trip          # fail unless index.html == a fresh build (CI gate)
go run ./tools validate       # data + whole index.html validation
go run ./tools validate --external-links   # probe every external link + Flathub id (slow, network)
go test ./tools               # unit tests incl. "index.html is current"
```

## Conventions

- Every rendered `<img>` gets real `width`/`height` from `tools/imgsize.go`
  (avif/webp/png/jpg/gif/svg) so lazy-loading never reflows the page; an
  unsniffable image fails the build. Hand-written images outside the GENERATED
  markers must carry width/height by hand. The global `img { height: auto; }`
  rule in `include/yotld/css/site.css` is load-bearing: without it
  Firefox/WebKit pin the attribute height while CSS sizes the width
  (stretched icons).
- Design system: theme tokens live in `include/yotld/css/themes.css` (one block
  per theme per appearance: Praxical Signal (the default for new visitors:
  `data-theme` on `<html>` + `DEFAULT_THEME` in site.js), Tokyo Night,
  Catppuccin, Dracula; each dark + dimmed light). `site.css` only reads theme roles, never
  hex values. A new theme = two CSS blocks + one entry in `THEMES` in
  `include/yotld/js/site.js`. Keep every text role >= 4.5:1 on surface.
- Section = workspace: the sidebar's numbered links (keys 1-9, 0) map to the
  `<section class="sec">` blocks in page order; each can have a `.sub-list` of
  in-section links that expands while it's the current section (the Apps one
  is generated). Adding a section means a `.ws-item` in the sidebar, a `.sec`
  with a `.sec-head`, and a footer link. Headings of anything with an id get a
  copy-link anchor from site.js automatically.
- Brand: the logo mark is one SVG `<symbol id="yotld-mark">` at the top of
  index.html (a `>_` terminal tile with a rainbow stripe), drawn with theme
  hues via `--mk-*` variables so it follows the rice. The favicon set in
  `include/img/brand/` (`yotld-mark.svg`, `favicon.ico`, `apple-touch-icon.png`)
  is the fixed Tokyo Night rendering of the same drawing; change both together.
  The tagline ("A certified Mike project. I use Arch, btw") sits under the
  sidebar brand and in the footer.
- Type: Inter for everything you read; JetBrains Mono only for terminals,
  commands, keys and workspace numbers. Keep it that way; the heavier display
  mono we tried first read as "fat" and hard to scan.
- The distro picker is a scored quiz: questions, candidates and points live in
  the `#quiz-data` JSON in index.html (step 2). The "Quick picks" table beside
  it is the no-JS fallback; keep both in agreement with the Distros data.
- Numbers quoted in hand-written markup come from the data via
  `<span data-stat="key">` (see tools/README.md); don't hard-code counts.
- New body sections = `data/<name>/` + entry in `regionDefs` (tools/regions.go)
  + marker pair in index.html + `exportDirs` (tools/export.go).
- `_`-prefixed JSON files are never loaded; `data/state/_sources.json` is the
  agent-facing news watch list for the features table (update the table from
  it, bump `checked` stamps, rebuild).
- Features-table status rows take a required `status: works|partial|dev|broken`
  (icon is derived), plus optional `note`, `sources` chips, `checked` stamp.
- Tags are plain `{text, href?, caution?}`: there are no colour classes. To
  show a trait as a warning, set `"caution": true` on the tag. Data decoding
  is strict, so a retired or misspelt field fails the build by name.
- Features-table cards are grouped under `heading` blocks; every card in a
  group must share one status (the validator enforces it).
- `details` folds of instructions rather than entries (the per-distro Steam
  install rows) take `"howto": true` so the export skips them.
- The ease section rates work by tier, not by bar length: edit `percent`,
  `note`, and `links` in data/state/ease.json; tiers live in its `scale`.
- Never recommend Flatpak for Steam on this site; native package manager only.
