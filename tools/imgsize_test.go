package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSniffImgSize(t *testing.T) {
	cases := []struct {
		file string
		w, h int
	}{
		{"fixture.png", 7, 5},
		{"fixture.gif", 11, 13},
		{"fixture.jpg", 9, 17},
		{"fixture-lossy.webp", 13, 29},
		{"fixture-lossless.webp", 21, 8},
		// extended (VP8X) header; 512 wide so the 24-bit width spans two bytes
		{"fixture-vp8x.webp", 512, 3},
		{"fixture.avif", 33, 21},
		{"fixture-viewbox.svg", 48, 24},
		{"fixture-wh.svg", 60, 30},
	}
	for _, c := range cases {
		t.Run(c.file, func(t *testing.T) {
			d, err := sniffImgSize(filepath.Join("testdata", c.file))
			if err != nil {
				t.Fatalf("sniffImgSize: %v", err)
			}
			if d.w != c.w || d.h != c.h {
				t.Errorf("got %dx%d, want %dx%d", d.w, d.h, c.w, c.h)
			}
		})
	}
}

func TestImgWHResolver(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "include", "img")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join("testdata", "fixture.png"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "a.png"), data, 0o644); err != nil {
		t.Fatal(err)
	}

	prev := imgRoot
	setImgRoot(root)
	t.Cleanup(func() { setImgRoot(prev) })

	d, ok := imgWH("include/img/a.png")
	if !ok || d.w != 7 || d.h != 5 {
		t.Fatalf("imgWH = %v,%v; want 7x5,true", d, ok)
	}
	if got := imgAttrs("include/img/a.png"); got != ` width="7" height="5"` {
		t.Errorf("imgAttrs = %q", got)
	}
	// remote + unknown are skipped silently, missing local file is a problem
	if _, ok := imgWH("https://example.com/x.avif"); ok {
		t.Error("remote src should not resolve")
	}
	if _, ok := imgWH("include/img/missing.png"); ok {
		t.Error("missing file should not resolve")
	}
	if probs := imgSizeProblems(); len(probs) != 1 {
		t.Errorf("imgSizeProblems = %v, want 1 entry", probs)
	}
}

func TestSVGNum(t *testing.T) {
	for in, want := range map[string]int{"44": 44, "44px": 44, "2.5em": 3, " 60 ": 60} {
		if v, ok := svgNum(in); !ok || v != want {
			t.Errorf("svgNum(%q) = %d,%v; want %d,true", in, v, ok, want)
		}
	}
	for _, in := range []string{"", "100%", "0", "abc"} {
		if v, ok := svgNum(in); ok {
			t.Errorf("svgNum(%q) = %d,true; want rejected", in, v)
		}
	}
}
