---
name: hcd-fusion
description: "Paso fusion de HCD: revisa la mantenibilidad del diff de la unidad tras el último verde y antes de verify --stale, contra la §16.1 de la Constitución."
---

# HCD — fusión

Aplica las **Reglas comunes** de `hcd`; si no están en contexto, carga esa sección antes de continuar. Usa `next_action` del motor; los `warnings` son informativos. Cita las huellas de normas salvo `norms_changed`. Si entras sin estado vigente, ejecuta `mem hcd show --json --client <agente>`.

La fusión es la última mirada antes de integrar: busca lo que las pruebas no ven (complejidad duplicada, capas cruzadas, archivos que crecen sin control) y propone reducir conceptos, no moverlos de sitio. Aplica la §16.1 «Diseño mantenible» de la Constitución y las reglas HCD-QUALITY-01..07 del Playbook.

## 1. Cuándo se ejecuta

- **Momento:** con todas las tareas en verde y el código estable, justo antes de `mem hcd verify --stale`. Así una sola revalidación cubre las tareas y cualquier ajuste que salga de la fusión.
- **Ceremonia completa:** siempre.
- **Vía rápida:** solo si se cumple alguna señal medible del diff de la unidad:
  - un archivo de producción cruza 1000 líneas;
  - `mem hcd impact --cycles --json --client <agente>` reporta un ciclo nuevo;
  - el diff añade más de 300 líneas de código de producción (sin contar pruebas, documentación ni `hcd/`).

  Sin señales, registra la omisión con su motivo en una línea (paso 4) y continúa.

## 2. Qué se revisa

1. **El diff de la unidad**, no el repositorio: los archivos de producción que la unidad cambió respecto de su base de integración. Lee con las herramientas nativas de lectura y de grafo de código del entorno, no con comandos de consola sobre el código.
2. **Radio de impacto:** `mem hcd impact --cycles --json --client <agente>` (añade `--files <ruta>` o `--symbol <S>` para acotar) para conocer llamadores, ciclos y pruebas afectadas; sin `--cycles` el motor no calcula ciclos. Si `coverage` es `partial` o `unavailable`, decláralo en el informe.
3. **Hogar canónico:** si el Alcance trae la línea «Hogar canónico:», contrasta el diff con ella; la lógica que acabó en otro sitio es un hallazgo.
4. **Bloqueos presuntos** (cada uno es un hallazgo salvo justificación explícita):
   - un archivo de producción por encima de 1000 líneas o que las cruza con este cambio;
   - una rama especial para un caso particular dentro de un flujo compartido;
   - una función, tipo o capa que solo reenvía sin aportar invariante, traducción ni límite;
   - un cast, aserción de tipo u opcional que oculta una invariante que la firma podría expresar;
   - lógica fuera de su capa canónica o que duplica una utilidad existente;
   - un cambio de estado de varios pasos que puede quedar a medias;
   - complejidad redistribuida (dividida o movida) en vez de eliminada;
   - una dependencia añadida o actualizada en un manifiesto o lockfile sin la validación de HCD-DEPS-01 citada en la unidad.

## 3. Qué sale de la revisión

Cada hallazgo termina en una de dos salidas, tarea nueva o rechazo justificado; no hay tercera:

- **Aceptado:** se convierte en una tarea nueva del Checklist mediante `/hcd-tasks`, con su comprobación. Añadir tareas no invalida la aprobación de la definición. Se implementa con `/hcd-implement` y se verifica con `/hcd-verify` como cualquier otra.
- **Rechazo justificado:** se explica en el informe por qué no aplica (por ejemplo, el archivo grande es generado o el cast lo impone una API externa).

Un cambio que ampliaría el alcance aprobado no es una tarea: pasa por `/hcd-clarify`.

## 4. Informe

Escribe el informe en la sección `## Fusión` de `doc_path` (añádela al final si no existe). Esa sección no forma parte de las revisiones: escribirla no caduca evidencia ni aprobación.

```markdown
## Fusión
work_revision: <12 hexadecimales vigentes>
Huella: constitution_revision <rev> · playbook_revision <rev>
Resultado: <sin hallazgos | N aceptados como tareas X, Y | omitida: motivo>
- <hallazgo>: <aceptado → tarea N | rechazado: motivo>
```

Si la fusión añadió tareas, el informe cita la `work_revision` resultante después de añadirlas. El motor valida `## Fusión` (`work_revision` vigente y `Resultado:` no vacío; en ceremonia completa rechaza `omitida:`) y emite `FUSION-MISSING` o `FUSION-INVALID` (`CRITICAL`) en `analyze`/`close` si falta o no es válida. Cuando todo esté en verde, sigue con `/hcd-verify` (`mem hcd verify --stale`) y después `/hcd-close`.
