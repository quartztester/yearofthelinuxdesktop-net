# Data contract

Every box-table on yearofthelinuxdesktop.net is generated from the JSON files
in this directory. **Edit data, not HTML.** This document is the contract for
both editors of the data and external consumers (via `go run ./tools export`).
For build/validate commands and the toolchain layout, see
[../tools/README.md](../tools/README.md).

## Directory layout

```
data/apps/          # 29 Apps tables (web-browsers, office, …) + _section.json
data/gaming-apps/   # 5 Gaming-apps tables + _section.json
data/state/         # ease (bar table), features (status table), notice, raw
data/gaming/        # gaming-desktops, gaming-distros tables
data/desktops/      # main DE table + 6 gallery blocks (kde-plasma…hyprland)
data/distros/       # main distro table + 5 family gallery blocks
data/resources/     # the resources table (main.json)
data/hardware/      # the hardware table (main.json)
```

Files prefixed with `_` are never loaded by the build. `data/state/_sources.json`
is the agent-facing watch list for the features table: per feature it records
the current status, the URLs to re-check for news, and what change would move
the needle. Agents updating `features.json` follow its `_comment` instructions,
bump the `checked` stamps, and rebuild. Nothing from `_` files reaches the
frontend.

Each directory has a `_section.json` whose `order` array lists the table
files (without `.json`) in page order. Two file shapes exist:

- **Plain table file** (apps, gaming-apps, gaming, resources, state,
  desktops/main, distros/main): a top-level table object with an `items` array.
- **Body-block file** (desktops, distros galleries; state notice/raw): an
  object with a `"type"` key — `"gallery"` (expandable section wrapping a
  nested `table`), `"notice"`, or `"raw"`.

## Per-file schema

### Table object

| field | meaning | optionality |
|---|---|---|
| `id` | HTML table id (e.g. `apps-web-browsers`) | optional |
| `name` | display name | required |
| `class` / `class_first` | palette class + placement | optional |
| `back_to_top` | back-to-top link (default true) | optional |
| `toc_label` | TOC label override | optional |
| `items` | array of item blocks (below) | required |
| `notes_title` | notes heading (`"Notes"` default, `"Legend"`, `""` = none) | optional |
| `notes_html` | raw inner HTML of the notes box | optional |

### Item blocks (`items[]` elements)

Discriminated by `"type"`:

- **`"app"`** — an app / desktop / distro / resource entry (schema below).
- **`"heading"`** — `{text, color?, divider?}` section sub-heading.
- **`"divider"`** — no fields.
- **`"notice"`** — `{style ("info"|"warn"), heading_html, content_html}` callout.
- **`"details"`** — `{summary, items}` collapsible group; `items` may nest
  more `app` blocks (used for "Other Options" groups in desktops/distros).
- **`"raw"`** — `{html}` passthrough.
- **`"bar"`** — `{label, icon, color, percent}` ease-rating bar (state only).
- **`"status"`** — `{status?, icon?, name, name_color?, detail, note?, sources?, checked?}`
  feature-status row (state only). `status` is `works|partial|dev|broken` and
  derives the icon; explicit `icon` still wins. `note` adds an "in the works"
  line, `sources` is a `tags`-shaped array of link chips, `checked` is a
  `YYYY-MM` freshness stamp.

### App entry (`{"type": "app", …}`)

| field | meaning | optionality |
|---|---|---|
| `name` | display name | required |
| `name_color` | palette color for the name | optional |
| `detail` | one-line subtitle (e.g. "Open Source") | required |
| `icon`, `icon2` | repo-relative image paths | optional |
| `pre_x`, `pre_x_color` | leading badge text (distro rows) | optional |
| `tags` | array of `{text, class?, icon?, href?}` chips | optional |
| `description` | prose one-liner **instead of** tags (resource rows) | optional |
| `flatpak_id` | Flathub app id, reverse-DNS (e.g. `org.mozilla.firefox`) — the single source of truth for the copy-box command and `appstream://` href | optional |
| `command` | copy-box command override (non-flatpak installs) | optional |
| `slug` | copy-box id slug override (default: derived from `name`); must be unique site-wide | optional |
| `copy_id` | full copy-box id override (e.g. `cargo-av1an`) | optional |
| `copy_box` | `{state: "unavailable", value, slug?, button_unavailable?}` — replaces the wired copy-box with static text | optional |
| `install` | `{label ("Install"|"Launch"), href?, state?}` — `state: "unavailable"` = disabled button; empty `href` + `flatpak_id` = `appstream://` derived | optional |
| `website` | URL string, or `null` = unavailable Website button. **The key is always present in generated files.** | required key |
| `website_text` | Website button label override | optional |

Recognized status tag texts (parsed into booleans by the export):
`RECOMMENDED`, `HIGHLY RECOMMENDED`, `Mike's Pick`, `ALPHA STATUS`,
`BETA STATUS`, `ADVANCED`, `Web App`, `Web App Option`. Matching is exact —
`NOT RECOMMENDED` is its own tag and does **not** imply `recommended`.

## Export document (`go run ./tools export [--out path]`)

A single JSON document aggregating every `app` entry from all data dirs,
normalized for external consumers. Prose blocks (heading/notice/raw/bar/
status) are excluded; categories with no app entries are omitted.

```json
{
  "schema_version": 1,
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
| `icon` | string | repo-relative image path; omitted when absent |
| `flatpak_id` | string | the installable unit; omitted when absent |
| `appstream` | string | `appstream://<flatpak_id>`, derived; omitted when absent |
| `tags` | string[] | raw tag texts; `[]` when none |
| `recommended` | bool | has `RECOMMENDED` or `HIGHLY RECOMMENDED` tag |
| `mikes_pick` | bool | has `Mike's Pick` tag |
| `alpha` / `beta` | bool | has `ALPHA STATUS` / `BETA STATUS` tag |
| `advanced` | bool | has `ADVANCED` tag |
| `web_app` | bool | has `Web App` / `Web App Option` tag |
| `unavailable` | bool | `install.state == "unavailable"` (site shows a disabled install button) |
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
