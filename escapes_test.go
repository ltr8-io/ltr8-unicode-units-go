package units_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	units "ltr8.io/unicode-units"
)

// hubEscapes reads the hub's table of the escape set from its README, as the contract states it,
// by a reading of its own: the script that writes the table is another, and a fault in one is seen
// by the other.
func hubEscapes(t *testing.T) func(rune) bool {
	t.Helper()
	dir := hubDirectory(t, "ltr8-unicode-units", "LTR8_HUB_UNICODE_UNITS")
	raw, err := os.ReadFile(filepath.Join(dir, "conformance", "cases", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, table, ok := strings.Cut(string(raw), "| Escaped | What they are |\n|---|---|\n")
	if !ok {
		t.Fatal("the hub's README holds no table of escapes")
	}
	var set [0x110000]bool
	found := 0
	for line := range strings.Lines(table) {
		if !strings.HasPrefix(line, "|") {
			break
		}
		cell := strings.Split(line, "|")[1]
		for _, m := range regexp.MustCompile(`U\+([0-9A-F]+)(?: to U\+([0-9A-F]+))?`).FindAllStringSubmatch(cell, -1) {
			low, _ := strconv.ParseInt(m[1], 16, 32)
			high := low
			if m[2] != "" {
				high, _ = strconv.ParseInt(m[2], 16, 32)
			}
			for r := low; r <= high; r++ {
				set[r] = true
				found++
			}
		}
	}
	if found < 1000 {
		t.Fatalf("the table holds %d code points", found)
	}
	return func(r rune) bool { return set[r] }
}

// Every code point is escaped where the hub's table says, as the form the contract gives, and is
// written as itself where it does not. A surrogate has no string, so the internal test holds it.
func TestEveryCodePointIsEscapedWhereTheHubsSetSays(t *testing.T) {
	in := hubEscapes(t)
	escaped := 0
	for r := rune(0); r <= 0x10FFFF; r++ {
		if 0xD800 <= r && r <= 0xDFFF {
			continue
		}
		want := string(r)
		if in(r) {
			want = `\u` + strings.ToUpper(strconv.FormatInt(int64(r)+0x10000, 16)[1:])
			if r > 0xFFFF {
				want = `\u{` + strings.ToUpper(strconv.FormatInt(int64(r), 16)) + `}`
			}
			escaped++
		}
		if got := units.Escape(string(r)); got != want {
			t.Fatalf("Escape(%U) is %q, want %q", r, got, want)
		}
		if got := units.EscapeBytes([]byte(string(r))); got != want {
			t.Fatalf("EscapeBytes(%U) is %q, want %q", r, got, want)
		}
		if got := units.Quote(string(r)); got != `"`+want+`"` {
			t.Fatalf("Quote(%U) is %q", r, got)
		}
	}
	// The set is 6,323 code points, 2,048 of them surrogates that no string holds. A moved pin that
	// changes it shows here.
	if escaped != 4275 {
		t.Fatalf("%d code points are escaped, want 4,275 and the 2,048 surrogates", escaped)
	}
}

// The quotation keeps 40 code points, each escaped or as itself, then three dots where more follow
// and nothing where none does. Each count of the edge is asked, with an escape at the edge.
func TestAQuotationShowsFortyCodePointsAndDotsWhereMoreFollow(t *testing.T) {
	for n := 0; n <= 43; n++ {
		for name, unit := range map[string]struct{ in, out string }{
			"ascii":   {"a", "a"},
			"escaped": {"\x00", `\u0000`},
			"quote":   {"\"", "\\u0022"},
			"beyond":  {"\U000E0020", `\u{E0020}`},
			"wide":    {"\u20ac", "\u20ac"},
		} {
			text := strings.Repeat(unit.in, n)
			want := `"` + strings.Repeat(unit.out, min(n, 40))
			if n > 40 {
				want += "..."
			}
			want += `"`
			if got := units.Quote(text); got != want {
				t.Errorf("%s x %d: %q, want %q", name, n, got, want)
			}
			if got := units.QuoteBytes([]byte(text)); got != want {
				t.Errorf("%s x %d, bytes: %q, want %q", name, n, got, want)
			}
			if got, want := units.Escape(text), strings.Repeat(unit.out, n); got != want {
				t.Errorf("%s x %d, escaped: %q, want %q", name, n, got, want)
			}
		}
	}
}

// Octets that are no UTF-8 are quoted as the text a decoder makes, each maximal subpart one U+FFFD
// that counts one toward the 40 and is written as itself.
func TestOctetsThatAreNoUTF8AreQuotedAsTheirSubparts(t *testing.T) {
	for _, tc := range []struct{ in, out string }{
		{"\xe2\x82A", "\ufffdA"},
		{"\xed\xa0\x80", "\ufffd\ufffd\ufffd"},
		{"\xf0\x80\x80\x80", "\ufffd\ufffd\ufffd\ufffd"},
		{"a\xffb\xc0\xaf", "a\ufffdb\ufffd\ufffd"},
		{"\xf0\x9f\x98", "\ufffd"},
	} {
		if got := units.Escape(tc.in); got != tc.out {
			t.Errorf("Escape(%q) is %q, want %q", tc.in, got, tc.out)
		}
		if got := units.QuoteBytes([]byte(tc.in)); got != `"`+tc.out+`"` {
			t.Errorf("QuoteBytes(%q) is %q", tc.in, got)
		}
	}
	text := strings.Repeat("\xff", 41)
	if got, want := units.Quote(text), `"`+strings.Repeat("\ufffd", 40)+`..."`; got != want {
		t.Errorf("41 faults quoted %q, want %q", got, want)
	}
}

// A code point's name is U+ and at least four upper-case digits, and what is no code point is
// refused with the one error.
func TestACodePointsName(t *testing.T) {
	for cp, want := range map[rune]string{
		0: "U+0000", 0x41: "U+0041", 0xFFF: "U+0FFF", 0xFFFF: "U+FFFF", 0x10000: "U+10000",
		0x1F600: "U+1F600", 0xD800: "U+D800", 0x10FFFF: "U+10FFFF",
	} {
		if got, err := units.CodePointName(cp); err != nil || got != want {
			t.Errorf("CodePointName(%#x) is %q, %v, want %q", cp, got, err, want)
		}
	}
	for _, cp := range []rune{-1, 0x110000, -1 << 31, 1<<31 - 1} {
		if got, err := units.CodePointName(cp); err != units.ErrOutOfRange || got != "" {
			t.Errorf("CodePointName(%#x) is %q, %v, want ErrOutOfRange", cp, got, err)
		}
	}
}
