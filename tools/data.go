package main

// data.go — JSON data model for the Apps-section build system.
// Mirrors the schema produced/consumed by the original Python tools
// (see tools/README.md). encoding/json only.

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

type Tag struct {
	Text  string `json:"text"`
	Class string `json:"class,omitempty"`
	Icon  string `json:"icon,omitempty"`
	Href  string `json:"href,omitempty"`
}

type CopyBox struct {
	State             string `json:"state"` // always "unavailable"
	Value             string `json:"value"`
	Slug              string `json:"slug,omitempty"`
	ButtonUnavailable bool   `json:"button_unavailable,omitempty"`
}

type Install struct {
	Label string `json:"label"`           // Install | Launch
	Href  string `json:"href,omitempty"`  // empty + flatpak_id => appstream derived
	State string `json:"state,omitempty"` // "unavailable" => disabled button
}

type AppItem struct {
	Type        string   `json:"type"` // "app"
	Name        string   `json:"name"`
	NameColor   string   `json:"name_color,omitempty"`
	Detail      string   `json:"detail"`
	Icon        string   `json:"icon,omitempty"`
	Icon2       string   `json:"icon2,omitempty"`
	PreX        string   `json:"pre_x,omitempty"`
	PreXColor   string   `json:"pre_x_color,omitempty"`
	Tags        []Tag    `json:"tags,omitempty"`
	Description *string  `json:"description,omitempty"`
	FlatpakID   string   `json:"flatpak_id,omitempty"`
	Command     string   `json:"command,omitempty"`
	Slug        string   `json:"slug,omitempty"`
	CopyID      string   `json:"copy_id,omitempty"` // full copy-box id override (e.g. "cargo-av1an")
	CopyBox     *CopyBox `json:"copy_box,omitempty"`
	Install     *Install `json:"install,omitempty"`
	// Website has no omitempty on purpose: the extractor always writes the key
	// (null = unavailable Website button), so generated files always carry it.
	Website     *string `json:"website"`
	WebsiteText string  `json:"website_text,omitempty"`

	WebsiteSet bool `json:"-"` // key present in source JSON (validation only)
}

func (a *AppItem) UnmarshalJSON(data []byte) error {
	type alias AppItem
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	_, a.WebsiteSet = raw["website"]
	return json.Unmarshal(data, (*alias)(a))
}

type HeadingBlock struct {
	Type    string `json:"type"` // "heading"
	Text    string `json:"text"`
	Color   string `json:"color,omitempty"`
	Divider bool   `json:"divider,omitempty"`
}

type DividerBlock struct {
	Type string `json:"type"` // "divider"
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
}

type RawBlock struct {
	Type string `json:"type"` // "raw"
	HTML string `json:"html"`
}

// BarBlock is a horizontal ease-rating bar (State #ease table):
// <bar-wrapper><bar style="width: N%"><name><i/> label</name><per>N</per></bar></bar-wrapper>
type BarBlock struct {
	Type    string `json:"type"` // "bar"
	Label   string `json:"label"`
	Icon    string `json:"icon"`  // full boxicon class
	Color   string `json:"color"` // palette color for wrapper+bar
	Percent int    `json:"percent"`
}

// StatusBlock is a pre-status icon row (State features table).
type StatusBlock struct {
	Type      string `json:"type"`             // "status"
	Icon      string `json:"icon,omitempty"`   // full boxicon class incl. color; derived from Status when empty
	Status    string `json:"status,omitempty"` // works | partial | dev | broken — derives the icon
	Name      string `json:"name"`
	NameColor string `json:"name_color,omitempty"`
	Detail    string `json:"detail"`
	Note      string `json:"note,omitempty"`    // extra "in the works" line under the detail
	Sources   []Tag  `json:"sources,omitempty"` // source/news link chips
	Checked   string `json:"checked,omitempty"` // freshness stamp, e.g. "2026-08"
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

func (b Block) MarshalJSON() ([]byte, error) {
	switch b.Type {
	case "app":
		return json.Marshal(b.App)
	case "heading":
		return json.Marshal(b.Heading)
	case "divider":
		return json.Marshal(DividerBlock{Type: "divider"})
	case "notice":
		return json.Marshal(b.Notice)
	case "details":
		return json.Marshal(b.Details)
	case "raw":
		return json.Marshal(b.Raw)
	case "bar":
		return json.Marshal(b.Bar)
	case "status":
		return json.Marshal(b.Status)
	}
	return nil, fmt.Errorf("unknown block type %q", b.Type)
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
		err = json.Unmarshal(data, &v)
		b.App = &v
	case "heading":
		var v HeadingBlock
		err = json.Unmarshal(data, &v)
		b.Heading = &v
	case "divider":
		// no fields
	case "notice":
		var v NoticeBlock
		err = json.Unmarshal(data, &v)
		b.Notice = &v
	case "details":
		var v DetailsBlock
		err = json.Unmarshal(data, &v)
		b.Details = &v
	case "raw":
		var v RawBlock
		err = json.Unmarshal(data, &v)
		b.Raw = &v
	case "bar":
		var v BarBlock
		err = json.Unmarshal(data, &v)
		b.Bar = &v
	case "status":
		var v StatusBlock
		err = json.Unmarshal(data, &v)
		b.Status = &v
	default:
		err = fmt.Errorf("unknown block type %q", t.Type)
	}
	return err
}

// ---------- table + section ----------

type Table struct {
	ID         string  `json:"id,omitempty"`
	Name       string  `json:"name"`
	Class      string  `json:"class,omitempty"`
	ClassFirst bool    `json:"class_first,omitempty"`
	BackToTop  *bool   `json:"back_to_top,omitempty"` // omitted => true
	TocLabel   string  `json:"toc_label,omitempty"`
	Items      []Block `json:"items"`
	// NotesTitle: omitted => "Notes"; "" => no <h4> line at all (features table);
	// any other string is used verbatim (e.g. "Legend" for the ease table).
	NotesTitle *string `json:"notes_title,omitempty"`
	NotesHTML  *string `json:"notes_html,omitempty"`
}

func (t *Table) HasBackToTop() bool { return t.BackToTop == nil || *t.BackToTop }

type TocLink struct {
	Anchor string `json:"anchor"`
	Label  string `json:"label"`
}

type LegendEntry struct {
	Tag     Tag    `json:"tag"`
	Meaning string `json:"meaning"`
}

type Section struct {
	SectionID     string        `json:"section_id"`
	Order         []string      `json:"order"`
	TocTitle      string        `json:"toc_title,omitempty"`
	ExtraTocLinks []TocLink     `json:"extra_toc_links,omitempty"`
	Legend        []LegendEntry `json:"legend,omitempty"`
}

// ---------- loading / saving ----------

func readJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// writeJSON marshals with 2-space indent, no HTML escaping (Python
// json.dumps(indent=2, ensure_ascii=False) compatible), trailing newline.
func writeJSON(path string, v any) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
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

// Shot is one screenshot img in a gallery block.
type Shot struct {
	Src   string `json:"src"`
	Alt   string `json:"alt"`
	Class string `json:"class"` // full | full space-top | center space-top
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
// summary + nested box-table + optional Screenshots divider/h4/imgs/video.
type GalleryBlock struct {
	Type    string `json:"type"` // "gallery"
	Summary string `json:"summary"`
	Table   Table  `json:"table"`
	Shots   []Shot `json:"shots,omitempty"`
	Video   *Video `json:"video,omitempty"`
}

// BodyBlock is one element of a generated section body: a box-table, a
// gallery <details> block, a section-level notice, or a raw passthrough.
type BodyBlock struct {
	Type    string
	Table   *Table
	Gallery *GalleryBlock
	Notice  *NoticeBlock
	Raw     *RawBlock
}

func (b BodyBlock) MarshalJSON() ([]byte, error) {
	switch b.Type {
	case "table":
		return json.Marshal(b.Table)
	case "gallery":
		return json.Marshal(b.Gallery)
	case "notice":
		return json.Marshal(b.Notice)
	case "raw":
		return json.Marshal(b.Raw)
	}
	return nil, fmt.Errorf("unknown body block type %q", b.Type)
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
	case "": // no type key => a plain box-table file (apps/gaming-apps convention)
		var t Table
		err = json.Unmarshal(data, &t)
		b.Type, b.Table = "table", &t
	case "gallery":
		var g GalleryBlock
		err = json.Unmarshal(data, &g)
		b.Type, b.Gallery = "gallery", &g
	case "notice":
		var n NoticeBlock
		err = json.Unmarshal(data, &n)
		b.Type, b.Notice = "notice", &n
	case "raw":
		var r RawBlock
		err = json.Unmarshal(data, &r)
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
