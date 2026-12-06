# mem gc --empty-stores no anuncia éxito si no retiró nada

ID: HCD-083
Tipo: fix
Carril: fast
Motivo: fix con reproducción clara (auditoría 2026-12-06, H-01), sin decisiones abiertas

## Intención
Que `mem gc --empty-stores` no termine con «✓ 0 store(s) retirado(s)» cuando todos los candidatos quedaron en uso o a medias, para que la última línea no contradiga los avisos.

## Reproducción
Prueba `TestCmdGCEmptyStores_SinRetirosNoAnunciaExito` (Unix): un único store retirable cuyo renombrado falla porque `retiring/` no admite escritura (modo 0500), y `mem gc --empty-stores --yes`. Hoy la salida acaba en «✓ 0 store(s) retirado(s), 0 B liberados.» después del aviso «en uso». Origen: `docs/audits/2026-12-06-acr-adm-project.md`, H-01 (`adapters/primary/cli/cmd_gc.go`, `gcEmptyStores`).

## Alcance
Incluido: (1) `gcEmptyStores` (`adapters/primary/cli/cmd_gc.go`): si no se retiró ningún store, la última línea dice «No se retiró ningún store; revisa los avisos anteriores.» y no lleva «✓». Con al menos un store retirado, la línea de éxito sigue igual. (2) Prueba de la reproducción y CHANGELOG (no hace falta línea nueva: la entrada de `--empty-stores` aún no se ha publicado).
Excluido: (1) H-02 de la misma auditoría (un fallo de renombrado se informa como «en uso»): es el criterio C-12 aprobado en HCD-081 y cambiarlo requiere su propia decisión; (2) el código de salida, que sigue siendo 0; (3) commit y release.

## ¿Qué pasa si no lo hacemos?
Cuando otro proceso abre la base entre la lista y la retirada, o el renombrado falla, la salida termina afirmando un éxito que no hubo. Quien lea solo la última línea, o un script que la busque, cree que se liberó espacio.

## Alternativa más barata
Dejarlo hasta la siguiente versión. Se descarta porque `--empty-stores` aún no se ha publicado: corregirlo ahora evita sacar una salida engañosa en v2.66.0, y el cambio es una condición alrededor de una línea.

## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->


## Checklist
- [x] 1. La reproducción ya no falla → `go test ./adapters/primary/cli -run '^TestCmdGCEmptyStores_SinRetirosNoAnunciaExito$'`
- [x] 2. Pasar la regresión completa → `go vet ./... && go test -race ./...`

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-06 07:57 -05:00 · tarea 1 · rojo observado · caducada · `go test ./adapters/primary/cli -run '^TestCmdGCEmptyStores_SinRetirosNoAnunciaExito$'` (salida 1)
      --- FAIL: TestCmdGCEmptyStores_SinRetirosNoAnunciaExito (0.02s)
          cmd_gc_empty_stores_nothing_test.go:43: sin retiros la salida anuncia éxito:
              Stores vacíos sin cambios en 7 días:
                • 002-ad308b3d3a46a833 — 512 kB
              Total: 1 store(s), 512 kB.
                ○ 002-ad308b3d3a46a833 en uso: se conserva
              ✓ 0 store(s) retirado(s), 0 B liberados.
          cmd_gc_empty_stores_nothing_test.go:46: falta el aviso de que no se retiró nada:
              Stores vacíos sin cambios en 7 días:
                • 002-ad308b3d3a46a833 — 512 kB
              Total: 1 store(s), 512 kB.
                ○ 002-ad308b3d3a46a833 en uso: se conserva
              ✓ 0 store(s) retirado(s), 0 B liberados.
      FAIL
      FAIL	mem/adapters/primary/cli	0.380s
      FAIL
- 2026-12-06 07:57 -05:00 · tarea 1 · verde · caducada · `go test ./adapters/primary/cli -run '^TestCmdGCEmptyStores_SinRetirosNoAnunciaExito$'` (salida 0)
      ok  	mem/adapters/primary/cli	0.281s
- 2026-12-06 07:57 -05:00 · tarea 2 · verde · caducada · `go vet ./... && go test -race ./...` (salida 0)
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
      ok  	mem/domain	(cached)
      ok  	mem/domain/i18n	(cached)
      ok  	mem/infrastructure	3.915s
      ok  	mem/tests/contract	104.496s
      ok  	mem/tests/integration	159.881s
      ?   	mem/version	[no test files]
- 2026-12-06 08:05 -05:00 · tarea 1 · verde · vigente · `go test ./adapters/primary/cli -run '^TestCmdGCEmptyStores_SinRetirosNoAnunciaExito$'` (salida 0)
      ok  	mem/adapters/primary/cli	0.305s
- 2026-12-06 08:05 -05:00 · tarea 2 · verde · vigente · `go vet ./... && go test -race ./...` (salida 0)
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
      ok  	mem/domain	(cached)
      ok  	mem/domain/i18n	(cached)
      ok  	mem/infrastructure	(cached)
      ok  	mem/tests/contract	107.242s
      ok  	mem/tests/integration	164.176s
      ?   	mem/version	[no test files]

## Siguiente
Cerrada con aprobación sobre la revisión 5c66bbe4b83b.
