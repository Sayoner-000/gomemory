# Constitución estándar sin fecha de corte ni enmiendas y ADR sin excepciones §25

ID: HCD-121
Tipo: technical
Carril: fast
Motivo: Vía rápida — cambio editorial acotado, decidido por la persona, sin decisiones abiertas

## Intención
Que la plantilla de la constitución no fije fechas (fecha de corte ni última enmienda), porque se reflejan en el historial de la rama, y que los ADR del proyecto no citen excepciones §25 que la constitución estándar ya no tiene.


## Alcance
Incluido: las cinco piezas siguientes.
- Plantilla `infrastructure/templates/speckit-constitution-gen.md`: quitar las líneas «**Fecha de corte:**» y «**Última enmienda:**», reescribir la única mención en el cuerpo («a la fecha de corte», §2) y subir la versión a 2.3.1 (cambio editorial).
- Huella en `domain/seed.go`: `DefaultSHA256` pasa a la huella nueva y la 2.3.0 (`b1ba8bb4…`) pasa a `PreviousDefaultSHA256`, para que `mem update` actualice solas las copias sin editar.
- Guía contractual en `tests/contract/hcd120_fusion_test.go`: exigir la versión 2.3.1 y la ausencia de ambas líneas.
- ADR `docs/adr/0001` y `docs/adr/0002` y `docs/architecture.md`: dejar de citar las excepciones §25.1 y §25.2, que ya no existen tras restaurar la constitución estándar.
- Entrada en el CHANGELOG `[Unreleased]`.

Excluido: lo siguiente.
- Los fixtures `tests/integration/testdata/golden_structural/` y `tests/testdata/compression_corpus/`, que son corpus históricos de memorias y no la plantilla.
- Las auditorías en `docs/audits/`, que son registro histórico.
- La release y el tag, que van por `gitlab-release`.
- Cambios en pi-gomemory.

## ¿Qué pasa si no lo hacemos?
Cada proyecto recibe una constitución con fechas fijas que no corresponden a su rama ni a su historia. La persona lo pidió literalmente: «estas se verán reflejadas a medida que la rama cambie, no las dejes marcadas». Además, los ADR citan una §25 que ya no existe en la constitución del proyecto.

## Alternativa más barata
Borrar solo las líneas sin mover la huella dejaría `TestPinnedDocs_HuellaActualCoincideConLaPlantilla` en rojo. Peor aún, si se forzara, las copias sin editar de la 2.3.0 se marcarían como «personalizadas» y no se actualizarían. Mover la huella es el mínimo que conserva la actualización automática.

## Antecedentes e impacto
- HCD-120 (v2.75.0) publicó la constitución 2.3.0 con la §16.1. La persona decidió el 2026-12-20 usar la constitución estándar sin excepciones (memoria 2707).
- Impacto: el catálogo `PinnedDocs` (`domain/seed.go`), `UpgradePristineSeeds` (`application/usecases/seed_upgrade.go:35`) y `ResolvePinnedDoc`, que calcula la huella de normas de HCD (`application/usecases/hcd.go:66`). Mover la huella cambia `constitution_revision`, y en la ceremonia completa las unidades aprobadas antes marcarán `norms_changed`, que es el comportamiento esperado.


## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->


## Checklist
- [x] 1. Quitar «Fecha de corte» y «Última enmienda» de la plantilla, subirla a 2.3.1 y mover su huella → `go test ./tests/contract -run '^TestHCDFusion$' -count=1 && go test ./domain -run '^TestPinnedDocs_' -count=1`
- [x] 2. Retirar las citas a §25 de los ADR y de `architecture.md` y añadir la entrada al CHANGELOG → `! git grep -n '§25' -- docs/adr docs/architecture.md && grep -q 'HCD-121' CHANGELOG.md` (sin rojo de los ADR: esas ediciones se aplicaron antes de abrir la unidad; el rojo lo da la entrada del CHANGELOG)
- [x] 3. Ejecutar la regresión completa y la verificación de documentos (regresión, sin rojo) → `go vet ./... && gofmt -l . | (! grep .) && go test ./... -count=1 && python3 scripts/verify_docs.py`

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-20 07:12 -05:00 · tarea 1 · rojo observado · caducada · `go test ./tests/contract -run '^TestHCDFusion$' -count=1 && go test ./domain -run '^TestPinnedDocs_' -count=1` (salida 1)
      --- FAIL: TestHCDFusion (0.00s)
          --- FAIL: TestHCDFusion/constitucion (0.00s)
              hcd120_fusion_test.go:26: falta "**Versión:** 2.3.1"
              hcd120_fusion_test.go:30: la plantilla no debe contener "Fecha de corte"
              hcd120_fusion_test.go:30: la plantilla no debe contener "Última enmienda"
              hcd120_fusion_test.go:30: la plantilla no debe contener "fecha de corte"
      FAIL
      FAIL	mem/tests/contract	0.587s
      FAIL
- 2026-12-20 07:13 -05:00 · tarea 1 · verde · caducada · `go test ./tests/contract -run '^TestHCDFusion$' -count=1 && go test ./domain -run '^TestPinnedDocs_' -count=1` (salida 0)
      ok  	mem/tests/contract	0.345s
      ok  	mem/domain	0.224s
- 2026-12-20 07:13 -05:00 · tarea 2 · rojo observado · caducada · `! git grep -n '§25' -- docs/adr docs/architecture.md && grep -q 'HCD-121' CHANGELOG.md` (salida 1)
      docs/adr/0001-migracion-al-abrir-la-base.md:41:- **Constitución estándar (2026-12-20)**: el proyecto usa la constitución por defecto, sin la sección de excepciones donde esta decisión figuraba como §25.1. La decisión y sus controles compensatorios siguen vigentes como criterio técnico registrado en esta ADR.
- 2026-12-20 07:13 -05:00 · tarea 2 · falló · caducada · `! git grep -n '§25' -- docs/adr docs/architecture.md && grep -q 'HCD-121' CHANGELOG.md` (salida 1)
      docs/adr/0001-migracion-al-abrir-la-base.md:41:- **Constitución estándar (2026-12-20)**: el proyecto usa la constitución por defecto, sin la sección de excepciones donde esta decisión figuraba como §25.1. La decisión y sus controles compensatorios siguen vigentes como criterio técnico registrado en esta ADR.
- 2026-12-20 07:13 -05:00 · tarea 2 · verde · vigente · `! git grep -n '§25' -- docs/adr docs/architecture.md && grep -q 'HCD-121' CHANGELOG.md` (salida 0)
- 2026-12-20 07:13 -05:00 · tarea 3 · verde · vigente · `go vet ./... && gofmt -l . | (! grep .) && go test ./... -count=1 && python3 scripts/verify_docs.py` (salida 0)
      ok  	mem/adapters/secondary/hostbind	0.379s
      ok  	mem/adapters/secondary/i18n	0.150s
      ok  	mem/adapters/secondary/launcher	0.657s
      ok  	mem/adapters/secondary/persistence	36.774s
      ok  	mem/adapters/secondary/release	0.617s
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	0.250s
      ok  	mem/adapters/secondary/speckit	0.175s
      ok  	mem/adapters/secondary/tokens	0.209s
      ok  	mem/adapters/secondary/usage	0.145s
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	88.661s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	0.384s
      ok  	mem/domain/i18n	0.141s
      ok  	mem/infrastructure	3.164s
      ok  	mem/tests/contract	135.724s
      ok  	mem/tests/integration	74.466s
      ?   	mem/version	[no test files]
      Guías HTML, versiones y enlaces locales correctos.
- 2026-12-20 07:17 -05:00 · tarea 1 · verde · vigente · `go test ./tests/contract -run '^TestHCDFusion$' -count=1 && go test ./domain -run '^TestPinnedDocs_' -count=1` (salida 0)
      ok  	mem/tests/contract	0.328s
      ok  	mem/domain	0.151s

## Siguiente
Cerrada con aprobación sobre la revisión 9800076ba0a9.

## Fusión
work_revision: 9800076ba0a9
Huella: constitution_revision b1ba8bb4d6a2 · playbook_revision 8bda95f63d4c
Resultado: omitida: Vía rápida sin señales. Ningún archivo tocado pasa de 1000 líneas, no hay ciclos nuevos y en producción solo cambian 3 líneas de `domain/seed.go` y la plantilla de texto.
