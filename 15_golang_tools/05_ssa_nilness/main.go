package main

import (
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/buildssa"
	"golang.org/x/tools/go/analysis/passes/ctrlflow"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/analysis/passes/nilness"
)

const buggySource = `package demo

type User struct {
	Name string
}

func FormatUser(u *User) string {
	if u == nil {
		// ❌ Bug típico de LLM: loguea o accede a u.Name dentro de la rama donde u == nil
		return "missing: " + u.Name
	}
	return u.Name
}
`

func main() {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "user.go", buggySource, 0)
	if err != nil {
		panic(err)
	}
	info := &types.Info{
		Types:      make(map[ast.Expr]types.TypeAndValue),
		Defs:       make(map[*ast.Ident]types.Object),
		Uses:       make(map[*ast.Ident]types.Object),
		Selections: make(map[*ast.SelectorExpr]*types.Selection),
		Implicits:  make(map[ast.Node]types.Object),
		Scopes:     make(map[ast.Node]*types.Scope),
	}
	conf := types.Config{Importer: importer.Default()}
	pkg, err := conf.Check("demo", fset, []*ast.File{file}, info)
	if err != nil {
		panic(err)
	}

	inspPass := &analysis.Pass{
		Analyzer: inspect.Analyzer, Fset: fset, Files: []*ast.File{file}, Pkg: pkg, TypesInfo: info,
		ResultOf: map[*analysis.Analyzer]any{}, Report: func(analysis.Diagnostic) {},
	}
	inspRes, err := inspect.Analyzer.Run(inspPass)
	if err != nil {
		panic(err)
	}

	cfgPass := &analysis.Pass{
		Analyzer: ctrlflow.Analyzer, Fset: fset, Files: []*ast.File{file}, Pkg: pkg, TypesInfo: info,
		ResultOf: map[*analysis.Analyzer]any{inspect.Analyzer: inspRes}, Report: func(analysis.Diagnostic) {},
	}
	cfgRes, err := ctrlflow.Analyzer.Run(cfgPass)
	if err != nil {
		panic(err)
	}

	ssaPass := &analysis.Pass{
		Analyzer:  buildssa.Analyzer,
		Fset:      fset,
		Files:     []*ast.File{file},
		Pkg:       pkg,
		TypesInfo: info,
		ResultOf:  map[*analysis.Analyzer]any{ctrlflow.Analyzer: cfgRes},
		Report:    func(analysis.Diagnostic) {},
	}
	ssaRes, err := buildssa.Analyzer.Run(ssaPass)
	if err != nil {
		panic(err)
	}

	nilPass := &analysis.Pass{
		Analyzer:  nilness.Analyzer,
		Fset:      fset,
		Files:     []*ast.File{file},
		Pkg:       pkg,
		TypesInfo: info,
		ResultOf:  map[*analysis.Analyzer]any{buildssa.Analyzer: ssaRes},
		Report: func(d analysis.Diagnostic) {
			pos := fset.Position(d.Pos)
			fmt.Printf("🔴 [SSA NILNESS] %s:%d:%d: %s\n", pos.Filename, pos.Line, pos.Column, d.Message)
		},
	}
	if _, err := nilness.Analyzer.Run(nilPass); err != nil {
		panic(err)
	}
}
