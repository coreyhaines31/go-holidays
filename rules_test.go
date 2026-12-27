package holidays

import (
	"testing"
	"time"
)

func TestEasterSunday(t *testing.T) {
	for year, want := range map[int]string{
		2026: "2026-04-05",
		2025: "2025-04-20",
		2024: "2024-03-31",
		2019: "2019-04-21",
		2000: "2000-04-23",
		2038: "2038-04-25",
		2008: "2008-03-23",
		1818: "1818-03-22",
	} {
		if got := EasterSunday(year).String(); got != want {
			t.Errorf("EasterSunday(%d) = %s, want %s", year, got, want)
		}
	}
}

func TestNthAndLastWeekdays(t *testing.T) {
	for _, tc := range []struct {
		got  Date
		want string
	}{
		{NthWeekday(2026, time.November, time.Thursday, 4), "2026-11-26"},
		{NthWeekday(2026, time.January, time.Monday, 3), "2026-01-19"},
		{NthWeekday(2026, time.September, time.Monday, 1), "2026-09-07"},
		{NthWeekday(2026, time.August, time.Saturday, 1), "2026-08-01"},
		{LastWeekday(2026, time.May, time.Monday), "2026-05-25"},
		{LastWeekday(2027, time.May, time.Monday), "2027-05-31"},
		{LastWeekday(2026, time.February, time.Saturday), "2026-02-28"},
		{WeekdayBefore(2026, time.May, 25, time.Monday), "2026-05-18"},
		{WeekdayBefore(2027, time.May, 25, time.Monday), "2027-05-24"},
	} {
		if tc.got.String() != tc.want {
			t.Errorf("got %v, want %s", tc.got, tc.want)
		}
	}
}

func TestJapaneseEquinoxes(t *testing.T) {
	for _, tc := range []struct {
		got  Date
		want string
	}{
		{JapanVernalEquinox(2026), "2026-03-20"},
		{JapanAutumnalEquinox(2026), "2026-09-23"},
		{JapanVernalEquinox(2024), "2024-03-20"},
		{JapanAutumnalEquinox(2024), "2024-09-22"},
		{JapanVernalEquinox(2023), "2023-03-21"},
		{JapanAutumnalEquinox(2012), "2012-09-22"},
	} {
		if tc.got.String() != tc.want {
			t.Errorf("got %v, want %s", tc.got, tc.want)
		}
	}
}
