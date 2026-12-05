package main

import (
	"fmt"

	"golang.org/x/tools/imports"
)

// Código típico recién salido de un LLM: le falta importar "fmt" y "time",
// dejó "strings" sin usar y la indentación está rota.
const messyLLMCode = `package demo
import "strings"
func Greeting(name string) string {
return fmt.Sprintf("Hola %s (%s)", name, time.Now().Format(time.RFC3339))
}
`

func main() {
	clean, err := imports.Process("greeting.go", []byte(messyLLMCode), &imports.Options{
		Comments: true,
		TabIndent: true,
		TabWidth: 8,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println("=== ANTES (salida cruda del LLM) ===")
	fmt.Println(messyLLMCode)
	fmt.Println("=== DESPUÉS (goimports + gofmt, 0 tokens) ===")
	fmt.Print(string(clean))
}
