# 04 · `go vet` (Defectos Semánticos que SÍ Compilan)

## Qué hace y por qué es vital para un LLM local
Un código generado por un LLM puede compilar sin errores y esconder bombas de relojería silenciosas: copiar un `sync.Mutex` por valor (`copylocks`), crear un `context.WithCancel` y descartar `cancel` (`lostcancel`), o equivocar verbos de `fmt.Printf`. `go vet` los caza de forma determinista antes de correr los tests.

## Integración en `go-clef-agent` MCP
- **`internal/agent/vet.go`** (`RunGoVet`): se ejecuta en Fase 3 justo después de `gopls` y antes de `go test`. Si `go vet` reporta defectos, devuelve el diagnóstico exacto al bucle de reparación de Qwen.

## Comandos para la Demo (Terminal · Rojo → Verde)
```bash
# 🔴 ROJO: compila perfectamente, pero go vet caza copylocks y lostcancel
go build ./04_go_vet/bad/...
go vet ./04_go_vet/bad/...

# 🟢 VERDE: versión corregida con puntero y CancelFunc
go vet ./04_go_vet/good/...
```

---

## 🎬 Guion del Clip (`clip_tool_04_go_vet.mp4` · ~25 s)

- **[PLANO 1 · `04_go_vet/bad/vet_bugs.go`]**  
  **Jose:** *"Cuidado con confiar solo en que el código compile. Mirad este `SafeCounter`: `go build` pasa en verde, pero está copiando un `sync.Mutex` por valor y filtrando un `context.WithCancel`."*
- **[TERMINAL · Ejecutar `go build ./04_go_vet/bad/...` (pasa) y luego `go vet ./04_go_vet/bad/...` (falla en rojo)]**  
  **Jose:** *"`go vet` lo pilla al vuelo: `passes lock by value` y `lostcancel`. En nuestro MCP, `vet.go` bloquea el paso antes de los tests y obliga a Qwen a corregirlo con puntero y `CancelFunc`."*
- **[TERMINAL · Ejecutar `go vet ./04_go_vet/good/...` → limpio]**
