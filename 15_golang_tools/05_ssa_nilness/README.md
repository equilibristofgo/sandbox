# 05 · SSA `nilness` (Cazador Estático de Punteros Nulos)

## Qué hace y por qué es vital para un LLM local
Un `nil pointer dereference` en una rama de error rara vez aparece en el happy-path de un test, pero provoca un `panic` en producción. El analizador `golang.org/x/tools/go/analysis/passes/nilness` construye el grafo SSA (*Static Single Assignment*) del programa y prueba matemáticamente si un puntero es garantizadamente `nil` en una rama, **sin ejecutar el código y a 0 tokens**.

## Integración en `go-clef-agent` MCP
- **`internal/agent/static_analyzers.go`** (`RunStaticAnalyzers`): corre `buildssa` + `nilness` directamente en memoria sobre el paquete editado en Fase 3, antes de lanzar los tests.

## Comandos para la Demo (Terminal)
```bash
go run ./05_ssa_nilness
```

---

## 🎬 Guion del Clip (`clip_tool_05_ssa_nilness.mp4` · ~25 s)

- **[PLANO 1 · `05_ssa_nilness/main.go` mostrando `if u == nil { return "missing: " + u.Name }`]**  
  **Jose:** *"Otro fallo clásico que compila y pasa tests si nadie prueba el caso `nil`: acceder a `u.Name` justo dentro de la rama `if u == nil`."*
- **[TERMINAL · Ejecutar `go run ./05_ssa_nilness`]**  
  **Jose:** *"Usando el grafo SSA de `golang.org/x/tools/go/analysis/passes/nilness`, nuestro agente demuestra estáticamente que ahí hay una desreferencia a `nil` en la línea 10, antes siquiera de ejecutar un solo test."*
- **[RESULTADO · `🔴 [SSA NILNESS] user.go:10:22: nil dereference in field selection`]**
