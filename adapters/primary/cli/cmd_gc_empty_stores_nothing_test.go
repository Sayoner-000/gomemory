package cli

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"mem/adapters/secondary/persistence"
)

// HCD-083 (auditoría 2026-12-06, H-01): si no se retira ningún store, la
// salida no termina anunciando éxito.
func TestCmdGCEmptyStores_SinRetirosNoAnunciaExito(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("el modo 0500 no impide renombrar en Windows")
	}
	if os.Geteuid() == 0 {
		t.Skip("root ignora los permisos del directorio")
	}
	home := t.TempDir()
	t.Setenv("GOMEMORY_DATA_HOME", home)
	t.Setenv("NO_COLOR", "1")
	vacio := storeDeProyecto(t, 8*24*time.Hour, "")
	retiring := filepath.Join(home, "retiring")
	if err := os.MkdirAll(retiring, 0o500); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(retiring, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(retiring, 0o700) })
	t.Chdir(t.TempDir())
	deps := &Deps{ProjectRepo: persistence.NewProjectRepository()}

	out := captureStdout(t, func() { CmdGC(deps, []string{"--empty-stores", "--yes"}) })
	if !existeStore(t, vacio) {
		t.Fatal("el store debía quedar intacto")
	}
	if strings.Contains(out, "✓ 0 store") {
		t.Errorf("sin retiros la salida anuncia éxito:\n%s", out)
	}
	if !strings.Contains(out, "No se retiró ningún store") {
		t.Errorf("falta el aviso de que no se retiró nada:\n%s", out)
	}
}

// HCD-085 (auditoría 2026-12-06, H-02): un renombrado fallido sigue contando
// como «en uso», pero la salida muestra su causa.
func TestCmdGCEmptyStores_MuestraCausaDelRenombrado(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("el modo 0500 no impide renombrar en Windows")
	}
	if os.Geteuid() == 0 {
		t.Skip("root ignora los permisos del directorio")
	}
	home := t.TempDir()
	t.Setenv("GOMEMORY_DATA_HOME", home)
	t.Setenv("NO_COLOR", "1")
	vacio := storeDeProyecto(t, 8*24*time.Hour, "")
	retiring := filepath.Join(home, "retiring")
	if err := os.MkdirAll(retiring, 0o500); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(retiring, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(retiring, 0o700) })
	t.Chdir(t.TempDir())
	deps := &Deps{ProjectRepo: persistence.NewProjectRepository()}

	out := captureStdout(t, func() { CmdGC(deps, []string{"--empty-stores", "--yes"}) })
	if !existeStore(t, vacio) {
		t.Fatal("el store debía quedar intacto")
	}
	if !strings.Contains(out, vacio+" en uso o no se pudo renombrar (") || !strings.Contains(out, "permission denied") {
		t.Errorf("la salida no muestra la causa del renombrado fallido:\n%s", out)
	}
	if !strings.Contains(out, "): se conserva") {
		t.Errorf("la salida debe seguir diciendo que el store se conserva:\n%s", out)
	}
}
