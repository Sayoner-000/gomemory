# TestHookExpandInstinctsTwoProjects falla en Windows cuando el plegado del stop vence su plazo

ID: HCD-094
Tipo: fix
Carril: fast
Motivo: Fallo intermitente de CI con causa identificada y corrección acotada a la prueba, sin decisiones abiertas

## Intención
Que la prueba de integración de instincts entre dos proyectos no falle en runners lentos cuando el primer plegado del hook `stop` vence su plazo de 2 s, reintentando solo el `stop`, que es idempotente, igual que el producto vuelve a plegar en el siguiente `stop` o `session-start`.

## Reproducción
CI del push de la rama de HCD-093 (run 47938100731, job «Windows (Go y binario del release)»): `tests/integration/hook_expand_test.go` `TestHookExpandInstinctsTwoProjects` falló con «mem hook expand [stop] tardó 2.5177946s» y `instincts list` vacío (`[]`). El mismo test pasó en el run del PR y en el resto de jobs. Causa: el `stop` pliega la cola con un plazo propio de 2 s (`expandFoldBudget`); en el primer proyecto ese plegado abre y migra la base y el store global, y en Windows puede vencer. Por diseño la cola se conserva y se pliega en el siguiente `stop` o `session-start` (`runDeferredFold`), pero la prueba lista justo después de un único `stop`. No guarda relación con HCD-093.

Repetir hooks en las pruebas no es seguro en general (memoria 808: `post-tool` encola y `pre-tool` cuenta aunque la decisión venza). El `stop` sí lo es: no encola ni cuenta, y `Fold` es idempotente por id de observación (`instinct_folded` con `INSERT OR IGNORE`), así que un reintento tras un plegado a medias no duplica observaciones.

En local el plegado no vence solo, así que la reproducción lo fuerza: una prueba nueva toma la base del proyecto en exclusiva (`BEGIN EXCLUSIVE`) durante el primer `stop`, de modo que el plegado espera más que su plazo de 2 s igual que en el runner de Windows. Comprobación de la reproducción: `go test ./tests/integration -run '^TestHCD094PlegadoVencidoSeCompletaEnElSiguienteStop$' -count=1 -v` (rojo con un solo `stop`).

## Alcance
Incluido: un helper `foldAndListInstincts` en `tests/integration/hook_expand_test.go` que ejecuta `stop` y lista; si el instinct aún no aparece (o no es global cuando se espera), repite solo el `stop` hasta 5 veces y registra con `t.Logf` cuántos intentos hicieron falta y los `expand.timeout`. `TestHookExpandInstinctsTwoProjects` lo usa y conserva intactas sus aserciones (16 observaciones exactas, confianza, ámbito global en el segundo proyecto). La prueba nueva `TestHCD094PlegadoVencidoSeCompletaEnElSiguienteStop` fuerza el plegado vencido con la base tomada en exclusiva y exige que el siguiente `stop` pliegue las 16 observaciones sin duplicar. Un comentario explica por qué repetir el `stop` es seguro y repetir otros hooks no.

Excluido: cambiar `expandFoldBudget` o el plegado diferido; repetir `pre-tool` o `post-tool`; otras pruebas de rendimiento de Windows.

Normas aplicables: Constitución §10 (pruebas deterministas, sin ocultar fallos reales); Playbook HCD-DEF-01 y HCD-EVIDENCE-01.

## ¿Qué pasa si no lo hacemos?
El CI de Windows de `main` falla de forma intermitente por un plazo que el producto ya tolera, y tapa fallos reales.

## Alternativa más barata
Subir el plazo de plegado o saltar la prueba en Windows: cambia el producto u oculta la prueba. Repetir el `stop` reproduce lo que hace el producto y mantiene las aserciones exactas.

## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->

## Checklist
- [x] 1. La reproducción ya no falla → `go test ./tests/integration -run '^TestHCD094PlegadoVencidoSeCompletaEnElSiguienteStop$' -count=1 -v`
- [x] 3. Usar el helper en `TestHookExpandInstinctsTwoProjects` sin cambiar sus aserciones → `go test ./tests/integration -run '^TestHookExpandInstinctsTwoProjects$' -count=1 -v`
- [x] 2. Pasar la regresión completa → `go build ./... && go vet ./... && go test -race ./... -count=1`

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-07 18:03 -05:00 · tarea 1 · verde · caducada · `go test ./tests/integration -run '^TestHookExpandInstinctsTwoProjects$' -count=1 -v` (salida 0)
      === RUN   TestHookExpandInstinctsTwoProjects
          hook_expand_test.go:105: mem hook expand [pre-tool] tardó 320.615792ms
      --- PASS: TestHookExpandInstinctsTwoProjects (1.59s)
      PASS
      ok  	mem/tests/integration	1.944s
- 2026-12-07 18:03 -05:00 · tarea 2 · verde · caducada · `go build ./... && go vet ./... && go test -race ./... -count=1` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	8.605s
      ok  	mem/adapters/secondary/hostbind	1.324s
      ok  	mem/adapters/secondary/i18n	1.174s
      ok  	mem/adapters/secondary/launcher	1.617s
      ok  	mem/adapters/secondary/persistence	167.848s
      ok  	mem/adapters/secondary/release	1.661s
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	1.240s
      ok  	mem/adapters/secondary/speckit	1.151s
      ok  	mem/adapters/secondary/tokens	1.149s
      ok  	mem/adapters/secondary/usage	1.145s
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	160.720s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	1.699s
      ok  	mem/domain/i18n	1.149s
      ok  	mem/infrastructure	11.211s
      ok  	mem/tests/contract	142.217s
      ok  	mem/tests/integration	199.763s
      ?   	mem/version	[no test files]
- 2026-12-07 18:08 -05:00 · tarea 1 · rojo observado · caducada · `go test ./tests/integration -run '^TestHCD094PlegadoVencidoSeCompletaEnElSiguienteStop$' -count=1 -v` (salida 1)
      === RUN   TestHCD094PlegadoVencidoSeCompletaEnElSiguienteStop
          hook_expand_test.go:190: mem hook expand [pre-tool] tardó 310.395292ms
          hook_expand_test.go:203: mem hook expand [stop] tardó 4.010178708s
          hook_expand_test.go:205: tras un plegado vencido, el siguiente stop debe plegar las 16 observaciones sin duplicar: []
               expand.timeout: []
      --- FAIL: TestHCD094PlegadoVencidoSeCompletaEnElSiguienteStop (5.23s)
      FAIL
      FAIL	mem/tests/integration	5.565s
      FAIL
- 2026-12-07 18:08 -05:00 · tarea 1 · verde · vigente · `go test ./tests/integration -run '^TestHCD094PlegadoVencidoSeCompletaEnElSiguienteStop$' -count=1 -v` (salida 0)
      === RUN   TestHCD094PlegadoVencidoSeCompletaEnElSiguienteStop
          hook_expand_test.go:190: mem hook expand [pre-tool] tardó 301.380584ms
          hook_expand_test.go:203: mem hook expand [stop] tardó 4.012133708s
          hook_expand_test.go:203: plegado completo en el stop 2 (expand.timeout: [])
      --- PASS: TestHCD094PlegadoVencidoSeCompletaEnElSiguienteStop (5.17s)
      PASS
      ok  	mem/tests/integration	5.423s
- 2026-12-07 18:08 -05:00 · tarea 2 · verde · vigente · `go build ./... && go vet ./... && go test -race ./... -count=1` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	8.666s
      ok  	mem/adapters/secondary/hostbind	1.303s
      ok  	mem/adapters/secondary/i18n	1.146s
      ok  	mem/adapters/secondary/launcher	1.634s
      ok  	mem/adapters/secondary/persistence	168.496s
      ok  	mem/adapters/secondary/release	1.654s
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	1.234s
      ok  	mem/adapters/secondary/speckit	1.156s
      ok  	mem/adapters/secondary/tokens	1.155s
      ok  	mem/adapters/secondary/usage	1.151s
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	158.400s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	1.680s
      ok  	mem/domain/i18n	1.136s
      ok  	mem/infrastructure	11.144s
      ok  	mem/tests/contract	145.388s
      ok  	mem/tests/integration	199.267s
      ?   	mem/version	[no test files]

## Siguiente
Cerrada con aprobación sobre la revisión 51447c6a1194.
