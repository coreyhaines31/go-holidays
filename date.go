package holidays

import (
	"fmt"
	"strings"
	"time"
)

// Date is a calendar date in the proleptic Gregorian calendar. Build one with
// NewDate or ParseDate so that it is always valid.
type Date struct {
	Year  int
	Month time.Month
	Day   int
}

// The range of years a Date may have.
const (
	MinYear = 1
	MaxYear = 9999
)

// InvalidDateError reports input that is not a valid YYYY-MM-DD date.
type InvalidDateError struct {
	Input  string
	Reason string
}

func (e *InvalidDateError) Error() string {
	return fmt.Sprintf("invalid date `%s`: %s", e.Input, e.Reason)
}

// IsLeapYear reports whether year is a Gregorian leap year.
func IsLeapYear(year int) bool {
	return (year%4 == 0 && year%100 != 0) || year%400 == 0
}

// DaysInMonth returns the number of days in month of year, or 0 for a month
// outside January to December.
func DaysInMonth(year int, month time.Month) int {
	switch month {
	case time.January, time.March, time.May, time.July, time.August, time.October, time.December:
		return 31
	case time.April, time.June, time.September, time.November:
		return 30
	case time.February:
		if IsLeapYear(year) {
			return 29
		}
		return 28
	}
	return 0
}

// NewDate returns a validated date. It fails with an *InvalidDateError when
// the month or day does not exist or the year is outside 1 to 9999.
func NewDate(year int, month time.Month, day int) (Date, error) {
	input := formatYMD(year, int(month), day)
	switch {
	case year < MinYear || year > MaxYear:
		return Date{}, &InvalidDateError{Input: input, Reason: "year must be between 1 and 9999"}
	case month < time.January || month > time.December:
		return Date{}, &InvalidDateError{Input: input, Reason: "month must be between 01 and 12"}
	case day < 1 || day > DaysInMonth(year, month):
		return Date{}, &InvalidDateError{Input: input, Reason: "day does not exist in that month"}
	}
	return Date{Year: year, Month: month, Day: day}, nil
}

// ParseDate parses an ISO 8601 calendar date written exactly as YYYY-MM-DD.
func ParseDate(text string) (Date, error) {
	year, month, day := -1, -1, -1
	if len(text) == 10 && text[4] == '-' && text[7] == '-' {
		year, month, day = digits(text[0:4]), digits(text[5:7]), digits(text[8:10])
	}
	if year < 0 || month < 0 || day < 0 {
		return Date{}, &InvalidDateError{Input: text, Reason: "expected YYYY-MM-DD"}
	}
	d, err := NewDate(year, time.Month(month), day)
	if err != nil {
		err.(*InvalidDateError).Input = text
	}
	return d, err
}

// digits returns the decimal value of s, or -1 when any byte is not an ASCII digit.
func digits(s string) int {
	n := 0
	for i := 0; i < len(s); i++ {
		b := s[i]
		if b < '0' || b > '9' {
			return -1
		}
		n = n*10 + int(b-'0')
	}
	return n
}

func formatYMD(year, month, day int) string {
	var b strings.Builder
	pad := func(n, width int) {
		if n < 0 {
			b.WriteByte('-')
			n = -n
		}
		fmt.Fprintf(&b, "%0*d", width, n)
	}
	pad(year, 4)
	b.WriteByte('-')
	pad(month, 2)
	b.WriteByte('-')
	pad(day, 2)
	return b.String()
}

// String returns the date as ISO 8601 text, YYYY-MM-DD.
func (d Date) String() string {
	return formatYMD(d.Year, int(d.Month), d.Day)
}

// Days returns the number of days since 1970-01-01 (negative before it).
func (d Date) Days() int {
	y := d.Year
	if d.Month <= time.February {
		y--
	}
	era := y / 400
	yoe := y - era*400
	mp := (int(d.Month) + 9) % 12
	doy := (153*mp+2)/5 + d.Day - 1
	doe := yoe*365 + yoe/4 - yoe/100 + doy
	return era*146097 + doe - 719468
}

// FromDays returns the date days days after 1970-01-01. It is valid for dates
// in the years 1 to 9999.
func FromDays(days int) Date {
	z := days + 719468
	if z < 0 {
		z -= 146096
	}
	era := z / 146097
	doe := days + 719468 - era*146097
	yoe := (doe - doe/1460 + doe/36524 - doe/146096) / 365
	doy := doe - (365*yoe + yoe/4 - yoe/100)
	mp := (5*doy + 2) / 153
	day := doy - (153*mp+2)/5 + 1
	month := mp + 3
	if mp >= 10 {
		month = mp - 9
	}
	year := yoe + era*400
	if month <= 2 {
		year++
	}
	return Date{Year: year, Month: time.Month(month), Day: day}
}

// AddDays returns the date n days later (earlier when n is negative).
func (d Date) AddDays(n int) Date {
	return FromDays(d.Days() + n)
}

// Weekday returns the day of the week.
func (d Date) Weekday() time.Weekday {
	// 1970-01-01 was a Thursday.
	return time.Weekday(((d.Days() % 7) + 7 + int(time.Thursday)) % 7)
}
