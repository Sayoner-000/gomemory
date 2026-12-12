# Verificar la versión del binario publicado contra el tag

ID: HCD-102
Tipo: technical
Carril: fast
Motivo: Comprobación pospublicación acotada, reproducida con artefactos reales; no cambia el contrato público de mem ni pi-gomemory

## Intención
Incorporar en gomemory una aserción que, tras validar el checksum del asset publicado, compruebe con el binario extraído que mem version coincide con el tag explícito e informe la versión esperada y la observada al fallar.


## Alcance
Incluido: Un comando versionado en `gomemory`, ejecutado a demanda, que recibe un tag explícito y verifica el asset nativo desde el repositorio oficial de GitHub: `mem_darwin_arm64.tar.gz`, `mem_linux_amd64.tar.gz` o `mem_linux_arm64.tar.gz`, según el sistema y la arquitectura del host (Q2). El comando no instala ni sustituye `mem`; la guía documenta cómo invocarlo y qué verifica.

Excluido: Cambiar el workflow de release, GoReleaser, la sincronización de `version/version.go`, los instaladores o `mem update`; publicar o modificar tags o releases; extender el soporte a Windows, macOS amd64 u otras combinaciones; sustituir las pruebas funcionales de cada release; crear un runner genérico o modificar `pi-gomemory`.

### Criterios de aceptación
- Selecciona el asset nativo para macOS arm64, Linux amd64 (`x86_64`) o Linux arm64 (`aarch64`); un host fuera de esa matriz falla antes de descargar sin elegir otro asset. Linux usa `sha256sum`; macOS conserva `shasum`.
- Con el tag explícito y su asset oficial, el comando valida el SHA-256 contra la entrada del asset en `checksums.txt` antes de extraer o ejecutar el binario. Si no puede obtener los archivos del tag o verificar la entrada y el checksum, termina con error sin ejecutar el binario. No usa `latest` ni un `mem` instalado como alternativa.
- Después de validar el checksum, ejecuta `mem version` del binario extraído. Solo termina con éxito si el comando termina correctamente y la salida declara exactamente `gomemory <versión>`, donde `<versión>` es el tag sin el prefijo `v`. Una discrepancia informa la versión esperada y la observada; si el binario no puede ejecutarse correctamente, el comando informa ese fallo y no lo confunde con una discrepancia de versión.
- La verificación de la implementación demuestra tres resultados: acepta un asset oficial con versión correcta, rechaza un binario anterior cuyo checksum es válido para ese binario, y rechaza un checksum incorrecto antes de ejecutar. El piloto con `v2.71.1` y `v2.70.1` ya demostró que estos casos son distinguibles (memoria 2585); no sustituye la evidencia de la implementación.

## ¿Qué pasa si no lo hacemos?
La publicación sigue funcionando. La comprobación sigue siendo manual y puede omitirse o ejecutarse contra otro binario o tag. El checksum por sí solo no demuestra que el binario declare la versión esperada: en el piloto, el asset anterior pasó su propio checksum pero no cumplió la aserción de versión.

## Alternativa más barata
Mantener la comprobación manual ya descrita en `skills/gitlab-release/SKILL.md` §6 evita mantener un comando. La vemos repetida en las releases `v2.70.0`, `v2.70.1` y `v2.71.1` (memorias 2526, 2545 y 2582); un comando a demanda automatiza ese paso sin cambiar el flujo de publicación. `scripts/sync_version.sh --check` no lo sustituye: compara el fuente con la release marcada como `latest`, no el binario publicado de un tag explícito.

Normas aplicadas: Constitución §§10, 15, 17 y 18 (pruebas, artefactos, CI/CD y documento HCD único); Playbook HCD §§2–4 y 8 (resultado verificable, aclaración, alcance y evidencia).


## Aclaraciones
- [x] Q1. ¿La aserción se ejecuta a demanda con un tag explícito, o automáticamente en GitHub Actions tras publicar cada tag? → A demanda
- [x] Q2. Además de macOS arm64, ¿qué arquitecturas publicadas de Linux debe verificar el comando a demanda? → Linux amd64 y arm64

## Checklist

- [x] 1. Resolver la descarga del asset y el manifiesto del tag explícito en `scripts/verify-release-version.sh` con `gh release download --repo Sayoner-000/gomemory`, en un directorio temporal limpiado al salir, sin usar `latest` ni el binario del PATH → `go test ./tests/contract -run '^TestVerifyReleaseVersionDownload$' -count=1` comprueba tag obligatorio, origen/archivos exactos y fallo de descarga con un `gh` de prueba.
- [x] 2. Bloquear la extracción y la ejecución ante un SHA-256 ausente, ambiguo, inválido o distinto, usando la única entrada exacta del asset seleccionado en `checksums.txt` → `go test ./tests/contract -run '^TestVerifyReleaseVersionChecksumGate$' -count=1` comprueba que no se invoca `tar` ni se ejecuta el binario en los casos inválidos.
- [x] 3. Afirmar la versión del `mem` extraído del asset verificado invocándolo por ruta y comparando `mem version` con `gomemory <tag sin v>` → `go test ./tests/contract -run '^TestVerifyReleaseVersionAssertion$' -count=1` comprueba éxito exacto, rechazo del binario anterior con su SHA-256 válido y diagnóstico distinto si `mem version` termina con error.
- [x] 4. Contrastar el comando con los assets oficiales en macOS arm64 → `GOMEMORY_TEST_LIVE_RELEASE=1 go test ./tests/contract -run '^TestVerifyReleaseVersionPublishedAssets$' -count=1 -v` ejecuta la ruta oficial para `v2.71.1` y usa una sustitución de descarga solo en el test para entregar el archivo `v2.70.1` con su manifiesto, y luego con el de `v2.71.1`. La salida muestra éxito, discrepancia de versión y rechazo de checksum, respectivamente; la suite ordinaria no accede a la red. Sin rojo propio: contraste externo del comportamiento ya implementado con rojo en 1–3.
- [x] 5. Documentar la invocación a demanda en `docs/release_gomemory_notes.md` §5 → comprobar que la guía muestra `bash scripts/verify-release-version.sh "$version"`, los requisitos de macOS arm64 y Linux amd64/arm64, qué verifica y que se mantienen las comprobaciones de los demás paquetes y la prueba funcional de la release. Sin rojo: inspección del texto.
- [x] 6. Ejecutar la regresión completa de Go y el análisis estático, junto con la validación sintáctica del comando y del diff → `bash -n scripts/verify-release-version.sh && git diff --check && go vet ./... && go test ./... -count=1`. Sin rojo propio: regresión final.

- [x] 7. Seleccionar y verificar el asset nativo de macOS arm64, Linux amd64 o Linux arm64 según `uname`, sin descargar en hosts no admitidos → `go test ./tests/contract -run '^TestVerifyReleaseVersionPlatform$' -count=1` comprueba la matriz de descargas, el uso de `sha256sum` en Linux y que se conserva la comprobación en macOS.
- [x] 8. Contrastar el comando con el asset oficial en Linux amd64 y arm64 → observar ambas ejecuciones de `bash scripts/verify-release-version.sh v2.71.1` en Linux, con checksum válido y `gomemory 2.71.1`; se admite Docker con assets oficiales descargados en el host y entregados al contenedor por un doble de descarga. Un entorno emulado debe indicarse. Sin rojo propio: contraste externo de la selección ya cubierta por la tarea 7.

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-11 22:10 -05:00 · tarea 1 · rojo observado · caducada · `go test ./tests/contract -run '^TestVerifyReleaseVersionDownload$' -count=1` (salida 1)
      --- FAIL: TestVerifyReleaseVersionDownload (0.01s)
          verify_release_version_test.go:58: argumentos []: exit=127, bash: /Users/josegomezj/home/rcw/gomemory/scripts/verify-release-version.sh: No such file or directory
      FAIL
      FAIL	mem/tests/contract	0.344s
      FAIL
- 2026-12-11 22:10 -05:00 · tarea 1 · verde · caducada · `go test ./tests/contract -run '^TestVerifyReleaseVersionDownload$' -count=1` (salida 0)
      ok  	mem/tests/contract	0.373s
- 2026-12-11 22:10 -05:00 · tarea 2 · rojo observado · caducada · `go test ./tests/contract -run '^TestVerifyReleaseVersionChecksumGate$' -count=1` (salida 1)
      --- FAIL: TestVerifyReleaseVersionChecksumGate (0.20s)
          --- FAIL: TestVerifyReleaseVersionChecksumGate/missing-entry (0.13s)
              verify_release_version_test.go:110: checksum rechazado sin diagnóstico: exit=0, 
          --- FAIL: TestVerifyReleaseVersionChecksumGate/ambiguous (0.02s)
              verify_release_version_test.go:110: checksum rechazado sin diagnóstico: exit=0, 
          --- FAIL: TestVerifyReleaseVersionChecksumGate/invalid (0.02s)
              verify_release_version_test.go:110: checksum rechazado sin diagnóstico: exit=0, 
          --- FAIL: TestVerifyReleaseVersionChecksumGate/mismatch (0.02s)
              verify_release_version_test.go:110: checksum rechazado sin diagnóstico: exit=0, 
      FAIL
      FAIL	mem/tests/contract	0.474s
      FAIL
- 2026-12-11 22:10 -05:00 · tarea 2 · verde · caducada · `go test ./tests/contract -run '^TestVerifyReleaseVersionChecksumGate$' -count=1` (salida 0)
      ok  	mem/tests/contract	0.395s
- 2026-12-11 22:11 -05:00 · tarea 3 · rojo observado · caducada · `go test ./tests/contract -run '^TestVerifyReleaseVersionAssertion$' -count=1` (salida 1)
      --- FAIL: TestVerifyReleaseVersionAssertion (0.20s)
          --- FAIL: TestVerifyReleaseVersionAssertion/match (0.10s)
              verify_release_version_test.go:166: exit=0, esperado 0 con "gomemory 2.71.1"; salida: mem_darwin_arm64.tar.gz: OK
          --- FAIL: TestVerifyReleaseVersionAssertion/older-valid-checksum (0.03s)
              verify_release_version_test.go:166: exit=0, esperado 3 con "esperada [gomemory 2.71.1]; observada [gomemory 2.70.1]"; salida: mem_darwin_arm64.tar.gz: OK
          --- FAIL: TestVerifyReleaseVersionAssertion/extra-output (0.03s)
              verify_release_version_test.go:166: exit=0, esperado 3 con "observada [gomemory 2.71.1 extra]"; salida: mem_darwin_arm64.tar.gz: OK
          --- FAIL: TestVerifyReleaseVersionAssertion/nonzero (0.03s)
              verify_release_version_test.go:166: exit=0, esperado 4 con "mem version terminó con código 7"; salida: mem_darwin_arm64.tar.gz: OK
      FAIL
      FAIL	mem/tests/contract	0.448s
      FAIL
- 2026-12-11 22:11 -05:00 · tarea 3 · verde · caducada · `go test ./tests/contract -run '^TestVerifyReleaseVersionAssertion$' -count=1` (salida 0)
      ok  	mem/tests/contract	0.883s
- 2026-12-11 22:12 -05:00 · tarea 4 · verde · caducada · `GOMEMORY_TEST_LIVE_RELEASE=1 go test ./tests/contract -run '^TestVerifyReleaseVersionPublishedAssets$' -count=1 -v` (salida 0)
      === RUN   TestVerifyReleaseVersionPublishedAssets
          verify_release_version_test.go:180: asset oficial v2.71.1: exit=0
              mem_darwin_arm64.tar.gz: OK
              v2.71.1: gomemory 2.71.1
      === RUN   TestVerifyReleaseVersionPublishedAssets/older-valid-checksum
          verify_release_version_test.go:211: exit=3
              mem_darwin_arm64.tar.gz: OK
              Versión incorrecta para v2.71.1: esperada [gomemory 2.71.1]; observada [gomemory 2.70.1].
      === RUN   TestVerifyReleaseVersionPublishedAssets/wrong-checksum
          verify_release_version_test.go:211: exit=2
              mem_darwin_arm64.tar.gz: FAILED
              shasum: WARNING: 1 computed checksum did NOT match
              SHA-256 incorrecto o no verificable para mem_darwin_arm64.tar.gz (v2.71.1).
      --- PASS: TestVerifyReleaseVersionPublishedAssets (4.71s)
          --- PASS: TestVerifyReleaseVersionPublishedAssets/older-valid-checksum (0.45s)
          --- PASS: TestVerifyReleaseVersionPublishedAssets/wrong-checksum (0.05s)
      PASS
      ok  	mem/tests/contract	4.961s
- 2026-12-11 22:12 -05:00 · tarea 5 · manual · caducada
      Inspeccioné el diff de docs/release_gomemory_notes.md §5: declara macOS arm64 y requisitos, muestra bash scripts/verify-release-version.sh "$version", indica SHA-256 previo y versión esperada/observada, y conserva SHA-256 de los cinco paquetes, verificación de versión de otras plataformas y prueba funcional.
- 2026-12-11 22:12 -05:00 · tarea 6 · verde · caducada · `bash -n scripts/verify-release-version.sh && git diff --check && go vet ./... && go test ./... -count=1` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	8.294s
      ok  	mem/adapters/secondary/hostbind	0.302s
      ok  	mem/adapters/secondary/i18n	0.258s
      ok  	mem/adapters/secondary/launcher	0.550s
      ok  	mem/adapters/secondary/persistence	29.987s
      ok  	mem/adapters/secondary/release	0.549s
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	0.220s
      ok  	mem/adapters/secondary/speckit	0.140s
      ok  	mem/adapters/secondary/tokens	0.123s
      ok  	mem/adapters/secondary/usage	0.251s
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	56.895s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	0.240s
      ok  	mem/domain/i18n	0.147s
      ok  	mem/infrastructure	2.079s
      ok  	mem/tests/contract	100.367s
      ok  	mem/tests/integration	54.641s
      ?   	mem/version	[no test files]
- 2026-12-11 22:14 -05:00 · tarea 1 · verde · caducada · `go test ./tests/contract -run '^TestVerifyReleaseVersionDownload$' -count=1` (salida 0)
      ok  	mem/tests/contract	0.454s
- 2026-12-11 22:14 -05:00 · tarea 2 · verde · caducada · `go test ./tests/contract -run '^TestVerifyReleaseVersionChecksumGate$' -count=1` (salida 0)
      ok  	mem/tests/contract	0.363s
- 2026-12-11 22:14 -05:00 · tarea 3 · verde · caducada · `go test ./tests/contract -run '^TestVerifyReleaseVersionAssertion$' -count=1` (salida 0)
      ok  	mem/tests/contract	0.748s
- 2026-12-11 22:14 -05:00 · tarea 4 · verde · caducada · `GOMEMORY_TEST_LIVE_RELEASE=1 go test ./tests/contract -run '^TestVerifyReleaseVersionPublishedAssets$' -count=1 -v` (salida 0)
      === RUN   TestVerifyReleaseVersionPublishedAssets
          verify_release_version_test.go:180: asset oficial v2.71.1: exit=0
              mem_darwin_arm64.tar.gz: OK
              v2.71.1: gomemory 2.71.1
      === RUN   TestVerifyReleaseVersionPublishedAssets/older-valid-checksum
          verify_release_version_test.go:211: exit=3
              mem_darwin_arm64.tar.gz: OK
              Versión incorrecta para v2.71.1: esperada [gomemory 2.71.1]; observada [gomemory 2.70.1].
      === RUN   TestVerifyReleaseVersionPublishedAssets/wrong-checksum
          verify_release_version_test.go:211: exit=2
              mem_darwin_arm64.tar.gz: FAILED
              shasum: WARNING: 1 computed checksum did NOT match
              SHA-256 incorrecto o no verificable para mem_darwin_arm64.tar.gz (v2.71.1).
      --- PASS: TestVerifyReleaseVersionPublishedAssets (7.29s)
          --- PASS: TestVerifyReleaseVersionPublishedAssets/older-valid-checksum (0.45s)
          --- PASS: TestVerifyReleaseVersionPublishedAssets/wrong-checksum (0.05s)
      PASS
      ok  	mem/tests/contract	7.517s
- 2026-12-11 22:18 -05:00 · tarea 7 · rojo observado · caducada · `go test ./tests/contract -run '^TestVerifyReleaseVersionPlatform$' -count=1` (salida 1)
      --- FAIL: TestVerifyReleaseVersionPlatform (0.93s)
          --- FAIL: TestVerifyReleaseVersionPlatform/Linux/x86_64 (0.09s)
              verify_release_version_test.go:223: asset/verificador inesperado: exit=2, "No se pudo verificar el SHA-256 de mem_darwin_arm64.tar.gz para v2.71.1: falta el asset o una entrada única válida.\n", traza="mem_darwin_arm64.tar.gz\n", err=<nil>
          --- FAIL: TestVerifyReleaseVersionPlatform/Linux/aarch64 (0.09s)
              verify_release_version_test.go:223: asset/verificador inesperado: exit=2, "No se pudo verificar el SHA-256 de mem_darwin_arm64.tar.gz para v2.71.1: falta el asset o una entrada única válida.\n", traza="mem_darwin_arm64.tar.gz\n", err=<nil>
          --- FAIL: TestVerifyReleaseVersionPlatform/Darwin/x86_64 (0.19s)
              verify_release_version_test.go:218: host no soportado con descarga o sin diagnóstico: exit=2, "SHA-256 incorrecto o no verificable para mem_darwin_arm64.tar.gz (v2.71.1).\n", traza="mem_darwin_arm64.tar.gz\nshasum -a 256 -c -\n", err=<nil>
          --- FAIL: TestVerifyReleaseVersionPlatform/Linux/riscv64 (0.17s)
              verify_release_version_test.go:218: host no soportado con descarga o sin diagnóstico: exit=2, "SHA-256 incorrecto o no verificable para mem_darwin_arm64.tar.gz (v2.71.1).\n", traza="mem_darwin_arm64.tar.gz\nshasum -a 256 -c -\n", err=<nil>
          --- FAIL: TestVerifyReleaseVersionPlatform/FreeBSD/arm64 (0.17s)
              verify_release_version_test.go:218: host no soportado con descarga o sin diagnóstico: exit=2, "SHA-256 incorrecto o no verificable para mem_darwin_arm64.tar.gz (v2.71.1).\n", traza="mem_darwin_arm64.tar.gz\nshasum -a 256 -c -\n", err=<nil>
      FAIL
      FAIL	mem/tests/contract	1.172s
      FAIL
- 2026-12-11 22:19 -05:00 · tarea 7 · verde · caducada · `go test ./tests/contract -run '^TestVerifyReleaseVersionPlatform$' -count=1` (salida 0)
      ok  	mem/tests/contract	1.280s
- 2026-12-11 22:20 -05:00 · tarea 8 · verde · caducada · `set -eu
d=$(mktemp -d "${TMPDIR:-/tmp}/gomemory-linux-check.XXXXXX")
trap 'rm -rf "$d"' EXIT
gh release download v2.71.1 --repo Sayoner-000/gomemory --pattern mem_linux_amd64.tar.gz --pattern mem_linux_arm64.tar.gz --pattern checksums.txt --dir "$d"
for arch in arm64 amd64; do
  docker run --rm --network none --cap-drop ALL --security-opt no-new-privileges --platform "linux/$arch" -e "EXPECTED_ASSET=mem_linux_${arch}.tar.gz" --mount "type=bind,source=$d,target=/assets,readonly" --mount "type=bind,source=$PWD/scripts/verify-release-version.sh,target=/verify-release-version.sh,readonly" debian:stable-slim bash -ec 'd=$(mktemp -d)
printf '\''%s\n'\'' '\''#!/bin/bash'\'' '\''set -eu'\'' '\''[[ $# = 9 && $1 = release && $2 = download && $3 = v2.71.1 && $4 = --repo && $5 = Sayoner-000/gomemory && $6 = --pattern && $7 = "$EXPECTED_ASSET" && $8 = --pattern && $9 = checksums.txt ]]'\'' '\''cp -- "/assets/$7" /assets/checksums.txt .'\'' > "$d/gh"
chmod 700 "$d/gh"
printf '\''Host: %s\n'\'' "$(uname -sm)"
out=$(PATH="$d:$PATH" bash /verify-release-version.sh v2.71.1)
printf '\''%s\n'\'' "$out"
[[ $out == *"$EXPECTED_ASSET: OK"* && $out == *"v2.71.1: gomemory 2.71.1"* ]]'
done` (salida 0)
      Host: Linux aarch64
      mem_linux_arm64.tar.gz: OK
      v2.71.1: gomemory 2.71.1
      Host: Linux x86_64
      mem_linux_amd64.tar.gz: OK
      v2.71.1: gomemory 2.71.1
- 2026-12-11 22:20 -05:00 · tarea 5 · manual · vigente
      Inspeccioné el diff de docs/release_gomemory_notes.md §5: una invocación con tag explícito, matriz macOS arm64/Linux amd64/Linux arm64 y verificadores shasum/sha256sum; se conservan los checksums de todos los paquetes y la prueba funcional.
- 2026-12-11 22:20 -05:00 · tarea 1 · verde · vigente · `go test ./tests/contract -run '^TestVerifyReleaseVersionDownload$' -count=1` (salida 0)
      ok  	mem/tests/contract	0.425s
- 2026-12-11 22:20 -05:00 · tarea 2 · verde · vigente · `go test ./tests/contract -run '^TestVerifyReleaseVersionChecksumGate$' -count=1` (salida 0)
      ok  	mem/tests/contract	0.435s
- 2026-12-11 22:20 -05:00 · tarea 3 · verde · vigente · `go test ./tests/contract -run '^TestVerifyReleaseVersionAssertion$' -count=1` (salida 0)
      ok  	mem/tests/contract	0.898s
- 2026-12-11 22:20 -05:00 · tarea 4 · verde · vigente · `GOMEMORY_TEST_LIVE_RELEASE=1 go test ./tests/contract -run '^TestVerifyReleaseVersionPublishedAssets$' -count=1 -v` (salida 0)
      === RUN   TestVerifyReleaseVersionPublishedAssets
          verify_release_version_test.go:235: asset oficial v2.71.1: exit=0
              mem_darwin_arm64.tar.gz: OK
              v2.71.1: gomemory 2.71.1
      === RUN   TestVerifyReleaseVersionPublishedAssets/older-valid-checksum
          verify_release_version_test.go:266: exit=3
              mem_darwin_arm64.tar.gz: OK
              Versión incorrecta para v2.71.1: esperada [gomemory 2.71.1]; observada [gomemory 2.70.1].
      === RUN   TestVerifyReleaseVersionPublishedAssets/wrong-checksum
          verify_release_version_test.go:266: exit=2
              mem_darwin_arm64.tar.gz: FAILED
              shasum: WARNING: 1 computed checksum did NOT match
              SHA-256 incorrecto o no verificable para mem_darwin_arm64.tar.gz (v2.71.1).
      --- PASS: TestVerifyReleaseVersionPublishedAssets (4.65s)
          --- PASS: TestVerifyReleaseVersionPublishedAssets/older-valid-checksum (0.46s)
          --- PASS: TestVerifyReleaseVersionPublishedAssets/wrong-checksum (0.06s)
      PASS
      ok  	mem/tests/contract	4.881s
- 2026-12-11 22:20 -05:00 · tarea 6 · verde · vigente · `bash -n scripts/verify-release-version.sh && git diff --check && go vet ./... && go test ./... -count=1` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	8.094s
      ok  	mem/adapters/secondary/hostbind	0.295s
      ok  	mem/adapters/secondary/i18n	0.131s
      ok  	mem/adapters/secondary/launcher	0.551s
      ok  	mem/adapters/secondary/persistence	29.268s
      ok  	mem/adapters/secondary/release	0.557s
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	0.171s
      ok  	mem/adapters/secondary/speckit	0.135s
      ok  	mem/adapters/secondary/tokens	0.137s
      ok  	mem/adapters/secondary/usage	0.130s
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	57.507s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	0.252s
      ok  	mem/domain/i18n	0.125s
      ok  	mem/infrastructure	1.618s
      ok  	mem/tests/contract	108.226s
      ok  	mem/tests/integration	55.620s
      ?   	mem/version	[no test files]
- 2026-12-11 22:22 -05:00 · tarea 7 · verde · vigente · `go test ./tests/contract -run '^TestVerifyReleaseVersionPlatform$' -count=1` (salida 0)
      ok  	mem/tests/contract	2.244s
- 2026-12-11 22:22 -05:00 · tarea 8 · verde · vigente · `set -eu
d=$(mktemp -d "${TMPDIR:-/tmp}/gomemory-linux-check.XXXXXX")
trap 'rm -rf "$d"' EXIT
gh release download v2.71.1 --repo Sayoner-000/gomemory --pattern mem_linux_amd64.tar.gz --pattern mem_linux_arm64.tar.gz --pattern checksums.txt --dir "$d"
for arch in arm64 amd64; do
  docker run --rm --network none --cap-drop ALL --security-opt no-new-privileges --platform "linux/$arch" -e "EXPECTED_ASSET=mem_linux_${arch}.tar.gz" --mount "type=bind,source=$d,target=/assets,readonly" --mount "type=bind,source=$PWD/scripts/verify-release-version.sh,target=/verify-release-version.sh,readonly" debian:stable-slim bash -ec 'd=$(mktemp -d)
printf '\''%s\n'\'' '\''#!/bin/bash'\'' '\''set -eu'\'' '\''[[ $# = 9 && $1 = release && $2 = download && $3 = v2.71.1 && $4 = --repo && $5 = Sayoner-000/gomemory && $6 = --pattern && $7 = "$EXPECTED_ASSET" && $8 = --pattern && $9 = checksums.txt ]]'\'' '\''cp -- "/assets/$7" /assets/checksums.txt .'\'' > "$d/gh"
chmod 700 "$d/gh"
printf '\''Host: %s\n'\'' "$(uname -sm)"
out=$(PATH="$d:$PATH" bash /verify-release-version.sh v2.71.1)
printf '\''%s\n'\'' "$out"
[[ $out == *"$EXPECTED_ASSET: OK"* && $out == *"v2.71.1: gomemory 2.71.1"* ]]'
done` (salida 0)
      Host: Linux aarch64
      mem_linux_arm64.tar.gz: OK
      v2.71.1: gomemory 2.71.1
      Host: Linux x86_64
      mem_linux_amd64.tar.gz: OK
      v2.71.1: gomemory 2.71.1

## Siguiente
Cerrada con aprobación sobre la revisión 60b058c80eea.
