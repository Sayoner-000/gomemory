# Paralelizar el CI de Linux sin cambiar los checks obligatorios

ID: HCD-104
Tipo: technical
Carril: fast
Motivo: Recortar la espera de pruebas, carreras y cobertura en GitHub Actions sin cambiar las garantías del merge

## Intención
Ejecutar los trabajos de Linux en paralelo, preservar el check obligatorio y medir una corrida de PR frente a la anterior


## Alcance
Incluido: separar suite Go e instalación, detector de carreras y cobertura en tres jobs Linux independientes. Conservar el nombre del check obligatorio, que solo pasa si sus tres dependencias devuelven `success`. Medir duración total y ruta crítica del PR de este cambio frente al PR #28, sin tomar una sola corrida como garantía.
Excluido: quitar, relajar o saltar controles; cambiar la protección de `main`, el umbral del 80 %, los eventos fijados en HCD-097, Windows, OpenCode o el instalador TypeScript. No incluye HCD-102, merge ni release.

## ¿Qué pasa si no lo hacemos?
La suite, el detector y la cobertura siguen sumando sus duraciones en el mismo runner. En el PR #28 fueron 2:09, 5:57 y 3:29; el workflow completo tardó 12:10.

## Alternativa más barata
Mantener el job y ajustar cachés no elimina la dependencia en serie. Separar solo estos tres trabajos conserva sus comandos y el nombre del check, sin introducir servicios ni modificar las reglas de protección.


## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->


## Checklist
- [x] 1. Paralelizar el CI Linux y conservar la compuerta → `go test ./tests/contract -run '^TestReleaseCI(LinuxGate|Triggers)$' -count=1` comprueba dependencias independientes, comandos conservados y rechazo efectivo de estados distintos de success.
- [x] 2. Validar el cambio antes del envío → `git diff --check && go vet ./tests/contract`. Sin rojo propio: comprobación final.

La medición del PR se registra en GitHub tras el cierre local, para no cambiar el SHA medido.

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-12 08:03 -05:00 · tarea 1 · rojo observado · caducada · `go test ./tests/contract -run '^TestReleaseCILinuxGate$' -count=1` (salida 1)
              skill_sources_sync_test.go:212: resultado del agregador: exit status 2, salida: bash: line 7: -: command not found
                  bash: line 8: run:: command not found
                  bash: line 10: -: command not found
                  bash: line 11: run:: command not found
                  bash: line 12: env:: command not found
                  bash: line 13: GOMEMORY_HOOK_BUDGET_MS:: command not found
                  bash: -c: line 15: syntax error near unexpected token `('
                  bash: -c: line 15: `      - name: install.sh contra el último release (ruta documentada)'
          --- FAIL: TestReleaseCILinuxGate/go-coverage/ (0.02s)
              skill_sources_sync_test.go:212: resultado del agregador: exit status 2, salida: bash: line 7: -: command not found
                  bash: line 8: run:: command not found
                  bash: line 10: -: command not found
                  bash: line 11: run:: command not found
                  bash: line 12: env:: command not found
                  bash: line 13: GOMEMORY_HOOK_BUDGET_MS:: command not found
                  bash: -c: line 15: syntax error near unexpected token `('
                  bash: -c: line 15: `      - name: install.sh contra el último release (ruta documentada)'
      FAIL
      FAIL	mem/tests/contract	0.752s
      FAIL
- 2026-12-12 08:04 -05:00 · tarea 1 · verde · vigente · `go test ./tests/contract -run '^TestReleaseCI(LinuxGate|Triggers)$' -count=1` (salida 0)
      ok  	mem/tests/contract	0.243s
- 2026-12-12 08:04 -05:00 · tarea 2 · verde · vigente · `git diff --check && go vet ./tests/contract` (salida 0)

## Siguiente
Cerrada con aprobación sobre la revisión f05678c7d9fd.
