package units_test

import (
	"bytes"
	"encoding/json"
	"testing"
	"unicode/utf8"

	units "ltr8.io/unicode-units"
)

// What the README says of Go's own reads is run here, each claim by a call, and not remembered.

// utf8.RuneCountInString, a range over a string and []rune count one code point for each octet
// that is no UTF-8, where the suite counts one for each maximal subpart.
func TestGoCountsOneForEachBadOctet(t *testing.T) {
	const text = "\xe2\x82A"
	if got := utf8.RuneCountInString(text); got != 3 {
		t.Errorf("RuneCountInString counts %d", got)
	}
	ranged := 0
	for range text {
		ranged++
	}
	if ranged != 3 || len([]rune(text)) != 3 {
		t.Errorf("a range counts %d, and []rune %d", ranged, len([]rune(text)))
	}
	if got := units.CodePointsInString(text); got != 2 {
		t.Errorf("CodePointsInString counts %d", got)
	}
}

// utf8.DecodeRune gives a width of 1 at every fault, so it names no maximal subpart.
func TestGoDecodesAFaultOneOctetAtATime(t *testing.T) {
	for _, text := range []string{"\xe2\x82A", "\xf0\x9f\x98", "\xed\xa0\x80"} {
		if r, w := utf8.DecodeRuneInString(text); r != utf8.RuneError || w != 1 {
			t.Errorf("DecodeRuneInString(%q) is %U, %d", text, r, w)
		}
	}
	// And it gives a width of 3 for the character U+FFFD itself, which is UTF-8.
	if r, w := utf8.DecodeRuneInString("\xef\xbf\xbd"); r != utf8.RuneError || w != 3 {
		t.Errorf("DecodeRuneInString of U+FFFD is %U, %d", r, w)
	}
}

// Go's own verdict is the library's, on every text of the samples, so that the README may name
// utf8.Valid where a caller needs the verdict alone.
func TestGoValidIsTheLibrarysVerdict(t *testing.T) {
	for _, text := range samples() {
		if utf8.ValidString(text) != (units.CheckString(text) == nil) {
			t.Errorf("%q: utf8.ValidString and CheckString differ", text)
		}
	}
}

// encoding/json, as v1, gives U+FFFD for an octet that is no UTF-8, so a text that a caller
// unmarshals reaches this library as another text than the one that was written.
func TestJSONGivesUFFFDForOctetsThatAreNoUTF8(t *testing.T) {
	var got string
	if err := json.Unmarshal([]byte("\"a\xffb\""), &got); err != nil || got != "a\xef\xbf\xbdb" {
		t.Errorf("Unmarshal gave %q, %v", got, err)
	}
	if units.CheckString(got) != nil {
		t.Error("what json gave is not UTF-8")
	}
}

// bytes.ToValidUTF8 writes one replacement for a run of bad octets of any length, so it is no count
// of maximal subparts either.
func TestGoReplacesARunOfBadOctetsWithOne(t *testing.T) {
	got := bytes.ToValidUTF8([]byte("a\xff\xff\xffb"), []byte("\xef\xbf\xbd"))
	if string(got) != "a\xef\xbf\xbdb" || units.CodePoints([]byte("a\xff\xff\xffb")) != 5 {
		t.Errorf("ToValidUTF8 gave %q", got)
	}
}
