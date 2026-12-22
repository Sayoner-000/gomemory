# Cerrar el pipe de stdout cuando falla el arranque de codex app-server

ID: HCD-128
Tipo: fix
Carril: fast
Motivo: Fix con reproducción clara (H-01 ADM, severidad baja) y sin decisiones abiertas

## Intención
Que runCodexHooks cierre de forma determinista el extremo de lectura de StdoutPipe cuando cmd.Start falla, sin cambiar el resultado del doctor

## Reproducción
No se reproduce (falso positivo). En Go 1.27.5, `StdoutPipe` añade el extremo de lectura a `c.parentIOPipes` y el `defer` de `Start` lo cierra cuando el arranque falla (`os/exec/exec.go`, líneas 660-666 y 1110). Medición sobre `runCodexHooks`: 400 llamadas fallidas (ejecutable inexistente y archivo no ejecutable) con `GOGC=off` y sin `runtime.GC`; delta de `/dev/fd` = 0. Unidad cancelada por la persona.

## Alcance
Incluido: pendiente
Excluido: pendiente

## ¿Qué pasa si no lo hacemos?
pendiente

## Alternativa más barata
pendiente


## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->


## Checklist
- [ ] 1. La reproducción ya no falla → re-ejecutar la reproducción

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->

## Siguiente
Cancelada: 1
