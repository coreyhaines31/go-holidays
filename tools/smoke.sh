#!/bin/sh
# CLI smoke test: builds the holidays binary (or uses the one given as $1) and
# checks the README examples, JSON output and exit codes.
set -eu

if [ $# -ge 1 ]; then
  bin=$1
else
  dir=$(mktemp -d)
  trap 'rm -rf "$dir"' EXIT
  bin=$dir/holidays
  go build -o "$bin" ./cmd/holidays
fi

fail() {
  echo "smoke: $*" >&2
  exit 1
}

# expect WANT_STATUS WANT_STDOUT ARGS...: runs the CLI and checks its exit
# status and stdout.
expect() {
  want_status=$1
  want_out=$2
  shift 2
  status=0
  out=$("$bin" "$@" 2>/dev/null) || status=$?
  [ "$status" -eq "$want_status" ] || fail "holidays $*: exit $status, want $want_status"
  [ "$out" = "$want_out" ] || fail "holidays $*: printed '$out', want '$want_out'"
}

"$bin" --help >/dev/null
"$bin" --help | grep -q 'holidays add-business-days COUNTRY DATE N' || fail "--help is missing a command"
"$bin" list US 2026 | grep -q '^2026-11-26  Thursday   Thanksgiving Day$' || fail "list US 2026 is missing Thanksgiving"
[ "$("$bin" list US 2026 | wc -l)" -eq 12 ] || fail "list US 2026 should print 12 holidays"
"$bin" list JP 2026 | grep -q '^2026-01-01  Thursday   New Year'"'"'s Day (元日)$' || fail "list JP 2026 is missing local names"

expect 0 '2026-12-25 is a public holiday in GB: Christmas Day' check GB 2026-12-25
expect 0 '2026-11-26 is not a business day in US: Thanksgiving Day' is-business-day US 2026-11-26
expect 0 '2026-12-30' add-business-days US 2026-12-24 3
expect 0 '2026-12-24' add-business-days US 2026-12-30 -3
expect 0 '8' business-days-between US 2026-12-21 2027-01-04
expect 0 '{"country":"GB","date":"2026-12-25","weekday":"Friday","holiday":true,"holidays":[{"date":"2026-12-25","weekday":"Friday","name":"Christmas Day","local_name":"Christmas Day","observed":false}]}' --json check GB 2026-12-25
expect 0 'holidays 0.1.0' --version
[ "$("$bin" countries | wc -l)" -eq 7 ] || fail "countries should list 7 countries"

expect 2 '' check XX 2026-01-01
expect 2 '' check US 2026-02-30
expect 2 '' list US 1999
expect 2 '' add-business-days US 2026-01-01 x
expect 2 '' add-business-days US 2099-12-30 10
expect 2 '' frob
expect 2 '' --nope countries
expect 2 '' list US
expect 2 '{"error":"invalid_date","message":"invalid date `2026-02-30`: day does not exist in that month"}' --json check US 2026-02-30

err=$("$bin" check XX 2026-01-01 2>&1 >/dev/null) || true
[ "$err" = 'holidays: unsupported country `XX`: use one of US, GB, CA, DE, AU, FR, JP' ] || fail "unexpected error message: $err"

echo "smoke: ok"
