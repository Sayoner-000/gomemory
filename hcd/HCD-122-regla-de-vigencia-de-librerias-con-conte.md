# Regla de vigencia de librerías con Context7 anónimo y registros abiertos

ID: HCD-122
Tipo: evolution
Carril: fast
Motivo: Vía rápida — regla acotada y decidida por la persona; amplía la Política Context7 ya existente sin decisiones abiertas

## Intención
Que toda dependencia nueva o actualizada en una unidad HCD se valide de forma abierta, sin clave: con Context7 anónimo y con el comando público del registro de su ecosistema. La regla queda declarada en la constitución (§0) y en el Playbook (HCD-DEPS-01), y la citan /hcd-define y /hcd-fusion.


## Alcance
Incluido: las piezas siguientes.
- Constitución (`infrastructure/templates/speckit-constitution-gen.md`), §0 «Política Context7»: añadir «Validación abierta». Context7 se usa de forma anónima, por MCP o con la CLI `ctx7`, sin clave; la clave solo amplía el límite. La versión estable se contrasta con el comando público del registro de cada ecosistema (Go, npm, PyPI y Maven). Si Context7 responde 429 o no está disponible, se usa el registro y se declara. Sube a 2.4.0.
- Playbook (`infrastructure/templates/hcd/hcd-playbook.md`): nueva regla HCD-DEPS-01 «Vigencia de librerías» y su fila §0 en Engineering Guardrails.
- Skills: `hcd-define` registra la validación en «Antecedentes e impacto» cuando el alcance añade o actualiza dependencias; `hcd-fusion` trata como bloqueo presunto una dependencia nueva o actualizada sin esa validación.
- Huellas en `domain/seed.go`: la constitución y el Playbook mueven su huella vigente a `PreviousDefaultSHA256`.
- Prueba contractual nueva, `tests/contract/hcd122_deps_test.go`, y entrada en el CHANGELOG.

Excluido: lo siguiente.
- Cambios en el motor: no hay una puerta automática sobre los manifiestos (memoria 2639: nada en el motor sin evidencia de un piloto).
- Auditar ahora las dependencias de gomemory y pi-gomemory.
- Escáner de vulnerabilidades: ya lo exige el paso 5 de la §0 y no cambia.
- pi-gomemory: hereda las skills y la constitución de gomemory (memoria 2710).
- Release, que va por `gitlab-release`.

## ¿Qué pasa si no lo hacemos?
La §0 exige usar Context7 y la fuente oficial, pero ninguna regla HCD ni ninguna skill lo activa. La validación de una librería nueva depende de que el agente se acuerde. Tampoco se dice cómo validar sin clave, así que quien no tenga API puede creer que la regla no le aplica. La persona lo señaló literalmente: «no sé si está declarada la regla para validar».

## Alternativa más barata
Añadir solo una línea a la §0 no haría que HCD la aplicara, porque las skills no la citarían. Una puerta en el motor costaría más y contradice la memoria 2639. Lo mínimo eficaz es la regla en el Playbook más una línea en `hcd-define` y otra en `hcd-fusion`.

## Antecedentes e impacto
- Context7 funciona sin autenticación, por MCP y con la CLI `ctx7`, con un límite menor. Sin clave, un 429 sugiere crear una clave gratuita. Fuente: Context7 `/upstash/context7`, `docs/api-guide.mdx` y `packages/mcp/src/lib/api.ts`, consultados en esta unidad.
- HCD-120 añadió HCD-QUALITY y `/hcd-fusion`. HCD-121 dejó la constitución en 2.3.1, sin fechas en la cabecera.
- Impacto: el catálogo `PinnedDocs` y `UpgradePristineSeeds`. Mover las huellas cambia `constitution_revision` y `playbook_revision`, así que en la ceremonia completa las unidades aprobadas antes marcarán `norms_changed`, que es lo esperado. Las skills se instalan con `InstallAgentSkill`; su tamaño sigue por debajo del límite.


## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->


## Checklist
- [x] 1. Declarar la validación abierta en la §0, HCD-DEPS-01 en el Playbook y sus citas en `hcd-define` y `hcd-fusion`, y mover las dos huellas → `go test ./tests/contract -run '^(TestHCDDeps|TestHCDFusion)$' -count=1 && go test ./domain -count=1`
- [x] 2. Añadir la entrada al CHANGELOG → `grep -q 'HCD-122' CHANGELOG.md`
- [x] 3. Ejecutar la regresión completa y la verificación de documentos (regresión, sin rojo) → `go vet ./... && gofmt -l . | (! grep .) && go test ./... -count=1 && python3 scripts/verify_docs.py`

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-20 07:18 -05:00 · tarea 1 · rojo observado · caducada · `go test ./tests/contract -run '^(TestHCDDeps|TestHCDFusion)$' -count=1 && go test ./domain -count=1` (salida 1)
          --- FAIL: TestHCDDeps/constitucion (0.00s)
              hcd122_deps_test.go:34: falta "**Versión:** 2.4.0"
              hcd122_deps_test.go:36: falta "#### Validación abierta"
              hcd122_deps_test.go:36: falta "sin clave"
              hcd122_deps_test.go:36: falta "`ctx7`"
              hcd122_deps_test.go:36: falta "429"
              hcd122_deps_test.go:36: falta "go list -m -u"
              hcd122_deps_test.go:36: falta "npm view"
              hcd122_deps_test.go:36: falta "pip index versions"
              hcd122_deps_test.go:36: falta "mvn versions:display-dependency-updates"
              hcd122_deps_test.go:36: falta "HCD-DEPS-01"
          --- FAIL: TestHCDDeps/playbook (0.00s)
              hcd122_deps_test.go:43: falta la sección "### HCD-DEPS-01. Vigencia de librerías"
          --- FAIL: TestHCDDeps/skills (0.00s)
              hcd122_deps_test.go:49: falta "HCD-DEPS-01"
              hcd122_deps_test.go:49: falta "Context7"
              hcd122_deps_test.go:50: falta "HCD-DEPS-01"
      FAIL
      FAIL	mem/tests/contract	0.558s
      FAIL
- 2026-12-20 07:18 -05:00 · tarea 1 · verde · caducada · `go test ./tests/contract -run '^(TestHCDDeps|TestHCDFusion)$' -count=1 && go test ./domain -count=1` (salida 0)
      ok  	mem/tests/contract	0.341s
      ok  	mem/domain	0.316s
- 2026-12-20 07:18 -05:00 · tarea 2 · rojo observado · caducada · `grep -q 'HCD-122' CHANGELOG.md` (salida 1)
- 2026-12-20 07:19 -05:00 · tarea 2 · verde · vigente · `grep -q 'HCD-122' CHANGELOG.md` (salida 0)
- 2026-12-20 07:19 -05:00 · tarea 3 · verde · vigente · `go vet ./... && gofmt -l . | (! grep .) && go test ./... -count=1 && python3 scripts/verify_docs.py` (salida 0)
      ok  	mem/adapters/secondary/hostbind	0.394s
      ok  	mem/adapters/secondary/i18n	0.155s
      ok  	mem/adapters/secondary/launcher	0.707s
      ok  	mem/adapters/secondary/persistence	37.167s
      ok  	mem/adapters/secondary/release	0.626s
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	0.301s
      ok  	mem/adapters/secondary/speckit	0.168s
      ok  	mem/adapters/secondary/tokens	0.160s
      ok  	mem/adapters/secondary/usage	0.228s
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	90.900s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	0.437s
      ok  	mem/domain/i18n	0.138s
      ok  	mem/infrastructure	3.371s
      ok  	mem/tests/contract	140.128s
      ok  	mem/tests/integration	76.297s
      ?   	mem/version	[no test files]
      Guías HTML, versiones y enlaces locales correctos.
- 2026-12-20 07:21 -05:00 · tarea 1 · verde · vigente · `go test ./tests/contract -run '^(TestHCDDeps|TestHCDFusion)$' -count=1 && go test ./domain -count=1` (salida 0)
      ok  	mem/tests/contract	0.419s
      ok  	mem/domain	0.325s

## Siguiente
Cerrada con aprobación sobre la revisión 76d6272a86da.

## Fusión
work_revision: 76d6272a86da
Huella: constitution_revision b1ba8bb4d6a2 · playbook_revision 8bda95f63d4c
Resultado: omitida: Vía rápida sin señales. Ningún archivo tocado pasa de 1000 líneas, no hay ciclos nuevos y en producción solo cambian unas líneas de huellas en `domain/seed.go`. El resto son plantillas de texto y una prueba contractual. No hay dependencias nuevas, así que HCD-DEPS-01 no aplica.
