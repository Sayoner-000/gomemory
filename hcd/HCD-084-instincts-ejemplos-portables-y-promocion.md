# Instincts: ejemplos portables y promoción global fiable

ID: HCD-084
Tipo: fix
Carril: full
Motivo: La privacidad de los ejemplos, el tratamiento de registros existentes y los criterios de aprendizaje y de procedencia global requieren decisiones coordinadas.

## Intención
Evitar que los instincts de comandos conserven rutas privadas, refuercen usos contrarios a las reglas vigentes o se promuevan por observaciones de carpetas que no deben contar como proyectos, sin perder hábitos válidos ni impedir la memoria local.

## Reproducción
Con `mem` 2.66.0, consultar en solo lectura el archivo `instincts.db` del directorio de datos de gomemory. La consulta devuelve únicamente conteos, no los comandos almacenados:

```sql
SELECT count(*) AS total,
       sum(kind = 'cmd') AS comandos,
       sum(confidence >= 0.5) AS sobre_umbral,
       sum(json_array_length(projects) >= 2) AS varias_claves,
       sum(json_array_length(projects) = 1) AS una_clave,
       sum(description LIKE '%/Users/%' OR description LIKE '%/private/tmp/%'
           OR description LIKE '%/var/folders/%' OR description LIKE '%/tmp/%') AS con_rutas
FROM instinct_global;

SELECT sum(description LIKE '%/Users/%' OR description LIKE '%/private/tmp/%') AS prefijos_iniciales,
       sum(json_array_length(projects) >= 2 AND
           (description LIKE '%/Users/%' OR description LIKE '%/private/tmp/%'
            OR description LIKE '%/var/folders/%' OR description LIKE '%/tmp/%')) AS con_rutas_y_varias_claves
FROM instinct_global;

SELECT slug, confidence, json_array_length(projects) AS claves,
       description LIKE '%.md%' AS sobre_markdown,
       description LIKE '%settings%' AS sobre_ajustes
FROM instinct_global
WHERE slug IN ('cmd:awk', 'cmd:cp') ORDER BY slug;
```

Resultado observado: `174|174|174|58|116|47`; 39 muestras coinciden con los dos primeros prefijos y 13 de las 47 pertenecen a filas con varias claves. `cmd:awk` con una muestra sobre Markdown y `cmd:cp` con una muestra sobre ajustes tienen confianza `0.9` y tres claves cada uno. Esas muestras ilustran el problema; la clave por sí sola no prueba que todos sus usos hayan infringido una regla. El contexto automático muestra el patrón y sus estadísticas, no el ejemplo crudo; el problema de rutas se comprobó en el almacenamiento.

Para reproducir sin datos personales, usar un directorio de datos aislado. Observar cuatro ejecuciones equivalentes de un comando permitido con una ruta absoluta sintética y plegar la cola. En 2.66.0 la ruta queda en la descripción local y puede pasar al registro global al alcanzar el umbral. Para reproducir la filtración por la clave, observar `cp borrador destino` en el entorno aislado: en 2.66.0 el argumento `borrador` puede quedar en `cmd:cp-borrador`. Para reproducir el problema de reglas, usar una lectura de Markdown por `awk` en un entorno con lector nativo y reglas activas que produzca advertencia en `PreTool` y complete la ejecución con `PostTool`: hoy el flujo de observación no usa la decisión previa. Un bloqueo obedecido se comprueba por separado y no se simula como una ejecución completada. Ejecutar los casos en una raíz Git y en una carpeta de trabajo sin Git y fuera del directorio temporal configurado: hoy esta última puede sumar una clave al registro global.

## Alcance
Incluido: observaciones nuevas de comandos que entran por el hook, se pliegan localmente y pueden aportar a `instincts.db`. Se conserva el patrón canónico, su procedencia y los datos necesarios para deduplicar y calcular sus estadísticas; no se guarda el comando completo, sus argumentos originales ni un ejemplo aparte (Q2). El contexto, la confirmación y la evolución de estos patrones no deben depender de una muestra cruda. El filtro de aprendizaje usa la evaluación de las reglas activas de herramientas nativas sobre la invocación concreta en `PreTool` (Q5), no un aviso ajeno a esas reglas ni una prohibición por nombre de binario. Una advertencia nativa impide aprender en el `PostTool` de esa invocación, aunque se ejecute. Un bloqueo obedecido no aporta sin `PostTool`. Con las reglas nativas activas, si no se puede vincular inequívocamente el `PostTool` con el veredicto del `PreTool` de esa misma invocación, se omite la observación; no se reevalúan las reglas en `PostTool` (Q7). El filtro no altera el veredicto de ejecución ni su precedencia. Para observaciones nuevas, solo las raíces de repositorios Git no temporales aportan al umbral global (Q3); la elegibilidad no cambia dónde funciona la memoria local. Una raíz debe tener metadatos Git válidos: un archivo `.git` con destino inexistente o inválido no acredita un repositorio. Se compara la ruta física de la raíz con el temporal del proceso y con el temporal estándar de la plataforma; en Unix se excluye `/tmp` aunque `os.TempDir()` apunte a otro directorio. Las raíces que comparten el directorio común de metadatos Git verificado cuentan como un solo repositorio para promoción global, incluidos sus worktrees (Q6). Esta agrupación no cambia la identidad ni el almacenamiento local. Los aportes históricos sin procedencia verificable se conservan, pero no acreditan proyectos ni confianza para promoción global. El patrón solo vuelve a ser elegible con observaciones nuevas válidas en dos proyectos elegibles distintos (Q4). Cada proyecto acredita su aporte con confianza calculada solo sobre su evidencia nueva válida. El máximo global se calcula solo entre aportes acreditados; se conservan los umbrales vigentes de listado (`0.5`) y contexto (`0.7`). Un plegado sin observaciones nuevas no vuelve a acreditar aportes históricos.

Excluido: cambiar la identidad de proyecto de gomemory o impedir el uso de memoria local en carpetas sin Git; cambiar el umbral de confianza o el requisito de dos proyectos elegibles; borrar memorias confirmadas; cambiar qué comandos permite ejecutar el agente; modificar el aprendizaje de correcciones de texto; ejecutar una limpieza retroactiva de muestras históricas o de la cola pendiente al actualizar (Q1).

Normas aplicables: Constitución §§5, 6, 10, 18, 20 y 21 (persistencia segura, compatibilidad, pruebas, artefacto HCD y privacidad); Playbook HCD-FLOW-02, HCD-DEF-01, HCD-TRACE-01 y HCD-TDD-01. Se conserva la separación entre estadísticas locales y registro global (spec 040 R12; memoria 829) y el formato de contexto sin muestra cruda (memoria 835).

Mapa de impacto de CodeGraph: `Observe` y `ObservationKey` capturan y clasifican; `FoldPending` y `RecordProject` registran los aportes; `FindProjectRoot` y `underTempDir` determinan la raíz y la exclusión actual; `GlobalFor` e `InstinctContext` consumen las propuestas. La inspección del grafo identifica las rutas de código, no acredita la procedencia de las claves históricas.

## ¿Qué pasa si no lo hacemos?
Los ejemplos nuevos pueden seguir guardando rutas específicas de una máquina. Las reglas y el aprendizaje pueden discrepar: una observación incompatible puede sumar confianza aunque represente un hábito que no se debe recomendar. El conteo global puede reflejar carpetas de paso en vez de proyectos independientes.

## Alternativa más barata
Rechazar manualmente las propuestas problemáticas en el proyecto actual reduce lo que se muestra aquí. No elimina las rutas guardadas, no corrige la procedencia global y no evita que se registren nuevas observaciones equivalentes en otros proyectos. No sustituye la corrección.

## Historias
### US1. Patrones sin comandos crudos
Como persona que reutiliza hábitos entre proyectos, quiero conservar el patrón aprendido sin guardar la ejecución cruda, para poder revisar y reutilizar hábitos sin exponer rutas ni argumentos.
- C-01: Dadas ejecuciones permitidas de `cp` con nombres posicionales distintos y de `go test` con argumentos sintéticos, cuando se registran y se pliegan, entonces las primeras comparten `cmd:cp` y las segundas conservan `cmd:go-test`. Solo un subcomando reconocido para el binario puede formar parte del patrón; un argumento libre no cuenta como subcomando. Ni la clave ni la descripción conservan argumentos o rutas originales, el comando completo ni un ejemplo separado en la cola o en los registros local y global.
- C-02: Dado un ejemplo histórico con una ruta privada, cuando se registra y pliega una observación nueva de otro patrón, entonces no se ejecuta una limpieza retroactiva del ejemplo histórico.

### US2. Aprendizaje compatible con las reglas
Como persona que configura las reglas de trabajo, quiero que una infracción no refuerce un hábito, para que las propuestas no contradigan esas reglas.
- C-03: Dado el mismo binario en dos usos permitidos para ejecución, uno sin advertencia nativa y otro con advertencia nativa en `PreTool`, cuando cada invocación completa su propio `PostTool` y se pliega la cola, entonces solo la primera cuenta para el aprendizaje local y puede sumar evidencia global. Un aviso ajeno a las reglas nativas no sustituye esa evaluación. Con las reglas nativas activas, un `PostTool` sin vínculo inequívoco con su veredicto `PreTool` no crea observación y no cambia el resultado de la ejecución.
- C-06: Dada una invocación bloqueada en `PreTool`, cuando el agente respeta el bloqueo y no emite `PostTool`, entonces no se crea ninguna observación ni se alteran sus conteos. En ambos casos, el veredicto de ejecución original no cambia.

### US3. Procedencia verificable de la promoción global
Como persona que usa gomemory en varios espacios de trabajo, quiero que solo proyectos elegibles cuenten para la promoción, para que una carpeta de paso no se confunda con reiteración entre proyectos.
- C-04: Dado un patrón nuevo con confianza suficiente en una raíz de repositorio Git no temporal, cuando también se observa en una carpeta sin Git o en un repositorio temporal, entonces no se ofrece globalmente por esos aportes; cuando se observa con confianza suficiente en un segundo repositorio Git no temporal con otro directorio común de metadatos, sí puede ofrecerse. Las carpetas excluidas siguen aprendiendo localmente. La comprobación incluye una referencia Git rota y, en Unix, un repositorio bajo `/tmp` con el temporal del proceso configurado en otro lugar.
- C-05: Dado un patrón de comando con confianza histórica `0.9` sin procedencia verificable, observado desde un tercer proyecto sin fila local, cuando se consulta tras un plegado vacío o con menos de cuatro observaciones nuevas válidas en cualquiera de los dos proyectos elegibles del caso, entonces no aparece como propuesta global en listado ni en contexto y se conservan los datos históricos. Con cuatro observaciones válidas en cada proyecto (`0.5`), aparece en el listado, no en el contexto. Cuando uno alcanza 16 observaciones válidas (`0.7`), puede aparecer en el contexto global si cumple las condiciones vigentes de frescura y selección.

- C-07: Dado un repositorio elegible con dos worktrees que comparten sus metadatos Git, cuando cada worktree observa el mismo patrón con confianza suficiente, entonces ambos aportan como un solo repositorio y no alcanzan por sí solos el mínimo de dos, sin fusionar los registros locales.

## Aclaraciones
- [x] Q1. ¿Cómo debemos tratar las muestras históricas con rutas privadas en la cola y en los registros local y global? → entonces basta con corregir las observaciones nuevas
- [x] Q2. ¿Qué debe conservar una observación nueva de comando: solo el patrón y sus estadísticas, o también un ejemplo generalizado sin argumentos originales? → 1 — Solo el patrón y sus estadísticas. No se guarda el comando original.
- [x] Q3. ¿Qué raíces deben contar para promover globalmente observaciones nuevas, sin cambiar dónde funciona la memoria local? → 1 — Solo repositorios Git no temporales. Las carpetas sin Git siguen aprendiendo localmente, pero no cuentan para la promoción.
- [x] Q4. ¿Deben los aportes históricos sin procedencia Git verificable seguir contando para la promoción global o volver a validarse mediante observaciones nuevas elegibles? → 1 — Dejar de contar los aportes históricos sin procedencia verificable hasta que el patrón vuelva a observarse en proyectos elegibles, sin borrar datos ni limpiar muestras históricas.
- [x] Q5. Si una regla activa de herramientas nativas advierte sobre un comando pero permite ejecutarlo, ¿debe esa observación contar para el aprendizaje o quedar excluida como las ejecuciones bloqueadas? → 1 — No contar los comandos advertidos ni los bloqueados por las reglas activas de herramientas nativas. No cambia qué comandos puede ejecutar el agente.
- [x] Q6. Para promoción global, ¿los worktrees que comparten los mismos metadatos Git deben contar como un repositorio o como proyectos separados por raíz? → 1 — Como un solo repositorio. Abrir otra copia de trabajo no aporta evidencia de un proyecto independiente.
- [x] Q7. Si las reglas nativas están activas y un PostTool no puede vincularse de forma inequívoca al veredicto de su PreTool, ¿se omite esa observación o se permite reevaluar las reglas en PostTool como respaldo? → 1 — No aprender de esa ejecución si no puede vincularse inequívocamente a su PreTool. No afecta al comando ni a su resultado.

## Slices
### VS-01. Los patrones nuevos se conservan sin comandos crudos
Tareas: 1, 2
Criterios: C-01, C-02

Una invocación nueva deja únicamente el patrón canónico y los datos necesarios para sus estadísticas en la cola y los registros. Las muestras históricas no se limpian retroactivamente.

### VS-02. Los usos advertidos o bloqueados no enseñan hábitos
Tareas: 3, 4
Criterios: C-03, C-06

El flujo de hooks conserva la decisión de ejecución y evita que el aprendizaje registre advertencias nativas seguidas de ejecución o invocaciones bloqueadas sin ejecución.

### VS-03. Solo repositorios elegibles e independientes aportan globalmente
Tareas: 5, 6, 7
Criterios: C-04, C-07

El conteo distingue raíces Git válidas no temporales, trata los worktrees con metadatos Git compartidos como un repositorio y deja intacto el alcance de la memoria local.

### VS-04. Un patrón histórico recupera alcance global solo con evidencia nueva
Tareas: 8, 9, 10
Criterios: C-05

Depende de VS-03. La evidencia histórica se conserva sin acreditar el umbral global. El listado y el contexto vuelven a mostrar el patrón al alcanzar sus respectivos umbrales con observaciones nuevas elegibles.

## Checklist
- [x] 1. Corregir la clave que incorpora posiciones libres en `domain/instinct.go` → `go test ./domain -run '^TestInstinctCanonicalCommandKey$'`
- [x] 2. Guardar solo la etiqueta canónica de la observación nueva desde `application/usecases/instincts.go` hasta ambos registros, sin limpiar muestras anteriores → `go test ./adapters/secondary/persistence -run '^TestInstinctNewCommandsStoreOnlyCanonicalPattern$'`
- [x] 3. Omitir del aprendizaje en `application/usecases/expand_hook.go` y su adaptador las invocaciones advertidas por reglas nativas o sin vínculo inequívoco mientras esas reglas estén activas → `go test ./adapters/primary/cli -run '^TestInstinctHookWarningDoesNotTeach$'`
- [x] 4. Comprobar que el bloqueo `PreTool` sin `PostTool` no registra nada en el flujo de `adapters/primary/cli/hook_expand.go` → `go test ./adapters/primary/cli -run '^TestInstinctHookBlockDoesNotTeach$'` (guarda de regresión: sin rojo si el bloqueo ya impide la observación)
- [x] 5. Validar la procedencia Git de raíces nuevas en `adapters/secondary/persistence/instinct_git_origin.go` y su cableado en `infrastructure/container.go` → `go test ./infrastructure -run '^TestInstinctGitOriginRequiresValidMetadata$'`
- [x] 6. Excluir raíces temporales del cableado global en `infrastructure/container.go`, sin excluirlas localmente → `go test ./infrastructure -run '^TestInstinctTemporaryRootsRemainLocal$'`
- [x] 7. Deduplicar worktrees por repositorio verificado en `infrastructure/container.go` y el flujo de `application/usecases/instincts.go` → `go test ./infrastructure -run '^TestInstinctWorktreesShareGlobalOrigin$'`
- [x] 8. Persistir la confianza de evidencia nueva separada de la histórica en `adapters/secondary/persistence/instincts.go` → `go test ./adapters/secondary/persistence -run '^TestInstinctVerifiedConfidenceExcludesHistory$'`
- [x] 9. Restituir propuestas solo con los umbrales vigentes en el listado y contexto de `application/usecases/instincts.go` → `go test ./adapters/secondary/persistence -run '^TestInstinctGlobalRequalificationThresholds$'`
- [x] 10. Verificar la regresión del repositorio desde `go.mod` tras completar los cuatro slices → `go vet ./... && go test -race ./...` (regresión final, no requiere rojo)

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-07 07:53 -05:00 · tarea 1 · rojo observado · caducada · `go test ./domain -run "^TestInstinctCanonicalCommandKey$"` (salida 1)
      --- FAIL: TestInstinctCanonicalCommandKey (0.00s)
          instinct_canonical_test.go:14: key for "cp borrador destino" = "cmd:cp-borrador", want "cmd:cp"
          instinct_canonical_test.go:17: label for "cp borrador destino" = "cp borrador", want "cp"
          instinct_canonical_test.go:14: key for "cp otro destino" = "cmd:cp-otro", want "cmd:cp"
          instinct_canonical_test.go:17: label for "cp otro destino" = "cp otro", want "cp"
          instinct_canonical_test.go:14: key for "go confidential-package" = "cmd:go-confidential-package", want "cmd:go"
          instinct_canonical_test.go:17: label for "go confidential-package" = "go confidential-package", want "go"
          instinct_canonical_test.go:14: key for "git confidential-argument" = "cmd:git-confidential-argument", want "cmd:git"
          instinct_canonical_test.go:17: label for "git confidential-argument" = "git confidential-argument", want "git"
      FAIL
      FAIL	mem/domain	0.281s
      FAIL
- 2026-12-07 07:53 -05:00 · tarea 1 · verde · caducada · `go test ./domain -run "^TestInstinctCanonicalCommandKey$"` (salida 0)
      ok  	mem/domain	0.189s
- 2026-12-07 07:54 -05:00 · tarea 2 · rojo observado · caducada · `go test ./adapters/secondary/persistence -run "^TestInstinctNewCommandsStoreOnlyCanonicalPattern$"` (salida 1)
      --- FAIL: TestInstinctNewCommandsStoreOnlyCanonicalPattern (0.02s)
          instincts_canonical_test.go:48: queued pattern = "cmd:cp", text = "cp borrador destino"; expected cmd:cp and its canonical label
          instincts_canonical_test.go:48: queued pattern = "cmd:cp", text = "cp otro destino"; expected cmd:cp and its canonical label
          instincts_canonical_test.go:48: queued pattern = "cmd:cp", text = "cp /tmp/instinct-fixture-one destino"; expected cmd:cp and its canonical label
          instincts_canonical_test.go:48: queued pattern = "cmd:cp", text = "cp /tmp/instinct-fixture-two destino"; expected cmd:cp and its canonical label
          instincts_canonical_test.go:57: local = "cp /tmp/instinct-fixture-two destino", 4, <nil>
          instincts_canonical_test.go:60: global = "cp /tmp/instinct-fixture-two destino", <nil>
      FAIL
      FAIL	mem/adapters/secondary/persistence	0.217s
      FAIL
- 2026-12-07 07:54 -05:00 · tarea 2 · verde · caducada · `go test ./adapters/secondary/persistence -run "^TestInstinctNewCommandsStoreOnlyCanonicalPattern$"` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.226s
- 2026-12-07 07:57 -05:00 · tarea 3 · rojo observado · caducada · `go test ./adapters/primary/cli -run "^TestInstinctHookWarningDoesNotTeach$"` (salida 1)
      --- FAIL: TestInstinctHookWarningDoesNotTeach (0.00s)
          hook_expand_instincts_test.go:52: expected the one allowed observation, got 2, <nil>
      FAIL
      FAIL	mem/adapters/primary/cli	0.380s
      FAIL
- 2026-12-07 07:57 -05:00 · tarea 4 · falló · caducada · `go test ./adapters/primary/cli -run "^TestInstinctHookBlockDoesNotTeach$"` (salida 1)
      --- FAIL: TestInstinctHookBlockDoesNotTeach (0.00s)
          hook_expand_instincts_test.go:62: expected a native denial: {stdout:[gomemory expand] regla native-read-over-shell: leer código .go con awk vuelca el archivo sin contexto; para entender un símbolo usa codegraph_explore o get_symbol/search_code de gomemory, que devuelven su código con llamadores y radio de impacto stderr: exitCode:0}
      FAIL
      FAIL	mem/adapters/primary/cli	0.254s
      FAIL
- 2026-12-07 07:58 -05:00 · tarea 4 · verde · caducada · `go test ./adapters/primary/cli -run "^TestInstinctHookBlockDoesNotTeach$"` (salida 0)
      ok  	mem/adapters/primary/cli	0.263s
- 2026-12-07 08:01 -05:00 · tarea 3 · rojo observado · caducada · `go test ./adapters/primary/cli -run "^TestInstinctHookWarningDoesNotTeach$"` (salida 1)
      --- FAIL: TestInstinctHookWarningDoesNotTeach (0.00s)
          hook_expand_instincts_test.go:57: expected the one allowed observation, got 5, <nil>
      FAIL
      FAIL	mem/adapters/primary/cli	0.355s
      FAIL
- 2026-12-07 08:03 -05:00 · tarea 3 · verde · caducada · `go test ./adapters/primary/cli -run "^TestInstinctHookWarningDoesNotTeach$"` (salida 0)
      ok  	mem/adapters/primary/cli	0.339s
- 2026-12-07 08:04 -05:00 · tarea 3 · verde · caducada · `go test ./adapters/primary/cli -run "^TestInstinctHookWarningDoesNotTeach$"` (salida 0)
      ok  	mem/adapters/primary/cli	0.249s
- 2026-12-07 08:10 -05:00 · tarea 5 · rojo observado · caducada · `go test ./infrastructure -run "^TestInstinctGitOriginRequiresValidMetadata$"` (salida 1)
      # mem/infrastructure
      found packages main (container.go) and infrastructure (instinct_origin_test.go) in /Users/josegomezj/home/rcw/gomemory/infrastructure
      FAIL	mem/infrastructure [setup failed]
      FAIL
- 2026-12-07 08:10 -05:00 · tarea 5 · rojo observado · caducada · `go test ./infrastructure -run "^TestInstinctGitOriginRequiresValidMetadata$"` (salida 1)
      --- FAIL: TestInstinctGitOriginRequiresValidMetadata (0.06s)
          instinct_origin_test.go:89: unexpected global proposals: [{Slug:cmd:go-test Kind:cmd Description:go test Observations:0 Corrections:0 Confidence:0.5 Scope:global Status:proposed Projects:[002-55faedcd736567ea 003-3493749b42822609] LastSeen:2026-12-07T13:11:00.5499Z}]
      FAIL
      FAIL	mem/infrastructure	0.405s
      FAIL
- 2026-12-07 08:11 -05:00 · tarea 5 · verde · caducada · `go test ./infrastructure -run "^TestInstinctGitOriginRequiresValidMetadata$"` (salida 0)
      ok  	mem/infrastructure	0.321s
- 2026-12-07 08:12 -05:00 · tarea 6 · rojo observado · caducada · `go test ./infrastructure -run "^TestInstinctTemporaryRootsRemainLocal$"` (salida 1)
      --- FAIL: TestInstinctTemporaryRootsRemainLocal (0.07s)
          instinct_origin_test.go:128: unexpected global proposals: [{Slug:cmd:go-test Kind:cmd Description:go test Observations:0 Corrections:0 Confidence:0.5 Scope:global Status:proposed Projects:[hcd084-origin-134646925-a2765627e51d5503 hcd084-origin-422847876-c5851f9dd617b0f0] LastSeen:2026-12-07T13:12:17.918711Z}]
      FAIL
      FAIL	mem/infrastructure	0.295s
      FAIL
- 2026-12-07 08:13 -05:00 · tarea 6 · verde · caducada · `go test ./infrastructure -run "^TestInstinctTemporaryRootsRemainLocal$"` (salida 0)
      ok  	mem/infrastructure	0.386s
- 2026-12-07 08:13 -05:00 · tarea 7 · rojo observado · caducada · `go test ./infrastructure -run "^TestInstinctWorktreesShareGlobalOrigin$"` (salida 1)
      --- FAIL: TestInstinctWorktreesShareGlobalOrigin (0.10s)
          instinct_origin_test.go:143: unexpected global proposals: [{Slug:cmd:go-test Kind:cmd Description:go test Observations:0 Corrections:0 Confidence:0.5 Scope:global Status:proposed Projects:[hcd084-origin-215160568-f01a3bcc10fd917d hcd084-origin-3649468527-f8eeafa29171115a] LastSeen:2026-12-07T13:13:36.679781Z}]
      FAIL
      FAIL	mem/infrastructure	0.314s
      FAIL
- 2026-12-07 08:13 -05:00 · tarea 7 · verde · caducada · `go test ./infrastructure -run "^TestInstinctWorktreesShareGlobalOrigin$"` (salida 0)
      ok  	mem/infrastructure	0.337s
- 2026-12-07 08:26 -05:00 · tarea 8 · rojo observado · caducada · `go test ./adapters/secondary/persistence -run "^TestInstinctVerifiedConfidenceExcludesHistory$"` (salida 1)
      --- FAIL: TestInstinctVerifiedConfidenceExcludesHistory (0.02s)
          instincts_evidence_test.go:77: historical row changed: "go test" 0.90 <nil>
      FAIL
      FAIL	mem/adapters/secondary/persistence	0.293s
      FAIL
- 2026-12-07 08:28 -05:00 · tarea 8 · verde · caducada · `go test ./adapters/secondary/persistence -run "^TestInstinctVerifiedConfidenceExcludesHistory$"` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.291s
- 2026-12-07 08:29 -05:00 · tarea 9 · rojo observado · caducada · `go test ./adapters/secondary/persistence -run "^TestInstinctGlobalRequalificationThresholds$"` (salida 1)
      --- FAIL: TestInstinctGlobalRequalificationThresholds (0.05s)
          instincts_evidence_test.go:141: listing: got [{Slug:cmd:go-test Kind:cmd Description:go test /tmp/historical-fixture Observations:0 Corrections:0 Confidence:0.9 Scope:global Status:proposed Projects:[git:first git:second] LastSeen:2026-10-20T23:00:00Z}] (<nil>), want global command=false
      FAIL
      FAIL	mem/adapters/secondary/persistence	0.256s
      FAIL
- 2026-12-07 08:30 -05:00 · tarea 9 · verde · caducada · `go test ./adapters/secondary/persistence -run "^TestInstinctGlobalRequalificationThresholds$"` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.249s
- 2026-12-07 08:30 -05:00 · tarea 10 · falló · caducada · `go vet ./... && go test -race ./...` (salida 1)
        ○ opencode.json: sin permisos de gomemory
        ○ envoltorios nativos: no encontrados
      Resumen:
        ✓ Integración de gomemory en /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestCmdUninstallAcceptsYesFlagInAnyPosition3570151653/003
        ✓ /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestCmdUninstallAcceptsYesFlagInAnyPosition3570151653/003/mem (copia v2.66.0)
      ⚠ 1 memoria(s) borrada(s), pero el texto sigue en disco: limpieza pendiente
      ✓ Memoria 1 eliminada
      ⚠ 1 memoria(s) borrada(s), pero el texto sigue en disco: limpieza pendiente
      ✓ 1 memoria(s) eliminada(s) de el proyecto "001-108359dacaaa5f64".
      ⚠ 1 memoria(s) borrada(s), pero el texto sigue en disco: limpieza pendiente
      ✓ 1 memoria(s) eliminada(s) por garbage collection de el proyecto "001-108359dacaaa5f64".
      ⚠ 1 memoria(s) borrada(s), pero el texto sigue en disco: limpieza pendiente
      --- FAIL: TestOpenCodeV2_FabricaV1IdenticaALaReferencia (0.00s)
          opencode_v2_shape_test.go:159: la fábrica v1 cambió respecto de la referencia: OpenCode 1.x dejaría de comportarse igual (FR-002)
      FAIL
      FAIL	mem/tests/contract	126.410s
      ok  	mem/tests/integration	187.874s
      ?   	mem/version	[no test files]
      FAIL
- 2026-12-07 08:36 -05:00 · tarea 10 · falló · caducada · `go vet ./... && go test -race ./...` (salida 1)
        ○ .claude/settings.json: no encontrado
        ○ .claude/settings.json: sin permisos de gomemory
        ○ opencode.json: sin permisos de gomemory
        ○ envoltorios nativos: no encontrados
      Resumen:
        ✓ Integración de gomemory en /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestCmdUninstallAcceptsYesFlagInAnyPosition3458419057/003
        ✓ /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestCmdUninstallAcceptsYesFlagInAnyPosition3458419057/003/mem (copia v2.66.0)
      ⚠ 1 memoria(s) borrada(s), pero el texto sigue en disco: limpieza pendiente
      ✓ Memoria 1 eliminada
      ⚠ 1 memoria(s) borrada(s), pero el texto sigue en disco: limpieza pendiente
      ✓ 1 memoria(s) eliminada(s) de el proyecto "001-7a13c219bc61710b".
      ⚠ 1 memoria(s) borrada(s), pero el texto sigue en disco: limpieza pendiente
      ✓ 1 memoria(s) eliminada(s) por garbage collection de el proyecto "001-7a13c219bc61710b".
      ⚠ 1 memoria(s) borrada(s), pero el texto sigue en disco: limpieza pendiente
      FAIL
      FAIL	mem/tests/contract	108.127s
      ok  	mem/tests/integration	(cached)
      ?   	mem/version	[no test files]
      FAIL
- 2026-12-07 08:41 -05:00 · tarea 10 · verde · vigente · `go vet ./... && go test -race ./...` (salida 0)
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
      ok  	mem/infrastructure	(cached)
      ok  	mem/tests/contract	114.363s
      ok  	mem/tests/integration	(cached)
      ?   	mem/version	[no test files]
- 2026-12-07 08:43 -05:00 · tarea 1 · verde · vigente · `go test ./domain -run "^TestInstinctCanonicalCommandKey$"` (salida 0)
      ok  	mem/domain	0.160s
- 2026-12-07 08:43 -05:00 · tarea 2 · verde · vigente · `go test ./adapters/secondary/persistence -run "^TestInstinctNewCommandsStoreOnlyCanonicalPattern$"` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.249s
- 2026-12-07 08:43 -05:00 · tarea 3 · verde · vigente · `go test ./adapters/primary/cli -run "^TestInstinctHookWarningDoesNotTeach$"` (salida 0)
      ok  	mem/adapters/primary/cli	0.262s
- 2026-12-07 08:43 -05:00 · tarea 4 · verde · vigente · `go test ./adapters/primary/cli -run "^TestInstinctHookBlockDoesNotTeach$"` (salida 0)
      ok  	mem/adapters/primary/cli	0.427s
- 2026-12-07 08:43 -05:00 · tarea 5 · verde · vigente · `go test ./infrastructure -run "^TestInstinctGitOriginRequiresValidMetadata$"` (salida 0)
      ok  	mem/infrastructure	0.367s
- 2026-12-07 08:43 -05:00 · tarea 6 · verde · vigente · `go test ./infrastructure -run "^TestInstinctTemporaryRootsRemainLocal$"` (salida 0)
      ok  	mem/infrastructure	0.238s
- 2026-12-07 08:43 -05:00 · tarea 7 · verde · vigente · `go test ./infrastructure -run "^TestInstinctWorktreesShareGlobalOrigin$"` (salida 0)
      ok  	mem/infrastructure	0.272s
- 2026-12-07 08:43 -05:00 · tarea 8 · verde · vigente · `go test ./adapters/secondary/persistence -run "^TestInstinctVerifiedConfidenceExcludesHistory$"` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.158s
- 2026-12-07 08:43 -05:00 · tarea 9 · verde · vigente · `go test ./adapters/secondary/persistence -run "^TestInstinctGlobalRequalificationThresholds$"` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.185s

## Siguiente
Cerrada con aprobación sobre la revisión 3e3e83dc0b6f.
