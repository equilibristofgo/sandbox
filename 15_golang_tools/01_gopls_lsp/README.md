# 01 · `gopls` (LSP, Diagnósticos y Rename Zero-Token)

## Qué hace y por qué es vital para un LLM local
`gopls` es el servidor de lenguaje oficial de Go. En lugar de obligar al LLM a leer todo el repositorio para saber dónde se usa un struct o renombrar un símbolo sin dejar referencias rotas, `gopls` resuelve el grafo real de tipos y referencias en milisegundos con **0 tokens**.

## Integración en `go-clef-agent` MCP
- **`internal/lsp/client.go`**: conecta con `gopls mcp` para buscar símbolos (`go_search`), listar referencias (`go_symbol_references`) y obtener diagnósticos exactos de compilación tras cada parche (`go_diagnostics`).
- **`internal/agent/rename.go`**: cuando el objetivo es renombrar un símbolo (`refactor_rename`), ejecuta `gopls rename` directamente sobre el AST de todo el workspace sin llamar a Qwen (**0 tokens**).

## Comandos para la Demo (Terminal)
```bash
# 1. Ver todas las referencias exactas de Order (sin grep ciego)
gopls references 01_gopls_lsp/order.go:5:6

# 2. Renombrado determinista Zero-Token (modo diff sin tocar disco)
gopls rename -d 01_gopls_lsp/order.go:5:6 PurchaseOrder

# 3. Diagnósticos instantáneos del paquete
gopls check 01_gopls_lsp/order.go
```

---

## 🎬 Guion del Clip (`clip_tool_01_gopls.mp4` · ~25 s)

- **[PLANO 1 · Editor con `01_gopls_lsp/order.go` y `order_test.go`]**  
  **Jose:** *"Empezamos por la columna vertebral de nuestro agente: `gopls`. Si le pides a un LLM que renombre el struct `Order` a `PurchaseOrder` en un proyecto grande, suele dejarse archivos sin actualizar o inventar imports."*
- **[TERMINAL · Ejecutar `gopls references` y `gopls rename -d ... PurchaseOrder`]**  
  **Jose:** *"Con `gopls`, nuestro servidor MCP localiza cada referencia real del AST y genera el diff exacto en todos los archivos y tests... en milisegundos y gastando **cero tokens de IA**."*
- **[RESULTADO · Diff limpio de `order.go` y `order_test.go` en pantalla]**  
  **Jarvis:** *"Cero tokens para refactorizar y diagnósticos de compilación exactos en cada ronda del Embudo."*
