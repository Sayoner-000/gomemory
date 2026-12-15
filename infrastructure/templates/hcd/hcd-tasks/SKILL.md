---
name: hcd-tasks
description: "Paso tasks de HCD: escribe tareas atómicas, cada una con la comprobación que la demuestra."
---

# HCD — tareas

## Reglas comunes

1. **Motor primero.** Al empezar, ejecuta `mem hcd show --json --client <agente>` (o `./mem` si `mem` no está en el PATH). El paso (`stage`) y la siguiente skill (`next_action`) salen del motor, nunca de la memoria de la conversación.
2. **Sin motor no hay avance.** Si el motor no existe o responde `internal`, informa la limitación y detente. No edites `hcd/` para simular un estado.
3. **Las mutaciones van por el motor.** Redactas el documento de la unidad (`doc_path`), pero las aclaraciones, aprobaciones, evidencias y cierres solo se registran con `mem hcd clarify`, `approve`, `verify`, `close` o `cancel`. No marques casillas ni escribas en la sección Evidencia a mano.
4. **Preguntar antes que suponer.** Ante una ambigüedad que cambie comportamiento, contrato, datos, seguridad o alcance, abre una aclaración con `mem hcd clarify --ask` y pregunta con 2 a 4 opciones y una recomendación justificada. No elijas la interpretación más probable.
5. **Aprobación citada.** Para aprobar o cerrar, muestra la revisión de 12 hexadecimales, pide una elección explícita y pasa la respuesta literal de la persona en `--quote`. Nunca redactes tú la cita.
6. **La casilla no es la prueba.** Una tarea solo está hecha cuando `mem hcd verify` registró su comprobación vigente. Si cambias código después, la evidencia caduca y hay que volver a verificar.
7. **Siguiente paso único.** Termina cada respuesta con el `next_action` del motor: la skill siguiente y por qué. Los `warnings` son informativos y no sustituyen ni compiten con `next_action`.
8. **Privacidad.** No pongas secretos en el documento, las evidencias ni las citas.
9. **Normas sin relecturas.** Lee `mem constitution` y `mem playbook` **una sola vez al definir** la unidad y cita las secciones aplicables. En los pasos restantes cita únicamente sus huellas (`constitution_revision` y `playbook_revision`), salvo que `norms_changed` sea `true` (en ese caso, relee lo que cambió y vuelve a aprobar con `/hcd-approve`).

1. Si la unidad ya trae las tareas importadas desde un plan aprobado (`--from-plan`), **no vuelvas a descomponer** ni reescribir el checklist salvo que una aclaración cambie el alcance. En caso contrario, escribe en la sección **Checklist** de `doc_path` una línea por tarea: `- [ ] N. verbo + objeto → comprobación que la demuestra`.
2. **Test de atomicidad**: un verbo y un objeto concretos, un único resultado inspeccionable, sin «cómo» por decidir y ejecutable de una vez. Si una tarea falla el test, divídela.
3. La comprobación es lo que ejecutará `/hcd-verify`: preferiblemente un comando; si no es automatizable, di qué se observará.
   - **Una comprobación acotada por tarea**: solo el test que demuestra esa tarea, para que el rojo y el verde tarden segundos. Por ejemplo `go test ./pkg/x -run '^TestY$'`, `pytest tests/test_x.py -k test_y`, `npx vitest run -t "y"`, `vendor/bin/phpunit --filter testY`, `mvn -Dtest=YTest test` o `gradle test --tests YTest`.
   - **Una única tarea final de regresión completa** (toda la suite, linters y análisis estático, como `go vet ./... && go test -race ./...`). No repitas la suite completa en cada tarea.
4. En un `fix`, la tarea 1 ya existe: «La reproducción ya no falla → re-ejecutar la reproducción».
5. En la ceremonia completa, cita cada tarea en un slice (`Tareas:`).
