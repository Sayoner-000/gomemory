# Publicar una versión de gomemory

Los releases se publican automáticamente con GoReleaser. El workflow
`.github/workflows/release.yml` se ejecuta al enviar un tag `v*`; no es
necesario compilar, comprimir ni subir archivos a GitHub de forma manual.

## Requisitos

- Go 1.27 o posterior para validar el código localmente.
- Permiso para enviar commits y tags al repositorio.
- Una rama `main` limpia y actualizada.
- `gh` autenticado en el repositorio para abrir el PR y verificar los runs.

## 1. Integrar el cambio y preparar la versión

Sigue la [skill `gitlab-release`](../skills/gitlab-release/SKILL.md). Si hay una unidad HCD activa, ciérrala con autorización antes del primer commit. Envía cada cambio por su rama y abre un PR a `main`. Identifica el CI de `test.yml` del PR y del push de rama para la revisión vigente y espera ambos con `gh run watch <id> --exit-status`, sin tubería. Los jobs exigidos son núcleo de Go en Linux, Windows y plugin/instalador. Fusiona con merge commit, condicionado a la revisión comprobada, y vuelve a esperar `test.yml` para el SHA del push a `main`.

Desde `main` sincronizada, prepara `chore/release-vX.Y.Z`: actualiza `version/version.go`, `CHANGELOG.md`, README, docs y las referencias de versión afectadas. Conserva los badges dinámicos que ya apuntan a Latest. Integra la preparación con el mismo ciclo de PR, CI del PR y del push, merge commit y CI del push a `main`. En gomemory el CI está configurado: un run ausente, fallido o no verificable bloquea la publicación.

### Mantener las guías HTML vigentes

El repositorio publica una sola edición de cada guía: `Guia-SDD_HCD_GOMEMORY-vX.Y.html`
y `Guia-Tecnica_GOMEMORY-vX.Y.html` en `docs/`. Para cada release, actualiza ambas
guías desde la edición vigente, revisa los capítulos y recuentos afectados por el
cambio, y elimina las guías de versión anterior. Actualiza sus enlaces en
`README.md` y `docs/ARQUITECTURA.md`. No mantengas un archivo histórico de ediciones.

## 2. Crear y enviar el tag

Comprueba que `release.yml` está activo y acepta el tag. Verifica que el merge de preparación en `origin/main` tiene CI verde y que `version/version.go` contiene la versión del tag. La publicación debe ser la siguiente estable Latest. Coordina que no haya otra publicación ni otro cambio de versión hasta que termine `sync-version`: ese job compara `main` con Latest, no con el tag que lo disparó. Si no puedes sostener estas condiciones, detente antes de etiquetar.

Comprueba que el tag no exista en local ni en remoto. Pide autorización explícita para ese tag y ese SHA. Con la autorización, ejecuta:

```bash
version=vX.Y.Z
sha=SHA_COMPLETO_DEL_MERGE_VERIFICADO
git tag -a "$version" "$sha" -m "Release $version"
git push origin "refs/tags/$version"
```

El tag activa el workflow de release. GoReleaser toma la versión del tag y la inyecta en el binario mediante `-ldflags`.

## 3. Artefactos publicados

La configuración `.goreleaser.yml` genera binarios para:

| Sistema | Arquitectura | Formato |
|---|---|---|
| Linux | amd64, arm64 | `tar.gz` |
| macOS | amd64, arm64 | `tar.gz` |
| Windows | amd64 | `zip` |

Cada archivo incluye el binario, `README.md`, `LICENSE` e `INSTALLATION.md`.
El release también publica `checksums.txt` con las sumas SHA-256.

## 4. Verificar el release

Identifica el run de `release.yml` del repositorio por el evento de push, el tag (`headBranch`) y el SHA (`headSha`). Espera ese ID antes de descargar:

```bash
gh run list --workflow release.yml --event push --branch "$version" --json databaseId,headBranch,headSha,status,conclusion
gh run watch "$run_id" --exit-status
gh release view "$version"
```

Descarga en un directorio vacío los cinco paquetes y `checksums.txt`. Comprueba los SHA-256 de los archivos descargados (`shasum -a 256 -c checksums.txt` en macOS, `sha256sum -c checksums.txt` en Linux o `Get-FileHash -Algorithm SHA256` en Windows). Extrae el paquete de tu plataforma, ejecuta `mem version` con ese binario y prueba el cambio real de la release. Si el cambio distribuye una skill, ejecuta la instalación con un HOME aislado y verifica el `SKILL.md` y su marca de procedencia.

Si falla el workflow o la comprobación del artefacto, detente. No muevas el tag ni improvises una subida. Si hace falta otro tag, repite las puertas aplicables sobre su SHA y pide una nueva autorización. Tras verificar la publicación, elimina las ramas fusionadas que aún existan y sincroniza `main` con el remoto.
