# 07 · `go test -race` + Detector de Fugas de Goroutines

## Qué hace y por qué es vital para un LLM local
El código concurrente generado por un LLM suele pasar `go test` normal en verde (por pura suerte de *timing*) mientras esconde *data races* o goroutines bloqueadas para siempre en canales sin receptor. El detector oficial `-race` instrumenta cada lectura/escritura en memoria y caza el conflicto al instante, mientras que el contador `runtime.NumGoroutine()` detecta fugas.

## Integración en `go-clef-agent` MCP
- **`internal/agent/race_filter.go`**: ejecuta `go test -race ./...`, extrae las líneas exactas de lectura/escritura en conflicto y las inyecta en el prompt de auto-reparación (como vimos en `05_singleton` y `09_online_store` con 20 compradores concurrentes).
- **`internal/agent/leak_detector.go`**: cuando el AST detecta `go` o `chan`, comprueba que no queden goroutines huérfanas al terminar los tests.

## Comandos para la Demo (Terminal · Rojo → Verde)
```bash
# 🔴 ROJO: sin -race parece pasar, pero con -race revienta con WARNING: DATA RACE
go test -v ./07_race_leaks/bad/...
go test -race -v ./07_race_leaks/bad/...

# 🟢 VERDE: sync/atomic + verificación de 0 goroutines fugadas
go test -race -v ./07_race_leaks/good/...
```

---

## 🎬 Guion del Clip (`clip_tool_07_race_leaks.mp4` · ~25 s)

- **[TERMINAL · Ejecutar `go test ./07_race_leaks/bad/...` → PASS engañosa]**  
  **Jose:** *"Mirad qué trampa tan peligrosa: `go test` normal dice `PASS` en verde... pero hay 20 goroutines escribiendo a la vez en el mismo `counter`."*
- **[TERMINAL · Ejecutar `go test -race ./07_race_leaks/bad/...` → `WARNING: DATA RACE`]**  
  **Jose:** *"En cuanto activamos `-race`, Go nos señala la línea exacta de la colisión. Nuestro agente parsea esa traza en `race_filter.go` y obliga al modelo a migrar a `sync/atomic` o `sync.Mutex`, además de comprobar que no se fugue ninguna goroutine."*
- **[TERMINAL · Ejecutar `go test -race ./07_race_leaks/good/...` → PASS limpia]**
