package holidays

import "time"

// EasterSunday returns Easter Sunday in the Gregorian calendar (the anonymous
// Gregorian computus, also known as the Meeus/Jones/Butcher algorithm).
func EasterSunday(year int) Date {
	a := year % 19
	b := year / 100
	c := year % 100
	d := b / 4
	e := b % 4
	f := (b + 8) / 25
	g := (b - f + 1) / 3
	h := (19*a + b - d - g + 15) % 30
	i := c / 4
	k := c % 4
	l := (32 + 2*e + 2*i - h - k) % 7
	m := (a + 11*h + 22*l) / 451
	n := h + l - 7*m + 114
	return Date{Year: year, Month: time.Month(n / 31), Day: n%31 + 1}
}

// NthWeekday returns the nth (1-based) weekday of month, such as the 4th
// Thursday of November.
func NthWeekday(year int, month time.Month, weekday time.Weekday, n int) Date {
	first := Date{Year: year, Month: month, Day: 1}
	offset := (int(weekday) - int(first.Weekday()) + 7) % 7
	return Date{Year: year, Month: month, Day: 1 + offset + (n-1)*7}
}

// LastWeekday returns the last weekday of month, such as the last Monday of May.
func LastWeekday(year int, month time.Month, weekday time.Weekday) Date {
	last := Date{Year: year, Month: month, Day: DaysInMonth(year, month)}
	back := (int(last.Weekday()) - int(weekday) + 7) % 7
	return last.AddDays(-back)
}

// WeekdayBefore returns the last weekday strictly before year-month-day, such
// as the Monday before May 25 (Victoria Day in Canada).
func WeekdayBefore(year int, month time.Month, day int, weekday time.Weekday) Date {
	prev := Date{Year: year, Month: month, Day: day}.AddDays(-1)
	back := (int(prev.Weekday()) - int(weekday) + 7) % 7
	return prev.AddDays(-back)
}

// JapanVernalEquinox returns the March day of the vernal equinox in Japan
// Standard Time, from the formula the National Astronomical Observatory of
// Japan publishes for 1980 to 2099:
// floor(20.8431 + 0.242194 * (y - 1980) - floor((y - 1980) / 4)).
func JapanVernalEquinox(year int) Date {
	return Date{Year: year, Month: time.March, Day: equinoxDay(year, 20_843_100)}
}

// JapanAutumnalEquinox returns the September day of the autumnal equinox in
// Japan Standard Time:
// floor(23.2488 + 0.242194 * (y - 1980) - floor((y - 1980) / 4)).
func JapanAutumnalEquinox(year int) Date {
	return Date{Year: year, Month: time.September, Day: equinoxDay(year, 23_248_800)}
}

// equinoxDay evaluates the equinox formula in millionths, so it needs no
// floating point.
func equinoxDay(year, baseMillionths int) int {
	n := year - 1980
	return (baseMillionths+242_194*n)/1_000_000 - n/4
}
