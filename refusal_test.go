package units_test

import (
	"errors"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"

	units "ltr8.io/unicode-units"
)

// A refusal holds nothing of the input: by every path that refuses, no message holds a character
// or an octet of the text or octets refused, and no refusal has a cause. Three things hold it.
//
//   - Each refusal is compared whole, in every way it prints, with the message that its reason,
//     index and length give, so that a character, an octet in any base, or a neighbour of the
//     fault, anything at all, fails.
//   - Each refusal is made three times, from texts that differ outside the fault in their
//     characters and octets, and prints the same each time.
//   - No message holds a marker word, a letter of one, a character beyond ASCII or a byte past 7F,
//     written in any of the ways a message might.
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

// A surround is the text before and after a fault. Every prefix is 19 octets long, so the index of
// a fault is the same in each, and every suffix begins with an ASCII octet, so that no suffix
// continues a sequence that a fault begins. They differ in everything else: the octet and the
// character beside the fault, the widths of the characters, and the octets elsewhere.
type surround struct{ prefix, suffix string }

var surrounds = []surround{
	{markerWord + "-\xc3\xa9-€-\U0001F600-", "-" + markerTail + "\xc3\xa9€\U0001F600"},
	{"A-A-A-A-A-A-A-A-A-A", "A"},
	{"-€A\U0001F600-012345\xc3\xa9-", "-\xc3\xa9\x7f\x00 9"},
}

// A fault is octets that no check accepts, with what a refusal of them says at each place.
type fault struct {
	name, octets string
	// Reason and Length, with another reason where text follows the octets, which is the same for
	// the octets that end inside a sequence alone.
	reason, reasonBefore units.Reason
	length               int
}

var refusedFaults = []fault{
	{"a start that begins nothing", "\x80", units.InvalidStart, units.InvalidStart, 1},
	{"an overlong start", "\xc0\xaf", units.InvalidStart, units.InvalidStart, 1},
	{"a start past the last", "\xf5\x80\x80\x80", units.InvalidStart, units.InvalidStart, 1},
	{"a bad continuation", "\xe2\x82A", units.InvalidContinuation, units.InvalidContinuation, 2},
	{"an encoded surrogate", "\xed\xa0\x80", units.InvalidContinuation, units.InvalidContinuation, 1},
	{"a value past the last", "\xf4\x90\x80\x80", units.InvalidContinuation, units.InvalidContinuation, 1},
	{"octets that end inside", "\xf0\x9f\x98", units.Truncated, units.InvalidContinuation, 3},
}

// A refusal is what one path answered, with the text the caller can see of it.
type refusal struct {
	name string
	err  error
	// message, and the Go syntax of the value, which is what %#v prints.
	message, syntax string
}

// refusals is every refusal of every function that can refuse, for the faults at each place in a
// surround, and for indexes outside a text.
func refusals(t *testing.T, around surround) []refusal {
	t.Helper()
	var all []refusal
	syntaxOf := func(reason units.Reason, index, length int) (string, string) {
		return "units: octets are not UTF-8: " + reason.String() + " at octet " + strconv.Itoa(index) +
				", a maximal subpart of length " + strconv.Itoa(length),
			fmt.Sprintf("&units.SyntaxError{Reason:%d, Index:%d, Length:%d}", reason, index, length)
	}
	add := func(name string, err error, message, syntax string) {
		if err == nil {
			t.Errorf("%s did not refuse", name)
			return
		}
		all = append(all, refusal{name, err, message, syntax})
	}
	if len(around.prefix) != 19 {
		t.Fatalf("a prefix of %d octets", len(around.prefix))
	}
	var texts []string
	for _, f := range refusedFaults {
		for _, place := range []string{"first", "middle", "last"} {
			text, index, reason := f.octets, 0, f.reasonBefore
			switch place {
			case "first":
				text += around.suffix
			case "middle":
				text, index = around.prefix+f.octets+around.suffix, len(around.prefix)
			case "last":
				text, index, reason = around.prefix+f.octets, len(around.prefix), f.reason
			}
			name := f.name + ", " + place
			message, syntax := syntaxOf(reason, index, f.length)
			b := []byte(text)
			add("Check of "+name, units.Check(b), message, syntax)
			add("CheckString of "+name, units.CheckString(text), message, syntax)
			// A range of a larger text, as a window of it.
			whole := append(append([]byte(markerTail+"\xe2\x82"), b...), "\x80"+markerWord...)
			window := whole[len(markerTail)+2 : len(markerTail)+2+len(b)]
			add("Check of a window of "+name, units.Check(window), message, syntax)
			texts = append(texts, text)
		}
	}
	// The index functions take any text, ill-formed or not, and refuse an index outside it.
	rangeSyntax := fmt.Sprintf("%#v", units.ErrOutOfRange)
	texts = append(texts, around.prefix+around.suffix)
	for n, s := range texts {
		b := []byte(s)
		for kind, bad := range map[string]int{"below 0": -1, "past the end": len(s) + 1, "far past it": len(s) + 100} {
			for fn, ask := range map[string]func() error{
				"UTF16Index":             func() error { _, err := units.UTF16Index(s, bad); return err },
				"CodePointIndexOfUTF16":  func() error { _, err := units.CodePointIndexOfUTF16(s, bad); return err },
				"ByteIndex":              func() error { _, err := units.ByteIndex(b, bad); return err },
				"ByteIndexInString":      func() error { _, err := units.ByteIndexInString(s, bad); return err },
				"CodePointIndex":         func() error { _, err := units.CodePointIndex(b, bad); return err },
				"CodePointIndexInString": func() error { _, err := units.CodePointIndexInString(s, bad); return err },
			} {
				add(fmt.Sprintf("%s %s of text %d", fn, kind, n), ask(), "units: OUT_OF_RANGE", rangeSyntax)
			}
		}
	}
	for _, point := range []rune{-1, 0x110000, 1 << 30} {
		_, err := units.CodePointName(point)
		add(fmt.Sprintf("CodePointName %d", point), err, "units: OUT_OF_RANGE", rangeSyntax)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].name < all[j].name })
	return all
}

// refusalCount is every refusal that refusals makes: seven faults at three places, each by Check,
// CheckString and a window, and 22 texts, each refused by six functions at three indexes, and
// three code points.
const refusalCount = 7*3*3 + (7*3+1)*6*3 + 3

// prints is every way a refusal prints.
func prints(err error) map[string]string {
	return map[string]string{
		"Error": err.Error(), "%v": fmt.Sprintf("%v", err), "%+v": fmt.Sprintf("%+v", err),
		"%s": fmt.Sprintf("%s", err), "%#v": fmt.Sprintf("%#v", err), "%q": fmt.Sprintf("%q", err),
	}
}

func TestNoRefusalHoldsAnyOfTheInput(t *testing.T) {
	// What each refusal printed, by name, in each surround.
	var seen []map[string]map[string]string
	for s, around := range surrounds {
		all := refusals(t, around)
		if len(all) != refusalCount {
			t.Fatalf("surround %d made %d refusals, not %d", s, len(all), refusalCount)
		}
		printed := map[string]map[string]string{}
		for _, r := range all {
			verbs := prints(r.err)
			printed[r.name] = verbs
			want := map[string]string{
				"Error": r.message, "%v": r.message, "%+v": r.message, "%s": r.message,
				"%#v": r.syntax, "%q": strconv.Quote(r.message),
			}
			for verb, got := range verbs {
				if got != want[verb] {
					t.Errorf("surround %d, %s, %s prints %q, want %q", s, r.name, verb, got, want[verb])
				}
				if held := holdsOfInput(got); held != "" {
					t.Errorf("surround %d, %s, %s holds %s: %q", s, r.name, verb, held, got)
				}
			}
			if cause := errors.Unwrap(r.err); cause != nil {
				t.Errorf("%s has a cause: %v", r.name, cause)
			}
			// Nor a cause in the standard library's other forms: several, or one that is named.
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
		seen = append(seen, printed)
	}
	// A refusal prints alike, whatever lies outside its fault.
	for s := 1; s < len(seen); s++ {
		if !reflect.DeepEqual(seen[0], seen[s]) {
			for name, verbs := range seen[0] {
				if !reflect.DeepEqual(verbs, seen[s][name]) {
					t.Errorf("%s prints %v with one surround and %v with another", name, verbs, seen[s][name])
					break
				}
			}
		}
	}
}

// What a test of what is absent has to see present: the check finds each word, and an octet, in a
// message that holds it, and passes the library's own messages.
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

// canRefuse is the exported names of a package that can answer an error: a function, a method of
// an exported type, or a variable that holds a function, with a result that is an error or any
// type that implements one. A function that returns a type of its own that is an error is found,
// as is one a variable holds.
func canRefuse(pkg *types.Package) []string {
	errorType := types.Universe.Lookup("error").Type()
	answers := func(sig *types.Signature) bool {
		for v := range sig.Results().Variables() {
			typ := v.Type()
			if types.Implements(typ, errorType.Underlying().(*types.Interface)) ||
				types.Implements(types.NewPointer(typ), errorType.Underlying().(*types.Interface)) {
				return true
			}
		}
		return false
	}
	found := map[string]bool{}
	scope := pkg.Scope()
	for _, name := range scope.Names() {
		object := scope.Lookup(name)
		if !object.Exported() {
			continue
		}
		switch object := object.(type) {
		case *types.Func:
			if answers(object.Type().(*types.Signature)) {
				found[name] = true
			}
		case *types.Var:
			if sig, ok := object.Type().Underlying().(*types.Signature); ok && answers(sig) {
				found[name] = true
			}
		case *types.TypeName:
			for _, typ := range []types.Type{object.Type(), types.NewPointer(object.Type())} {
				methods := types.NewMethodSet(typ)
				for i := range methods.Len() {
					method := methods.At(i).Obj().(*types.Func)
					if method.Exported() && answers(method.Type().(*types.Signature)) {
						found[name+"."+method.Name()] = true
					}
				}
			}
		}
	}
	var all []string
	for name := range found {
		all = append(all, name)
	}
	sort.Strings(all)
	return all
}

// check type-checks files of source, which import nothing outside the standard library.
func check(t *testing.T, fset *token.FileSet, files []*ast.File) *types.Package {
	t.Helper()
	config := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	pkg, err := config.Check("units", fset, files, nil)
	if err != nil {
		t.Fatal(err)
	}
	return pkg
}

// The search finds what a search by the signature `func(...) error` alone would miss.
func TestTheSearchForWhatRefusesFindsEachForm(t *testing.T) {
	const source = `package units

type E struct{}

func (E) Error() string { return "" }

type T struct{}

func (T) Method() error           { return nil }
func (*T) PointerMethod() (int, error) { return 0, nil }
func (T) quiet() error            { return nil }
func (T) Name() string            { return "" }

func Plain() error           { return nil }
func Own() *E                { return nil }
func Value() E               { return E{} }
func Many() (int, string, error) { return 0, "", nil }
func Count() int             { return 0 }
func hidden() error          { return nil }

var Held = func() error { return nil }
var HeldOwn = func() (*E, bool) { return nil, false }
var Number = 3
var quietHeld = func() error { return nil }
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "fixture.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	got := canRefuse(check(t, fset, []*ast.File{file}))
	want := []string{"Held", "HeldOwn", "Many", "Own", "Plain", "T.Method", "T.PointerMethod", "Value"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("found %v, want %v", got, want)
	}
}

// Every path that can refuse is asked above. A function, a method or a variable added that can
// answer an error is found here, and has to be put in the table of refusals.
func TestEveryFunctionThatRefusesIsAsked(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	var files []*ast.File
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, file)
	}
	refuses := canRefuse(check(t, fset, files))
	var asked []string
	seen := map[string]bool{}
	for _, r := range refusals(t, surrounds[0]) {
		if name := strings.Fields(r.name)[0]; !seen[name] {
			seen[name] = true
			asked = append(asked, name)
		}
	}
	sort.Strings(asked)
	if !reflect.DeepEqual(refuses, asked) {
		t.Errorf("what can answer an error is %v, and the test asks %v", refuses, asked)
	}
	if len(refuses) != 9 {
		t.Errorf("%d paths can refuse: %v", len(refuses), refuses)
	}
}
