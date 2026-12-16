package units_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"strings"
	"testing"
)

// A profile-guided build gives a hot call site a larger inlining budget, so a function that the
// compiler leaves alone without a profile can be inlined into a caller's package and take the
// caller's text to the heap. The only guard that holds for every compiler and every profile is the
// directive. Every exported function that takes a string or a slice of bytes carries it.
func TestEveryExportedFunctionThatTakesATextIsNotInlined(t *testing.T) {
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, ".", func(fi fs.FileInfo) bool {
		n := fi.Name()
		return !strings.HasSuffix(n, "_test.go")
	}, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			for _, d := range file.Decls {
				fn, ok := d.(*ast.FuncDecl)
				if !ok || fn.Recv != nil || !fn.Name.IsExported() || !takesText(fn.Type.Params) {
					continue
				}
				found++
				if !hasNoinline(fn.Doc) {
					t.Errorf("%s takes a text and is not marked //go:noinline", fn.Name.Name)
				}
			}
		}
	}
	if found < 20 {
		t.Errorf("found only %d exported functions that take a text", found)
	}
}

func takesText(params *ast.FieldList) bool {
	for _, f := range params.List {
		switch x := f.Type.(type) {
		case *ast.Ident:
			if x.Name == "string" {
				return true
			}
		case *ast.ArrayType:
			if id, ok := x.Elt.(*ast.Ident); ok && x.Len == nil && id.Name == "byte" {
				return true
			}
		}
	}
	return false
}

func hasNoinline(doc *ast.CommentGroup) bool {
	if doc == nil {
		return false
	}
	for _, c := range doc.List {
		if c.Text == "//go:noinline" {
			return true
		}
	}
	return false
}
