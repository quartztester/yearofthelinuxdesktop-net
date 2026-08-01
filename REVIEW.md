# Site Review — yearofthelinuxdesktop.net

- **Site:** yearofthelinuxdesktop.net — hand-written plain HTML/CSS guide for people switching to Linux
- **Review date:** 2026-07-30 · **Implementation completed:** 2026-08-01 (branch `dev`, pending merge to `master`)
- **Scope:** content, structure, code, assets, performance, SEO, external links, editing workflow
- **Subject:** single-file site — `index.html` (10,146 lines at review time, ~640KB source, ~62KB compressed on the wire behind Cloudflare/HTTP/2), CSS/JS/images under `include/`
- **Status:** ✅ **All P0/P1/P2 items DONE; Part 2 build system IMPLEMENTED (in Go).** Remaining: merge + deploy, one content decision (COSMIC tag), and recurring freshness cycles. See **Implementation status** below.

**Executive summary (post-implementation update, 2026-08-01).** Every fix and improvement this review called for has landed on the `dev` branch. All P0 breakages are fixed (wrong anchors, 404 YouTube poster, dead outbound links, mobile-CSS overlap; the dead analytics endpoint was repaired server-side by the owner — `u.servers.moe/script.js` returns 200 again, re-verified 2026-08-01). All P1 quick wins are done (typo sweep, duplicate ids, `rel="noopener"`, pinch-zoom restored, ~2.6MB of dead assets removed). All P2 improvement passes are done: images lazy-load, boxicons are self-hosted, Oxygen ships as woff2 with `font-display: swap`, the tweet embed is a native quote, the accessibility pass (real menu button, skip link, focus-visible, reduced motion) and SEO pass (meta, canonical, robots.txt, sitemap.xml, FAQ JSON-LD) landed, and the two "Section Needs More Work" areas are finished (features table expanded to 17 rows, Modularity rewritten, Custom Disk Setup and Partitioning guide written). The Part 2 editing system is fully implemented — **in Go (stdlib only), not the python3 the spec described** — and now generates every box-table section of the site (8 marker pairs, 417 entries) from JSON under `data/`, with build/extract/validate/`--external-links`/export tooling, round-trip byte gates, and passing tests. What remains is deployment and a small list of owner decisions — see Implementation status → Remaining / deferred. The original review text is preserved below with per-item status annotations.

---

# Implementation status (authoritative, 2026-08-01)

Branch: `dev` (clean). Full history: `git log --oneline master..dev`.

## Done — Part 1 fixes

| Item | Status | Commit(s) |
|---|---|---|
| P0-1 footer `#about` anchor | ✅ DONE | `0ca91c7` |
| P0-2 Gaming h2 wrong anchor | ✅ DONE | `0ca91c7` |
| P0-3 YouTube thumbnail 404 | ✅ DONE | `3650017` (fallback chain in `common.js`) |
| P0-4 analytics 502 | ✅ DONE | owner, server-side — no commit; `u.servers.moe` back up (200 re-verified 2026-08-01) |
| P0-5 mobile menu overlap | ✅ DONE | `3aa120d` + follow-up `58d82f9` |
| P0-6 `http://` links / qtpfsgui | ✅ DONE | `0ca91c7` (→ Luminance HDR) |
| P0-7 four broken links | ✅ DONE | `0ca91c7` (Joplin typo, ZapZap URL) + `7360ef2` (Corel Vector & Clear Linux entries removed) |
| P1-1 NOT RECOMENDED ×25 | ✅ DONE | `0ca91c7` (0 remaining) |
| P1-2 typo & copy-edit sweep | ✅ DONE | `0ca91c7` (+ `ccom.jetbrains` typo fixed in data during extraction, `7360ef2`) |
| P1-3 Windows 10 EOL past tense | ✅ DONE | `0ca91c7` (countdown later removed, `b3d946a`) |
| P1-4 duplicate/misused ids | ✅ DONE | `0ca91c7` (hand-written regions, incl. KeePassXC command + `id="ease"`) — then made impossible by construction in generated regions (`675d495`, `7360ef2`) |
| P1-5 `rel="noopener"` ×507 | ✅ DONE | `6c1f7b5` (513 now; generator emits them automatically) |
| P1-6 `maximum-scale=1` pinch-zoom | ✅ DONE | `6c1f7b5` |
| P1-7 commented-out HTML | ✅ DONE | `0ca91c7` |
| P1-8 dead assets | ✅ DONE | `0eae4c4` (~2.6MB removed — more than the ~700KB estimated) |
| P2-1 image lazy-loading | ✅ DONE | `6c1f7b5` (all 450+ images `loading="lazy" decoding="async"`; generator emits this) |
| P2-2 boxicons CDN → self-host | ✅ DONE | `6c1f7b5` (full 3.0.8 font sets under `include/boxicons/`; subsetting left as optional — see Remaining) |
| P2-3 Oxygen woff2 + `font-display: swap` | ✅ DONE | `3aa120d` |
| P2-4 Twitter widgets.js → quote | ✅ DONE | `2432d8e` |
| P2-5 accessibility pass | ✅ DONE | `6c358e8` (real menu button + ARIA, skip link, `:focus-visible`, `prefers-reduced-motion`) |
| P2-6 dead CSS cleanup | ✅ DONE | `3aa120d` + `b3d946a` (countdown/clock rules) |
| P2-7 `common.js` cleanup | ✅ DONE | `3650017` (observers merged) + `3a5a7c4` (smooth anchor scrolling, reduced-motion gated) |
| P2-8 SEO pass | ✅ DONE | `2432d8e` (meta, canonical, robots.txt, FAQ JSON-LD) + `3a5a7c4` (sitemap.xml) |
| P2-9 "Section Needs More Work" areas | ✅ DONE | `d530b7a` (features table +8 rows → 17, notice removed; Modularity of Systems accordion rewritten; Custom Disk Setup and Partitioning guide written) |

## Done — Part 2 build system (implemented in Go)

| Piece | Status | Commit(s) |
|---|---|---|
| Toolchain + pilot extraction (`apps-web-browsers`) | ✅ DONE | `675d495` |
| Apps + gaming-apps migration (33 tables, 287 entries, byte-identical cutover) | ✅ DONE | `7360ef2` |
| All remaining sections absorbed (state, gaming, desktops, distros, resources) | ✅ DONE | `5823055` |
| `validate --external-links` checker (390 URLs, 0 dead at introduction) | ✅ DONE | `47aa36b` |
| `export` command + `data/README.md` data contract (417 entries, 223 flatpaks) — for the owner's future Go installer app | ✅ DONE | `dea08dd` |

Final state: **8 GENERATED marker pairs** (`STATE`, `DESKTOPS`, `DISTROS`, `GAMING`, `GAMING-APPS`, `APPS-TOC`, `APPS`, `RESOURCES`), every box-table on the site generated from `data/`, 417 entries. Round-trip byte gates in `tools/build.go`, golden tests in `tools/testdata/`; `go run ./tools validate` and `go test ./tools` both pass (re-verified 2026-08-01). Rendered-output (pixel) comparisons were run during each cutover. See Part 2 → "As implemented" for differences from the spec.

## Done — extra fixes not in the original review

| Fix | Commit(s) |
|---|---|
| Stray duplicated `</items>` removed | `675d495` / `7360ef2` |
| Dead copy-box ids re-derived from slugs | `675d495` / `7360ef2` |
| `ccom.jetbrains` typo | `7360ef2` (fixed in data at extraction) |
| Zulip website URL (`jitsi.org` → `zulip.com`) | `7360ef2` |
| Clear Linux entry removed (also P0-7) | `7360ef2` |
| Corel Vector entry removed (also P0-7) | `7360ef2` |
| Countdown/clock removed (EOL rewording made it obsolete) | `b3d946a` |
| Smooth anchor scrolling | `3a5a7c4` |
| `sitemap.xml` + robots sitemap reference | `3a5a7c4` |
| Content refresh batch: DLSS / RT-AMD / RT-Intel → fully-works (green-check) in the features table; COSMIC ALPHA→BETA; Asahi notice modernized; FAQ NVIDIA/DLSS wording; 4 apps added (Graphite, FogPanther, OpenToonz, Helium) | `d530b7a` |

## Remaining / deferred

1. ~~Merge `dev` → `master` + deploy~~ — ✅ **DONE 2026-08-01** — merged and pushed to `master`; the live site deploys from the web server's cron `git pull` of the repo.
2. **P3-1 recurring freshness review** — DEFERRED to the owner as a recurring calendar task (first cycle effectively done in `d530b7a`).
3. **COSMIC status-tag decision (owner)** — the refresh changed ALPHA→BETA (`d530b7a`), but verification found COSMIC actually shipped **1.0 STABLE on 2025-12-11**. Decide: keep the BETA tag or drop the status tag entirely (and update the legend entry if all ALPHA/BETA tags go).
4. ~~App-suggestion placeholders~~ — ✅ **DONE `03b4c7a`** — 21 apps added across `password-managers` (Secrets, Buttercup, Proton Pass, Enpass, Vaultwarden), `utilities` (Gear Lever, Pika Backup, CPU-X, PeaZip, HardInfo2), `cad` (OpenSCAD, SolveSpace, QCAD, Horizon EDA), `dev-tools` (Bruno, Gittyup, Meld, DBeaver, Beekeeper Studio, Wireshark), `drawing` (Aseprite); all To-Do placeholders replaced with real notes. (Podman Desktop and Pixelorama were already present.) Export: 438 entries.
5. **Optional: subset the boxicons fonts** — the full 3.0.8 font sets (basic/filled/brands, ttf+woff+woff2) are self-hosted as of `6c1f7b5`; subsetting to the used glyphs would save size but is not required.
6. **Absorb the hand-written Guide/Why/FAQ prose regions into the generator?** — ❌ **WON'T DO, by design.** Those regions are prose, not box-tables; they stay hand-written. Only the marker-delimited regions are generated.

---
---

# Part 1: Fixes by priority (original review text, annotated with status)

Priority definitions:
- **P0** — visibly or functionally broken for users right now.
- **P1** — high value, low effort; mechanical or near-mechanical wins.
- **P2** — genuine improvements that take real work (performance, a11y, SEO, cleanup).
- **P3** — long-term, recurring, or optional items.

Effort scale: **S** = under ~30 min / mechanical · **M** = half-day-ish / needs care · **L** = multi-session / architectural.

## P0 — Broken now (fix first)

### P0-1. Broken footer anchor `#about`
- **Status: ✅ DONE `0ca91c7`** — footer link now resolves (no `href="#about"` remains).
- **What/where:** `index.html:10137` — footer links to `#about`, but no element has `id="about"`; the actual target section is `id="faq"` at `index.html:9930`.
- **Why:** Clicking the footer "About" link does nothing — dead navigation on every page view.
- **Fix:** Point the footer link at `#faq` (or add `id="about"` to the intended section if "About" should land somewhere distinct).
- **Effort:** S

### P0-2. Gaming section heading links to the wrong anchor
- **Status: ✅ DONE `0ca91c7`** — Gaming `h2` now wraps `href="#gaming"`.
- **What/where:** `index.html:2981` — the Gaming `h2` is wrapped in `<a href="#guide">` instead of `#gaming` (copy-paste bug).
- **Why:** The section's own heading link jumps to the Switch Guide instead of Gaming.
- **Fix:** Change the wrapping anchor to `href="#gaming"`.
- **Effort:** S

### P0-3. Broken YouTube thumbnail (404, no fallback)
- **Status: ✅ DONE `3650017`** — fallback chain added (`maxresdefault.webp` → `hqdefault.jpg` → `mqdefault.jpg`, with load-detection because YouTube serves a placeholder that doesn't fire `onerror`).
- **What/where:** lite-embed for video id `mLAg5dTF-E4` requests `i.ytimg.com/vi_webp/.../maxresdefault.webp`, which returns 404; the labnol lite-youtube script in `include/jeweler/v2.0/js/common.js` has no fallback to `hqdefault.jpg`.
- **Why:** The embed renders a broken poster image — visible breakage in the page body.
- **Fix:** Add an `onerror` fallback chain in the lite-embed script (`maxresdefault.webp` → `hqdefault.jpg`), or pin a known-good thumbnail for that video id.
- **Effort:** S

### P0-4. Analytics script confirmed broken (502)
- **Status: ✅ DONE — fixed by the owner server-side (no commit).** `https://u.servers.moe/script.js` returns 200 again (re-verified 2026-08-01).
- **What/where:** `src="https://u.servers.moe/script.js"` (Umami) returns **502 Bad Gateway** — confirmed 2026-07-31 during the external-link audit (earlier testing also showed `ERR_BLOCKED_BY_ORB`). This is no longer a "verify" item: the analytics endpoint is down.
- **Why:** All analytics collection is silently dead; every day unfixed is lost data.
- **Fix:** Restart/repair the Umami instance behind `u.servers.moe` (check the reverse proxy / upstream service), or remove the script tag / move to a working instance. Verify by loading the site in a clean profile and watching the request return 200 and fire events.
- **Effort:** S–M (depends on what broke on the server)

### P0-5. Mobile: `menu_button` overlaps page content
- **Status: ✅ DONE `3aa120d` + `58d82f9`** — positioning fixed, and back-to-top chips kept clear of the (now fixed-position) mobile menu button.
- **What/where:** the absolute-positioned `menu_button` custom element overlaps content — it covers the "Apps A–Z List" button in rendered mobile screenshots.
- **Why:** On mobile, one primary navigation control physically obscures another; both become hard or impossible to tap.
- **Fix:** Adjust positioning/z-index/padding in `yotld.css` so the button sits clear of content (reserve space in the layout instead of pure overlay); re-test with rendered mobile screenshots.
- **Effort:** M

### P0-6. Two `http://` outbound links (one legacy/dead project)
- **Status: ✅ DONE `0ca91c7`** — qtpfsgui replaced by Luminance HDR (0 `qtpfsgui` refs remain); Slackware `http://` kept by decision.
- **What/where:** `http://qtpfsgui.sourceforge.net/` (`index.html:6461`, Image Processing Tools entry) and `http://www.slackware.com/` (`index.html:2871`, Slackware entry).
- **Why:** Qtpfsgui was renamed **Luminance HDR** ~2009 — the link points at a long-dead project identity (the audit could not even verify it: Cloudflare challenge; effectively link rot). Plain `http://` also gets flagged by browsers' HTTPS-Only modes.
- **Fix:** Replace the qtpfsgui link with the successor project (`https://luminancehdr.com` or its SourceForge page) — or drop the entry. Slackware has no working TLS on its legacy site: keep `http://`, accepting the HTTPS-Only warning.
- **Effort:** S

### P0-7. Four genuinely broken external links
- **Status: ✅ DONE `0ca91c7` + `7360ef2`** — Joplin typo and ZapZap URL fixed; Corel Vector and Clear Linux entries removed outright.
Found by the full external-link audit (397 unique URLs checked 2026-07-31; see Appendix A).

- **What/where:**
  1. `https://joplinapp.orgm` — NXDOMAIN (domain does not exist), `index.html:5174` — **Joplin** entry. Typo in the HTML.
  2. `https://rtosta.com/zapzap-web/` — 404 (confirmed via GET, twice), `index.html:4785` — **ZapZap** entry. Page was renamed.
  3. `https://app.corelvector.com` — unresolvable: CNAME points to a deleted CloudFront distribution (no A record), `index.html:6686` — **Corel Vector** "Launch" button. Corel discontinued Corel Vector; the web app is gone (`corelvector.com` apex still resolves).
  4. `https://www.clearlinux.org` — DNS SERVFAIL, nameservers globally unreachable, `index.html:2940` — **Clear Linux** distro entry. Intel discontinued Clear Linux OS (announced July 2025); its DNS infrastructure is now dead.
- **Why:** Four user-facing dead ends, two of them on product entries the guide actively recommends evaluating.
- **Fix:** (1) fix the typo → `https://joplinapp.org` (resolves, 200). (2) update href → `https://rtosta.com/zapzap/` (returns 200). (3) remove the Launch button or the whole Corel Vector entry. (4) remove the Clear Linux entry or mark it discontinued.
- **Effort:** S

## P1 — Quick wins (high value, low effort)

### P1-1. Typo: "NOT RECOMENDED" (~25 occurrences)
- **Status: ✅ DONE `0ca91c7`** — 0 occurrences remain.
- **What/where:** user-visible legend tags and item tags — `index.html:1158`, `:2155`, `:3063` and throughout (~25x site-wide; 12 of them in the Apps/Gaming region alone).
- **Why:** The most-repeated user-visible typo on the site; appears in the recommendation legend itself, undermining exactly the guidance the site exists to give.
- **Fix:** Global find/replace `NOT RECOMENDED` → `NOT RECOMMENDED`; re-read the legend rows once after.
- **Effort:** S

### P1-2. Typo & copy-edit sweep (site-wide + Apps-catalog defects)
- **Status: ✅ DONE `0ca91c7`** — listed instances fixed; the `ccom.jetbrains` typo (found later) was fixed in the data during extraction (`7360ef2`). The generator now derives commands/hrefs from one `flatpak_id` field, preventing this class of bug.
- **What/where:** in `index.html`: `citzen` (:707), `indepedent` (:737), `becuase` (:487), `accidently` ×4, `Adminstrator` (:637), `Believe or not` (:604), `the actually application` (:620), `batively` (:9981), `effrort` (:9990), `Deskptop` + `widly` (:10037), `tiliing` (:10044), `recomendations` (:10050), `its bootloader` (:10007), `more used and support` (:9938), garbled sentence `is not always usually for newer hardware` (:10031), `Very high quality Apps exists` (:222), `Undisired` (:224); plus `Oxygem Mono` in `include/jeweler/v2.0/css/yotld.css:1511`.
  Additional copy-edit defects found by the Apps-section catalog:
  - `appstream://oorg.vinegarhq.Sober` — `oorg.` typo, `index.html:3337` (the copy-box value at :3333 is correct).
  - `value="flatpak install flathub flahub io.github.brunofin.Cohesion"` — `flathub flahub` garbled command, `index.html:5265`.
  - SoftMaker FreeOffice Install button links to `https://www.zoho.com/workplace/`, `index.html:4118` (copy-paste from the Zoho entry at :4089).
  - 3 links missing `target="_blank"`: TaxHawk Website button (:4243), Cider 2 Install (:5902), Helix Install (:9084) — every other external button has it.
  - Badge typos: "Wev Dev" (should be "Web Dev"); "Simmulation" / "Simmulations" in the game-industry badges.
  - KDE Spectacle self-contradiction (:6888–6915): copy-box has class `unavailable` yet is fully wired (onclick+id) with a *wrong* command `flatpak install flathub org.kde.spectacle.desktop` (real Flathub id has no `.desktop`); its Install button carries both the same wrong appstream id *and* class `unavailable`.
- **Why:** Steady credibility damage on a guide whose pitch is "trust this hand-maintained resource"; several of these are functional bugs (wrong appstream/copy commands, wrong destination), not just spelling.
- **Fix:** One proofreading pass over the listed instances; for :10031 rewrite the garbled sentence to say what was meant. Check whether `Oxygem Mono` is a font-name reference that must match an actual family name before "fixing" it. For Spectacle: decide available-or-not, then make copy-box and button consistent with the real Flathub id. (Most of this class of bug is prevented permanently by the Part 2 build system — commands and appstream hrefs are derived from one field.)
- **Effort:** S

### P1-3. Windows 10 End-of-Life date is now in the past
- **Status: ✅ DONE `0ca91c7`** — reworded past tense; the countdown/clock was later removed entirely (`b3d946a`).
- **What/where:** `index.html:439` — "Windows 10 End-of-Life is Oct 14th, 2025".
- **Why:** Future-tense phrasing about a past date makes the site look unmaintained — especially damaging because the EOL is the site's core call-to-action.
- **Fix:** Reword to past tense / current relevance (e.g., "Windows 10 reached End-of-Life on Oct 14th, 2025").
- **Effort:** S

### P1-4. Duplicate / misused `id` attributes (invalid HTML, accidental behavior)
- **Status: ✅ DONE `0ca91c7` + `675d495`/`7360ef2`** — hand-written regions deduplicated (KeePassXC value corrected to `org.keepassxc.KeePassXC`, one `id="ease"` renamed); in generated regions ids are derived from uniqueness-enforced slugs, so duplicates are impossible by construction. Validator enforces document-wide uniqueness on every build.
- **What/where:** `id="ease"` twice (`index.html:144` and `:153`), and **19 `flatpak-*` copy-box ids each duplicated 2–3×** (apps listed in multiple tables):
  - ×2: flatpak-antimicrox (:3574, :9451), flatpak-oversteer (:3592, :9469), flatpak-razergenie (:3610, :9487), flatpak-streamcontroller (:3628, :9505), flatpak-openrgb (:3646, :9523), flatpak-onlyoffice (:4010, :4167), flatpak-thunderbird (:4292, :4384), flatpak-bluemail (:4329, :4403), flatpak-obsidian (:5003, :5290), flatpak-appflowy (:5032, :5238), flatpak-cohesion (:5059, :5265), flatpak-jellyfin (:5800, :6048), flatpak-plex (:5819, :6088), flatpak-emby (:5838, :6107), flatpak-krita (:6346, :6511), flatpak-pinta (:6364, :6602)
  - ×3: flatpak-vivaldi (:3766, :4347, :4460), flatpak-gimp (:6327, :6584, :7761), flatpak-blender (:7351, :7854, :8024)
  - Related defect: **KeePassXC's copy-box installs the wrong app** — `index.html:5516` has `value="flatpak install flathub com.bitwarden.desktop"` (Bitwarden's id) while its Install button at :5520 correctly uses `appstream://org.keepassxc.KeePassXC`.
- **Why:** Invalid HTML; behavior is accidental — `copy()` in `common.js` uses `getElementById`, which returns only the first match. It "works" today only because duplicated inputs hold identical values; the KeePassXC case shows what happens when a copy drifts: users copy the wrong install command.
- **Fix:** Deduplicate: give each copy input a unique id (or switch `copy()` to a class/`data-` attribute + event-relative lookup so ids aren't needed per-button); fix the KeePassXC value to `org.keepassxc.KeePassXC`; rename one `id="ease"`. Re-test every copy button afterward. (The Part 2 build system makes duplicates impossible by construction — ids derive from a uniqueness-enforced slug.)
- **Effort:** S–M

### P1-5. 507 `target="_blank"` links with zero `rel="noopener"`
- **Status: ✅ DONE `6c1f7b5`** — 513 links now carry `rel="noopener"`; the generator emits it automatically on external buttons.
- **What/where:** throughout `index.html` — 507 external links open in a new tab, none carry `rel="noopener"`.
- **Why:** The opened page gets a `window.opener` reference back (reverse-tabnabbing vector); modern browsers imply `noopener` for `target=_blank`, but explicit is correct and covers older engines.
- **Fix:** Mechanical pass adding `rel="noopener"` to all 507. Scriptable; spot-check a sample afterward. (The Part 2 generator emits `rel="noopener"` automatically for generated entries.)
- **Effort:** S

### P1-6. `maximum-scale=1` in viewport meta disables pinch-zoom
- **Status: ✅ DONE `6c1f7b5`** — `maximum-scale` removed; pinch-zoom re-enabled.
- **What/where:** `index.html:13` — viewport meta includes `maximum-scale=1`.
- **Why:** Blocks pinch-zoom — an accessibility failure for low-vision users (WCAG 1.4.4) with no real layout benefit on a responsive page.
- **Fix:** Remove `maximum-scale=1` (and `user-scalable=no` if present).
- **Effort:** S

### P1-7. Commented-out HTML left in production
- **Status: ✅ DONE `0ca91c7`** — block deleted.
- **What/where:** `index.html:9942` — a commented-out block ships in the live page.
- **Why:** Dead weight in a 640KB hand-edited file; maintenance noise.
- **Fix:** Delete the block (or move it to a scratch note outside the web root if it's a planned feature).
- **Effort:** S

### P1-8. Remove ~700KB of dead assets
- **Status: ✅ DONE `0eae4c4`** — ~2.6MB removed (more than estimated: mediaelement, app.css, unused images).
- **What/where:** under `include/`:
  - `jeweler/v2.0/js/mediaelement-and-player.js` (360KB) + `mediaelementplayer.css` + mejs sprite images + `renderers/` — zero references anywhere.
  - `jeweler/v2.0/css/app.css` (474 lines) — exists but is never linked.
  - 13 unused images: `favicon.xcf`, `social_card.xcf`, `yotld-social-v2025.1.png`, `KDE/plasma.avif`, `KDE/plasma-dark.png`, 3 chart PNG fallbacks, 2 `talk/` screenshots, `icons/apps/office365.avif`, `pods.avif`, `icons/other/fmhy.avif`.
- **Why:** ~700KB+ of dead weight in the web root; the `.xcf` files are GIMP *source* files that should never be publicly served. Every unused file is future confusion about what's load-bearing.
- **Fix:** Grep the repo to confirm zero references for each path, then delete; move the `.xcf` sources to a non-web assets folder rather than deleting outright.
- **Effort:** S–M

## P2 — Improvement passes (medium effort)

### P2-1. Images: no lazy-loading, no dimensions (450 images) — biggest performance win
- **Status: ✅ DONE `6c1f7b5`** — all images now `loading="lazy" decoding="async"` (generator emits this for every entry icon; hand-written regions done in the same pass).
- **What/where:** 450 `<img>` tags in `index.html` — zero with `loading="lazy"`, zero with `width`/`height`; the page is ~77,500px tall. (All 293 app icons in the Apps/Gaming region match this pattern, all with empty `alt=""`.)
- **Why:** The browser tries to fetch hundreds of below-the-fold images on load and cannot reserve layout space, causing layout shift. Biggest single performance win available; images are already AVIF, so delivery is the problem, not format.
- **Fix:** Script-assisted pass adding `loading="lazy"` + real `width`/`height` (or `aspect-ratio` in CSS) to every icon and screenshot; keep the first few above-the-fold images eager. Measure before/after.
- **Effort:** M

### P2-2. Boxicons: 3 render-blocking third-party CSS files
- **Status: ✅ DONE `6c1f7b5`** — full boxicons 3.0.8 sets (basic/filled/brands) self-hosted under `include/boxicons/`; zero `cdn.boxicons.com` references remain. Subsetting the fonts left as an optional future saving (see Remaining #5).
- **What/where:** three CSS files loaded from `cdn.boxicons.com`, render-blocking, in the `<head>`.
- **Why:** The whole icon system depends on one third-party CDN being up and fast — a single point of failure, plus a third-party request leak for every visitor.
- **Fix:** Audit which boxicons are used, self-host just that subset (subset the font or inline SVGs) under `include/`, drop the CDN links.
- **Effort:** M

### P2-3. Oxygen fonts: TTF-only, no `font-display: swap`
- **Status: ✅ DONE `3aa120d`** — woff2 faces added alongside TTF under `include/jeweler/v2.0/fonts/oxygen/`, `font-display: swap` set.
- **What/where:** Oxygen font files shipped as TTF only; `@font-face` rules lack `font-display: swap`.
- **Why:** TTF is ~4× larger than woff2; without `swap`, text is invisible while the font downloads (FOIT) on slow connections.
- **Fix:** Convert to woff2 (keep TTF as legacy fallback if desired), add `font-display: swap`, consider preloading the primary face.
- **Effort:** M

### P2-4. Twitter widgets.js for a single embedded tweet
- **Status: ✅ DONE `2432d8e`** — embed replaced with a native styled quote; `widgets.js` tag deleted (0 references remain).
- **What/where:** `index.html:423` — Twitter/X `widgets.js` (returns 200, confirmed) loaded for one embedded tweet.
- **Why:** A third-party tracker plus ~100KB of JS for what is effectively one quote.
- **Fix:** Replace the embed with a styled `<blockquote>` (cite + link to the original tweet); delete the widgets.js tag.
- **Effort:** S–M

### P2-5. Accessibility pass
- **Status: ✅ DONE `6c358e8`** — real `<button>` menu with ARIA, skip-to-content link, `:focus-visible` styles, `prefers-reduced-motion` support. (Custom-tag semantics retained by choice — roles/landmarks added instead of a rename, per option (f).)
- **What/where:** `index.html` + `yotld.css`:
  - `menu_button` is a custom element with an `onclick` — not keyboard-accessible (no focus, no Enter/Space handling, no role).
  - No skip-to-content link.
  - `outline: none` on inputs with no replacement focus style.
  - No `prefers-reduced-motion` support.
  - `h2`s wrapped in `<a>` tags (heading-inside-link pattern throughout).
  - Non-semantic custom tags throughout: `sidebar`, `box-table`, `tag`, `item`, etc.
- **Why:** Keyboard and screen-reader users get a degraded or broken experience; focus invisibility and forced motion are hard failures for some users. The custom-element styling renders fine — the issue is semantics and interaction, not appearance.
- **Fix:** Incremental, not a rewrite: (a) make `menu_button` a real `<button>` (or add `role="button" tabindex="0"` + key handler); (b) add a skip link; (c) restore a visible `:focus-visible` style; (d) wrap animations in `@media (prefers-reduced-motion: no-preference)`; (e) move anchors inside headings instead of wrapping them; (f) add ARIA roles/landmarks onto the existing custom tags as a cheaper alternative to full semantic renaming.
- **Effort:** M–L

### P2-6. Dead CSS cleanup in `yotld.css` / `base.css`
- **Status: ✅ DONE `3aa120d` + `b3d946a`** — dead rules removed, mobile menu overlap fixed in the same pass, countdown/clock rules removed with the EOL rewording.
- **What/where:** `yotld.css` ships rules for components not in this site: `topbar`, `main_menu`, `featured-image`, `epyc-cpu`, `suite_nav`, `updates-form`, `or-line`, `launch-updates`, `.countdown-container`, `.clock`, `.float-animate`; references to undefined CSS variables `--bluenova` and `--borgnode`; `topbar{min-width:1250px}` would break mobile if ever used; `scrollbar-width:20px` (invalid value — ignored); `.preload` class on `<body>` whose CSS is commented out. `base.css` ships an unused utility framework (colored buttons, progress bars, alerts, 8 empty media queries).
- **Why:** Dead rules obscure the live ones in a hand-maintained stylesheet; the undefined variables are landmines; `base.css` bloats every page load.
- **Fix:** Delete orphaned rules and the `.preload` remnant; define or remove the `--bluenova`/`--borgnode` references; strip `base.css` to what's used (or fold into `yotld.css`); fix or drop the invalid `scrollbar-width`.
- **Effort:** M

### P2-7. `common.js` cleanup
- **Status: ✅ DONE `3650017` + `3a5a7c4`** — three observers merged into one; smooth anchor scrolling added in CSS, gated behind `prefers-reduced-motion`.
- **What/where:** `include/jeweler/v2.0/js/common.js` — three copy-pasted `IntersectionObserver` blocks (lines 50, 85, 121) differing only in selector; dead `hide()` function targeting a nonexistent `.alert`; no `scroll-behavior: smooth` for the site's many anchor links.
- **Why:** Triplicated logic means every behavior change must be made three times; dead code misleads; abrupt anchor jumps are a constant small UX rough edge on a page built from anchors.
- **Fix:** Merge the three observers into one parameterized observer; delete `hide()`; add `scroll-behavior: smooth` in CSS, gated behind `prefers-reduced-motion: no-preference` (see P2-5).
- **Effort:** M

### P2-8. SEO improvements
- **Status: ✅ DONE `2432d8e` + `3a5a7c4`** — real meta description, canonical, robots.txt, FAQPage JSON-LD, plus `sitemap.xml` with a robots sitemap reference.
- **What/where:** `<head>` + site root: weak meta description ("Is Linux Desktop Prime Time ready?"); bare `<title>`; no `robots.txt`; no sitemap; no canonical link; no structured data (the FAQ section at `index.html:9930` is a natural `FAQPage` JSON-LD fit); no `apple-touch-icon`.
- **Why:** For a content site whose growth channel is search ("switching to Linux" queries), snippet text and discoverability do minimal work; missing structured data forfeits rich results the FAQ could win.
- **Fix:** Rewrite title/description with real keywords; add canonical, `robots.txt`, a (trivial, single-URL) sitemap; embed `FAQPage` JSON-LD from the existing FAQ entries; add an `apple-touch-icon`.
- **Effort:** M

### P2-9. Finish the two self-acknowledged "Section Needs More Work" areas
- **Status: ✅ DONE `d530b7a`** — features table expanded (8 new rows → 17 total, notice removed), Modularity of Systems accordion rewritten, and a full Custom Disk Setup and Partitioning guide written. (The `apps-utilities` "Notes To-Do" placeholder is NOT part of this item — it awaits the owner's app-suggestion list; see Remaining #4.)
- **What/where:** `index.html:370` (Features table) and `index.html:689` (Modularity) — both carry self-acknowledged "Section Needs More Work" notices. (Related: the `apps-utilities` box-notes at :9764 are placeholder text — "Notes To-Do".)
- **Why:** The site publicly admits sections are unfinished, visible to every reader of the narrative that funnels users into the guide.
- **Fix:** Content work: complete or rewrite those sections, then remove the notices. If they can't be finished soon, soften/remove the notices and trim to what is solid.
- **Effort:** M

## P3 — Long-term / optional

### P3-1. Time-sensitive claims need a recurring freshness review
- **Status: 🕓 DEFERRED (recurring calendar task for the owner).** First refresh cycle effectively done in `d530b7a` (DLSS/RT-AMD/RT-Intel → fully-works, COSMIC ALPHA→BETA, Asahi notice modernized, FAQ NVIDIA/DLSS wording) — but note the COSMIC 1.0-stable finding in Remaining #3, which may need a follow-up edit.
- **What/where:** `index.html:10017-10020` (NVIDIA / DLSS / Wayland status), the Asahi M-series warning, the COSMIC alpha-status note — all claims that age quickly. (The Clear Linux discontinuation in P0-7 is this class of problem, caught in the wild.)
- **Why:** Fast-moving targets; last year's accurate statement becomes this year's misinformation, and readers act on it (GPU purchases, distro choices).
- **Fix:** Set a recurring (e.g., quarterly) re-read of these passages; consider "last reviewed: <date>" markers near volatile claims.
- **Effort:** M each cycle (ongoing)

### P3-2. Architecture: the 10,146-line single HTML file is becoming unwieldy
- **Status: ❌ WON'T DO (as the item itself concluded).** The Part 2 build system absorbed every box-table section (the worst ~60%+ of the file); the rest stays hand-written. A full SSG migration remains rejected unless the site goes multi-page.
- **What/where:** `index.html` in full.
- **Why:** Editing friction and copy-paste defects grow with every section; several P0/P1 findings are symptoms. **Note:** Part 2 of this review addresses the worst 60% of this (the Apps section) without a full architecture change — a whole-site SSG migration was evaluated and rejected for now (see Part 2, Approach C).
- **Fix:** Long-term only: revisit a full SSG split if the site ever becomes multi-page. Do not migrate for its own sake — the hand-written approach plus the Part 2 build system works.
- **Effort:** L

### P3-3. Live-site delivery check — healthy, no action needed
- **Status: ✅ informational — no action taken or needed** (conclusion stands).
- **What/where:** production behind Cloudflare: HTTP/2, HTML compressed to ~62KB on the wire (good); `cf-cache-status: DYNAMIC` (no edge HTML caching — acceptable for a hand-updated single page).
- **Why:** Informational baseline: transport is already fine, so no performance effort should go to CDN/transport — spend it on P2-1 (images) instead.
- **Fix:** None required; optional short-TTL edge caching if TTFB ever becomes a concern.
- **Effort:** S (optional)

### P3-4. Copy-boxes hidden below 1300px — intentional design (author-confirmed)
- **Status: ❌ WON'T DO — by design, not a bug** (reclassified by the author 2026-07-30, before implementation; optional refinement never requested).
- **What/where:** `include/jeweler/v2.0/css/yotld.css:1615` — `.copy-box` inputs are `display:none` below a 1300px breakpoint.
- **Status (original note):** **By design, not a bug.** The copy-boxes hold flatpak terminal commands meant to be run on a Linux desktop — they are useless on a phone, so hiding them on small screens is deliberate. (The first pass of this review flagged this as a P0 defect; reclassified after author confirmation 2026-07-30.)
- **Optional refinement:** viewport width is an imperfect proxy for "is a phone" — a Linux desktop user with a narrow or half-screen-snapped browser window (under ~1300px) also loses the commands, and that user *could* run them. If that case ever matters, key the hide to touch capability (`@media (pointer: coarse)`) instead of width, or lower the breakpoint. Not required.
- **Effort:** none (S if the optional refinement is ever wanted)

---

# Part 2: Editing workflow — fixing the Apps-section maintenance problem (design record)

> **Status: ✅ IMPLEMENTED — with one major deviation: the toolchain is written in Go (stdlib only), not python3.** The owner chose Go; `tools/main.go` notes it is a "python3-free port of the original Python toolchain (tools/*.py, removed)". Everything the spec promised was delivered, and the scope grew from "Apps + TOC" to **every box-table section on the site**. See the "As implemented" note at the end of this part for the exact differences. The spec below is kept verbatim as the design record.

## The problem

The Apps section spans `index.html:3675-9782` — ~6,100 of the file's 10,146 lines (~60%). Together with the Gaming tables it holds **300 `<item>` entries in 36 `<box-table>` subsections** (268 Apps + 32 Gaming), 288 copy-boxes site-wide, 224 `flatpak-*` inputs, and a hand-maintained Table of Contents whose anchors must be kept in sync with the box-table ids by hand. Every entry is ~10–20 lines of near-identical boilerplate: icon, `<item-meta>`, badge tags, a copy-box whose `onclick` id must match its input `id`, an `appstream://` Install button, a Website button. This repetition is why the Apps section was the slowest part of the site to build — and the defect list shows the cost: 19 duplicated `flatpak-*` ids, a copy command that installs the wrong app (KeePassXC/Bitwarden), an `appstream://oorg.` typo, a `flathub flahub` garbled command, an Install button pointing at the wrong vendor's site. These are all copy-paste injuries, and they will recur as long as entries are hand-pasted.

## The three options

### Approach A — keep hand-editing, add local validation scripts
- **What:** keep editing `index.html` as today; add a `tools/` directory of python3-stdlib scripts run before publishing: `check_ids.py` (duplicate ids), `check_anchors.py` (every `href="#x"` resolves), `check_images.py` (every local `src=` exists on disk), `check_links.py` (cached HEAD checks of external URLs), optional tag-balance check.
- **Pros:** lowest effort (4–8h); zero migration risk — the file that ships is the file that's edited; immediately surfaces the known defects.
- **Cons:** does nothing about the actual pain — adding one app still means pasting ~20 lines of boilerplate and updating the TOC by hand; validation catches breakage *after* the fact and can't prevent the 21st duplicate id; copy-paste drift continues.
- **Effort:** ~4–8 h.

### Approach B — data-driven generation with splice markers (recommended)
- **What:** entries live as JSON data files; one dependency-free python3 script regenerates the Apps-section HTML and splices it into `index.html` between marker comments. Everything outside the markers stays hand-edited exactly as today. Owner workflow: edit `data/apps/*.json` → run `python3 tools/build.py` (regenerates, splices, validates) → eyeball → publish as today.
- **Pros:** kills the repetitive-HTML problem where it actually hurts; **duplicate copy-box ids become impossible by construction** (ids derived from a slug, global uniqueness enforced at build time); TOC generated from the same data so it can never drift; onclick/id pairs and appstream/flatpak consistency guaranteed (both derived from one `flatpak_id` field — kills the `oorg.vinegarhq.Sober` and KeePassXC classes of bug); reordering an app = moving a JSON object; incremental (one section at a time behind its own marker pair); boring stack — python3 stdlib only, no pip/venv/npm; round-trip byte-diff verification makes the cutover provably non-visual; fully reversible (delete the markers, back to hand-editing).
- **Cons:** two artifacts to understand (data + template logic) instead of one; the generated region must not be hand-edited (enforced by validator rule + git-diff visibility); rich notes still embed HTML inside JSON strings (acceptable escape hatch); owner must remember to run the build (failure mode is a stale-looking site, not corruption).
- **Effort:** ~2–3 working days (14–20 h), dominated by the one-time extractor and round-trip verification.

### Approach C — full migration to a static site generator (11ty or Astro)
- **What:** split `index.html` into partials, convert entries to data/content collections, move assets to the SSG pipeline, `npm run build`, deploy output.
- **Pros:** the "proper" end state — every section partialized, automatic nav/TOC, minification/asset hashing, image-optimization plugins could add lazy-loading mechanically; scales to multi-page.
- **Cons:** massive effort for a one-page site (10,146 lines to slice; the State/Why/Guide sections aren't box-table shaped and each needs its own template); breaks the boring-tech constraint (node_modules, npm audit churn, upgrades); highest regression risk (a full-site rebuild diffs every line; the site has no build step and no tests today); every prose tweak requires a build; deployment changes. Realistically 1–2 weeks of evenings. Risk of abandonment mid-migration leaves the repo worse than today; all of B's benefits for the Apps section are achievable at ~20% of C's cost.
- **Effort:** 1–2 weeks.

### Comparison

| | A: validate only | B: data + splice (rec.) | C: full SSG |
|---|---|---|---|
| Solves repetitive entry editing | No | **Yes** | Yes |
| Prevents duplicate ids | Detects only | **Impossible by construction** | Possible |
| TOC kept in sync | Manual | **Generated** | Generated |
| Effort | 4–8 h | 2–3 days | 1–2 weeks |
| New runtime deps | None | None (python3 stdlib) | node + npm packages |
| Regression risk | None | Low (verified cutover) | High (whole site rebuilt) |
| Reversible | n/a | Yes (delete markers) | Painful |
| Fits one-file hand-made ethos | Yes | **Yes** | No |

**Recommendation: B**, with A's validation scripts absorbed into B's build (`build.py` runs them post-splice). C is only worth revisiting if the site ever becomes multi-page. The design also cleanly absorbs the **Desktops, Distros, and Gaming sections later** — they share the same entry markup (Gaming is already `apps-*`-shaped; Distros/DEs add `pre_x` labels, second icons, and nested `<details>` groups, which the schema already models) — so after the Apps cutover each additional section is template work (~1 day each), not re-design.

## Approach B — concrete specification

### Directory layout

```
yearofthelinuxdesktop.net/
├── index.html                  # hand-edited as today, plus marker comments
├── include/                    # untouched (css/js/img as now)
├── data/
│   └── apps/
│       ├── _section.json       # section-level settings (legend, notices, file order)
│       ├── game-launchers.json # one file per box-table
│       ├── game-emulation.json
│       ├── web-browsers.json
│       └── …                   # ~31 files, named by slug
└── tools/
    ├── build.py                # generate + splice + validate (the only command needed)
    ├── lib_entries.py          # item/box-table → HTML rendering (imported by build.py)
    ├── lib_validate.py         # all validation checks (imported by build.py; also runnable)
    └── extract_apps.py         # ONE-TIME migration script (kept for reference/rollback)
```

One JSON file per `box-table` keeps diffs clean and lets the owner find "the browsers file" instantly; output order comes from `_section.json`'s `order` list.

### Data-file format with example entries

`_section.json`:

```json
{
  "section_id": "apps",
  "order": ["game-launchers", "game-emulation", "web-browsers", "…"],
  "toc_title": "Table of Contents: App Categories",
  "extra_toc_links": [
    {"anchor": "#gaming-apps", "label": "Gaming on Linux Apps"}
  ]
}
```

`data/apps/web-browsers.json` — the common flatpak variant plus the pure icon+tags+website variant (no `flatpak_id` ⇒ no copy-box, no Install button — the Fedora Workstation pattern at `index.html:2234`):

```json
{
  "id": "apps-web-browsers",
  "name": "Web Browsers",
  "items": [
    {
      "type": "app",
      "name": "Firefox",
      "name_color": "firefox",
      "detail": "Open Source",
      "icon": "include/img/icons/apps/firefox.avif",
      "tags": [
        {"text": "RECOMMENDED", "class": "bg hollow winblows", "icon": "bx-star"},
        {"text": "Firefox"}
      ],
      "flatpak_id": "org.mozilla.firefox",
      "website": "https://www.mozilla.org/firefox/"
    },
    {
      "type": "app",
      "name": "Tor Browser",
      "name_color": "nebula",
      "detail": "Open Source",
      "icon": "include/img/icons/apps/torbrowser.avif",
      "tags": [
        {"text": "Privacy"}
      ],
      "website": "https://www.torproject.org/download/"
    }
  ]
}
```

`data/apps/screen-capture.json` (excerpt) — the full variant: disabled copy-box, subgroup heading, collapsible details group, notes:

```json
{
  "id": "apps-screen-capture",
  "name": "Screen Capture & Screen Recording",
  "items": [
    {
      "type": "app",
      "name": "KDE Spectacle",
      "name_color": "nebula",
      "detail": "Open Source",
      "icon": "include/img/icons/apps/spectacle.avif",
      "tags": [
        {"text": "RECOMMENDED", "class": "bg hollow winblows", "icon": "bx-star"},
        {"text": "KDE ONLY", "class": "bg hollow halt"},
        {"text": "Screenshot"}
      ],
      "flatpak_id": "org.kde.spectacle",
      "copy_box": {"state": "unavailable"},
      "install": {"state": "unavailable"},
      "website": "https://apps.kde.org/spectacle/"
    },
    {"type": "heading", "text": "Screenshots", "color": "winblows"},
    {"type": "details", "summary": "More Screenshot Tools", "items": [ …nested app objects… ]}
  ],
  "notes_html": "<h5 class=\"color winblows\">Screenshots</h5>\n<p>KDE Spectacle is the best screenshot tool …</p>"
}
```

### Build-script behavior (`tools/build.py`, python3 stdlib only)

**Marker contract** — the build owns exactly two regions of `index.html`; splice is by exact string match and fails loudly if a marker pair is missing or unbalanced:

```html
<!-- GENERATED:APPS-TOC:BEGIN --> … <!-- GENERATED:APPS-TOC:END -->
<!-- GENERATED:APPS:BEGIN --> … <!-- GENERATED:APPS:END -->
```

Algorithm:
1. **Load data** — `_section.json`, then each entry file in `order`; JSON errors reported with file + line.
2. **Render** — `lib_entries.py` emits HTML with the same 4-space-indent, single-quote `<i class='bxf …'>` idioms as the hand-written original (templates captured from real items, enabling round-trip diffing).
3. **Copy-box id generation** — for every item with `flatpak_id`: slug = lowercased name with non-alphanumerics collapsed to `-`; id = `flatpak-<slug>`. The `onclick="copy('…')"` and input `id="…"` are emitted **from the same variable — they cannot diverge**. All ids go into a set; on collision the build **fails** with both item names, forcing an explicit `"slug"` override in the data (no silent `-2` suffixes that would hide a real duplicate entry). The existing 19 duplicate `flatpak-*` pairs get resolved to distinct slugs at extraction time; uniqueness is enforced on every build thereafter.
4. **Splice** — read `index.html` as text, replace content between BEGIN/END lines, preserve everything else byte-for-byte; write back only if changed; print a summary.
5. **Validate** (post-splice, against the *whole file* — hand-edited parts included):

   | Check | Catches today |
   |---|---|
   | Every `id` attribute unique document-wide | 20 duplicate ids incl. `id="ease"` ×2 |
   | Every `href="#x"` has a matching `id="x"` | footer `#about` (10137), Gaming h2 `#guide` (2981) |
   | Every TOC entry matches a generated `box-table id` and vice versa | TOC drift |
   | Every `src=`/`poster=` local path exists on disk | missing/unused images |
   | Required fields present; `flatpak_id` parses as reverse-DNS; `appstream://` href == flatpak id | `oorg.vinegarhq.Sober` typo (3337), KeePassXC wrong command (5516) |
   | Tag/icon classes from the known palette (`winblows`, `terminal`, `halt`, `firefox`, `loonix`, `nebula`, `neutron`) | class typos |
   | No `flatpak-*` id in hand-edited regions unless whitelisted | future collisions |
   | Tag balance of custom elements in generated regions | generator bugs |

   Exit non-zero with a numbered violation list on any failure; `--check` mode validates without writing (git pre-commit hook / CI later).
6. **Optional flags** — `--only web-browsers` (rebuild one entry while editing), `--external-links` (weekly cached network check, kept out of the default path).

`common.js` needs no change — `copy(id)` (`common.js:24`) is id-agnostic. The generator also emits `rel="noopener"` and `target="_blank"` on every external button automatically (fixes P1-5 and the 3 missing-`target` cases inside generated regions).

### Migration plan (8 steps, ~14–20 h total)

1. **Snapshot** (0.5 h): commit current state; copy `index.html` to a backup outside the repo or on a branch. Site untouched.
2. **Validator first** (3–4 h): write `tools/lib_validate.py` covering the check table above and run it against the untouched site. Expected: it reproduces the known defect list (20 dup ids, `#about`, missing images…). Doubles as the test suite for step 5 and immediately delivers Approach A's value.
3. **Extractor** (6–8 h): `tools/extract_apps.py` — a small stdlib parser (`html.parser.HTMLParser`) that walks the Apps line range, recognizes the observed item variants, and writes `data/apps/*.json` + `_section.json`. Notes/notices captured as raw inner-HTML strings.
4. **Resolve duplicate ids in data** (1 h): the extractor logs every `flatpak-*` collision; assign distinct `slug` overrides (e.g. the three `flatpak-gimp` entries become `gimp`, `gimp-<context>`, …). Also rename one `id="ease"` in the hand-edited State section.
5. **Round-trip verification** (2–4 h): build the Apps HTML from extracted data *without* splicing; byte-diff against the original section text. Iterate on `lib_entries.py` until the only diffs are the intentionally-fixed duplicate ids and whitespace-normalized blank lines. **This is the no-visual-regression gate.**
6. **Cutover** (1 h): insert the two marker pairs into `index.html`, run `python3 tools/build.py`, confirm the splice equals the step-5 output, open the page, click through every Apps subsection and a sample of copy buttons.
7. **Live with it** (ongoing): add one new app via JSON to shake out workflow friction; keep `extract_apps.py` and the backup for one month, then delete.
8. **Later sections (optional, ~1 day each):** Gaming (already `apps-*`-shaped — just more data files), then Distros and Desktop Environments (add `pre_x`/`icon2`/nested-`details` rendering — the schema already has the fields).

Fully reversible until step 7; the page is provably identical at every gate.

## Part 2 Appendix: JSON data schema

Per-entry file — fields map 1:1 to the observed markup variants:

| Field | Required | Maps to |
|---|---|---|
| `id` | yes | `box-table id` (validated `^apps-[a-z0-9-]+$`; gaming tables keep their existing ids verbatim) |
| `name` | yes | `box-meta > name` |
| `class` | no | `box-table class` (e.g. `"nebula"`) |
| `back_to_top` | no (default true in Apps) | the "Apps List" button in `box-meta` |
| `items[]` | yes | ordered typed objects (below) — order in file = order on page |
| `notes_html` | no | inner HTML of `box-notes > notes` after `<h4>Notes</h4>` — raw-HTML escape hatch |

`items[]` typed objects:

- `{"type": "app", …}` — a normal `<item>`:
  - `name` (req), `name_color` (palette class), `detail`, `icon` (path, req unless `pre_x` only), `icon2` (second icon), `pre_x` + `pre_x_color`
  - `tags[]`: `{"text": "…", "class": "bg hollow winblows", "icon": "bx-star"}` (icon ⇒ emitted as `<i class='bxf bx-star'></i>`)
  - `flatpak_id` (e.g. `"com.heroicgameslauncher.hgl"`) ⇒ generator emits copy-box **and** Install button, deriving both the command and the `appstream://` href from this one string
  - `install_override`: `{"state": "unavailable", "href": null}` / `copy_box`: `{"state": "unavailable", "value": "Use Package Manager", "with_id": false}` for the Steam/Spectacle variants
  - `website` (req), `website_text` (default "Website")
- `{"type": "heading", "text": "Screenshots", "color": "winblows"}` ⇒ divider + `<h5>`
- `{"type": "notice", "style": "warn|info", "heading_html": "…", "content_html": "…"}`
- `{"type": "details", "summary": "Other Distro Options", "items": […nested item objects…]}` ⇒ collapsible group
- `{"type": "raw", "html": "…"}` — last-resort passthrough, validated for tag balance

Variant coverage: all 9 observed entry variants are representable — minimal (no `flatpak_id`), full flatpak (`flatpak_id` ⇒ copy-box + appstream Install), unavailable copy-box (`state: unavailable` + note text), mixed unavailable (Spectacle), `pre_x` + second icon (Distros/DEs), tag variants (plain/colored/with-icon), collapsible groups (`type: details`), name colors, and free-text description rows (`type: raw` or a description field). The generator derives ids, classes, and copy wiring from data instead of hand-written HTML, which eliminates the entire duplicate-id / wrong-command / missing-target class of defects by construction.

## As implemented (2026-08-01) — what actually got built, and how it differs from the spec

**Approach B was implemented in full — in Go, stdlib only.** The spec above says "python3 stdlib only"; the owner chose Go instead. `tools/main.go` describes the result as a "python3-free port of the original Python toolchain (tools/*.py, removed)" — the pipeline was first built in Python per this spec, then ported to Go and the Python sources deleted. All "boring stack" properties survived the port: single static binary's worth of stdlib code, no pip/venv/npm, `go.mod` at the repo root (`module yotld`, go 1.26).

Actual layout (supersedes the "Directory layout" above — see `tools/README.md` and `data/README.md` for the living docs):

```
yearofthelinuxdesktop.net/
├── go.mod                      # module yotld
├── index.html                  # hand-edited prose + 8 GENERATED marker pairs
├── data/
│   ├── README.md               # the data contract (schema for editors + export consumers)
│   ├── apps/                   # 29 Apps tables + _section.json
│   ├── gaming-apps/            # 4 Gaming-apps tables + _section.json
│   ├── state/                  # ease (bar table), features (status table), notice, raw
│   ├── gaming/                 # gaming-desktops, gaming-distros
│   ├── desktops/               # main DE table + 6 gallery blocks (kde-plasma…hyprland)
│   ├── distros/                # main distro table + 5 family gallery blocks
│   └── resources/              # the resources table
└── tools/
    ├── main.go                 # CLI: build / extract / validate / export
    ├── render.go               # JSON → HTML renderer
    ├── extract.go              # ONE-TIME migration extractor (positioned HTML parser)
    ├── validate.go             # data-schema + rendered/whole-document HTML checks
    ├── build.go                # render + splice + round-trip gate
    ├── data.go                 # JSON data model + loading
    ├── links.go                # external-link checker (validate --external-links)
    ├── export.go               # normalized JSON export (for the future installer app)
    └── *_test.go + testdata/   # unit tests + golden round-trip files
```

Differences from the spec, point by point:

- **Language:** Go 1.26 stdlib instead of python3 stdlib (owner's choice). Commands are `go run ./tools build|extract|validate|export` instead of `python3 tools/build.py`.
- **Scope grew:** the spec covered Apps + Apps-TOC (2 marker pairs) with Gaming/Distros/DEs as "later, ~1 day each". As built, **all 8 sections are generated** — `STATE`, `DESKTOPS`, `DISTROS`, `GAMING`, `GAMING-APPS`, `APPS-TOC`, `APPS`, `RESOURCES` — 8 marker pairs, 417 entries (223 flatpaks). Only the Guide/Why/FAQ prose regions remain hand-written — deliberately (see Remaining #6, won't do by design).
- **Gates all passed:** every cutover was byte-identical except intended fixes (the classified round-trip gate in `tools/build.go` enforces this on every build; golden files in `tools/testdata/` pin it in tests), and rendered-output (pixel) comparisons were run at each step. `go run ./tools validate` and `go test ./tools` pass as of 2026-08-01.
- **New beyond spec:** `validate --external-links` (the spec's "weekly cached" flag — implemented; 390 URLs, 0 dead at introduction, `47aa36b`) and an **`export` command** (`dea08dd`) that emits a normalized, schema-versioned JSON dump of all 417 entries — created together with the `data/README.md` data contract as the integration surface for the owner's future Go installer app.
- **Schema extensions:** the added sections brought the anticipated `pre_x`/`icon2`/nested-`details` fields plus two new body-block shapes (`gallery`, `notice`, `raw` — see `data/README.md`) and a `status` item type for the features table. The variant-coverage claim above held: no markup variant was found that the schema could not represent.
- **Migration plan:** executed as written (steps 1–6 for Apps in `675d495`/`7360ef2`, step 8 for the remaining sections in `5823055`); the byte-diff gate (step 5) is now a permanent part of `build`, not a one-time check.

---

# Part 3: Completion log (replaces the original "suggested order of work")

The original 18-step plan was executed essentially in order. Where the plan text said a step, the log records what actually happened and in which commit(s).

| # | Planned step | Outcome |
|---|---|---|
| 1 | P0 deployability fixes, batch 1 (P0-1, P0-2, P0-3, P0-7, P0-6) | ✅ `0ca91c7` (anchors, links, qtpfsgui) + `3650017` (YouTube fallback); Corel Vector / Clear Linux entries removed later at extraction (`7360ef2`) |
| 2 | P0-4 analytics | ✅ owner, server-side — `u.servers.moe` back up (200 re-verified 2026-08-01) |
| 3 | P0-5 mobile CSS | ✅ `3aa120d` + follow-up `58d82f9` (back-to-top chips vs fixed menu button) |
| 4 | P1 text & copy-edit sweep (P1-1, P1-2, P1-3, P1-7) | ✅ `0ca91c7` (+ `ccom.jetbrains` in data, `7360ef2`; countdown removed `b3d946a`) |
| 5 | P1 mechanical HTML passes (P1-5, P1-6, P1-4) | ✅ `6c1f7b5` (noopener, pinch-zoom) + `0ca91c7` (ids) |
| 6 | P1-8 dead-asset removal | ✅ `0eae4c4` (~2.6MB) |
| 7 | Build system: snapshot + validator | ✅ validator written first and reproduced the known defect list; now `tools/validate.go` (Go port) |
| 8 | Build system: pilot on one subsection | ✅ `675d495` (`apps-web-browsers`, byte-identical) |
| 9 | Build system: full Apps extraction + round-trip gate | ✅ `7360ef2` (33 tables, 287 entries — Apps + gaming-apps; duplicate slugs resolved at extraction) |
| 10 | Build system: cutover | ✅ `7360ef2` (splice == gate output; verified in browser) |
| 11 | (Optional) absorb more sections | ✅ done, and sooner than planned: `5823055` (state, gaming, desktops, distros, resources) — every box-table section is now generated |
| 12 | P2-1 image pass | ✅ `6c1f7b5` (after the Apps cutover, so generated regions get it from the template — as planned) |
| 13 | P2-2 / P2-3 / P2-4 asset hygiene | ✅ `6c1f7b5` (boxicons self-hosted) + `3aa120d` (woff2 + swap) + `2432d8e` (tweet → native quote) |
| 14 | P2-6 / P2-7 CSS & JS cleanup | ✅ `3aa120d` + `b3d946a` (CSS) + `3650017` + `3a5a7c4` (JS / smooth scrolling) |
| 15 | P2-5 accessibility pass | ✅ `6c358e8` |
| 16 | P2-8 SEO pass | ✅ `2432d8e` + `3a5a7c4` (sitemap.xml) |
| 17 | P2-9 content completion | ✅ `d530b7a` (features table +8 rows, Modularity rewrite, disk-partitioning guide) |
| 18 | P3 ongoing | 🕓 first freshness cycle done (`d530b7a`); recurring cycles deferred to owner calendar |

Post-plan additions (not in the original 18 steps): `validate --external-links` checker (`47aa36b`); content refresh batch with 4 new apps — Graphite, FogPanther, OpenToonz, Helium (`d530b7a`); `export` command + `data/README.md` data contract for the future installer app (`dea08dd`).

**Remaining work** — see **Implementation status → Remaining / deferred** (top of this document): merge `dev`→`master` + deploy, P3-1 calendar, COSMIC tag decision, optional boxicons subsetting, and the explicit won't-do (generating the prose regions).

---

# Appendix A: External-link audit summary

> **2026-08-01 update:** all 4 confirmed-broken URLs were fixed or their entries removed (P0-7). A re-checker now exists in-repo: `go run ./tools validate --external-links` (introduced `47aa36b`; 390 URLs, 0 dead at introduction). The original audit record follows.

397 unique external `href` targets checked 2026-07-31 (curl HEAD/GET + headless-Chromium verification of bot-blocks + DNS-over-HTTPS forensics). **387 OK · 4 genuinely broken · 6 uncertain** (aggressive anti-bot — Cloudflare challenge or Anubis — that blocks even headless Chromium; almost certainly live, not dead). Also: 2 plain `http://` links (P0-6), 2 cookie-dependent redirect loops that work fine in browsers (`books.zoho.com` :5622 — now redirects to `www.zoho.com/us/books/`, consider updating; `cad.onshape.com` :8106), and the analytics script `u.servers.moe/script.js` returning **502** (P0-4).

## Confirmed broken (4)

| URL | Status | Line | Fix |
|---|---|---|---|
| `https://joplinapp.orgm` | NXDOMAIN | 5174 | Typo → `https://joplinapp.org` |
| `https://rtosta.com/zapzap-web/` | 404 (GET ×2) | 4785 | Update → `https://rtosta.com/zapzap/` (200) |
| `https://app.corelvector.com` | Dead CNAME (deleted CloudFront dist) | 6686 | Corel Vector discontinued — remove Launch button or entry |
| `https://www.clearlinux.org` | DNS SERVFAIL (global) | 2940 | Clear Linux discontinued by Intel — remove entry or mark discontinued |

## Uncertain — unverifiable from here, probably fine (6)

| URL | Blocker | Line |
|---|---|---|
| `https://www.canva.com/design/` | Cloudflare challenge | 6759 |
| `https://www.unrealengine.com/en-US/linux` | Cloudflare challenge (parent `/en-US/` verified 200) | 8189 |
| `http://qtpfsgui.sourceforge.net/` | Cloudflare challenge — legacy dead project; replace with Luminance HDR regardless (P0-6) | 6461 |
| `https://gitlab.gnome.org/World/eartag` | Fastly + Anubis anti-bot (406) | 6274 |
| `https://gitlab.gnome.org/World/fractal` | Fastly + Anubis anti-bot (406) | 4942 |
| `https://gitlab.gnome.org/YaLTeR/video-trimmer` | Fastly + Anubis anti-bot (406) | 7580 |

(10 further bot-blocked URLs — AnyDesk, Inkscape, Canva, Unreal Engine, Webex ×2, Slackware, QuickBooks ×2, LinkedIn — were positively verified HTTP 200 in a real browser and count as OK.)

# Appendix B: Apps-section catalog summary

> **2026-08-01 update:** this catalog describes the pre-migration hand-written markup (300 entries, 36 subsections). Post-implementation the site has **417 entries across 49 generated tables** (`go run ./tools export` for the current numbers), and the defect classes cataloged here are enforced against by `go run ./tools validate` on every build. Original record follows.

Scope: `index.html:2978-9782` (Gaming + Apps). **300 `<item>` entries across 36 `<box-table>` subsections — 268 Apps + 32 Gaming** — parsed programmatically; zero malformed tag nesting found in any of the 300 items. Site-wide construct counts: 52 `<box-table>`, 466 `<item>`, 50 `<box-notes>`, 24 `<notices>`, 35 `<details>` (only 1 in the Apps range — the TOC), 288 `.copy-box`, 398 `img.app-icon`, 270 install buttons, 224 `flatpak-*` inputs.

## Subsection anchors and entry counts (document order)

| Anchor id | Title | Items |
|---|---|---|
| `gaming-resources` | Gaming Linux Resources | 6 |
| `gaming-desktops` | Gaming Linux Desktops | 3 |
| `gaming-distros` | Gaming Linux Distros | 3 |
| `gaming-apps` | (divider anchor only — no items directly) | — |
| `apps-game-launchers` | Game Launchers & Installers | 6 |
| `apps-game-emulation` | Retro Gaming & Emulation | 2 |
| `apps-game-streaming` | Game Streaming | 5 |
| `apps-gaming-devices` | Device & Accessories Management and Tools | 7 |
| `apps-web-browsers` | Web Browsers | 12 |
| `apps-office` | Office Suites | 7 |
| `apps-pdf` | PDFs | 4 |
| `apps-taxes` | Taxes (USA) | 2 |
| `apps-email` | Email | 4 |
| `apps-calendar` | Calendar | 5 |
| `apps-messaging` | Messaging | 25 |
| `apps-notes` | Notes | 9 |
| `apps-tasks` | Tasks | 8 |
| `apps-password-managers` | Password Managers | 4 |
| `apps-finance` | Finance & Accounting | 7 |
| `apps-video` | Video Players | 7 |
| `apps-music` | Music Players | 20 |
| `apps-image-editors` | Image Editors | 4 |
| `apps-image-tools` | Image Processing and Tools | 5 |
| `apps-drawing` | Painting & Drawing | 6 |
| `apps-vector` | Vector Graphics & Illustration | 4 |
| `apps-design` | Design | 3 |
| `apps-screen-capture` | Screen Capture & Recording | 5 |
| `apps-remote-desktop` | Remote Desktop | 4 |
| `apps-audio-editing` | Audio Editing & Production, DAWs | 10 |
| `apps-video-editing` | Video Editing | 13 |
| `apps-encoding` | Media Encoding | 8 |
| `apps-3d-modeling` | 3D Modeling | 7 |
| `apps-cad` | CAD | 7 |
| `apps-game-dev` | Game Development | 11 |
| `apps-coding` | Text Editors and IDEs | 33 |
| `apps-dev-tools` | Development Tools | 9 |
| `apps-utilities` | Utilities & Tools | 25 |

All 35 content tables except `gaming-resources` have `<box-notes>`; `apps-utilities` notes are a placeholder ("Notes To-Do", :9764). All 29 Apps tables have the "Apps List" back-link; the 7 Gaming tables don't. Eight tables use `<h5>` subgroup headings (27 total); 10 raw `<div class="divider">` dividers; 1 table-level notice (Steam warning, :3232); 3 section-level legend rows; 1 section-level notice.

## Entry variants (copy-box × install-button cross-tab)

| Variant | Count | Shape |
|---|---|---|
| V-FULL | 219 | canonical flatpak entry: copy-box (wired id/onclick) + `appstream://` Install + Website |
| V-DL | 37 | copy-box `unavailable` (placeholder text) + Install → external download page |
| V-WEB | 16 (+2 hybrid) | web app: `unavailable` copy-box + "Launch" button (https, new tab) |
| V-NOINSTALL | 11 | both affordances disabled (Steam, Ladybird, web-office suites, CLI tools) |
| V-LINK | 6 | resource row: no icon/copy/install; `<tags>` holds a description sentence (all of `gaming-resources`) |
| V-SIMPLE | 6 | icon + meta + tags + Website only (gaming desktops/distros) |
| V-HYBRID | 4 | working flatpak copy-box + external Install/Launch button (Teams, Phoenix Code, 1Password, Fyrox) |
| V-BROKEN | 1 | KDE Spectacle — `unavailable` yet wired, with a wrong command (P1-2) |

Sub-variants: 4 unavailable copy-boxes still carry id/onclick; 1 unavailable Website button (Any Web Browser :4153); 983 `<tag>` chips total (470 badge / 66 color-only / 447 plain) including RECOMMENDED ×95, Mike's Pick ×61, Web App ×29, NOT RECOMENDED ×12 (typo); 32 items with empty `<tags></tags>` (9 of them the entire `apps-dev-tools` table); 1 tag containing a link (Opera :3951); tag counts per item range 0–14 (mode 2). 20 structural inconsistencies were cataloged (duplicate ids, wrong commands, badge-label drift, h5 style drift, box-table class/attribute drift, mixed install metaphors) — every one is either fixed in the Part 1 list or prevented by construction in the Part 2 generator.

---

*Sources: full code/content review, external-link audit (397 URLs), Apps/Gaming catalog (300 entries, scripted parse), editing-system design evaluation. Working notes and raw data were produced during the review; this document is the consolidated deliverable. Implementation status annotations added 2026-08-01 against branch `dev` (`git log --oneline master..dev`, 17 commits).*
