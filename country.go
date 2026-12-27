package holidays

import (
	"fmt"
	"strings"
	"time"
)

// Country is a country with holiday rules, named by its ISO 3166-1 alpha-2 code.
type Country int

// The supported countries.
const (
	US Country = iota
	GB
	CA
	DE
	AU
	FR
	JP
)

// UnsupportedCountryError reports a code that is not a supported ISO 3166-1
// alpha-2 country.
type UnsupportedCountryError struct {
	Code string
}

func (e *UnsupportedCountryError) Error() string {
	return fmt.Sprintf("unsupported country `%s`", e.Code)
}

// ObservedRule says how a country treats a holiday that falls on a weekend.
type ObservedRule int

const (
	// ObservedNone adds no extra day off.
	ObservedNone ObservedRule = iota
	// ObservedNearestWeekday moves Saturday to the Friday before and Sunday to
	// the Monday after (US federal).
	ObservedNearestWeekday
	// ObservedNextFreeWeekday moves the holiday to the next weekday that is not
	// already a holiday (GB, CA, AU).
	ObservedNextFreeWeekday
	// ObservedJapan moves a Sunday holiday to the next day that is not a
	// holiday, and makes a day between two holidays a holiday too.
	ObservedJapan
)

type countryInfo struct {
	code, name, scope string
	observed          ObservedRule
	suffix            string // added to a moved holiday's English name
	localSuffix       string // added to a moved holiday's local name
}

var countryTable = [...]countryInfo{
	US: {"US", "United States", "Federal holidays (5 U.S.C. 6103)", ObservedNearestWeekday, " (observed)", " (observed)"},
	GB: {"GB", "United Kingdom", "Bank holidays in England and Wales", ObservedNextFreeWeekday, " (substitute day)", " (substitute day)"},
	CA: {"CA", "Canada", "Federal general holidays (Canada Labour Code)", ObservedNextFreeWeekday, " (observed)", " (jour férié reporté)"},
	DE: {"DE", "Germany", "Nationwide public holidays", ObservedNone, " (observed)", " (observed)"},
	AU: {"AU", "Australia", "National public holidays observed in every state and territory", ObservedNextFreeWeekday, " (observed)", " (observed)"},
	FR: {"FR", "France", "Nationwide public holidays (Code du travail L3133-1)", ObservedNone, " (observed)", " (observed)"},
	JP: {"JP", "Japan", "National holidays (Act on National Holidays)", ObservedJapan, " (observed)", " (observed)"},
}

// Countries returns every supported country, in a stable order.
func Countries() []Country {
	return []Country{US, GB, CA, DE, AU, FR, JP}
}

// ParseCountry returns the country for an ISO 3166-1 alpha-2 code, ignoring
// ASCII case and surrounding ASCII whitespace. It fails with an
// *UnsupportedCountryError for any other code.
func ParseCountry(code string) (Country, error) {
	wanted := asciiUpper(strings.Trim(code, " \t\n\f\r"))
	for _, c := range Countries() {
		if c.Code() == wanted {
			return c, nil
		}
	}
	return 0, &UnsupportedCountryError{Code: code}
}

func asciiUpper(s string) string {
	b := []byte(s)
	for i, c := range b {
		if 'a' <= c && c <= 'z' {
			b[i] = c - 'a' + 'A'
		}
	}
	return string(b)
}

func (c Country) info() countryInfo { return countryTable[c] }

// Code returns the ISO 3166-1 alpha-2 code, such as "US".
func (c Country) Code() string { return c.info().code }

// String returns the country code.
func (c Country) String() string { return c.Code() }

// Name returns the country's English name.
func (c Country) Name() string { return c.info().name }

// Scope says which holidays the country's rules cover.
func (c Country) Scope() string { return c.info().scope }

// IsWeekend reports whether w is a weekend day. Every supported country rests
// on Saturday and Sunday; a country with another weekend gets its own case here.
func (c Country) IsWeekend(w time.Weekday) bool {
	switch c {
	default:
		return w == time.Saturday || w == time.Sunday
	}
}

// ObservedRule returns how the country moves a holiday that falls on a weekend.
func (c Country) ObservedRule() ObservedRule { return c.info().observed }
