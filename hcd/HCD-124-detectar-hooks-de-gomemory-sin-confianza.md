# Detectar hooks de gomemory sin confianza en Codex desde doctor

ID: HCD-124
Tipo: fix
Carril: fast
Motivo: Falso positivo reproducido, sin alterar permisos

## Intención
Distinguir registro de confianza efectiva en doctor sin aprobar hooks ni editar configuración.

## Reproducción
Codex 0.167.0 muestra 4 SessionStart modificados (3 de mem y 1 externo) pero doctor marca lifecycle_hook OK. Comparar hooks/list con mem doctor --json.

## Alcance
Incluido: diagnóstico doctor de canales Codex de gomemory, confianza, desactivación y estado no verificable. Pruebas de contrato y contraste con instalación local.
Excluido: conceder permisos, modificar Codex, hooks externos o detección del modo Plan.

## Antecedentes e impacto
HCD-077 conserva el contrato de plan. HCD-088 permite reportar problemas sin reparación automática. Mantener §16.1 y HCD-QUALITY-01..07. El host ya ofrece hooks/list, no se agregan librerías.

## ¿Qué pasa si no lo hacemos?
Se afirma que funcionan hooks que Codex bloquea.

## Alternativa más barata
Consultar solo trusted_hash falla con los cuatro registros modificados.


## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->


## Checklist
- [x] 1. La reproducción ya no falla → go test ./adapters/primary/setup -run TestCodexTrust -count=1
- [x] 2. Validar regresión final de adapters/primary y resto del repositorio (sin rojo propio) → go test ./...

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-21 20:19 -05:00 · tarea 1 · rojo observado · caducada · `go run ./infrastructure doctor --json | jq -e '[.channels[] | select(.agent=="codex" and .kind=="lifecycle_hook" and .state=="outdated" and (.detail | contains("post-compact")))] | length==1'` (salida 1)
      false
- 2026-12-21 20:21 -05:00 · tarea 1 · verde · vigente · `go run ./infrastructure doctor --json | jq -e '[.channels[] | select(.agent=="codex" and .kind=="lifecycle_hook" and .state=="outdated" and (.detail | contains("post-compact")))] | length==1'` (salida 0)
      true
- 2026-12-21 20:22 -05:00 · tarea 2 · verde · vigente · `go test ./...` (salida 0)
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
      ok  	mem/application/usecases	(cached)
      ?   	mem/assets	[no test files]
      ok  	mem/domain	0.480s
      ok  	mem/domain/i18n	(cached)
      ok  	mem/infrastructure	2.312s
      ok  	mem/tests/contract	137.561s
      ok  	mem/tests/integration	72.527s
      ?   	mem/version	[no test files]

## Fusión
work_revision: de4602c0efe3
Huella: constitution_revision c6817f49005c · playbook_revision 7b71397043de
Resultado: sin hallazgos
El instalador sigue comprobando solo el registro. Doctor reutiliza ese reconocimiento y consulta hooks/list con límites de tiempo y lectura. No concede permisos. Impacto completo, 15 pruebas afectadas y 0 ciclos. Build, vet, suite y race correctos. Codex 0.167.0: 3 acciones de mem modificadas, 2 canales afectados, --strict sale 1, --fix --dry-run sin acciones. El cuarto SessionStart es externo.

## Siguiente
Cerrada con aprobación sobre la revisión de4602c0efe3.
