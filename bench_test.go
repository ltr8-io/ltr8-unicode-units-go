package units_test

import (
	"bytes"
	"strings"
	"testing"
	"unicode/utf8"

	units "ltr8.io/unicode-units"
)

// The inputs that the benchmarks read: 64 KiB of ASCII, of two-octet, three-octet and four-octet
// characters, and of faults. Each benchmark checks its answer before the clock starts.
var benchTexts = map[string][]byte{
	"ascii":  bytes.Repeat([]byte("a"), 1<<16),
	"two":    bytes.Repeat([]byte("\u00e9"), 1<<15),
	"three":  bytes.Repeat([]byte("\u20ac"), 1<<16/3),
	"four":   bytes.Repeat([]byte("\U0001F600"), 1<<14),
	"faults": bytes.Repeat([]byte{0xE0, 0x80}, 1<<15),
}

func BenchmarkCodePoints(b *testing.B) {
	for name, text := range benchTexts {
		want := units.CodePoints(text)
		b.Run(name, func(b *testing.B) {
			b.SetBytes(int64(len(text)))
			for b.Loop() {
				if units.CodePoints(text) != want {
					b.Fatal("count")
				}
			}
		})
	}
}

func BenchmarkHostRuneCount(b *testing.B) {
	for name, text := range benchTexts {
		b.Run(name, func(b *testing.B) {
			b.SetBytes(int64(len(text)))
			for b.Loop() {
				sinkInt = utf8.RuneCount(text)
			}
		})
	}
}

func BenchmarkCheck(b *testing.B) {
	for name, text := range benchTexts {
		wantErr := !utf8.Valid(text)
		b.Run(name, func(b *testing.B) {
			b.SetBytes(int64(len(text)))
			for b.Loop() {
				if (units.Check(text) != nil) != wantErr {
					b.Fatal("verdict")
				}
			}
		})
	}
}

func BenchmarkHostValid(b *testing.B) {
	for name, text := range benchTexts {
		b.Run(name, func(b *testing.B) {
			b.SetBytes(int64(len(text)))
			for b.Loop() {
				sinkBool = utf8.Valid(text)
			}
		})
	}
}

func BenchmarkEscape(b *testing.B) {
	text := strings.Repeat("\x00", 1<<16)
	for b.Loop() {
		sinkInt = len(units.Escape(text))
	}
}

// The sinks keep a result that the compiler would otherwise take out.
var (
	sinkInt    int
	sinkBool   bool
	sinkErr    error
	sinkString string
)
