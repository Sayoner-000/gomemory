# Publicar una versión de gomemory

Los releases se publican automáticamente con GoReleaser. El workflow
`.github/workflows/release.yml` se ejecuta al enviar un tag `v*`; no es
necesario compilar, comprimir ni subir archivos a GitHub de forma manual.
Si solo vas a entregar cambios desde una carpeta, sigue el procedimiento de
[entrega local sin Git](../skills/gitlab-release/SKILL.md#entrega-local-sin-git).

## Requisitos

- Go 1.27 o posterior para validar el código localmente.
- Permiso para enviar commits y tags al repositorio.
- Una rama `main` limpia y actualizada.
- `gh` autenticado en el repositorio para abrir el PR y verificar los runs.

## 1. Prepara la versión en el mismo PR

Sigue la [skill `gitlab-release`](../skills/gitlab-release/SKILL.md). Si el cambio va a salir en una release, actualiza `version/version.go`, `CHANGELOG.md`, README, docs y las referencias afectadas en la misma rama del cambio. Conserva los badges dinámicos que ya apuntan a Latest. Incluye la preparación en el PR que integra el cambio; no abras un PR aparte para la versión.

Si el PR está abierto, añade la preparación a su rama y verifica el nuevo SHA. Si el cambio ya se fusionó sin incluir la versión, incorpora la preparación en el próximo PR que vaya a publicarse. No etiquetes una revisión cuya versión no coincida.

### Mantener las guías HTML vigentes

Conserva una sola edición de cada guía en `docs/`. Si cambia la serie `vX.Y`, renombra con `git mv` las guías rápida HCD, SDD/HCD y técnica en lugar de copiarlas. Para un parche, actualiza los mismos archivos. Las dos guías para desarrolladores mantienen sus nombres sin versión. Las ediciones anteriores se consultan en los tags de Git.

En el mismo PR, comprueba que las cinco guías muestran la versión completa del tag y actualiza los enlaces entre ellas y desde `README.md`, `docs/README.md`, `docs/MANUAL.md` y `docs/ARQUITECTURA.md`. No reescribas las referencias históricas del changelog.

Desde la raíz, ejecuta `python3 scripts/verify_docs.py` antes del push. El control obligatorio de Linux comprueba las cinco guías, sus versiones e historiales, el índice y los enlaces locales a partir de `version/version.go`. Las capturas y versiones probadas conservan su contexto histórico.

Antes de publicar, ejecuta `python3 scripts/verify_docs.py --tag "$TAG"` con el tag previsto. El workflow de publicación repite el control con el tag real antes de ejecutar GoReleaser. Si falla, corrige la documentación en el PR; el CI no modifica archivos.

## 2. Verifica e integra el PR

Si la unidad HCD incluye los archivos de versión, prepáralos antes de pedir el cierre. Si ya cerraste la unidad, valida por separado los cambios posteriores. Antes del primer commit, confirma que no quede una unidad activa.

Aprovecha las pruebas locales de HCD solo si cubren el mismo contenido con el mismo comando, entorno, configuración y dependencias. Ejecuta las que falten o hayan perdido vigencia. Envía la rama de trabajo y abre el PR a `main` si aún no existe. `test.yml` no ejecuta CI al empujar una rama de trabajo: antes del merge se esperan solo los tres checks obligatorios del PR (núcleo de Go en Linux, Windows y plugin/instalador).

En Linux, las pruebas Go y la comprobación de instalación, el detector de carreras y la cobertura corren en tres jobs paralelos. El check obligatorio `núcleo Go, cobertura y runner (Linux)` solo pasa si los tres devuelven `success`. El umbral de cobertura sigue en el 80 %. Windows y el plugin/instalador se verifican por separado.

Con `$pr` igual al número del PR, identifica el SHA de origen, espera los checks y comprueba su resultado:

```bash
gh pr view "$pr" --json baseRefName,headRefOid
gh pr checks "$pr" --required --watch --fail-fast
gh pr checks "$pr" --required --json event,name,state,workflow,link
```

Confirma los tres checks en `SUCCESS` para el evento `pull_request` del workflow `test` y la revisión vigente; si el SHA de origen cambió, verifica el nuevo. Usa `gh pr merge "$pr" --merge --match-head-commit "$head_sha"` con el SHA de origen comprobado y la protección estricta de `main` activa.

Antes de etiquetar, espera el CI del push a `main` para el SHA exacto del merge. Con `$sha` igual a ese SHA, identifica el run de `test.yml` y espera su ID:

```bash
gh run list --workflow test.yml --event push --branch main --commit "$sha" --json databaseId,headSha,status,conclusion
gh run watch "$run_id" --exit-status
```

No uses un run de otro SHA. Un run obligatorio ausente, fallido o no verificable bloquea la publicación.

## 3. Crear y enviar el tag

Comprueba que `release.yml` está activo y acepta el tag. Verifica que el merge del PR en `origin/main` tiene CI verde y que `version/version.go` contiene la versión del tag. La publicación debe ser la siguiente estable Latest. Coordina que no haya otra publicación ni otro cambio de versión hasta que termine `sync-version`: ese job compara `main` con Latest, no con el tag que lo disparó. Si no puedes sostener estas condiciones, detente antes de etiquetar.

Comprueba que el tag no exista en local ni en remoto. Pide autorización explícita para ese tag y ese SHA. Con la autorización, ejecuta:

```bash
version=vX.Y.Z
sha=SHA_COMPLETO_DEL_MERGE_VERIFICADO
git tag -a "$version" "$sha" -m "Release $version"
git push origin "refs/tags/$version"
```

El tag activa el workflow de release. GoReleaser toma la versión del tag y la inyecta en el binario mediante `-ldflags`.

## 4. Artefactos publicados

La configuración `.goreleaser.yml` genera binarios para:

| Sistema | Arquitectura | Formato |
|---|---|---|
| Linux | amd64, arm64 | `tar.gz` |
| macOS | amd64, arm64 | `tar.gz` |
| Windows | amd64 | `zip` |

Cada archivo incluye el binario, `README.md`, `LICENSE` e `INSTALLATION.md`.
El release también publica `checksums.txt` con las sumas SHA-256.

## 5. Verificar el release

Identifica el run de `release.yml` del repositorio por el evento de push, el tag (`headBranch`) y el SHA (`headSha`). Espera ese ID antes de descargar:

```bash
gh run list --workflow release.yml --event push --branch "$version" --json databaseId,headBranch,headSha,status,conclusion
gh run watch "$run_id" --exit-status
gh release view "$version"
```

En macOS arm64 y Linux amd64 o arm64, verifica a demanda que el binario publicado declara la versión del tag explícito (`$version` de la sección 3). Necesitas `gh`, Bash, `tar` y el verificador SHA-256 de la plataforma (`shasum` en macOS, `sha256sum` en Linux):

```bash
bash scripts/verify-release-version.sh "$version"
```

El comando selecciona el paquete nativo (`mem_darwin_arm64.tar.gz`, `mem_linux_amd64.tar.gz` o `mem_linux_arm64.tar.gz`) y lo descarga junto al manifiesto en un directorio temporal. Valida el SHA-256 antes de extraer `mem` y compara la versión del binario extraído con el tag. Si difieren, muestra la versión esperada y la observada. No instala ni reemplaza `mem`.

Descarga en un directorio vacío los cinco paquetes y `checksums.txt`. Comprueba los SHA-256 de los archivos descargados (`shasum -a 256 -c checksums.txt` en macOS, `sha256sum -c checksums.txt` en Linux o `Get-FileHash -Algorithm SHA256` en Windows). Si no verificaste la versión del binario de tu plataforma con el comando anterior, extrae ese paquete y ejecuta `mem version` con el binario extraído. Prueba el cambio real de la release: la comprobación de versión no lo sustituye. Si el cambio distribuye una skill, ejecuta la instalación con un HOME aislado y verifica el `SKILL.md` y su marca de procedencia.

Si falla el workflow o la comprobación del artefacto, detente. No muevas el tag ni improvises una subida. Si hace falta otro tag, repite las puertas aplicables sobre su SHA y pide una nueva autorización. Tras verificar la publicación, elimina las ramas fusionadas que aún existan y sincroniza `main` con el remoto.
