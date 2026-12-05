# 09 · `golangci-lint` + `ruleguard` (El Embudo y las Paredes AST)

## Qué hace y por qué es vital para un LLM local
Un código generado por un 7B puede compilar y pasar tests... y ser arquitectónicamente inmantenible (lleno de `switch` gigantes o `time.Now()` hardcodeados). En lugar de inflar el *system prompt* con 200 líneas de reglas que el modelo acaba ignorando, **`ruleguard`** permite escribir reglas AST dinámicas en `.clef/*.go` que se cargan **sin recompilar**: cuestan **0 tokens** mientras el modelo lo haga bien y disparan un mensaje prescriptivo exacto en cuanto viola el patrón.

## Integración en `go-clef-agent` MCP
- **`internal/agent/lint.go`**: ejecuta `golangci-lint run ./...` y `ruleguard -rules .clef/*.go ./...` en Fase 3.
- Herramienta MCP **`go_add_style_rule`**: el humano (`-human`) o el cliente IDE puede inyectar nuevas reglas de `ruleguard` o linters en `.golangci.yml` sobre la marcha en ~0,15 s.

## Comandos para la Demo (Terminal · Rojo → Verde)
```bash
# 🔴 ROJO: ruleguard intercepta el anti-patrón switch d.Kind con mensaje prescriptivo
ruleguard -rules 09_golangci_ruleguard/.clef/gof_strategy.go ./09_golangci_ruleguard/bad/...

# 🟢 VERDE: versión Strategy idiomática pasa con 0 diagnósticos (0 tokens gastados)
ruleguard -rules 09_golangci_ruleguard/.clef/gof_strategy.go ./09_golangci_ruleguard/good/...
```

---

## 🎬 Guion del Clip (`clip_tool_09_ruleguard.mp4` · ~30 s)

- **[PLANO 1 · Split de `09_golangci_ruleguard/.clef/gof_strategy.go` y `bad/duck.go`]**  
  **Jose:** *"Esta es la pieza estrella del Embudo: `ruleguard`. En solo 6 líneas de Go definimos una pared AST que prohíbe hacer `switch d.Kind` y prescribe el patrón Strategy."*
- **[TERMINAL · Ejecutar `ruleguard -rules ... ./09_golangci_ruleguard/bad/...` → falla con el mensaje prescriptivo]**  
  **Jose:** *"Si el 7B cae en un `switch` monolítico, choca contra la pared. Si lo hace bien con funciones `FlyBehavior`..."*
- **[TERMINAL · Ejecutar `ruleguard -rules ... ./09_golangci_ruleguard/good/...` → 0 avisos]**  
  **Jose:** *"...coste **cero tokens** en el prompt y arquitectura verificada en cada commit."*
