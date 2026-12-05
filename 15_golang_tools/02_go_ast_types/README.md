# 02 · `go/parser` + `go/types` (AST Skeletonizing y `MissingMethod`)

## Qué hace y por qué es vital para un LLM local
La biblioteca estándar de Go trae su propio parser AST (`go/parser`) y type-checker (`go/types`). Con ellos resolvemos dos problemas críticos de un modelo 7B:
1. **Compresión quirúrgica de contexto**: en vez de pasar 500 líneas de implementación de paquetes hermanos, extraemos solo sus firmas exportadas (`/* body omitted */`) — esto redujo un **-92,2%** el gasto de tokens en *Pet Clinic*.
2. **Satisfacción de interfaces a 0 tokens**: `types.MissingMethod` detecta qué método exacto le falta a un struct para implementar una interfaz y genera su firma exacta sin inventar parámetros.

## Integración en `go-clef-agent` MCP
- **`internal/agent/skeleton.go`** y **`internal/agent/sibling_contracts.go`**: inyectan contratos exportados de paquetes hermanos antes de que Qwen escriba código.
- **`internal/agent/interface_check.go`**: usa `go/types.MissingMethod` para generar stubs de métodos faltantes.

## Comandos para la Demo (Terminal)
```bash
go run ./02_go_ast_types
```

---

## 🎬 Guion del Clip (`clip_tool_02_ast_types.mp4` · ~30 s)

- **[PLANO 1 · `02_go_ast_types/main.go` mostrando `Notifier` y `EmailNotifier`]**  
  **Jose:** *"En Go no dependemos de regex frágiles para entender el código: `go/parser` y `go/types` vienen en la librería estándar."*
- **[TERMINAL · Ejecutar `go run ./02_go_ast_types`]**  
  **Jose:** *"Mirad dos trucos que ahorran miles de tokens en nuestro MCP: primero, colapsamos los cuerpos de funciones para pasarle al 7B solo las firmas exportadas de los paquetes hermanos; segundo, `types.MissingMethod` detecta al instante que a `*EmailNotifier` le falta `Channel() string` y le entrega la firma exacta."*
- **[RESULTADO · Salida `✨ Firma autogenerada (0 tokens): func (e *EmailNotifier) Channel() string`]**  
  **Jose:** *"Cero alucinaciones de firmas entre paquetes."*
