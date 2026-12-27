package holidays

import (
	"errors"
	"testing"
	"time"
)

func mustDate(t *testing.T, y int, m time.Month, d int) Date {
	t.Helper()
	date, err := NewDate(y, m, d)
	if err != nil {
		t.Fatal(err)
	}
	return date
}

func mustParse(t *testing.T, s string) Date {
	t.Helper()
	d, err := ParseDate(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestLeapYears(t *testing.T) {
	for year, want := range map[int]bool{2024: true, 2000: true, 1900: false, 2026: false} {
		if got := IsLeapYear(year); got != want {
			t.Errorf("IsLeapYear(%d) = %v, want %v", year, got, want)
		}
	}
	for _, tc := range []struct {
		year  int
		month time.Month
		want  int
	}{{2024, 2, 29}, {2026, 2, 28}, {2026, 4, 30}, {2026, 13, 0}} {
		if got := DaysInMonth(tc.year, tc.month); got != tc.want {
			t.Errorf("DaysInMonth(%d, %d) = %d, want %d", tc.year, tc.month, got, tc.want)
		}
	}
}

func TestParseAndFormat(t *testing.T) {
	d := mustParse(t, "2026-11-26")
	if d != (Date{2026, time.November, 26}) {
		t.Errorf("ParseDate = %#v", d)
	}
	if d.String() != "2026-11-26" {
		t.Errorf("String = %q", d.String())
	}
	if got := mustParse(t, "2024-02-29").String(); got != "2024-02-29" {
		t.Errorf("leap day = %q", got)
	}
	if got := mustDate(t, 5, 1, 9).String(); got != "0005-01-09" {
		t.Errorf("padded year = %q", got)
	}
}

func TestRejectsInvalidDates(t *testing.T) {
	for _, tc := range []struct{ input, reason string }{
		{"2026-02-29", "day does not exist in that month"},
		{"2026-13-01", "month must be between 01 and 12"},
		{"2026-04-31", "day does not exist in that month"},
		{"2026-00-10", "month must be between 01 and 12"},
		{"2026-1-01", "expected YYYY-MM-DD"},
		{"20261201", "expected YYYY-MM-DD"},
		{"2026-12-3x", "expected YYYY-MM-DD"},
		{"0000-01-01", "year must be between 1 and 9999"},
		{"", "expected YYYY-MM-DD"},
	} {
		_, err := ParseDate(tc.input)
		var invalid *InvalidDateError
		if !errors.As(err, &invalid) {
			t.Errorf("ParseDate(%q) error = %v, want *InvalidDateError", tc.input, err)
			continue
		}
		if invalid.Input != tc.input || invalid.Reason != tc.reason {
			t.Errorf("ParseDate(%q) = %+v, want reason %q", tc.input, invalid, tc.reason)
		}
	}
	_, err := NewDate(2026, 2, 30)
	if err == nil || err.Error() != "invalid date `2026-02-30`: day does not exist in that month" {
		t.Errorf("NewDate(2026, 2, 30) error = %v", err)
	}
}

func TestDayNumbers(t *testing.T) {
	for _, tc := range []struct {
		d    Date
		want int
	}{
		{mustDate(t, 1970, 1, 1), 0},
		{mustDate(t, 2000, 3, 1), 11017},
		{mustDate(t, 1969, 12, 31), -1},
	} {
		if got := tc.d.Days(); got != tc.want {
			t.Errorf("%v.Days() = %d, want %d", tc.d, got, tc.want)
		}
	}
	check := func(got Date, want string) {
		t.Helper()
		if got.String() != want {
			t.Errorf("got %v, want %s", got, want)
		}
	}
	check(FromDays(20449), "2025-12-27")
	d := mustDate(t, 2024, 2, 28)
	check(d.AddDays(1), "2024-02-29")
	check(d.AddDays(2), "2024-03-01")
	check(mustDate(t, 2026, 3, 1).AddDays(-1), "2026-02-28")
	check(mustDate(t, 1, 1, 1).AddDays(0), "0001-01-01")
	check(FromDays(mustDate(t, 9999, 12, 31).Days()), "9999-12-31")
}

func TestWeekdays(t *testing.T) {
	for _, tc := range []struct {
		d    Date
		want time.Weekday
	}{
		{mustDate(t, 1970, 1, 1), time.Thursday},
		{mustDate(t, 2026, 11, 26), time.Thursday},
		{mustDate(t, 2027, 7, 4), time.Sunday},
		{mustDate(t, 2026, 12, 27), time.Sunday},
		{mustDate(t, 1969, 12, 28), time.Sunday},
	} {
		if got := tc.d.Weekday(); got != tc.want {
			t.Errorf("%v.Weekday() = %v, want %v", tc.d, got, tc.want)
		}
	}
}

// TestAgainstTimePackage checks the day arithmetic against the standard
// library over the whole range of valid years.
func TestAgainstTimePackage(t *testing.T) {
	for _, year := range []int{1, 4, 99, 100, 399, 400, 1582, 1899, 1900, 1969, 1970, 2000, 2024, 2099, 2100, 9999} {
		for day := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC); day.Year() == year; day = day.AddDate(0, 0, 1) {
			want := Date{day.Year(), day.Month(), day.Day()}
			n := int(day.Unix() / 86400) // exact: midnight UTC
			if got := want.Days(); got != n {
				t.Fatalf("%v.Days() = %d, want %d", want, got, n)
			}
			if got := FromDays(n); got != want {
				t.Fatalf("FromDays(%d) = %v, want %v", n, got, want)
			}
			if got := want.Weekday(); got != day.Weekday() {
				t.Fatalf("%v.Weekday() = %v, want %v", want, got, day.Weekday())
			}
		}
	}
}
