# Publicar una versión de gomemory

Los releases se publican automáticamente con GoReleaser. El workflow
`.github/workflows/release.yml` se ejecuta al enviar un tag `v*`; no es
necesario compilar, comprimir ni subir archivos a GitHub de forma manual.

## Requisitos

- Go 1.27 o posterior para validar el código localmente.
- Permiso para enviar commits y tags al repositorio.
- Una rama `main` limpia y actualizada.
- `gh` autenticado en el repositorio para abrir el PR y verificar los runs.

## 1. Prepara la versión en el mismo PR

Sigue la [skill `gitlab-release`](../skills/gitlab-release/SKILL.md). Si el cambio va a salir en una release, actualiza `version/version.go`, `CHANGELOG.md`, README, docs y las referencias afectadas en la misma rama del cambio. Conserva los badges dinámicos que ya apuntan a Latest. Incluye la preparación en el PR que integra el cambio; no abras un PR aparte para la versión.

Si el PR está abierto, añade la preparación a su rama y verifica el nuevo SHA. Si el cambio ya se fusionó sin incluir la versión, incorpora la preparación en el próximo PR que vaya a publicarse. No etiquetes una revisión cuya versión no coincida.

### Mantener las guías HTML vigentes

Actualiza en el mismo PR las guías HTML o MD de `docs/` que describen el cambio. Para las guías vigentes `Guia-SDD_HCD_GOMEMORY-vX.Y.html` y `Guia-Tecnica_GOMEMORY-vX.Y.html`, comprueba la versión de la portada y sus enlaces en `README.md`, `docs/README.md`, `docs/MANUAL.md` y `docs/ARQUITECTURA.md`. Si cambia el nombre de la edición vigente, actualiza las referencias a esa edición. Deja intactos los documentos históricos que no forman parte de la publicación.

## 2. Verifica e integra el PR

Si hay una unidad HCD activa, ciérrala con autorización antes del primer commit. Envía la rama de trabajo y abre el PR a `main` si aún no existe. Identifica el CI del PR y del push de rama para la revisión vigente. Puedes esperar ambos en paralelo con `gh run watch <id> --exit-status`, sin tubería, y comprobar que los dos salieron con código cero. Los jobs exigidos de `test.yml` son núcleo de Go en Linux, Windows y plugin/instalador.

Fusiona con merge commit, condicionado a la revisión comprobada y a la protección estricta de la base. Espera el CI del push a `main` para el SHA exacto del merge. En gomemory hay CI configurado: un run ausente, fallido o no verificable bloquea la publicación.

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

Descarga en un directorio vacío los cinco paquetes y `checksums.txt`. Comprueba los SHA-256 de los archivos descargados (`shasum -a 256 -c checksums.txt` en macOS, `sha256sum -c checksums.txt` en Linux o `Get-FileHash -Algorithm SHA256` en Windows). Extrae el paquete de tu plataforma, ejecuta `mem version` con ese binario y prueba el cambio real de la release. Si el cambio distribuye una skill, ejecuta la instalación con un HOME aislado y verifica el `SKILL.md` y su marca de procedencia.

Si falla el workflow o la comprobación del artefacto, detente. No muevas el tag ni improvises una subida. Si hace falta otro tag, repite las puertas aplicables sobre su SHA y pide una nueva autorización. Tras verificar la publicación, elimina las ramas fusionadas que aún existan y sincroniza `main` con el remoto.
