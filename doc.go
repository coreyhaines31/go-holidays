// Package holidays computes public holidays and business days by country.
//
// Give it a country and a date, and it tells you whether that date is a
// public holiday and what it is called, lists a country's holidays for a
// year, says whether a date is a business day, adds or subtracts business
// days, and counts business days between two dates.
//
// Every holiday is computed from rules (fixed dates, nth weekdays, Easter
// offsets, equinoxes and observed-day rules), so the package needs no data
// files and makes no network calls. It supports the years FirstYear to
// LastYear for the countries returned by Countries.
package holidays
