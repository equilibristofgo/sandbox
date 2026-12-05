package main

import (
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"unsafe"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/fieldalignment"
	"golang.org/x/tools/go/analysis/passes/inspect"
)

// ❌ Desordenado: 24 bytes en arquitectura de 64 bits (8 bytes desperdiciados en padding).
type BadEvent struct {
	Active bool  // 1 byte + 7 padding
	ID     int64 // 8 bytes
	Retry  bool  // 1 byte + 7 padding
}

// ✅ Reordenado: 16 bytes exactos (-33% RAM por instancia).
type GoodEvent struct {
	ID     int64 // 8 bytes
	Active bool  // 1 byte
	Retry  bool  // 1 byte + 6 padding
}

const sampleStruct = `package demo
type BadEvent struct {
	Active bool
	ID     int64
	Retry  bool
}
`

func main() {
	fmt.Printf("sizeof(BadEvent)  = %d bytes\n", unsafe.Sizeof(BadEvent{}))
	fmt.Printf("sizeof(GoodEvent) = %d bytes (-33%% RAM)\n\n", unsafe.Sizeof(GoodEvent{}))

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "event.go", sampleStruct, 0)
	if err != nil {
		panic(err)
	}
	info := &types.Info{
		Types: make(map[ast.Expr]types.TypeAndValue),
		Defs:  make(map[*ast.Ident]types.Object),
		Uses:  make(map[*ast.Ident]types.Object),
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

	pass := &analysis.Pass{
		Analyzer:   fieldalignment.Analyzer,
		Fset:       fset,
		Files:      []*ast.File{file},
		Pkg:        pkg,
		TypesInfo:  info,
		TypesSizes: types.SizesFor("gc", "amd64"),
		ResultOf:   map[*analysis.Analyzer]any{inspect.Analyzer: inspRes},
		Report: func(d analysis.Diagnostic) {
			pos := fset.Position(d.Pos)
			fmt.Printf("📐 [FIELDALIGNMENT] %s:%d:%d: %s\n", pos.Filename, pos.Line, pos.Column, d.Message)
		},
	}
	if _, err := fieldalignment.Analyzer.Run(pass); err != nil {
		panic(err)
	}
}
