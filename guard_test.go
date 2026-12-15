//go:build darwin || linux

package units_test

import (
	"fmt"
	"runtime/debug"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"unsafe"

	units "ltr8.io/unicode-units"
)

// placed makes the text so that only its first k octets can be read: they end where a page begins
// that a read faults on. A string's length is in its header, so a judgement by the length alone
// reads nothing, and a read of an octet at k or past it is a fault.
func placed(t *testing.T, text string, k int) (string, []byte) {
	t.Helper()
	page := syscall.Getpagesize()
	readable := (k + page - 1) / page * page
	guard := (max(len(text)-k, 1) + page - 1) / page * page
	mem, err := syscall.Mmap(-1, 0, readable+guard, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_ANON|syscall.MAP_PRIVATE)
	if err != nil {
		// A skip is not seen in the log, and nothing else holds the rule.
		t.Fatalf("no memory to map: %v", err)
	}
	t.Cleanup(func() { _ = syscall.Munmap(mem) })
	start := readable - k
	copy(mem[start:], text)
	if err := syscall.Mprotect(mem[readable:], syscall.PROT_NONE); err != nil {
		t.Fatalf("no memory to guard: %v", err)
	}
	if len(text) == 0 {
		return "", []byte{}
	}
	return unsafe.String(&mem[start], len(text)), unsafe.Slice(&mem[start], len(text))
}

// faults is whether f faults.
func faults(f func()) (faulted bool) {
	defer func() { faulted = recover() != nil }()
	f()
	return false
}

// extent is how many of the first octets of the text a read has to be able to read: the least k
// for which the call, given the string and the bytes with only k octets readable, does not fault.
// A read that needs octet j needs k > j, so the extent is one past the furthest octet read. The
// answers of the call are compared with those on the text in ordinary memory, and the call is
// asked of the string and of the bytes in turn.
func extent(t *testing.T, text string, call func(s string, b []byte) string) int {
	t.Helper()
	debug.SetPanicOnFault(true)
	defer debug.SetPanicOnFault(false)
	want := call(text, []byte(text))
	works := func(k int) bool {
		s, b := placed(t, text, k)
		var got string
		if faults(func() { got = call(s, b) }) {
			return false
		}
		if got != want {
			t.Fatalf("with %d of %d octets readable, the call answers %s, and %s on all of them", k, len(text), got, want)
		}
		return true
	}
	lo, hi := 0, len(text) // hi works; below lo does not.
	for lo < hi {
		mid := (lo + hi) / 2
		if works(mid) {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	return lo
}

// The guard holds: a read of an octet past the readable ones faults, and one within does not, so
// that the tests below can fail. A call that reads one octet has the extent that says so.
func TestTheGuardHoldsWhereATextIsReadPast(t *testing.T) {
	text := strings.Repeat("a", 100)
	for _, j := range []int{0, 1, 50, 99} {
		got := extent(t, text, func(s string, b []byte) string { return fmt.Sprint(s[j], b[j]) })
		if got != j+1 {
			t.Errorf("a read of octet %d has the extent %d", j, got)
		}
	}
	if got := extent(t, text, func(s string, b []byte) string { return fmt.Sprint(len(s), len(b)) }); got != 0 {
		t.Errorf("a read of the length alone has the extent %d", got)
	}
	if got := extent(t, text, func(s string, b []byte) string { return fmt.Sprint(units.CodePointsInString(s)) }); got != 100 {
		t.Errorf("a count of the string has the extent %d", got)
	}
}

// texts are what the reads are asked of: ASCII, each width, faults of each kind, and a mix.
var guardTexts = []string{
	strings.Repeat("a", 90),
	strings.Repeat("\u00e9", 50) + strings.Repeat("\u20ac", 30) + strings.Repeat("\U0001F600", 20),
	"ab\xe2\x82Acd\xf0\x9f\x98xy\xed\xa0\x80z\xc0\xaf\xf5\x80\x80\x80\xf4\x90\x80\x80tail\xe2\x82",
	strings.Repeat("\xe0\x80", 60),
	"ab\x80cdefgh",
	// A fault early in a long text, and one after a run that the host reads a word at a time.
	"ab\x80" + strings.Repeat("c", 200),
	strings.Repeat("a", 25) + "\xff" + strings.Repeat("a", 200),
	strings.Repeat("\u00e9", 40) + "\xe2\x82" + strings.Repeat("a", 200),
	"ab\xc0cdefgh",
	"ab\xc1cdefgh",
	"ab\xf5cdefgh",
	"ab\xffcdefgh",
	"ab\xf8\x80\x80\x80\x80cdefgh",
	"\x80cdefgh",
	"h\u00e9llo \u20ac \U0001F600 \x00\u2028\u202e end of the text that is longer than forty code points",
}

// each is a read that asks the string and the bytes, and where the model says how far it reads.
type guardRead struct {
	name   string
	call   func(s string, b []byte, n int64) string
	params func(count int) []int64
	// reads is the octets that the read at n has to be able to read.
	reads func(m model, length int, n int64) int
}

func around(count int) []int64 {
	var out []int64
	for n := -2; n <= count+2; n++ {
		out = append(out, int64(n))
	}
	return append(out, 1<<31-1, 1<<31, 1<<53-1, -(1<<53 - 1))
}

// readTo is the octets that a read of the first k code points needs: up to their end, and one
// more where the last of them is a maximal subpart that ends at an octet that is no continuation,
// which has to be read to know it.
func readTo(m model, length int, k int64) int {
	if k <= 0 {
		return 0
	}
	if k >= int64(len(m.starts)) {
		return length
	}
	return m.starts[k] + m.peeks[k-1]
}

// readThrough is the octets that a read of the code point that holds octet i needs.
func readThrough(m model, length, i int) int {
	for k := len(m.starts) - 1; k >= 0; k-- {
		if m.starts[k] <= i {
			return readTo(m, length, int64(k+1))
		}
	}
	return length
}

var guardReads = []guardRead{
	{"LongerThanCodePoints", func(s string, b []byte, n int64) string {
		return fmt.Sprint(units.LongerThanCodePoints(s, n), units.LongerThanCodePointsBytes(b, n))
	}, around, func(m model, length int, n int64) int {
		switch {
		case n < 0, int64(length) <= n, (int64(length)+3)/4 > n:
			return 0 // The length settles it.
		}
		return readTo(m, length, n)
	}},
	{"ShorterThanCodePoints", func(s string, b []byte, n int64) string {
		return fmt.Sprint(units.ShorterThanCodePoints(s, n), units.ShorterThanCodePointsBytes(b, n))
	}, around, func(m model, length int, n int64) int {
		switch {
		case n <= 0, int64(length) < n, (int64(length)+3)/4 >= n:
			return 0
		}
		return readTo(m, length, n-1)
	}},
	{"UTF16Index", func(s string, b []byte, n int64) string {
		u, err := units.UTF16Index(s, int(n))
		return fmt.Sprint(u, err)
	}, around, func(m model, length int, n int64) int {
		if n < 0 {
			return 0
		}
		return readTo(m, length, n)
	}},
	{"ByteIndex", func(s string, b []byte, n int64) string {
		i, err := units.ByteIndex(b, int(n))
		j, err2 := units.ByteIndexInString(s, int(n))
		return fmt.Sprint(i, err, j, err2)
	}, around, func(m model, length int, n int64) int {
		if n < 0 {
			return 0
		}
		return readTo(m, length, n)
	}},
	{"CodePointIndex", func(s string, b []byte, n int64) string {
		i, err := units.CodePointIndex(b, int(n))
		j, err2 := units.CodePointIndexInString(s, int(n))
		return fmt.Sprint(i, err, j, err2)
	}, func(count int) []int64 { return nil }, nil},
}

func TestAReadReadsNoFurtherThanItsAnswerNeeds(t *testing.T) {
	for _, text := range guardTexts {
		m := modelOf([]byte(text))
		for _, r := range guardReads {
			params := r.params(len(m.starts))
			if r.name == "CodePointIndex" {
				params = nil
				for i := -1; i <= len(text)+1; i++ {
					params = append(params, int64(i))
				}
			}
			for _, n := range params {
				// An index is an int, which a 32-bit platform cannot hold these in.
				if strings.Contains(r.name, "Index") && int64(int(n)) != n {
					continue
				}
				want := 0
				switch r.name {
				case "CodePointIndex":
					switch {
					case n < 0 || n > int64(len(text)):
						want = 0
					case n == int64(len(text)):
						want = len(text)
					default:
						want = readThrough(m, len(text), int(n))
					}
				default:
					want = r.reads(m, len(text), n)
				}
				got := extent(t, text, func(s string, b []byte) string { return r.call(s, b, n) })
				if got != want {
					t.Errorf("%s(%.60q, %d) reads %d octets, want %d", r.name, text, n, got, want)
				}
			}
		}
	}
}

// A quotation reads the first 40 code points and no octet of the next, whatever the text.
func TestAQuotationReadsFortyCodePointsAndNoMore(t *testing.T) {
	for _, text := range guardTexts {
		m := modelOf([]byte(text))
		want := len(text)
		if len(m.starts) > 40 {
			want = readTo(m, len(text), 40)
		}
		got := extent(t, text, func(s string, b []byte) string { return units.Quote(s) + units.QuoteBytes(b) })
		if got != want {
			t.Errorf("Quote(%.60q) reads %d octets, want %d", text, got, want)
		}
	}
}

// A refusal of the library's own scan reads as far as the octet that refuses: the last of the
// subpart, and the one after it that is not a continuation, and for an octet that begins no
// sequence that octet alone. Octets after that are never read, so a text that is refused early
// costs nothing of the rest. Check asks the host first, which reads ahead of a fault, so what is
// held here is the scan that Check goes on to.
func TestACheckReadsNoFurtherThanItsFault(t *testing.T) {
	for _, text := range guardTexts {
		m := modelOf([]byte(text))
		want := len(text)
		if f := m.first; f != nil {
			switch f.Reason {
			case units.InvalidStart:
				want = f.Index + 1
			case units.InvalidContinuation:
				want = f.Index + f.Length + 1
			}
		}
		got := extent(t, text, func(s string, b []byte) string {
			return fmt.Sprint(units.ScanCheckString(s), units.ScanCheck(b))
		})
		if got != want {
			t.Errorf("Check(%.60q) reads %d octets, want %d", text, got, want)
		}
	}
}

// The public Check asks the host first, and the host reads ahead of a fault: its loop over ASCII
// reads four words at a time. So Check reads the scan's extent and no more than four words past it,
// and a refusal never reads the rest of a long text. A Check that read to the end, or asked the
// host about the whole of the text before the scan, would read it all.
func TestACheckReadsNoMoreThanFourWordsPastItsFault(t *testing.T) {
	const word = strconv.IntSize / 8
	for _, text := range guardTexts {
		scan := extent(t, text, func(s string, b []byte) string {
			return fmt.Sprint(units.ScanCheckString(s), units.ScanCheck(b))
		})
		got := extent(t, text, func(s string, b []byte) string {
			return fmt.Sprint(units.CheckString(s), units.Check(b))
		})
		if limit := min(len(text), scan+4*word); got < scan || got > limit {
			t.Errorf("Check(%.60q) reads %d octets, want %d to %d", text, got, scan, limit)
		}
		// A text that is UTF-8 is read to its end, by the host.
		if m := modelOf([]byte(text)); m.first == nil && got != len(text) {
			t.Errorf("Check(%.60q) of UTF-8 reads %d of %d octets", text, got, len(text))
		}
	}
}

// The count of the whole and the escape of the whole read every octet: a text is judged by what is
// in it.
func TestACountReadsEveryOctet(t *testing.T) {
	for _, text := range guardTexts {
		for name, call := range map[string]func(s string, b []byte) string{
			"CodePoints": func(s string, b []byte) string { return fmt.Sprint(units.CodePointsInString(s), units.CodePoints(b)) },
			"UTF16Len":   func(s string, b []byte) string { return fmt.Sprint(units.UTF16LenInString(s), units.UTF16Len(b)) },
			"Escape":     func(s string, b []byte) string { return units.Escape(s) + units.EscapeBytes(b) },
		} {
			if got := extent(t, text, call); got != len(text) {
				t.Errorf("%s(%.60q) reads %d octets of %d", name, text, got, len(text))
			}
		}
	}
}

// An index of UTF-16 units is read as far as the code point that holds the unit, or to the end.
func TestAnIndexOfUTF16UnitsReadsAsFarAsTheCodePointThatHoldsIt(t *testing.T) {
	for _, text := range guardTexts {
		m := modelOf([]byte(text))
		total := 0
		for _, u := range m.units {
			total += u
		}
		for i := -1; i <= total+1; i++ {
			want := len(text)
			if i < 0 {
				want = 0
			} else if i < total {
				// The code point k holds the units from the sum of those before it.
				at := 0
				for k, u := range m.units {
					if i < at+u {
						want = readTo(m, len(text), int64(k+1))
						break
					}
					at += u
				}
			}
			got := extent(t, text, func(s string, b []byte) string {
				k, err := units.CodePointIndexOfUTF16(s, i)
				return fmt.Sprint(k, err)
			})
			if got != want {
				t.Errorf("CodePointIndexOfUTF16(%.60q, %d) reads %d octets, want %d", text, i, got, want)
			}
		}
	}
}
