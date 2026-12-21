# Unificar evidencia HCD-DEPS-01 y endurecer contratos Markdown

ID: HCD-123
Tipo: fix
Carril: fast
Motivo: Cuatro hallazgos reproducibles sin decisiones abiertas

## Intención
Alinear indisponibilidad de Context7, probar evidencia negativa, compartir lectores y separar metadatos.

## Reproducción
Al eliminar Evidencia: de HCD-DEPS-01 se satisfacen aún las seis cadenas del test. Un 503 no tiene representación explícita en la regla. Ejecutar go test ./tests/contract -run TestHCDDeps -count=1 con los casos negativos.

## Alcance
Incluido: Playbook, huella y migración de la plantilla, define, fusion, contratos Markdown y metadatos.
Excluido: motor, nuevas dependencias, cambios de política y publicación.

## Antecedentes e impacto
HCD-120/121/122: conservar la política §0 y el diseño §16.1; concretar la evidencia HCD-DEPS-01 sin duplicar la excepción en las skills.

## ¿Qué pasa si no lo hacemos?
Una caída sin 429 deja evidencia ambigua y el contrato tolera omisiones.

## Alternativa más barata
Añadir solo 503 deja otros fallos sin cubrir y mantiene pruebas duplicadas.


## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->


## Checklist
- [x] 1. La reproducción ya no falla → re-ejecutar la reproducción
- [x] 2. Comprobar contratos compartidos, metadatos y huellas (regresión final sin rojo propio) → go test ./...

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-20 19:05 -05:00 · tarea 1 · rojo observado · caducada · `go test ./tests/contract -run TestHCDDeps -count=1` (salida 1)
      --- FAIL: TestHCDDeps (0.00s)
          --- FAIL: TestHCDDeps/playbook (0.00s)
              --- FAIL: TestHCDDeps/playbook/Descripción (0.00s)
                  hcd122_deps_test.go:31: falta "§0"
              --- FAIL: TestHCDDeps/playbook/Evidencia (0.00s)
                  hcd122_deps_test.go:31: falta "versión estable"
                  hcd122_deps_test.go:31: falta "motivo de indisponibilidad"
          --- FAIL: TestHCDDeps/skills (0.00s)
              hcd122_deps_test.go:44: hcd-define debe remitir a la regla sin repetir la política
      FAIL
      FAIL	mem/tests/contract	0.509s
      FAIL
- 2026-12-20 19:05 -05:00 · tarea 1 · verde · caducada · `go test ./tests/contract -run TestHCDDeps -count=1` (salida 0)
      ok  	mem/tests/contract	0.371s
- 2026-12-20 19:06 -05:00 · tarea 2 · falló · caducada · `go test ./...` (salida 1)
      ok  	mem/adapters/secondary/persistence	37.160s
      ok  	mem/adapters/secondary/release	(cached)
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	(cached)
      ok  	mem/adapters/secondary/speckit	(cached)
      ok  	mem/adapters/secondary/tokens	(cached)
      ok  	mem/adapters/secondary/usage	0.174s
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	85.479s
      ?   	mem/assets	[no test files]
      --- FAIL: TestPinnedDocs_HuellaActualCoincideConLaPlantilla (0.00s)
          seed_test.go:168: playbook: la plantilla hcd/hcd-playbook.md cambió (huella 7b71397043def5ecd3b9e9a4beebee7a4322250e65ed37f7e95adcc7f1bc6737) y el catálogo dice 6fbc176995c5ae51a5ae7715d713edb524ccd7435165a4101526da618c81cb8a. Mueve la huella anterior a PreviousDefaultSHA256 y registra la nueva en DefaultSHA256
      FAIL
      FAIL	mem/domain	0.351s
      ok  	mem/domain/i18n	(cached)
      ok  	mem/infrastructure	2.738s
      ok  	mem/tests/contract	137.232s
      ok  	mem/tests/integration	73.755s
      ?   	mem/version	[no test files]
      FAIL
- 2026-12-20 19:08 -05:00 · tarea 2 · verde · vigente · `go test ./...` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	(cached)
      ok  	mem/adapters/secondary/hostbind	(cached)
      ok  	mem/adapters/secondary/i18n	(cached)
      ok  	mem/adapters/secondary/launcher	(cached)
      ok  	mem/adapters/secondary/persistence	(cached)
      ok  	mem/adapters/secondary/release	(cached)
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	(cached)
      ok  	mem/adapters/secondary/speckit	(cached)
      ok  	mem/adapters/secondary/tokens	(cached)
      ok  	mem/adapters/secondary/usage	(cached)
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	82.235s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	0.373s
      ok  	mem/domain/i18n	(cached)
      ok  	mem/infrastructure	2.079s
      ok  	mem/tests/contract	135.587s
      ok  	mem/tests/integration	70.725s
      ?   	mem/version	[no test files]
- 2026-12-20 19:17 -05:00 · tarea 1 · verde · vigente · `go test ./tests/contract -run TestHCDDeps -count=1` (salida 0)
      ok  	mem/tests/contract	0.352s

## Fusión
work_revision: d2c9ad6455dd
Huella: constitution_revision c6817f49005c · playbook_revision 2ba21b93b89d
Resultado: sin hallazgos
Política en §0, evidencia en Playbook y referencias en skills. Contratos compartidos sin dependencias nuevas. Impacto: 15 pruebas afectadas, 0 ciclos. Build, vet y go test -race ./... correctos.

## Siguiente
Cerrada con aprobación sobre la revisión d2c9ad6455dd.
