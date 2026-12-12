package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func nativeReleaseVersionAsset(t *testing.T) string {
	t.Helper()
	switch runtime.GOOS + "/" + runtime.GOARCH {
	case "darwin/arm64", "linux/amd64", "linux/arm64":
		return fmt.Sprintf("mem_%s_%s.tar.gz", runtime.GOOS, runtime.GOARCH)
	default:
		t.Skip("host fuera de la matriz del verificador de releases")
		return ""
	}
}

// El doble copia bytes al directorio que usa el comando. No reemplaza tar ni SHA-256.
const fixtureReleaseDownload = `#!/bin/sh
set -e
cp "$RELEASE_ASSET" "${7:?falta patrón de asset}" && cp "$RELEASE_CHECKSUMS" checksums.txt
`

func runReleaseVersion(t *testing.T, env []string, args ...string) (string, int) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("comprobación del script Bash en Unix")
	}
	script, err := filepath.Abs("../../scripts/verify-release-version.sh")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", append([]string{script}, args...)...)
	cmd.Dir = t.TempDir()
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.CombinedOutput()
	if err == nil {
		return string(out), 0
	}
	if exit, ok := err.(*exec.ExitError); ok {
		return string(out), exit.ExitCode()
	}
	t.Fatal(err)
	return "", -1
}

func writeReleaseVersionFile(t *testing.T, path, contents string, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, []byte(contents), mode); err != nil {
		t.Fatal(err)
	}
}

func TestVerifyReleaseVersionDownload(t *testing.T) {
	releaseVersionAsset := nativeReleaseVersionAsset(t)
	bin, scratch := t.TempDir(), t.TempDir()
	log := filepath.Join(t.TempDir(), "gh.log")
	writeReleaseVersionFile(t, filepath.Join(bin, "gh"), `#!/bin/sh
printf '%s\n' "$PWD" "$@" > "$GH_LOG"
exit 42
`, 0700)
	env := []string{"PATH=" + bin + string(os.PathListSeparator) + os.Getenv("PATH"), "TMPDIR=" + scratch, "GH_LOG=" + log}
	for _, args := range [][]string{nil, {"latest"}, {"--help"}, {"v2.71.1", "extra"}} {
		out, code := runReleaseVersion(t, env, args...)
		if code == 0 || !strings.Contains(out, "Uso:") {
			t.Fatalf("argumentos %q: exit=%d, %s", args, code, out)
		}
		if _, err := os.Stat(log); !os.IsNotExist(err) {
			t.Fatalf("argumentos %q llegaron a gh: %v", args, err)
		}
	}
	out, code := runReleaseVersion(t, env, "v2.71.1")
	if code == 0 || !strings.Contains(out, "descargar") || !strings.Contains(out, "v2.71.1") {
		t.Fatalf("fallo de descarga sin diagnóstico: exit=%d, %s", code, out)
	}
	data, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	dir, args, _ := strings.Cut(string(data), "\n")
	want := "release\ndownload\nv2.71.1\n--repo\nSayoner-000/gomemory\n--pattern\n" + releaseVersionAsset + "\n--pattern\nchecksums.txt\n"
	if args != want {
		t.Fatalf("descarga inesperada: %q", args)
	}
	entries, err := os.ReadDir(scratch)
	if err != nil || len(entries) != 0 {
		t.Fatalf("temporales sin limpiar (%s): %v, %v", dir, entries, err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("directorio de descarga sigue presente: %s (%v)", dir, err)
	}
}

func TestVerifyReleaseVersionChecksumGate(t *testing.T) {
	releaseVersionAsset := nativeReleaseVersionAsset(t)
	bin, fixture := t.TempDir(), t.TempDir()
	asset, manifest := filepath.Join(fixture, "asset"), filepath.Join(fixture, "checksums.txt")
	marker := filepath.Join(fixture, "tar-used")
	writeReleaseVersionFile(t, asset, "bytes del archivo", 0600)
	writeReleaseVersionFile(t, filepath.Join(bin, "gh"), fixtureReleaseDownload, 0700)
	writeReleaseVersionFile(t, filepath.Join(bin, "tar"), "#!/bin/sh\n: > \"$TAR_MARKER\"\nexit 91\n", 0700)
	env := []string{"PATH=" + bin + string(os.PathListSeparator) + os.Getenv("PATH"), "RELEASE_ASSET=" + asset, "RELEASE_CHECKSUMS=" + manifest, "TAR_MARKER=" + marker}
	wrong := strings.Repeat("0", 64) + "  " + releaseVersionAsset + "\n"
	for _, tc := range []struct{ name, manifest string }{
		{"missing-entry", strings.Repeat("0", 64) + "  other.tar.gz\n"},
		{"ambiguous", wrong + wrong},
		{"invalid", "not-sha256  " + releaseVersionAsset + "\n"},
		{"mismatch", wrong},
	} {
		t.Run(tc.name, func(t *testing.T) {
			writeReleaseVersionFile(t, manifest, tc.manifest, 0600)
			out, code := runReleaseVersion(t, env, "v2.71.1")
			if code != 2 || !strings.Contains(out, "SHA-256") {
				t.Fatalf("checksum rechazado sin diagnóstico: exit=%d, %s", code, out)
			}
			if _, err := os.Stat(marker); !os.IsNotExist(err) {
				t.Fatalf("se alcanzó tar con checksum inválido: %v", err)
			}
		})
	}
}

func makeReleaseVersionFixture(t *testing.T, releaseVersionAsset, body string) (string, string) {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&tar.Header{Name: "mem", Mode: 0755, Size: int64(len(body))}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write([]byte(body)); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	fixture := t.TempDir()
	asset, manifest := filepath.Join(fixture, releaseVersionAsset), filepath.Join(fixture, "checksums.txt")
	writeReleaseVersionFile(t, asset, buf.String(), 0600)
	writeReleaseVersionFile(t, manifest, fmt.Sprintf("%x  %s\n", sha256.Sum256(buf.Bytes()), releaseVersionAsset), 0600)
	return asset, manifest
}

func TestVerifyReleaseVersionAssertion(t *testing.T) {
	releaseVersionAsset := nativeReleaseVersionAsset(t)
	bin := t.TempDir()
	writeReleaseVersionFile(t, filepath.Join(bin, "gh"), fixtureReleaseDownload, 0700)
	for _, tc := range []struct {
		name, program string
		code          int
		want          string
	}{
		{"match", "printf 'gomemory 2.71.1\\n'", 0, "gomemory 2.71.1"},
		{"older-valid-checksum", "printf 'gomemory 2.70.1\\n'", 3, "esperada [gomemory 2.71.1]; observada [gomemory 2.70.1]"},
		{"extra-output", "printf 'gomemory 2.71.1 extra\\n'", 3, "observada [gomemory 2.71.1 extra]"},
		{"nonzero", "printf 'gomemory 2.71.1\\n'; exit 7", 4, "mem version terminó con código 7"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			asset, manifest := makeReleaseVersionFixture(t, releaseVersionAsset, "#!/bin/sh\n[ \"$#\" -eq 1 ] && [ \"$1\" = version ] || exit 99\n"+tc.program+"\n")
			env := []string{"PATH=" + bin + string(os.PathListSeparator) + os.Getenv("PATH"), "RELEASE_ASSET=" + asset, "RELEASE_CHECKSUMS=" + manifest}
			out, code := runReleaseVersion(t, env, "v2.71.1")
			if code != tc.code || !strings.Contains(out, tc.want) || !strings.Contains(out, releaseVersionAsset+": OK") {
				t.Fatalf("exit=%d, esperado %d con %q; salida: %s", code, tc.code, tc.want, out)
			}
		})
	}
}

func TestVerifyReleaseVersionPlatform(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("comprobación del script Bash en Unix")
	}
	for _, tc := range []struct{ os, arch, asset, sha string }{
		{"Darwin", "arm64", "mem_darwin_arm64.tar.gz", "shasum -a 256 -c -"},
		{"Linux", "x86_64", "mem_linux_amd64.tar.gz", "sha256sum -c -"},
		{"Linux", "aarch64", "mem_linux_arm64.tar.gz", "sha256sum -c -"},
		{"Darwin", "x86_64", "", ""},
		{"Linux", "riscv64", "", ""},
		{"FreeBSD", "arm64", "", ""},
	} {
		t.Run(tc.os+"/"+tc.arch, func(t *testing.T) {
			bin := t.TempDir()
			trace := filepath.Join(t.TempDir(), "trace")
			writeReleaseVersionFile(t, filepath.Join(bin, "uname"), `#!/bin/sh
case "$1" in
  -s) printf '%s\n' "$FAKE_OS" ;;
  -m) printf '%s\n' "$FAKE_ARCH" ;;
  *) exit 97 ;;
esac
`, 0700)
			writeReleaseVersionFile(t, filepath.Join(bin, "gh"), fixtureReleaseDownload+"\nprintf '%s\\n' \"$7\" >> \"$TRACE\"\n", 0700)
			for _, tool := range []string{"sha256sum", "shasum"} {
				writeReleaseVersionFile(t, filepath.Join(bin, tool), "#!/bin/sh\nprintf '%s %s\\n' "+tool+" \"$*\" >> \"$TRACE\"\nexit 27\n", 0700)
			}
			fixtureAsset := tc.asset
			if fixtureAsset == "" {
				fixtureAsset = "mem_darwin_arm64.tar.gz"
			}
			asset, manifest := makeReleaseVersionFixture(t, fixtureAsset, "#!/bin/sh\nexit 99\n")
			env := []string{"PATH=" + bin + string(os.PathListSeparator) + os.Getenv("PATH"), "FAKE_OS=" + tc.os, "FAKE_ARCH=" + tc.arch, "TRACE=" + trace, "RELEASE_ASSET=" + asset, "RELEASE_CHECKSUMS=" + manifest}
			out, code := runReleaseVersion(t, env, "v2.71.1")
			data, err := os.ReadFile(trace)
			if tc.asset == "" {
				if code != 1 || !strings.Contains(out, "no compatible") || !os.IsNotExist(err) {
					t.Fatalf("host no soportado con descarga o sin diagnóstico: exit=%d, %q, traza=%q, err=%v", code, out, data, err)
				}
				return
			}
			if code != 2 || err != nil || string(data) != tc.asset+"\n"+tc.sha+"\n" {
				t.Fatalf("asset/verificador inesperado: exit=%d, %q, traza=%q, err=%v", code, out, data, err)
			}
		})
	}
}

func TestVerifyReleaseVersionPublishedAssets(t *testing.T) {
	if os.Getenv("GOMEMORY_TEST_LIVE_RELEASE") != "1" {
		t.Skip("contraste de red optativo; usar GOMEMORY_TEST_LIVE_RELEASE=1")
	}
	releaseVersionAsset := nativeReleaseVersionAsset(t)
	out, code := runReleaseVersion(t, nil, "v2.71.1")
	t.Logf("asset oficial v2.71.1: exit=%d\n%s", code, out)
	if code != 0 || !strings.Contains(out, releaseVersionAsset+": OK") || !strings.Contains(out, "v2.71.1: gomemory 2.71.1") {
		t.Fatal("el comando no verificó el asset oficial de v2.71.1")
	}

	download := func(tag string, patterns ...string) string {
		t.Helper()
		dir := t.TempDir()
		args := []string{"release", "download", tag, "--repo", "Sayoner-000/gomemory", "--dir", dir}
		for _, pattern := range patterns {
			args = append(args, "--pattern", pattern)
		}
		if result, err := exec.Command("gh", args...).CombinedOutput(); err != nil {
			t.Fatalf("descarga %s: %v\n%s", tag, err, result)
		}
		return dir
	}
	old := download("v2.70.1", releaseVersionAsset, "checksums.txt")
	current := download("v2.71.1", "checksums.txt")
	bin := t.TempDir()
	writeReleaseVersionFile(t, filepath.Join(bin, "gh"), fixtureReleaseDownload, 0700)
	for _, tc := range []struct {
		name, manifest, want string
		code                 int
	}{
		{"older-valid-checksum", old, "esperada [gomemory 2.71.1]; observada [gomemory 2.70.1]", 3},
		{"wrong-checksum", current, "SHA-256 incorrecto", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := []string{"PATH=" + bin + string(os.PathListSeparator) + os.Getenv("PATH"), "RELEASE_ASSET=" + filepath.Join(old, releaseVersionAsset), "RELEASE_CHECKSUMS=" + filepath.Join(tc.manifest, "checksums.txt")}
			out, code := runReleaseVersion(t, env, "v2.71.1")
			t.Logf("exit=%d\n%s", code, out)
			if code != tc.code || !strings.Contains(out, tc.want) {
				t.Fatalf("se esperaba exit=%d y diagnóstico %q", tc.code, tc.want)
			}
		})
	}
}
