// Command holidays answers public holiday and business day questions by
// country: a thin layer over the holidays package.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/coreyhaines31/go-holidays"
)

const version = "0.1.0"

const usage = `holidays: public holidays and business days by country

Usage:
  holidays list COUNTRY YEAR
  holidays check COUNTRY DATE
  holidays is-business-day COUNTRY DATE
  holidays add-business-days COUNTRY DATE N
  holidays business-days-between COUNTRY START END
  holidays countries

COUNTRY is an ISO 3166-1 alpha-2 code: US, GB, CA, DE, AU, FR or JP.
DATE is YYYY-MM-DD. YEAR is 2000 to 2099. N may be negative.
business-days-between counts from START up to but not including END.

Options:
  --json      print JSON instead of text
  -h, --help  show this help
  --version   print the version

Exit status: 0 on success, 2 on bad input, 1 when output cannot be written.`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run executes the tool on args (without the program name), writes its output
// and returns the exit status.
func run(args []string, stdout, stderr io.Writer) int {
	out, code := execute(args)
	if out.stdout != "" {
		if _, err := io.WriteString(stdout, out.stdout); err != nil {
			return 1
		}
	}
	if out.stderr != "" {
		fmt.Fprintln(stderr, out.stderr)
	}
	return code
}

type output struct{ stdout, stderr string }

// cliError is bad input: an unknown command, a missing argument or a value that
// does not parse. Kind is the machine-readable code used in JSON output.
type cliError struct{ kind, message string }

func (e *cliError) Error() string { return e.message }

func bad(kind, format string, a ...any) *cliError {
	return &cliError{kind: kind, message: fmt.Sprintf(format, a...)}
}

// execute parses args and runs the command, returning what to print and the
// exit status.
func execute(args []string) (output, int) {
	var jsonOut, help, showVersion bool
	var positional []string
	unknown := ""
	for _, a := range args {
		a = lossyUTF8(a)
		switch {
		case a == "--json":
			jsonOut = true
		case a == "-h" || a == "--help" || a == "help":
			help = true
		case a == "--version":
			showVersion = true
		case isOption(a):
			if unknown == "" {
				unknown = a
			}
		default:
			positional = append(positional, a)
		}
	}
	if help {
		return output{stdout: usage}, 0
	}
	if showVersion {
		return output{stdout: "holidays " + version + "\n"}, 0
	}
	var text string
	var err *cliError
	switch {
	case unknown != "":
		err = bad("unknown_option", "unknown option `%s`; run `holidays --help`", unknown)
	case len(positional) == 0:
		err = bad("usage", "missing command; run `holidays --help`")
	default:
		text, err = dispatch(positional[0], positional[1:], jsonOut)
	}
	if err != nil {
		if jsonOut {
			var j jsonObject
			j.str("error", err.kind)
			j.str("message", err.message)
			return output{stdout: j.String() + "\n"}, 2
		}
		return output{stderr: "holidays: " + err.message}, 2
	}
	if jsonOut {
		text += "\n"
	}
	return output{stdout: text}, 0
}

// isOption reports whether arg looks like an option rather than a value such as -3.
func isOption(arg string) bool {
	return len(arg) >= 2 && arg[0] == '-' && (arg[1] < '0' || arg[1] > '9')
}

type command struct {
	usage string
	nargs int
	run   func(args []string, jsonOut bool) (string, *cliError)
}

var commands = map[string]command{
	"list":                  {"list COUNTRY YEAR", 2, cmdList},
	"check":                 {"check COUNTRY DATE", 2, cmdCheck},
	"is-business-day":       {"is-business-day COUNTRY DATE", 2, cmdIsBusinessDay},
	"add-business-days":     {"add-business-days COUNTRY DATE N", 3, cmdAdd},
	"business-days-between": {"business-days-between COUNTRY START END", 3, cmdBetween},
	"countries":             {"countries", 0, cmdCountries},
}

func dispatch(name string, args []string, jsonOut bool) (string, *cliError) {
	cmd, ok := commands[name]
	if !ok {
		return "", bad("unknown_command", "unknown command `%s`; run `holidays --help`", name)
	}
	if len(args) != cmd.nargs {
		return "", bad("usage", "expected: holidays %s", cmd.usage)
	}
	return cmd.run(args, jsonOut)
}

func parseCountry(code string) (holidays.Country, *cliError) {
	c, err := holidays.ParseCountry(code)
	if err != nil {
		return 0, bad("unsupported_country", "unsupported country `%s`: use one of US, GB, CA, DE, AU, FR, JP", code)
	}
	return c, nil
}

func parseDay(text string) (holidays.Date, *cliError) {
	d, err := holidays.ParseDate(text)
	if err != nil {
		var invalid *holidays.InvalidDateError
		errors.As(err, &invalid)
		return d, bad("invalid_date", "invalid date `%s`: %s", text, invalid.Reason)
	}
	return d, supported(int64(d.Year))
}

func supported(year int64) *cliError {
	if year < holidays.FirstYear || year > holidays.LastYear {
		return bad("unsupported_year", "year %d is outside the supported range %d to %d", year, holidays.FirstYear, holidays.LastYear)
	}
	return nil
}

func parseInt(text, what string) (int64, *cliError) {
	n, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return 0, bad("invalid_number", "invalid %s `%s`: expected a whole number", what, text)
	}
	return n, nil
}

// outOfRange turns a library year failure into bad input; only walks that
// leave the supported years reach it.
func outOfRange() *cliError {
	return bad("unsupported_year", "the result leaves the supported years %d to %d", holidays.FirstYear, holidays.LastYear)
}

func names(list []holidays.Holiday) string {
	parts := make([]string, len(list))
	for i, h := range list {
		parts[i] = h.Name
	}
	return strings.Join(parts, ", ")
}

// pad left-aligns text in width bytes.
func pad(text string, width int) string {
	if len(text) >= width {
		return text
	}
	return text + strings.Repeat(" ", width-len(text))
}

func cmdList(args []string, jsonOut bool) (string, *cliError) {
	c, err := parseCountry(args[0])
	if err != nil {
		return "", err
	}
	year, err := parseInt(args[1], "year")
	if err != nil {
		return "", err
	}
	if err := supported(year); err != nil {
		return "", err
	}
	list, lerr := holidays.InYear(c, int(year))
	if lerr != nil {
		return "", outOfRange()
	}
	if jsonOut {
		var j jsonObject
		j.str("country", c.Code())
		j.int("year", year)
		j.raw("holidays", holidaysJSON(list))
		return j.String(), nil
	}
	var b strings.Builder
	for _, h := range list {
		fmt.Fprintf(&b, "%s  %s  %s", h.Date, pad(h.Date.Weekday().String(), 9), h.Name)
		if h.LocalName != h.Name {
			fmt.Fprintf(&b, " (%s)", h.LocalName)
		}
		b.WriteByte('\n')
	}
	return b.String(), nil
}

// countryDate parses the COUNTRY DATE arguments and finds the holidays on that date.
func countryDate(args []string) (holidays.Country, holidays.Date, []holidays.Holiday, *cliError) {
	c, err := parseCountry(args[0])
	if err != nil {
		return c, holidays.Date{}, nil, err
	}
	d, err := parseDay(args[1])
	if err != nil {
		return c, d, nil, err
	}
	found, ferr := holidays.OnDate(c, d)
	if ferr != nil {
		return c, d, nil, outOfRange()
	}
	return c, d, found, nil
}

func cmdCheck(args []string, jsonOut bool) (string, *cliError) {
	c, d, found, err := countryDate(args)
	if err != nil {
		return "", err
	}
	if jsonOut {
		var j jsonObject
		j.str("country", c.Code())
		j.str("date", d.String())
		j.str("weekday", d.Weekday().String())
		j.bool("holiday", len(found) > 0)
		j.raw("holidays", holidaysJSON(found))
		return j.String(), nil
	}
	if len(found) == 0 {
		return fmt.Sprintf("%s is not a public holiday in %s\n", d, c.Code()), nil
	}
	return fmt.Sprintf("%s is a public holiday in %s: %s\n", d, c.Code(), names(found)), nil
}

func cmdIsBusinessDay(args []string, jsonOut bool) (string, *cliError) {
	c, d, found, err := countryDate(args)
	if err != nil {
		return "", err
	}
	weekend := holidays.IsWeekend(c, d)
	business := !weekend && len(found) == 0
	if jsonOut {
		var j jsonObject
		j.str("country", c.Code())
		j.str("date", d.String())
		j.str("weekday", d.Weekday().String())
		j.bool("business_day", business)
		j.bool("weekend", weekend)
		j.raw("holidays", holidaysJSON(found))
		return j.String(), nil
	}
	switch {
	case business:
		return fmt.Sprintf("%s is a business day in %s\n", d, c.Code()), nil
	case len(found) > 0:
		return fmt.Sprintf("%s is not a business day in %s: %s\n", d, c.Code(), names(found)), nil
	default:
		return fmt.Sprintf("%s is not a business day in %s: %s is a weekend day\n", d, c.Code(), d.Weekday()), nil
	}
}

func cmdAdd(args []string, jsonOut bool) (string, *cliError) {
	c, err := parseCountry(args[0])
	if err != nil {
		return "", err
	}
	d, err := parseDay(args[1])
	if err != nil {
		return "", err
	}
	n, err := parseInt(args[2], "number of days")
	if err != nil {
		return "", err
	}
	// Any offset beyond ±(LastYear-FirstYear+1)*366 days leaves the supported
	// years, so clamping keeps the result while fitting a 32-bit int.
	const limit = 1 << 30
	steps := int(max(-limit, min(n, limit)))
	result, aerr := holidays.AddBusinessDays(c, d, steps)
	if aerr != nil {
		return "", outOfRange()
	}
	if jsonOut {
		var j jsonObject
		j.str("country", c.Code())
		j.str("start", d.String())
		j.int("days", n)
		j.str("date", result.String())
		return j.String(), nil
	}
	return result.String() + "\n", nil
}

func cmdBetween(args []string, jsonOut bool) (string, *cliError) {
	c, err := parseCountry(args[0])
	if err != nil {
		return "", err
	}
	start, err := parseDay(args[1])
	if err != nil {
		return "", err
	}
	end, err := parseDay(args[2])
	if err != nil {
		return "", err
	}
	n, berr := holidays.BusinessDaysBetween(c, start, end)
	if berr != nil {
		return "", outOfRange()
	}
	if jsonOut {
		var j jsonObject
		j.str("country", c.Code())
		j.str("start", start.String())
		j.str("end", end.String())
		j.int("business_days", int64(n))
		return j.String(), nil
	}
	return strconv.Itoa(n) + "\n", nil
}

// weekendNames lists the country's weekend days from Monday to Sunday.
func weekendNames(c holidays.Country) []string {
	var out []string
	for i := range 7 {
		w := time.Weekday((i + 1) % 7)
		if c.IsWeekend(w) {
			out = append(out, w.String())
		}
	}
	return out
}

func cmdCountries(_ []string, jsonOut bool) (string, *cliError) {
	if jsonOut {
		var list jsonArray
		for _, c := range holidays.Countries() {
			var j jsonObject
			j.str("code", c.Code())
			j.str("name", c.Name())
			j.str("scope", c.Scope())
			j.raw("weekend", stringsJSON(weekendNames(c)))
			list.add(j.String())
		}
		var j jsonObject
		j.raw("countries", list.String())
		return j.String(), nil
	}
	var b strings.Builder
	for _, c := range holidays.Countries() {
		fmt.Fprintf(&b, "%s  %s  %s; weekend %s\n", c.Code(), pad(c.Name(), 15), c.Scope(), strings.Join(weekendNames(c), " and "))
	}
	return b.String(), nil
}

// lossyUTF8 replaces each maximal ill-formed subsequence of s with U+FFFD, as
// the WHATWG Encoding Standard and Unicode recommend, so that output is always
// valid UTF-8.
func lossyUTF8(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r != utf8.RuneError || size > 1 {
			b.WriteString(s[i : i+size])
			i += size
			continue
		}
		b.WriteRune(utf8.RuneError)
		i += illFormedLength(s[i:])
	}
	return b.String()
}

// illFormedLength returns the length of the maximal ill-formed prefix of s,
// which starts with a byte that does not begin a valid sequence: a lead byte
// followed by as many valid continuation bytes as it allows, or one byte.
func illFormedLength(s string) int {
	lead := s[0]
	var need int
	lo, hi := byte(0x80), byte(0xBF) // allowed range of the first continuation byte
	switch {
	case lead >= 0xC2 && lead <= 0xDF:
		need = 1
	case lead == 0xE0:
		need, lo = 2, 0xA0
	case lead == 0xED:
		need, hi = 2, 0x9F
	case lead >= 0xE1 && lead <= 0xEF:
		need = 2
	case lead == 0xF0:
		need, lo = 3, 0x90
	case lead == 0xF4:
		need, hi = 3, 0x8F
	case lead >= 0xF1 && lead <= 0xF3:
		need = 3
	default:
		return 1
	}
	n := 1
	for ; n <= need && n < len(s); n++ {
		c := s[n]
		if n == 1 && (c < lo || c > hi) || n > 1 && (c < 0x80 || c > 0xBF) {
			break
		}
	}
	return n
}
