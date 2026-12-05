package persistence

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

// leerAjustesCrudos devuelve settings.json como mapa genérico, para comparar
// el archivo como JSON (mismo conjunto de claves y valores) sin depender del
// orden ni de la sangría.
func leerAjustesCrudos(t *testing.T, root string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(SettingsPath(root))
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("settings.json ilegible tras escribir: %v\n%s", err, data)
	}
	return m
}

// HCD-079 C-01: un binario solo escribe las claves que el comando cambió. Lo
// que no conoce (clave de una versión futura) y lo que normaliza al leer
// (proveedores que no reconoce, umbral fuera de rango) se conserva tal cual.
func TestWriteSettings_ConservaLoQueNoCambia(t *testing.T) {
	root := t.TempDir()
	original := map[string]any{
		"language":                 "en",
		"clave_de_version_futura":  map[string]any{"x": float64(1)},
		"code_graph_providers":     []any{"proveedor-futuro", "codegraph"},
		"expand_compact_threshold": float64(5),
		"budget":                   float64(30000),
	}
	writeRawSettings(t, root, original)

	s := ReadSettings(root)
	s.ContextCompressionLevel = "max"
	if err := WriteSettings(root, s); err != nil {
		t.Fatalf("WriteSettings: %v", err)
	}
	want := map[string]any{}
	for k, v := range original {
		want[k] = v
	}
	want["context_compression_level"] = "max"
	if got := leerAjustesCrudos(t, root); !reflect.DeepEqual(got, want) {
		t.Fatalf("settings.json tras cambiar un ajuste:\n got %v\nwant %v", got, want)
	}

	// El cero de un campo omitempty retira la clave; el resto sigue igual.
	s = ReadSettings(root)
	s.ContextCompressionLevel = ""
	if err := WriteSettings(root, s); err != nil {
		t.Fatalf("WriteSettings: %v", err)
	}
	if got := leerAjustesCrudos(t, root); !reflect.DeepEqual(got, original) {
		t.Fatalf("settings.json tras volver al cero:\n got %v\nwant %v", got, original)
	}
}

// HCD-079 C-04: sin settings.json previo se escribe el struct completo, como
// hasta ahora, incluidos los valores por defecto que ReadSettings solo pone
// cuando el archivo falta (auto_approve_tools).
func TestWriteSettings_SinArchivoPrevio(t *testing.T) {
	root := t.TempDir()
	s := DefaultSettings()
	if err := WriteSettings(root, s); err != nil {
		t.Fatalf("WriteSettings: %v", err)
	}
	var want map[string]any
	data, _ := json.Marshal(s)
	_ = json.Unmarshal(data, &want)
	got := leerAjustesCrudos(t, root)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("primera escritura:\n got %v\nwant %v", got, want)
	}
	if tools, _ := got["auto_approve_tools"].([]any); len(tools) == 0 {
		t.Fatal("la primera escritura debe dejar auto_approve_tools por defecto")
	}
}

// HCD-079 C-05: la escritura es atómica. Si falla al escribir el contenido,
// queda el archivo anterior completo, sin temporales y con modo 0600; una
// escritura correcta deja 0600, y un settings.json enlazado conserva el enlace.
func TestWriteSettings_Atomica(t *testing.T) {
	root := t.TempDir()
	writeRawSettings(t, root, map[string]any{"language": "en"})
	if err := os.Chmod(SettingsPath(root), 0o600); err != nil {
		t.Fatal(err)
	}
	anterior, _ := os.ReadFile(SettingsPath(root))

	fallo := errors.New("disco lleno simulado")
	original := escribirContenidoAjustes
	escribirContenidoAjustes = func(f *os.File, data []byte) error {
		_, _ = f.Write(data[:len(data)/2])
		return fallo
	}
	s := ReadSettings(root)
	s.ContextCompressionLevel = "max"
	err := WriteSettings(root, s)
	escribirContenidoAjustes = original
	if !errors.Is(err, fallo) {
		t.Fatalf("se esperaba el error de escritura, hubo: %v", err)
	}
	if data, _ := os.ReadFile(SettingsPath(root)); string(data) != string(anterior) {
		t.Fatalf("el archivo anterior cambió tras el fallo:\n%s", data)
	}
	entradas, _ := os.ReadDir(filepath.Dir(SettingsPath(root)))
	for _, e := range entradas {
		if e.Name() != "settings.json" && strings.Contains(e.Name(), "settings") {
			t.Errorf("quedó un temporal: %s", e.Name())
		}
	}

	if err := WriteSettings(root, s); err != nil {
		t.Fatalf("WriteSettings: %v", err)
	}
	if runtime.GOOS != "windows" {
		info, _ := os.Stat(SettingsPath(root))
		if info.Mode().Perm() != 0o600 {
			t.Fatalf("modo = %v, se esperaba 0600", info.Mode().Perm())
		}

		// settings.json enlazado: se escribe el destino y el enlace se conserva.
		destino := filepath.Join(t.TempDir(), "ajustes-reales.json")
		if err := os.WriteFile(destino, []byte(`{"language":"en"}`), 0o600); err != nil {
			t.Fatal(err)
		}
		_ = os.Remove(SettingsPath(root))
		if err := os.Symlink(destino, SettingsPath(root)); err != nil {
			t.Fatal(err)
		}
		if err := WriteSettings(root, s); err != nil {
			t.Fatalf("WriteSettings enlazado: %v", err)
		}
		if info, err := os.Lstat(SettingsPath(root)); err != nil || info.Mode()&os.ModeSymlink == 0 {
			t.Fatal("el enlace settings.json se sustituyó por un archivo")
		}
		if data, _ := os.ReadFile(destino); !strings.Contains(string(data), `"max"`) {
			t.Fatalf("el destino del enlace no recibió el cambio:\n%s", data)
		}
	}
}

// HCD-079 C-03: si el archivo actual no se puede leer completo (JSON truncado
// o un campo con un tipo inesperado), no se sobrescribe con valores de fábrica:
// se devuelve un error que nombra el archivo y el archivo queda como estaba.
func TestWriteSettings_RechazaArchivoIlegible(t *testing.T) {
	for nombre, contenido := range map[string]string{
		"truncado":        `{"language":"en",`,
		"tipo inesperado": `{"language":"en","budget":{"nuevo":"formato"}}`,
	} {
		t.Run(nombre, func(t *testing.T) {
			root := t.TempDir()
			if err := EnsureDir(root); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(SettingsPath(root), []byte(contenido), 0o600); err != nil {
				t.Fatal(err)
			}
			err := WriteSettings(root, DefaultSettings())
			if err == nil || !strings.Contains(err.Error(), SettingsPath(root)) {
				t.Fatalf("se esperaba un error que nombre %s, hubo: %v", SettingsPath(root), err)
			}
			data, _ := os.ReadFile(SettingsPath(root))
			if string(data) != contenido {
				t.Fatalf("el archivo ilegible cambió:\n%s", data)
			}
		})
	}
}
