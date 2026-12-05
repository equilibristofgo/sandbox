# 11 · `go test -fuzz` + Escape Analysis (`-gcflags="-m"`)

## Qué hace y por qué es vital para un LLM local
Dos superpoderes nativos del toolchain de Go sin instalar nada extra:
1. **Fuzzing nativo (`go test -fuzz`)**: bombardea parsers y funciones de entrada con miles de inputs aleatorios en 2 segundos para cazar `panic` o `index out of range` que los tests manuales no previeron.
2. **Escape Analysis (`-gcflags="-m"`)**: el compilador te dice exactamente qué variables escapan al *heap* (`moved to heap: v`) y cuáles se quedan gratis en el *stack*, ideal para auditar código de alto rendimiento generado por IA.

## Integración en `go-clef-agent` MCP
- **`internal/agent/fuzz.go`**: lanza fuzzing rápido antipanic acotado en tiempo (`-fuzztime=3s`).
- **`internal/agent/optimizer.go`**: ejecuta `-gcflags="-m"` y `-benchmem` para detectar asignaciones innecesarias al heap.

## Comandos para la Demo (Terminal)
```bash
# 1. Fuzzing nativo antipanic (miles de ejecuciones en 2 segundos)
go test -fuzz=FuzzParseKeyValue -fuzztime=2s ./11_fuzz_and_escape/...

# 2. Escape analysis del compilador (AllocateOnHeap vs KeepOnStack)
go build -gcflags="-m" ./11_fuzz_and_escape/...
```

---

## 🎬 Guion del Clip (`clip_tool_11_fuzz_escape.mp4` · ~25 s)

- **[TERMINAL · Ejecutar `go test -fuzz=FuzzParseKeyValue -fuzztime=2s ./11_fuzz_and_escape/...`]**  
  **Jose:** *"Para cerrar el arsenal, dos joyas nativas de Go. Primero, `go test -fuzz`: en solo dos segundos lanza decenas de miles de entradas mutadas contra tu parser para asegurar cero `panic`."*
- **[TERMINAL · Ejecutar `go build -gcflags="-m" ./11_fuzz_and_escape/...`]**  
  **Jose:** *"Y segundo, `-gcflags="-m"`: el propio compilador nos canta qué variables escapan al heap (`moved to heap: v`) frente a las que se quedan gratis en el stack. Todo determinista, todo local y todo a cero tokens."*
