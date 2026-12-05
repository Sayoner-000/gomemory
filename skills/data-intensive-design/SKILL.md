---
name: data-intensive-design
description: Diseña, revisa o diagnostica sistemas que guardan, mueven o derivan datos (modelos y esquemas, almacenamiento, migraciones, compatibilidad entre versiones, concurrencia y transacciones, réplicas, colas y eventos, cachés e índices derivados). Produce una ficha de diseño o hallazgos con evidencia, proporcional a la escala real. Úsala cuando la persona pida diseñar o revisar la arquitectura de datos de una funcionalidad, elegir base de datos o formato, planificar una migración de esquema, razonar sobre consistencia, reintentos o idempotencia, o explicar pérdidas, duplicados o lecturas incoherentes.
---

# Diseño de sistemas intensivos en datos

Método para decidir cómo se guardan, se mueven y se derivan los datos de una
aplicación, y para encontrar por qué fallan. Un sistema es «intensivo en datos»
cuando su dificultad principal es el volumen, la complejidad o la velocidad de
cambio de los datos, no la CPU.

## Capacidades

Prefiere las herramientas MCP de gomemory cuando estén disponibles; como
alternativa usa la CLI `mem`. Sin ninguna de las dos, registra las decisiones
en un documento local y haz las comprobaciones a mano.

- Antes: `search_memories` (alternativa `mem search`) sobre decisiones, bugfix
  y arquitectura del tema, y la constitución del proyecto (skill
  `constitution`; sin ella, las convenciones documentadas del repositorio). Lo
  ya decidido no se replantea sin decir por qué.
- Durante: `codegraph_explore` (alternativa `codegraph explore`; sin grafo,
  búsqueda de texto) para localizar quién escribe y quién lee cada dato, y el
  radio de impacto del cambio.
- Después: `save_memory` (alternativa `mem save`) de tipo `decision` con la
  ficha resumida, o `bugfix` con la causa raíz si diagnosticaste un defecto.
- Riesgo alto (datos irrecuperables, migración sin vuelta atrás, cambio de
  garantías de consistencia): para implementar el cambio con trazabilidad,
  abre una unidad HCD (flujo de unidades de cambio, skill `hcd`); para
  validar un diseño o diff ya escrito, pide una revisión ACR (revisión
  adversarial por consenso, skill `adversarial-consensus-review`). Sin
  ninguna, pide una revisión independiente a otra persona.

## Paso 0: filtro de proporcionalidad

Responde antes de aplicar nada. Solo los ejes que el caso active entran en la
ficha; el resto se declara «no aplica» con una línea de motivo.

Siempre activos: ejes 1 (requisitos), 2 (modelo), 3 (almacenamiento), 4
(evolución) y 9 (fuente de verdad y derivados). Los demás dependen de:

| Pregunta | Si es SÍ, activa | Si es NO |
|---|---|---|
| ¿Hay accesos concurrentes (lectura o escritura, otro proceso, otro hilo o tareas asíncronas intercaladas) a los mismos datos? | Eje 5 completo | Basta con escrituras atómicas |
| ¿Hay más de una copia del dato (réplica, caché, índice, copia en otro servicio)? | Eje 6 (retardo y conflictos) | Omite consistencia entre copias |
| ¿Hay más de una máquina o red de por medio? | Ejes 7 y 8 | Omite fallos parciales entre nodos y consenso; el tiempo local del eje 7 sigue aplicando |
| ¿Los datos o la carga superan una máquina con margen? | Reparto entre nodos (eje 6) | Omite particionado |
| ¿Hay reintentos, reentregas o efectos fuera del sistema (correo, pago, archivo, llamada externa)? | Eje 10 e idempotencia del eje 7 | Omite identificador de extremo a extremo |

El eje 4 no se omite: casi todo sistema convive con datos o binarios de otra
versión (copias de seguridad, clientes sin actualizar, instalaciones
anteriores). Solo se reduce a «sin cambios de esquema ni de formato» cuando el
cambio no los toca.

Regla: una herramienta local con una base embebida no necesita diseño
distribuido. Una arquitectura que resuelve problemas que el caso no tiene es
un defecto de diseño, no una virtud.

## Modos

- **Diseñar**: funcionalidad o sistema nuevo → produce la ficha (sección final).
- **Revisar**: diseño o código existente → recorre los ejes activos y emite
  hallazgos con evidencia (archivo, símbolo, prueba o medición).
- **Diagnosticar**: síntoma observado → usa la tabla de síntomas, formula la
  hipótesis, reprodúcela y confirma la causa antes de corregir.

## Ejes de decisión

### 1. Requisitos que no son funciones

- **Fiabilidad**: el sistema sigue siendo correcto cuando algo falla. Enumera los
  fallos esperables: disco, proceso que muere a mitad, error de programación
  sistemático, error humano de operación. Diseña para que un fallo produzca un
  error visible, nunca datos silenciosamente corruptos.
- **Carga**: descríbela con números concretos del caso (escrituras por segundo,
  lecturas por escritura, tamaño de registro, concurrencia máxima, crecimiento
  mensual). Sin esos números no hay decisión de escalado defendible.
- **Rendimiento**: mide la latencia en percentiles (mediana, p95, p99); la
  media sirve para capacidad y rendimiento total, no para la experiencia del
  usuario. Con llamadas en paralelo manda la más lenta, así que el percentil
  alto de cada pieza se vuelve el típico del conjunto; con llamadas en serie,
  las latencias se suman.
- **Mantenibilidad**: operable (observable, con valores por defecto sensatos,
  recuperable sin heroísmo), simple (complejidad accidental eliminada con buenas
  abstracciones) y evolucionable (cambiar requisitos no obliga a reescribir).

### 2. Modelo de datos

- Datos autocontenidos que se leen enteros → documento. Muchas relaciones
  muchos-a-muchos y consultas cruzadas → relacional. Todo se conecta con todo y
  se recorre por caminos → grafo. Emular un modelo sobre otro funciona, pero con
  fricción: elige por el patrón de acceso dominante.
- El esquema siempre existe. La pregunta es si se impone al escribir (la base
  rechaza lo inválido) o se asume al leer (el código tolera variantes). Elige
  explícitamente y documenta cómo se manejan los registros antiguos.
- Normalizar evita inconsistencias; duplicar acelera lecturas. Cada dato
  duplicado necesita un dueño y un mecanismo que lo mantenga al día.

### 3. Almacenamiento e índices

- Dos familias de motor: registro de solo anexado con compactación (escrituras
  secuenciales rápidas, lecturas que consultan varios segmentos) y páginas
  actualizadas en sitio (lecturas predecibles, escrituras con más amplificación).
  Escoge por la proporción lecturas/escrituras medida, no por moda.
- Cada índice acelera unas lecturas y encarece todas las escrituras. Un índice
  sin consulta que lo use es solo coste.
- Separa la carga transaccional (pocos registros por clave, latencia baja) de la
  analítica (barrer muchas filas). Mezclarlas en el mismo almacén degrada a
  ambas; la analítica suele vivir en una copia derivada orientada a columnas.

### 4. Codificación, esquema y evolución

- **Compatibilidad hacia atrás**: el código nuevo lee datos escritos por el
  viejo. **Hacia delante**: el código viejo lee datos escritos por el nuevo sin
  romperse y sin perder los campos que no entiende al reescribir el registro.
- Supón siempre que conviven versiones: despliegue gradual, cliente móvil sin
  actualizar, binario instalado de otra versión, copia de seguridad antigua.
- Reglas de cambio seguro: añadir campos opcionales con valor por defecto; no
  reutilizar nombres ni identificadores de campo retirados; no cambiar el tipo
  ni el significado de un campo existente; borrar solo cuando ningún lector
  vivo lo necesite.
- Compatibilidad hacia delante en bases: columnas nuevas opcionales o con
  valor por defecto (nunca obligatorias sin él), inserciones con lista
  explícita de columnas y lectores que ignoran tablas y columnas desconocidas.
  Compruébalo abriendo una base nueva con el binario anterior en una prueba.
- Migraciones: prefiere cambios aditivos aplicables en caliente. Un cambio
  incompatible se hace en fases: escribir ambos formatos en la misma
  transacción → rellenar los registros históricos → migrar lectores → dejar de
  escribir el viejo → retirarlo. Alternativa: exportación versionada. Nunca
  reescribas en sitio sin vuelta atrás.
- Los datos cruzan fronteras por tres vías (base compartida, llamada entre
  servicios, mensaje asíncrono); cada una necesita su propio contrato versionado.

### 5. Concurrencia y transacciones

Una transacción convierte muchos fallos posibles en uno solo: abortar y
reintentar. Nombra el nivel de aislamiento que usas y la anomalía que admite.

| Anomalía | Qué pasa | Defensa mínima |
|---|---|---|
| Lectura sucia | Se lee algo que luego se deshace | Leer solo lo confirmado |
| Escritura sucia | Se pisa una escritura no confirmada | Bloqueo por registro |
| Lectura desfasada (*read skew*) | Una lectura larga ve estados mezclados de distintos momentos | Instantánea consistente (*snapshot isolation*) |
| Actualización perdida | Dos leen-modifican-escriben y uno pisa al otro | Operación atómica, bloqueo explícito o comparar-e-intercambiar |
| Sesgo de escritura (*write skew*) | Dos transacciones leen la misma condición y escriben cosas distintas que juntas la violan | Serializable, o materializar el conflicto en una fila que se bloquee |
| Fantasma (*phantom*) | Una escritura cambia el resultado de una búsqueda ya hecha | Serializable, bloqueo por rango o predicado, materializar el conflicto, o restricción única si la regla es de unicidad |

- Motores con bloqueo de base completa (bases embebidas como SQLite): si la
  transacción lee y luego escribe, pide el bloqueo de escritura al inicio
  (`BEGIN IMMEDIATE`); promover lectura a escritura a mitad falla justo en la
  carrera aunque haya espera configurada. Configura el tiempo de espera
  (`busy_timeout`) antes de activar el modo WAL (`journal_mode=WAL`): el cambio
  de modo pide un bloqueo exclusivo. En motores con bloqueo por fila, bloquea
  solo las filas leídas (`SELECT … FOR UPDATE`) en vez de toda la transacción.
- Reintentar solo es seguro si la operación es idempotente, o si hay certeza
  de que la transacción abortó y no emitió efectos externos. Un error al
  confirmar puede ocultar una confirmación cuyo acuse se perdió. Acota los
  reintentos con espera creciente y aleatoria.
- Las escrituras a archivos fuera de la base deben ser atómicas: temporal en el
  mismo sistema de archivos → `fsync` del archivo → renombrar → `fsync` del
  directorio. En Windows usa el reemplazo atómico de la plataforma, porque
  renombrar sobre un archivo existente se comporta distinto.

### 6. Copias del dato: réplicas, cachés e índices derivados

- Toda copia tiene retardo. Decide qué ve el usuario mientras tanto:
  - **Leer lo propio**: quien escribió ve su escritura (leer del origen tras
    escribir, o marcar la versión mínima esperada).
  - **Lecturas monótonas**: nadie ve retroceder el tiempo (fijar cada usuario a
    una copia).
  - **Prefijo consistente**: nadie ve una respuesta antes que su pregunta.
- Con varios puntos de escritura habrá conflictos. «Gana el último» descarta
  datos en silencio; prefiere evitar el conflicto (un dueño por registro),
  fusionar con reglas del dominio o conservar las versiones concurrentes.
- Repartir datos entre nodos: por rango (consultas por intervalo, riesgo de
  puntos calientes) o por hash (reparto uniforme, sin intervalos). Planifica el
  rebalanceo antes de necesitarlo y vigila las claves calientes.

### 7. Fallos parciales y tiempo

- Una petición sin respuesta no dice si se ejecutó. Diseña para el caso
  «se hizo, pero no me enteré»: identificador de petición y deduplicación.
- Un timeout no distingue red lenta, nodo caído o proceso pausado. Elige su
  valor con la latencia medida (p99 más margen), no con un número redondo.
- Los relojes saltan, se desajustan y difieren entre máquinas y zonas horarias.
  No ordenes eventos de distintas fuentes por hora local; usa contadores
  monótonos o versiones. Mide duraciones (timeouts, permisos, caducidades en
  memoria) con el reloj monótono del proceso, nunca con la hora del sistema.
  Una marca de creación u observación más adelantada que «ahora» más una
  tolerancia de desfase es sospechosa: no la uses para decidir caducidades
  (trátala como vencida para forzar la revisión). Las marcas que están en el
  futuro por diseño (caducidad, tarea programada) son válidas.
  Fija y documenta la zona horaria de toda marca persistida.
- Un proceso puede pausarse y despertar creyendo que aún tiene un permiso
  vencido. Protege recursos compartidos con un número de turno creciente que el
  almacenamiento valide y rechace si es antiguo.
- Ningún nodo decide solo que otro está muerto: la verdad la fija una mayoría
  o un servicio de coordinación probado. No implementes consenso propio.

### 8. Consistencia y coordinación

- **Copia única aparente** (*linearizable*: cada lectura ve la última escritura confirmada):
  necesaria para unicidad, bloqueos y elección de líder; cuesta latencia y
  disponibilidad ante cortes de red.
- **Causal** (se respeta el orden causa-efecto, lo concurrente puede verse en
  distinto orden): suficiente para la mayoría de flujos de usuario y mucho más
  barata.
- Pide la garantía más débil que el requisito tolere y escríbela en la ficha.
- Confirmación atómica entre sistemas heterogéneos (dos fases) bloquea ante
  fallos del coordinador; prefiere un log común y consumidores idempotentes.

### 9. Datos derivados, lotes y eventos

- Declara una **fuente de verdad** por dato. Todo lo demás (índices, cachés,
  búsquedas de texto, resúmenes, embeddings, vistas materializadas, copias
  instaladas) es derivado y debe poder regenerarse desde ella.
- Mantén las entradas inmutables y las transformaciones deterministas: así un
  error se corrige arreglando el código y reprocesando.
- Propaga cambios con un registro ordenado (captura de cambios o eventos) en vez
  de escrituras dobles desde la aplicación: la escritura doble diverge al primer
  fallo entre ambas.
- Cola con acuse (cada mensaje a un consumidor, se borra al confirmarlo) para
  repartir tareas; log ordenado con posición (se puede releer) para derivar
  estado. Un consumidor guarda su posición junto con el efecto, o el efecto es
  idempotente.
- «Exactamente una vez» se consigue con entrega al-menos-una-vez más efectos
  idempotentes, no con promesas del transporte.
- Distingue tiempo del evento y tiempo de proceso; define qué hacer con los
  eventos rezagados en cada ventana.

### 10. Corrección de extremo a extremo y ética

- Las garantías de cada capa no suman una garantía total: lleva un identificador
  único desde el origen de la petición hasta el último efecto y deduplica ahí.
- La **integridad** (no perder ni corromper ni duplicar) no se negocia; la
  **puntualidad** (verlo ya) sí. Diseña para corregir retrasos, no pérdidas.
- Verifica y audita: sumas de comprobación, conteos de reconciliación entre
  fuente y derivados, pruebas de restauración de copias de seguridad.
- Guarda el mínimo de datos personales, con propósito, retención y borrado
  definidos; las copias derivadas también deben poder borrarse.

## Diagnóstico por síntoma

| Síntoma | Hipótesis a comprobar primero |
|---|---|
| Un cambio «desaparece» con escrituras simultáneas | Actualización perdida (eje 5) |
| Se viola una regla que se comprueba antes de escribir | Sesgo de escritura o fantasma (eje 5) |
| Error de base ocupada pese a tener espera configurada | Promoción de lectura a escritura a mitad de transacción; orden de la configuración inicial (eje 5) |
| El usuario no ve lo que acaba de guardar | Lectura desde una copia retrasada (eje 6) |
| Duplicados tras un fallo o un reintento | Falta de identificador de petición o de idempotencia (ejes 7 y 10) |
| Índice, caché o búsqueda no coincide con la fuente | Escritura doble o derivado sin reconstrucción (eje 9) |
| Versión vieja falla al leer datos nuevos o los mutila | Falta de compatibilidad hacia delante (eje 4) |
| Orden de eventos absurdo o caducidades erróneas | Reloj local, zona horaria implícita o marca del futuro (eje 7) |
| Latencia típica aceptable pero quejas de lentitud | Percentil alto ignorado o multiplicado por llamadas en serie (eje 1) |
| Un nodo actúa como dueño tras haberlo perdido | Permiso vencido sin número de turno validado (eje 7) |

Reproduce antes de corregir: una prueba que falle por la carrera, la versión o
el reloj concretos (para carreras, fuerza el intercalado con barreras o
pausas inyectadas). Si no se puede reproducir, contén el daño primero (detener
la escritura afectada, copia de seguridad, reconciliar), registra la causa
como hipótesis con la evidencia disponible y añade la observabilidad que la
confirmaría. Guarda la causa raíz con `save_memory` de tipo `bugfix`.

## Ficha de diseño (salida del modo Diseñar)

```
## Ficha de datos: <funcionalidad>
- Alcance y ejes activos (paso 0): <ejes activos> · no aplica: <eje — motivo>
- Carga: <escrituras/s, lecturas/escritura, tamaño, concurrencia, crecimiento>
- Objetivos: <p50/p99 por operación; disponibilidad; RPO/RTO si hay datos críticos>
- Fuente de verdad: <almacén y dueño> · Derivados: <lista y cómo se regeneran>
- Modelo y esquema: <documento/relacional/grafo; al escribir o al leer; motivo>
- Almacenamiento e índices: <motor, índices y la consulta que justifica cada uno>
- Evolución: <compatibilidad atrás/delante, plan de migración por fases, vuelta atrás>
- Concurrencia: <nivel de aislamiento, anomalías admitidas y su defensa>
- Copias y consistencia: <garantía elegida por lectura; manejo del retardo y conflictos>
- Fallos: <timeouts con su base medida, reintentos, idempotencia, identificador de petición>
- Tiempo: <fuente de orden, zona horaria persistida, marcas inválidas>
- Observabilidad y verificación: <métricas en percentiles, reconciliación, prueba de restauración>
- Datos personales: <qué, propósito, retención, borrado en derivados>
- Alternativas descartadas: <opción — por qué no>
- Riesgos abiertos: <riesgo — propuesta de cierre>
```

## Hallazgos (salida de los modos Revisar y Diagnosticar)

Un hallazgo por defecto, con: eje, severidad, evidencia verificable (ruta y símbolo, prueba o medición),
escenario concreto que lo dispara y propuesta de cierre con su validación. Sin
evidencia es una pregunta abierta, no un hallazgo.

Severidad:
- **Crítica**: puede perder, corromper o duplicar datos, o exponer datos
  personales.
- **Alta**: rompe una garantía declarada (consistencia, compatibilidad entre
  versiones, idempotencia) o deja el sistema sin vuelta atrás.
- **Media**: degrada rendimiento o disponibilidad, o deja una carrera
  improbable sin defensa.
- **Baja**: mantenibilidad, observabilidad o documentación.

## Patrones de referencia en herramientas locales

Ejemplos de cómo se aplican los ejes a un sistema de un solo nodo con base
embebida (como gomemory y pi-gomemory):

- Base SQLite con varios procesos (hooks, sesiones paralelas): modo WAL,
  `busy_timeout` configurado antes de `journal_mode`, y transacciones que
  piden el bloqueo de escritura al inicio.
- Esquema solo aditivo: tablas y columnas nuevas, nunca borrar ni renombrar;
  cualquier binario posterior abre cualquier base anterior. Hacia delante, las
  columnas nuevas son opcionales y el binario viejo ignora lo que no conoce. Un
  cambio incompatible viaja como exportación versionada.
- Índices de búsqueda, grafos de código, embeddings y copias instaladas de
  archivos son derivados: se reconstruyen desde la fuente y se detecta su
  desvío comparando contenido o huella.
- Instaladores idempotentes: comparar antes de escribir, escritura atómica,
  marca de huella para distinguir copias intactas de copias editadas por la
  persona. Las editadas nunca se pisan: se informa del desvío y la persona
  decide si restaura la versión vigente.
- Marcas de tiempo persistidas con zona fija y explícita; una marca de
  revisión más adelantada que «ahora» se trata como vencida para forzar una
  nueva revisión.

## Criterio de salida

- Ficha o lista de hallazgos completa para los ejes activos, con «no aplica»
  justificado para el resto.
- En el modo Diseñar, cada decisión no trivial tiene alternativa descartada.
  En todos los modos, cada riesgo o hallazgo tiene propuesta de cierre.
- Decisión (Diseñar), causa raíz (Diagnosticar) o resumen de hallazgos y
  veredicto (Revisar) guardado en la memoria del proyecto como `decision` o
  `bugfix`; sin memoria disponible, en el documento local, que cuenta como
  cumplimiento.
