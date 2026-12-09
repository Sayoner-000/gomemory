---
name: gitlab-release
description: "Integra cambios por PR o MR y publica versiones verificadas en GitHub o GitLab, optimizando el uso de CI y soportando ramas de integración y publicación."
---

# Integrar y publicar una versión

## Entrega local sin Git

Si la entrega es local, no necesitas Git ni un remoto. Trabaja desde la carpeta del proyecto, identifica los archivos modificados y registra los comandos, resultados y límites de las pruebas. Si el proyecto usa HCD, completa la unidad y pide el cierre de la revisión vigente. Como HCD no puede detectar por huella cambios de código sin Git, repite las comprobaciones sobre los archivos que vas a entregar. No instales Git ni ejecutes `git init` por tu cuenta.

Si el cambio debe integrarse o publicarse y la persona no tiene Git instalado o no trabaja en una copia del repositorio, entrega los archivos revisados y los resultados a un mantenedor autorizado. El mantenedor aplica el cambio en el repositorio correcto y verifica los checks de la revisión que vaya a integrar o publicar. La entrega local no es CI Skip ni acredita un merge o una release.

## Si vas a integrar o publicar

Identifica el remoto autorizado, la plataforma, el host, el repositorio y el modelo de ramas:

- **Rama de integración:** donde entran los cambios diarios (`main` en GitHub Flow / Trunk-Based; `develop` en Git Flow).
- **Rama de publicación:** desde donde se etiqueta y publica (`main` por defecto). Si coincide con la de integración, el flujo ocurre en un solo PR/MR. Si son distintas (`develop` → `main`), los cambios se integran primero en `develop` y se promueven por PR/MR a `main` antes de etiquetar.

Usa `gh` para GitHub (también Enterprise Server) y `glab` para GitLab (también Self-Managed). Selecciona el host y el proyecto explícitamente cuando haya varios; verifica que el cliente y la API consulten el mismo remoto. Si no puedes determinar el destino o la política de publicación, pregunta.

## 0. Optimiza los recursos de CI en cada commit y push

Cada `push`, PR/MR y tag consume minutos de runners y tiempo de espera. Reduce ejecuciones innecesarias sin debilitar las puertas:

1. **Valida en local antes de empujar:** ejecuta compilación, linter y las pruebas del alcance antes de hacer `git push`. No uses el CI como compilador remoto.
2. **Empuja por hitos completos, no por micro-ediciones:** agrupa el código, la preparación de versión, el `CHANGELOG` y la documentación en local, y haz un único push cuando el PR/MR esté listo para revisión.
3. **Agrupa correcciones tras feedback o fallo de CI:** si hay que corregir algo en un PR/MR abierto, reúne todos los arreglos en local, verifica y haz un solo push de actualización.
4. **No dispares releases en cambios intermedios:** un cambio que no se va a publicar no sube versión ni crea tag. En repos con `develop`, acumula trabajo en `develop` y promueve a `main` solo cuando corresponda publicar.
5. **Reutiliza evidencia válida:** si un SHA ya tiene los checks exigidos en verde y no cambió ninguna punta relevante, no relances pipelines ni fuerces commits vacíos.

## 1. Cierra la unidad de cambio

Si el repositorio usa HCD, consulta `mem hcd show` antes de commitear. Si hay una unidad activa, completa sus comprobaciones y pide a la persona el cierre de la revisión vigente. Registra el cierre con su autorización. Si no puedes cerrarla o no puedes comprobar el estado, detente y explica qué falta.

## 2. Prepara la versión en el mismo PR o MR

Si el cambio se va a publicar, decide la versión antes de fusionar. Revisa los cambios que entran desde la última release: un cambio incompatible incrementa major, `feat` incrementa minor y `fix` o `perf` incrementan patch. Aplica el incremento mayor, usa `vX.Y.Z` y verifica los tags y releases existentes. Si hay duda, pregunta.

En la rama de trabajo (o en la rama `release/vX.Y.Z` si el repo usa `develop` → `main`), actualiza la fuente de versión que utilice el repositorio —cualquiera que sea su lenguaje o convención (`pyproject.toml`, `composer.json`, `pom.xml`, `package.json`, `Cargo.toml`, `VERSION`, `version.go`, scripts en `scripts/`, etc.)—, la entrada de `CHANGELOG` según Keep a Changelog con fecha `YYYY-MM-DD`, y las referencias de README y docs afectadas. Actualiza los badges fijos si cambió su valor; conserva los dinámicos que apuntan a la release o al workflow correctos. Usa `/humanizer` solo en la prosa nueva si está disponible; si no, revísala manualmente. Código y preparación se revisan en el mismo PR o MR; no abras otro solo para preparar la versión.

Si el repositorio mantiene guías HTML y MD versionadas en `docs/`, actualiza la edición vigente y sus enlaces en el mismo PR o MR. Revisa el nombre, la versión que muestra la guía y las referencias desde el índice, README y otros documentos afectados. Respeta la convención del repositorio: no renombres ni borres los históricos por defecto.

Si el PR o MR ya está abierto, añade la preparación en esa misma rama antes de fusionarlo (en un solo push tras validar en local). El nuevo SHA necesita pasar los controles. Si el cambio ya se fusionó sin preparar la versión, intégrala en el próximo PR o MR publicable; no etiquetes un commit con la versión desfasada.

## 3. Envía el cambio por su rama

No commitees ni empujes cambios directamente a `main`, `develop` ni a ninguna rama protegida. Revisa `git status`, `git diff` y `git diff --cached`. Si hay conflictos, credenciales expuestas o cambios ajenos al alcance, detente. Prepara únicamente los archivos del cambio y valida en local antes del push.

Usa Conventional Commits: `tipo(ámbito): descripción`, con cuerpo opcional para explicar por qué. Omite trailers y menciones de atribución a herramientas o de generación del texto. Envía la rama de trabajo y abre un PR con `gh pr create` o un MR con `glab mr create` hacia la rama destino (`main` o `develop`). Confirma el proyecto, la rama base y la punta remota.

## 4. Verifica los checks del PR/MR

Confirma qué controles exige la política efectiva del repositorio y vincula la evidencia al host, proyecto, evento y SHA. Para el PR/MR, comprueba su identificador y la punta que probó la plataforma, o el merge sintético de las puntas vigentes de origen y base. Descarta la evidencia si cambia una punta de la que depende. Un check obligatorio ausente, fallido, pendiente, cancelado, omitido o no verificable bloquea el merge; un workflow auxiliar en verde no lo sustituye.

Exige un pipeline adicional del push a la rama de trabajo solo si la política efectiva lo exige. Si está configurado para no ejecutarse, no esperes a que aparezca. Si sí es obligatorio, comprueba por separado el pipeline del SHA de la punta remota y espera ambos controles en paralelo sin perder sus códigos de salida.

- **GitHub:** si GitHub lista los checks requeridos, usa `gh pr checks <PR> --required --watch --fail-fast`. Al terminar, confirma el éxito de cada check esperado en la revisión vigente. Para una ejecución obligatoria identificada por ID, usa `gh run watch <id> --exit-status` sin tubería. Aplica cualquier control adicional documentado por el repositorio; no des por válido un conjunto vacío de checks.
- **GitLab:** usa `glab` o `glab api` en el host correcto para identificar el pipeline exigido por su proyecto, ID, origen, SHA y relación con el MR. Si `workflow:rules` deja solo el pipeline del MR, espera solo ese.

Si falla un control obligatorio, investiga antes de reintentar. Corrige en local, agrupa los cambios en un solo push y verifica la revisión nueva. No subas límites ni excluyas pruebas para obtener un verde.

### CI Skip: solo si el repositorio no tiene CI configurado

Comprueba en la instancia correcta la configuración efectiva del proyecto, las políticas heredadas y los checks obligatorios o externos. En GitLab comprueba también la ruta efectiva del pipeline y si el grupo o un proyecto externo proporciona su definición. Un árbol sin archivos de pipeline o una lista vacía de ejecuciones no demuestra ausencia de CI. Si hay CI configurado, está pendiente, falló o no tienes visibilidad suficiente, detente. No uses marcadores (`[ci skip]`, `-o ci.skip`) ni opciones para saltarte pipelines configurados.

Antes de fusionar sin CI, registra pruebas verdes de la punta del PR/MR: compilación, análisis y pruebas documentados por el proyecto, más una prueba del cambio. Si el proyecto no los documenta o falta un entorno necesario, acuerda los controles con la persona antes de fusionar. Antes de etiquetar, repite los controles aplicables sobre el SHA exacto del merge remoto y registra comandos y resultados. Presenta esa evidencia y la de ausencia de CI. Pide autorización explícita de **CI Skip para esta publicación**; no la reutilices para otra versión ni como autorización del tag.

## 5. Fusiona y espera el CI de integración

Prefiere un **merge commit** (sin squash ni rebase) salvo que la política efectiva del repositorio exija otro método (squash o fast-forward). Condiciona siempre el merge al SHA de origen comprobado: en GitHub usa `gh pr merge --merge --match-head-commit <SHA>` (o el flag exigido por el repo); en GitLab usa la precondición `sha` de la API de merge del MR. Si el resultado depende de la base, exige una protección nativa que impida fusionar con evidencia obsoleta. Una última consulta por sí sola no cierra esa carrera. Si la instancia no puede garantizar la condición, detente.

Antes de fusionar, comprueba si el servidor elimina la rama de origen. No solicites ese borrado; si es obligatorio, deja constancia sin cambiar la configuración. Tras fusionar, identifica el SHA remoto resultante y espera el CI del **push a la rama destino para ese SHA**. En un repositorio sin CI aplica los controles sobre el merge que exige CI Skip.

- **Si `integración == publicación` (p. ej. `main`):** si el merge incluye la preparación de la versión, ese SHA es el candidato a etiquetar.
- **Si `integración != publicación` (p. ej. `develop` → `main`):** no etiquetes sobre `develop`. Abre un PR/MR de promoción (`develop` o `release/vX.Y.Z` → `main`), pasa el CI en `main` y usa el SHA resultante en `main` como candidato a etiquetar. Tras publicar, si `main` recibió commits que no están en `develop` (versión, changelog o hotfix), haz back-merge de `main` → `develop` por PR/MR para mantenerlas sincronizadas.

Antes de etiquetar, confirma que la versión declarada en la rama de publicación coincide exactamente con el tag previsto (`vX.Y.Z`). Si el repositorio tiene scripts o jobs de sincronización de versión (en CI o en `scripts/`, como `sync-version` o `sync_version`) o automatizaciones que dependen de la release *Latest*, evita publicaciones concurrentes o cambios de versión hasta que esa sincronización termine; si no puedes sostener esa condición, detente y consulta antes de tocar workflows o scripts.

## 6. Etiqueta y verifica el artefacto publicado

Antes de crear y enviar el tag, confirma que el repositorio tiene un mecanismo de publicación aplicable. Si no hay workflow y se autorizó CI Skip, sigue solo un procedimiento de empaquetado y publicación ya documentado; si falta, pregunta antes de enviar el tag.

Verifica el SHA remoto de la rama de publicación que incluye la versión, el verde aplicable o la autorización de CI Skip, y que el tag no exista en local ni en remoto. Presenta el tag y ese SHA a la persona y pide **autorización explícita para publicar**. No uses una aprobación anterior para otro SHA. Tras recibirla, crea un tag anotado sobre el SHA explícito y envía solo ese tag:

```sh
git tag -a "$tag" "$sha" -m "Release $tag"
git push "$remote" "refs/tags/$tag"
```

Si el tag activa un workflow, identifica la ejecución por host, proyecto, workflow, tag y SHA, y espera su resultado. No tomes el último run como evidencia por defecto. Descarga los paquetes de esa versión desde el origen autorizado y comprueba los checksums contra los bytes descargados. Ejecuta el artefacto para comprobar su versión y una prueba real del cambio.

Si falla la publicación, detente. No muevas el tag ni subas archivos por un procedimiento improvisado. Otro tag exige volver a comprobar las puertas aplicables para su SHA y obtener nueva autorización.

## 7. Limpia las ramas después de verificar

Tras comprobar la publicación (y el back-merge a `develop`, si aplica), borra las ramas de trabajo fusionadas que aún existan, local y remotamente. Comprueba que cada rama a borrar sigue apuntando a la revisión integrada; no borres ramas ajenas ni commits nuevos. No fuerces el borrado de una rama local sin fusionar. Cambia a la rama de integración y sincronízala con el remoto sin reescribir historia.

## 8. Detente ante un fallo no trivial

Si una puerta no puede verificarse, cambian la rama, el SHA o la autorización, o una operación de integración o publicación falla, no avances por otra ruta sin acordarla. Indica el host, proyecto, revisión o ejecución afectados, el resultado observado y qué decisión necesitas. No debilites el CI, no fuerces pushes ni muevas tags para continuar.

Las convenciones particulares de cada repositorio (suite de CI obligatoria, método de merge, archivo o script de versión, entorno de pruebas del artefacto) se toman siempre de la configuración, documentación o memoria de ese repositorio, nunca asumidas por defecto.
