package i18n

import (
	"fmt"
	"time"
)

// FormatDate formats a date in a locale-appropriate format.
func FormatDate(t time.Time, lang string) string {
	switch lang {
	case "he":
		return t.Format("02/01/2006") // DD/MM/YYYY
	default:
		return t.Format("01/02/2006") // MM/DD/YYYY
	}
}

// FormatTime formats a time in 24-hour format.
func FormatTime(t time.Time) string {
	return t.Format("15:04") // HH:MM
}

var hebrewDays = [...]string{"יום ראשון", "יום שני", "יום שלישי", "יום רביעי", "יום חמישי", "יום שישי", "יום שבת"}
var englishDays = [...]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}

// FormatDayName returns the name of the day in the specified language.
func FormatDayName(t time.Time, lang string) string {
	weekday := t.Weekday()
	switch lang {
	case "he":
		return hebrewDays[weekday]
	default:
		return englishDays[weekday]
	}
}

// FormatRelativeTime formats the time relative to now (e.g., "5 minutes ago").
// This is a simplified implementation.
func FormatRelativeTime(t time.Time, lang string) string {
	d := time.Since(t)
	minutes := int(d.Minutes())

	switch lang {
	case "he":
		if minutes == 0 {
			return "זה עתה"
		}
		return fmt.Sprintf("לפני %d דקות", minutes)
	default:
		if minutes == 0 {
			return "just now"
		}
		return fmt.Sprintf("%d minutes ago", minutes)
	}
}
