package main

import (
	"fmt"
	"regexp"
	"time"
)

// updatedDateRe targets the featured block: <updated>Updated: <date>March 1st, 2026</date></updated>
var updatedDateRe = regexp.MustCompile(`(<updated>Updated:\s*<date>)[^<]*(</date>)`)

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

// stampUpdatedDate replaces the content of the <date> element inside <updated>.
// Returns the new text and whether the element was found.
func stampUpdatedDate(text string, t time.Time) (string, bool) {
	if !updatedDateRe.MatchString(text) {
		return text, false
	}
	return updatedDateRe.ReplaceAllString(text, "${1}"+formatSiteDate(t)+"${2}"), true
}
