package core

import "testing"

func TestDateValue(t *testing.T) {
	tests := []struct {
		name string
		date string
		want bool
	}{
		{"valid date", "2026-12-20", true},
		{"leap day", "2024-02-29", true},
		{"invalid leap day", "2025-02-29", false},
		{"invalid month", "2026-13-01", false},
		{"invalid day", "2026-04-31", false},
		{"wrong format", "20-12-2026", false},
		{"empty", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, got := dateValue(tt.date)
			if got != tt.want {
				t.Errorf("dateValue(%q) valid = %v, want %v", tt.date, got, tt.want)
			}
		})
	}
}

func TestDateValues(t *testing.T) {
	tests := []struct {
		name  string
		dates []string
		want  bool
	}{
		{"one valid date", []string{"2026-12-20"}, true},
		{"multiple valid dates", []string{"2026-12-20", "2027-01-01"}, true},
		{"no dates", nil, true},
		{"invalid first date", []string{"invalid", "2027-01-01"}, false},
		{"invalid second date", []string{"2026-12-20", "invalid"}, false},
		{"empty date", []string{"2026-12-20", ""}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := dateValues(tt.dates...)
			if ok != tt.want {
				t.Fatalf("dateValues(%v) valid = %v, want %v", tt.dates, ok, tt.want)
			}

			if !ok {
				if got != nil {
					t.Errorf("dateValues(%v) returned values %v on failure, want nil", tt.dates, got)
				}
				return
			}

			if len(got) != len(tt.dates) {
				t.Fatalf("dateValues(%v) returned %d values, want %d", tt.dates, len(got), len(tt.dates))
			}

			for i, date := range tt.dates {
				if got[i].Format(dateLayout) != date {
					t.Errorf("dateValues(%v)[%d] = %q, want %q", tt.dates, i, got[i].Format(dateLayout), date)
				}
			}
		})
	}
}

func TestDateNow(t *testing.T) {
	got := DateNow()
	if !DateValid(got) {
		t.Errorf("DateNow() = %q, want a valid date", got)
	}
}

func TestDateFormat(t *testing.T) {
	tests := []struct {
		date, layout, want string
	}{
		{"2026-12-19", "Monday, 2 January 2006", "Saturday, 19 December 2026"},
		{"2024-02-29", "2006/01/02", "2024/02/29"},
		{"not-a-date", "2006-01-02", ""},
		{"2026-12-19", "", ""},
	}
	for _, tc := range tests {
		if got := DateFormat(tc.date, tc.layout); got != tc.want {
			t.Errorf("DateFormat(%q, %q) = %q, want %q",
				tc.date, tc.layout, got, tc.want)
		}
	}
}

func TestDateValid(t *testing.T) {
	tests := []struct {
		date string
		want bool
	}{
		{"2026-12-19", true},
		{"2024-02-29", true},
		{"2026-02-29", false},
		{"2026-13-01", false},
		{"19-12-2026", false},
		{"", false},
		{"not-a-date", false},
	}
	for _, tc := range tests {
		if got := DateValid(tc.date); got != tc.want {
			t.Errorf("DateValid(%q) = %v, want %v", tc.date, got, tc.want)
		}
	}
}

func TestDateComparisons(t *testing.T) {
	const (
		earlier = "2026-12-18"
		later   = "2026-12-20"
	)

	if !DateBefore(earlier, later) {
		t.Error("DateBefore(earlier, later) should be true")
	}
	if !DateAfter(later, earlier) {
		t.Error("DateAfter(later, earlier) should be true")
	}
	if !DateEqual(earlier, earlier) {
		t.Error("DateEqual(earlier, earlier) should be true")
	}
	if DateBefore(later, earlier) {
		t.Error("DateBefore(later, earlier) should be false")
	}
	if DateAfter(earlier, later) {
		t.Error("DateAfter(earlier, later) should be false")
	}
	if DateEqual(earlier, later) {
		t.Error("DateEqual(earlier, later) should be false")
	}
}

func TestDateComparisonsInvalid(t *testing.T) {
	if DateBefore("bad", "2026-12-19") {
		t.Error("DateBefore with invalid date should be false")
	}
	if DateAfter("2026-12-19", "bad") {
		t.Error("DateAfter with invalid date should be false")
	}
	if DateEqual("bad", "bad") {
		t.Error("DateEqual with invalid dates should be false")
	}
}

func TestDateTodayPastFuture(t *testing.T) {
	if !DateToday(DateNow()) {
		t.Error("DateToday(DateNow()) should be true")
	}
	if !DatePast("2000-01-01") {
		t.Error("DatePast(2000-01-01) should be true")
	}
	if !DateFuture("2999-12-31") {
		t.Error("DateFuture(2999-12-31) should be true")
	}
	if DatePast(DateNow()) {
		t.Error("DatePast(DateNow()) should be false")
	}
	if DateFuture(DateNow()) {
		t.Error("DateFuture(DateNow()) should be false")
	}
}

func TestDateAdd(t *testing.T) {
	tests := []struct {
		date string
		days int
		want string
	}{
		{"2026-12-19", 1, "2026-12-20"},
		{"2026-12-31", 1, "2027-01-01"},
		{"2024-02-28", 1, "2024-02-29"},
		{"2024-02-29", 1, "2024-03-01"},
		{"2026-01-01", -1, "2025-12-31"},
		{"2026-12-19", 0, "2026-12-19"},
	}
	for _, tc := range tests {
		got, err := DateAdd(tc.date, tc.days)
		if err != nil {
			t.Errorf("DateAdd(%q, %d): %v", tc.date, tc.days, err)
			continue
		}
		if got != tc.want {
			t.Errorf("DateAdd(%q, %d) = %q, want %q",
				tc.date, tc.days, got, tc.want)
		}
	}
}

func TestDateAddInvalid(t *testing.T) {
	if _, err := DateAdd("not-a-date", 1); err == nil {
		t.Error("expected an error for an invalid date")
	}
}

func TestDateDiff(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"2026-12-19", "2026-12-20", 1},
		{"2026-12-20", "2026-12-19", -1},
		{"2026-12-19", "2026-12-19", 0},
		{"2024-02-28", "2024-03-01", 2},
		{"2026-12-31", "2027-01-01", 1},
	}
	for _, tc := range tests {
		got, err := DateDiff(tc.a, tc.b)
		if err != nil {
			t.Errorf("DateDiff(%q, %q): %v", tc.a, tc.b, err)
			continue
		}
		if got != tc.want {
			t.Errorf("DateDiff(%q, %q) = %d, want %d",
				tc.a, tc.b, got, tc.want)
		}
	}
}

func TestDateDiffInvalid(t *testing.T) {
	if _, err := DateDiff("bad", "2026-12-19"); err == nil {
		t.Error("expected an error for an invalid first date")
	}
	if _, err := DateDiff("2026-12-19", "bad"); err == nil {
		t.Error("expected an error for an invalid second date")
	}
}

func TestDateDaysUntilSince(t *testing.T) {
	until, err := DateDaysUntil("2999-12-31")
	if err != nil {
		t.Fatalf("DateDaysUntil: %v", err)
	}
	if until <= 0 {
		t.Errorf("DateDaysUntil(future) = %d, want positive", until)
	}

	since, err := DateDaysSince("2000-01-01")
	if err != nil {
		t.Fatalf("DateDaysSince: %v", err)
	}
	if since <= 0 {
		t.Errorf("DateDaysSince(past) = %d, want positive", since)
	}
}

func TestDateInWindow(t *testing.T) {
	tests := []struct {
		date, start, end string
		want             bool
	}{
		{"2026-12-19", "2026-12-01", "2027-01-01", true},
		{"2026-12-01", "2026-12-01", "2027-01-01", true},
		{"2027-01-01", "2026-12-01", "2027-01-01", false},
		{"2026-11-30", "2026-12-01", "2027-01-01", false},
		{"2026-12-19", "2027-01-01", "2026-12-01", false},
		{"bad", "2026-12-01", "2027-01-01", false},
		{"2026-12-19", "bad", "2027-01-01", false},
		{"2026-12-19", "2026-12-01", "bad", false},
	}
	for _, tc := range tests {
		got := DateBetween(tc.date, tc.start, tc.end)
		if got != tc.want {
			t.Errorf("DateBetween(%q, %q, %q) = %v, want %v",
				tc.date, tc.start, tc.end, got, tc.want)
		}
	}
}

func TestDateInWindowComplement(t *testing.T) {
	// DateInWindow and DateNotInWindow are complements for valid windows.
	if !DateInWindow("2026-12-01", "2026-12-31") {
		t.Error("DateInWindow should include today at the start of the window")
	}
	if DateNotInWindow("2026-12-01", "2026-12-31") {
		t.Error("DateNotInWindow should be false inside the window")
	}
	if DateInWindow("2000-01-01", "2001-01-01") {
		t.Error("DateInWindow should be false outside the window")
	}
	if !DateNotInWindow("2000-01-01", "2001-01-01") {
		t.Error("DateNotInWindow should be true outside the window")
	}
}

func TestDateNotInWindowInvalid(t *testing.T) {
	// Invalid windows return false rather than treating invalid input as outside.
	if DateNotInWindow("bad", "2027-01-01") {
		t.Error("DateNotInWindow with invalid input should be false")
	}
	if DateNotInWindow("2026-12-01", "bad") {
		t.Error("DateNotInWindow with invalid input should be false")
	}
}

func TestDateOverlaps(t *testing.T) {
	tests := []struct {
		aStart, aEnd string
		bStart, bEnd string
		want         bool
	}{
		{"2026-01-01", "2026-02-01", "2026-01-15", "2026-03-01", true},
		{"2026-01-01", "2026-02-01", "2026-02-01", "2026-03-01", false},
		{"2026-01-01", "2026-02-01", "2026-03-01", "2026-04-01", false},
		{"2026-01-01", "2026-03-01", "2026-02-01", "2026-04-01", true},
		{"2026-02-01", "2026-01-01", "2026-01-15", "2026-03-01", false},
		{"bad", "2026-02-01", "2026-01-15", "2026-03-01", false},
	}
	for _, tc := range tests {
		got := DateOverlaps(tc.aStart, tc.aEnd, tc.bStart, tc.bEnd)
		if got != tc.want {
			t.Errorf("DateOverlaps(%q, %q, %q, %q) = %v, want %v",
				tc.aStart, tc.aEnd, tc.bStart, tc.bEnd, got, tc.want)
		}
	}
}

func TestDateWeekdayWeekend(t *testing.T) {
	// A known Monday and Saturday avoid dependence on the current date.
	if !DateWeekday("2026-12-21") {
		t.Error("DateWeekday(2026-12-21) should be true")
	}
	if DateWeekend("2026-12-21") {
		t.Error("DateWeekend(2026-12-21) should be false")
	}
	if DateWeekday("2026-12-19") {
		t.Error("DateWeekday(2026-12-19) should be false")
	}
	if !DateWeekend("2026-12-19") {
		t.Error("DateWeekend(2026-12-19) should be true")
	}
}

func TestDateDayOfWeek(t *testing.T) {
	if got := DateDayOfWeek("2026-12-21"); got != "Monday" {
		t.Errorf("DateDayOfWeek(2026-12-21) = %q, want Monday", got)
	}
	if got := DateDayOfWeek("bad"); got != "" {
		t.Errorf("DateDayOfWeek(invalid) = %q, want empty", got)
	}
}

func TestDateDayOfMonth(t *testing.T) {
	if got := DateDayOfMonth("2026-12-19"); got != 19 {
		t.Errorf("DateDayOfMonth(2026-12-19) = %d, want 19", got)
	}
	if got := DateDayOfMonth("bad"); got != 0 {
		t.Errorf("DateDayOfMonth(invalid) = %d, want 0", got)
	}
}

func TestDateQuarter(t *testing.T) {
	tests := []struct {
		date string
		want int
	}{
		{"2026-01-01", 1},
		{"2026-03-31", 1},
		{"2026-04-01", 2},
		{"2026-06-30", 2},
		{"2026-07-01", 3},
		{"2026-09-30", 3},
		{"2026-10-01", 4},
		{"2026-12-31", 4},
		{"bad", 0},
	}
	for _, tc := range tests {
		if got := DateQuarter(tc.date); got != tc.want {
			t.Errorf("DateQuarter(%q) = %d, want %d", tc.date, got, tc.want)
		}
	}
}
