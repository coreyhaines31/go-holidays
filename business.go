package holidays

// IsWeekend reports whether d falls on the weekend of c.
func IsWeekend(c Country, d Date) bool {
	return c.IsWeekend(d.Weekday())
}

// IsBusinessDay reports whether d is a business day in c: not a weekend day
// and not a public holiday or observed day off. A weekend day is never a
// business day, so only a weekday outside the supported years fails.
func IsBusinessDay(c Country, d Date) (bool, error) {
	if IsWeekend(c, d) {
		return false, nil
	}
	holiday, err := IsHoliday(c, d)
	return !holiday && err == nil, err
}

// holidayDays returns the day numbers (see Date.Days) of every holiday of c in year.
func holidayDays(c Country, year int) (map[int]bool, error) {
	list, err := InYear(c, year)
	if err != nil {
		return nil, err
	}
	days := make(map[int]bool, len(list))
	for _, h := range list {
		days[h.Date.Days()] = true
	}
	return days, nil
}

// maxOffset is the most business days any offset inside the supported years
// can need.
const maxOffset = 40_000

// AddBusinessDays returns the date n business days after start in c, skipping
// weekends and public holidays; a negative n counts backward. n = 0 returns
// start unchanged, even when it is not a business day. It fails with an
// *UnsupportedYearError when start or the walk leaves the supported years.
func AddBusinessDays(c Country, start Date, n int) (Date, error) {
	if err := CheckYear(start.Year); err != nil {
		return Date{}, err
	}
	if n > maxOffset {
		return Date{}, &UnsupportedYearError{Year: LastYear + 1}
	}
	if n < -maxOffset {
		return Date{}, &UnsupportedYearError{Year: FirstYear - 1}
	}
	step, left := 1, n
	if n < 0 {
		step, left = -1, -n
	}
	d, year := start, start.Year
	days, err := holidayDays(c, year)
	if err != nil {
		return Date{}, err
	}
	for left > 0 {
		d = d.AddDays(step)
		if d.Year != year {
			year = d.Year
			if days, err = holidayDays(c, year); err != nil {
				return Date{}, err
			}
		}
		if !c.IsWeekend(d.Weekday()) && !days[d.Days()] {
			left--
		}
	}
	return d, nil
}

// BusinessDaysBetween returns the number of business days in c from start up
// to but not including end. It is negative when end is before start, so that
// BusinessDaysBetween(c, a, b) == -BusinessDaysBetween(c, b, a).
func BusinessDaysBetween(c Country, start, end Date) (int, error) {
	if err := CheckYear(start.Year); err != nil {
		return 0, err
	}
	if err := CheckYear(end.Year); err != nil {
		return 0, err
	}
	if end.Days() < start.Days() {
		n, err := BusinessDaysBetween(c, end, start)
		return -n, err
	}
	count, year := 0, start.Year
	days, err := holidayDays(c, year)
	if err != nil {
		return 0, err
	}
	for d := start; d.Days() < end.Days(); d = d.AddDays(1) {
		if d.Year != year {
			year = d.Year
			if days, err = holidayDays(c, year); err != nil {
				return 0, err
			}
		}
		if !c.IsWeekend(d.Weekday()) && !days[d.Days()] {
			count++
		}
	}
	return count, nil
}
