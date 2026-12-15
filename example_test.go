package units_test

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	units "ltr8.io/unicode-units"
)

func Example() {
	// Octets that end inside a character: h, e acute, and half of a euro sign.
	octets := []byte("h\xc3\xa9\xe2\x82")

	// Each maximal subpart counts one code point, as one U+FFFD stands for it.
	fmt.Println(units.CodePoints(octets), utf8.RuneCount(octets))

	err := units.Check(octets)
	if refusal, ok := errors.AsType[*units.SyntaxError](err); ok {
		fmt.Println(refusal.Reason, refusal.Index, refusal.Length)
	}

	// A caller whose own message shows what was refused quotes it itself, bounded and escaped. The
	// refusal holds none of the octets.
	fmt.Println(strconv.QuoteToASCII(units.QuoteBytes(octets)))
	// Output:
	// 3 4
	// TRUNCATED 3 2
	// "\"h\u00e9\ufffd\""
}

func ExampleCodePointsInString() {
	text := "e\xcc\x81\xf0\x9f\x98\x80\xff"
	fmt.Println(len(text), units.CodePointsInString(text), units.UTF16LenInString(text))
	// Output:
	// 8 4 5
}

func ExampleLongerThanCodePoints() {
	// The length settles most: no octet of a long text is read to say that it is long.
	long := strings.Repeat("\xf0\x9f\x98\x80", 1000)
	fmt.Println(units.LongerThanCodePoints(long, 999), units.LongerThanCodePoints(long, 1000))
	fmt.Println(units.ShorterThanCodePoints(long, 1001), units.ShorterThanCodePoints(long, 1000))
	// Output:
	// true false
	// true false
}

func ExampleCheckString() {
	for _, text := range []string{"ok", "\xc0\xaf", "a\xe2\x82A", "\xed\xa0\x80", "\xf4\x90\x80\x80"} {
		if refusal, ok := errors.AsType[*units.SyntaxError](units.CheckString(text)); ok {
			fmt.Println(refusal.Reason, refusal.Index, refusal.Length)
		} else {
			fmt.Println("UTF-8")
		}
	}
	// Output:
	// UTF-8
	// INVALID_START 0 1
	// INVALID_CONTINUATION 1 2
	// INVALID_CONTINUATION 0 1
	// INVALID_CONTINUATION 0 1
}

func ExampleQuote() {
	fmt.Println(units.Quote("say \"hi\"\n"))
	fmt.Println(units.Quote("\xe2\x80\xaeevil\x00"))
	fmt.Println(units.Quote(strings.Repeat("0123456789", 5)))
	// Output:
	// "say \u0022hi\u0022\u000A"
	// "\u202Eevil\u0000"
	// "0123456789012345678901234567890123456789..."
}

func ExampleEscape() {
	fmt.Println(units.Escape("a\tb\U000E0020"))
	// Output:
	// a\u0009b\u{E0020}
}

func ExampleCodePointName() {
	name, err := units.CodePointName(0x1F600)
	fmt.Println(name, err)
	_, err = units.CodePointName(0x110000)
	fmt.Println(err, errors.Is(err, units.ErrOutOfRange))
	// Output:
	// U+1F600 <nil>
	// units: OUT_OF_RANGE true
}

func ExampleUTF16Index() {
	text := "a\xf0\x9f\x98\x80b"
	for cp := 0; cp <= 3; cp++ {
		units, err := units.UTF16Index(text, cp)
		fmt.Println(cp, units, err)
	}
	// Output:
	// 0 0 <nil>
	// 1 1 <nil>
	// 2 3 <nil>
	// 3 4 <nil>
}

func ExampleByteIndex() {
	octets := []byte("a\xe2\x82Ab")
	for cp := 0; cp <= 5; cp++ {
		at, err := units.ByteIndex(octets, cp)
		fmt.Println(cp, at, err)
	}
	// Output:
	// 0 0 <nil>
	// 1 1 <nil>
	// 2 3 <nil>
	// 3 4 <nil>
	// 4 5 <nil>
	// 5 0 units: OUT_OF_RANGE
}

func ExampleCodePointIndex() {
	// An octet inside a character is reported at the character's start.
	octets := []byte("a\xc3\xa9")
	for i := 0; i <= 3; i++ {
		cp, err := units.CodePointIndex(octets, i)
		fmt.Println(i, cp, err)
	}
	// Output:
	// 0 0 <nil>
	// 1 1 <nil>
	// 2 1 <nil>
	// 3 2 <nil>
}

// The README's examples are these, which run: a block of the README that no example holds fails.
func TestReadmeExamplesAreRun(t *testing.T) {
	source, err := os.ReadFile("example_test.go")
	if err != nil {
		t.Fatal(err)
	}
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	blocks := regexp.MustCompile("(?s)```go\n(.*?)```").FindAllStringSubmatch(string(readme), -1)
	if len(blocks) < 3 {
		t.Errorf("the README has %d examples", len(blocks))
	}
	unindented := regexp.MustCompile(`(?m)^[\t ]+`)
	run := unindented.ReplaceAllString(string(source), "")
	for _, block := range blocks {
		if !strings.Contains(run, unindented.ReplaceAllString(block[1], "")) {
			t.Errorf("no example test has this of the README:\n%s", block[1])
		}
	}
}
