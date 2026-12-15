// Command dearest searches for the dearest input of each function of the library, and fails where
// one that it tries is dearer than the README says.
//
//	go run ./examples/dearest
//
// The time is the least of 30 samples of at least 2 ms for each shape of input, divided by the
// octets of the text and not by what a call reads. A bound or an index that stops early reads
// fewer octets than that, so its figure is a lower one for what it reads; so each is asked at
// the place where it reads the most, near the count of code points, where it reads nearly all of
// the text. The shapes are each range of the escape set at both ends, each width of character,
// runs of each fault, and each width with a fault at its end, where a refusal costs the host's
// pass and the scan. The dearest shape of each function is printed, and the run fails where any
// shape is dearer than TWICE the README's figure for that function, so that another machine's
// clock does not fail it and a shape that is dearer than the README says does. No test reads a
// clock: this is run by hand, and again before the README's figures change.
package main

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"time"

	units "ltr8.io/unicode-units"
)

// readme is the ns an octet of the text that the README's table of costs gives each function, and
// for Quote the ns of a call.
var readme = map[string]float64{
	"CodePoints":             4,
	"UTF16Len":               5,
	"Check":                  3,
	"LongerThan":             4,
	"ShorterThan":            4,
	"ByteIndex":              4,
	"CodePointIndex":         4,
	"UTF16Index":             5,
	"CodePointIndexOfUTF16":  5,
	"Escape":                 30,
	"Quote (a call)":         2200,
	"CodePointName (a call)": 20,
}

// The shapes: each range of the escape set at both ends, each width, and faults of each kind.
func shapes() map[string][]byte {
	out := map[string][]byte{}
	repeat := func(name string, unit []byte) { out[name] = bytes.Repeat(unit, 4096/len(unit)) }
	for _, r := range [][2]rune{{0, 0x1f}, {0x22, 0x22}, {0x5c, 0x5c}, {0x7f, 0x9f}, {0xad, 0xad}, {0x34f, 0x34f},
		{0x600, 0x605}, {0x61c, 0x61c}, {0x115f, 0x1160}, {0x17b4, 0x17b5}, {0x180b, 0x180f},
		{0x200b, 0x200f}, {0x2028, 0x202e}, {0x2060, 0x206f}, {0x3164, 0x3164}, {0xfe00, 0xfe0f},
		{0xfeff, 0xfeff}, {0xffa0, 0xffa0}, {0xfff0, 0xfffb}, {0x110bd, 0x110bd}, {0x13430, 0x1343f},
		{0x1bca0, 0x1bca3}, {0x1d173, 0x1d17a}, {0xe0000, 0xe0fff}} {
		repeat(fmt.Sprintf("U+%04X", r[0]), []byte(string(r[0])))
		repeat(fmt.Sprintf("U+%04X", r[1]), []byte(string(r[1])))
	}
	for name, point := range map[string]rune{"a": 'a', "e acute": 0xe9, "euro": 0x20ac, "grin": 0x1f600, "U+FFFD": 0xfffd} {
		repeat(name, []byte(string(point)))
	}
	for name, point := range map[string]rune{"a": 'a', "e acute": 0xe9, "euro": 0x20ac, "grin": 0x1f600} {
		out[name+" then FF"] = append(bytes.Repeat([]byte(string(point)), 4000/len(string(point))), 0xff)
	}
	out["a and FF mixed"] = bytes.Repeat([]byte("a\xff"), 2048)
	for name, fault := range map[string]string{
		"80": "\x80", "C0 AF": "\xc0\xaf", "E2 82": "\xe2\x82", "E2 82 41": "\xe2\x82\x41",
		"F0 9F 98": "\xf0\x9f\x98", "ED A0 80": "\xed\xa0\x80", "FF": "\xff", "E0 80": "\xe0\x80",
		"F4 90": "\xf4\x90", "F0 80": "\xf0\x80", "C2": "\xc2", "F5": "\xf5",
		"C2 C2 E2 82 F0 9F": "\xc2\xc2\xe2\x82\xf0\x9f",
	} {
		repeat(name+" run", []byte(fault))
	}
	return out
}

// sink keeps a result that the compiler would otherwise take out.
var sink int

// measure is the least of 30 samples of f, each of at least 2 ms, in ns a turn. The least, since a
// busy machine only ever adds to a time.
func measure(f func()) float64 {
	best := 0.0
	for range 30 {
		turns := 1
		for {
			start := time.Now()
			for range turns {
				f()
			}
			if elapsed := time.Since(start); elapsed > 2*time.Millisecond {
				ns := float64(elapsed.Nanoseconds()) / float64(turns)
				if best == 0 || ns < best {
					best = ns
				}
				break
			}
			turns *= 2
		}
	}
	return best
}

func main() {
	type call struct {
		name   string
		perOct bool // Divided by the octets of the text, and not a call.
		f      func(b []byte, s string, count, u16 int)
	}
	calls := []call{
		{"CodePoints", true, func(b []byte, s string, count, u16 int) { sink += units.CodePoints(b) }},
		{"UTF16Len", true, func(b []byte, s string, count, u16 int) { sink += units.UTF16Len(b) }},
		{"Check", true, func(b []byte, s string, count, u16 int) {
			if units.Check(b) != nil {
				sink++
			}
		}},
		{"LongerThan", true, func(b []byte, s string, count, u16 int) {
			if units.LongerThanCodePointsBytes(b, int64(count-1)) {
				sink++
			}
		}},
		{"ShorterThan", true, func(b []byte, s string, count, u16 int) {
			if units.ShorterThanCodePointsBytes(b, int64(count)) {
				sink++
			}
		}},
		{"ByteIndex", true, func(b []byte, s string, count, u16 int) { n, _ := units.ByteIndex(b, count); sink += n }},
		{"CodePointIndex", true, func(b []byte, s string, count, u16 int) { n, _ := units.CodePointIndex(b, len(b)-1); sink += n }},
		{"UTF16Index", true, func(b []byte, s string, count, u16 int) { n, _ := units.UTF16Index(s, count); sink += n }},
		{"CodePointIndexOfUTF16", true, func(b []byte, s string, count, u16 int) {
			n, _ := units.CodePointIndexOfUTF16(s, u16-1)
			sink += n
		}},
		{"Escape", true, func(b []byte, s string, count, u16 int) { sink += len(units.EscapeBytes(b)) }},
		{"Quote (a call)", false, func(b []byte, s string, count, u16 int) { sink += len(units.Quote(s)) }},
	}
	failed := false
	all := shapes()
	for _, c := range calls {
		worst, worstShape := 0.0, ""
		for name, text := range all {
			s, count, u16 := string(text), units.CodePoints(text), units.UTF16Len(text)
			ns := measure(func() { c.f(text, s, count, u16) })
			if c.perOct {
				ns /= float64(len(text))
			}
			if ns > worst {
				worst, worstShape = ns, name
			}
		}
		unit := "ns an octet"
		if !c.perOct {
			unit = "ns a call"
		}
		limit := readme[c.name]
		fmt.Printf("%-16s dearest %-18s %8.2f %s (README %v)\n", c.name, strings.TrimSuffix(worstShape, " run")+"", worst, unit, limit)
		if worst > 2*limit {
			fmt.Printf("  FAIL: dearer than twice the README's figure\n")
			failed = true
		}
	}
	name := measure(func() { s, _ := units.CodePointName(0x10FFFF); sink += len(s) })
	fmt.Printf("%-16s %8.2f ns a call (README %v)\n", "CodePointName", name, readme["CodePointName (a call)"])
	if name > 2*readme["CodePointName (a call)"] {
		fmt.Println("  FAIL: dearer than twice the README's figure")
		failed = true
	}
	if failed {
		os.Exit(1)
	}
}
