# 08 · Delve (`dlv` + `rpc2` Snapshots Efímeros de Runtime)

## Qué hace y por qué es vital para un LLM local
Cuando un test falla por lógica (`expected 1700, got 2000`), el mensaje del test no dice **qué valores tenían las variables internas** en la línea del cálculo. En lugar de que el LLM meta `fmt.Println` a ciegas, Delve (`dlv`) pone un breakpoint efímero en la línea exacta, captura los argumentos, las variables locales (`discount = 0` por división entera `15 / 100`) y el call stack en un solo disparo, y se lo entrega al LLM.

## Integración en `go-clef-agent` MCP
- **`internal/debug/client.go`**: levanta `dlv test --headless` y habla por JSON-RPC v2 (`github.com/go-delve/delve/service/rpc2`) con timeout no bloqueante.
- Expuesto directamente como herramienta MCP **`go_debug_snapshot`** (`file`, `line`, `test_name`).

## Comandos para la Demo (Terminal)
```bash
# 1. Ver el fallo lógico del test (expected 1700, got 2000)
go test -v ./08_delve_dlv/...

# 2. Capturar en un solo disparo las variables locales con Delve en discount.go:6
dlv test ./08_delve_dlv --allow-non-terminal-interactive=true --init <(printf 'break discount.go:6\ncontinue\nargs\nlocals\nquit\n')
```

---

## 🎬 Guion del Clip (`clip_tool_08_delve.mp4` · ~30 s)

- **[PLANO 1 · `08_delve_dlv/discount.go` con `priceCents * (percent / 100)`]**  
  **Jose:** *"Cuando un test falla por un bug lógico —esperaba 1700 y devolvió 2000—, muchos agentes empiezan a llenar el archivo de `fmt.Println`."*
- **[TERMINAL · Ejecutar `dlv test ./08_delve_dlv` con breakpoint en línea 6]**  
  **Jose:** *"Nuestro servidor MCP expone `go_debug_snapshot` sobre **Delve `rpc2`**: lanza un breakpoint efímero sin bloquear, captura en un disparo `priceCents = 2000`, `percent = 15` y `discount = 0`, y le inyecta la foto exacta de memoria al LLM para que vea al instante la división entera."*
- **[RESULTADO · Salida `args` / `locals` de Delve mostrando `discount = 0`]**
