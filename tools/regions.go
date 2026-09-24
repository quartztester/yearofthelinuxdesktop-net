package main

// regions.go — the generated body regions of index.html and their markers.

import (
	"fmt"
	"strings"
)

// regionDef describes one generated body region of index.html.
type regionDef struct {
	name    string // data dir name under data/
	markers [2]string
}

var regionDefs = []regionDef{
	{"state", [2]string{"<!-- GENERATED:STATE:BEGIN -->", "<!-- GENERATED:STATE:END -->"}},
	{"gaming", [2]string{"<!-- GENERATED:GAMING:BEGIN -->", "<!-- GENERATED:GAMING:END -->"}},
	{"desktops", [2]string{"<!-- GENERATED:DESKTOPS:BEGIN -->", "<!-- GENERATED:DESKTOPS:END -->"}},
	{"distros", [2]string{"<!-- GENERATED:DISTROS:BEGIN -->", "<!-- GENERATED:DISTROS:END -->"}},
	{"resources", [2]string{"<!-- GENERATED:RESOURCES:BEGIN -->", "<!-- GENERATED:RESOURCES:END -->"}},
	{"hardware", [2]string{"<!-- GENERATED:HARDWARE:BEGIN -->", "<!-- GENERATED:HARDWARE:END -->"}},
}

// markerRegion returns the content span (start, end offsets) between a marker
// pair: start = first byte after the BEGIN line, end = offset of the END
// marker's line start. The content includes its trailing newline.
func markerRegion(src, begin, end string) (int, int, error) {
	bi := strings.Index(src, begin)
	if bi < 0 {
		return 0, 0, fmt.Errorf("marker %q not found", begin)
	}
	nl := strings.IndexByte(src[bi:], '\n')
	if nl < 0 {
		return 0, 0, fmt.Errorf("marker %q not followed by newline", begin)
	}
	start := bi + nl + 1
	ei := strings.Index(src[start:], end)
	if ei < 0 {
		return 0, 0, fmt.Errorf("marker %q not found", end)
	}
	endOff := start + ei
	// back off to the start of the line containing the END marker, so the
	// span excludes the marker line's own indentation
	for endOff > start && src[endOff-1] != '\n' {
		endOff--
	}
	return start, endOff, nil
}
