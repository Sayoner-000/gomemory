# Acelerar el protocolo de integración y publicación

ID: HCD-103
Tipo: technical
Carril: fast
Motivo: Cambios acotados a la skill; conserva las puertas y no publica una versión

## Intención
Consultar temprano la política efectiva de CI, separar integración de publicación, preparar la versión antes del primer push y validar un solo lote de artefactos por SHA


## Alcance
Incluido: enseñar a la skill canónica a consultar automáticamente, en modo de solo lectura, la política efectiva de GitHub o GitLab antes del primer push; separar integración y publicación; preparar los metadatos antes del primer push; construir un solo lote por SHA final y verificar los bytes servidos sin reconstruir. Asegurar que `mem skill gitlab-release` y la copia descargable entreguen el mismo contenido.
Excluido: cambiar workflows o protecciones, añadir un comando al binario, modificar HCD-102, publicar, crear un tag o instalar un build local. Se conservan HCD-095 (autorización explícita de CI Skip y del tag) y HCD-097 (checks efectivos del PR y del SHA de integración).

## ¿Qué pasa si no lo hacemos?
Se vuelve a descubrir tarde qué checks se necesitan, se prepara una versión en un push posterior y se puede reconstruir innecesariamente el lote después de probarlo.

## Alternativa más barata
Una nota en el runbook no llega por `mem skill gitlab-release` ni a Pi. Cambiar el cuerpo ya distribuido llega por el canal existente sin sumar ejecutables, dependencias ni configuración.


## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->


## Checklist
- [x] 1. Actualizar el protocolo distribuido → `go test ./tests/contract -run '^TestGitlabReleaseSkillProtocol$' -count=1` verifica alcance por defecto, consultas tempranas, preparación previa, lote único, verificación publicada y paridad con la salida real de `mem skill`.
- [x] 2. Ejecutar la regresión de distribución → `git diff --check && go test ./tests/contract -run '^TestGitlabReleaseSkill' -count=1`; sin rojo propio, es regresión final.

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-12 06:54 -05:00 · tarea 1 · rojo observado · caducada · `go test ./tests/contract -run '^TestGitlabReleaseSkillProtocol$' -count=1` (salida 1)
      --- FAIL: TestGitlabReleaseSkillProtocol (1.10s)
          gitlab_release_skill_test.go:37: falta el paso del protocolo o está fuera de orden: "Por defecto, solo integra"
      FAIL
      FAIL	mem/tests/contract	1.452s
      FAIL
- 2026-12-12 06:54 -05:00 · tarea 1 · verde · vigente · `go test ./tests/contract -run '^TestGitlabReleaseSkillProtocol$' -count=1` (salida 0)
      ok  	mem/tests/contract	1.497s
- 2026-12-12 06:54 -05:00 · tarea 2 · verde · vigente · `git diff --check && go test ./tests/contract -run '^TestGitlabReleaseSkill' -count=1` (salida 0)
      ok  	mem/tests/contract	4.179s

## Siguiente
Cerrada con aprobación sobre la revisión 1b420fcbfa35.
