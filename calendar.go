package holidays

import (
	"cmp"
	"fmt"
	"slices"
	"time"
)

// Holiday is one public holiday on one date.
type Holiday struct {
	Date Date
	// Name is the English name, such as "Thanksgiving Day".
	Name string
	// LocalName is the name in the country's language (the English name for
	// US, GB and AU).
	LocalName string
	// Observed is true for a day off that replaces a holiday falling on a
	// weekend, or for a Japanese citizens' holiday between two holidays.
	Observed bool
}

// The range of years the rules cover. The Japanese equinox formula ends in 2099.
const (
	FirstYear = 2000
	LastYear  = 2099
)

// UnsupportedYearError reports a year outside FirstYear to LastYear.
type UnsupportedYearError struct {
	Year int
}

func (e *UnsupportedYearError) Error() string {
	return fmt.Sprintf("year %d is outside the supported range %d to %d", e.Year, FirstYear, LastYear)
}

// CheckYear returns an *UnsupportedYearError unless year is between FirstYear
// and LastYear.
func CheckYear(year int) error {
	if year < FirstYear || year > LastYear {
		return &UnsupportedYearError{Year: year}
	}
	return nil
}

// rule is a holiday as a rule defines it, before weekend observance.
type rule struct {
	date      Date
	name      string
	localName string
	moves     bool // whether the country's observed rule may move it off a weekend
}

type ruleSet []rule

func (rs *ruleSet) add(date Date, name, localName string, moves bool) {
	*rs = append(*rs, rule{date, name, localName, moves})
}

func on(year int, month time.Month, day int) Date {
	return Date{Year: year, Month: month, Day: day}
}

func usRules(y int, rs *ruleSet) {
	add := func(d Date, name string) { rs.add(d, name, name, true) }
	add(on(y, 1, 1), "New Year's Day")
	add(NthWeekday(y, 1, time.Monday, 3), "Birthday of Martin Luther King, Jr.")
	add(NthWeekday(y, 2, time.Monday, 3), "Washington's Birthday")
	add(LastWeekday(y, 5, time.Monday), "Memorial Day")
	if y >= 2021 {
		add(on(y, 6, 19), "Juneteenth National Independence Day")
	}
	add(on(y, 7, 4), "Independence Day")
	add(NthWeekday(y, 9, time.Monday, 1), "Labor Day")
	add(NthWeekday(y, 10, time.Monday, 2), "Columbus Day")
	add(on(y, 11, 11), "Veterans Day")
	add(NthWeekday(y, 11, time.Thursday, 4), "Thanksgiving Day")
	add(on(y, 12, 25), "Christmas Day")
}

func gbRules(y int, rs *ruleSet) {
	add := func(d Date, name string, moves bool) { rs.add(d, name, name, moves) }
	easter := EasterSunday(y)
	add(on(y, 1, 1), "New Year's Day", true)
	add(easter.AddDays(-2), "Good Friday", false)
	add(easter.AddDays(1), "Easter Monday", false)
	if y == 2020 {
		add(on(y, 5, 8), "Early May bank holiday (VE day)", false)
	} else {
		add(NthWeekday(y, 5, time.Monday, 1), "Early May bank holiday", false)
	}
	spring := LastWeekday(y, 5, time.Monday)
	switch y {
	case 2002, 2012:
		spring = on(y, 6, 4)
	case 2022:
		spring = on(y, 6, 2)
	}
	add(spring, "Spring bank holiday", false)
	add(LastWeekday(y, 8, time.Monday), "Summer bank holiday", false)
	add(on(y, 12, 25), "Christmas Day", true)
	add(on(y, 12, 26), "Boxing Day", true)
	switch y {
	case 2002:
		add(on(y, 6, 3), "Golden Jubilee of Queen Elizabeth II", false)
	case 2011:
		add(on(y, 4, 29), "Wedding of Prince William and Catherine Middleton", false)
	case 2012:
		add(on(y, 6, 5), "Diamond Jubilee of Queen Elizabeth II", false)
	case 2022:
		add(on(y, 6, 3), "Platinum Jubilee of Queen Elizabeth II", false)
		add(on(y, 9, 19), "State Funeral of Queen Elizabeth II", false)
	case 2023:
		add(on(y, 5, 8), "Coronation of King Charles III", false)
	}
}

func caRules(y int, rs *ruleSet) {
	rs.add(on(y, 1, 1), "New Year's Day", "Jour de l'An", true)
	rs.add(EasterSunday(y).AddDays(-2), "Good Friday", "Vendredi saint", false)
	rs.add(WeekdayBefore(y, 5, 25, time.Monday), "Victoria Day", "Fête de la Reine", false)
	rs.add(on(y, 7, 1), "Canada Day", "Fête du Canada", true)
	rs.add(NthWeekday(y, 9, time.Monday, 1), "Labour Day", "Fête du Travail", false)
	if y >= 2021 {
		rs.add(on(y, 9, 30), "National Day for Truth and Reconciliation", "Journée nationale de la vérité et de la réconciliation", true)
	}
	rs.add(NthWeekday(y, 10, time.Monday, 2), "Thanksgiving", "Action de grâce", false)
	rs.add(on(y, 11, 11), "Remembrance Day", "Jour du Souvenir", true)
	rs.add(on(y, 12, 25), "Christmas Day", "Noël", true)
	rs.add(on(y, 12, 26), "Boxing Day", "Lendemain de Noël", true)
}

func deRules(y int, rs *ruleSet) {
	easter := EasterSunday(y)
	rs.add(on(y, 1, 1), "New Year's Day", "Neujahr", false)
	rs.add(easter.AddDays(-2), "Good Friday", "Karfreitag", false)
	rs.add(easter.AddDays(1), "Easter Monday", "Ostermontag", false)
	rs.add(on(y, 5, 1), "Labour Day", "Tag der Arbeit", false)
	rs.add(easter.AddDays(39), "Ascension Day", "Christi Himmelfahrt", false)
	rs.add(easter.AddDays(50), "Whit Monday", "Pfingstmontag", false)
	rs.add(on(y, 10, 3), "German Unity Day", "Tag der Deutschen Einheit", false)
	if y == 2017 {
		rs.add(on(y, 10, 31), "Reformation Day (500th anniversary)", "Reformationstag", false)
	}
	rs.add(on(y, 12, 25), "Christmas Day", "1. Weihnachtsfeiertag", false)
	rs.add(on(y, 12, 26), "Second Day of Christmas", "2. Weihnachtsfeiertag", false)
}

func auRules(y int, rs *ruleSet) {
	add := func(d Date, name string, moves bool) { rs.add(d, name, name, moves) }
	easter := EasterSunday(y)
	add(on(y, 1, 1), "New Year's Day", true)
	add(on(y, 1, 26), "Australia Day", true)
	add(easter.AddDays(-2), "Good Friday", false)
	add(easter.AddDays(1), "Easter Monday", false)
	add(on(y, 4, 25), "Anzac Day", false)
	if y == 2022 {
		add(on(y, 9, 22), "National Day of Mourning for Queen Elizabeth II", false)
	}
	add(on(y, 12, 25), "Christmas Day", true)
	add(on(y, 12, 26), "Boxing Day", true)
}

func frRules(y int, rs *ruleSet) {
	easter := EasterSunday(y)
	rs.add(on(y, 1, 1), "New Year's Day", "Jour de l'an", false)
	rs.add(easter.AddDays(1), "Easter Monday", "Lundi de Pâques", false)
	rs.add(on(y, 5, 1), "Labour Day", "Fête du Travail", false)
	rs.add(on(y, 5, 8), "Victory in Europe Day", "Victoire 1945", false)
	rs.add(easter.AddDays(39), "Ascension Day", "Ascension", false)
	rs.add(easter.AddDays(50), "Whit Monday", "Lundi de Pentecôte", false)
	rs.add(on(y, 7, 14), "Bastille Day", "Fête nationale", false)
	rs.add(on(y, 8, 15), "Assumption Day", "Assomption", false)
	rs.add(on(y, 11, 1), "All Saints' Day", "Toussaint", false)
	rs.add(on(y, 11, 11), "Armistice Day", "Armistice 1918", false)
	rs.add(on(y, 12, 25), "Christmas Day", "Noël", false)
}

func jpRules(y int, rs *ruleSet) {
	add := func(d Date, name, local string) { rs.add(d, name, local, true) }
	add(on(y, 1, 1), "New Year's Day", "元日")
	add(NthWeekday(y, 1, time.Monday, 2), "Coming of Age Day", "成人の日")
	add(on(y, 2, 11), "National Foundation Day", "建国記念の日")
	if y >= 2020 {
		add(on(y, 2, 23), "The Emperor's Birthday", "天皇誕生日")
	}
	add(JapanVernalEquinox(y), "Vernal Equinox Day", "春分の日")
	if y >= 2007 {
		add(on(y, 4, 29), "Showa Day", "昭和の日")
	} else {
		add(on(y, 4, 29), "Greenery Day", "みどりの日")
	}
	if y == 2019 {
		add(on(y, 5, 1), "Enthronement Day", "天皇の即位の日")
	}
	add(on(y, 5, 3), "Constitution Memorial Day", "憲法記念日")
	if y >= 2007 {
		add(on(y, 5, 4), "Greenery Day", "みどりの日")
	}
	add(on(y, 5, 5), "Children's Day", "こどもの日")
	var marine Date
	switch {
	case y == 2020:
		marine = on(y, 7, 23)
	case y == 2021:
		marine = on(y, 7, 22)
	case y <= 2002:
		marine = on(y, 7, 20)
	default:
		marine = NthWeekday(y, 7, time.Monday, 3)
	}
	add(marine, "Marine Day", "海の日")
	if y >= 2016 {
		mountain := on(y, 8, 11)
		switch y {
		case 2020:
			mountain = on(y, 8, 10)
		case 2021:
			mountain = on(y, 8, 8)
		}
		add(mountain, "Mountain Day", "山の日")
	}
	aged := NthWeekday(y, 9, time.Monday, 3)
	if y <= 2002 {
		aged = on(y, 9, 15)
	}
	add(aged, "Respect for the Aged Day", "敬老の日")
	add(JapanAutumnalEquinox(y), "Autumnal Equinox Day", "秋分の日")
	if y <= 2019 {
		add(NthWeekday(y, 10, time.Monday, 2), "Health and Sports Day", "体育の日")
	} else {
		sports := NthWeekday(y, 10, time.Monday, 2)
		switch y {
		case 2020:
			sports = on(y, 7, 24)
		case 2021:
			sports = on(y, 7, 23)
		}
		add(sports, "Sports Day", "スポーツの日")
	}
	if y == 2019 {
		add(on(y, 10, 22), "Enthronement Ceremony Day", "即位礼正殿の儀の行われる日")
	}
	add(on(y, 11, 3), "Culture Day", "文化の日")
	add(on(y, 11, 23), "Labour Thanksgiving Day", "勤労感謝の日")
	if y <= 2018 {
		add(on(y, 12, 23), "The Emperor's Birthday", "天皇誕生日")
	}
}

var countryRules = [...]func(int, *ruleSet){
	US: usRules, GB: gbRules, CA: caRules, DE: deRules, AU: auRules, FR: frRules, JP: jpRules,
}

// rulesFor returns the rules of c for year y in date order; rules on the same
// date keep the order they were added in.
func rulesFor(c Country, y int) []rule {
	var rs ruleSet
	countryRules[c](y, &rs)
	slices.SortStableFunc(rs, func(a, b rule) int { return cmp.Compare(a.date.Days(), b.date.Days()) })
	return rs
}

// ruleYear returns the holidays one year's rules produce, with observed days
// added. An observed day can fall in a neighbouring year (US New Year's Day on
// a Saturday is observed on December 31).
func ruleYear(c Country, y int) []Holiday {
	rules := rulesFor(c, y)
	taken := make(map[int]bool, len(rules)*2)
	out := make([]Holiday, 0, len(rules)+4)
	for _, r := range rules {
		taken[r.date.Days()] = true
		out = append(out, Holiday{Date: r.date, Name: r.name, LocalName: r.localName})
	}
	info := c.info()
	moved := func(d Date, r rule) Holiday {
		return Holiday{Date: d, Name: r.name + info.suffix, LocalName: r.localName + info.localSuffix, Observed: true}
	}
	switch info.observed {
	case ObservedNearestWeekday:
		for _, r := range rules {
			switch r.date.Weekday() {
			case time.Saturday:
				if r.moves {
					out = append(out, moved(r.date.AddDays(-1), r))
				}
			case time.Sunday:
				if r.moves {
					out = append(out, moved(r.date.AddDays(1), r))
				}
			}
		}
	case ObservedNextFreeWeekday:
		for _, r := range rules {
			if !r.moves || !c.IsWeekend(r.date.Weekday()) {
				continue
			}
			d := r.date.AddDays(1)
			for c.IsWeekend(d.Weekday()) || taken[d.Days()] {
				d = d.AddDays(1)
			}
			taken[d.Days()] = true
			out = append(out, moved(d, r))
		}
	case ObservedJapan:
		actual := make(map[int]bool, len(taken))
		for k := range taken {
			actual[k] = true
		}
		for _, r := range rules {
			if r.date.Weekday() != time.Sunday {
				continue
			}
			d := r.date.AddDays(1)
			for taken[d.Days()] {
				d = d.AddDays(1)
			}
			taken[d.Days()] = true
			out = append(out, Holiday{Date: d, Name: "Substitute Holiday (" + r.name + ")", LocalName: "振替休日", Observed: true})
		}
		for _, r := range rules {
			mid := r.date.AddDays(1)
			if actual[mid.AddDays(1).Days()] && !taken[mid.Days()] && mid.Weekday() != time.Sunday {
				taken[mid.Days()] = true
				out = append(out, Holiday{Date: mid, Name: "Citizens' Holiday", LocalName: "国民の休日", Observed: true})
			}
		}
	}
	return out
}

// InYear returns every public holiday of c dated in year, in date order,
// including observed days that the weekend rules add. On a date with both a
// holiday and an observed day, the holiday comes first. It fails with an
// *UnsupportedYearError outside FirstYear to LastYear.
func InYear(c Country, year int) ([]Holiday, error) {
	if err := CheckYear(year); err != nil {
		return nil, err
	}
	var out []Holiday
	for y := year - 1; y <= year+1; y++ {
		for _, h := range ruleYear(c, y) {
			if h.Date.Year == year {
				out = append(out, h)
			}
		}
	}
	slices.SortStableFunc(out, func(a, b Holiday) int {
		if n := cmp.Compare(a.Date.Days(), b.Date.Days()); n != 0 {
			return n
		}
		return cmp.Compare(boolInt(a.Observed), boolInt(b.Observed))
	})
	return out, nil
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// OnDate returns the holidays of c on d: none on an ordinary day, usually one
// on a holiday.
func OnDate(c Country, d Date) ([]Holiday, error) {
	all, err := InYear(c, d.Year)
	if err != nil {
		return nil, err
	}
	var out []Holiday
	for _, h := range all {
		if h.Date == d {
			out = append(out, h)
		}
	}
	return out, nil
}

// IsHoliday reports whether d is a public holiday, or an observed day off for
// one, in c.
func IsHoliday(c Country, d Date) (bool, error) {
	found, err := OnDate(c, d)
	return len(found) > 0, err
}
