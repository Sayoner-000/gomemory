package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"mem/adapters/primary/console"
)

func skipOnWindows(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("las copias simuladas son scripts de shell")
	}
}

// fakeMem escribe en path un ejecutable que responde a `version` con out.
func fakeMem(t *testing.T, path, out string) {
	t.Helper()
	script := "#!/bin/sh\nif [ \"$1\" = version ]; then printf '%s\\n' '" + out + "'; fi\n"
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
}

func globalFake(t *testing.T) string {
	t.Helper()
	g := filepath.Join(t.TempDir(), memBinaryName())
	fakeMem(t, g, "gomemory 2.26.4")
	return g
}

// FR-003: una copia de gomemory distinta del global se retira.
func TestRetireLocalCopy_CopiaDeGomemory(t *testing.T) {
	skipOnWindows(t)
	root := t.TempDir()
	fakeMem(t, filepath.Join(root, memBinaryName()), "gomemory 2.8.0")

	got, retired, err := retireLocalCopy(root, globalFake(t))
	if err != nil || !retired {
		t.Fatalf("debía retirarse: retired=%v err=%v", retired, err)
	}
	if got.Version != "2.8.0" {
		t.Errorf("versión retirada = %q; quiero 2.8.0", got.Version)
	}
	if _, err := os.Stat(filepath.Join(root, memBinaryName())); !os.IsNotExist(err) {
		t.Fatal("la copia sigue en disco")
	}
}

// FR-003: nada que no sea una copia verificada de gomemory se toca.
func TestRetireLocalCopy_NoTocaLoAjeno(t *testing.T) {
	skipOnWindows(t)
	global := globalFake(t)

	cases := map[string]func(t *testing.T, path string){
		"script propio": func(t *testing.T, path string) { fakeMem(t, path, "hola") },
		"versión sin semver": func(t *testing.T, path string) {
			fakeMem(t, path, "gomemory dev")
		},
		"enlace simbólico al global": func(t *testing.T, path string) {
			if err := os.Symlink(global, path); err != nil {
				t.Fatal(err)
			}
		},
		"directorio": func(t *testing.T, path string) {
			if err := os.Mkdir(path, 0o755); err != nil {
				t.Fatal(err)
			}
		},
		"mismo archivo que el global": func(t *testing.T, path string) {
			if err := os.Link(global, path); err != nil {
				t.Fatal(err)
			}
		},
	}
	for name, mk := range cases {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, memBinaryName())
			mk(t, path)
			if _, retired, _ := retireLocalCopy(root, global); retired {
				t.Fatal("no debía retirarse")
			}
			if _, err := os.Lstat(path); err != nil {
				t.Fatalf("el archivo desapareció: %v", err)
			}
		})
	}
}

func TestRetireLocalCopy_SinGlobalNoRetira(t *testing.T) {
	skipOnWindows(t)
	root := t.TempDir()
	fakeMem(t, filepath.Join(root, memBinaryName()), "gomemory 2.8.0")
	if _, retired, _ := retireLocalCopy(root, ""); retired {
		t.Fatal("sin global, la copia es la instalación legítima (FR-002)")
	}
}

func TestRetireLocalCopy_SinCopiaNoHaceNada(t *testing.T) {
	if _, retired, err := retireLocalCopy(t.TempDir(), "/no/importa"); retired || err != nil {
		t.Fatalf("sin copia: retired=%v err=%v", retired, err)
	}
}

// R2: un ejecutable que no responde no bloquea; se deja como está.
func TestRetireLocalCopy_TiempoLimite(t *testing.T) {
	skipOnWindows(t)
	root := t.TempDir()
	path := filepath.Join(root, memBinaryName())
	if err := os.WriteFile(path, []byte("#!/bin/sh\nexec sleep 30\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	_, retired, _ := retireLocalCopy(root, globalFake(t))
	if retired {
		t.Fatal("un ejecutable que no responde no se identifica como gomemory")
	}
	if d := time.Since(start); d > localCopyVersionTimeout+2*time.Second {
		t.Fatalf("la identificación tardó %v; el límite es %v", d, localCopyVersionTimeout)
	}
}

// FR-004a y FR-015: el paso Binario del resumen de install refleja la
// retirada, y un fallo al retirar es ⚠ con la acción manual.
func TestInstallBinary_PasoDelResumenRefleLaRetirada(t *testing.T) {
	skipOnWindows(t)
	global := globalFake(t)
	t.Setenv("PATH", filepath.Dir(global))

	root := t.TempDir()
	copia := filepath.Join(root, memBinaryName())
	fakeMem(t, copia, "gomemory 2.8.0")
	var res console.StepResult
	captureStdout(t, func() { _, res = installBinary(root, global) })
	if res.Status != console.StepOK || !strings.Contains(res.Detail, "Se retiró "+copia+" (v2.8.0)") {
		t.Fatalf("retirada correcta: %+v", res)
	}

	bloqueado := t.TempDir()
	atascada := filepath.Join(bloqueado, memBinaryName())
	fakeMem(t, atascada, "gomemory 2.8.0")
	if err := os.Chmod(bloqueado, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(bloqueado, 0o755) })
	captureStdout(t, func() { _, res = installBinary(bloqueado, global) })
	if res.Status != console.StepWarn || !strings.Contains(res.Manual, atascada) {
		t.Fatalf("un fallo al retirar debe ser ⚠ con la acción manual: %+v", res)
	}
}

func buildRepoMemBinaryForTest(t *testing.T, ldflags string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), memBinaryName())
	args := []string{"build"}
	if ldflags != "" {
		args = append(args, "-ldflags", ldflags)
	}
	args = append(args, "-o", bin, "./infrastructure")
	cmd := exec.Command("go", args...)
	cmd.Dir = filepath.Join("..", "..", "..")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("compilar mem de prueba: %v\n%s", err, out)
	}
	return bin
}

// HCD-098: un binario de release con -X mem/version.Version se identifica por
// debug/buildinfo sin lanzar un subproceso `<bin> version` (evita el bloqueo
// de arranque en frío en Windows).
func TestIdentifyVersion_HCD098_BuildInfoReleaseSinSubproceso(t *testing.T) {
	bin := buildRepoMemBinaryForTest(t, "-s -w -X mem/version.Version=2.70.1")
	execCalled := false
	v, ok := identifyVersionWith(bin, func(string) (string, bool, bool) {
		execCalled = true
		return "", false, false
	})
	if !ok || v != "2.70.1" {
		t.Fatalf("identificación por buildinfo = (%q, %v); quiero (\"2.70.1\", true)", v, ok)
	}
	if execCalled {
		t.Fatal("no debió lanzar subproceso cuando buildinfo ya trae la versión de release")
	}
}

// HCD-098: un binario Go legítimo de gomemory compilado sin -ldflags ya queda
// verificado como mem/infrastructure por buildinfo; si su primer arranque en
// frío vence el plazo (como en Windows bajo carga), reintenta una vez.
func TestIdentifyVersion_HCD098_BinarioLocalSinLDFlagsReintentaTrasTimeout(t *testing.T) {
	bin := buildRepoMemBinaryForTest(t, "")
	calls := 0
	v, ok := identifyVersionWith(bin, func(string) (string, bool, bool) {
		calls++
		if calls == 1 {
			return "", false, true
		}
		return "2.70.1", true, false
	})
	if !ok || v != "2.70.1" || calls != 2 {
		t.Fatalf("esperaba éxito en el segundo intento: v=%q ok=%v calls=%d", v, ok, calls)
	}

	// Un fallo que no es timeout no se reintenta.
	nonTimeoutCalls := 0
	if _, ok := identifyVersionWith(bin, func(string) (string, bool, bool) {
		nonTimeoutCalls++
		return "", false, false
	}); ok || nonTimeoutCalls != 1 {
		t.Fatalf("fallo sin timeout no debe reintentar: ok=%v calls=%d", ok, nonTimeoutCalls)
	}
}

// HCD-098: un ejecutable ajeno (sin buildinfo de gomemory) nunca se reintenta
// tras un timeout ni se reconoce como copia local.
func TestIdentifyVersion_HCD098_AjenoNuncaReintentaNiSeReconoce(t *testing.T) {
	ajeno := filepath.Join(t.TempDir(), memBinaryName())
	if err := os.WriteFile(ajeno, []byte("no es un binario de gomemory\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	calls := 0
	if v, ok := identifyVersionWith(ajeno, func(string) (string, bool, bool) {
		calls++
		return "", false, true
	}); ok || v != "" || calls != 1 {
		t.Fatalf("ejecutable ajeno: v=%q ok=%v calls=%d; quiero (\"\", false, 1)", v, ok, calls)
	}
}

func TestIdentifyVersion_HCD098_ParseVersionFromLDFlags(t *testing.T) {
	cases := []struct {
		flags string
		want  string
		ok    bool
	}{
		{"-s -w -X mem/version.Version=2.70.1", "2.70.1", true},
		{"-X=mem/version.Version=v2.70.1", "2.70.1", true},
		{"-s -X 'mem/version.Version=2.70.1-rc.1'", "2.70.1-rc.1", true},
		{`-X "mem/version.Version=2.70.1"`, "2.70.1", true},
		{"-X mem/version.Version=dev", "", false},
		{"-X otra/version.Version=2.70.1", "", false},
		{"-s -w", "", false},
	}
	for _, tc := range cases {
		got, ok := parseVersionFromLDFlags(tc.flags)
		if ok != tc.ok || got != tc.want {
			t.Errorf("parseVersionFromLDFlags(%q) = (%q, %v); quiero (%q, %v)", tc.flags, got, ok, tc.want, tc.ok)
		}
	}
}
