package main

import (
	"strings"
	"testing"
	"time"
)

func TestOrdinal(t *testing.T) {
	cases := map[int]string{
		1: "st", 2: "nd", 3: "rd", 4: "th", 10: "th",
		11: "th", 12: "th", 13: "th",
		21: "st", 22: "nd", 23: "rd", 24: "th", 31: "st",
	}
	for day, want := range cases {
		if got := ordinal(day); got != want {
			t.Errorf("ordinal(%d) = %q, want %q", day, got, want)
		}
	}
}

func TestFormatSiteDate(t *testing.T) {
	d := time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)
	if got, want := formatSiteDate(d), "March 1st, 2026"; got != want {
		t.Errorf("formatSiteDate = %q, want %q", got, want)
	}
	d = time.Date(2026, time.December, 23, 0, 0, 0, 0, time.UTC)
	if got, want := formatSiteDate(d), "December 23rd, 2026"; got != want {
		t.Errorf("formatSiteDate = %q, want %q", got, want)
	}
}

func TestStampUpdatedDate(t *testing.T) {
	page := `<p>Updated <time data-stamp="updated" datetime="2026-03-01">March 1st, 2026</time></p>`
	d := time.Date(2026, time.July, 31, 0, 0, 0, 0, time.UTC)
	out, ok := stampUpdatedDate(page, d)
	if !ok {
		t.Fatal("stampUpdatedDate: element not found")
	}
	if !strings.Contains(out, `datetime="2026-07-31">July 31st, 2026</time>`) {
		t.Errorf("stampUpdatedDate did not stamp: %s", out)
	}
	if strings.Contains(out, "March") || strings.Contains(out, "2026-03-01") {
		t.Errorf("old date still present: %s", out)
	}
	// idempotent
	out2, _ := stampUpdatedDate(out, d)
	if out2 != out {
		t.Errorf("not idempotent: %q vs %q", out2, out)
	}
}

func TestStampUpdatedDateNotFound(t *testing.T) {
	out, ok := stampUpdatedDate("<p>no date here</p>", time.Now())
	if ok {
		t.Error("expected ok=false when the stamp element is absent")
	}
	if out != "<p>no date here</p>" {
		t.Errorf("text changed on not-found: %q", out)
	}
}
