package ast

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"strconv"
	"testing"

	"github.com/LightningRAG/LightningRAG/server/model/system"
)

// Values with quotes, backslashes or line breaks must stay inside one string literal.
func TestStructAstQuotesValues(t *testing.T) {
	const value = "say \"hi\" \\ 你好\nbye"
	menus := CreateMenuStructAst([]system.SysBaseMenu{{
		Path: value, Name: value, Component: value,
		Meta:       system.Meta{Title: value, Icon: value},
		Parameters: []system.SysBaseMenuParameter{{Type: value, Key: value, Value: value}},
		MenuBtn:    []system.SysBaseMenuBtn{{Name: value, Desc: value}},
	}})
	apis := CreateApiStructAst([]system.SysApi{{Path: value, Description: value, ApiGroup: value, Method: value}})
	dicts := CreateDictionaryStructAst([]system.SysDictionary{{
		Name: value, Type: value, Desc: value,
		SysDictionaryDetails: []system.SysDictionaryDetail{{Label: value, Value: value, Extend: value}},
	}})

	for name, tc := range map[string]struct {
		elts *[]ast.Expr
		want int
	}{"menu": {menus, 10}, "api": {apis, 4}, "dictionary": {dicts, 6}} {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			lit := &ast.CompositeLit{Type: &ast.ArrayType{Elt: ast.NewIdent("T")}, Elts: *tc.elts}
			if err := printer.Fprint(&out, token.NewFileSet(), lit); err != nil {
				t.Fatal(err)
			}
			expr, err := parser.ParseExpr(out.String())
			if err != nil {
				t.Fatalf("generated code does not parse: %v\n%s", err, out.String())
			}
			got := 0
			ast.Inspect(expr, func(n ast.Node) bool {
				if b, ok := n.(*ast.BasicLit); ok && b.Kind == token.STRING {
					if s, err := strconv.Unquote(b.Value); err != nil || s != value {
						t.Errorf("literal %s: got %q, %v", b.Value, s, err)
					}
					got++
				}
				return true
			})
			if got != tc.want {
				t.Errorf("got %d string literals, want %d", got, tc.want)
			}
		})
	}
}
