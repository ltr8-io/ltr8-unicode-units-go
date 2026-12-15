package units

import "strconv"

// A Reason is why octets are no UTF-8: which check of Table 3-7 of the Unicode Standard, section
// 3.9, the first sequence that is refused fails first. The names are the same in every port of
// the library.
type Reason int

const (
	// InvalidStart is an octet that begins no sequence: 80 to BF, which only continue one, C0, C1,
	// or F5 to FF.
	InvalidStart Reason = iota + 1
	// InvalidContinuation is an octet after the first that is outside the range the table gives it
	// there: not 80 to BF, or after E0, ED, F0 or F4 outside that octet's narrower range.
	InvalidContinuation
	// Truncated is the octets ending inside a sequence whose octets so far the table admits.
	Truncated
)

// String is the reason's name as every port spells it: INVALID_START, INVALID_CONTINUATION or
// TRUNCATED.
func (r Reason) String() string {
	switch r {
	case InvalidStart:
		return "INVALID_START"
	case InvalidContinuation:
		return "INVALID_CONTINUATION"
	case Truncated:
		return "TRUNCATED"
	}
	return "Reason(" + strconv.Itoa(int(r)) + ")"
}

// A SyntaxError is the refusal of octets that are no UTF-8. Check and CheckString return a
// *SyntaxError, which errors.As finds.
//
// It holds the reason, where the first sequence that is refused begins, and the octets of that
// sequence's maximal subpart, and nothing of the text, so that its message is safe to log.
type SyntaxError struct {
	// Reason is why the sequence is refused.
	Reason Reason
	// Index is the octet where the sequence begins, counted from the start of the octets given.
	Index int
	// Length is the octets of the sequence's maximal subpart, from 1 to 3: the octets that
	// section 3.9 replaces with one U+FFFD.
	Length int
}

// Error is the message: the reason, the index and the length, and no octet of the text.
func (e *SyntaxError) Error() string {
	return "units: octets are not UTF-8: " + e.Reason.String() + " at octet " + strconv.Itoa(e.Index) +
		", a maximal subpart of length " + strconv.Itoa(e.Length)
}

// rangeError is what ErrOutOfRange is. The library returns its own value, so that a caller who
// assigns another to ErrOutOfRange changes what the library answers for nobody.
type rangeError struct{}

func (*rangeError) Error() string { return "units: OUT_OF_RANGE" }

var outOfRange error = &rangeError{}

// ErrOutOfRange is what an index below 0 or past the end of its text is refused with, and a value
// that is no code point: the reason OUT_OF_RANGE, which has no position. It is found by errors.Is.
var ErrOutOfRange = outOfRange
