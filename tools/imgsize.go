package main

// imgsize.go — resolve pixel dimensions of local images so the renderer can
// emit width/height attributes. Reserved dimensions are what keep
// loading="lazy" images from reflowing the page as they pop in (which used to
// break in-page anchor jumps on the first pass down the page).
//
// Stdlib only: png/jpeg/gif via image.DecodeConfig; webp (RIFF), avif
// (ISOBMFF ispe box) and svg (root attrs / viewBox) get tiny header parsers.
// Sniff failures are collected and fail the build loudly — every image the
// site ships must be dimension-resolvable.

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
)

type imgDim struct{ w, h int }

var (
	imgRoot    string
	imgCache   map[string]imgDim
	imgSniffed map[string]error // src -> sniff failure (exists but unparsable)
)

// setImgRoot (re)arms the resolver for a repo root; build/validate call this
// once they know the root. With no root set (unit tests), images render
// without dimension attributes, matching pre-resolver output.
func setImgRoot(root string) {
	imgRoot = root
	imgCache = map[string]imgDim{}
	imgSniffed = map[string]error{}
}

// imgSizeProblems reports every image that exists but could not be
// dimension-sniffed. Empty means all resolved (or resolver not armed).
func imgSizeProblems() []string {
	var out []string
	for src, err := range imgSniffed {
		out = append(out, fmt.Sprintf("%s: cannot determine image dimensions (%v)", src, err))
	}
	sort.Strings(out)
	return out
}

// imgWH returns the dimensions of a repo-relative image path. ok=false when
// the resolver is unarmed, the src is remote, or sniffing failed.
func imgWH(src string) (imgDim, bool) {
	if imgRoot == "" || strings.Contains(src, "://") {
		return imgDim{}, false
	}
	if d, ok := imgCache[src]; ok {
		return d, true
	}
	if _, bad := imgSniffed[src]; bad {
		return imgDim{}, false
	}
	d, err := sniffImgSize(imgRoot + "/" + src)
	if err != nil {
		imgSniffed[src] = err
		return imgDim{}, false
	}
	imgCache[src] = d
	return d, true
}

// imgAttrs renders the width/height attribute pair for an <img>, or "".
func imgAttrs(src string) string {
	if d, ok := imgWH(src); ok {
		return fmt.Sprintf(` width="%d" height="%d"`, d.w, d.h)
	}
	return ""
}

func sniffImgSize(path string) (imgDim, error) {
	f, err := os.Open(path)
	if err != nil {
		return imgDim{}, err
	}
	defer f.Close()

	var head [64]byte
	n, _ := io.ReadAtLeast(f, head[:], 12)
	sig := head[:n]

	switch {
	case strings.HasSuffix(strings.ToLower(path), ".svg"):
		return sniffSVG(path)
	case n >= 16 && bytes.HasPrefix(sig, []byte("RIFF")) && string(sig[8:12]) == "WEBP":
		return sniffWebP(path)
	case n >= 12 && string(sig[4:8]) == "ftyp":
		return sniffISOBMFF(path)
	default:
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			return imgDim{}, err
		}
		cfg, format, err := image.DecodeConfig(f)
		if err != nil {
			return imgDim{}, fmt.Errorf("decode config: %w", err)
		}
		if cfg.Width <= 0 || cfg.Height <= 0 {
			return imgDim{}, fmt.Errorf("%s reported %dx%d", format, cfg.Width, cfg.Height)
		}
		return imgDim{cfg.Width, cfg.Height}, nil
	}
}

// ---------- AVIF / HEIF (ISOBMFF) ----------

// sniffISOBMFF finds the first "ispe" (image spatial extents) box, walking
// the meta -> iprp -> ipco container chain.
func sniffISOBMFF(path string) (imgDim, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return imgDim{}, err
	}
	payload, ok := findBox(data, "ispe", 0)
	if !ok || len(payload) < 12 {
		return imgDim{}, fmt.Errorf("no ispe box found")
	}
	w := binary.BigEndian.Uint32(payload[4:8])
	h := binary.BigEndian.Uint32(payload[8:12])
	if w == 0 || h == 0 {
		return imgDim{}, fmt.Errorf("ispe box has zero dimensions")
	}
	return imgDim{int(w), int(h)}, nil
}

// findBox walks a box stream looking for target, recursing into the known
// container boxes. depth guards against pathological nesting.
func findBox(data []byte, target string, depth int) ([]byte, bool) {
	if depth > 8 {
		return nil, false
	}
	for off := 0; off+8 <= len(data); {
		size := int(binary.BigEndian.Uint32(data[off:]))
		typ := string(data[off+4 : off+8])
		hdr := 8
		switch size {
		case 1: // 64-bit largesize follows the type
			if off+16 > len(data) {
				return nil, false
			}
			size64 := binary.BigEndian.Uint64(data[off+8:])
			if size64 > uint64(len(data)) {
				return nil, false
			}
			size = int(size64)
			hdr = 16
		case 0: // box extends to end of stream
			size = len(data) - off
		}
		if size < hdr || off+size > len(data) {
			return nil, false
		}
		payload := data[off+hdr : off+size]
		if typ == target {
			return payload, true
		}
		switch typ {
		case "meta":
			// full box: 4 bytes version/flags precede child boxes
			if len(payload) >= 4 {
				if p, ok := findBox(payload[4:], target, depth+1); ok {
					return p, true
				}
			}
		case "iprp", "ipco":
			if p, ok := findBox(payload, target, depth+1); ok {
				return p, true
			}
		}
		off += size
	}
	return nil, false
}

// ---------- WebP (RIFF) ----------

func sniffWebP(path string) (imgDim, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return imgDim{}, err
	}
	if len(data) < 30 {
		return imgDim{}, fmt.Errorf("truncated webp")
	}
	switch chunk := string(data[12:16]); chunk {
	case "VP8X": // extended: canvas (w-1, h-1) as 24-bit LE at payload+4/+7
		w := 1 + (int(data[24]) | int(data[25])<<8 | int(data[26])<<16)
		h := 1 + (int(data[27]) | int(data[28])<<8 | int(data[29])<<16)
		return imgDim{w, h}, nil
	case "VP8 ": // lossy: 0x9d012a start code, then 14-bit LE w/h
		idx := bytes.Index(data[20:], []byte{0x9d, 0x01, 0x2a})
		if idx < 0 || 20+idx+7 > len(data) {
			return imgDim{}, fmt.Errorf("no VP8 start code")
		}
		base := 20 + idx + 3
		w := int(binary.LittleEndian.Uint16(data[base:])) & 0x3fff
		h := int(binary.LittleEndian.Uint16(data[base+2:])) & 0x3fff
		return imgDim{w, h}, nil
	case "VP8L": // lossless: 0x2f sig, then packed 14-bit (w-1, h-1)
		if data[20] != 0x2f {
			return imgDim{}, fmt.Errorf("bad VP8L signature byte")
		}
		v := binary.LittleEndian.Uint32(data[21:])
		return imgDim{int(v&0x3fff) + 1, int(v>>14&0x3fff) + 1}, nil
	}
	return imgDim{}, fmt.Errorf("unknown webp chunk %q", string(data[12:16]))
}

// ---------- SVG ----------

func sniffSVG(path string) (imgDim, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return imgDim{}, err
	}
	var root struct {
		XMLName xml.Name
		Width   string `xml:"width,attr"`
		Height  string `xml:"height,attr"`
		ViewBox string `xml:"viewBox,attr"`
	}
	if err := xml.Unmarshal(data, &root); err != nil {
		return imgDim{}, fmt.Errorf("xml parse: %w", err)
	}
	if root.XMLName.Local != "svg" {
		return imgDim{}, fmt.Errorf("root element is %q, not svg", root.XMLName.Local)
	}
	if w, ok := svgNum(root.Width); ok {
		if h, ok := svgNum(root.Height); ok {
			return imgDim{w, h}, nil
		}
	}
	if root.ViewBox != "" {
		var fields []float64
		for _, f := range strings.Fields(strings.ReplaceAll(root.ViewBox, ",", " ")) {
			v, err := strconv.ParseFloat(f, 64)
			if err != nil {
				return imgDim{}, fmt.Errorf("viewBox parse: %w", err)
			}
			fields = append(fields, v)
		}
		if len(fields) == 4 && fields[2] > 0 && fields[3] > 0 {
			return imgDim{int(fields[2] + 0.5), int(fields[3] + 0.5)}, nil
		}
	}
	return imgDim{}, fmt.Errorf("no usable width/height or viewBox")
}

// svgNum parses an SVG length like "44", "44px", "2.5em" into px-ish int.
// Percentages and unitless-zero are rejected.
func svgNum(s string) (int, bool) {
	s = strings.TrimSpace(s)
	if s == "" || strings.HasSuffix(s, "%") {
		return 0, false
	}
	for _, unit := range []string{"px", "pt", "pc", "mm", "cm", "in", "em", "rem"} {
		s = strings.TrimSuffix(s, unit)
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || v <= 0 {
		return 0, false
	}
	return int(v + 0.5), true
}
