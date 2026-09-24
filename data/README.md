# Data contract

Every table on yearofthelinuxdesktop.net is generated from the JSON files
in this directory. **Edit data, not HTML.** This document is the contract for
both editors of the data and external consumers (via `go run ./tools export`).
For build/validate commands and the toolchain layout, see
[../tools/README.md](../tools/README.md).

## Directory layout

```
data/apps/          # 31 Apps tables (web-browsers, office, …) + _section.json
data/gaming-apps/   # 5 Gaming-apps tables + _section.json
data/state/         # ease (readiness), features (status cards), notice, raw
data/gaming/        # gaming-resources, gaming-desktops, gaming-distros tables
data/desktops/      # main DE table + 6 gallery blocks (kde-plasma…hyprland)
data/distros/       # main distro table + 5 family gallery blocks
data/resources/     # the resources table (main.json)
data/hardware/      # laptops (main.json) + desktops, handhelds & consoles (desktops.json)
```

Files prefixed with `_` (other than `_section.json`) are never loaded by the
build. `data/state/_sources.json` is the agent-facing watch list for the
features table: per feature it records the current status, the URLs to
re-check for news, and what change would move the needle. Agents updating
`features.json` follow its `_comment` instructions, bump the `checked`
stamps, and rebuild. Nothing from `_` files reaches the frontend.

Each directory has a `_section.json`: `order` lists the data files (without
`.json`) in page order — every data file must be listed, an unlisted file is
a validation error — and the Apps one adds `extra_toc_links`
(`[{label, anchor: "#…", icon?}]`, extra tiles on the category strip). Two
file shapes exist:

- **Plain table file** (apps, gaming-apps, gaming, resources, hardware, state,
  desktops/main, distros/main): a top-level table object with an `items` array.
- **Body-block file** (desktops, distros galleries; state notice/raw): an
  object with a `"type"` key — `"gallery"` (expandable section wrapping a
  nested `table`), `"notice"`, or `"raw"`.

**Decoding is strict**: a field not listed below (a typo, or a field retired
in the 2026-09 redesign such as `name_color` or tag `class`) fails the build
with the field's name.

## Per-file schema

### Table object

| field | meaning | optionality |
|---|---|---|
| `id` | HTML id (e.g. `apps-web-browsers`); Apps and gaming-apps tables need an `apps-` id | optional elsewhere |
| `name` | display name | required |
| `class` | plain modifier words, each rendered as `shelf--<word>` (not palette names) | optional |
| `back_to_top` | app count + "All categories" link in the title bar (default true; `false` outside the Apps catalog) | optional |
| `toc_label` | short label for the Apps category tile and sidebar entry (default: `name`) | optional |
| `icon` | Boxicons class for the title bar and category tile, e.g. `bx bx-globe` | optional |
| `legend` | ease table: `[{color, label, icon?}]`, what each item colour means (app availability) | optional |
| `scale` | ease table: `[{value, label, detail?, color?, icon?}]`, readiness tiers by minimum percent | optional |
| `items` | array of item blocks (below) | required |
| `notes_title` | notes heading (`"Notes"` default, `"Legend"`, `""` = none) | optional |
| `notes_html` | raw inner HTML of the notes box (must have text) | optional |

### Item blocks (`items[]` elements)

Discriminated by `"type"`:

- **`"app"`** — an app / desktop / distro / resource entry (schema below).
- **`"heading"`** — `{text, divider?}` sub-heading; `divider: true` draws a
  rule above it.
- **`"divider"`** — no fields; a rule.
- **`"notice"`** — `{style ("info"|"warn"), heading_html, content_html}` callout.
- **`"details"`** — `{summary, items, howto?}` collapsible group; `items` may
  nest more `app` blocks (used for "Other Options" groups in
  desktops/distros). `howto: true` marks a fold of instructions rather than
  entries (the per-distro Steam install commands): the export skips it.
- **`"raw"`** — `{html}` passthrough.
- **`"bar"`** — `{label, icon, color, percent, short?, note?, links?}` ease
  item (state only; a table of bars holds nothing else): `percent` picks its
  readiness tier from the table's `scale`, `color` its app-availability line
  from `legend`, `links` are `[{text, href: "#anchor"}]` app-category chips.
- **`"status"`** — `{status, icon?, name, detail, note?, sources?, checked?}`
  feature-status card (state only). `status` is required,
  `works|partial|dev|broken`, and derives the icon (explicit `icon` wins).
  Cards are grouped under `heading` blocks and every card in a group must
  share one status. `note` adds an "in the works" line, `sources` is
  `[{text, href, icon?}]` link chips, `checked` is a `YYYY-MM` freshness
  stamp.

### App entry (`{"type": "app", …}`)

| field | meaning | optionality |
|---|---|---|
| `name` | display name | required |
| `detail` | one-line subtitle (e.g. "Open Source") | required |
| `icon` | repo-relative image path; on distro rows, the default desktop's icon | optional |
| `icon2` | distro rows: the distro's own logo (shown as the main icon) | optional |
| `pre_x` | distro rows: the default desktop's name | optional |
| `tags` | array of `{text, href?, caution?}`. Rating texts (below) become badges; other tags form the traits line; `caution: true` moves a trait to a highlighted warning line. Rating tags can't carry `href`/`caution`. | optional |
| `description` | prose one-liner **instead of** tags (resource rows) | optional |
| `flatpak_id` | Flathub app id, reverse-DNS (e.g. `org.mozilla.firefox`) — the single source of truth for the copy command and `appstream://` Install href | optional |
| `command` | copy-button command for non-Flatpak installs (e.g. `sudo pacman -S steam`) | optional |
| `slug` | copy-button id slug override (default: derived from `name`); ids must be unique site-wide | optional |
| `copy_id` | full copy-button id override (e.g. `cargo-av1an`) | optional |
| `copy_box` | `{state: "unavailable", value}` — no copy button; `value` is a short "how to get it" hint shown when there's no Install button (the generic "Flatpak unavailable" is never shown) | optional |
| `install` | `{label ("Install"\|"Launch"), href?, state?}` — `href` = download/web-app link; `state: "unavailable"` = no Install button; omitted + `flatpak_id` = `appstream://` Install | optional |
| `website` | URL string, or `null` = no Website button. **The key is always present.** | required key |
| `website_text` | Website button label override | optional |
| `preview` | repo-relative screenshot shown as the entry's card image (desktops) | optional |

The copy button's id is `flatpak-<slug>` for Flatpak installs and
`cmd-<slug>` for `command` installs, unless `copy_id` is set.

Recognized status tag texts. Rendered as badges: `HIGHLY RECOMMENDED`,
`RECOMMENDED` (both blue, and both set the Recommended filter), `Mike's
Pick`, `ADVANCED`, `ALPHA STATUS`, `BETA STATUS`, `NOT RECOMMENDED`. Parsed
into booleans by the export: those plus `Web App` and `Web App Option`
(which stay ordinary traits on the page). Matching is exact — `NOT
RECOMMENDED` is its own tag and does **not** imply `recommended`.

## Export document (`go run ./tools export [--out path]`)

A single JSON document aggregating every `app` entry from all data dirs,
normalized for external consumers. Prose blocks (heading/notice/raw/bar/
status) and how-to folds (`details` with `howto: true`) are excluded;
categories with no app entries are omitted.

```json
{
  "schema_version": 2,
  "generated_from": "yearofthelinuxdesktop.net",
  "categories": [
    {
      "id": "apps/web-browsers",          // "<data-dir>/<file-slug>", stable
      "name": "Web Browsers",             // table display name
      "entries": [ … ]
    }
  ]
}
```

Each entry:

| field | type | meaning |
|---|---|---|
| `slug` | string | explicit `slug` or name-derived; always present |
| `name` | string | display name |
| `detail` | string | one-line subtitle |
| `description` | string | prose (resources rows); omitted when absent |
| `website` | string\|null | `null` = no website; key always present |
| `icon` | string | repo-relative image path of the entry's own logo (a distro's logo, not its desktop's); omitted when absent |
| `desktop` | string | distro rows: the default desktop's name; omitted otherwise |
| `desktop_icon` | string | distro rows: the default desktop's icon; omitted otherwise |
| `flatpak_id` | string | the installable unit; omitted when absent |
| `appstream` | string | `appstream://<flatpak_id>`, derived; omitted when absent |
| `tags` | string[] | raw tag texts; `[]` when none |
| `recommended` | bool | has `RECOMMENDED` or `HIGHLY RECOMMENDED` tag |
| `mikes_pick` | bool | has `Mike's Pick` tag |
| `alpha` / `beta` | bool | has `ALPHA STATUS` / `BETA STATUS` tag |
| `advanced` | bool | has `ADVANCED` tag |
| `web_app` | bool | has `Web App` / `Web App Option` tag |
| `unavailable` | bool | `install.state == "unavailable"` (the site shows no Install button) |
| `sets` | string[] | preset selections this entry belongs to (see below) |

### Selection sets

`sets` names the preset selections an entry belongs to, so consumers filter
instead of reimplementing curation:

- `"the_mike_way"` — every entry with `mikes_pick: true`.
- `"all_recommended"` — every entry with `recommended: true`.

Membership is exactly the boolean flags; the array is empty (`[]`) when an
entry belongs to no set.

### `schema_version` semantics

The export format is versioned for consumers to pin against:

- **Minor (additive)** changes — new fields on entries/categories, new
  categories, new set names — may happen without a version bump; consumers
  must ignore unknown fields.
- **Major** changes — field renames, removals, or changed meaning of an
  existing field — bump `schema_version` and must be called out to consumers.

History: **2** (2026-09) — `icon` on distro rows is now the distro's logo
(it was the desktop's), new `desktop` / `desktop_icon`, how-to folds (the
per-distro Steam install rows) are no longer exported as entries. **1** —
initial format.

## Consuming this from the future Go installer app

The installer should read the export (generate it fresh from this repo, or
vendor a pinned copy) rather than parsing the data files itself:

1. Run `go run ./tools export --out catalog.json` from the repo root and
   decode the document (field names are stable snake_case; ignore unknown
   fields).
2. Pick entries by set: `sets` contains `"the_mike_way"` or
   `"all_recommended"` — or let the user build a custom selection from
   `categories`/`entries`.
3. Install each selected entry with `flatpak_id`:
   `flatpak install flathub <flatpak_id>` (the `appstream` field is the
   equivalent `appstream://` URI for GUI software centers).
4. Entries without `flatpak_id` are not flatpak-installable: when `web_app`
   or `unavailable` is set (or no install path exists), open `website`
   instead (e.g. `xdg-open <website>`). `website` may be `null` — treat
   those as informational-only entries.
5. Respect `alpha`/`beta`/`advanced` as UI hints (warn before installing).

Build/validate/round-trip commands for this repo live in
[../tools/README.md](../tools/README.md).
