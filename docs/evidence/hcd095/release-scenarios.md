# HCD-095: verificación de escritorio del protocolo

Se recorrieron los mismos casos en la copia anterior, que sigue instalada fuera del repositorio, y en la [plantilla canónica](../../../infrastructure/templates/gitlab-release/SKILL.md). El resultado indica la decisión que prescribe el texto. No se ejecutaron clientes remotos, merges, tags ni publicaciones.

| Plataforma y evidencia de entrada | Decisión esperada | Guía anterior: rojo | Guía nueva: decisión y sección |
|---|---|---|---|
| GitHub Enterprise y GitLab Self-Managed; el remoto y el CLI apuntan a hosts distintos | Parar y seleccionar la instancia correcta | §3 asume `origin`, sin verificar el host | Parar hasta resolver remoto, host, proyecto y destino (introducción) |
| Cualquier repo HCD; unidad activa, sin cierre autorizado | No commitear | §§1–2 pasan del diff al commit | Exige cierre registrado o detenerse (§1) |
| GitHub; PR verde, push de la rama pendiente | No fusionar | §3 hace push sin PR ni puerta de CI | Espera ambos eventos (§3) |
| GitLab; pipeline se ejecutó sobre el SHA anterior o cambió la base del merge sintético | Invalidar evidencia; no fusionar sin precondición del servidor | No identifica el SHA que se integra (§§3–4) | Comprueba origen/base y exige precondición nativa (§§3–4) |
| GitHub; workflow auxiliar verde, suite exigida con Windows fallido | Bloquear; investigar y corregir, sin relajar CI | No inspecciona la suite (§§3–4) | Exige `test.yml` y sus jobs; no sustituye el verde (§3) |
| GitLab; CI configurado pero el MR no tiene pipeline, o el usuario no puede ver la política de grupo | Bloquear CI Skip | No distingue ninguna de las situaciones (§§3–4) | No admite ausencia de runs como evidencia; exige visibilidad (§3, CI Skip) |
| GitHub; ausencia de CI confirmada y pruebas locales verdes, pero sin autorización sobre el SHA exacto | No etiquetar | §4 permite crear el tag sin la excepción | Exige autorización para esta publicación (§3, CI Skip) |
| GitHub; merge de preparación verde pero sin autorización del tag, o GitLab sin procedimiento de publicación | No enviar tag | §7 crea y empuja el tag sin verificar estas condiciones | Exige mecanismo aplicable, tag y SHA autorizados (§6) |
| GitHub; workflow de release ajeno verde y el de este tag falla | No dar éxito ni mover el tag; otro tag requiere nueva autorización | §7 no espera un workflow de release | Distingue ejecución por tag y SHA; fallo detiene (§6) |
| GitLab; el servidor impone borrar la rama al fusionar; otra rama local aún no se fusionó | Registrar el borrado impuesto y no eliminar la rama no fusionada | §7 no regula la limpieza posterior | Detecta borrado impuesto y conserva ramas no fusionadas (§§4, 7) |
| Cualquier repo; coinciden cambio incompatible, `feat` y `fix` | Major | §4 enumera categorías sin precedencia | Major > minor > patch; consulta si hay duda (§8) |

Resultado: la guía anterior no ofrece la decisión esperada en estos casos; la guía nueva sí la especifica. Este resultado no verifica capacidades, permisos ni políticas de una instancia real. Cuando una instancia no pueda asegurar una condición del merge, la decisión es detenerse.
