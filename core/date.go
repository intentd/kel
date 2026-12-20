package core

import (
	"fmt"
	"text/template"
	"time"
)

// dateFuncs — Date
//
// Domain: date
//
// Reason about calendar dates (YYYY-MM-DD): parsing and formatting, date
// comparisons, calendar arithmetic, date windows, weekdays and quarters.
func dateFuncs() template.FuncMap {
	return template.FuncMap{
		"dateNow":         DateNow,
		"dateFormat":      DateFormat,
		"dateValid":       DateValid,
		"dateBefore":      DateBefore,
		"dateAfter":       DateAfter,
		"dateEqual":       DateEqual,
		"dateToday":       DateToday,
		"datePast":        DatePast,
		"dateFuture":      DateFuture,
		"dateAdd":         DateAdd,
		"dateDiff":        DateDiff,
		"dateDaysUntil":   DateDaysUntil,
		"dateDaysSince":   DateDaysSince,
		"dateInWindow":    DateInWindow,
		"dateNotInWindow": DateNotInWindow,
		"dateBetween":     DateBetween,
		"dateOverlaps":    DateOverlaps,
		"dateWeekday":     DateWeekday,
		"dateWeekend":     DateWeekend,
		"dateDayOfWeek":   DateDayOfWeek,
		"dateDayOfMonth":  DateDayOfMonth,
		"dateQuarter":     DateQuarter,
	}
}

// dateLayout is the canonical date layout: YYYY-MM-DD.
const dateLayout = "2006-01-02"

// DateNow returns today's date in UTC as YYYY-MM-DD.
//
// Keywords: date, now, today, current, calendar, string
//
// Example:
//
//	{{ dateNow }}  → "2026-12-19"
func DateNow() string {
	return time.Now().UTC().Format(dateLayout)
}

// DateFormat reformats a date using a Go time format layout.
// Returns "" for an invalid date.
//
// Keywords: date, format, layout, display, readable, string
//
// Example:
//
//	{{ dateFormat "2026-04-13" "Jan 2, 2006" }}  → "Apr 13, 2026"
func DateFormat(date, layout string) string {
	t, ok := dateValue(date)
	if !ok {
		return ""
	}
	return t.Format(layout)
}

// DateValid returns true when the string is a valid YYYY-MM-DD date.
//
// Keywords: date, valid, validate, parse, boolean, check
//
// Example:
//
//	{{ dateValid "2026-12-19" }}  → true
//	{{ dateValid "2026-02-30" }}  → false
func DateValid(date string) bool {
	_, err := time.Parse(dateLayout, date)
	return err == nil
}

// DateBefore returns true when a is before b.
//
// Keywords: date, before, earlier, compare, boolean
//
// Example:
//
//	{{ dateBefore "2026-01-01" "2026-02-01" }}  → true
func DateBefore(a, b string) bool {
	d, ok := dateValues(a, b)
	return ok && d[0].Before(d[1])
}

// DateAfter returns true when a is after b.
//
// Keywords: date, after, later, compare, boolean
//
// Example:
//
//	{{ dateAfter "2026-02-01" "2026-01-01" }}  → true
func DateAfter(a, b string) bool {
	return DateBefore(b, a)
}

// DateEqual returns true when two dates are the same.
//
// Keywords: date, equal, same, compare, boolean
//
// Example:
//
//	{{ dateEqual "2026-01-01" "2026-01-01" }}  → true
func DateEqual(a, b string) bool {
	d, ok := dateValues(a, b)
	return ok && d[0].Equal(d[1])
}

// DateToday returns true when the date is today in UTC.
//
// Keywords: date, today, current, compare, boolean
//
// Example:
//
//	{{ dateToday .metadata.creationDate }}
func DateToday(date string) bool {
	return DateEqual(date, DateNow())
}

// DatePast returns true when the date is before today in UTC.
//
// Keywords: date, past, previous, expired, boolean
//
// Example:
//
//	{{ datePast .certificate.expiryDate }}
func DatePast(date string) bool {
	return DateBefore(date, DateNow())
}

// DateFuture returns true when the date is after today in UTC.
//
// Keywords: date, future, upcoming, scheduled, boolean
//
// Example:
//
//	{{ dateFuture .maintenance.date }}
func DateFuture(date string) bool {
	return DateAfter(date, DateNow())
}

// DateAdd adds a number of calendar days to a date and returns YYYY-MM-DD.
// Returns an error when the date is invalid.
//
// Keywords: date, add, days, arithmetic, calendar
//
// Example:
//
//	{{ dateAdd "2026-12-19" 7 }}   → "2026-12-26"
//	{{ dateAdd "2026-12-19" -7 }}  → "2026-12-12"
func DateAdd(date string, days int) (string, error) {
	t, ok := dateValue(date)
	if !ok {
		return "", fmt.Errorf("%q is not a date: YYYY-MM-DD", date)
	}
	return t.AddDate(0, 0, days).Format(dateLayout), nil
}

// DateDiff returns the signed number of calendar days from a to b.
// Returns an error when either date is invalid.
//
// Keywords: date, difference, days, between, arithmetic
//
// Example:
//
//	{{ dateDiff "2026-12-19" "2026-12-26" }}  → 7
//	{{ dateDiff "2026-12-26" "2026-12-19" }}  → -7
func DateDiff(a, b string) (int, error) {
	d, ok := dateValues(a, b)
	if !ok {
		return 0, fmt.Errorf("invalid date: %q or %q", a, b)
	}
	return int(d[1].Unix()/86400 - d[0].Unix()/86400), nil
}

// DateDaysUntil returns the number of calendar days until a date.
// Negative when the date is in the past; 0 for today.
//
// Keywords: date, days, until, remaining, future, calendar
//
// Example:
//
//	{{ dateDaysUntil "2026-12-26" }}  → 7
func DateDaysUntil(date string) (int, error) {
	return DateDiff(DateNow(), date)
}

// DateDaysSince returns the number of calendar days since a date.
// Negative when the date is in the future; 0 for today.
//
// Keywords: date, days, since, elapsed, past, calendar
//
// Example:
//
//	{{ dateDaysSince "2026-12-12" }}  → 7
func DateDaysSince(date string) (int, error) {
	return DateDiff(date, DateNow())
}

// DateInWindow returns true when today in UTC is within the date window
// [start, end). The start is inclusive and the end is exclusive.
// Returns false when either date is invalid.
//
// Keywords: date, window, range, between, schedule, boolean
//
// Example:
//
//	{{ dateInWindow "2026-12-01" "2027-01-01" }}
func DateInWindow(start, end string) bool {
	return DateBetween(DateNow(), start, end)
}

// DateNotInWindow returns true when today in UTC is outside the date window
// [start, end). Returns false when either date is invalid.
//
// Keywords: date, window, outside, range, maintenance, boolean
//
// Example:
//
//	{{ dateNotInWindow "2026-12-20" "2027-01-05" }}
func DateNotInWindow(start, end string) bool {
	if _, ok := dateValues(start, end); !ok {
		return false
	}
	return !DateInWindow(start, end)
}

// DateBetween returns true when date is within the date window [start, end).
// The start is inclusive and the end is exclusive.
//
// Keywords: date, between, range, window, compare, boolean
//
// Example:
//
//	{{ dateBetween .deploymentDate "2026-12-01" "2027-01-01" }}
func DateBetween(date, start, end string) bool {
	d, ok := dateValues(date, start, end)
	return ok && !d[0].Before(d[1]) && d[0].Before(d[2])
}

// DateOverlaps returns true when two date windows overlap.
// Both windows use inclusive starts and exclusive ends.
//
// Keywords: date, overlap, range, window, intersect, boolean
//
// Example:
//
//	{{ dateOverlaps "2026-12-01" "2027-01-01" "2026-12-20" "2027-01-20" }}
func DateOverlaps(startA, endA, startB, endB string) bool {
	d, ok := dateValues(startA, endA, startB, endB)
	return ok &&
		d[0].Before(d[1]) && d[2].Before(d[3]) &&
		d[0].Before(d[3]) && d[2].Before(d[1])
}

// DateWeekday returns true when the date is Monday through Friday.
//
// Keywords: date, weekday, businessday, monday, friday, boolean
//
// Example:
//
//	{{ dateWeekday "2026-12-21" }}  → true
func DateWeekday(date string) bool {
	t, ok := dateValue(date)
	return ok && t.Weekday() >= time.Monday && t.Weekday() <= time.Friday
}

// DateWeekend returns true when the date is Saturday or Sunday.
//
// Keywords: date, weekend, saturday, sunday, boolean
//
// Example:
//
//	{{ dateWeekend "2026-12-19" }}  → true
func DateWeekend(date string) bool {
	t, ok := dateValue(date)
	return ok && (t.Weekday() == time.Saturday || t.Weekday() == time.Sunday)
}

// DateDayOfWeek returns the weekday name for a date.
// Returns "" for an invalid date.
//
// Keywords: date, weekday, day, name, calendar, string
//
// Example:
//
//	{{ dateDayOfWeek "2026-12-19" }}  → "Saturday"
func DateDayOfWeek(date string) string {
	t, ok := dateValue(date)
	if !ok {
		return ""
	}
	return t.Weekday().String()
}

// DateDayOfMonth returns the day number within the month.
// Returns 0 for an invalid date.
//
// Keywords: date, day, month, number, calendar, integer
//
// Example:
//
//	{{ dateDayOfMonth "2026-12-19" }}  → 19
func DateDayOfMonth(date string) int {
	t, ok := dateValue(date)
	if !ok {
		return 0
	}
	return t.Day()
}

// DateQuarter returns the calendar quarter (1–4).
// Returns 0 for an invalid date.
//
// Keywords: date, quarter, year, calendar, integer
//
// Example:
//
//	{{ dateQuarter "2026-12-19" }}  → 4
func DateQuarter(date string) int {
	t, ok := dateValue(date)
	if !ok {
		return 0
	}
	return (int(t.Month())-1)/3 + 1
}

// dateValue parses one date, returning false when invalid.
func dateValue(date string) (time.Time, bool) {
	t, err := time.Parse(dateLayout, date)
	return t, err == nil
}

// dateValues parses multiple dates, returning false when any is invalid.
func dateValues(dates ...string) ([]time.Time, bool) {
	values := make([]time.Time, len(dates))
	for i, date := range dates {
		t, ok := dateValue(date)
		if !ok {
			return nil, false
		}
		values[i] = t
	}
	return values, true
}
