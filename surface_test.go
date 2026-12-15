package units_test

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	units "ltr8.io/unicode-units"
)

// The surface is what the hub's docs/surface.md lists for the Go and nothing more: what is public
// after 1.0.0 cannot be taken away. A name added here is added to the hub's docs/surface.md too.
var wantSurface = []string{
	"ByteIndex", "ByteIndexInString", "Check", "CheckString", "CodePointIndex",
	"CodePointIndexInString", "CodePointIndexOfUTF16", "CodePointName", "CodePoints",
	"CodePointsInString", "ErrOutOfRange", "Escape", "EscapeBytes", "InvalidContinuation",
	"InvalidStart", "LongerThanCodePoints", "LongerThanCodePointsBytes", "Quote", "QuoteBytes",
	"Reason", "Reason.String", "ShorterThanCodePoints", "ShorterThanCodePointsBytes", "SyntaxError",
	"SyntaxError.Error", "SyntaxError.Index", "SyntaxError.Length", "SyntaxError.Reason", "Truncated",
	"UTF16Index", "UTF16Len", "UTF16LenInString",
}

// What the signatures are, which compile or do not.
var (
	_ func(string) int                = units.CodePointsInString
	_ func([]byte) int                = units.CodePoints
	_ func([]byte) int                = units.UTF16Len
	_ func(string) int                = units.UTF16LenInString
	_ func(string, int64) bool        = units.LongerThanCodePoints
	_ func([]byte, int64) bool        = units.LongerThanCodePointsBytes
	_ func(string, int64) bool        = units.ShorterThanCodePoints
	_ func([]byte, int64) bool        = units.ShorterThanCodePointsBytes
	_ func([]byte) error              = units.Check
	_ func(string) error              = units.CheckString
	_ func(string) string             = units.Quote
	_ func([]byte) string             = units.QuoteBytes
	_ func(string) string             = units.Escape
	_ func([]byte) string             = units.EscapeBytes
	_ func(rune) (string, error)      = units.CodePointName
	_ func(string, int) (int, error)  = units.UTF16Index
	_ func(string, int) (int, error)  = units.CodePointIndexOfUTF16
	_ func([]byte, int) (int, error)  = units.ByteIndex
	_ func(string, int) (int, error)  = units.ByteIndexInString
	_ func([]byte, int) (int, error)  = units.CodePointIndex
	_ func(string, int) (int, error)  = units.CodePointIndexInString
	_ func(units.Reason) string       = units.Reason.String
	_ func(*units.SyntaxError) string = (*units.SyntaxError).Error
	_ error                           = units.ErrOutOfRange
	_ units.Reason                    = units.InvalidStart
	_ units.Reason                    = units.InvalidContinuation
	_ units.Reason                    = units.Truncated
)

func sources(t *testing.T) []*ast.File {
	t.Helper()
	fset := token.NewFileSet()
	matches, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var files []*ast.File
	for _, name := range matches {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, name, nil, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, file)
	}
	return files
}

// exported lists the exported names of the package, with the exported methods and fields of its
// types, and says which of them lack a doc comment.
func exported(t *testing.T) (names, undocumented []string) {
	t.Helper()
	add := func(name string, documented bool) {
		names = append(names, name)
		if !documented {
			undocumented = append(undocumented, name)
		}
	}
	for _, file := range sources(t) {
		if file.Name.Name != "units" {
			t.Errorf("the package is %s", file.Name.Name)
		}
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if !d.Name.IsExported() {
					continue
				}
				name := d.Name.Name
				if d.Recv != nil {
					typ := d.Recv.List[0].Type
					if star, ok := typ.(*ast.StarExpr); ok {
						typ = star.X
					}
					recv := typ.(*ast.Ident).Name
					if !ast.IsExported(recv) {
						continue
					}
					name = recv + "." + name
				}
				add(name, d.Doc != nil)
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						if !s.Name.IsExported() {
							continue
						}
						add(s.Name.Name, d.Doc != nil || s.Doc != nil)
						if st, ok := s.Type.(*ast.StructType); ok {
							for _, field := range st.Fields.List {
								for _, fn := range field.Names {
									if fn.IsExported() {
										add(s.Name.Name+"."+fn.Name, field.Doc != nil)
									}
								}
							}
						}
					case *ast.ValueSpec:
						for _, n := range s.Names {
							if n.IsExported() {
								add(n.Name, d.Doc != nil && !d.Lparen.IsValid() || s.Doc != nil)
							}
						}
					}
				}
			}
		}
	}
	slices.Sort(names)
	return names, undocumented
}

func TestThePublicSurface(t *testing.T) {
	names, undocumented := exported(t)
	want := slices.Sorted(slices.Values(wantSurface))
	if !slices.Equal(names, want) {
		t.Errorf("the exported names:\n got %v\nwant %v", names, want)
	}
	if len(undocumented) != 0 {
		t.Errorf("no doc comment: %v", undocumented)
	}
}

// A library's runtime dependencies are of the ltr8 family alone, and this one has none, so no
// source imports anything but the standard library, and go.mod requires nothing. The library
// holds no unsafe, and no reflection; only the test of a read that faults has unsafe.
func TestNoDependency(t *testing.T) {
	fset := token.NewFileSet()
	matches, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range matches {
		file, err := parser.ParseFile(fset, name, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, spec := range file.Imports {
			path, _ := strconv.Unquote(spec.Path.Value)
			first, _, _ := strings.Cut(path, "/")
			if strings.Contains(first, ".") && path != "ltr8.io/unicode-units" {
				t.Errorf("%s imports %s", name, path)
			}
			library := !strings.HasSuffix(name, "_test.go")
			if path == "unsafe" && name != "guard_test.go" || library && path == "reflect" ||
				library && (strings.HasPrefix(path, "encoding/") || path == "fmt" || path == "os") {
				t.Errorf("%s imports %s", name, path)
			}
		}
	}
	mod, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	if string(mod) != "module ltr8.io/unicode-units\n\ngo 1.26.0\n" {
		t.Errorf("go.mod is not the module path and the oldest Go, 1.26.0, alone:\n%s", mod)
	}
	if _, err := os.Stat("go.sum"); err == nil {
		t.Error("there is a go.sum")
	}
}

// The surface is held by kind as well as by name: types that are their own and no alias, the error
// a pointer's, the fields exactly, and a read that answers its own error unwrapped.
func TestTheKindOfEachName(t *testing.T) {
	const path = "ltr8.io/unicode-units"
	if got := reflect.TypeFor[units.Reason](); got.Kind() != reflect.Int || got.PkgPath() != path ||
		got.Name() != "Reason" {
		t.Errorf("Reason is %v, named %q of %q", got.Kind(), got.Name(), got.PkgPath())
	}
	for _, c := range []any{units.InvalidStart, units.InvalidContinuation, units.Truncated} {
		if reflect.TypeOf(c) != reflect.TypeFor[units.Reason]() {
			t.Errorf("%v is a %T, want a Reason", c, c)
		}
	}
	// The three reasons are 1, 2 and 3, so that the zero Reason is none of them.
	if units.InvalidStart != 1 || units.InvalidContinuation != 2 || units.Truncated != 3 {
		t.Error("the reasons are not 1, 2 and 3")
	}
	errorType := reflect.TypeFor[error]()
	if reflect.TypeFor[units.SyntaxError]().Implements(errorType) ||
		!reflect.TypeFor[*units.SyntaxError]().Implements(errorType) {
		t.Error("only a pointer to a SyntaxError is an error")
	}
	type field struct {
		name string
		typ  reflect.Type
	}
	want := []field{{"Reason", reflect.TypeFor[units.Reason]()}, {"Index", reflect.TypeFor[int]()},
		{"Length", reflect.TypeFor[int]()}}
	typ := reflect.TypeFor[units.SyntaxError]()
	if typ.NumField() != len(want) {
		t.Fatalf("a SyntaxError has %d fields", typ.NumField())
	}
	for i, w := range want {
		if got := typ.Field(i); got.Name != w.name || got.Type != w.typ || got.Anonymous || !got.IsExported() {
			t.Errorf("field %d is %s %v", i, got.Name, got.Type)
		}
	}
	for _, tc := range []struct {
		typ     reflect.Type
		methods []string
	}{
		{reflect.TypeFor[units.Reason](), []string{"String"}},
		{reflect.TypeFor[*units.SyntaxError](), []string{"Error"}},
	} {
		var got []string
		for i := range tc.typ.NumMethod() {
			got = append(got, tc.typ.Method(i).Name)
		}
		if !slices.Equal(got, tc.methods) {
			t.Errorf("%v has the methods %v, want %v", tc.typ, got, tc.methods)
		}
	}
	// A read answers its own error and not one that wraps it, as the type of the value itself.
	for name, tc := range map[string]struct {
		err  error
		want reflect.Type
	}{
		"Check":        {units.Check([]byte{0xFF}), reflect.TypeFor[*units.SyntaxError]()},
		"CheckString":  {units.CheckString("\xE2\x82"), reflect.TypeFor[*units.SyntaxError]()},
		"an index":     {func() error { _, err := units.UTF16Index("", 1); return err }(), reflect.TypeFor[error]()},
		"a code point": {func() error { _, err := units.CodePointName(-1); return err }(), reflect.TypeFor[error]()},
	} {
		if name == "Check" || name == "CheckString" {
			if reflect.TypeOf(tc.err) != tc.want {
				t.Errorf("%s answers a %T", name, tc.err)
			}
			continue
		}
		if tc.err != units.ErrOutOfRange || errors.Unwrap(tc.err) != nil {
			t.Errorf("%s answers %v, which is not ErrOutOfRange itself", name, tc.err)
		}
	}
	if units.Check([]byte("ok")) != nil || units.CheckString("") != nil {
		t.Error("a Check of UTF-8 answers an error")
	}
}
