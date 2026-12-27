package holidays

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"testing"
)

// listing returns the holidays of c in year as "YYYY-MM-DD name" lines.
func listing(t *testing.T, c Country, year int) []string {
	t.Helper()
	list, err := InYear(c, year)
	if err != nil {
		t.Fatal(err)
	}
	out := make([]string, len(list))
	for i, h := range list {
		out[i] = h.Date.String() + " " + h.Name
	}
	return out
}

// nameOn returns the first holiday name on date in c, or "" on an ordinary day.
func nameOn(t *testing.T, c Country, date string) string {
	t.Helper()
	found, err := OnDate(c, mustParse(t, date))
	if err != nil {
		t.Fatal(err)
	}
	if len(found) == 0 {
		return ""
	}
	return found[0].Name
}

func count(t *testing.T, c Country, year int) int {
	t.Helper()
	return len(listing(t, c, year))
}

func expectNames(t *testing.T, c Country, want map[string]string) {
	t.Helper()
	for date, name := range want {
		if got := nameOn(t, c, date); got != name {
			t.Errorf("%v on %s = %q, want %q", c, date, got, name)
		}
	}
}

func expectListing(t *testing.T, c Country, year int, want []string) {
	t.Helper()
	if got := listing(t, c, year); !slices.Equal(got, want) {
		t.Errorf("%v %d:\ngot  %q\nwant %q", c, year, got, want)
	}
}

func TestCountryCodes(t *testing.T) {
	for code, want := range map[string]Country{"US": US, "jp": JP, " gb ": GB} {
		if got, err := ParseCountry(code); err != nil || got != want {
			t.Errorf("ParseCountry(%q) = %v, %v; want %v", code, got, err, want)
		}
	}
	for _, code := range []string{"XX", "UK", "USA", ""} {
		_, err := ParseCountry(code)
		var unsupported *UnsupportedCountryError
		if !errors.As(err, &unsupported) || unsupported.Code != code {
			t.Errorf("ParseCountry(%q) error = %v, want *UnsupportedCountryError", code, err)
		}
	}
	if n := len(Countries()); n != 7 {
		t.Errorf("len(Countries()) = %d, want 7", n)
	}
	if FR.Name() != "France" || FR.String() != "FR" {
		t.Errorf("FR = %q %q", FR.Name(), FR.String())
	}
}

func TestUSFederalHolidays2026(t *testing.T) {
	expectListing(t, US, 2026, []string{
		"2026-01-01 New Year's Day",
		"2026-01-19 Birthday of Martin Luther King, Jr.",
		"2026-02-16 Washington's Birthday",
		"2026-05-25 Memorial Day",
		"2026-06-19 Juneteenth National Independence Day",
		"2026-07-03 Independence Day (observed)",
		"2026-07-04 Independence Day",
		"2026-09-07 Labor Day",
		"2026-10-12 Columbus Day",
		"2026-11-11 Veterans Day",
		"2026-11-26 Thanksgiving Day",
		"2026-12-25 Christmas Day",
	})
}

func TestUSObservedDays(t *testing.T) {
	expectNames(t, US, map[string]string{
		"2027-07-05": "Independence Day (observed)",
		"2027-07-04": "Independence Day",
		"2027-06-18": "Juneteenth National Independence Day (observed)",
		"2027-12-24": "Christmas Day (observed)",
		// New Year's Day 2028 is a Saturday, observed on Friday 2027-12-31.
		"2027-12-31": "New Year's Day (observed)",
		"2021-12-31": "New Year's Day (observed)",
		"2020-06-19": "",
	})
	if n := count(t, US, 2027); n != 15 {
		t.Errorf("US 2027 has %d holidays, want 15", n)
	}
}

func TestGBBankHolidays2026(t *testing.T) {
	expectListing(t, GB, 2026, []string{
		"2026-01-01 New Year's Day",
		"2026-04-03 Good Friday",
		"2026-04-06 Easter Monday",
		"2026-05-04 Early May bank holiday",
		"2026-05-25 Spring bank holiday",
		"2026-08-31 Summer bank holiday",
		"2026-12-25 Christmas Day",
		"2026-12-26 Boxing Day",
		"2026-12-28 Boxing Day (substitute day)",
	})
}

func TestGBSubstituteAndOneOffDays(t *testing.T) {
	expectNames(t, GB, map[string]string{
		"2022-01-03": "New Year's Day (substitute day)",
		"2022-12-26": "Boxing Day",
		"2022-12-27": "Christmas Day (substitute day)",
		"2021-12-27": "Christmas Day (substitute day)",
		"2021-12-28": "Boxing Day (substitute day)",
		"2022-06-02": "Spring bank holiday",
		"2022-06-03": "Platinum Jubilee of Queen Elizabeth II",
		"2022-05-30": "",
		"2023-05-08": "Coronation of King Charles III",
		"2020-05-08": "Early May bank holiday (VE day)",
		"2020-05-04": "",
	})
}

func TestJapaneseHolidays2026(t *testing.T) {
	expectListing(t, JP, 2026, []string{
		"2026-01-01 New Year's Day",
		"2026-01-12 Coming of Age Day",
		"2026-02-11 National Foundation Day",
		"2026-02-23 The Emperor's Birthday",
		"2026-03-20 Vernal Equinox Day",
		"2026-04-29 Showa Day",
		"2026-05-03 Constitution Memorial Day",
		"2026-05-04 Greenery Day",
		"2026-05-05 Children's Day",
		"2026-05-06 Substitute Holiday (Constitution Memorial Day)",
		"2026-07-20 Marine Day",
		"2026-08-11 Mountain Day",
		"2026-09-21 Respect for the Aged Day",
		"2026-09-22 Citizens' Holiday",
		"2026-09-23 Autumnal Equinox Day",
		"2026-10-12 Sports Day",
		"2026-11-03 Culture Day",
		"2026-11-23 Labour Thanksgiving Day",
	})
	found, err := OnDate(JP, mustParse(t, "2026-05-06"))
	if err != nil || len(found) != 1 || found[0].LocalName != "振替休日" || !found[0].Observed {
		t.Errorf("JP 2026-05-06 = %+v, %v", found, err)
	}
}

func TestJapanese2019AndOlympicYears(t *testing.T) {
	expectNames(t, JP, map[string]string{
		"2019-04-30": "Citizens' Holiday",
		"2019-05-01": "Enthronement Day",
		"2019-05-02": "Citizens' Holiday",
		"2019-05-06": "Substitute Holiday (Children's Day)",
		"2019-08-12": "Substitute Holiday (Mountain Day)",
		"2019-10-22": "Enthronement Ceremony Day",
		"2019-12-23": "",
		"2018-12-23": "The Emperor's Birthday",
		"2018-12-24": "Substitute Holiday (The Emperor's Birthday)",
		"2020-07-24": "Sports Day",
		"2021-08-09": "Substitute Holiday (Mountain Day)",
		"2021-07-19": "",
		"2005-04-29": "Greenery Day",
	})
	if n := count(t, JP, 2019); n != 22 {
		t.Errorf("JP 2019 has %d holidays, want 22", n)
	}
}

func TestCanadaGermanyAustraliaFrance2026(t *testing.T) {
	expectNames(t, CA, map[string]string{
		"2026-05-18": "Victoria Day",
		"2026-09-30": "National Day for Truth and Reconciliation",
		"2026-10-12": "Thanksgiving",
		"2026-12-28": "Boxing Day (observed)",
		"2026-04-06": "",
	})
	expectNames(t, DE, map[string]string{
		"2026-05-14": "Ascension Day",
		"2026-05-25": "Whit Monday",
		"2017-10-31": "Reformation Day (500th anniversary)",
		"2026-10-31": "",
	})
	expectNames(t, AU, map[string]string{
		"2026-01-26": "Australia Day",
		"2026-04-25": "Anzac Day",
		"2026-04-27": "",
		"2026-12-28": "Boxing Day (observed)",
	})
	expectNames(t, FR, map[string]string{"2026-07-14": "Bastille Day"})
	for c, want := range map[Country]int{CA: 11, DE: 9, FR: 11} {
		if n := count(t, c, 2026); n != want {
			t.Errorf("%v 2026 has %d holidays, want %d", c, n, want)
		}
	}
	whit, err := OnDate(FR, mustParse(t, "2026-05-25"))
	if err != nil || len(whit) == 0 || whit[0].LocalName != "Lundi de Pentecôte" {
		t.Errorf("FR 2026-05-25 = %+v, %v", whit, err)
	}
	ca, _ := OnDate(CA, mustParse(t, "2026-12-28"))
	if len(ca) != 1 || ca[0].LocalName != "Lendemain de Noël (jour férié reporté)" {
		t.Errorf("CA 2026-12-28 = %+v", ca)
	}
}

// TestSameDayKeepsRuleOrder checks that two holidays on one date keep the
// order of their rules (Labour Day before Ascension Day in 2008).
func TestSameDayKeepsRuleOrder(t *testing.T) {
	for _, c := range []Country{DE, FR} {
		found, err := OnDate(c, mustParse(t, "2008-05-01"))
		if err != nil || len(found) != 2 || found[0].Name != "Labour Day" || found[1].Name != "Ascension Day" {
			t.Errorf("%v 2008-05-01 = %+v, %v", c, found, err)
		}
	}
}

func TestUnsupportedYears(t *testing.T) {
	for _, year := range []int{1999, 2100} {
		_, err := InYear(US, year)
		var unsupported *UnsupportedYearError
		if !errors.As(err, &unsupported) || unsupported.Year != year {
			t.Errorf("InYear(US, %d) error = %v", year, err)
		}
	}
	if count(t, US, 2000) == 0 || count(t, JP, 2099) == 0 {
		t.Error("the first and last supported years have no holidays")
	}
	if _, err := IsHoliday(US, mustParse(t, "1999-12-31")); err == nil {
		t.Error("IsHoliday accepted 1999")
	}
}

// allYearsSHA256 is the SHA-256 of `holidays list C Y` for every supported
// country C and year Y, as printed by the Blood reference implementation
// (blood-holidays commit ffe81f25d0e050867505651d18ded712266c7191).
const allYearsSHA256 = "166dfea5092718ce143a337f8b32c60951086e791e0ff7ff0e18fdb0a4b225a2"

func TestAllYearsMatchReference(t *testing.T) {
	h := sha256.New()
	for _, c := range Countries() {
		for year := FirstYear; year <= LastYear; year++ {
			list, err := InYear(c, year)
			if err != nil {
				t.Fatal(err)
			}
			for _, d := range list {
				line := fmt.Sprintf("%s  %-9s  %s", d.Date, d.Date.Weekday(), d.Name)
				if d.LocalName != d.Name {
					line += " (" + d.LocalName + ")"
				}
				fmt.Fprintln(h, line)
			}
		}
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != allYearsSHA256 {
		t.Errorf("listing of all years has SHA-256 %s, want %s", got, allYearsSHA256)
	}
}
