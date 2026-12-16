package units_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// A profile-guided build gives a hot call site a larger inlining budget, so a function that the
// compiler leaves alone without a profile can be inlined into a caller's package and take the
// caller's text to the heap. The only guard that holds for every compiler and every profile is the
// directive. Every exported function, and every exported method of an exported type, that takes a
// text carries it. A text is a string, a slice of bytes, a pointer to either, and a type parameter
// whose type set holds either, whatever the names of the types, and a variadic parameter is a
// slice.
func TestEveryExportedFunctionThatTakesATextIsNotInlined(t *testing.T) {
	fset := token.NewFileSet()
	files := parseSources(t, fset)
	pkg := check(t, fset, files)

	marked := map[string]bool{}
	for _, file := range files {
		for _, d := range file.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && hasNoinline(fn.Doc) {
				marked[declName(fn)] = true
			}
		}
	}

	taking := textTakers(pkg)
	for _, name := range taking {
		if !marked[name] {
			t.Errorf("%s takes a text and is not marked //go:noinline", name)
		}
	}
	if len(taking) < 20 {
		t.Errorf("found only %d exported functions that take a text", len(taking))
	}
}

func parseSources(t *testing.T, fset *token.FileSet) []*ast.File {
	t.Helper()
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

// declName is a function's name, or its receiver's type and its name for a method.
func declName(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return fn.Name.Name
	}
	x := fn.Recv.List[0].Type
	for {
		switch e := x.(type) {
		case *ast.StarExpr:
			x = e.X
			continue
		case *ast.ParenExpr:
			x = e.X
			continue
		case *ast.IndexExpr:
			x = e.X
			continue
		case *ast.IndexListExpr:
			x = e.X
			continue
		case *ast.Ident:
			return e.Name + "." + fn.Name.Name
		}
		return "?." + fn.Name.Name
	}
}

// textTakers is the exported functions and the exported methods of exported types of pkg that have
// a parameter that is a text, by declName.
func textTakers(pkg *types.Package) []string {
	found := map[string]bool{}
	scope := pkg.Scope()
	for _, name := range scope.Names() {
		object := scope.Lookup(name)
		if !object.Exported() {
			continue
		}
		switch object := object.(type) {
		case *types.Func:
			if takesText(object.Type().(*types.Signature)) {
				found[name] = true
			}
		case *types.TypeName:
			if _, ok := object.Type().Underlying().(*types.Interface); ok {
				continue
			}
			for _, typ := range []types.Type{object.Type(), types.NewPointer(object.Type())} {
				methods := types.NewMethodSet(typ)
				for i := range methods.Len() {
					method := methods.At(i).Obj().(*types.Func)
					if method.Exported() && takesText(method.Type().(*types.Signature)) {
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

func takesText(sig *types.Signature) bool {
	params := sig.Params()
	for i := range params.Len() {
		typ := params.At(i).Type()
		if isText(typ, map[types.Type]bool{}) {
			return true
		}
		// A variadic parameter is a slice of its element, which is a text itself where it is.
		if slice, ok := typ.(*types.Slice); ok && sig.Variadic() && i == params.Len()-1 &&
			isText(slice.Elem(), map[types.Type]bool{}) {
			return true
		}
	}
	return false
}

// isText is whether typ is a string, a slice of bytes, a pointer to either, or a type parameter
// whose type set holds one.
func isText(typ types.Type, seen map[types.Type]bool) bool {
	if seen[typ] {
		return false
	}
	seen[typ] = true
	if tp, ok := typ.(*types.TypeParam); ok {
		return constraintHoldsText(tp.Constraint(), seen)
	}
	switch u := typ.Underlying().(type) {
	case *types.Basic:
		return u.Kind() == types.String
	case *types.Slice:
		b, ok := u.Elem().Underlying().(*types.Basic)
		return ok && b.Kind() == types.Byte
	case *types.Pointer:
		return isText(u.Elem(), seen)
	}
	return false
}

func constraintHoldsText(c types.Type, seen map[types.Type]bool) bool {
	switch c := c.(type) {
	case *types.Union:
		for i := range c.Len() {
			if isText(c.Term(i).Type(), seen) {
				return true
			}
		}
	case *types.Interface:
		for i := range c.NumEmbeddeds() {
			if constraintHoldsText(c.EmbeddedType(i), seen) {
				return true
			}
		}
	case *types.Named:
		return constraintHoldsText(c.Underlying(), seen)
	default:
		return isText(c, seen)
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
