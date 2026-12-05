# 03 · `goimports` + `gofmt` (Imports Automáticos y Formato Canónico)

## Qué hace y por qué es vital para un LLM local
En Go, un `import` sin usar o que falta es un **error de compilación**. Los modelos locales 7B/14B fallan muchísimo aquí al aplicar parches parciales: añaden `time.Now()` pero olvidan importar `"time"`, o borran una llamada y dejan `"strings"` huérfano. En vez de gastar otra ronda entera de inferencia corrigiendo imports, `goimports` los resuelve y aplica `gofmt` determinísticamente en milisegundos (**0 tokens**).

## Integración en `go-clef-agent` MCP
- **`internal/agent/patch.go`** (`ApplyPatchOrFullCodeForFile`): ejecuta `imports.Process(...)` automáticamente después de cada parche de Qwen o edición humana (`-human`), antes siquiera de invocar a `gopls`.

## Comandos para la Demo (Terminal)
```bash
go run ./03_goimports
```

---

## 🎬 Guion del Clip (`clip_tool_03_goimports.mp4` · ~20 s)

- **[PLANO 1 · `03_goimports/main.go` mostrando `messyLLMCode` con `"strings"` sin usar y sin `"fmt"` ni `"time"`]**  
  **Jose:** *"Un clásico con modelos pequeños: generan la función bien, pero olvidan importar `time` o dejan un `strings` huérfano, y en Go eso rompe la compilación."*
- **[TERMINAL · Ejecutar `go run ./03_goimports`]**  
  **Jose:** *"En lugar de quemar otra ronda de inferencia para arreglar imports, nuestro `patch.go` pasa `golang.org/x/tools/imports` al vuelo tras cada parche: borra lo que sobra, añade lo que falta y deja el código con `gofmt` canónico a cero tokens."*
