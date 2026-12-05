# 06 · `fieldalignment` (Optimización de Padding y Memoria en Structs)

## Qué hace y por qué es vital para un LLM local
Los LLMs ordenan los campos de un `struct` por orden semántico (`bool`, `int64`, `bool`), lo que en CPUs de 64 bits genera huecos de *padding* y desperdicia hasta un 33% de memoria por instancia (y más presión en el Garbage Collector). El analizador `fieldalignment` calcula el tamaño exacto y avisa al instante cuándo reordenar campos ahorra RAM.

## Integración en `go-clef-agent` MCP
- **`internal/agent/static_analyzers.go`** (`RunStaticAnalyzers`): emite avisos `[MEMORY LAYOUT OPTIMIZER]` en Fase 3 cada vez que un struct recién generado tiene padding evitable (como vimos en `03_state/gumball.go` bajando de 24 a 16 bytes).

## Comandos para la Demo (Terminal)
```bash
go run ./06_fieldalignment
```

---

## 🎬 Guion del Clip (`clip_tool_06_fieldalignment.mp4` · ~20 s)

- **[PLANO 1 · `06_fieldalignment/main.go` comparando `BadEvent` vs `GoodEvent`]**  
  **Jose:** *"Un LLM rara vez piensa en el layout de memoria de 64 bits. Fijaos en `BadEvent`: `bool`, `int64`, `bool` ocupa **24 bytes**, mientras que los mismos 3 campos reordenados en `GoodEvent` ocupan **16 bytes**."*
- **[TERMINAL · Ejecutar `go run ./06_fieldalignment`]**  
  **Jose:** *"`fieldalignment` nos da esta auditoría gratis dentro del MCP: `struct of size 24 could be 16` — un 33% menos de RAM sin tocar lógica."*
