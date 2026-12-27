package holidays

import (
	"errors"
	"math"
	"testing"
)

func addISO(t *testing.T, c Country, date string, n int) string {
	t.Helper()
	d, err := AddBusinessDays(c, mustParse(t, date), n)
	if err != nil {
		t.Fatalf("AddBusinessDays(%v, %s, %d): %v", c, date, n, err)
	}
	return d.String()
}

func between(t *testing.T, c Country, a, b string) int {
	t.Helper()
	n, err := BusinessDaysBetween(c, mustParse(t, a), mustParse(t, b))
	if err != nil {
		t.Fatalf("BusinessDaysBetween(%v, %s, %s): %v", c, a, b, err)
	}
	return n
}

func TestBusinessDaysSkipWeekendsAndHolidays(t *testing.T) {
	for _, tc := range []struct {
		c    Country
		date string
		want bool
	}{
		{US, "2026-11-26", false},
		{US, "2026-11-27", true},
		{US, "2026-11-28", false},
		{US, "2027-07-05", false},
		{GB, "2026-11-26", true},
		{GB, "2026-04-06", false},
		{JP, "2026-09-22", false},
	} {
		got, err := IsBusinessDay(tc.c, mustParse(t, tc.date))
		if err != nil || got != tc.want {
			t.Errorf("IsBusinessDay(%v, %s) = %v, %v; want %v", tc.c, tc.date, got, err, tc.want)
		}
	}
	if !IsWeekend(FR, mustParse(t, "2026-12-27")) {
		t.Error("2026-12-27 is not a weekend day in FR")
	}
	if _, err := IsBusinessDay(US, mustParse(t, "1999-12-31")); err == nil {
		t.Error("IsBusinessDay accepted a weekday in 1999")
	}
}

func TestAddBusinessDays(t *testing.T) {
	for _, tc := range []struct {
		c    Country
		date string
		n    int
		want string
	}{
		{US, "2026-12-24", 3, "2026-12-30"},
		{US, "2026-12-31", 1, "2027-01-04"},
		{GB, "2026-04-02", 1, "2026-04-07"},
		{GB, "2026-12-24", 1, "2026-12-29"},
		{JP, "2026-04-30", 1, "2026-05-01"},
		{JP, "2026-05-01", 1, "2026-05-07"},
		{DE, "2026-05-13", 1, "2026-05-15"},
		// Starting on a weekend: the first business day after it counts as one.
		{US, "2026-12-26", 1, "2026-12-28"},
		{US, "2026-12-26", 0, "2026-12-26"},
		// Negative offsets go backward.
		{US, "2026-11-30", -2, "2026-11-25"},
		{US, "2027-01-04", -1, "2026-12-31"},
		{GB, "2026-04-07", -1, "2026-04-02"},
		{US, "2026-12-30", -3, "2026-12-24"},
		// Leap days count as business days.
		{US, "2028-02-28", 1, "2028-02-29"},
		{US, "2028-02-29", 1, "2028-03-01"},
		{FR, "2024-02-28", 2, "2024-03-01"},
	} {
		if got := addISO(t, tc.c, tc.date, tc.n); got != tc.want {
			t.Errorf("AddBusinessDays(%v, %s, %d) = %s, want %s", tc.c, tc.date, tc.n, got, tc.want)
		}
	}
}

func TestBusinessDaysBetween(t *testing.T) {
	for _, tc := range []struct {
		c    Country
		a, b string
		want int
	}{
		{US, "2026-12-21", "2027-01-04", 8},
		{US, "2027-01-04", "2026-12-21", -8},
		{US, "2026-11-26", "2026-11-26", 0},
		{US, "2026-11-27", "2026-11-30", 1},
		{US, "2026-01-01", "2027-01-01", 250},
		{US, "2028-02-01", "2028-03-01", 20},
		{US, "2026-02-01", "2026-03-01", 19},
		{DE, "2026-05-01", "2026-06-01", 18},
	} {
		if got := between(t, tc.c, tc.a, tc.b); got != tc.want {
			t.Errorf("BusinessDaysBetween(%v, %s, %s) = %d, want %d", tc.c, tc.a, tc.b, got, tc.want)
		}
	}
	start := mustParse(t, "2026-03-02")
	end, err := AddBusinessDays(JP, start, 45)
	if err != nil {
		t.Fatal(err)
	}
	if n, err := BusinessDaysBetween(JP, start, end); err != nil || n != 45 {
		t.Errorf("round trip = %d, %v; want 45", n, err)
	}
}

func TestOffsetsOutsideSupportedYearsFail(t *testing.T) {
	for _, tc := range []struct {
		date string
		n    int
	}{
		{"2099-12-30", 5},
		{"2000-01-04", -5},
		{"2026-01-01", 1_000_000},
		{"2026-01-01", math.MinInt},
		{"2026-01-01", math.MaxInt},
		{"1999-12-31", 0},
	} {
		_, err := AddBusinessDays(US, mustParse(t, tc.date), tc.n)
		var unsupported *UnsupportedYearError
		if !errors.As(err, &unsupported) {
			t.Errorf("AddBusinessDays(US, %s, %d) error = %v, want *UnsupportedYearError", tc.date, tc.n, err)
		}
	}
	if _, err := BusinessDaysBetween(US, mustParse(t, "1999-12-01"), mustParse(t, "2026-01-01")); err == nil {
		t.Error("BusinessDaysBetween accepted 1999")
	}
	if _, err := BusinessDaysBetween(US, mustParse(t, "2026-01-01"), mustParse(t, "2100-01-01")); err == nil {
		t.Error("BusinessDaysBetween accepted 2100")
	}
}
