# ADR 0002: el estado de control HCD vive en SQLite

- **Estado**: aceptado; catálogo revisado por la ADR 0003 (2026-10-29)
- **Fecha**: 2026-10-27
- **Responsable**: josegomezJ3810
- **Relación con la constitución**: el composition root vive en `infrastructure/container.go` y no en el `infrastructure/composition.go` que nombra la §4. Es criterio técnico del proyecto; la constitución estándar no registra excepciones (2026-12-20).
- **Referencias**: feature 045, `specs/045-hcd-protocol/`

## Contexto

La Constitución exige artefactos Spec Kit por feature (§18), mientras que HCD define sus propias unidades y artefactos. Spec Kit conserva los artefactos Markdown como fuente de contenido; HCD necesita además estado de control transaccional para revisiones, aprobaciones, tareas, ejecuciones, evidencias, memoria y unidad activa. El proyecto ya dispone de una base SQLite por proyecto y un único punto de composición en `infrastructure/container.go`.

## Decisión

HCD se implementará como motor interno `mem hcd`. El estado de control se guardará en tablas aditivas `hcd_*` de la SQLite del proyecto; los artefactos redactables permanecerán en Markdown bajo `hcd/`; el Playbook será un documento fijado del proyecto. La unidad activa se mantendrá en el control interno de HCD y no en archivos de contexto del agente. El cableado se realizará en `infrastructure/container.go`.

## Alternativas descartadas

- **R1 — solo archivos Markdown**: no ofrece transacciones fiables para mutaciones concurrentes, idempotencia ni revisiones esperadas.
- **R2 — base de datos independiente para HCD**: duplica el ciclo de vida y las migraciones de la base por proyecto.
- **R3 — estado de control dentro de los artefactos**: mezcla contenido con estado mutable y dificulta detectar ediciones externas.
- **R15 — marca de feature en archivos de contexto del agente**: introduce estado duplicado y dependiente del runtime; HCD usa `hcd_focus`.
- **R18 — Playbook como archivo de configuración independiente**: el documento fijado permite compartir importación, exportación, restauración y huella de contenido con la Constitución.

## Composition root

El composition root vigente es `infrastructure/container.go` (`NewContainer`). Mantener allí el cableado HCD conserva el grafo de dependencias en un único lugar y evita una reorganización ajena al alcance de 045. La regla de fondo de la §4 se cumple: un único composition root construye el grafo completo y entrega las dependencias por constructor. Solo difiere el nombre del archivo; renombrarlo en un cambio aparte sigue disponible.

## Consecuencias

- Las tablas HCD serán aditivas, versionadas y migradas al abrir la base según la ADR 0001.
- Las mutaciones usarán `HCDUnitOfWork`; los artefactos se escribirán atómicamente bajo `hcd/`.
- La Constitución y el Playbook conservarán precedencia normativa sobre las reglas de unidades.

## Revisión v2 (2026-10-29)

La decisión se mantiene: el estado de control vive en SQLite, el contenido en Markdown bajo `hcd/` y la unidad activa en el control interno, nunca en archivos de contexto del agente. Lo que cambia es el alcance de ese estado:

- El catálogo pasa de 16 tablas a 3 (`hcd_units`, `hcd_evidence` y `hcd_approvals`), según la ADR 0003. Las decisiones se reflejan como memorias, sin tabla propia.
- `HCDUnitOfWork`, la idempotencia por operación, `hcd_focus` y el heartbeat desaparecen. La unidad activa es una columna de `hcd_units`.
- Los artefactos `definition.md`, `delivery.md` y `verification.md` se sustituyen por un único documento, `hcd/HCD-NNN-<slug>.md`.
- La alternativa R1 («solo Markdown») sigue descartada por lo mismo de entonces: la evidencia observada y las aprobaciones citadas no deben poder fabricarse editando un archivo.

## Responsable y fecha

Responsable: josegomezJ3810. Fecha de propuesta: 2026-10-27. La fecha de aceptación se registrará al aprobar este ADR.
