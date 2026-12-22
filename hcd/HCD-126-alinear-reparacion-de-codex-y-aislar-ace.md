# Alinear reparación de Codex y aislar aceptación de confianza

ID: HCD-126
Tipo: fix
Carril: fast
Motivo: Dos defectos reproducidos, sin permisos ni cambios de política

## Intención
Usar la configuración efectiva de Codex al reparar y probar la confianza sin depender del estado del usuario.

## Reproducción
En un HOME de prueba con CODEX_HOME distinto, setup-mcp anuncia éxito pero escribe ~/.codex y el canal server_config sigue missing. El criterio de HCD-125 exige post-compact pendiente incluso en instalaciones sanas.

## Alcance
Incluido: instalación y reparación global de config.toml y migración de hooks.json en la raíz de Codex; pruebas y aceptación con perfiles temporales y estados controlados.
Excluido: cambiar permisos del usuario, reescribir HCD-124/125, modificar el modo Plan, commits y publicación.

## Antecedentes e impacto
ADM-01/02 del informe posterior a HCD-124/125 (#2734). Reutilizar el resolvedor de HCD-125 y conservar la política sin reparación automática de confianza de HCD-124. §16.1 y HCD-QUALITY-01..07. Sin dependencias nuevas.

## ¿Qué pasa si no lo hacemos?
Se puede escribir en el perfil incorrecto y la aceptación falla al autorizar los hooks.

## Alternativa más barata
Ocultar la recomendación no corrige la instalación ni prueba la reparación.


## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->


## Checklist
- [x] 1. Alinear setupCodexGlobal con el diagnóstico en adapters/primary/cli/cmd_mcp_setup.go → go test ./adapters/primary/cli -run TestHCD126 -count=1
- [x] 2. Verificar el doctor de infrastructure/main.go con perfiles aislados y estados controlados (regresión de aceptación sin rojo propio) → comprobar autorizado, pendiente y host ausente sin depender del perfil personal
- [x] 3. Validar la integración de adapters/primary/cli y adapters/primary/setup (regresión final sin rojo propio) → go test ./...

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-21 21:18 -05:00 · tarea 1 · rojo observado · caducada · `go test ./adapters/primary/cli -run TestHCD126 -count=1` (salida 1)
        ✓ codex: respaldo legado creado en ~/.codex/config.toml.gomemory-legacy-20261222T021806.517643000Z.bak
        ✓ codex: 10 hook(s) del ciclo de gomemory registrado(s) en config.toml
        ○ codex: autoriza los hooks nuevos o actualizados en tu próxima sesión de Codex para que queden activos
        ✓ codex: ~/.codex/config.toml actualizado con registro global (gomemory)
      --- FAIL: TestHCD126Repair (0.01s)
          hcd126_codex_test.go:51: hooks.json legacy en CODEX_HOME debía retirarse, err=<nil>
      FAIL
      FAIL	mem/adapters/primary/cli	0.564s
      FAIL
- 2026-12-21 21:18 -05:00 · tarea 1 · verde · caducada · `go test ./adapters/primary/cli -run TestHCD126 -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.422s
- 2026-12-21 21:20 -05:00 · tarea 2 · verde · caducada · `go test ./tests/integration -run TestHCD126Acceptance -count=1 -v` (salida 0)
      === RUN   TestHCD126Acceptance
      === RUN   TestHCD126Acceptance/all_trusted
      === RUN   TestHCD126Acceptance/post_compact_modified
      === RUN   TestHCD126Acceptance/post_compact_untrusted
      === RUN   TestHCD126Acceptance/no_codex_in_path
      --- PASS: TestHCD126Acceptance (2.22s)
          --- PASS: TestHCD126Acceptance/all_trusted (0.68s)
          --- PASS: TestHCD126Acceptance/post_compact_modified (0.16s)
          --- PASS: TestHCD126Acceptance/post_compact_untrusted (0.16s)
          --- PASS: TestHCD126Acceptance/no_codex_in_path (0.06s)
      PASS
      ok  	mem/tests/integration	2.657s
- 2026-12-21 21:20 -05:00 · tarea 3 · verde · vigente · `go test ./...` (salida 0)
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
      ok  	mem/tests/contract	134.648s
      ok  	mem/tests/integration	72.696s
      ?   	mem/version	[no test files]
- 2026-12-21 21:28 -05:00 · tarea 1 · verde · vigente · `go test ./adapters/primary/cli -run TestHCD126 -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.400s
- 2026-12-21 21:28 -05:00 · tarea 2 · verde · vigente · `go test ./tests/integration -run TestHCD126Acceptance -count=1 -v` (salida 0)
      === RUN   TestHCD126Acceptance
      === RUN   TestHCD126Acceptance/all_trusted
      === RUN   TestHCD126Acceptance/post_compact_modified
      === RUN   TestHCD126Acceptance/post_compact_untrusted
      === RUN   TestHCD126Acceptance/no_codex_in_path
      --- PASS: TestHCD126Acceptance (2.10s)
          --- PASS: TestHCD126Acceptance/all_trusted (0.64s)
          --- PASS: TestHCD126Acceptance/post_compact_modified (0.16s)
          --- PASS: TestHCD126Acceptance/post_compact_untrusted (0.18s)
          --- PASS: TestHCD126Acceptance/no_codex_in_path (0.06s)
      PASS
      ok  	mem/tests/integration	2.449s

## Fusión
work_revision: b01281927381
Huella: constitution_revision c6817f49005c · playbook_revision 7b71397043de
Resultado: sin hallazgos
El instalador deriva config.toml y hooks.json de setup.CodexConfigPath(). No se duplicó el resolvedor. La prueba de CLI cubre migración, conservación de terceros y segunda ejecución. La aceptación POSIX del binario aísla el host y valida confianza concedida, modificada, ausente y sin host. La configuración heredada se aísla también en las suites que usan perfiles temporales. Impacto completo: 40 pruebas afectadas, 0 ciclos.

Contraste con Codex 0.167.0 en perfil temporal: server_config pasó de missing a ok, los hooks pendientes siguieron sin autorización y las huellas confirmaron que la configuración predeterminada y la segunda instalación quedaron intactas. Build, vet y race correctos, incluido un CODEX_HOME centinela. El alcance es el registro MCP y sus hooks, no la ubicación de las skills.

## Siguiente
Cerrada con aprobación sobre la revisión b01281927381.
