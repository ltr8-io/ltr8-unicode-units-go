package units_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	units "ltr8.io/unicode-units"
)

// Each message is compared whole, for each reason and for the error of a range, after characters
// beyond ASCII and from a range that starts past 0: the index counts the octets of what is read,
// from its start. A refusal holds the reason, the index and the length, and nothing of the text.
func TestEachRefusalSaysWhatAndWhere(t *testing.T) {
	prefix := "h\u00e9\u20ac\U0001F600" // 1 + 2 + 3 + 4 = 10 octets
	for _, tc := range []struct {
		name, octets, message string
		reason                units.Reason
		index, length         int
	}{
		{"an octet that begins nothing", prefix + "\x80z", "units: octets are not UTF-8: INVALID_START at octet 10, a maximal subpart of length 1", units.InvalidStart, 10, 1},
		{"an overlong start", prefix + "\xc0\xaf", "units: octets are not UTF-8: INVALID_START at octet 10, a maximal subpart of length 1", units.InvalidStart, 10, 1},
		{"past the last", prefix + "\xf5\x80\x80\x80", "units: octets are not UTF-8: INVALID_START at octet 10, a maximal subpart of length 1", units.InvalidStart, 10, 1},
		{"a continuation that is not", prefix + "\xe2\x82A", "units: octets are not UTF-8: INVALID_CONTINUATION at octet 10, a maximal subpart of length 2", units.InvalidContinuation, 10, 2},
		{"an encoded surrogate", prefix + "\xed\xa0\x80", "units: octets are not UTF-8: INVALID_CONTINUATION at octet 10, a maximal subpart of length 1", units.InvalidContinuation, 10, 1},
		{"a value past the last", prefix + "\xf4\x90\x80\x80", "units: octets are not UTF-8: INVALID_CONTINUATION at octet 10, a maximal subpart of length 1", units.InvalidContinuation, 10, 1},
		{"octets that end inside", prefix + "\xf0\x9f\x98", "units: octets are not UTF-8: TRUNCATED at octet 10, a maximal subpart of length 3", units.Truncated, 10, 3},
		{"the first octet", "\xe0\x80", "units: octets are not UTF-8: INVALID_CONTINUATION at octet 0, a maximal subpart of length 1", units.InvalidContinuation, 0, 1},
	} {
		// The octets are a range of a larger text, as a slice of it, so that the index is the
		// range's.
		whole := []byte("\xe2\x82" + tc.octets + "\x80\x80")
		window := whole[2 : 2+len(tc.octets)]
		for name, err := range map[string]error{
			"Check": units.Check(window), "CheckString": units.CheckString(string(window)),
		} {
			refusal, ok := err.(*units.SyntaxError)
			if !ok {
				t.Errorf("%s, %s: got %T %v", tc.name, name, err, err)
				continue
			}
			if refusal.Error() != tc.message || refusal.Reason != tc.reason || refusal.Index != tc.index ||
				refusal.Length != tc.length {
				t.Errorf("%s, %s: %q, %+v", tc.name, name, refusal.Error(), *refusal)
			}
			// Whatever way it is printed, it holds no octet of the text.
			for verb, got := range map[string]string{
				"%v": fmt.Sprintf("%v", err), "%s": fmt.Sprintf("%s", err), "%+v": fmt.Sprintf("%+v", err),
				"%q": fmt.Sprintf("%q", err), "%#v": fmt.Sprintf("%#v", err),
			} {
				want := map[string]string{
					"%v": tc.message, "%s": tc.message, "%+v": tc.message, "%q": fmt.Sprintf("%q", tc.message),
					"%#v": fmt.Sprintf("&units.SyntaxError{Reason:%d, Index:%d, Length:%d}", tc.reason, tc.index, tc.length),
				}[verb]
				if got != want {
					t.Errorf("%s, %s %s: %q, want %q", tc.name, name, verb, got, want)
				}
			}
		}
	}
}

// The error of an index and of a value that is no code point is one error, with its one message.
func TestOutOfRangeSaysSo(t *testing.T) {
	if got, want := units.ErrOutOfRange.Error(), "units: OUT_OF_RANGE"; got != want {
		t.Errorf("the message is %q, want %q", got, want)
	}
	_, err := units.CodePointName(0x110000)
	if err != units.ErrOutOfRange || !errors.Is(err, units.ErrOutOfRange) {
		t.Errorf("CodePointName answers %v", err)
	}
	if fmt.Sprintf("%v|%+v|%q", err, err, err) != `units: OUT_OF_RANGE|units: OUT_OF_RANGE|"units: OUT_OF_RANGE"` {
		t.Errorf("printed as %v|%+v|%q", err, err, err)
	}
}

// ErrOutOfRange is a constant: a caller cannot assign it, and every function that refuses with it
// answers that constant, found by errors.Is and by ==, with the message that is its reason. A
// variable of the type would not compile here, and the assignment that would is no source.
func TestErrOutOfRangeIsAConstantEveryRefusalAnswers(t *testing.T) {
	const same = units.ErrOutOfRange // Compiles only where it is a constant.
	asks := map[string]func() error{
		"CodePointName":          func() error { _, err := units.CodePointName(-1); return err },
		"UTF16Index":             func() error { _, err := units.UTF16Index("a", -1); return err },
		"CodePointIndexOfUTF16":  func() error { _, err := units.CodePointIndexOfUTF16("a", 9); return err },
		"ByteIndex":              func() error { _, err := units.ByteIndex([]byte("a"), 9); return err },
		"ByteIndexInString":      func() error { _, err := units.ByteIndexInString("a", -1); return err },
		"CodePointIndex":         func() error { _, err := units.CodePointIndex([]byte("a"), 9); return err },
		"CodePointIndexInString": func() error { _, err := units.CodePointIndexInString("a", -1); return err },
	}
	for name, ask := range asks {
		err := ask()
		if err == nil || err.Error() != "units: OUT_OF_RANGE" || err != error(same) || !errors.Is(err, same) {
			t.Errorf("%s answers %v, not ErrOutOfRange", name, err)
		}
		if errors.Unwrap(err) != nil {
			t.Errorf("%s answers an error that wraps another", name)
		}
	}
	if errors.Is(errors.New("units: OUT_OF_RANGE"), same) {
		t.Error("another error with the words is ErrOutOfRange")
	}
}

// The names of the reasons are those of every port, and a Reason that is none names its number.
func TestTheNamesOfTheReasons(t *testing.T) {
	for reason, want := range map[units.Reason]string{
		units.InvalidStart: "INVALID_START", units.InvalidContinuation: "INVALID_CONTINUATION",
		units.Truncated: "TRUNCATED", 0: "Reason(0)", 4: "Reason(4)", -1: "Reason(-1)",
	} {
		if got := reason.String(); got != want {
			t.Errorf("Reason(%d) is %q, want %q", int(reason), got, want)
		}
		if got := fmt.Sprint(reason); got != want {
			t.Errorf("Reason(%d) prints %q, want %q", int(reason), got, want)
		}
	}
	if strings.Contains(units.Truncated.String(), " ") {
		t.Error("a name holds a space")
	}
}
