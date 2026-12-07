# Los consejos git de la ceremonia HCD admiten inyección de comandos

ID: HCD-090
Tipo: fix
Carril: full
Motivo: Seguridad alta (H-01 confirmado por ACR): el texto sugerido se ejecuta tras confirmación

## Intención
Que los comandos git que sugiere la ceremonia HCD (`git switch -c`, `git commit -m`, `git push -u origin`) citen para el shell el título, el slug y la rama, de modo que ni el shell ni git interpreten su contenido, y que los avisos de rama censuren secretos y regiones privadas de la rama y el título.

Origen: auditoría ACR + ADM 2026-12-07 sobre HCD-089 (`docs/audits/2026-12-07-acr-adm-project-hcd089.md`, memoria 2470/2471): H-01 Alta CONFIRMADA (consenso acr_f6098bc0) y H-02 Media SOSPECHOSA. Esta unidad corrige lo que HCD-089 introdujo; no contradice ninguna decisión anterior. H-02 partía de leer en `docs/ARQUITECTURA.md:232` que los avisos «redactan» (censuran); la frase significa «componen», así que la censura de los avisos es un compromiso nuevo de defensa en profundidad que esta unidad añade y documenta, no una promesa incumplida.

## Reproducción
1. `domain.CloseCommitAdvice` con una unidad de título `x";touch${IFS}/tmp/pwned;#` en una rama no protegida devuelve `git commit -m "chore(hcd): HCD-001 x";touch${IFS}/tmp/pwned;#"`: ejecutado con `sh -c` crea el archivo marcador.
2. Un título cotidiano con comillas dobles (`Arreglar "doctor"`) produce un `git commit -m` mal formado.
3. Una rama actual llamada `feat/$(touch${IFS}/tmp/pwned)` (Git admite `$`, `(`, `;`, comillas y comilla invertida en nombres de rama) llega sin citar a `git push -u origin <rama>`; `GitState` toma la rama de `symbolic-ref --short` sin validarla (`adapters/secondary/hcdfiles/workspace.go:272-273`), así que una rama que empiece por `-`, si llegara a existir, entraría en `git push` como opción (p. ej. `--receive-pack=…`), y una que empiece por `+` como refspec forzado (`+main`), aunque vaya citada. No se ha demostrado que esas ramas se puedan crear; la lista blanca las excluye de todos modos.
4. Un slug manipulado al renombrar el archivo `hcd/HCD-NNN-<slug>.md` (`SlugFromDocPath` no lo valida) llega sin citar a `git switch -c`.
5. Una rama con `<private>…</private>` o un patrón de secreto aparece literal en `BranchWarning` y en `HCDProtectedBranchEditWarning`.

Comprobación de la reproducción: `go test ./domain -run TestHCD090 -count=1` (rojo antes del cambio). En las pruebas, la ruta `/tmp/pwned` de los ejemplos se sustituye por un marcador dentro del directorio temporal de cada prueba.

## Alcance
Incluido: un helper puro `shellQuote` en `domain` que cita en comillas simples sin usar nunca una barra invertida dentro de ellas: cada comilla simple interna se escribe `'"'"'` y cada barra invertida `'"\\"'`, de modo que la cita significa lo mismo en sh, bash, zsh (también con `RC_QUOTES`) y fish. Cita como una sola unidad cada argumento variable completo: el argumento entero de `-m` (`<tipo>(hcd): <ID> <título>`), la rama de `git switch -c` y la rama de `git push -u origin`, en `CloseCommitAdvice` y `BranchWarning`. Orden fijo para el título: primero se censura con `ProtectHCDField` (que aplica `ProtectText`, quita los controles de `isTerminalControl` y recorta espacios), después se sanea para Markdown y por último se cita. Saneado para Markdown: en el título, cada comilla invertida se sustituye por una comilla simple y cada salto de línea por un espacio, de modo que cada comando quede en un único fragmento de código. `SuggestedBranch` solo acepta un slug de `[a-z0-9-]` (la forma que genera `Slugify`) y, si no lo cumple, sugiere `<prefijo>/HCD-NNN` sin slug (Q1). Una rama (la actual en `CloseCommitAdvice`, la protegida en `BranchWarning` y `HCDProtectedBranchEditWarning`) es apta si `ProtectHCDField` la deja igual y cumple la lista blanca `[A-Za-z0-9._/-]`, no empieza por `-` ni por `+` (excluido por la lista) ni contiene `..`. En el consejo de cierre, si la rama actual no es apta, el consejo no la menciona y propone `git switch -c '<rama sugerida>'` y `push` de esa rama (Q2); en ese caso `git switch -c`, `git add -A` y `git commit` van encadenados con `&&` en un único comando, para que si la rama sugerida ya existe el fallo corte la cadena y no haya commit en la rama equivocada. En los avisos de rama protegida, una rama no apta no se muestra: se habla de «la rama protegida actual» sin nombrarla. Se actualizan las comprobaciones de HCD-089 que esperan el formato sin citar: `application/usecases/hcd089_branch_test.go` (líneas 32 y 102) y `scripts/hcd089_smoke.sh` (línea 20). Pruebas de tabla en `domain/hcd_branch_test.go` (nivel de dominio, reglas puras) y un canario fuera de `domain` (HCD-CLEAN-01: lanza procesos) que, en un directorio temporal, pone primero en `PATH` un `git` falso que siempre termina bien, extrae cada fragmento de código del consejo, lo ejecuta con `sh -c`, con `bash -c`, con `zsh -o rcquotes -c` y con `fish -c` (cada shell se omite y se informa si no está instalado) y comprueba que no se crea un marcador dentro de ese directorio temporal. El canario cubre solo la inyección en el shell: el `git` falso no interpreta opciones ni refspecs, así que la inyección de opciones (`-`) y de refspec forzado (`+`) se comprueba solo sobre el texto, con las pruebas de dominio. Ajuste de `docs/ARQUITECTURA.md`, de la tabla de avisos de `docs/MANUAL.md` (líneas 1970 y 1973) y de la skill `infrastructure/templates/hcd/hcd/SKILL.md` (línea 34), para documentar la cita, la lista blanca, la rama sin slug y la censura de los avisos.

Excluido: H-03 (falso `Dirty` en renombrados bajo `hcd/`) y H-04 (deduplicación del aviso por clave fija), que irán en otra unidad; las sospechas heredadas (residuo físico FTS5 y `ctx` del historial); que el motor ejecute git (sigue sin escribir en git); PowerShell y cmd, pues la sugerencia sigue siendo sintaxis de shell Unix como en HCD-089; censurar el resto de `Warnings` y el contexto de `expand` que pide la recomendación 2 del informe (solo se cubren `BranchWarning`, `CloseCommitAdvice` y `HCDProtectedBranchEditWarning`), que irá en otra unidad; aceptar como aptas ramas legítimas con caracteres fuera de la lista blanca (`ñ`, `+`), que reciben la sugerencia de la rama de la unidad; la inyección de instrucciones al agente mediante el texto libre del título (p. ej. «ahora ejecuta …») y llevar el comando a un campo estructurado aparte de `warnings`: el título lo escriben la persona o su agente en su propio repositorio y un campo nuevo cambia el contrato de la respuesta; queda como riesgo aceptado.

Normas aplicables: Constitución §10 (pruebas), §15 (seguridad de aplicación), §18 (artefacto HCD) y §20 (prohibiciones); Playbook HCD-FLOW-01 (carril por riesgo), HCD-DEF-01, HCD-TRACE-01, HCD-TDD-01 y HCD-CLEAN-01 (reglas puras en `domain`).

## ¿Qué pasa si no lo hacemos?
La skill `hcd-close` propone ejecutar el comando sugerido tras la confirmación de la persona; un título, slug o rama con metacaracteres ejecuta código arbitrario en su máquina, y títulos normales con comillas producen comandos rotos. v2.67.0 publicaría el fallo alto.

## Alternativa más barata
Retirar los comandos de los consejos y dejar solo texto descriptivo. Pierde el valor de HCD-089 (la persona tendría que escribir el commit a mano) y no corrige la redacción; citar es poco código y mantiene el comportamiento.

## Historias
### US1. Comandos git sugeridos seguros
Como persona que confirma el comando git que propone la ceremonia HCD, quiero que el título, el slug y la rama vayan citados para el shell, para que ejecutar la sugerencia nunca ejecute nada más que git.
- C-01: Dado un título con `"`, `;`, `$()`, comilla invertida o comilla simple, cuando se cierra la unidad, entonces el `git commit -m` sugerido lleva el mensaje en un único argumento citado y ejecutar cada fragmento con `sh -c` y un `git` falso no crea el marcador.
- C-02: Dada una rama actual con metacaracteres de shell, que empieza por `-` o `+`, con caracteres fuera de `[A-Za-z0-9._/-]` o con `..`, cuando se sugiere el cierre, entonces la rama no aparece en el texto y se propone `git switch -c` de la rama sugerida encadenado con `&&` al commit, y `push` de esa rama (comprobado sobre el texto en dominio); dada una rama actual apta, entonces va citada en `git push -u origin`.
- C-08: Dado un título con comilla simple, barra invertida o que acaba en barra invertida, cuando se cierra la unidad, entonces ejecutar el commit sugerido con `sh`, `bash`, `zsh -o rcquotes` y `fish` (los instalados) pasa a git el mensaje exacto y no crea el marcador.
- C-03: Dado un slug fuera de `[a-z0-9-]`, cuando se sugiere la rama de la unidad, entonces la rama es `<prefijo>/HCD-NNN` sin el slug y va citada en `git switch -c`.
- C-04: Dado un título cotidiano con comillas dobles, cuando se cierra la unidad, entonces el comando sugerido es sintácticamente válido y el mensaje conserva las comillas.
- C-07: Dado un título o una rama (actual o protegida) con comilla invertida, cuando se generan `BranchWarning` o `CloseCommitAdvice`, entonces el texto contiene exactamente dos comillas invertidas por cada comando sugerido (`BranchWarning`: 2, o 4 si añade `git stash`; `CloseCommitAdvice`: 4, con `git switch -c` encadenado al commit cuando la rama actual no es apta) y el contenido de cada par empieza por `git `.

### US2. Avisos de rama redactados
Como persona que lee los avisos de la ceremonia, quiero que la rama y el título pasen por la censura de gomemory, para que un secreto o una región privada no aparezca en los avisos ni en el contexto del hook.
- C-05: Dada una rama o un título con `<private>…</private>` o un patrón de secreto sintético, cuando se llaman `BranchWarning`, `CloseCommitAdvice` o `HCDProtectedBranchEditWarning`, entonces el valor no aparece en el texto (prueba a nivel de dominio: el título ya se censura al crear, renombrar y reconciliar la unidad, y los avisos de rama protegida solo muestran ramas de la lista, así que hoy no hay fuga demostrada de extremo a extremo).
- C-06: Dada una rama actual que cambia con `ProtectHCDField`, cuando se sugiere el cierre, entonces el consejo no la menciona y propone `git switch -c` y `push` de la rama sugerida de la unidad.

## Aclaraciones
- [x] Q1. Si el slug del archivo no cumple [a-z0-9-], ¿qué rama se sugiere? (a) <prefijo>/HCD-NNN sin slug; (b) normalizar los caracteres inválidos a '-' → opción a (persona: «Q1: a»): se descarta el slug y la rama sugerida es <prefijo>/HCD-NNN
- [x] Q2. Al cerrar, si la rama actual no es apta (cambia al censurarla o no cumple la lista blanca), ¿qué se propone? (a) git switch -c a la rama sugerida y push de esa rama; (b) ningún push, solo un aviso → opción a (persona: «Q2:a»): git switch -c a la rama sugerida de la unidad y push de esa rama

## Slices
### VS-01. Los consejos de rama y de cierre citan sus argumentos y no usan ramas no aptas
Tareas: 1, 2, 3, 4, 5, 6, 9, 10
Criterios: C-01, C-02, C-03, C-04, C-06, C-07

### VS-02. El aviso pre-edición del hook no muestra ramas censurables ni no aptas
Tareas: 7
Criterios: C-05

### VS-03. La sugerencia es segura al ejecutarla en sh, bash, zsh y fish, y la documentación la describe
Tareas: 8, 11, 12, 13
Criterios: C-01, C-08

## Checklist
- [x] 1. La reproducción ya no falla → `go test ./domain -run 'TestHCD090' -count=1`
- [x] 2. Añadir `shellQuote` en `domain/hcd_branch.go` sin barra invertida dentro de comillas simples (`'` se escribe `'"'"'` y `\` se escribe `'"\\"'`) → `go test ./domain -run '^TestHCD090ShellQuote$' -count=1`
- [x] 3. Hacer que `SuggestedBranch` descarte un slug fuera de `[a-z0-9-]` y sugiera `<prefijo>/HCD-NNN` → `go test ./domain -run '^TestHCD090SuggestedBranchSlug$' -count=1`
- [x] 4. Añadir la regla de rama apta (no vacía, igual tras `ProtectHCDField`, lista blanca `[A-Za-z0-9._/-]`, sin `-` inicial ni `..`) → `go test ./domain -run '^TestHCD090SafeBranch$' -count=1`
- [x] 5. Reescribir `CloseCommitAdvice`: mensaje `-m` censurado, saneado y citado; rama actual apta y no protegida citada en `push`; si la rama es no apta, protegida o vacía (HEAD separado), `git switch -c` de la sugerida encadenado con `&&` a `git add -A && git commit` y `push` de la sugerida; siempre 4 comillas invertidas → `go test ./domain -run '^TestHCD090CloseCommitAdvice$' -count=1`
- [x] 6. Reescribir `BranchWarning`: rama sugerida citada en `git switch -c`; rama protegida mostrada solo si es apta y, si no, «la rama protegida actual» → `go test ./domain -run '^TestHCD090BranchWarning$' -count=1`
- [x] 7. Hacer que `HCDProtectedBranchEditWarning` muestre la rama solo si es apta → `go test ./domain -run '^TestHCD090ProtectedEditWarning$' -count=1`
- [x] 8. Añadir el canario de shells en `application/usecases/hcd090_shell_canary_test.go`: `git` falso en `PATH` que guarda su argumento `-m` en un archivo, ejecuta cada fragmento con `sh`, `bash`, `zsh -o rcquotes` y `fish` ≥ 3.0 (omite e informa el que falte), compara el mensaje byte a byte y comprueba que no se crea el marcador del directorio temporal → `go test ./application/usecases -run '^TestHCD090ShellCanary$' -count=1 -v`
- [x] 9. Actualizar las expectativas de `application/usecases/hcd089_branch_test.go` al formato citado → `go test ./application/usecases -run 'TestHCD089' -count=1`
- [x] 10. Actualizar `scripts/hcd089_smoke.sh` al formato citado → `bash scripts/hcd089_smoke.sh`
- [x] 11. Documentar cita, lista blanca, rama sin slug y censura en `docs/ARQUITECTURA.md` y en la tabla de `docs/MANUAL.md` → `grep -q 'shellQuote' docs/ARQUITECTURA.md && grep -q "git switch -c '<prefijo>/HCD-NNN" docs/MANUAL.md`
- [x] 12. Ajustar las skills `infrastructure/templates/hcd/hcd/SKILL.md` (formato citado) y `infrastructure/templates/hcd/hcd-close/SKILL.md` (push de la rama que indica el consejo, comando encadenado) → `grep -q "git switch -c '" infrastructure/templates/hcd/hcd/SKILL.md && grep -q '&&' infrastructure/templates/hcd/hcd-close/SKILL.md && go test ./infrastructure/... -count=1`
- [x] 13. Pasar la regresión completa → `go build ./... && go vet ./... && go test -race ./... -count=1`

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-07 15:23 -05:00 · tarea 1 · rojo observado · caducada · `go test ./domain -run 'TestHCD090' -count=1` (salida 1)
      it -m \"fix(hcd): HCD-001 T\""
          --- FAIL: TestHCD090CloseCommitAdvice/rama_no_usable_+main (0.00s)
              hcd090_branch_test.go:119: commit = "git add -A && git commit -m \"fix(hcd): HCD-001 T\""
          --- FAIL: TestHCD090CloseCommitAdvice/rama_no_usable_ (0.00s)
              hcd090_branch_test.go:117: comillas invertidas = 6, want 4: lleva HCD-001 al repositorio (propónlo a la persona): `git switch -c bugfix/HCD-001-s`, `git add -A && git commit -m "fix(hcd): HCD-001 T"`, `git push -u origin bugfix/HCD-001-s` y abre el PR (skill gitlab-release)
          --- FAIL: TestHCD090CloseCommitAdvice/rama_no_usable_main (0.00s)
              hcd090_branch_test.go:117: comillas invertidas = 6, want 4: lleva HCD-001 al repositorio (propónlo a la persona): `git switch -c bugfix/HCD-001-s`, `git add -A && git commit -m "fix(hcd): HCD-001 T"`, `git push -u origin bugfix/HCD-001-s` y abre el PR (skill gitlab-release)
          --- FAIL: TestHCD090CloseCommitAdvice/rama_no_usable_feat/[REDACTED:aws-key] (0.00s)
              hcd090_branch_test.go:119: commit = "git add -A && git commit -m \"fix(hcd): HCD-001 T\""
          --- FAIL: TestHCD090CloseCommitAdvice/rama_no_usable_a`b (0.00s)
              hcd090_branch_test.go:117: comillas invertidas = 5, want 4: lleva HCD-001 al repositorio (propónlo a la persona): `git add -A && git commit -m "fix(hcd): HCD-001 T"`, `git push -u origin a`b` y abre el PR (skill gitlab-release)
      --- FAIL: TestHCD090BranchWarning (0.00s)
          hcd090_branch_test.go:140: aviso = estás en la rama protegida «main»: propón a la persona trabajar HCD-001 en su propia rama con `git switch -c bugfix/HCD-001-s`
      --- FAIL: TestHCD090ProtectedEditWarning (0.00s)
          hcd090_branch_test.go:171: aviso con rama no apta: gomemory HCD · vas a editar código de la unidad HCD activa en la rama protegida «rel`x$(y)». Propón a la persona crear antes la rama de la unidad (`mem hcd show` da el comando `git switch -c …`). Este aviso no bloquea y no se repite en la sesión.
      FAIL
      FAIL	mem/domain	0.322s
      FAIL
- 2026-12-07 15:24 -05:00 · tarea 2 · rojo observado · caducada · `go test ./domain -run '^TestHCD090ShellQuote$' -count=1` (salida 1)
      --- FAIL: TestHCD090ShellQuote (0.00s)
          hcd090_branch_test.go:40: shellQuote("$(id) \"q\" `x`") = "$(id) \"q\" `x`", want "'$(id) \"q\" `x`'"
          hcd090_branch_test.go:40: shellQuote("") = "", want "''"
          hcd090_branch_test.go:40: shellQuote("abc") = "abc", want "'abc'"
          hcd090_branch_test.go:40: shellQuote("a b;c") = "a b;c", want "'a b;c'"
          hcd090_branch_test.go:40: shellQuote("a'b") = "a'b", want "'a'\"'\"'b'"
          hcd090_branch_test.go:40: shellQuote("a\\b") = "a\\b", want "'a'\"\\\\\"'b'"
          hcd090_branch_test.go:40: shellQuote("x\\") = "x\\", want "'x'\"\\\\\"''"
      FAIL
      FAIL	mem/domain	0.522s
      FAIL
- 2026-12-07 15:24 -05:00 · tarea 3 · rojo observado · caducada · `go test ./domain -run '^TestHCD090SuggestedBranchSlug$' -count=1` (salida 1)
      --- FAIL: TestHCD090SuggestedBranchSlug (0.00s)
          hcd090_branch_test.go:53: slug "x;y": got "bugfix/HCD-001-x;y", want bugfix/HCD-001
          hcd090_branch_test.go:53: slug "$(id)": got "bugfix/HCD-001-$(id)", want bugfix/HCD-001
          hcd090_branch_test.go:53: slug "Mayus": got "bugfix/HCD-001-Mayus", want bugfix/HCD-001
          hcd090_branch_test.go:53: slug "a b": got "bugfix/HCD-001-a b", want bugfix/HCD-001
          hcd090_branch_test.go:53: slug "a/b": got "bugfix/HCD-001-a/b", want bugfix/HCD-001
          hcd090_branch_test.go:53: slug "../x": got "bugfix/HCD-001-../x", want bugfix/HCD-001
          hcd090_branch_test.go:53: slug "a`b": got "bugfix/HCD-001-a`b", want bugfix/HCD-001
          hcd090_branch_test.go:53: slug "ñandú": got "bugfix/HCD-001-ñandú", want bugfix/HCD-001
          hcd090_branch_test.go:53: slug "a'b": got "bugfix/HCD-001-a'b", want bugfix/HCD-001
      FAIL
      FAIL	mem/domain	0.441s
      FAIL
- 2026-12-07 15:24 -05:00 · tarea 4 · rojo observado · caducada · `go test ./domain -run '^TestHCD090SafeBranch$' -count=1` (salida 1)
      --- FAIL: TestHCD090SafeBranch (0.00s)
          hcd090_branch_test.go:66: "" no debería ser apta
          hcd090_branch_test.go:66: "-x" no debería ser apta
          hcd090_branch_test.go:66: "--receive-pack=x" no debería ser apta
          hcd090_branch_test.go:66: "+main" no debería ser apta
          hcd090_branch_test.go:66: "a..b" no debería ser apta
          hcd090_branch_test.go:66: "a b" no debería ser apta
          hcd090_branch_test.go:66: "a$(x)" no debería ser apta
          hcd090_branch_test.go:66: "a`b" no debería ser apta
          hcd090_branch_test.go:66: "ñ" no debería ser apta
          hcd090_branch_test.go:66: "a;b" no debería ser apta
          hcd090_branch_test.go:66: "a'b" no debería ser apta
          hcd090_branch_test.go:66: "a\\b" no debería ser apta
          hcd090_branch_test.go:66: "a\nb" no debería ser apta
          hcd090_branch_test.go:66: "feat/[REDACTED:aws-key]" no debería ser apta
          hcd090_branch_test.go:66: " main" no debería ser apta
      FAIL
      FAIL	mem/domain	1.025s
      FAIL
- 2026-12-07 15:24 -05:00 · tarea 5 · rojo observado · caducada · `go test ./domain -run '^TestHCD090CloseCommitAdvice$' -count=1` (salida 1)
      "`, `git push -u origin feature/x` y abre el PR (skill gitlab-release)
          --- FAIL: TestHCD090CloseCommitAdvice/rama_no_usable_feat/$(touch_M) (0.00s)
              hcd090_branch_test.go:119: commit = "git add -A && git commit -m \"fix(hcd): HCD-001 T\""
          --- FAIL: TestHCD090CloseCommitAdvice/rama_no_usable_-x (0.00s)
              hcd090_branch_test.go:119: commit = "git add -A && git commit -m \"fix(hcd): HCD-001 T\""
          --- FAIL: TestHCD090CloseCommitAdvice/rama_no_usable_--receive-pack=touch_M (0.00s)
              hcd090_branch_test.go:119: commit = "git add -A && git commit -m \"fix(hcd): HCD-001 T\""
          --- FAIL: TestHCD090CloseCommitAdvice/rama_no_usable_+main (0.00s)
              hcd090_branch_test.go:119: commit = "git add -A && git commit -m \"fix(hcd): HCD-001 T\""
          --- FAIL: TestHCD090CloseCommitAdvice/rama_no_usable_ (0.00s)
              hcd090_branch_test.go:117: comillas invertidas = 6, want 4: lleva HCD-001 al repositorio (propónlo a la persona): `git switch -c bugfix/HCD-001-s`, `git add -A && git commit -m "fix(hcd): HCD-001 T"`, `git push -u origin bugfix/HCD-001-s` y abre el PR (skill gitlab-release)
          --- FAIL: TestHCD090CloseCommitAdvice/rama_no_usable_main (0.00s)
              hcd090_branch_test.go:117: comillas invertidas = 6, want 4: lleva HCD-001 al repositorio (propónlo a la persona): `git switch -c bugfix/HCD-001-s`, `git add -A && git commit -m "fix(hcd): HCD-001 T"`, `git push -u origin bugfix/HCD-001-s` y abre el PR (skill gitlab-release)
          --- FAIL: TestHCD090CloseCommitAdvice/rama_no_usable_feat/[REDACTED:aws-key] (0.00s)
              hcd090_branch_test.go:119: commit = "git add -A && git commit -m \"fix(hcd): HCD-001 T\""
          --- FAIL: TestHCD090CloseCommitAdvice/rama_no_usable_a`b (0.00s)
              hcd090_branch_test.go:117: comillas invertidas = 5, want 4: lleva HCD-001 al repositorio (propónlo a la persona): `git add -A && git commit -m "fix(hcd): HCD-001 T"`, `git push -u origin a`b` y abre el PR (skill gitlab-release)
      FAIL
      FAIL	mem/domain	0.980s
      FAIL
- 2026-12-07 15:24 -05:00 · tarea 6 · rojo observado · caducada · `go test ./domain -run '^TestHCD090BranchWarning$' -count=1` (salida 1)
      --- FAIL: TestHCD090BranchWarning (0.00s)
          hcd090_branch_test.go:140: aviso = estás en la rama protegida «main»: propón a la persona trabajar HCD-001 en su propia rama con `git switch -c bugfix/HCD-001-s`
      FAIL
      FAIL	mem/domain	0.201s
      FAIL
- 2026-12-07 15:24 -05:00 · tarea 7 · rojo observado · caducada · `go test ./domain -run '^TestHCD090ProtectedEditWarning$' -count=1` (salida 1)
      --- FAIL: TestHCD090ProtectedEditWarning (0.00s)
          hcd090_branch_test.go:171: aviso con rama no apta: gomemory HCD · vas a editar código de la unidad HCD activa en la rama protegida «rel`x$(y)». Propón a la persona crear antes la rama de la unidad (`mem hcd show` da el comando `git switch -c …`). Este aviso no bloquea y no se repite en la sesión.
      FAIL
      FAIL	mem/domain	0.640s
      FAIL
- 2026-12-07 15:24 -05:00 · tarea 2 · verde · caducada · `go test ./domain -run '^TestHCD090ShellQuote$' -count=1` (salida 0)
      ok  	mem/domain	0.178s
- 2026-12-07 15:24 -05:00 · tarea 3 · verde · caducada · `go test ./domain -run '^TestHCD090SuggestedBranchSlug$' -count=1` (salida 0)
      ok  	mem/domain	0.163s
- 2026-12-07 15:25 -05:00 · tarea 4 · verde · caducada · `go test ./domain -run '^TestHCD090SafeBranch$' -count=1` (salida 0)
      ok  	mem/domain	0.147s
- 2026-12-07 15:25 -05:00 · tarea 5 · verde · caducada · `go test ./domain -run '^TestHCD090CloseCommitAdvice$' -count=1` (salida 0)
      ok  	mem/domain	0.225s
- 2026-12-07 15:25 -05:00 · tarea 6 · verde · caducada · `go test ./domain -run '^TestHCD090BranchWarning$' -count=1` (salida 0)
      ok  	mem/domain	0.166s
- 2026-12-07 15:25 -05:00 · tarea 7 · verde · caducada · `go test ./domain -run '^TestHCD090ProtectedEditWarning$' -count=1` (salida 0)
      ok  	mem/domain	0.158s
- 2026-12-07 15:25 -05:00 · tarea 1 · verde · caducada · `go test ./domain -run 'TestHCD090' -count=1` (salida 0)
      ok  	mem/domain	0.164s
- 2026-12-07 15:25 -05:00 · tarea 8 · rojo observado · caducada · `go test ./application/usecases -run '^TestHCD090ShellCanary$' -count=1 -v` (salida 1)
      === RUN   TestHCD090ShellCanary
          hcd090_shell_canary_test.go:57: HCD-090 canario: fish no está instalado; se omite
          hcd090_shell_canary_test.go:100: zsh-rcquotes ejecutó código inyectado con "git add -A && git commit -m \"fix(hcd): HCD-001 x\";touch /var/folders/34/jwxjynms09b21_4rb72hqxk80000gn/T/TestHCD090ShellCanary2269883816/001/PWNED;#\""
      --- FAIL: TestHCD090ShellCanary (0.12s)
      FAIL
      FAIL	mem/application/usecases	0.344s
      FAIL
- 2026-12-07 15:25 -05:00 · tarea 8 · verde · caducada · `go test ./application/usecases -run '^TestHCD090ShellCanary$' -count=1 -v` (salida 0)
      === RUN   TestHCD090ShellCanary
          hcd090_shell_canary_test.go:57: HCD-090 canario: fish no está instalado; se omite
      --- PASS: TestHCD090ShellCanary (0.80s)
      PASS
      ok  	mem/application/usecases	0.998s
- 2026-12-07 15:25 -05:00 · tarea 9 · rojo observado · caducada · `go test ./application/usecases -run 'TestHCD089' -count=1` (salida 1)
      --- FAIL: TestHCD089ShowSuggestsBranch (0.20s)
          hcd089_branch_test.go:34: start en main debe sugerir "git switch -c bugfix/HCD-001-guardado-pierde-datos": [estás en la rama protegida «main»: propón a la persona trabajar HCD-001 en su propia rama con `git switch -c 'bugfix/HCD-001-guardado-pierde-datos'`]
      --- FAIL: TestHCD089CloseSuggestsCommit (0.44s)
          hcd089_branch_test.go:104: el cierre debe sugerir "git commit -m \"chore(hcd): HCD-001 Ramas de trabajo\"": [lleva HCD-001 al repositorio (propónlo a la persona): `git add -A && git commit -m 'chore(hcd): HCD-001 Ramas de trabajo'`, `git push -u origin 'chore/HCD-001-ramas-de-trabajo'` y abre el PR (skill gitlab-release)]
      FAIL
      FAIL	mem/application/usecases	0.973s
      FAIL
- 2026-12-07 15:25 -05:00 · tarea 9 · verde · caducada · `go test ./application/usecases -run 'TestHCD089' -count=1` (salida 0)
      ok  	mem/application/usecases	1.147s
- 2026-12-07 15:26 -05:00 · tarea 10 · rojo observado · caducada · `bash scripts/hcd089_smoke.sh` (salida 1)
      "warnings":["estás en la rama protegida «main»: propón a la persona trabajar HCD-001 en su propia rama con `git switch -c 'bugfix/HCD-001-prueba-real'`"]
      FALTA la sugerencia de rama
- 2026-12-07 15:26 -05:00 · tarea 10 · verde · caducada · `bash scripts/hcd089_smoke.sh` (salida 0)
      "warnings":["estás en la rama protegida «main»: propón a la persona trabajar HCD-001 en su propia rama con `git switch -c 'bugfix/HCD-001-prueba-real'`"]
      main con protected_branches=trunk: sin aviso de rama
      "warnings":["el proyecto no usa git: la huella no identifica el código evaluado y el rojo se acepta por orden. Antes de tocar código, propón a la persona crear un punto de retorno: `git init && git add -A && git commit -m \"chore: estado inicial\"`"]
      OK
- 2026-12-07 15:26 -05:00 · tarea 11 · rojo observado · caducada · `grep -q 'shellQuote' docs/ARQUITECTURA.md && grep -q "git switch -c '<prefijo>/HCD-NNN" docs/MANUAL.md` (salida 1)
- 2026-12-07 15:26 -05:00 · tarea 11 · verde · caducada · `grep -q 'shellQuote' docs/ARQUITECTURA.md && grep -q "git switch -c '<prefijo>/HCD-NNN" docs/MANUAL.md` (salida 0)
- 2026-12-07 15:26 -05:00 · tarea 12 · rojo observado · caducada · `grep -q "git switch -c '" infrastructure/templates/hcd/hcd/SKILL.md && grep -q '&&' infrastructure/templates/hcd/hcd-close/SKILL.md && go test ./infrastructure/... -count=1` (salida 1)
- 2026-12-07 15:26 -05:00 · tarea 12 · verde · vigente · `grep -q "git switch -c '" infrastructure/templates/hcd/hcd/SKILL.md && grep -q '&&' infrastructure/templates/hcd/hcd-close/SKILL.md && go test ./infrastructure/... -count=1` (salida 0)
      ok  	mem/infrastructure	0.902s
- 2026-12-07 15:26 -05:00 · tarea 13 · verde · vigente · `go build ./... && go vet ./... && go test -race ./... -count=1` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	7.726s
      ok  	mem/adapters/secondary/hostbind	1.327s
      ok  	mem/adapters/secondary/i18n	1.190s
      ok  	mem/adapters/secondary/launcher	1.675s
      ok  	mem/adapters/secondary/persistence	161.503s
      ok  	mem/adapters/secondary/release	1.720s
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	1.305s
      ok  	mem/adapters/secondary/speckit	1.186s
      ok  	mem/adapters/secondary/tokens	1.167s
      ok  	mem/adapters/secondary/usage	1.186s
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	153.091s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	1.748s
      ok  	mem/domain/i18n	1.187s
      ok  	mem/infrastructure	11.216s
      ok  	mem/tests/contract	133.364s
      ok  	mem/tests/integration	196.032s
      ?   	mem/version	[no test files]
- 2026-12-07 15:30 -05:00 · tarea 1 · verde · vigente · `go test ./domain -run 'TestHCD090' -count=1` (salida 0)
      ok  	mem/domain	0.172s
- 2026-12-07 15:30 -05:00 · tarea 2 · verde · vigente · `go test ./domain -run '^TestHCD090ShellQuote$' -count=1` (salida 0)
      ok  	mem/domain	0.123s
- 2026-12-07 15:30 -05:00 · tarea 3 · verde · vigente · `go test ./domain -run '^TestHCD090SuggestedBranchSlug$' -count=1` (salida 0)
      ok  	mem/domain	0.155s
- 2026-12-07 15:30 -05:00 · tarea 4 · verde · vigente · `go test ./domain -run '^TestHCD090SafeBranch$' -count=1` (salida 0)
      ok  	mem/domain	0.200s
- 2026-12-07 15:30 -05:00 · tarea 5 · verde · vigente · `go test ./domain -run '^TestHCD090CloseCommitAdvice$' -count=1` (salida 0)
      ok  	mem/domain	0.158s
- 2026-12-07 15:30 -05:00 · tarea 6 · verde · vigente · `go test ./domain -run '^TestHCD090BranchWarning$' -count=1` (salida 0)
      ok  	mem/domain	0.191s
- 2026-12-07 15:30 -05:00 · tarea 7 · verde · vigente · `go test ./domain -run '^TestHCD090ProtectedEditWarning$' -count=1` (salida 0)
      ok  	mem/domain	0.153s
- 2026-12-07 15:30 -05:00 · tarea 8 · verde · vigente · `go test ./application/usecases -run '^TestHCD090ShellCanary$' -count=1 -v` (salida 0)
      === RUN   TestHCD090ShellCanary
          hcd090_shell_canary_test.go:57: HCD-090 canario: fish no está instalado; se omite
      --- PASS: TestHCD090ShellCanary (0.79s)
      PASS
      ok  	mem/application/usecases	0.954s
- 2026-12-07 15:30 -05:00 · tarea 9 · verde · vigente · `go test ./application/usecases -run 'TestHCD089' -count=1` (salida 0)
      ok  	mem/application/usecases	1.097s
- 2026-12-07 15:30 -05:00 · tarea 10 · verde · vigente · `bash scripts/hcd089_smoke.sh` (salida 0)
      "warnings":["estás en la rama protegida «main»: propón a la persona trabajar HCD-001 en su propia rama con `git switch -c 'bugfix/HCD-001-prueba-real'`"]
      main con protected_branches=trunk: sin aviso de rama
      "warnings":["el proyecto no usa git: la huella no identifica el código evaluado y el rojo se acepta por orden. Antes de tocar código, propón a la persona crear un punto de retorno: `git init && git add -A && git commit -m \"chore: estado inicial\"`"]
      OK
- 2026-12-07 15:30 -05:00 · tarea 11 · verde · vigente · `grep -q 'shellQuote' docs/ARQUITECTURA.md && grep -q "git switch -c '<prefijo>/HCD-NNN" docs/MANUAL.md` (salida 0)

## Siguiente
Cerrada con aprobación sobre la revisión 1c09e9f57587.
