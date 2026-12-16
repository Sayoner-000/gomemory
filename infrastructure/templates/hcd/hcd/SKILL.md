---
name: hcd
description: "Entrada de HCD: elige el carril (Vía rápida o ceremonia completa), crea o retoma la unidad y dice el siguiente paso, mediante el motor mem hcd."
---

# HCD — entrada y decisor de carril

## Reglas comunes

1. **Motor primero.** Reutiliza la respuesta vigente del motor (`stage`, `next_action`) de la misma unidad, proyecto y cliente en una sesión continua. Ejecuta `mem hcd show --json --client <agente>` (o `./mem` si no está en el PATH) al iniciar o retomar, tras editar el documento o código sin respuesta posterior del motor, si hay cambios externos, concurrencia, datos incompletos o dudas. No deduzcas el estado de la conversación ni repitas `show` al cambiar de skill.
2. **Sin motor no hay avance.** Si el motor no existe o responde `internal`, informa la limitación y detente. No edites `hcd/` para simular un estado.
3. **Las mutaciones van por el motor.** Redactas el documento de la unidad (`doc_path`), pero las aclaraciones, aprobaciones, evidencias y cierres solo se registran con `mem hcd clarify`, `approve`, `verify`, `close` o `cancel`. No marques casillas ni escribas en la sección Evidencia a mano.
4. **Preguntar antes que suponer.** Ante una ambigüedad que cambie comportamiento, contrato, datos, seguridad o alcance, abre una aclaración con `mem hcd clarify --ask` y pregunta con 2 a 4 opciones y una recomendación justificada. No elijas la interpretación más probable.
5. **Aprobación citada.** Para aprobar o cerrar, muestra la revisión de 12 hexadecimales, pide una elección explícita y pasa la respuesta literal de la persona en `--quote`. Nunca redactes tú la cita.
6. **La casilla no es la prueba.** Una tarea solo está hecha cuando `mem hcd verify` registró su comprobación vigente. Si cambias código después, la evidencia caduca y hay que volver a verificar.
7. **Siguiente paso único.** Termina cada respuesta con el `next_action` del motor: la skill siguiente y por qué. Los `warnings` son informativos y no sustituyen ni compiten con `next_action`.
8. **Privacidad.** No pongas secretos en el documento, las evidencias ni las citas.
9. **Normas sin relecturas.** Lee `mem constitution` y `mem playbook` **una sola vez al definir** la unidad y cita las secciones aplicables. En los pasos restantes cita únicamente sus huellas (`constitution_revision` y `playbook_revision`), salvo que `norms_changed` sea `true` (en ese caso, relee lo que cambió y vuelve a aprobar con `/hcd-approve`).

## 1. Elige el carril y dilo en una línea

- **Responder sin unidad**: la persona pide información (explicar, comparar, auditar, revisar). No crees unidad ni escribas archivos.
- **Vía rápida** (`--lane fast`, por defecto para cualquier cambio ordinario): `define → tasks → implement → verify → close`, sin `approve` ni `slice`; la única aprobación es la del cierre. Trabaja en tres bloques sin saltar estados: definición y tareas, implementación y verificación, análisis y cierre. Encadena los pasos mientras `next_action` lo permita, sin pedir confirmaciones intermedias salvo decisiones pendientes.
- **Ceremonia completa** (`--lane full`): `define → clarify → approve → slice → tasks → implement → verify → close`. Elígela si hay **varias decisiones abiertas que se afectan entre sí**, riesgo alto (datos, seguridad, contratos públicos) o si la persona la pide. **El tamaño nunca elige el carril.**

Anuncia el carril y el motivo, por ejemplo: «Carril: Vía rápida — fix con reproducción clara, sin decisiones abiertas». Si la persona pide el otro carril, cámbialo.

## 2. Inicia o retoma

- **Sin argumentos**: aplica la regla 1. Si responde `not_found`, pregunta qué se quiere hacer.
- **Con id**: `mem hcd show <id> --json`.
- **Pedido nuevo**: propone tipo y título, confírmalos y ejecuta `mem hcd start --kind <fix|feature|evolution|technical> --lane <fast|full> --title "…" --why "<motivo del carril>" --intent "…" --json --client <agente>`.
  - `fix` corrige un fallo observado; `feature` añade un comportamiento; `evolution` cambia uno existente; `technical` mejora una propiedad técnica medible.
  - **Desde un plan aprobado**: añade `--from-plan <archivo|->` (árbol atómico o JSON) para importar intención, alcance y hojas como checklist directamente, sin volver a descomponer en `/hcd-define` ni `/hcd-tasks`.
- **Git separado de la ceremonia.** Por defecto HCD no gestiona Git (`hcd_git_flow=off`; `data.git` es solo informativo y Git solo se lee para la huella de evidencia). Ramas, lotes, commits selectivos y PR/MR se gestionan con la skill `gitlab-release`. Solo si el proyecto activó explícitamente `mem settings --hcd-git-flow per-unit` y `start` devuelve un aviso de rama en `warnings`, propone el comando tal cual y ejecútalo solo si la persona lo confirma. El motor nunca escribe en Git.
- Continúa con la skill de `next_action` (normalmente `/hcd-define`).
- **Examen socrático en carril completo**: al entrar o retomar una unidad en carril `full`, la definición requiere examen socrático (`data.definition_review.socratic`). En modo plan solo conversación y propuesta; difiere los comandos mutantes hasta que el anfitrión permita la ejecución. Si ya existe un examen socrático vigente para la revisión actual, retómalo sin repetir preguntas; si falta o caducó, se conduce en `/hcd-define` y se registra con `mem hcd review [unidad] --kind socratic`.
- **Antes de definir**, consulta lo ya decidido sobre el tema o los archivos que vas a tocar: `mem hcd history "<tema>"` o `mem hcd history --file <ruta>` (tool MCP `hcd_history`). Si una unidad o una auditoría anterior decidió algo distinto, cítala en la definición y explica por qué se cambia.

## 3. Promueve si la Vía rápida se queda corta

Si en una unidad `fast` aparecen decisiones interdependientes, `mem hcd promote --json`: el documento gana Historias y Slices, la evidencia se conserva y la unidad entra en la ceremonia completa.

## 4. Renombrar una unidad

Si la persona pide cambiar el nombre de una unidad (activa, cerrada o cancelada), ejecuta `mem hcd rename [unidad] --title "…" --json --client <agente>` (tool MCP `hcd_rename`). El motor renombra el título, el archivo `hcd/<ID>-<slug>.md` y su línea `# título`, conserva evidencia, aprobaciones y foco, y actualiza la ficha del historial. No muevas el archivo a mano; si alguien ya lo hizo o editó el `# título`, `mem hcd show` lo reconcilia.

## 5. Edición sin unidad activa

En Codex y OpenCode no hay hook que avise: antes de editar código para un cambio, comprueba que hay una unidad activa (`mem hcd show --json`). Si no la hay, empieza por el paso 1.
