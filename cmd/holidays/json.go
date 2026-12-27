package main

import (
	"strconv"
	"strings"

	"github.com/coreyhaines31/go-holidays"
)

// The CLI writes its JSON by hand instead of with encoding/json so that the
// output matches the reference implementation byte for byte: compact, keys in
// a fixed order, and only quotes, backslashes and control characters escaped
// (encoding/json also escapes U+2028 and U+2029).

// jsonObject builds one compact JSON object, keeping keys in insertion order.
type jsonObject struct{ b strings.Builder }

func (o *jsonObject) key(k string) {
	if o.b.Len() == 0 {
		o.b.WriteByte('{')
	} else {
		o.b.WriteByte(',')
	}
	writeJSONString(&o.b, k)
	o.b.WriteByte(':')
}

func (o *jsonObject) str(k, v string) { o.key(k); writeJSONString(&o.b, v) }
func (o *jsonObject) int(k string, v int64) {
	o.key(k)
	o.b.WriteString(strconv.FormatInt(v, 10))
}
func (o *jsonObject) bool(k string, v bool) { o.key(k); o.b.WriteString(strconv.FormatBool(v)) }
func (o *jsonObject) raw(k, v string)       { o.key(k); o.b.WriteString(v) }

func (o *jsonObject) String() string {
	if o.b.Len() == 0 {
		return "{}"
	}
	return o.b.String() + "}"
}

// jsonArray builds one compact JSON array from encoded values.
type jsonArray struct{ items []string }

func (a *jsonArray) add(v string) { a.items = append(a.items, v) }
func (a *jsonArray) String() string {
	return "[" + strings.Join(a.items, ",") + "]"
}

func stringsJSON(list []string) string {
	var a jsonArray
	for _, s := range list {
		var b strings.Builder
		writeJSONString(&b, s)
		a.add(b.String())
	}
	return a.String()
}

func holidaysJSON(list []holidays.Holiday) string {
	var a jsonArray
	for _, h := range list {
		var j jsonObject
		j.str("date", h.Date.String())
		j.str("weekday", h.Date.Weekday().String())
		j.str("name", h.Name)
		j.str("local_name", h.LocalName)
		j.bool("observed", h.Observed)
		a.add(j.String())
	}
	return a.String()
}

func writeJSONString(b *strings.Builder, s string) {
	const hex = "0123456789abcdef"
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		default:
			if c < 0x20 {
				b.WriteString(`\u00`)
				b.WriteByte(hex[c>>4])
				b.WriteByte(hex[c&0xF])
			} else {
				b.WriteByte(c)
			}
		}
	}
	b.WriteByte('"')
}
