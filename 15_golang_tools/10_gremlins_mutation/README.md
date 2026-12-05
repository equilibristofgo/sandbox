# 10 · `gremlins` (Mutation Testing contra Tests "de Mentira")

## Qué hace y por qué es vital para un LLM local
Un LLM puede generar tests con 100% de cobertura de líneas que **no validan el comportamiento real** (por ejemplo, comprobar que `Dispense()` devuelve `true` sin comprobar que `m.Count` bajó de 2 a 1). **`gremlins`** muta automáticamente tu código (`m.Count--` → `m.Count++`, `<= 0` → `< 0`) y relanza `go test`. Si un mutante sobrevive (`LIVED`), tus tests son débiles.

## Integración en `go-clef-agent` MCP
- **`internal/agent/mutation.go`** (`RunMutationTesting`): corre `gremlins unleash` tras pasar los tests y reporta mutantes `LIVED` / `NOT COVERED` con archivo y línea exactos. En *Gumball Machine* (`03_state`), `gremlins` cazó literalmente `m.Count--` mutado a `m.Count++` pasando en verde.

## Comandos para la Demo (Terminal)
```bash
# 1. go test pasa en verde con TestDispenseWeak...
go test -v ./10_gremlins_mutation/...

# 2. ...pero gremlins destapa mutantes LIVED (m.Count-- -> m.Count++ y <= -> <)
gremlins unleash ./10_gremlins_mutation
```

---

## 🎬 Guion del Clip (`clip_tool_10_gremlins.mp4` · ~30 s)

- **[PLANO 1 · `10_gremlins_mutation/machine.go` y `TestDispenseWeak`]**  
  **Jose:** *"Cuidado con la trampa del 100% de cobertura: un modelo puede escribir un test que ejecuta `Dispense()` y comprueba que devuelve `true`... pero no comprueba si el contador bajó."*
- **[TERMINAL · Ejecutar `go test` (PASS) y luego `gremlins unleash .` (LIVED)]**  
  **Jose:** *"Mirad lo que hace `gremlins`: muta `m.Count--` a `m.Count++` —¡la máquina crea chicles al venderlos!— y el test sigue pasando. Con `gremlins` dentro de nuestro MCP, ningún test cosmético se cuela en el repositorio."*
- **[RESULTADO · Salida `LIVED` de `gremlins` señalando `machine.go:9` y `machine.go:12`]**
