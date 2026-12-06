package cli

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"testing"
)

// HCD-081 (C-05): cli.IsCommand reconoce cada caso del despachador. Los casos se
// leen del código de Run con go/parser: un caso nuevo sin entrada en la lista
// de comandos conocidos hace fallar esta prueba.
func TestIsCommand_CubreElDespachador(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "dispatcher.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var casos []string
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name.Name != "Run" {
			continue
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			sw, ok := n.(*ast.SwitchStmt)
			if !ok {
				return true
			}
			if id, ok := sw.Tag.(*ast.Ident); !ok || id.Name != "cmd" {
				return true
			}
			for _, st := range sw.Body.List {
				for _, e := range st.(*ast.CaseClause).List {
					if lit, ok := e.(*ast.BasicLit); ok && lit.Kind == token.STRING {
						s, _ := strconv.Unquote(lit.Value)
						casos = append(casos, s)
					}
				}
			}
			return true
		})
	}
	if len(casos) < 40 {
		t.Fatalf("se leyeron %d casos del despachador; el análisis no encontró el switch", len(casos))
	}
	for _, c := range append(casos, "code-refresh") {
		if !IsCommand(c) {
			t.Errorf("IsCommand(%q) = false; el despachador lo atiende", c)
		}
	}
	for _, c := range []string{"", "comando-inexistente", "nope"} {
		if IsCommand(c) {
			t.Errorf("IsCommand(%q) = true; no es un comando", c)
		}
	}
}
