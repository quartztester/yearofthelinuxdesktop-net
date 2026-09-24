package main

// data.go — JSON data model for the site generator (schema: data/README.md).
// Decoding is strict: an unknown field in a data file is an error, so typos
// and retired fields can't slip through unnoticed. encoding/json only.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ---------- concrete block types (items[] elements) ----------

// Tag is an app trait or a status source link. App tags render as text
// (badges for the recognised rating texts); only status sources use Icon.
type Tag struct {
	Text string `json:"text"`
	Icon string `json:"icon,omitempty"` // status sources only
	Href string `json:"href,omitempty"`
	// Caution marks a trait as a warning (e.g. "Google Services"): it gets
	// its own highlighted line on the tile.
	Caution bool `json:"caution,omitempty"`
}

// Link is an in-page link chip (href is a "#anchor").
type Link struct {
	Text string `json:"text"`
	Href string `json:"href"`
}

// CopyBox marks an entry with no install command; Value is a short "how to
// get it" hint shown when the entry has no Install button either.
type CopyBox struct {
	State string `json:"state"` // always "unavailable"
	Value string `json:"value"`
}

type Install struct {
	Label string `json:"label"`           // Install | Launch
	Href  string `json:"href,omitempty"`  // empty + flatpak_id => appstream derived
	State string `json:"state,omitempty"` // "unavailable" => no Install button
}

type AppItem struct {
	Type        string   `json:"type"` // "app"
	Name        string   `json:"name"`
	Detail      string   `json:"detail"`
	Icon        string   `json:"icon,omitempty"`
	Icon2       string   `json:"icon2,omitempty"`
	PreX        string   `json:"pre_x,omitempty"` // desktop name on distro rows
	Tags        []Tag    `json:"tags,omitempty"`
	Description *string  `json:"description,omitempty"`
	FlatpakID   string   `json:"flatpak_id,omitempty"`
	Command     string   `json:"command,omitempty"`
	Slug        string   `json:"slug,omitempty"`
	CopyID      string   `json:"copy_id,omitempty"` // full copy-button id override (e.g. "cargo-av1an")
	CopyBox     *CopyBox `json:"copy_box,omitempty"`
	Install     *Install `json:"install,omitempty"`
	// Website has no omitempty on purpose: every entry states it explicitly
	// (null = no website, so no Website button).
	Website     *string `json:"website"`
	WebsiteText string  `json:"website_text,omitempty"`
	// Preview is an optional screenshot shown as the entry's card image
	// (desktop environments).
	Preview string `json:"preview,omitempty"`

	WebsiteSet bool `json:"-"` // key present in source JSON (validation only)
}

func (a *AppItem) UnmarshalJSON(data []byte) error {
	type alias AppItem
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	_, a.WebsiteSet = raw["website"]
	return strictUnmarshal(data, (*alias)(a))
}

type HeadingBlock struct {
	Type    string `json:"type"` // "heading"
	Text    string `json:"text"`
	Divider bool   `json:"divider,omitempty"`
}

type NoticeBlock struct {
	Type        string `json:"type"` // "notice"
	Style       string `json:"style"`
	HeadingHTML string `json:"heading_html"`
	ContentHTML string `json:"content_html"`
}

type DetailsBlock struct {
	Type    string  `json:"type"` // "details"
	Summary string  `json:"summary"`
	Items   []Block `json:"items"`
	// Howto marks a fold of instructions (e.g. per-distro Steam install
	// commands) rather than more entries: its rows aren't exported as apps.
	Howto bool `json:"howto,omitempty"`
}

type RawBlock struct {
	Type string `json:"type"` // "raw"
	HTML string `json:"html"`
}

// BarBlock is one ease item (State "readiness by type of work" table).
type BarBlock struct {
	Type    string `json:"type"` // "bar"
	Label   string `json:"label"`
	Icon    string `json:"icon"`            // full boxicon class
	Color   string `json:"color"`           // app availability: a key of the table's legend
	Percent int    `json:"percent"`         // picks the readiness tier from the table's scale
	Short   string `json:"short,omitempty"` // short label for the tier ladder
	Note    string `json:"note,omitempty"`  // what to know, one or two sentences (HTML)
	Links   []Link `json:"links,omitempty"` // app categories to look at
}

// StatusBlock is one feature-status card (State features table).
type StatusBlock struct {
	Type    string `json:"type"`           // "status"
	Icon    string `json:"icon,omitempty"` // boxicon class override; derived from Status when empty
	Status  string `json:"status"`         // works | partial | dev | broken (required)
	Name    string `json:"name"`
	Detail  string `json:"detail"`
	Note    string `json:"note,omitempty"`    // extra "in the works" line under the detail
	Sources []Tag  `json:"sources,omitempty"` // source/news link chips
	Checked string `json:"checked,omitempty"` // freshness stamp, e.g. "2026-08"
}

// Block is a discriminated union over the items[] element kinds.
type Block struct {
	Type    string
	App     *AppItem
	Heading *HeadingBlock
	Notice  *NoticeBlock
	Details *DetailsBlock
	Raw     *RawBlock
	Bar     *BarBlock
	Status  *StatusBlock
}

func (b *Block) UnmarshalJSON(data []byte) error {
	var t struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(data, &t); err != nil {
		return err
	}
	b.Type = t.Type
	var err error
	switch t.Type {
	case "app":
		var v AppItem
		err = strictUnmarshal(data, &v)
		b.App = &v
	case "heading":
		var v HeadingBlock
		err = strictUnmarshal(data, &v)
		b.Heading = &v
	case "divider":
		err = strictUnmarshal(data, &struct {
			Type string `json:"type"`
		}{})
	case "notice":
		var v NoticeBlock
		err = strictUnmarshal(data, &v)
		b.Notice = &v
	case "details":
		var v DetailsBlock
		err = strictUnmarshal(data, &v)
		b.Details = &v
	case "raw":
		var v RawBlock
		err = strictUnmarshal(data, &v)
		b.Raw = &v
	case "bar":
		var v BarBlock
		err = strictUnmarshal(data, &v)
		b.Bar = &v
	case "status":
		var v StatusBlock
		err = strictUnmarshal(data, &v)
		b.Status = &v
	default:
		err = fmt.Errorf("unknown block type %q", t.Type)
	}
	return err
}

// ---------- table + section ----------

type Table struct {
	ID        string  `json:"id,omitempty"`
	Name      string  `json:"name"`
	Class     string  `json:"class,omitempty"`       // extra words become shelf--<word> modifier classes
	BackToTop *bool   `json:"back_to_top,omitempty"` // omitted => true
	TocLabel  string  `json:"toc_label,omitempty"`
	Items     []Block `json:"items"`
	// NotesTitle: omitted => "Notes"; "" => no title line; any other string
	// is used verbatim.
	NotesTitle *string `json:"notes_title,omitempty"`
	NotesHTML  *string `json:"notes_html,omitempty"`
	// Icon is a Boxicons class shown beside the table title and on its
	// Apps category tile.
	Icon string `json:"icon,omitempty"`
	// Legend and Scale describe the ease table (all items "bar"): Legend
	// names what each item colour means (app availability), Scale lists the
	// readiness tiers by minimum percent.
	Legend []ChartLegend `json:"legend,omitempty"`
	Scale  []ChartTick   `json:"scale,omitempty"`
}

// ChartLegend names what one palette colour means for the ease table
// (app availability), with an optional icon.
type ChartLegend struct {
	Color string `json:"color"`
	Label string `json:"label"`
	Icon  string `json:"icon,omitempty"`
}

// ChartTick is one readiness tier of the ease table: items whose percent is
// >= Value (and below the next tier) land here.
type ChartTick struct {
	Value  int    `json:"value"`
	Label  string `json:"label"`
	Detail string `json:"detail,omitempty"`
	Color  string `json:"color,omitempty"`
	Icon   string `json:"icon,omitempty"`
}

func (t *Table) HasBackToTop() bool { return t.BackToTop == nil || *t.BackToTop }

type TocLink struct {
	Anchor string `json:"anchor"`
	Label  string `json:"label"`
	Icon   string `json:"icon,omitempty"`
}

// Section is a data directory's _section.json: the page order of its files
// (every non-"_" JSON file must be listed) and, for apps, extra links for
// the category strip.
type Section struct {
	Order         []string  `json:"order"`
	ExtraTocLinks []TocLink `json:"extra_toc_links,omitempty"`
}

// ---------- loading / saving ----------

func readJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := strictUnmarshal(data, v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// strictUnmarshal decodes JSON, rejecting unknown fields.
func strictUnmarshal(data []byte, v any) error {
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	return d.Decode(v)
}

// loadSection reads _section.json then each table file in configured order
// (or all *.json files except _* when order is empty).
func loadSection(dataDir string) (*Section, []Table, error) {
	section := &Section{}
	secPath := filepath.Join(dataDir, "_section.json")
	if _, err := os.Stat(secPath); err == nil {
		if err := readJSON(secPath, section); err != nil {
			return nil, nil, err
		}
	}
	order := section.Order
	if len(order) == 0 {
		entries, err := os.ReadDir(dataDir)
		if err != nil {
			return nil, nil, err
		}
		for _, e := range entries {
			name := e.Name()
			if strings.HasSuffix(name, ".json") && !strings.HasPrefix(name, "_") {
				order = append(order, strings.TrimSuffix(name, ".json"))
			}
		}
		sort.Strings(order)
	}
	tables := make([]Table, 0, len(order))
	for _, slug := range order {
		path := filepath.Join(dataDir, slug+".json")
		if _, err := os.Stat(path); err != nil {
			return nil, nil, fmt.Errorf("ordered table file missing: %s", path)
		}
		var t Table
		if err := readJSON(path, &t); err != nil {
			return nil, nil, err
		}
		tables = append(tables, t)
	}
	return section, tables, nil
}

// findRoot walks up from cwd looking for the repo root (index.html present).
func findRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for range 5 {
		if _, err := os.Stat(filepath.Join(dir, "index.html")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", fmt.Errorf("index.html not found in current directory or parents")
}

// ---------- section-body model (state / gaming / desktops / distros / resources) ----------

// Shot is one screenshot in a gallery block.
type Shot struct {
	Src string `json:"src"`
	Alt string `json:"alt"`
}

// Video is the gallery video block (Hyprland webm).
type Video struct {
	ID       string `json:"id"`
	Poster   string `json:"poster"`
	Src      string `json:"src"`
	Type     string `json:"type"`     // e.g. "video/webm"
	Fallback string `json:"fallback"` // no-JS/browser fallback text
}

// GalleryBlock is a per-DE / per-distro-family expandable <details> section:
// summary + screenshot strip (optional video first) + nested table.
type GalleryBlock struct {
	Type    string `json:"type"` // "gallery"
	Summary string `json:"summary"`
	Table   Table  `json:"table"`
	Shots   []Shot `json:"shots,omitempty"`
	Video   *Video `json:"video,omitempty"`
}

// BodyBlock is one element of a generated section body: a table, a gallery
// block, a section-level notice, or a raw passthrough.
type BodyBlock struct {
	Type    string
	Table   *Table
	Gallery *GalleryBlock
	Notice  *NoticeBlock
	Raw     *RawBlock
}

func (b *BodyBlock) UnmarshalJSON(data []byte) error {
	var probe map[string]json.RawMessage
	if err := json.Unmarshal(data, &probe); err != nil {
		return err
	}
	typeField := ""
	if raw, ok := probe["type"]; ok {
		_ = json.Unmarshal(raw, &typeField)
	}
	var err error
	switch typeField {
	case "": // no type key => a plain table file (apps/gaming-apps convention)
		var t Table
		err = strictUnmarshal(data, &t)
		b.Type, b.Table = "table", &t
	case "gallery":
		var g GalleryBlock
		err = strictUnmarshal(data, &g)
		b.Type, b.Gallery = "gallery", &g
	case "notice":
		var n NoticeBlock
		err = strictUnmarshal(data, &n)
		b.Type, b.Notice = "notice", &n
	case "raw":
		var r RawBlock
		err = strictUnmarshal(data, &r)
		b.Type, b.Raw = "raw", &r
	default:
		err = fmt.Errorf("unknown body block type %q", typeField)
	}
	return err
}

// loadBody reads _section.json (optional; only "order" is required) then each
// body-block file in order. A file without a "type" key is a plain table.
func loadBody(dataDir string) (*Section, []BodyBlock, error) {
	section := &Section{}
	secPath := filepath.Join(dataDir, "_section.json")
	if _, err := os.Stat(secPath); err == nil {
		if err := readJSON(secPath, section); err != nil {
			return nil, nil, err
		}
	}
	order := section.Order
	if len(order) == 0 {
		entries, err := os.ReadDir(dataDir)
		if err != nil {
			return nil, nil, err
		}
		for _, e := range entries {
			name := e.Name()
			if strings.HasSuffix(name, ".json") && !strings.HasPrefix(name, "_") {
				order = append(order, strings.TrimSuffix(name, ".json"))
			}
		}
		sort.Strings(order)
	}
	blocks := make([]BodyBlock, 0, len(order))
	for _, slug := range order {
		path := filepath.Join(dataDir, slug+".json")
		var b BodyBlock
		if err := readJSON(path, &b); err != nil {
			return nil, nil, err
		}
		blocks = append(blocks, b)
	}
	return section, blocks, nil
}

// bodyTables flattens every table in a body (top-level + nested in galleries).
func bodyTables(blocks []BodyBlock) []Table {
	var out []Table
	for _, b := range blocks {
		switch b.Type {
		case "table":
			out = append(out, *b.Table)
		case "gallery":
			out = append(out, b.Gallery.Table)
		}
	}
	return out
}
