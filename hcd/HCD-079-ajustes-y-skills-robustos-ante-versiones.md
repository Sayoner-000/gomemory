# Ajustes y skills robustos ante versiones mezcladas

ID: HCD-079
Tipo: fix
Carril: full
Motivo: Ceremonia completa: decisiones interdependientes (conservación de claves, formato y ubicación del manifiesto, contrato mem ↔ pi-gomemory) y riesgo sobre datos de configuración

## Intención
Que `settings.json` no pierda ajustes cuando lo reescribe un binario de otra versión ni quede a medias tras una escritura fallida, y que cada skill que instala `mem` lleve una marca de procedencia (versión de `mem` y hash) con la que pi-gomemory pueda distinguir una copia íntegra de `mem` de una vieja, editada o ajena. La protección de los ajustes rige desde la versión de `mem` que incluya este cambio: los binarios ya publicados (≤ 2.64.0) siguen reescribiendo el archivo completo.

## Reproducción
Hallazgos de la validación de HCD-078 con la skill `data-intensive-design` (memoria 2370) y de las revisiones splash de esta unidad, reproducidos con mem 2.64.0 en un proyecto temporal con `GOMEMORY_DATA_HOME` aislado:

1. **Claves desconocidas y valores normalizados (Alta).** `.memory/settings.json` = `{"language":"es","clave_de_version_futura":{"x":1}}` → `mem settings --compression-level max` → la clave desaparece. Causa: `persistence.WriteSettings` (`adapters/secondary/persistence/settings.go`) serializa el struct `Settings` completo, y `ReadSettings` descarta lo que no conoce y normaliza valores conocidos que no acepta (`applyLanguageDefaults`, `applyCodeGraphProvidersDefault`, `applyExpandDefaults`), que también se reescriben normalizados. Reproducción automatizada en la tarea 1.
2. **Archivo ilegible sobrescrito con valores de fábrica (Alta).** Si `json.Unmarshal` falla —JSON truncado o un campo con un tipo que este binario no entiende— `ReadSettings` devuelve `DefaultSettings()` sin avisar y la siguiente escritura persiste los valores de fábrica sobre todo el archivo.
3. **Escritura no atómica (Media).** `WriteSettings` usa `os.WriteFile` (trunca y escribe): un fallo a mitad deja un JSON truncado, y entonces todo `mem` falla con «Error al inicializar: invalid socratica setting…» (lectura estricta de `ReadSocraticaSettings`) hasta repararlo a mano.
4. **Procedencia de skills (Media).** `InstallAgentSkill` y `writeGlobalWrapper` no dejan ninguna marca junto a la `SKILL.md` que escriben, así que ningún lector puede distinguir una copia íntegra de `mem` de una editada, ajena o de otra versión. El efecto visible está en pi-gomemory (`memSkillContent` toma la primera copia que encuentra y `skillDriftItem` informa OK); su corrección es de la unidad gemela.

## Alcance
Incluido: (1) `adapters/secondary/persistence/settings.go` (`WriteSettings`, `ReadSettings`): al escribir sobre un archivo existente, comparar lo recibido con la lectura normalizada del archivo y escribir solo las claves que difieren, conservando el resto de valores del archivo, incluidas las claves desconocidas (Q5, Q6); purgar una lista explícita de claves retiradas (Q7); rechazar la escritura si el archivo actual no se puede leer completo (Q4); escribir de forma atómica; `WriteSettings` es el único escritor de `settings.json` (la CLI, la TUI y socratica llegan por `SettingsRepository.Write`). (2) `adapters/primary/setup/agent_skills_setup.go` (`InstallAgentSkill`) y `adapters/primary/setup/atomic_plan_global.go` (`writeGlobalWrapper`): marca `.gomemory-skill.json` junto a cada `SKILL.md` que escriben en el HOME, desde cualquier comando (`mem setup-mcp`, `mem install`, `mem update`), con reparación de la marca, y la función `SkillMarkIntact` como verificador de referencia del contrato. (3) Tests nuevos de cada criterio, la ampliación de `tests/contract/lifecycle_uninstall_test.go` y la actualización de los tests existentes que cuentan archivos instalados (`adapters/primary/setup/socratica_install_test.go`, `adapters/primary/setup/hcd_skills_test.go`); CHANGELOG.
Excluido: (1) cambiar el significado o los valores por defecto de ningún ajuste; (2) escrituras concurrentes de `settings.json` (dos escritores a la vez pueden perder una de las dos actualizaciones) y la limpieza de un temporal huérfano tras `kill -9` o un corte de luz; (3) el caso límite aceptado de Q6: si el archivo tiene un valor que este binario normaliza (p. ej. `"language":"xx"`) y el comando pide exactamente el valor normalizado (`es`), no se detecta como cambio y se conserva `xx`; (4) marcas para lo que no es una `SKILL.md` —envoltorios de comandos (incluido `commands/atomic-decomposition.md` de OpenCode), agente splash y hooks— y las skills de ámbito de proyecto (`<proyecto>/.claude/skills`); (5) carpetas de skill que son a su vez un enlace simbólico: no reciben marca y cuentan como no íntegras; (6) `removeLegacySkill`, que actúa sobre `~/.opencode/skills`, donde nunca se escribe marca; (7) que `mem uninstall` no retire las skills `hcd*` (no están en `globalSkillNames`): fallo previo, registrado como hallazgo aparte; (8) revertir HCD-073: la copia de `mem` sigue siendo la vigente cuando es íntegra; (9) el lector en pi-gomemory, incluido registrar de qué versión de gomemory salen sus skills embebidas (Q3: unidad gemela en pi-gomemory, Vía rápida, en la pestaña COD); (10) corregir el comentario de `version/version.go` sobre el prefijo «v»; (11) commit y release.

## ¿Qué pasa si no lo hacemos?
Cada vez que conviven dos versiones de `mem` (copia local de proyecto, actualización a medias, CI) se pierden ajustes en silencio o se sustituyen por los de fábrica; una escritura fallida deja el proyecto inutilizable hasta editar el JSON a mano; y Pi puede ejecutar una skill vieja o ajena mientras `doctor` dice que está al día, el desfase que HCD-073 quería evitar.

## Alternativa más barata
Para las skills: que el `doctor` de pi compare la copia de `mem` con la embebida (ya existe `EmbeddedSkillDrift`) y avise «difieren», sin marca. Es más barata pero no dice quién es más nuevo ni distingue una copia editada o ajena de una de `mem`; descartada en Q1. Para los ajustes, un parche explícito en el puerto sería más preciso pero más caro (Q6); documentar «no mezcles versiones» no evita la pérdida.

## Historias
### US1. Los ajustes sobreviven a binarios de otra versión
Como persona que usa varias versiones de `mem`, quiero que un binario solo cambie los ajustes que le pidieron cambiar, para no perder configuración al mezclar versiones.
- C-01: Dado un `settings.json` con una clave desconocida, un ajuste conocido con un valor que este binario normaliza al leer y otros ajustes, cuando `WriteSettings` recibe la lectura normalizada con un solo ajuste cambiado, entonces el archivo resultante es igual al anterior como JSON (mismo conjunto de claves y valores; el orden y la sangría pueden cambiar) salvo en esa clave; si el nuevo valor es el cero de un campo `omitempty`, la clave desaparece; y una clave conocida que no estaba en el archivo y el comando fija se añade.
- C-02: Dado un `settings.json` con una clave de la lista de retiradas (`adr_sync_enabled`, `code_impact_annotation_disabled`), cuando `WriteSettings` guarda, entonces esa clave desaparece y el resto se conserva como en C-01 (sigue verde `TestHCD069_AjustesRetiradosSiguenCargando`).
- C-03: Dado un `settings.json` que no se puede leer completo (JSON truncado o un campo con un tipo inesperado), cuando `WriteSettings` intenta guardar, entonces devuelve un error que nombra el archivo y cómo repararlo, y el archivo queda byte a byte como estaba.
- C-04: Dado un proyecto sin `settings.json`, cuando `WriteSettings` guarda, entonces escribe el struct completo como hasta ahora, incluidos los valores por defecto (p. ej. `auto_approve_tools`).

### US2. Una escritura de ajustes nunca deja el archivo a medias
Como persona con hooks que leen los ajustes, quiero que la escritura sea atómica, para que un fallo al escribir no deje `mem` inutilizable.
- C-05: Dado que la escritura del contenido en el temporal falla con un error devuelto (punto de inyección de paquete reemplazable en el test), cuando se vuelve a leer `settings.json`, entonces es el anterior completo, no queda ningún temporal en el directorio y el modo sigue siendo 0600; una escritura correcta deja el modo en 0600; y si `settings.json` es un enlace simbólico, se escribe en su destino y el enlace se conserva.

### US3. Cada skill que instala mem lleva su procedencia
Como pi-gomemory (o cualquier lector), quiero saber si una `SKILL.md` de un agente la escribió `mem`, de qué versión y si sigue intacta, para no tomar por vigente una copia vieja, editada o ajena.
- C-06: Dado un agente con su directorio de configuración, cuando `InstallAgentSkill` instala una skill (sea cual sea el comando que la llama), entonces en la carpeta de la skill queda `.gomemory-skill.json` con el contenido que fija el contrato.
- C-07: Dado una carpeta de skill, cuando se evalúa con `SkillMarkIntact`, entonces es íntegra solo si se cumplen todas las reglas de «Copia íntegra» del contrato; con cada regla incumplida por separado (sin marca, marca ilegible o de más de 4 KiB, `schema` ausente, no numérico o distinto de 1, `skill` distinto del nombre de la carpeta, `sha256` mal formado o distinto del de `SKILL.md`), no es íntegra.
- C-08: Dado una instalación previa, cuando `InstallAgentSkill` o `writeGlobalWrapper` reinstalan sin cambios, entonces no se escribe nada ni se informa ninguna ruta; si `SKILL.md` ya es la correcta pero la marca falta, está obsoleta (otra versión de `mem`) o no coincide, entonces se reescribe solo la marca y no se informa como skill escrita.
- C-09: Dado Claude con `~/.claude`, cuando `writeGlobalWrapper` escribe `skills/atomic-decomposition/SKILL.md` (también si esa `SKILL.md` es un enlace a otro archivo), entonces queda su marca en `~/.claude/skills/atomic-decomposition/`.
- C-10: Dado skills instaladas con marca en los agentes, cuando se ejecuta `mem uninstall` de sistema, entonces no queda ningún archivo `.gomemory-skill.json` en las carpetas de las skills de `globalSkillNames` (la prueba busca por nombre de archivo).
- C-11: Dado la marca instalada, cuando Claude Code, Codex, OpenCode y agy listan sus skills, entonces la skill sigue apareciendo y cargándose igual que sin marca (observación manual en cada agente).

## Contrato de la marca (para la unidad gemela de pi-gomemory)
- **Ubicación:** `<directorio de skills del agente>/<nombre>/.gomemory-skill.json`, en la misma carpeta que la entrada `SKILL.md`, sin resolver enlaces de la carpeta. Destinos del HOME: `~/.claude/skills`, `~/.config/opencode/skills`, `~/.codex/skills`, `~/.gemini/config/skills`. Si `SKILL.md` es un enlace a un archivo, la marca sigue en esa carpeta y el hash se calcula sobre el contenido leído a través del enlace. Si la carpeta `<nombre>` es un enlace, no hay marca (no íntegra). El nombre no se confunde con `.gomemory/rules`.
- **Contenido:** un objeto JSON en una línea más salto de línea: `{"schema":1,"skill":"<nombre>","mem_version":"<version.Version>","sha256":"<64 hex en minúsculas del SKILL.md>"}`. Tamaño máximo que lee el lector: 4 KiB. Los lectores ignoran los campos que no conocen.
- **Tipos:** `schema` es un número JSON con valor entero exacto 1 (`"1"` en cadena no vale); `skill`, `sha256` y `mem_version` son cadenas. Un cambio de significado de cualquier campo exige subir `schema`; un lector trata como no íntegra cualquier `schema` que no conozca.
- **Copia íntegra de `mem`:** la marca existe, no supera 4 KiB y es un objeto JSON válido; `schema` es 1; `skill` es igual al nombre de la carpeta; `sha256` son 64 caracteres hexadecimales en minúsculas e igual al sha256 del contenido actual de `SKILL.md`. `SkillMarkIntact` (gomemory) es la implementación de referencia.
- **`mem_version`:** `version.Version` del binario que escribió la copia, sin prefijo «v»; el lector tolera un prefijo «v». Ausente, vacía o de otro tipo: la copia sigue siendo íntegra si el hash coincide, pero no se compara su versión. Una compilación desde fuentes declara la versión de su árbol (riesgo aceptado).
- **Comparación de versiones (lector):** `MAJOR.MINOR.PATCH` numéricos, comparados en ese orden; si alguna de las dos versiones no tiene esa forma exacta (sufijos de versión previa o de compilación, texto), no se comparan y no hay aviso de versión.
- **Versión del `mem` instalado (lector):** la salida de `mem version` es `gomemory X.Y.Z`; el lector toma el último campo. Si el comando falla o no está, no hay aviso de versión.
- **Precedencia (lector, Q2, mantiene HCD-073):** entre los destinos, gana la copia íntegra de `mem` con la `mem_version` más alta; con empate o versiones no comparables, el orden actual de `memSkillSources`. Si la ganadora es anterior a la versión de gomemory de la que salen las skills embebidas del lector, aviso con `mem update`; si es anterior a la del `mem` instalado, aviso con `mem setup-mcp --scope global`. Sin copia íntegra, gana la embebida y se informa. Registrar la versión de las embebidas es del lector.
- **Escritura (gomemory):** primero `SKILL.md` y después la marca, ambos atómicos; una interrupción entre los dos deja la copia no íntegra hasta la siguiente instalación, que reescribe solo la marca (C-08).

## Aclaraciones
- [x] Q1. ¿Dónde vive la procedencia? Opciones: a) una marca por copia junto a cada `SKILL.md`; b) un manifiesto único en el almacén de `mem`; c) solo el aviso de `doctor` sin marca (alternativa más barata). → a
- [x] Q2. Cuando la copia de `mem` es íntegra pero de un `mem` anterior al que generó las skills embebidas de pi-gomemory, ¿quién gana? Opciones: a) la copia íntegra de `mem` (mantiene HCD-073) y `doctor` avisa con el comando exacto; b) la más nueva; c) siempre la embebida. → a
- [x] Q3. ¿Dónde va el lado de pi-gomemory (lector de la marca y doctor)? Opciones: a) unidad gemela en pi-gomemory, Vía rápida, que cita este contrato; b) solo gomemory por ahora; c) todo en esta unidad. → a) con herdr pasale a la pestaña COD , la ifnormación para que s trabaje ese contrato . y por aqupi lo de gomemory
- [x] Q4. B3 (splash): si el settings.json actual no se puede leer completo (JSON roto o un campo con un tipo que este binario no entiende), ¿qué hace mem al escribir? a) rechazar la escritura con error claro sin tocar el archivo; b) respaldar y reescribir; c) sobrescribir como hoy → a
- [x] Q5. M1 (splash): valores de ajustes conocidos que este binario normaliza al leer (idioma, proveedores, umbral): a) solo se escriben las claves que el comando cambió y el resto conserva su valor original del archivo, incluidas las desconocidas; b) solo se conservan las claves desconocidas y la pérdida de valores conocidos queda fuera de alcance → a
- [x] Q6. B1 (splash 2): ¿cómo sabe WriteSettings qué claves cambió el comando? a) comparar con la lectura normalizada del archivo, solo en settings.go, aceptando el caso límite documentado (valor no reconocido igual al normalizado se conserva); b) parche explícito en el puerto SettingsRepository y sus llamadores → a
- [x] Q7. B2 (splash 2): claves retiradas (adr_sync_enabled, code_impact_annotation_disabled) frente a conservar desconocidas: a) lista de claves retiradas que sí se purgan al escribir, el resto de desconocidas se conserva; b) conservar también las retiradas y cambiar TestHCD069 y CHANGELOG → a

## Slices
### VS-01. Ajustes que no se pierden ni quedan a medias
Tareas: 1, 2, 3, 4, 5
Criterios: C-01, C-02, C-03, C-04, C-05

### VS-02. Marca de procedencia en cada skill instalada
Tareas: 6, 7, 8, 9, 10, 11, 12
Criterios: C-06, C-07, C-08, C-09, C-10, C-11

### VS-03. Regresión y documentación
Tareas: 13
Criterios: C-01, C-02, C-03, C-04, C-05, C-06, C-07, C-08, C-09, C-10

## Checklist
- [x] 1. La reproducción ya no falla: `WriteSettings` solo escribe las claves cambiadas (`settings.go`) → `go test ./adapters/secondary/persistence -run '^TestWriteSettings_ConservaLoQueNoCambia$'`
- [x] 2. Purgar la lista de claves retiradas en `settings.go` (sin rojo: protege una garantía que ya cumple el código actual) → `go test ./adapters/secondary/persistence -run '^TestHCD069_AjustesRetiradosSiguenCargando$'`
- [x] 3. `WriteSettings` rechaza escribir sobre un archivo ilegible (`settings.go`) → `go test ./adapters/secondary/persistence -run '^TestWriteSettings_RechazaArchivoIlegible$'`
- [x] 4. Primera escritura sin archivo previo en `settings.go` (sin rojo: protege el comportamiento actual) → `go test ./adapters/secondary/persistence -run '^TestWriteSettings_SinArchivoPrevio$'`
- [x] 5. `WriteSettings` escribe de forma atómica en `settings.go` → `go test ./adapters/secondary/persistence -run '^TestWriteSettings_Atomica$'`
- [x] 6. `InstallAgentSkill` escribe la marca en `agent_skills_setup.go` → `go test ./adapters/primary/setup -run '^TestSkillMark_SeEscribeConLaSkill$'`
- [x] 7. Añadir `SkillMarkIntact` en `agent_skills_setup.go` → `go test ./adapters/primary/setup -run '^TestSkillMarkIntact$'`
- [x] 8. Idempotencia y reparación de la marca en `agent_skills_setup.go` → `go test ./adapters/primary/setup -run '^TestSkillMark_Idempotencia$'`
- [x] 9. `writeGlobalWrapper` escribe y repara la marca en `atomic_plan_global.go` → `go test ./adapters/primary/setup -run '^TestSkillMark_AtomicPlanClaude$'`
- [x] 10. Actualizar los tests que cuentan archivos instalados (`socratica_install_test.go`, `hcd_skills_test.go`; sin rojo: ajuste de pruebas existentes) → `go test ./adapters/primary/setup`
- [x] 11. Ampliar `tests/contract/lifecycle_uninstall_test.go` para buscar `.gomemory-skill.json` por nombre (sin rojo: `RemoveAll` ya retira la carpeta entera) → `go test ./tests/contract -run '^TestUninstall_SistemaSinRastros$'`
- [x] 12. Observar en Claude Code, Codex, OpenCode y agy que las skills con marca siguen cargando (`~/.claude/skills`, `~/.codex/skills`, `~/.config/opencode/skills`, `~/.gemini/config/skills`) → observación manual, sin rojo
- [x] 13. CHANGELOG y regresión completa (`CHANGELOG.md`; sin rojo: es la suite) → `go build ./... && go vet ./... && go test -race ./...`

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-05 07:51 -05:00 · tarea 1 · rojo observado · caducada · `go test ./adapters/secondary/persistence -run '^TestWriteSettings_ConservaLoQueNoCambia$'` (salida 1)
      --- FAIL: TestWriteSettings_ConservaLoQueNoCambia (0.00s)
          settings_write_test.go:51: settings.json tras cambiar un ajuste:
               got map[auto_approve:false auto_approve_tools:<nil> budget:30000 code_graph_providers:[codegraph] compact_threshold:48000 context_compression_level:max context_default_budget:4000 context_max_items:20 context_min_relevance:0.65 dedup_window_days:7 expand_compact_threshold:50 language:en review_auto_fix_severities:[CRITICAL HIGH] review_max_fix_rounds:2]
              want map[budget:30000 clave_de_version_futura:map[x:1] code_graph_providers:[proveedor-futuro codegraph] context_compression_level:max expand_compact_threshold:5 language:en]
      FAIL
      FAIL	mem/adapters/secondary/persistence	0.828s
      FAIL
- 2026-12-05 07:52 -05:00 · tarea 1 · verde · caducada · `go test ./adapters/secondary/persistence -run '^TestWriteSettings_ConservaLoQueNoCambia$'` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.256s
- 2026-12-05 07:52 -05:00 · tarea 2 · rojo observado · caducada · `go test ./adapters/secondary/persistence -run '^TestHCD069_AjustesRetiradosSiguenCargando$'` (salida 1)
      --- FAIL: TestHCD069_AjustesRetiradosSiguenCargando (0.00s)
          settings_test.go:145: el ajuste retirado "adr_sync_enabled" no debe reescribirse:
              {
                "adr_sync_enabled": true,
                "code_impact_annotation_disabled": true,
                "language": "en"
              }
          settings_test.go:145: el ajuste retirado "code_impact_annotation_disabled" no debe reescribirse:
              {
                "adr_sync_enabled": true,
                "code_impact_annotation_disabled": true,
                "language": "en"
              }
      FAIL
      FAIL	mem/adapters/secondary/persistence	0.247s
      FAIL
- 2026-12-05 07:53 -05:00 · tarea 2 · verde · caducada · `go test ./adapters/secondary/persistence -run '^TestHCD069_AjustesRetiradosSiguenCargando$'` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.272s
- 2026-12-05 07:53 -05:00 · tarea 3 · rojo observado · caducada · `go test ./adapters/secondary/persistence -run '^TestWriteSettings_RechazaArchivoIlegible$'` (salida 1)
      --- FAIL: TestWriteSettings_RechazaArchivoIlegible (0.00s)
          --- FAIL: TestWriteSettings_RechazaArchivoIlegible/truncado (0.00s)
              settings_write_test.go:84: se esperaba un error que nombre /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestWriteSettings_RechazaArchivoIlegibletruncado3877177590/001/.memory/settings.json, hubo: <nil>
          --- FAIL: TestWriteSettings_RechazaArchivoIlegible/tipo_inesperado (0.00s)
              settings_write_test.go:84: se esperaba un error que nombre /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestWriteSettings_RechazaArchivoIlegibletipo_inesperado1166004389/001/.memory/settings.json, hubo: <nil>
      FAIL
      FAIL	mem/adapters/secondary/persistence	0.270s
      FAIL
- 2026-12-05 07:53 -05:00 · tarea 3 · verde · caducada · `go test ./adapters/secondary/persistence -run '^TestWriteSettings_RechazaArchivoIlegible$'` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.269s
- 2026-12-05 07:53 -05:00 · tarea 4 · falló · caducada · `go test ./adapters/secondary/persistence -run '^TestWriteSettings_SinArchivoPrevio$'` (salida 1)
      # mem/adapters/secondary/persistence [mem/adapters/secondary/persistence.test]
      adapters/secondary/persistence/settings_write_test.go:102:14: undefined: escribirContenidoAjustes
      adapters/secondary/persistence/settings_write_test.go:103:2: undefined: escribirContenidoAjustes
      adapters/secondary/persistence/settings_write_test.go:110:2: undefined: escribirContenidoAjustes
      FAIL	mem/adapters/secondary/persistence [build failed]
      FAIL
- 2026-12-05 07:53 -05:00 · tarea 5 · rojo observado · caducada · `go test ./adapters/secondary/persistence -run '^TestWriteSettings_Atomica$'` (salida 1)
      # mem/adapters/secondary/persistence [mem/adapters/secondary/persistence.test]
      adapters/secondary/persistence/settings_write_test.go:102:14: undefined: escribirContenidoAjustes
      adapters/secondary/persistence/settings_write_test.go:103:2: undefined: escribirContenidoAjustes
      adapters/secondary/persistence/settings_write_test.go:110:2: undefined: escribirContenidoAjustes
      FAIL	mem/adapters/secondary/persistence [build failed]
      FAIL
- 2026-12-05 07:53 -05:00 · tarea 5 · verde · caducada · `go test ./adapters/secondary/persistence -run '^TestWriteSettings_Atomica$'` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.332s
- 2026-12-05 07:54 -05:00 · tarea 4 · verde · caducada · `go test ./adapters/secondary/persistence -run '^TestWriteSettings_SinArchivoPrevio$'` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.242s
- 2026-12-05 07:55 -05:00 · tarea 6 · rojo observado · caducada · `go test ./adapters/primary/setup -run '^TestSkillMark_SeEscribeConLaSkill$'` (salida 1)
      --- FAIL: TestSkillMark_SeEscribeConLaSkill (0.00s)
          skill_mark_test.go:45: .claude: falta la marca: open /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestSkillMark_SeEscribeConLaSkill473083862/001/.claude/skills/prueba-marca/.gomemory-skill.json: no such file or directory
      FAIL
      FAIL	mem/adapters/primary/setup	0.260s
      FAIL
- 2026-12-05 07:55 -05:00 · tarea 6 · verde · caducada · `go test ./adapters/primary/setup -run '^TestSkillMark_SeEscribeConLaSkill$'` (salida 0)
      ok  	mem/adapters/primary/setup	0.262s
- 2026-12-05 07:55 -05:00 · tarea 7 · rojo observado · caducada · `go test ./adapters/primary/setup -run '^TestSkillMarkIntact$'` (salida 1)
      # mem/adapters/primary/setup [mem/adapters/primary/setup.test]
      adapters/primary/setup/skill_mark_test.go:79:14: undefined: SkillMarkIntact
      adapters/primary/setup/skill_mark_test.go:95:7: undefined: SkillMarkIntact
      adapters/primary/setup/skill_mark_test.go:103:6: undefined: SkillMarkIntact
      FAIL	mem/adapters/primary/setup [build failed]
      FAIL
- 2026-12-05 07:55 -05:00 · tarea 7 · verde · caducada · `go test ./adapters/primary/setup -run '^TestSkillMarkIntact$'` (salida 0)
      ok  	mem/adapters/primary/setup	0.281s
- 2026-12-05 07:56 -05:00 · tarea 8 · rojo observado · caducada · `go test ./adapters/primary/setup -run '^TestSkillMark_Idempotencia$'` (salida 1)
      --- FAIL: TestSkillMark_Idempotencia (0.00s)
          skill_mark_test.go:135: ausente: marca no reparada: ""
      FAIL
      FAIL	mem/adapters/primary/setup	0.274s
      FAIL
- 2026-12-05 07:56 -05:00 · tarea 8 · verde · caducada · `go test ./adapters/primary/setup -run '^TestSkillMark_Idempotencia$'` (salida 0)
      ok  	mem/adapters/primary/setup	0.274s
- 2026-12-05 07:56 -05:00 · tarea 9 · rojo observado · caducada · `go test ./adapters/primary/setup -run '^TestSkillMark_AtomicPlanClaude$'` (salida 1)
      --- FAIL: TestSkillMark_AtomicPlanClaude (0.00s)
          skill_mark_test.go:154: atomic-decomposition de Claude debe quedar con marca íntegra
      FAIL
      FAIL	mem/adapters/primary/setup	0.283s
      FAIL
- 2026-12-05 07:56 -05:00 · tarea 9 · verde · caducada · `go test ./adapters/primary/setup -run '^TestSkillMark_AtomicPlanClaude$'` (salida 0)
      ok  	mem/adapters/primary/setup	0.265s
- 2026-12-05 07:57 -05:00 · tarea 10 · verde · caducada · `go test ./adapters/primary/setup` (salida 0)
      ok  	mem/adapters/primary/setup	2.928s
- 2026-12-05 07:58 -05:00 · tarea 11 · verde · caducada · `go test ./tests/contract -run '^TestUninstall_SistemaSinRastros$'` (salida 0)
      ok  	mem/tests/contract	2.220s
- 2026-12-05 07:58 -05:00 · tarea 13 · verde · caducada · `go build ./... && go vet ./... && go test -race ./...` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	(cached)
      ok  	mem/adapters/secondary/hostbind	(cached)
      ok  	mem/adapters/secondary/i18n	(cached)
      ok  	mem/adapters/secondary/launcher	(cached)
      ok  	mem/adapters/secondary/persistence	143.209s
      ok  	mem/adapters/secondary/release	(cached)
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	1.389s
      ok  	mem/adapters/secondary/speckit	(cached)
      ok  	mem/adapters/secondary/tokens	(cached)
      ok  	mem/adapters/secondary/usage	(cached)
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	118.466s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	(cached)
      ok  	mem/domain/i18n	(cached)
      ok  	mem/infrastructure	5.600s
      ok  	mem/tests/contract	122.271s
      ok  	mem/tests/integration	178.831s
      ?   	mem/version	[no test files]
- 2026-12-05 08:02 -05:00 · tarea 7 · verde · vigente · `go test ./adapters/primary/setup -run '^TestSkillMarkIntact$'` (salida 0)
      ok  	mem/adapters/primary/setup	0.276s
- 2026-12-05 08:03 -05:00 · tarea 12 · manual · vigente
      Binario de HCD-079 instalado con 'mem setup-mcp --scope global' en el HOME real: 84 marcas .gomemory-skill.json (data-intensive-design y hcd-implement con marca en ~/.claude, ~/.codex, ~/.config/opencode y ~/.gemini/config). Con las marcas presentes, 'claude -p', 'codex exec' y 'opencode run' listan data-intensive-design y hcd-implement. agy NO observable: 'agy -p' responde 403 PERMISSION_DENIED (cuenta deshabilitada por el servicio); C-11 queda sin comprobar en agy.
- 2026-12-05 08:03 -05:00 · tarea 1 · verde · vigente · `go test ./adapters/secondary/persistence -run '^TestWriteSettings_ConservaLoQueNoCambia$'` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.321s
- 2026-12-05 08:03 -05:00 · tarea 2 · verde · vigente · `go test ./adapters/secondary/persistence -run '^TestHCD069_AjustesRetiradosSiguenCargando$'` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.224s
- 2026-12-05 08:03 -05:00 · tarea 3 · verde · vigente · `go test ./adapters/secondary/persistence -run '^TestWriteSettings_RechazaArchivoIlegible$'` (salida 0)
      ok  	mem/adapters/secondary/persistence	0.210s
- 2026-12-05 08:03 -05:00 · tarea 4 · verde · vigente · `go test ./adapters/secondary/persistence -run '^TestWriteSettings_SinArchivoPrevio$'` (salida 0)
      ok  	mem/adapters/secondary/persistence	(cached)
- 2026-12-05 08:03 -05:00 · tarea 5 · verde · vigente · `go test ./adapters/secondary/persistence -run '^TestWriteSettings_Atomica$'` (salida 0)
      ok  	mem/adapters/secondary/persistence	(cached)
- 2026-12-05 08:03 -05:00 · tarea 6 · verde · vigente · `go test ./adapters/primary/setup -run '^TestSkillMark_SeEscribeConLaSkill$'` (salida 0)
      ok  	mem/adapters/primary/setup	0.213s
- 2026-12-05 08:03 -05:00 · tarea 8 · verde · vigente · `go test ./adapters/primary/setup -run '^TestSkillMark_Idempotencia$'` (salida 0)
      ok  	mem/adapters/primary/setup	0.213s
- 2026-12-05 08:03 -05:00 · tarea 9 · verde · vigente · `go test ./adapters/primary/setup -run '^TestSkillMark_AtomicPlanClaude$'` (salida 0)
      ok  	mem/adapters/primary/setup	0.211s
- 2026-12-05 08:03 -05:00 · tarea 10 · verde · vigente · `go test ./adapters/primary/setup` (salida 0)
      ok  	mem/adapters/primary/setup	5.015s
- 2026-12-05 08:03 -05:00 · tarea 11 · verde · vigente · `go test ./tests/contract -run '^TestUninstall_SistemaSinRastros$'` (salida 0)
      ok  	mem/tests/contract	2.153s
- 2026-12-05 08:03 -05:00 · tarea 13 · verde · vigente · `go build ./... && go vet ./... && go test -race ./...` (salida 0)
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
      ok  	mem/infrastructure	4.068s
      ok  	mem/tests/contract	119.441s
      ok  	mem/tests/integration	164.930s
      ?   	mem/version	[no test files]

## Siguiente
Cerrada con aprobación sobre la revisión 3230038d8343.
