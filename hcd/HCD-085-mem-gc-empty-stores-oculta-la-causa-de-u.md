# mem gc --empty-stores oculta la causa de un renombrado fallido

ID: HCD-085
Tipo: fix
Carril: fast
Motivo: Fix acotado con la decisión ya tomada (opción D de H-02); sin decisiones abiertas que se afecten entre sí

## Intención
Que, cuando falla el renombrado de un store vacío, `mem gc --empty-stores` lo siga conservando como «en uso», pero muestre la causa real del fallo. Así la persona distingue una base abierta de un problema de permisos o del sistema de archivos.

Origen: hallazgo H-02 de la auditoría `docs/audits/2026-12-06-acr-adm-project.md`. La persona eligió la opción D: mantener la clasificación y añadir la causa. Se descartó mandar el fallo a `Failed`, como proponía la auditoría, porque HCD-081 decidió en Q5 que en Windows el renombrado fallido es la señal de base abierta, y C-12 lo fija como «en uso».

## Reproducción
En `retirarStore` (`adapters/secondary/persistence/empty_stores.go`), `renameStore` devuelve un error y la función responde `(false, "", nil)`, así que el error se pierde. Para verlo sin tocar el almacén real, en Unix y sin ser root: con `GOMEMORY_DATA_HOME` temporal, crear un store vacío con más de 7 días, crear `<data home>/retiring` con modo `0500` y ejecutar `mem gc --empty-stores --yes`. El renombrado falla con `permission denied`, pero la salida dice `<clave> en uso: se conserva` y no muestra la causa. `RetireResult` tampoco guarda el error, así que ningún llamador puede mostrarlo.

## Alcance
Incluido: (1) `RetireResult` gana un campo con el error de renombrado de cada store que lo tuvo, indexado por clave. El store sigue en `InUse` y queda intacto (C-12 de HCD-081 se conserva). Un store en uso por el bloqueo DMS o por fechas recientes no tiene causa: su caso no cambia. (2) `gcEmptyStores` (`adapters/primary/cli/cmd_gc.go`) imprime, para un store con causa, `<clave> en uso o no se pudo renombrar (<error>): se conserva`; sin causa, mantiene `<clave> en uso: se conserva`. (3) Pruebas: `TestEmptyStores_Retirada` comprueba que el error inyectado llega a `RetireResult`, `TestEmptyStores_EnUso` comprueba que un store bloqueado por otro proceso no tiene causa, y una prueba de la CLI comprueba el mensaje con causa. (4) CHANGELOG y la sección de `mem gc --empty-stores` del manual.

Excluido: (1) cambiar la clasificación entre `InUse` y `Failed` o distinguir códigos de error por plataforma (opción C, descartada); (2) cambiar el bloqueo DMS, el umbral de 7 días o qué stores son retirables; (3) `mem doctor`, que no retira; (4) la salida JSON, que `mem gc --empty-stores` no tiene; (5) verificar en un Windows real (la CI de Windows ejecuta la suite, nada más); (6) commit y release.

Normas: Constitución §8 (los errores inesperados conservan su causa), §10 y §18; Playbook HCD-DEF-01, HCD-TASK-01 y HCD-TDD-01.

## ¿Qué pasa si no lo hacemos?
No se pierde nada, porque el store queda intacto. Pero un fallo de permisos o del sistema de archivos se presenta como si otro proceso tuviera la base abierta: la persona cierra procesos o repite el comando sin resultado, y el store vacío sigue ocupando espacio sin que sepa por qué.

## Alternativa más barata
Aceptar el comportamiento y documentar que «en uso» también puede significar «no se pudo renombrar» (opción A). Cuesta menos, pero sigue sin decir la causa, y es la causa lo que permite arreglarlo. El cambio elegido son unas pocas líneas en dos funciones.


## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->


## Checklist
- [x] 1. La reproducción ya no falla: `mem gc --empty-stores` muestra la causa del renombrado fallido → `go test ./adapters/primary/cli -run '^TestCmdGCEmptyStores_MuestraCausaDelRenombrado$' -count=1`
- [x] 2. Guardar en `RetireResult` el error de renombrado de cada store en uso → `go test ./adapters/secondary/persistence -run '^TestEmptyStores_Retirada$' -count=1`
- [x] 3. No atribuir causa de renombrado a un store en uso por el bloqueo DMS → `go test ./adapters/secondary/persistence -run '^TestEmptyStores_EnUso$' -count=1`
- [x] 4. Documentar el cambio en CHANGELOG y en la sección de `mem gc --empty-stores` del manual → `grep -q 'HCD-085' CHANGELOG.md && grep -q 'no se pudo renombrar' docs/MANUAL.md`
- [x] 5. Pasar la regresión completa → `gofmt -l . | (! grep .) && go vet ./... && go test ./... -count=1 && go test -race ./adapters/secondary/persistence ./adapters/primary/cli -count=1`

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-07 09:16 -05:00 · tarea 1 · rojo observado · caducada · `go test ./adapters/primary/cli -run '^TestCmdGCEmptyStores_MuestraCausaDelRenombrado$' -count=1` (salida 1)
      --- FAIL: TestCmdGCEmptyStores_MuestraCausaDelRenombrado (0.02s)
          cmd_gc_empty_stores_nothing_test.go:79: la salida no muestra la causa del renombrado fallido:
              Stores vacíos sin cambios en 7 días:
                • 002-323db85d89cd0ce3 — 520 kB
              Total: 1 store(s), 520 kB.
                ○ 002-323db85d89cd0ce3 en uso: se conserva
              No se retiró ningún store; revisa los avisos anteriores.
          cmd_gc_empty_stores_nothing_test.go:82: la salida debe seguir diciendo que el store se conserva:
              Stores vacíos sin cambios en 7 días:
                • 002-323db85d89cd0ce3 — 520 kB
              Total: 1 store(s), 520 kB.
                ○ 002-323db85d89cd0ce3 en uso: se conserva
              No se retiró ningún store; revisa los avisos anteriores.
      FAIL
      FAIL	mem/adapters/primary/cli	3.319s
      FAIL
- 2026-12-07 09:17 -05:00 · tarea 2 · rojo observado · caducada · `go test ./adapters/secondary/persistence -run '^TestEmptyStores_Retirada$' -count=1` (salida 1)
      # mem/adapters/secondary/persistence [mem/adapters/secondary/persistence.test]
      adapters/secondary/persistence/empty_stores_test.go:264:18: res.RenameErrors undefined (type RetireResult has no field or method RenameErrors)
      adapters/secondary/persistence/empty_stores_test.go:267:22: res.RenameErrors undefined (type RetireResult has no field or method RenameErrors)
      adapters/secondary/persistence/empty_stores_test.go:350:22: res.RenameErrors undefined (type RetireResult has no field or method RenameErrors)
      FAIL	mem/adapters/secondary/persistence [build failed]
      FAIL
- 2026-12-07 09:17 -05:00 · tarea 3 · rojo observado · caducada · `go test ./adapters/secondary/persistence -run '^TestEmptyStores_EnUso$' -count=1` (salida 1)
      # mem/adapters/secondary/persistence [mem/adapters/secondary/persistence.test]
      adapters/secondary/persistence/empty_stores_test.go:264:18: res.RenameErrors undefined (type RetireResult has no field or method RenameErrors)
      adapters/secondary/persistence/empty_stores_test.go:267:22: res.RenameErrors undefined (type RetireResult has no field or method RenameErrors)
      adapters/secondary/persistence/empty_stores_test.go:350:22: res.RenameErrors undefined (type RetireResult has no field or method RenameErrors)
      FAIL	mem/adapters/secondary/persistence [build failed]
      FAIL
- 2026-12-07 09:17 -05:00 · tarea 1 · verde · caducada · `go test ./adapters/primary/cli -run '^TestCmdGCEmptyStores_MuestraCausaDelRenombrado$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.197s
- 2026-12-07 09:17 -05:00 · tarea 2 · verde · caducada · `go test ./adapters/secondary/persistence -run '^TestEmptyStores_Retirada$' -count=1` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.244s
- 2026-12-07 09:17 -05:00 · tarea 3 · verde · caducada · `go test ./adapters/secondary/persistence -run '^TestEmptyStores_EnUso$' -count=1` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.204s
- 2026-12-07 09:17 -05:00 · tarea 4 · rojo observado · caducada · `grep -q 'HCD-085' CHANGELOG.md && grep -q 'no se pudo renombrar' docs/MANUAL.md` (salida 1)
- 2026-12-07 09:17 -05:00 · tarea 4 · verde · vigente · `grep -q 'HCD-085' CHANGELOG.md && grep -q 'no se pudo renombrar' docs/MANUAL.md` (salida 0)
- 2026-12-07 09:17 -05:00 · tarea 5 · verde · vigente · `gofmt -l . | (! grep .) && go vet ./... && go test ./... -count=1 && go test -race ./adapters/secondary/persistence ./adapters/primary/cli -count=1` (salida 0)
      ok  	mem/adapters/secondary/i18n	0.136s
      ok  	mem/adapters/secondary/launcher	0.546s
      ok  	mem/adapters/secondary/persistence	29.799s
      ok  	mem/adapters/secondary/release	0.568s
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	0.174s
      ok  	mem/adapters/secondary/speckit	0.130s
      ok  	mem/adapters/secondary/tokens	0.115s
      ok  	mem/adapters/secondary/usage	0.119s
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	32.796s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	0.282s
      ok  	mem/domain/i18n	0.115s
      ok  	mem/infrastructure	1.450s
      ok  	mem/tests/contract	86.044s
      ok  	mem/tests/integration	41.629s
      ?   	mem/version	[no test files]
      ok  	mem/adapters/secondary/persistence	134.283s
      ok  	mem/adapters/primary/cli	65.115s
- 2026-12-07 09:21 -05:00 · tarea 1 · verde · vigente · `go test ./adapters/primary/cli -run '^TestCmdGCEmptyStores_MuestraCausaDelRenombrado$' -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.420s
- 2026-12-07 09:21 -05:00 · tarea 2 · verde · vigente · `go test ./adapters/secondary/persistence -run '^TestEmptyStores_Retirada$' -count=1` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.187s
- 2026-12-07 09:21 -05:00 · tarea 3 · verde · vigente · `go test ./adapters/secondary/persistence -run '^TestEmptyStores_EnUso$' -count=1` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.160s

## Siguiente
Cerrada con aprobación sobre la revisión 46b74b89a715.
