package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

type result struct {
	code           int
	stdout, stderr string
}

func cli(args ...string) result {
	var out, errOut bytes.Buffer
	code := run(args, &out, &errOut)
	return result{code, out.String(), errOut.String()}
}

func expect(t *testing.T, args []string, want result) {
	t.Helper()
	if got := cli(args...); got != want {
		t.Errorf("holidays %q\ngot  %#v\nwant %#v", args, got, want)
	}
}

func ok(stdout string) result { return result{0, stdout, ""} }

func TestCheck(t *testing.T) {
	expect(t, []string{"check", "GB", "2026-12-25"}, ok("2026-12-25 is a public holiday in GB: Christmas Day\n"))
	expect(t, []string{"check", "gb", "2026-12-24"}, ok("2026-12-24 is not a public holiday in GB\n"))
	expect(t, []string{"check", "DE", "2008-05-01"}, ok("2008-05-01 is a public holiday in DE: Labour Day, Ascension Day\n"))
}

func TestIsBusinessDay(t *testing.T) {
	expect(t, []string{"is-business-day", "US", "2026-11-26"}, ok("2026-11-26 is not a business day in US: Thanksgiving Day\n"))
	expect(t, []string{"is-business-day", "US", "2026-11-28"}, ok("2026-11-28 is not a business day in US: Saturday is a weekend day\n"))
	expect(t, []string{"is-business-day", "US", "2026-11-27"}, ok("2026-11-27 is a business day in US\n"))
}

func TestAddAndCountBusinessDays(t *testing.T) {
	expect(t, []string{"add-business-days", "US", "2026-12-24", "3"}, ok("2026-12-30\n"))
	expect(t, []string{"add-business-days", "US", "2026-12-30", "-3"}, ok("2026-12-24\n"))
	expect(t, []string{"add-business-days", "US", "2026-12-24", "+3"}, ok("2026-12-30\n"))
	expect(t, []string{"business-days-between", "US", "2026-12-21", "2027-01-04"}, ok("8\n"))
	expect(t, []string{"business-days-between", "US", "2027-01-04", "2026-12-21"}, ok("-8\n"))
}

func TestList(t *testing.T) {
	r := cli("list", "US", "2026")
	lines := strings.Split(strings.TrimSpace(r.stdout), "\n")
	if r.code != 0 || len(lines) != 12 || lines[10] != "2026-11-26  Thursday   Thanksgiving Day" {
		t.Errorf("list US 2026 = %#v", r)
	}
	jp := strings.Split(cli("list", "JP", "2026").stdout, "\n")
	if jp[0] != "2026-01-01  Thursday   New Year's Day (元日)" {
		t.Errorf("list JP 2026 first line = %q", jp[0])
	}
}

func TestJSON(t *testing.T) {
	expect(t, []string{"--json", "check", "GB", "2026-12-25"}, ok(`{"country":"GB","date":"2026-12-25","weekday":"Friday","holiday":true,"holidays":[{"date":"2026-12-25","weekday":"Friday","name":"Christmas Day","local_name":"Christmas Day","observed":false}]}`+"\n"))
	expect(t, []string{"add-business-days", "US", "2026-12-24", "3", "--json"}, ok(`{"country":"US","start":"2026-12-24","days":3,"date":"2026-12-30"}`+"\n"))
	expect(t, []string{"--json", "business-days-between", "US", "2026-12-21", "2027-01-04"}, ok(`{"country":"US","start":"2026-12-21","end":"2027-01-04","business_days":8}`+"\n"))
	expect(t, []string{"--json", "is-business-day", "US", "2026-11-28"}, ok(`{"country":"US","date":"2026-11-28","weekday":"Saturday","business_day":false,"weekend":true,"holidays":[]}`+"\n"))
	list := cli("list", "US", "2027", "--json").stdout
	if !strings.HasPrefix(list, `{"country":"US","year":2027,"holidays":[`) ||
		!strings.Contains(list, `{"date":"2027-07-05","weekday":"Monday","name":"Independence Day (observed)","local_name":"Independence Day (observed)","observed":true}`) {
		t.Errorf("list US 2027 --json = %s", list)
	}
	jp := cli("--json", "list", "JP", "2026").stdout
	if !strings.Contains(jp, `"local_name":"元日"`) {
		t.Errorf("JSON escaped Japanese names: %s", jp)
	}
	countries := cli("--json", "countries").stdout
	if !strings.HasPrefix(countries, `{"countries":[{"code":"US","name":"United States","scope":"Federal holidays (5 U.S.C. 6103)","weekend":["Saturday","Sunday"]},`) {
		t.Errorf("--json countries = %s", countries)
	}
}

func TestBadInputExits2(t *testing.T) {
	expect(t, []string{"check", "XX", "2026-01-01"}, result{2, "", "holidays: unsupported country `XX`: use one of US, GB, CA, DE, AU, FR, JP\n"})
	for args, message := range map[string]string{
		"check US 2026-02-30":                                  "invalid date `2026-02-30`: day does not exist in that month",
		"check US 26-01-01":                                    "invalid date `26-01-01`: expected YYYY-MM-DD",
		"check US 0000-01-01":                                  "invalid date `0000-01-01`: year must be between 1 and 9999",
		"check US 2026-13-01":                                  "invalid date `2026-13-01`: month must be between 01 and 12",
		"check US 1999-12-31":                                  "year 1999 is outside the supported range 2000 to 2099",
		"list US 1999":                                         "year 1999 is outside the supported range 2000 to 2099",
		"list US":                                              "expected: holidays list COUNTRY YEAR",
		"list US 2026 extra":                                   "expected: holidays list COUNTRY YEAR",
		"countries x":                                          "expected: holidays countries",
		"add-business-days US 2026-01-01 x":                    "invalid number of days `x`: expected a whole number",
		"add-business-days US 2026-01-01 1_0":                  "invalid number of days `1_0`: expected a whole number",
		"add-business-days US 2026-01-01 -":                    "invalid number of days `-`: expected a whole number",
		"add-business-days US 2099-12-30 10":                   "the result leaves the supported years 2000 to 2099",
		"add-business-days US 2026-01-01 -9223372036854775808": "the result leaves the supported years 2000 to 2099",
		"add-business-days US 2026-01-01 9223372036854775808":  "invalid number of days `9223372036854775808`: expected a whole number",
		"business-days-between US 2026-01-01 1999-01-01":       "year 1999 is outside the supported range 2000 to 2099",
		"list US 2026x":                                        "invalid year `2026x`: expected a whole number",
		"frob":                                                 "unknown command `frob`; run `holidays --help`",
		"-":                                                    "unknown command `-`; run `holidays --help`",
		"--nope countries":                                     "unknown option `--nope`; run `holidays --help`",
		"a b --x --y":                                          "unknown option `--x`; run `holidays --help`",
		"add-business-days US 2026-01-01 --":                   "unknown option `--`; run `holidays --help`",
	} {
		expect(t, strings.Fields(args), result{2, "", "holidays: " + message + "\n"})
	}
	expect(t, nil, result{2, "", "holidays: missing command; run `holidays --help`\n"})
	expect(t, []string{"--json", "check", "US", "2026-02-30"}, result{2, `{"error":"invalid_date","message":"invalid date ` + "`2026-02-30`" + `: day does not exist in that month"}` + "\n", ""})
	expect(t, []string{"--json"}, result{2, `{"error":"usage","message":"missing command; run ` + "`holidays --help`" + `"}` + "\n", ""})
}

func TestCountryCodeEdgeCases(t *testing.T) {
	expect(t, []string{"check", "\tus\n", "2026-01-01"}, ok("2026-01-01 is a public holiday in US: New Year's Day\n"))
	expect(t, []string{"check", "\vus", "2026-01-01"}, result{2, "", "holidays: unsupported country `\vus`: use one of US, GB, CA, DE, AU, FR, JP\n"})
	expect(t, []string{"--json", "check", "a\"\\\x01\b\f\n<>&\u2028", "2026-01-01"},
		result{2, `{"error":"unsupported_country","message":"unsupported country ` + "`" + `a\"\\\u0001\b\f\n<>&` + "\u2028`" + `: use one of US, GB, CA, DE, AU, FR, JP"}` + "\n", ""})
	// Each maximal ill-formed UTF-8 subsequence becomes one U+FFFD.
	expect(t, []string{"check", "a\xe2\x82(\xed\xa0\x80\xff", "2026-01-01"}, result{2, "", "holidays: unsupported country `a�(����`: use one of US, GB, CA, DE, AU, FR, JP\n"})
}

func TestHelpAndVersion(t *testing.T) {
	h := cli("--help")
	if h.code != 0 || h.stdout != usage || !strings.Contains(h.stdout, "holidays add-business-days COUNTRY DATE N") {
		t.Errorf("--help = %#v", h)
	}
	for _, args := range [][]string{{"-h"}, {"help"}, {"list", "-h"}, {"--version", "--help"}, {"--nope", "--help"}} {
		if r := cli(args...); r.code != 0 || r.stdout != usage {
			t.Errorf("holidays %q = %#v", args, r)
		}
	}
	expect(t, []string{"--version"}, ok("holidays 0.1.0\n"))
	if n := strings.Count(cli("countries").stdout, "\n"); n != 7 {
		t.Errorf("countries printed %d lines, want 7", n)
	}
	if line := strings.SplitN(cli("countries").stdout, "\n", 2)[0]; line != "US  United States    Federal holidays (5 U.S.C. 6103); weekend Saturday and Sunday" {
		t.Errorf("countries first line = %q", line)
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("disk full") }

func TestUnwritableOutputExits1(t *testing.T) {
	if code := run([]string{"list", "US", "2026"}, failingWriter{}, &bytes.Buffer{}); code != 1 {
		t.Errorf("exit status = %d, want 1", code)
	}
	if code := run([]string{"check", "XX", "2026-01-01"}, &bytes.Buffer{}, failingWriter{}); code != 2 {
		t.Errorf("exit status with unwritable stderr = %d, want 2", code)
	}
}
