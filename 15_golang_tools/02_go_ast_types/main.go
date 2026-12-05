package main

import (
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
)

const sampleSource = `package demo

type Notifier interface {
	Send(to string, body string) error
	Channel() string
}

type EmailNotifier struct {
	Host string
}

func (e *EmailNotifier) Send(to string, body string) error {
	// Imagine 60 lines of SMTP logic here...
	return nil
}
`

func main() {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "sample.go", sampleSource, 0)
	if err != nil {
		panic(err)
	}

	// 1. AST Skeletonizing: solo firmas públicas (ahorro masivo de tokens)
	fmt.Println("=== 1. AST SKELETON (solo contratos públicos) ===")
	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Name.IsExported() {
			recv := ""
			if fn.Recv != nil && len(fn.Recv.List) > 0 {
				recv = fmt.Sprintf("(%s) ", types.ExprString(fn.Recv.List[0].Type))
			}
			fmt.Printf("func %s%s(...) /* body omitted */\n", recv, fn.Name.Name)
		}
	}

	// 2. go/types.MissingMethod: detectar método faltante a 0 tokens
	fmt.Println("\n=== 2. go/types.MissingMethod (0 tokens) ===")
	conf := types.Config{Importer: importer.Default()}
	pkg, err := conf.Check("demo", fset, []*ast.File{file}, nil)
	if err != nil {
		panic(err)
	}
	iface := pkg.Scope().Lookup("Notifier").Type().Underlying().(*types.Interface)
	ptrType := types.NewPointer(pkg.Scope().Lookup("EmailNotifier").Type())

	method, wrongType := types.MissingMethod(ptrType, iface, true)
	if method != nil {
		sig := strings.TrimPrefix(method.Type().String(), "func")
		fmt.Printf("❌ *EmailNotifier NO implementa Notifier (wrongType=%v)\n", wrongType)
		fmt.Printf("✨ Firma autogenerada (0 tokens): func (e *EmailNotifier) %s%s\n", method.Name(), sig)
	}
}
