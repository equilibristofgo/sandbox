# 15 · Las 11 Herramientas de Go que Convierten un LLM Local 7B en Ingeniería Determinista

Colección autocontenida de demos (**rojo → verde**) para el Vídeo 5 de **Equilibristas de Golang** (*El Despertar de los Guardarraíles: Agente Neuro-Simbólico + MCP en Go*).

Cada carpeta explica **una herramienta concreta del ecosistema Go**, muestra un fallo real que un LLM suele cometer aunque el código "parezca correcto", incluye los comandos exactos para reproducirlo en 10 segundos, documenta **cómo se integra dentro de `go-clef-agent` MCP** y trae su **🎬 Guion de Clip** listo para grabar e insertar en el montaje final.

---

## 🗺️ Mapa de las 11 Herramientas

| # | Carpeta | Herramienta Go | Qué problema caza (0 tokens) | Integración en `go-clef-agent` MCP |
|---|---|---|---|---|
| 01 | [01_gopls_lsp](./01_gopls_lsp/) | `gopls` | Diagnósticos de compilación, referencias y `rename` AST | `internal/lsp/client.go` · `internal/agent/rename.go` |
| 02 | [02_go_ast_types](./02_go_ast_types/) | `go/parser` + `go/types` | Esqueletos AST, contratos entre paquetes y `MissingMethod` | `skeleton.go` · `sibling_contracts.go` · `interface_check.go` |
| 03 | [03_goimports](./03_goimports/) | `goimports` + `gofmt` | Imports rotos/huérfanos y formato canónico tras parchear | `internal/agent/patch.go` |
| 04 | [04_go_vet](./04_go_vet/) | `go vet` | Bugs que compilan (`copylocks`, `lostcancel`, `printf`) | `internal/agent/vet.go` |
| 05 | [05_ssa_nilness](./05_ssa_nilness/) | `analysis/passes/nilness` | Desreferencia garantizada a `nil` en SSA antes de los tests | `internal/agent/static_analyzers.go` |
| 06 | [06_fieldalignment](./06_fieldalignment/) | `fieldalignment` | Padding innecesario en structs de 64 bits (`24B → 16B`) | `internal/agent/static_analyzers.go` |
| 07 | [07_race_leaks](./07_race_leaks/) | `go test -race` + `NumGoroutine` | Data races y goroutines colgadas en canales | `race_filter.go` · `leak_detector.go` |
| 08 | [08_delve_dlv](./08_delve_dlv/) | `dlv` (`rpc2`) | Snapshot efímero de variables locales y call stack en fallo de test | `internal/debug/client.go` (`go_debug_snapshot`) |
| 09 | [09_golangci_ruleguard](./09_golangci_ruleguard/) | `golangci-lint` + `ruleguard` | **El Embudo y las Paredes**: reglas AST dinámicas `.clef/*.go` | `internal/agent/lint.go` (`go_add_style_rule`) |
| 10 | [10_gremlins_mutation](./10_gremlins_mutation/) | `gremlins` | Tests débiles que pasan en verde con mutantes vivos | `internal/agent/mutation.go` |
| 11 | [11_fuzz_and_escape](./11_fuzz_and_escape/) | `go test -fuzz` + `-gcflags="-m"` | Inputs que provocan `panic` y escapes al heap ocultos | `fuzz.go` · `optimizer.go` |

---

## ⚙️ Preparación Rápida (1 vez)

```bash
cd /home/jose/workspace/equilibristofgo/sandbox/15_golang_tools
go mod tidy
```

> **Nota para Continue.dev / MCP:** asegúrate de tener `go`, `gopls`, `ruleguard`, `golangci-lint`, `gremlins` y `dlv` enlazados en `~/.local/bin/` (el `PATH` del *login shell*), ya que Continue v2.0 sobrescribe `env.PATH` al lanzar servidores MCP.
