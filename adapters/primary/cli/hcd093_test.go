package cli

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"mem/domain"
)

// HCD-093: cierres de cli del ACR acr_11132420 que no llegaron a main.

// C-003: en Windows solo un destino en uso (acceso denegado) justifica apartar
// el binario instalado, y un fallo al restaurarlo se informa.
func TestHCD093PublishBinaryWindows(t *testing.T) {
	const tmp, cur = "mem.tmp", "mem.exe"

	t.Run("otro fallo no aparta el instalado", func(t *testing.T) {
		var calls [][2]string
		rename := func(a, b string) error {
			calls = append(calls, [2]string{a, b})
			if a == tmp {
				return &fs.PathError{Op: "rename", Path: a, Err: fs.ErrNotExist}
			}
			return nil
		}
		err := publishBinaryWindows(tmp, cur, rename, func(string) error { return nil })
		if !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("err = %v", err)
		}
		for _, c := range calls {
			if c[0] == cur {
				t.Fatalf("no debe apartar el binario instalado: %v", calls)
			}
		}
	})

	t.Run("no restaurar se informa", func(t *testing.T) {
		rename := func(a, b string) error {
			switch {
			case a == tmp:
				return &fs.PathError{Op: "rename", Path: a, Err: fs.ErrPermission}
			case a == cur+".old":
				return errors.New("restauración imposible")
			}
			return nil
		}
		err := publishBinaryWindows(tmp, cur, rename, func(string) error { return nil })
		if err == nil || !strings.Contains(err.Error(), "no se pudo restaurar") || !strings.Contains(err.Error(), cur+".old") {
			t.Fatalf("debe informar que el anterior quedó en %s.old: %v", cur, err)
		}
	})

	t.Run("en uso se aparta y publica", func(t *testing.T) {
		first := true
		rename := func(a, b string) error {
			if a == tmp && first {
				first = false
				return &fs.PathError{Op: "rename", Path: a, Err: fs.ErrPermission}
			}
			return nil
		}
		if err := publishBinaryWindows(tmp, cur, rename, func(string) error { return nil }); err != nil {
			t.Fatalf("err = %v", err)
		}
	})
}

// C-006: con un global en el PATH y ejecutándose desde la copia del
// proyecto, manda el global. En Windows exec.LookPath daba exec.ErrDot.
func TestHCD093BinRefForDesdeLaCopia(t *testing.T) {
	binDir, project := t.TempDir(), t.TempDir()
	writeExec(t, filepath.Join(binDir, memBinaryName()))
	writeExec(t, filepath.Join(project, memBinaryName()))
	t.Setenv("PATH", binDir)
	t.Chdir(project)

	br := binRefFor(project)
	if br.HookCommand != "mem" || !br.Global {
		t.Fatalf("binRefFor desde la copia con global = %+v", br)
	}
}

// C-007 en Cursor: en el HOME, ~/.cursor enlazado desde dotfiles se sigue; en
// un proyecto, el mismo enlace se rechaza.
func TestHCD093CursorConfigAgnostico(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("crear symlinks en Windows exige privilegios")
	}
	for _, inHome := range []bool{true, false} {
		root, dotfiles := t.TempDir(), t.TempDir()
		home := t.TempDir()
		if inHome {
			home = root
		}
		t.Setenv("HOME", home)
		t.Setenv("USERPROFILE", home)
		if err := os.Symlink(dotfiles, filepath.Join(root, ".cursor")); err != nil {
			t.Fatal(err)
		}
		ok := setupCursor(root)
		_, err := os.Stat(filepath.Join(dotfiles, "mcp.json"))
		if inHome && (!ok || err != nil) {
			t.Errorf("en el HOME, ~/.cursor enlazado debe recibir mcp.json: ok=%v err=%v", ok, err)
		}
		if !inHome && (ok || err == nil) {
			t.Errorf("en un proyecto no debe escribirse a través del enlace: ok=%v err=%v", ok, err)
		}
	}
}

// C-008: con .specify enlazado no se escribe, pero se avisa.
func TestHCD093SpeckitEnlazadoAvisa(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("crear symlinks en Windows exige privilegios")
	}
	doc := domain.PinnedDoc{Alias: "constitution", PreviousDefaultSHA256: []string{domain.ContentFingerprint("VIEJA")}}
	root, external := t.TempDir(), t.TempDir()
	ruta := filepath.Join(external, "memory", "constitution.md")
	if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ruta, []byte("VIEJA\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(external, filepath.Join(root, ".specify")); err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	refreshSpeckitConstitution(&b, root, doc, "NUEVA")
	if got, _ := os.ReadFile(ruta); string(got) != "VIEJA\n" {
		t.Errorf("no debe escribir a través del enlace: %q", got)
	}
	if !strings.Contains(b.String(), "⚠ no se actualizó la constitución de spec-kit") {
		t.Errorf("debe avisar de que no se actualizó: %q", b.String())
	}
}
