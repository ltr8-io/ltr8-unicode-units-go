//go:build !race

// The race detector changes what the allocator does with a small object, which these counts are
// of, so they are of the build without it; every other test runs under it.

package units_test

import (
	"runtime"
	"strconv"
	"strings"
	"testing"

	units "ltr8.io/unicode-units"
)

// measure is the allocations and the bytes of one call of f, by the runtime's own counts over many
// turns. The test runs on one goroutine, and nothing else of it allocates.
func measure(f func()) (allocs, bytes uint64) {
	const turns = 200
	f()
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for range turns {
		f()
	}
	runtime.ReadMemStats(&after)
	return (after.Mallocs - before.Mallocs) / turns, (after.TotalAlloc - before.TotalAlloc) / turns
}

// A count, a bound, an index and a verdict allocate nothing, of text that is UTF-8 or is not, and
// of a text that is refused as well as of one that is accepted.
func TestWhatTheLibraryReadsAllocatesNothing(t *testing.T) {
	good := strings.Repeat("a\u00e9\u20ac\U0001F600", 100)
	bad := good + "\xe2\x82"
	badBytes, goodBytes := []byte(bad), []byte(good)
	for name, f := range map[string]func(){
		"CodePoints":               func() { sinkInt = units.CodePoints(badBytes) },
		"CodePointsInString":       func() { sinkInt = units.CodePointsInString(bad) },
		"UTF16Len":                 func() { sinkInt = units.UTF16Len(badBytes) },
		"UTF16LenInString":         func() { sinkInt = units.UTF16LenInString(bad) },
		"LongerThanCodePoints":     func() { sinkBool = units.LongerThanCodePoints(bad, 100) },
		"LongerThanCodePointsB":    func() { sinkBool = units.LongerThanCodePointsBytes(badBytes, 399) },
		"ShorterThanCodePoints":    func() { sinkBool = units.ShorterThanCodePoints(bad, 100) },
		"ShorterThanCodePointsB":   func() { sinkBool = units.ShorterThanCodePointsBytes(badBytes, 401) },
		"Check, accepted":          func() { sinkBool = units.Check(goodBytes) != nil },
		"CheckString, accepted":    func() { sinkBool = units.CheckString(good) != nil },
		"UTF16Index":               func() { sinkInt, _ = units.UTF16Index(bad, 150) },
		"UTF16Index, out of range": func() { _, sinkErr = units.UTF16Index(bad, 1<<30) },
		"CodePointIndexOfUTF16":    func() { sinkInt, _ = units.CodePointIndexOfUTF16(bad, 150) },
		"ByteIndex":                func() { sinkInt, _ = units.ByteIndex(badBytes, 150) },
		"ByteIndexInString":        func() { sinkInt, _ = units.ByteIndexInString(bad, 150) },
		"CodePointIndex":           func() { sinkInt, _ = units.CodePointIndex(badBytes, 150) },
		"CodePointIndexInString":   func() { sinkInt, _ = units.CodePointIndexInString(bad, 150) },
		"CodePointIndex, range":    func() { _, sinkErr = units.CodePointIndex(badBytes, -1) },
		"CodePointName, no point":  func() { _, sinkErr = units.CodePointName(-1) },
	} {
		if allocs, bytes := measure(f); allocs != 0 || bytes != 0 {
			t.Errorf("%s allocates %d times, %d bytes", name, allocs, bytes)
		}
	}
}

// errorBytes is three ints, rounded up to the allocator's size class: 24 where an int has 64
// bits and 16 where it has 32.
var errorBytes = map[int]uint64{64: 24, 32: 16}[strconv.IntSize]

// A refused decode allocates the error and nothing it does not use: one *SyntaxError of three
// ints, whether the fault is the first octet or the last of a long text, and it holds
// nothing of the text.
func TestARefusedDecodeAllocatesTheErrorAlone(t *testing.T) {
	long := []byte(strings.Repeat("a", 1<<16) + "\x80")
	// The call alone, on texts made before: exactly the error.
	short, firstBad := []byte("ab\xe0\x80"), append([]byte("\xff"), long...)
	for name, f := range map[string]func(){
		"a short text":           func() { sinkErr = units.Check(short) },
		"the fault is the last":  func() { sinkErr = units.Check(long) },
		"the fault is the first": func() { sinkErr = units.Check(firstBad) },
		"a string":               func() { sinkErr = units.CheckString(string(long[:0]) + "\xe2\x82") },
	} {
		if allocs, bytes := measure(f); allocs != 1 || bytes != errorBytes {
			t.Errorf("a refusal, %s, allocates %d times, %d bytes, want 1 and %d", name, allocs, bytes, errorBytes)
		}
	}
}

// A quotation, an escape and a name allocate once, at the size they keep, which Go's allocator
// rounds up to its size class, and the test holds it to that class exactly: a quotation of 33
// octets takes 48, and one of 9 takes 16. An escape is at most six octets for each octet read, at
// U+0000, and a quotation at most 365 octets, whatever the text.
func TestWhatTheLibraryWritesAllocatesOnceAtItsSize(t *testing.T) {
	for _, tc := range []struct {
		name string
		text string
		out  int // The octets of the answer.
		call func(string) string
	}{
		{"Escape of nothing to escape", strings.Repeat("a", 5000), 5000, units.Escape},
		{"Escape of U+0000", strings.Repeat("\x00", 1000), 6000, units.Escape},
		{"Escape of U+E0020", strings.Repeat("\U000E0020", 1000), 9000, units.Escape},
		{"Escape of faults", strings.Repeat("\xff", 1000), 3000, units.Escape},
		{"Escape of the empty text", "", 0, units.Escape},
		{"Quote of 40 controls", strings.Repeat("\x00", 40), 2 + 40*6, units.Quote},
		{"Quote of a long text of controls", strings.Repeat("\x00", 10000), 2 + 40*6 + 3, units.Quote},
		{"Quote of the dearest", strings.Repeat("\U000E0020", 100), 2 + 40*9 + 3, units.Quote},
		// Sizes near a class of the allocator, where a size short by the dots or by one octet makes
		// a second allocation.
		{"Escape of 65 octets", strings.Repeat("a", 65), 65, units.Escape},
		{"Quote of 41 with four escapes", strings.Repeat("\x00", 4) + strings.Repeat("a", 37),
			2 + 4*6 + 36 + 3, units.Quote},
		// A small size takes the next class: 48 for 33 octets, 16 for 9.
		{"Quote of 33 octets", strings.Repeat("a", 31), 33, units.Quote},
		{"Quote of 9 octets", strings.Repeat("a", 7), 9, units.Quote},
		{"Quote of nothing", "", 2, units.Quote},
	} {
		var got string
		allocs, bytes := measure(func() { got = tc.call(tc.text) })
		if len(got) != tc.out {
			t.Errorf("%s: %d octets, want %d", tc.name, len(got), tc.out)
		}
		if tc.out == 0 {
			if allocs != 0 {
				t.Errorf("%s: allocates %d times", tc.name, allocs)
			}
			continue
		}
		// The bytes are those that Go allocates for a builder grown to exactly the answer's
		// length: the size class it rounds that up to, and no more, so a buffer grown past the
		// answer shows.
		_, class := measure(func() {
			var b strings.Builder
			b.Grow(tc.out)
			sinkInt = b.Cap()
		})
		if allocs != 1 || bytes != class || class < uint64(tc.out) {
			t.Errorf("%s: %d allocations of %d bytes, want 1 of %d, the class of %d", tc.name, allocs, bytes,
				class, tc.out)
		}
	}
	if allocs, bytes := measure(func() { sinkString, _ = units.CodePointName(0x1F600) }); allocs != 1 || bytes != 8 {
		t.Errorf("CodePointName allocates %d times, %d bytes, want 1 and 8", allocs, bytes)
	}
}
