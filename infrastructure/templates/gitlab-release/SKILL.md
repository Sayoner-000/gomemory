---
name: gitlab-release
description: "Integra cambios por PR o MR y publica versiones verificadas en GitHub o GitLab, incluidas instancias autohospedadas."
---

# Integrar y publicar una versión

Antes de empezar, identifica el remoto autorizado, la plataforma, el host, el repositorio y la rama de integración. Usa `gh` para GitHub (también Enterprise Server) y `glab` para GitLab (también Self-Managed). Selecciona el host y el proyecto explícitamente cuando haya varios; verifica que el cliente y la API consulten el mismo remoto. En gomemory integra en `main`. En otro repositorio, usa su rama de integración autorizada. Si no puedes determinar el destino o la política de publicación, pregunta.

## 1. Cierra la unidad de cambio

Si el repositorio usa HCD, consulta `mem hcd show` antes de commitear. Si hay una unidad activa, completa sus comprobaciones y pide a la persona el cierre de la revisión vigente. Registra el cierre con su autorización. Si no puedes cerrarla o no puedes comprobar el estado, detente y explica qué falta. Repite el control antes de los commits de preparación si se abrió otra unidad.

## 2. Envía el cambio por su rama

No commitees ni empujes cambios directamente a `main` ni a la rama de integración. Revisa `git status`, `git diff` y `git diff --cached`. Si hay conflictos, credenciales expuestas o cambios ajenos al alcance, detente. Prepara únicamente los archivos de la unidad.

Usa Conventional Commits: `tipo(ámbito): descripción`, con cuerpo opcional para explicar por qué. Omite trailers y menciones de atribución a herramientas o de generación del texto. Envía la rama de trabajo y abre un PR con `gh pr create` o un MR con `glab mr create` hacia la rama de integración. Confirma el proyecto, la rama base y la punta remota.

## 3. Espera el CI del PR/MR y el del push

Determina la suite exigida por la política efectiva del repositorio para cada evento: PR/MR, push de rama y push a integración. En gomemory es `test.yml`: núcleo de Go en Linux, Windows y plugin/instalador. No aceptes el verde de un workflow auxiliar como sustituto. Un job exigido fallido, pendiente, cancelado, omitido o no verificable no satisface la puerta.

Vincula cada ejecución al host, proyecto, evento y SHA. Para un push, usa el SHA de la punta remota. Para el PR/MR, verifica su identificador y la punta que probó, o el merge sintético asociado por la plataforma a las puntas vigentes de origen y base. Si cambia una punta de la que depende la evidencia, descártala.

- **GitHub:** usa `gh run watch <id> --exit-status` sin tubería. Como alternativa, usa `gh event listen --resource <URL-del-PR> --event com.github.pull_request.check_suite.status.changed.v1 --timeout 30m` y luego `gh pr checks <PR>`. Un aviso de evento no demuestra éxito. Comprueba por separado el run del push.
- **GitLab:** consulta los pipelines del MR y del push con `glab` o `glab api` contra el host correcto. Identifica cada pipeline por su proyecto, ID, origen, SHA y relación con el MR; revisa la conclusión y los jobs exigidos de ambos.

Ante un fallo, incluido Windows, detente e investiga la causa. En gomemory, corrígela en una unidad HCD y vuelve a pasar las puertas en la revisión nueva. No subas límites ni excluyas pruebas para obtener un verde.

### CI Skip: solo si el repositorio no tiene CI configurado

Comprueba en la instancia correcta la configuración efectiva del proyecto, las políticas heredadas y los checks obligatorios o externos. En GitLab comprueba también la ruta efectiva del pipeline y si el grupo o un proyecto externo proporciona su definición. Un árbol sin archivos de pipeline o una lista vacía de ejecuciones no demuestra ausencia de CI. Si hay CI configurado, está pendiente, falló o no tienes visibilidad suficiente, detente. No uses marcadores ni opciones para saltarte pipelines.

Antes de fusionar sin CI, registra pruebas verdes de la punta del PR/MR: compilación, análisis y pruebas documentados por el proyecto, más una prueba del cambio. Si el proyecto no los documenta o falta un entorno necesario, acuerda los controles con la persona antes de fusionar. Antes de etiquetar, repite los controles aplicables sobre el SHA exacto del merge remoto y registra comandos y resultados. Presenta esa evidencia y la de ausencia de CI. Pide autorización explícita de **CI Skip para esta publicación**; no la reutilices para otra versión ni como autorización del tag.

## 4. Fusiona y espera el CI de integración

Usa un merge commit, no squash ni rebase. Condiciona el merge al SHA de origen comprobado: en GitHub se puede usar `gh pr merge --merge --match-head-commit <SHA>`; en GitLab usa la precondición `sha` de la API de merge del MR y verifica que el método configurado produzca un merge commit. Si el resultado depende de la base, exige una protección nativa que impida fusionar con evidencia obsoleta. Una última consulta por sí sola no cierra esa carrera. Si la instancia no puede garantizar la condición o usa otro método de merge, detente.

Antes de fusionar, comprueba si el servidor elimina la rama de origen. No solicites ese borrado; si es obligatorio, deja constancia sin cambiar la configuración. Tras fusionar, identifica el merge remoto y espera el CI del **push a integración para ese SHA**. En un repositorio sin CI aplica los controles sobre el merge que exige CI Skip. No etiquetes aún: primero prepara la versión.

## 5. Prepara la versión en una rama propia

Desde la rama de integración sincronizada, abre `chore/release-vX.Y.Z`. Actualiza la fuente de versión del proyecto, la entrada de `CHANGELOG` según Keep a Changelog con fecha `YYYY-MM-DD`, README, documentación y referencias afectadas. Actualiza los badges fijos; conserva los dinámicos si apuntan a la release o al workflow correctos. Usa `/humanizer` solo en la prosa nueva si está disponible; si no, revísala manualmente. Preserva comandos, enlaces y afirmaciones técnicas.

Envía esta rama por PR/MR y repite las secciones 1 a 4: CI del PR/MR y del push, merge commit y CI del push a integración; o aplica el protocolo CI Skip si corresponde. La revisión candidata a publicar es el merge de esta rama.

En gomemory, `version/version.go` debe coincidir con la versión del tag, y la publicación debe ser la próxima estable Latest. Antes de publicar, confirma que el literal de `main` sigue coincidiendo y coordina que no haya otra publicación ni cambio de versión hasta que termine `sync-version`. Ese job compara con la release Latest, no necesariamente con el tag del evento. Si no puedes sostener esas condiciones, detente y consulta; no cambies el workflow.

## 6. Etiqueta y verifica el artefacto publicado

Antes de crear y enviar el tag, confirma que el repositorio tiene un mecanismo de publicación aplicable. Si no hay workflow y se autorizó CI Skip, sigue solo un procedimiento de empaquetado y publicación que ya esté documentado; si falta, pregunta antes de enviar el tag.

Verifica el SHA del merge remoto de preparación, el verde aplicable o la autorización de CI Skip y que el tag no exista en local ni en remoto. Presenta el tag y ese SHA a la persona y pide **autorización explícita para publicar**. No uses una aprobación anterior para otro SHA. Tras recibirla, crea un tag anotado sobre el SHA explícito y envía solo ese tag:

```sh
git tag -a "$tag" "$sha" -m "Release $tag"
git push "$remote" "refs/tags/$tag"
```

Si el tag activa un workflow, identifica la ejecución por host, proyecto, workflow, tag y SHA, y espera su resultado. No tomes el último run como evidencia por defecto. Descarga los paquetes de esa versión desde el origen autorizado y comprueba los checksums contra los bytes descargados. Ejecuta el artefacto para comprobar su versión y una prueba real del cambio; para una skill de gomemory, instala el binario publicado y prueba la distribución en HOME aislado.

Si falla la publicación, detente. No muevas el tag ni subas archivos por un procedimiento improvisado. Otro tag exige volver a comprobar las puertas aplicables para su SHA y obtener nueva autorización.

## 7. Limpia las ramas después de verificar

Tras comprobar la publicación, borra las ramas de trabajo y preparación fusionadas que aún existan, local y remotamente. Comprueba que cada rama a borrar sigue apuntando a la revisión integrada; no borres ramas ajenas ni commits nuevos. No fuerces el borrado de una rama local sin fusionar. Cambia a la rama de integración y sincronízala con el remoto sin reescribir historia.

## 8. Decide la versión antes de preparar la rama

Aplica SemVer: un cambio incompatible incrementa major, `feat` incrementa minor, y `fix` o `perf` incrementan patch. Si coinciden varios tipos, prevalece major sobre minor y minor sobre patch. Usa el formato `vX.Y.Z` y verifica los tags y releases existentes. Si no es claro qué incremento corresponde, pregunta.

## 9. Detente ante un fallo no trivial

Si una puerta no puede verificarse, cambian la rama, el SHA o la autorización, o una operación de integración o publicación falla, no avances por otra ruta sin acordarla. Indica el host, proyecto, revisión o ejecución afectados, el resultado observado y qué decisión necesitas. No debilites el CI, no fuerces pushes ni muevas tags para continuar.
