package units_test

import (
	"testing"
	"unicode/utf8"

	units "ltr8.io/unicode-units"
)

// FuzzRead holds every read of arbitrary octets to the model and to the host, and every answer to
// the others: the verdict to utf8.Valid, the code points and units to the model, the bounds to the
// count, the indexes to each other, and a quotation to its length of at most 365 octets.
func FuzzRead(f *testing.F) {
	for _, text := range samples() {
		f.Add([]byte(text))
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		agrees(t, b)
		m := modelOf(b)
		count := len(m.starts)
		quoted := units.QuoteBytes(b)
		if len(quoted) > 365 || !utf8.ValidString(quoted) || quoted != units.Quote(string(b)) {
			t.Fatalf("% X: the quotation %q", b, quoted)
		}
		if got := units.EscapeBytes(b); len(got) > 6*len(b) || !utf8.ValidString(got) || got != units.Escape(string(b)) {
			t.Fatalf("% X: the escape %q", b, got)
		}
		for _, limit := range []int64{-1, 0, 1, int64(count) - 1, int64(count), int64(count) + 1} {
			if units.LongerThanCodePointsBytes(b, limit) != (int64(count) > limit) ||
				units.ShorterThanCodePointsBytes(b, limit) != (int64(count) < limit) {
				t.Fatalf("% X: a bound at %d, the count is %d", b, limit, count)
			}
		}
		for cp := 0; cp <= count; cp++ {
			at, err := units.ByteIndex(b, cp)
			if err != nil {
				t.Fatalf("% X: ByteIndex(%d): %v", b, cp, err)
			}
			if back, err := units.CodePointIndex(b, at); err != nil || back != cp {
				t.Fatalf("% X: CodePointIndex(%d) is %d, %v, want %d", b, at, back, err, cp)
			}
		}
	})
}
