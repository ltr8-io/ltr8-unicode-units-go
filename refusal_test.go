package units_test

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"

	units "ltr8.io/unicode-units"
)

// A refusal holds nothing of the input: by every path that refuses, no message holds a character
// or an octet of the text or octets refused, and no refusal has a cause. The texts here hold
// letters that no message of the library holds, and characters beyond ASCII whose octets are
// C3 A9, E2 82 AC and F0 9F 98 80.
const (
	markerWord = "QUOKKA"
	markerTail = "ZEPHYR"
)

// forbidden is what a message may not hold. Every letter of the two words that no message of the
// library has is a character of the text, and so is each character beyond ASCII, written as itself
// or as an escape, a name or hexadecimal digits. A message is ASCII, so no octet of one is past 7F.
var forbidden = []string{
	markerWord, markerTail, "Q", "K", "Z", "H", "Y", "P",
	"é", "€", "\U0001F600", "\\u00e9", "\\u20ac", "\\U0001f600", "U+00E9", "U+20AC",
	"U+1F600", "C3", "c3", "A9", "a9", "E2", "e2", "AC", "ac", "F0", "f0", "9F", "9f", "98",
	"\\xc3", "\\xC3", "\\xe2", "\\xf0", "\\x80", "\\x82", "\\x9f", "\\xed", "\\xa0",
	"80", "82", "90", "BF", "bf", "a0", "af", "c0", "ed", "f4", "f5",
}

// holdsOfInput is what in a message is of the input, or "".
func holdsOfInput(message string) string {
	for _, word := range forbidden {
		if strings.Contains(message, word) {
			return fmt.Sprintf("the word %q", word)
		}
	}
	for i := 0; i < len(message); i++ {
		if message[i] >= 0x80 {
			return fmt.Sprintf("the octet %#x at %d", message[i], i)
		}
	}
	return ""
}

// refusedTexts hold the marker and characters of each width before and after, and the faults that
// refuse: an octet that begins nothing, a continuation that is not, an encoded surrogate, a value
// past the last, and octets that end inside a sequence. Each is also given as a window of a
// larger text, so that what lies outside it is no part of the answer.
func refusedTexts() map[string]string {
	prefix := markerWord + "-\xc3\xa9-€-\U0001F600-"
	suffix := "-" + markerTail + "\xc3\xa9€\U0001F600"
	faults := map[string]string{
		"a start that begins nothing": "\x80",
		"an overlong start":           "\xc0\xaf",
		"a start past the last":       "\xf5\x80\x80\x80",
		"a bad continuation":          "\xe2\x82A",
		"an encoded surrogate":        "\xed\xa0\x80",
		"a value past the last":       "\xf4\x90\x80\x80",
		"octets that end inside":      "\xf0\x9f\x98",
	}
	texts := map[string]string{}
	for name, fault := range faults {
		texts[name] = prefix + fault + suffix
		texts[name+", first"] = fault + suffix
		texts[name+", last"] = prefix + fault
	}
	return texts
}

// validText is a text that no check refuses, and that holds the marker and a character of each
// width, for the index functions to refuse an index of.
const validText = markerWord + "-\xc3\xa9-€-\U0001F600-" + markerTail

type refusal struct {
	name string
	err  error
}

// refusals is every refusal of every function that can refuse, for every text above.
func refusals(t *testing.T) []refusal {
	t.Helper()
	var all []refusal
	add := func(name string, err error) {
		if err == nil {
			t.Errorf("%s did not refuse", name)
			return
		}
		all = append(all, refusal{name, err})
	}
	for text, s := range refusedTexts() {
		b := []byte(s)
		add("Check of "+text, units.Check(b))
		add("CheckString of "+text, units.CheckString(s))
		// A range of a larger text, as a window of it.
		whole := append(append([]byte(markerTail+"\xe2\x82"), b...), "\x80"+markerWord...)
		window := whole[len(markerTail)+2 : len(markerTail)+2+len(b)]
		add("Check of a window with "+text, units.Check(window))
	}
	// The index functions take any text, ill-formed or not, and refuse an index that is outside it.
	for _, s := range append(valueSlice(refusedTexts()), validText) {
		b := []byte(s)
		for _, bad := range []int{-1, len(s) + 1, len(s) + 100} {
			var err error
			_, err = units.UTF16Index(s, bad)
			add(fmt.Sprintf("UTF16Index %d of %.9q", bad, s), err)
			_, err = units.CodePointIndexOfUTF16(s, bad)
			add(fmt.Sprintf("CodePointIndexOfUTF16 %d of %.9q", bad, s), err)
			_, err = units.ByteIndex(b, bad)
			add(fmt.Sprintf("ByteIndex %d of %.9q", bad, s), err)
			_, err = units.ByteIndexInString(s, bad)
			add(fmt.Sprintf("ByteIndexInString %d of %.9q", bad, s), err)
			_, err = units.CodePointIndex(b, bad)
			add(fmt.Sprintf("CodePointIndex %d of %.9q", bad, s), err)
			_, err = units.CodePointIndexInString(s, bad)
			add(fmt.Sprintf("CodePointIndexInString %d of %.9q", bad, s), err)
		}
	}
	for _, point := range []rune{-1, 0x110000, 1 << 30} {
		_, err := units.CodePointName(point)
		add(fmt.Sprintf("CodePointName %d", point), err)
	}
	return all
}

func valueSlice(m map[string]string) []string {
	var all []string
	for _, v := range m {
		all = append(all, v)
	}
	sort.Strings(all)
	return all
}

func TestNoRefusalHoldsAnyOfTheInput(t *testing.T) {
	all := refusals(t)
	if len(all) < 150 {
		t.Fatalf("only %d refusals were made", len(all))
	}
	for _, r := range all {
		verbs := map[string]string{
			"Error": r.err.Error(), "%v": fmt.Sprintf("%v", r.err), "%+v": fmt.Sprintf("%+v", r.err),
			"%s": fmt.Sprintf("%s", r.err), "%#v": fmt.Sprintf("%#v", r.err),
			"%q": fmt.Sprintf("%q", r.err),
		}
		for verb, got := range verbs {
			if held := holdsOfInput(got); held != "" {
				t.Errorf("%s, %s holds %s: %q", r.name, verb, held, got)
			}
		}
		if cause := errors.Unwrap(r.err); cause != nil {
			t.Errorf("%s has a cause: %v", r.name, cause)
		}
		// Neither a cause by the standard library's other forms: several, or one that is named.
		if _, many := r.err.(interface{ Unwrap() []error }); many {
			t.Errorf("%s joins errors", r.name)
		}
		if _, one := r.err.(interface{ Unwrap() error }); one {
			t.Errorf("%s has an Unwrap", r.name)
		}
		if _, named := r.err.(interface{ Cause() error }); named {
			t.Errorf("%s has a Cause", r.name)
		}
	}
}

// What a test of what is absent has to see present: the check finds each word, and an octet, in a
// message that holds it.
func TestTheCheckForTheInputSeesIt(t *testing.T) {
	for _, word := range forbidden {
		if holdsOfInput("units: octets are not UTF-8: INVALID_START at octet 3 "+word) == "" {
			t.Errorf("a message with %q passes", word)
		}
	}
	if holdsOfInput("units: OUT_OF_RANGE \x80") == "" || holdsOfInput("\xc3") == "" {
		t.Error("a message with an octet past 7F passes")
	}
	for _, message := range []string{
		units.ErrOutOfRange.Error(),
		(&units.SyntaxError{Reason: units.InvalidContinuation, Index: 19, Length: 2}).Error(),
		(&units.SyntaxError{Reason: units.Truncated, Index: 0, Length: 3}).Error(),
		(&units.SyntaxError{Reason: units.InvalidStart, Index: 19, Length: 1}).Error(),
	} {
		if held := holdsOfInput(message); held != "" {
			t.Errorf("%q holds %s with no input in it", message, held)
		}
	}
}

// A *SyntaxError holds a reason and two numbers, and no field that could hold a text, an octet or a
// cause. A field added is a decision, and this test is where it is made.
func TestASyntaxErrorHoldsThreeIntegersAndNothingElse(t *testing.T) {
	typ := reflect.TypeOf(units.SyntaxError{})
	if typ.NumField() != 3 {
		t.Fatalf("a SyntaxError has %d fields", typ.NumField())
	}
	for i := range typ.NumField() {
		field := typ.Field(i)
		if field.Type.Kind() != reflect.Int || !field.IsExported() {
			t.Errorf("the field %s is a %s", field.Name, field.Type)
		}
	}
	for _, name := range []string{"Reason", "Index", "Length"} {
		if _, ok := typ.FieldByName(name); !ok {
			t.Errorf("no field %s", name)
		}
	}
	if typ.NumMethod() != 0 || reflect.PointerTo(typ).NumMethod() != 1 {
		t.Errorf("a SyntaxError has methods beyond Error: %d, %d", typ.NumMethod(),
			reflect.PointerTo(typ).NumMethod())
	}
}

// Every function that can refuse is asked above. A function added that returns an error is found
// here, and has to be put in the table of refusals.
func TestEveryFunctionThatRefusesIsAsked(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	refuses := map[string]bool{}
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || !fn.Name.IsExported() || fn.Type.Results == nil {
				continue
			}
			for _, result := range fn.Type.Results.List {
				if id, ok := result.Type.(*ast.Ident); ok && id.Name == "error" {
					refuses[fn.Name.Name] = true
				}
			}
		}
	}
	asked := map[string]bool{}
	for _, r := range refusals(t) {
		asked[strings.Fields(r.name)[0]] = true
	}
	if !reflect.DeepEqual(refuses, asked) {
		t.Errorf("the functions that return an error are %v, and the test asks %v", keys(refuses),
			keys(asked))
	}
	if len(refuses) != 9 {
		t.Errorf("%d functions refuse: %v", len(refuses), keys(refuses))
	}
}

func keys(m map[string]bool) []string {
	var all []string
	for k := range m {
		all = append(all, k)
	}
	sort.Strings(all)
	return all
}
