package main

import (
	"fmt"
	"regexp"
	"time"
)

// updatedDateRe targets the stamped element:
// <time data-stamp="updated" datetime="2026-03-01">March 1st, 2026</time>
var updatedDateRe = regexp.MustCompile(`(<time data-stamp="updated" datetime=")[^"]*(">)[^<]*(</time>)`)

// ordinal returns the English ordinal suffix for a day of month (1st, 2nd, 3rd, 4th...).
func ordinal(n int) string {
	if n%100 >= 11 && n%100 <= 13 {
		return "th"
	}
	switch n % 10 {
	case 1:
		return "st"
	case 2:
		return "nd"
	case 3:
		return "rd"
	default:
		return "th"
	}
}

// formatSiteDate renders t like "March 1st, 2026".
func formatSiteDate(t time.Time) string {
	return fmt.Sprintf("%s %d%s, %d", t.Format("January"), t.Day(), ordinal(t.Day()), t.Year())
}

// stampUpdatedDate rewrites every data-stamp="updated" <time> element's
// datetime attribute and text. Returns the new text and whether one was found.
func stampUpdatedDate(text string, t time.Time) (string, bool) {
	if !updatedDateRe.MatchString(text) {
		return text, false
	}
	return updatedDateRe.ReplaceAllString(text, "${1}"+t.Format("2006-01-02")+"${2}"+formatSiteDate(t)+"${3}"), true
}
