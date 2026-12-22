# Corregir ruta, detalle y evidencia de confianza de Codex en doctor

ID: HCD-125
Tipo: fix
Carril: fast
Motivo: Regresiones acotadas de HCD-124 reproducidas en ADM

## Intención
Respetar CODEX_HOME, preservar el diagnóstico y verificar la consulta real y sus fallos sin alterar la confianza.

## Reproducción
El doctor de HCD-124 usa ~/.codex incluso con CODEX_HOME, pierde el inventario y su predicado anterior acepta post-compact (sin verificar) cuando Codex no está en PATH. Reproducir con config aislado, stub por pipes y doctor real con/sin host.

## Alcance
Incluido: resolución de configuración, detalle de confianza en adapters/primary/setup, pruebas de subproceso y evidencia positiva y negativa de doctor.
Excluido: modificar HCD-124, autorizar hooks, registrar stderr, cambiar instaladores, commits o publicación.

## Antecedentes e impacto
Informe ACR acr_b383f7fc-d928-4d48-b038-a28a89d39066 y ADM sobre HCD-124: H-01, H-02/C-001, H-03, C-002. Se conserva HCD-077 y la política de confianza de HCD-124; se refuerza la evidencia en esta unidad. §16.1 y HCD-QUALITY-01..07. Sin dependencias nuevas.

## ¿Qué pasa si no lo hacemos?
La ruta errónea deja canales sin verificar y un fallo del host puede pasar la aceptación.

## Alternativa más barata
Cambiar solo jq no corrige la selección de configuración ni prueba el intercambio por pipes.


## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->


## Checklist
- [x] 1. Corregir selección de config y diagnóstico en adapters/primary/setup → go test ./adapters/primary/setup -run TestCodexTrust -count=1
- [x] 2. Verificar el proceso app-server en adapters/primary/setup con intercambio real por pipes, límite y timeout → go test ./adapters/primary/setup -run TestCodexTrustProcess -count=1
- [x] 3. Contrastar el doctor de infrastructure/main.go con Codex presente y ausente (regresión final sin rojo propio) → comprobar que solo la respuesta explícita de confianza pasa el predicado y que el fallback se rechaza
- [x] 4. Validar el repositorio incluyendo adapters/primary/cli (regresión final sin rojo propio) → go test ./...

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-21 20:45 -05:00 · tarea 1 · rojo observado · caducada · `go test ./adapters/primary/setup -run TestCodexTrust -count=1` (salida 1)
      --- FAIL: TestCodexTrustConfigPath (0.00s)
          codex_trust_test.go:38: custom config: got "/var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestCodexTrustConfigPath3251374790/001/.codex/config.toml", <nil>; want "/private/var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestCodexTrustConfigPath3251374790/002/config.toml"
      --- FAIL: TestCodexTrust (0.00s)
          --- FAIL: TestCodexTrust/modified (0.00s)
              codex_trust_test.go:86: inventory lost: Revisa /hooks en Codex: session-start (modificado)
          --- FAIL: TestCodexTrust/untrusted (0.00s)
              codex_trust_test.go:86: inventory lost: Revisa /hooks en Codex: session-start (sin autorización)
          --- FAIL: TestCodexTrust/trusted (0.00s)
              codex_trust_test.go:86: inventory lost: Revisa /hooks en Codex: session-start (desactivado)
          --- FAIL: TestCodexTrust/unknown (0.00s)
              codex_trust_test.go:86: inventory lost: Revisa /hooks en Codex: session-start (sin verificar)
      FAIL
      FAIL	mem/adapters/primary/setup	0.213s
      FAIL
- 2026-12-21 20:45 -05:00 · tarea 1 · verde · caducada · `go test ./adapters/primary/setup -run TestCodexTrust -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	0.222s
- 2026-12-21 20:46 -05:00 · tarea 2 · rojo observado · caducada · `go test ./adapters/primary/setup -run TestCodexTrustProcess -count=1` (salida 1)
      --- FAIL: TestCodexTrustProcess (4.04s)
          --- FAIL: TestCodexTrustProcess/null-init (0.01s)
              codex_trust_process_test.go:31: accepted null-init response
      FAIL
      FAIL	mem/adapters/primary/setup	4.247s
      FAIL
- 2026-12-21 20:46 -05:00 · tarea 2 · verde · caducada · `go test ./adapters/primary/setup -run TestCodexTrustProcess -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	4.311s
- 2026-12-21 20:47 -05:00 · tarea 3 · verde · caducada · `set -eu; d=$(mktemp -d); trap 'rm -f "$d/mem"; rmdir "$d"' EXIT; go build -o "$d/mem" ./infrastructure; { "$d/mem" doctor --json && PATH=/nonexistent "$d/mem" doctor --json; } | jq -es 'def codex: .channels[] | select(.agent=="codex"); def life: codex | select(.kind=="lifecycle_hook" and .state=="outdated") | .detail; def detectado: ([life | select(contains("post-compact (modificado)") or contains("post-compact (sin autorización)"))] | length==1) and all(codex; .detail | contains("sin verificar") | not); if length==2 and (.[0]|detectado) and (.[1]|detectado|not) and ([.[1]|life|select(contains("post-compact (sin verificar)"))]|length==1) then {con_host:(.[0]|life),sin_host:"sin verificar: rechazado"} else error("evidencia insuficiente") end'` (salida 0)
      {
        "con_host": "hooks de gomemory en ~/.codex/config.toml (session-start, post-compact, turn-end, subagent-stop, expand session-start, expand prompt, expand pre-tool, expand post-tool, expand stop). Revisa /hooks en Codex: session-start (modificado), post-compact (modificado), expand session-start (modificado)",
        "sin_host": "sin verificar: rechazado"
      }
- 2026-12-21 20:47 -05:00 · tarea 4 · verde · caducada · `go test ./...` (salida 0)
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
      ok  	mem/infrastructure	2.308s
      ok  	mem/tests/contract	135.278s
      ok  	mem/tests/integration	71.977s
      ?   	mem/version	[no test files]
- 2026-12-21 20:55 -05:00 · tarea 1 · verde · caducada · `go test ./adapters/primary/setup -run TestCodexTrust -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	4.289s
- 2026-12-21 20:56 -05:00 · tarea 1 · verde · vigente · `go test ./adapters/primary/setup -run TestCodexTrust -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	4.248s
- 2026-12-21 20:56 -05:00 · tarea 2 · verde · vigente · `go test ./adapters/primary/setup -run TestCodexTrustProcess -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	4.281s
- 2026-12-21 20:56 -05:00 · tarea 3 · verde · vigente · `set -eu; d=$(mktemp -d); trap 'rm -f "$d/mem"; rmdir "$d"' EXIT; go build -o "$d/mem" ./infrastructure; { "$d/mem" doctor --json && PATH=/nonexistent "$d/mem" doctor --json; } | jq -es 'def codex: .channels[] | select(.agent=="codex"); def life: codex | select(.kind=="lifecycle_hook" and .state=="outdated") | .detail; def detectado: ([life | select(contains("post-compact (modificado)") or contains("post-compact (sin autorización)"))] | length==1) and all(codex; .detail | contains("sin verificar") | not); if length==2 and (.[0]|detectado) and (.[1]|detectado|not) and ([.[1]|life|select(contains("post-compact (sin verificar)"))]|length==1) then {con_host:(.[0]|life),sin_host:"sin verificar: rechazado"} else error("evidencia insuficiente") end'` (salida 0)
      {
        "con_host": "hooks de gomemory en ~/.codex/config.toml (session-start, post-compact, turn-end, subagent-stop, expand session-start, expand prompt, expand pre-tool, expand post-tool, expand stop). Revisa /hooks en Codex: session-start (modificado), post-compact (modificado), expand session-start (modificado)",
        "sin_host": "sin verificar: rechazado"
      }
- 2026-12-21 20:56 -05:00 · tarea 4 · verde · vigente · `go test ./...` (salida 0)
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
      ok  	mem/infrastructure	1.837s
      ok  	mem/tests/contract	135.930s
      ok  	mem/tests/integration	70.158s
      ?   	mem/version	[no test files]

## Fusión
work_revision: 1c37e8a1cf7f
Huella: constitution_revision c6817f49005c · playbook_revision 7b71397043de
Resultado: sin hallazgos
Revisión del diff: resolución central de CODEX_HOME, rutas privadas omitidas del diagnóstico y detalle acumulado. El proceso se prueba con un hijo Go aislado sin shell ni ejecutor global mutable. Cobertura de impacto completa: 22 pruebas afectadas, 0 ciclos.

### Comprobación dirigida de H-01..03 y C-001..02
Go y Markdown sobre 7320f44 (árbol sin commit). Codex 0.167.0 con HOME vacío y CODEX_HOME de prueba: post-compact (sin autorización), inventario conservado, config.toml intacto. En la instalación real, post-compact (modificado); sin host, el nuevo criterio rechaza la salida. Protocolo válido, inicialización nula, respuesta truncada, 4 MiB y timeout de 4 s cubiertos. Vet y race correctos. --strict sale 1 y --fix --dry-run no propone acciones ni altera la huella de configuración. Alcance dirigido; no supone consenso independiente.

## Siguiente
Cerrada con aprobación sobre la revisión 1c37e8a1cf7f.
