# Actualizar y distribuir la skill gitlab-release

ID: HCD-095
Tipo: evolution
Carril: full
Motivo: Ceremonia completa: la procedencia de copias existentes condiciona instalación y retirada; la skill define puertas de publicación y confirmación humana.

## Intención
Que gomemory distribuya gitlab-release por su canal de skills y que la guía exija HCD cerrado, ramas y PR/MR, CI por revisión antes de etiquetar y verificación del artefacto; no publicar sin confirmación explícita.


## Alcance
Incluido: actualizar `gitlab-release` y distribuirla como skill de gomemory. Usar `infrastructure/templates/gitlab-release/SKILL.md` como fuente embebida y `skills/gitlab-release/SKILL.md` como copia descargable idéntica, como en HCD-078. Reutilizar `runGlobalScopeSetup` (`mem install` y setup global) y la marca `.gomemory-skill.json` de HCD-079. Integrar la retirada en el flujo de desinstalación de sistema de HCD-080 con una ruta explícita que valide procedencia, fuera del borrado recursivo por nombre. Alinear `docs/release_gomemory_notes.md` con la skill. El protocolo resuelve plataforma, host, proyecto y rama de integración desde el remoto y la configuración; usa `gh` o `glab` contra esa instancia, también en GitHub Enterprise Server y GitLab Self-Managed. En gomemory la integración es en `main`; en otros repositorios se usa el destino autorizado.

Excluido: modificar workflows, umbrales de CI o reglas de protección, automatizar publicaciones con código nuevo, alterar el comportamiento de instalación de las demás skills, escribir en el HOME real durante las pruebas, y retirar en esta unidad la copia del repositorio `pi-gomemory`. Ese retiro corresponde a un cambio separado, después de verificar la distribución (Q1). La unidad no autoriza publicar ninguna versión ni tocar copias sueltas sin consentimiento.

Normas aplicables: Constitución §§10, 17 y 18 (pruebas, puertas de calidad y documentación) y Playbook HCD §§8–9 (rojo observado, evidencia vigente y cierre). El protocolo sigue las decisiones de publicación registradas en las memorias 2500 y 2473. La espera sin tubería (2480) y el CI del merge de `main` antes del tag (2492) son condiciones verificables, no recomendaciones.

## ¿Qué pasa si no lo hacemos?
La sugerencia de cierre HCD remite a una skill que gomemory no distribuye. Las copias sueltas pueden seguir guiando al usuario a etiquetar la rama de trabajo antes de preparar el changelog o antes de comprobar el CI del commit que se publicará. También falta una regla segura para repositorios que nunca configuraron CI.

## Alternativa más barata
Actualizar solo la copia en `pi-gomemory` evita cambios en gomemory, pero deja la skill fuera de `mem install` y `mem uninstall` y mantiene la posibilidad de que las copias locales diverjan. Reutilizar el canal de HCD-078 evita crear un distribuidor nuevo.

## Historias
### US1. Instalar y retirar una copia gestionada
Como usuario de gomemory, quiero instalar y retirar la skill por el canal normal, para recibir la misma guía que se versiona en gomemory sin perder mis archivos locales.

- C-01: Dado un HOME aislado con un agente soportado, cuando ejecuto `mem install` con la integración de usuario aplicable, entonces el `SKILL.md` instalado coincide byte a byte con la plantilla embebida y la copia descargable, y su `.gomemory-skill.json` valida nombre, versión y SHA-256 conforme a HCD-079.
- C-02: Dada una copia sin marca íntegra, idéntica o distinta, cuando `mem install` o el setup global la encuentra en una ruta actual o heredada, entonces informa el conflicto sin sobrescribirla, marcarla, adoptarla ni borrarla automáticamente (Q1). Para esta skill, la comprobación se limita a rutas conocidas bajo el HOME resuelto: rechaza enlaces en los componentes entre el HOME y la skill, y exige que `SKILL.md` y la marca sean archivos regulares no enlazados. La procedencia exige esquema, nombre y hash válidos según HCD-079 y una `mem_version` válida, sin exigir que sea la versión instalada actualmente. La desinstalación revalida rutas y procedencia en el momento de retirar, aunque el inventario anterior las marcara como gestionadas. Solo retira `SKILL.md` y su marca y quita la carpeta si queda vacía. Conserva archivos auxiliares y copias ajenas.

### US2. Integrar cambios antes de preparar el tag
Como responsable de publicación, quiero integrar y verificar cada cambio por rama y PR/MR, para que el tag apunte a una revisión aprobada y comprobada.

- C-03: Dada una unidad HCD activa cuando el repositorio usa HCD, cuando la guía llega al primer commit, entonces exige completar el cierre con su autorización o detenerse y avisar. Sin unidad activa, los cambios se confirman en su rama de trabajo, nunca directamente en `main`. Los mensajes siguen Conventional Commits y no llevan atribuciones ni menciones de generación o autoría asistida. Se hace push y se abre un PR/MR hacia `main` en gomemory.
- C-04: Dado un repositorio con CI, cuando se propone fusionar, entonces se registra y verifica el conjunto de workflows, pipelines y jobs exigidos por la política efectiva para cada evento (PR/MR, push de rama y push de integración). En gomemory se exige `test.yml`, incluidos núcleo Linux, Windows y plugin/instalador; una ejecución auxiliar no sustituye la suite. Un job exigido fallido, pendiente, cancelado, omitido o no verificable no satisface la puerta. Se correlacionan host, proyecto, evento, PR/MR y revisión: el push con la punta remota; el PR/MR con esa punta o con el merge sintético que la plataforma vincule a las puntas vigentes. La operación de merge se condiciona en el servidor al SHA de origen comprobado; si el resultado depende de la base, se exige la protección nativa que impida fusionar con una base obsoleta. Una última consulta por sí sola no basta. Si cambia una punta relevante o no se puede garantizar la condición, se detiene el flujo. En GitHub se usa `gh run watch <id> --exit-status` sin tubería o `gh event listen` sobre el check suite seguido de `gh pr checks`; en GitLab se consultan los pipelines con `glab`. Ante un fallo, incluido Windows, se investiga y, en gomemory, se corrige en una unidad HCD, sin subir límites ni excluir pruebas.
- C-05: Dados los controles previos satisfechos, cuando se integra un PR/MR, entonces se exige merge commit y el tag queda bloqueado hasta que el CI del push a la rama de integración esté en verde para ese merge remoto, o hasta aplicar C-06 si se confirmó que no hay CI. La rama `chore/release-vX.Y.Z` repite el ciclo completo y actualiza versión, `CHANGELOG` con Keep a Changelog y fecha ISO 8601, README, docs y badges aplicables. En gomemory el runbook exige que `version/version.go` coincida con el tag, que la versión sea estable y que esté previsto que sea la siguiente Latest. También exige comprobar la punta de `main` y coordinar que no haya otra publicación ni cambio de versión concurrentes hasta que termine `sync-version`, que compara con Latest, no con el tag. Si esas condiciones no pueden sostenerse, se detiene antes de publicar y se consulta; no se promete que el job sea inocuo solo por el bump ni se cambian workflows. `/humanizer`, si está disponible, se aplica solo a la prosa nueva; si no, se revisa manualmente.

### US3. Autorizar la excepción y verificar lo publicado
Como responsable de publicación, quiero distinguir un repositorio sin CI de un pipeline ausente o fallido, para no confundir la falta de evidencia con una comprobación exitosa.

- C-06: Dado un repositorio de GitHub o GitLab, público o autohospedado, cuando se solicita CI Skip, entonces se registra en la instancia y proyecto correctos la configuración efectiva, las políticas heredadas, los checks obligatorios o externos y, en GitLab, la ruta del pipeline y las posibles definiciones externas o de grupo. No ver una ejecución o un archivo no prueba que no haya CI; si el CI existe, falló, está pendiente o no hay visibilidad suficiente, se detiene el flujo. Antes de fusionar sin CI se registran resultados verdes para la punta del PR/MR: comandos de compilación, análisis y pruebas que el proyecto documenta, más una prueba del cambio; si no hay un conjunto documentado o falta un entorno necesario, se acuerdan antes los controles con la persona, sin asumir que una comprobación parcial basta. Antes de etiquetar se repiten los controles aplicables sobre el SHA exacto del merge remoto y se presenta esa evidencia junto con la de ausencia de CI. CI Skip exige autorización explícita por publicación después de revisar ambas evidencias (Q2); no sustituye la autorización del tag ni usa `[skip ci]`.
- C-07: Dado el merge de preparación comprobado en remoto, cuando se vaya a enviar el tag, entonces primero se confirma que hay un mecanismo de publicación aplicable y se obtiene autorización explícita para el tag y SHA exactos. Si no existe workflow y se autorizó CI Skip, se exige un procedimiento de empaquetado y publicación documentado; si falta, se pregunta antes de enviar el tag. El tag anotado apunta al merge de preparación. Si hay workflow, se identifica y espera la ejecución de release por host, proyecto, workflow, tag y SHA, no por ser la última. Se descargan los artefactos de esa versión, se cotejan los checksums con los bytes, se comprueba la versión y se prueba el cambio; para esta skill, se prueba el binario publicado en HOME aislado. Antes de fusionar se detecta si el servidor elimina la rama de origen; no se solicita ese borrado y se deja constancia si el servidor lo impone, sin cambiar su configuración. Las ramas locales y remotas fusionadas que sigan existiendo se eliminan solo tras verificar la publicación y se sincroniza la rama de integración. Si falla el release, se detiene el flujo y no se mueve el tag; otro tag exige repetir las puertas aplicables sobre su SHA y obtener nueva autorización.
- C-08: Dado el cambio que se publicará, cuando se elige la versión, entonces un cambio incompatible incrementa major, `feat` incrementa minor y `fix` o `perf` incrementa patch, con precedencia major > minor > patch. Ante una duda o cualquier fallo no trivial, se detiene el flujo y se consulta a la persona.

### US4. Comprobar el cambio sin publicar
Como mantenedor de gomemory, quiero evidencia reproducible antes del cierre, para validar la distribución y el protocolo sin efectuar una publicación real.

- C-09: Dado el código anterior a la implementación, cuando se ejecutan las pruebas nuevas, entonces se observa rojo por la ausencia de una fuente exigida o por un comportamiento comprobado. Se exigen ambas rutas por nombre y se compara su contenido. En HOME aislado se prueba instalación y setup global, marca, copia ajena idéntica o distinta en ruta actual y heredada, enlaces en directorio, cuerpo y marca, retirada de una copia con marca válida de una versión anterior, conservación de auxiliares y rechazo si la procedencia cambia después del inventario. Los escenarios del protocolo, sin operaciones remotas, cubren evidencia de SHA obsoleto o cambio de punta antes del merge, workflow auxiliar en verde, CI configurado sin ejecución o no verificable, CI Skip sin autorización, tag sin confirmación o sin mecanismo de publicación y fallo de release antes de intentar otro tag. Se comprueba la ausencia de marcas de autoría en la skill. La regresión completa ejecuta `go build ./...`, `go vet ./...` y `go test -race ./...` sin rebajar las puertas de CI.

## Aclaraciones
- [x] Q1. Al trasladar la fuente a gomemory, ¿qué política aplicamos a la copia del repo pi-gomemory y a las copias preexistentes sin marca de gomemory: retirar la fuente externa y preservar las copias no gestionadas, mantener un espejo coordinado con migración explícita, o dejar todas intactas y reportar el conflicto? → 1 — Una sola fuente en gomemory. Retirar la copia del repo pi-gomemory en un cambio separado, una vez verificada la distribución. Si una copia suelta distinta ocupa el destino, avisar y pedir una migración explícita antes de sobrescribirla.
- [x] Q2. Para GitHub y GitLab, incluidos hosts autohospedados, si se confirma que el repositorio no tiene CI configurado, ¿CI Skip exige autorización explícita por publicación, o basta una política de excepción del repositorio? En ambos casos se registran comprobaciones locales y sus resultados para el SHA que se va a etiquetar; CI fallido, pendiente, inaccesible o ausente sin explicación no habilita la excepción. → 1 — CI Skip exige autorización explícita por publicación después de revisar la evidencia. Aplica a GitHub y GitLab, incluidos los autohospedados, solo si se confirma que no hay CI configurado. Registrar los comandos y resultados de las comprobaciones locales para el SHA exacto que se va a etiquetar. No usar [skip ci] ni tratar como excepción un pipeline fallido, pendiente, inaccesible o ausente sin explicación. Se mantienen el PR/MR, la confirmación de publicación y la verificación del artefacto publicado.

## Slices
### VS-01. Protocolo de publicación verificable sin operar en remoto
Tareas: 1, 2, 3
Criterios: C-03, C-04, C-05, C-06, C-07, C-08

Entrega la guía canónica y su copia descargable, con el runbook de gomemory alineado. Los casos de escritorio comprueban las decisiones de detener, continuar o pedir autorización en cada puerta, sin fusionar ni publicar.

### VS-02. Instalación y retirada de la skill con procedencia comprobada
Tareas: 4, 5, 6, 7
Criterios: C-01, C-02

Entrega el ciclo completo en HOME aislado: instala bytes idénticos y marca válida en el destino nuevo, conserva copias ajenas y retira solo archivos gestionados tras revalidar su procedencia. Depende de VS-01 para distribuir el contenido definitivo.

### VS-03. Regresión integral sin publicar
Tareas: 8
Criterios: C-09

Entrega evidencia conjunta de fuentes, escenarios del protocolo e instalación/retirada con los rojos observados de VS-01 y VS-02 y la regresión completa en verde. Depende de ambos slices.

## Checklist
- [x] 1. Publicar en el árbol la guía canónica `gitlab-release` y su copia descargable idéntica → `go test ./tests/contract -run '^TestGitlabReleaseSkillFuentes$' -count=1` exige ambas rutas por nombre, frontmatter con el nombre correcto, igualdad de bytes y ausencia de atribuciones de autoría prohibidas; el rojo debe señalar la ausencia de una fuente.
- [x] 2. Validar el protocolo de `gitlab-release` con una matriz de escenarios de escritorio → para cada caso, registrar plataforma, evidencia de entrada, decisión esperada, decisión que indica la guía y su sección; comprobar GitHub y GitLab autohospedados, HCD activo, push/PR/MR y suite exigida, SHA obsoleto o cambio de punta, workflow auxiliar en verde, CI configurado sin ejecución o sin visibilidad, CI Skip sin autorización, tag sin autorización o sin mecanismo de publicación, fallo de release, limpieza y precedencia SemVer. Mostrar primero el fallo de la guía anterior con la misma matriz y no ejecutar operaciones remotas.
- [x] 3. Alinear el runbook `docs/release_gomemory_notes.md` con la preparación y verificación aprobadas → `go test ./tests/contract -run '^TestGitlabReleaseRunbook$' -count=1` comprueba el tag con SHA explícito, ausencia de push directo a `main`, espera por ejecución identificada, condiciones de Latest y verificación del artefacto; el rojo debe señalar una instrucción vigente incompatible.
- [x] 4. Validar la procedencia y las rutas de esta skill sin alterar el validador de las demás → `go test ./adapters/primary/setup -run '^TestGitlabReleaseSkillProcedencia$' -count=1` cubre marca válida de versión anterior, ausencia o alteración de marca, hash incorrecto y enlaces intermedios, de directorio, cuerpo y marca.
- [x] 5. Conectar la instalación de `gitlab-release` a `mem install` y al setup global → `go test ./tests/contract -run '^TestGitlabReleaseSkillInstalacion$' -count=1` usa HOME aislado y prueba ambos comandos, cuerpo exacto, marca con la versión del binario y preservación sin adopción de copias idénticas o distintas en destinos actuales y heredados.
- [x] 6. Retirar solo los archivos gestionados de `gitlab-release` al desinstalar a nivel de sistema → `go test ./tests/contract -run '^TestGitlabReleaseSkillDesinstalacion$' -count=1` comprueba retirada de cuerpo y marca válidos, soporte de marca anterior y conservación de copias ajenas, archivos auxiliares y destinos enlazados.
- [x] 7. Revalidar la procedencia inmediatamente antes de retirar la skill → `go test ./adapters/primary/cli -run '^TestUninstallGitlabReleaseRevalidaProcedencia$' -count=1` cambia el cuerpo o la marca después de preparar el inventario y comprueba que no se borren los archivos.
- [x] 8. Ejecutar la regresión integral de HCD-095 → `go build ./... && go vet ./... && go test -race ./...` en verde tras las tareas 1–7, sin modificar CI ni publicar.

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-07 19:35 -05:00 · tarea 1 · rojo observado · caducada · `go test ./tests/contract -run "^TestGitlabReleaseSkillFuentes$" -count=1` (salida 1)
      --- FAIL: TestGitlabReleaseSkillFuentes (0.00s)
          skill_sources_sync_test.go:73: falta la plantilla canónica: open ../../infrastructure/templates/gitlab-release/SKILL.md: no such file or directory
      FAIL
      FAIL	mem/tests/contract	0.345s
      FAIL
- 2026-12-07 19:36 -05:00 · tarea 1 · verde · caducada · `go test ./tests/contract -run "^TestGitlabReleaseSkillFuentes$" -count=1` (salida 0)
      ok  	mem/tests/contract	0.292s
- 2026-12-07 19:36 -05:00 · tarea 2 · verde · caducada · `test -s docs/evidence/hcd095/release-scenarios.md && git diff --check` (salida 0)
- 2026-12-07 19:37 -05:00 · tarea 3 · rojo observado · caducada · `go test ./tests/contract -run "^TestGitlabReleaseRunbook$" -count=1` (salida 1)
      --- FAIL: TestGitlabReleaseRunbook (0.00s)
          skill_sources_sync_test.go:101: instrucción incompatible: git push origin main
          skill_sources_sync_test.go:101: instrucción incompatible: --workflow release.yml --limit 1
          skill_sources_sync_test.go:101: instrucción incompatible: gomemory/main/scripts/install.sh
          skill_sources_sync_test.go:106: falta referencia en el runbook: git tag -a "$version" "$sha"
          skill_sources_sync_test.go:106: falta referencia en el runbook: gh run watch
          skill_sources_sync_test.go:106: falta referencia en el runbook: --exit-status
          skill_sources_sync_test.go:106: falta referencia en el runbook: headSha
          skill_sources_sync_test.go:106: falta referencia en el runbook: version/version.go
          skill_sources_sync_test.go:106: falta referencia en el runbook: Latest
          skill_sources_sync_test.go:106: falta referencia en el runbook: sync-version
          skill_sources_sync_test.go:106: falta referencia en el runbook: mem version
      FAIL
      FAIL	mem/tests/contract	0.249s
      FAIL
- 2026-12-07 19:37 -05:00 · tarea 3 · verde · caducada · `go test ./tests/contract -run "^TestGitlabReleaseRunbook$" -count=1` (salida 0)
      ok  	mem/tests/contract	0.213s
- 2026-12-07 19:38 -05:00 · tarea 4 · rojo observado · caducada · `go test ./adapters/primary/setup -run "^TestGitlabReleaseSkillProcedencia$" -count=1` (salida 1)
      # mem/adapters/primary/setup [mem/adapters/primary/setup.test]
      adapters/primary/setup/gitlab_release_skill_test.go:77:14: undefined: gitlabReleaseSkillManaged
      FAIL	mem/adapters/primary/setup [build failed]
      FAIL
- 2026-12-07 19:38 -05:00 · tarea 4 · verde · caducada · `go test ./adapters/primary/setup -run "^TestGitlabReleaseSkillProcedencia$" -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	0.301s
- 2026-12-07 19:39 -05:00 · tarea 5 · rojo observado · caducada · `go test ./tests/contract -run "^TestGitlabReleaseSkillInstalacion$" -count=1` (salida 1)
      --- FAIL: TestGitlabReleaseSkillInstalacion (2.10s)
          --- FAIL: TestGitlabReleaseSkillInstalacion/install (1.76s)
              gitlab_release_skill_test.go:39: open /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestGitlabReleaseSkillInstalacioninstall259632842/001/home/.codex/skills/gitlab-release/SKILL.md: no such file or directory
          --- FAIL: TestGitlabReleaseSkillInstalacion/setup-mcp (0.34s)
              gitlab_release_skill_test.go:36: setup-mcp: flag provided but not defined: -yes
                  Uso: mem setup-mcp [opciones]
                  OPCIONES
                    -agents string
                      	Agentes objetivo (separados por coma): opencode, claude, cursor, codex, agy, all (default "opencode,claude,codex,agy")
                    -scope string
                      	project (default, por repo) o global (una vez por máquina — claude, codex, opencode) (default "project")
                    -target string
                      	Directorio del proyecto donde instalar configs (solo aplica a --scope project) (default ".")
      FAIL
      FAIL	mem/tests/contract	3.800s
      FAIL
- 2026-12-07 19:40 -05:00 · tarea 5 · rojo observado · caducada · `go test ./tests/contract -run "^TestGitlabReleaseSkillInstalacion$" -count=1` (salida 1)
      --- FAIL: TestGitlabReleaseSkillInstalacion (2.52s)
          --- FAIL: TestGitlabReleaseSkillInstalacion/install (1.58s)
              gitlab_release_skill_test.go:39: open /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestGitlabReleaseSkillInstalacioninstall431759350/001/home/.codex/skills/gitlab-release/SKILL.md: no such file or directory
          --- FAIL: TestGitlabReleaseSkillInstalacion/setup-mcp (0.94s)
              gitlab_release_skill_test.go:39: open /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestGitlabReleaseSkillInstalacionsetup-mcp4206399887/001/home/.codex/skills/gitlab-release/SKILL.md: no such file or directory
      FAIL
      FAIL	mem/tests/contract	2.814s
      FAIL
- 2026-12-07 19:41 -05:00 · tarea 5 · verde · caducada · `go test ./tests/contract -run "^TestGitlabReleaseSkillInstalacion$" -count=1` (salida 0)
      ok  	mem/tests/contract	2.983s
- 2026-12-07 19:41 -05:00 · tarea 6 · rojo observado · caducada · `go test ./tests/contract -run "^TestGitlabReleaseSkillDesinstalacion$" -count=1` (salida 1)
      --- FAIL: TestGitlabReleaseSkillDesinstalacion (1.57s)
          gitlab_release_skill_test.go:51: queda un artefacto gestionado /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestGitlabReleaseSkillDesinstalacion3627447647/001/home/.opencode/skills/gitlab-release: <nil>
          gitlab_release_skill_test.go:51: queda un artefacto gestionado /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestGitlabReleaseSkillDesinstalacion3627447647/001/home/.codex/skills/gitlab-release/SKILL.md: <nil>
          gitlab_release_skill_test.go:51: queda un artefacto gestionado /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestGitlabReleaseSkillDesinstalacion3627447647/001/home/.codex/skills/gitlab-release/.gomemory-skill.json: <nil>
      FAIL
      FAIL	mem/tests/contract	1.834s
      FAIL
- 2026-12-07 19:42 -05:00 · tarea 7 · rojo observado · caducada · `go test ./adapters/primary/cli -run "^TestUninstallGitlabReleaseRevalidaProcedencia$" -count=1` (salida 1)
      --- FAIL: TestUninstallGitlabReleaseRevalidaProcedencia (0.00s)
          --- FAIL: TestUninstallGitlabReleaseRevalidaProcedencia/SKILL.md (0.00s)
              uninstall_global_test.go:62: el plan no inventarió la skill con procedencia válida
          --- FAIL: TestUninstallGitlabReleaseRevalidaProcedencia/.gomemory-skill.json (0.00s)
              uninstall_global_test.go:62: el plan no inventarió la skill con procedencia válida
      FAIL
      FAIL	mem/adapters/primary/cli	0.287s
      FAIL
- 2026-12-07 19:43 -05:00 · tarea 6 · verde · vigente · `go test ./tests/contract -run "^TestGitlabReleaseSkillDesinstalacion$" -count=1` (salida 0)
      ok  	mem/tests/contract	1.790s
- 2026-12-07 19:43 -05:00 · tarea 7 · verde · vigente · `go test ./adapters/primary/cli -run "^TestUninstallGitlabReleaseRevalidaProcedencia$" -count=1` (salida 0)
      ok  	mem/adapters/primary/cli	0.283s
- 2026-12-07 19:43 -05:00 · tarea 8 · verde · vigente · `go build ./... && go vet ./... && go test -race ./...` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	8.851s
      ok  	mem/adapters/secondary/hostbind	1.313s
      ok  	mem/adapters/secondary/i18n	(cached)
      ok  	mem/adapters/secondary/launcher	1.832s
      ok  	mem/adapters/secondary/persistence	169.995s
      ok  	mem/adapters/secondary/release	1.670s
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	1.286s
      ok  	mem/adapters/secondary/speckit	1.191s
      ok  	mem/adapters/secondary/tokens	(cached)
      ok  	mem/adapters/secondary/usage	1.167s
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	161.554s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	(cached)
      ok  	mem/domain/i18n	(cached)
      ok  	mem/infrastructure	11.890s
      ok  	mem/tests/contract	150.546s
      ok  	mem/tests/integration	203.155s
      ?   	mem/version	[no test files]
- 2026-12-07 19:48 -05:00 · tarea 2 · manual · vigente
      Comparé en la matriz docs/evidence/hcd095/release-scenarios.md la copia anterior con la plantilla canónica. En la copia anterior observé el rojo documental: no exigía PR/MR ni la correlación de CI o confirmación del tag. En la nueva revisé los once casos de la matriz contra las secciones citadas: cada caso prescribe la decisión esperada. No ejecuté clientes remotos ni publiqué.
- 2026-12-07 19:48 -05:00 · tarea 1 · verde · vigente · `go test ./tests/contract -run "^TestGitlabReleaseSkillFuentes$" -count=1` (salida 0)
      ok  	mem/tests/contract	0.209s
- 2026-12-07 19:48 -05:00 · tarea 3 · verde · vigente · `go test ./tests/contract -run "^TestGitlabReleaseRunbook$" -count=1` (salida 0)
      ok  	mem/tests/contract	0.201s
- 2026-12-07 19:48 -05:00 · tarea 4 · verde · vigente · `go test ./adapters/primary/setup -run "^TestGitlabReleaseSkillProcedencia$" -count=1` (salida 0)
      ok  	mem/adapters/primary/setup	0.214s
- 2026-12-07 19:48 -05:00 · tarea 5 · verde · vigente · `go test ./tests/contract -run "^TestGitlabReleaseSkillInstalacion$" -count=1` (salida 0)
      ok  	mem/tests/contract	2.664s

## Siguiente
Cerrada con aprobación sobre la revisión abc931e14927.
