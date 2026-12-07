package persistence

import (
	"bytes"
	"database/sql"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"
)

// HCD-081 (VS-04): evaluación y retirada de stores vacíos del almacén global.

var (
	ahoraStores = time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	viejo       = ahoraStores.Add(-8 * 24 * time.Hour)
)

// almacenDePrueba fija un data home temporal y devuelve su directorio projects/.
func almacenDePrueba(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv(dataHomeEnvOverride, home)
	return filepath.Join(home, "projects")
}

// crearStore crea projects/<key>/mem.db con el esquema actual, aplica sembrar y
// lo cierra; luego fecha mem.db (y -wal, si queda) en cuando.
func crearStore(t *testing.T, projects, key string, cuando time.Time, sembrar func(*sql.DB)) string {
	t.Helper()
	dir := filepath.Join(projects, key)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	db, err := openDBFile(filepath.Join(dir, DbName))
	if err != nil {
		t.Fatal(err)
	}
	if sembrar != nil {
		sembrar(db)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	fechar(t, dir, cuando)
	return dir
}

func fechar(t *testing.T, dir string, cuando time.Time) {
	t.Helper()
	for _, f := range []string{DbName, DbName + "-wal"} {
		p := filepath.Join(dir, f)
		if _, err := os.Stat(p); err == nil {
			if err := os.Chtimes(p, cuando, cuando); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// crearStoreConWAL copia mem.db y -wal mientras la base sigue abierta, para que
// las filas solo estén en el WAL, sin -shm.
func crearStoreConWAL(t *testing.T, projects, key string, cuando time.Time, sembrar func(*sql.DB)) string {
	t.Helper()
	tmp := t.TempDir()
	db, err := openDBFile(filepath.Join(tmp, DbName))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if sembrar != nil {
		sembrar(db)
	}
	dir := filepath.Join(projects, key)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{DbName, DbName + "-wal"} {
		data, err := os.ReadFile(filepath.Join(tmp, f))
		if err != nil {
			t.Fatal(err)
		}
		if f == DbName+"-wal" && len(data) == 0 {
			t.Fatal("el WAL de la copia debía tener contenido")
		}
		if err := os.WriteFile(filepath.Join(dir, f), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	fechar(t, dir, cuando)
	return dir
}

func exec1(t *testing.T, q string) func(*sql.DB) {
	return func(db *sql.DB) {
		if _, err := db.Exec(q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
}

type huella struct {
	data  []byte
	mtime time.Time
}

func huellas(t *testing.T, projects string) map[string]huella {
	t.Helper()
	out := map[string]huella{}
	_ = filepath.WalkDir(projects, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if n := d.Name(); n != DbName && n != DbName+"-wal" {
			return nil
		}
		data, _ := os.ReadFile(p)
		info, _ := d.Info()
		out[p] = huella{data, info.ModTime()}
		return nil
	})
	return out
}

func claves(stores []EmptyStore) []string {
	var out []string
	for _, s := range stores {
		out = append(out, s.Key)
	}
	sort.Strings(out)
	return out
}

// C-06 (evaluación), C-08, C-09
func TestEmptyStores_Evaluacion(t *testing.T) {
	projects := almacenDePrueba(t)
	crearStore(t, projects, "vacio-antiguo", viejo, nil)
	crearStore(t, projects, "solo-derivadas", viejo, func(db *sql.DB) {
		exec1(t, `INSERT INTO delivered_blocks (session_id, block_hash, delivered_at) VALUES ('s','h','x')`)(db)
		exec1(t, `INSERT INTO code_files (project, path, hash) VALUES ('p','a.go','h')`)(db)
		exec1(t, `INSERT INTO channel_activity (project, agent, scope, kind) VALUES ('p','a','s','k')`)(db)
	})
	crearStore(t, projects, "con-datos", viejo, exec1(t, `INSERT INTO memories (project, content) VALUES ('p','x')`))
	crearStore(t, projects, "con-sesion", viejo, exec1(t, `INSERT INTO sessions (id, project) VALUES ('s','p')`))
	crearStore(t, projects, "con-uso", viejo, exec1(t, `INSERT INTO usage_records (project, operation, channel) VALUES ('p','o','c')`))
	crearStore(t, projects, "con-originales", viejo, exec1(t, `INSERT INTO compression_originals (ref, hash, project, content_gz, raw_bytes, content_type, compressor, created_at, last_access_at, expires_at) VALUES ('r','h','p',x'00',1,'t','c','a','a','a')`))
	crearStore(t, projects, "tabla-futura", viejo, func(db *sql.DB) {
		exec1(t, `CREATE TABLE tabla_de_un_binario_nuevo (x)`)(db)
		exec1(t, `INSERT INTO tabla_de_un_binario_nuevo VALUES (1)`)(db)
	})
	crearStore(t, projects, "vacio-reciente", ahoraStores.Add(-time.Hour), nil)
	conRoot := crearStore(t, projects, "con-root", viejo, nil)
	if err := os.WriteFile(filepath.Join(conRoot, registryFile), []byte("/no/existe\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	crearStore(t, projects, "actual", viejo, nil)
	crearStoreConWAL(t, projects, "vacio-con-wal", viejo, nil)
	crearStoreConWAL(t, projects, "datos-solo-en-wal", viejo, exec1(t, `INSERT INTO memories (project, content) VALUES ('p','x')`))
	if err := os.MkdirAll(filepath.Join(projects, "sin-base"), 0o700); err != nil {
		t.Fatal(err)
	}
	corrupto := filepath.Join(projects, "corrupto")
	if err := os.MkdirAll(corrupto, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(corrupto, DbName), bytes.Repeat([]byte("no soy sqlite "), 400), 0o600); err != nil {
		t.Fatal(err)
	}
	fechar(t, corrupto, viejo)

	antes := huellas(t, projects)
	retirables, omitidos, err := FindEmptyStores("actual", ahoraStores)
	if err != nil {
		t.Fatalf("FindEmptyStores: %v", err)
	}
	if got, want := strings.Join(claves(retirables), ","), "solo-derivadas,vacio-antiguo,vacio-con-wal"; got != want {
		t.Errorf("retirables = %s, se esperaban %s", got, want)
	}
	for _, s := range retirables {
		if s.Bytes <= 0 || s.Dir != filepath.Join(projects, s.Key) {
			t.Errorf("store %s con tamaño %d y dir %s", s.Key, s.Bytes, s.Dir)
		}
	}
	var om []string
	for _, o := range omitidos {
		if o.Reason == "" {
			t.Errorf("omitido %s sin motivo", o.Key)
		}
		om = append(om, o.Key)
	}
	sort.Strings(om)
	if got := strings.Join(om, ","); got != "corrupto,sin-base" {
		t.Errorf("omitidos = %s, se esperaban corrupto,sin-base", got)
	}
	despues := huellas(t, projects)
	for p, h := range antes {
		d, ok := despues[p]
		if !ok || !bytes.Equal(d.data, h.data) || !d.mtime.Equal(h.mtime) {
			t.Errorf("la evaluación modificó %s", p)
		}
	}
}

// C-07, C-12, C-15
func TestEmptyStores_Retirada(t *testing.T) {
	projects := almacenDePrueba(t)
	home := filepath.Dir(projects)
	a := crearStore(t, projects, "a", viejo, nil)
	crearStore(t, projects, "b", viejo, nil)
	crearStore(t, projects, "con-datos", viejo, exec1(t, `INSERT INTO memories (project, content) VALUES ('p','x')`))
	backup := filepath.Join(home, "backups", "a")
	if err := os.MkdirAll(backup, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(backup, "snap.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Resto de una retirada anterior a medias, con un root que no debe registrarse.
	resto := filepath.Join(home, "retiring", "viejo-123")
	if err := os.MkdirAll(resto, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(resto, registryFile), []byte(home+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if regs, err := ListRegisteredProjects(); err != nil || len(regs) != 0 {
		t.Fatalf("ListRegisteredProjects vio %d registros (%v); retiring/ no debe verse", len(regs), err)
	}

	retirables, _, err := FindEmptyStores("", ahoraStores)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(claves(retirables), ","); got != "a,b" {
		t.Fatalf("retirables = %s, se esperaban a,b", got)
	}

	orig := renameStore
	renameStore = func(from, to string) error {
		if filepath.Base(from) == "b" {
			return errors.New("inyectado: archivo en uso")
		}
		return orig(from, to)
	}
	t.Cleanup(func() { renameStore = orig })

	res, err := RetireEmptyStores(retirables, ahoraStores)
	if err != nil {
		t.Fatalf("RetireEmptyStores: %v", err)
	}
	if got := strings.Join(claves(res.Retired), ","); got != "a" {
		t.Errorf("retirados = %s, se esperaba a", got)
	}
	if got := strings.Join(claves(res.InUse), ","); got != "b" {
		t.Errorf("en uso = %s, se esperaba b", got)
	}
	// HCD-085: el store sigue en uso, pero conserva la causa del renombrado.
	if cause := res.RenameErrors["b"]; cause == nil || !strings.Contains(cause.Error(), "inyectado: archivo en uso") {
		t.Errorf("causa de renombrado de b = %v, se esperaba el error inyectado", cause)
	}
	if cause, ok := res.RenameErrors["a"]; ok {
		t.Errorf("el store retirado a no debe tener causa: %v", cause)
	}
	if res.Leftovers != 1 {
		t.Errorf("restos borrados = %d, se esperaba 1", res.Leftovers)
	}
	if _, err := os.Stat(a); !os.IsNotExist(err) {
		t.Errorf("el store a debía desaparecer: %v", err)
	}
	for _, k := range []string{"b", "con-datos"} {
		if _, err := os.Stat(filepath.Join(projects, k, DbName)); err != nil {
			t.Errorf("el store %s debía seguir intacto: %v", k, err)
		}
	}
	if _, err := os.Stat(filepath.Join(backup, "snap.json")); err != nil {
		t.Errorf("la copia de seguridad debía conservarse: %v", err)
	}
	if entries, _ := os.ReadDir(filepath.Join(home, "retiring")); len(entries) != 0 {
		t.Errorf("retiring/ debía quedar vacío, tiene %d entradas", len(entries))
	}
}

// TestHelperProcessMantieneStore no es una prueba: es el proceso aparte que
// mantiene abierta una base para TestEmptyStores_EnUso.
func TestHelperProcessMantieneStore(t *testing.T) {
	path := os.Getenv("GOMEMORY_TEST_HOLD_DB")
	if path == "" {
		t.Skip("solo como proceso auxiliar")
	}
	db, err := sql.Open("sqlite", sqliteDSN(path, esperaOcupadaMs))
	if err != nil {
		os.Exit(2)
	}
	if err := db.Ping(); err != nil {
		os.Exit(3)
	}
	var n int
	_ = db.QueryRow(`SELECT COUNT(*) FROM memories`).Scan(&n)
	os.Stdout.WriteString("listo\n")
	_, _ = io.Copy(io.Discard, os.Stdin)
	_ = db.Close()
	os.Exit(0)
}

// C-14
func TestEmptyStores_EnUso(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("en Windows lo cubre el renombrado (C-12)")
	}
	projects := almacenDePrueba(t)
	dir := crearStore(t, projects, "abierto", viejo, nil)

	helper := exec.Command(os.Args[0], "-test.run", "^TestHelperProcessMantieneStore$")
	helper.Env = append(os.Environ(), "GOMEMORY_TEST_HOLD_DB="+filepath.Join(dir, DbName))
	stdin, err := helper.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := helper.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := helper.Start(); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 6)
	if _, err := io.ReadFull(out, buf); err != nil || string(buf) != "listo\n" {
		t.Fatalf("el proceso auxiliar no abrió la base: %q %v", buf, err)
	}
	fechar(t, dir, viejo)

	retirables, _, err := FindEmptyStores("", ahoraStores)
	if err != nil || len(retirables) != 1 {
		t.Fatalf("retirables = %v (%v)", claves(retirables), err)
	}
	res, err := RetireEmptyStores(retirables, ahoraStores)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.InUse) != 1 || len(res.Retired) != 0 {
		t.Fatalf("con la base abierta: en uso %v, retirados %v", claves(res.InUse), claves(res.Retired))
	}
	// HCD-085: el bloqueo ajeno no es un fallo de renombrado y no tiene causa.
	if cause, ok := res.RenameErrors["abierto"]; ok {
		t.Errorf("un store bloqueado por otro proceso no debe tener causa de renombrado: %v", cause)
	}
	if _, err := os.Stat(filepath.Join(dir, DbName)); err != nil {
		t.Fatalf("el store en uso debía seguir intacto: %v", err)
	}

	_ = stdin.Close()
	if err := helper.Wait(); err != nil {
		t.Fatalf("proceso auxiliar: %v", err)
	}
	fechar(t, dir, viejo)
	// Sin -shm previo: la retirada lo crea, toma el bloqueo y retira.
	_ = os.Remove(filepath.Join(dir, DbName+"-shm"))
	retirables, _, err = FindEmptyStores("", ahoraStores)
	if err != nil || len(retirables) != 1 {
		t.Fatalf("retirables tras cerrar = %v (%v)", claves(retirables), err)
	}
	res, err = RetireEmptyStores(retirables, ahoraStores)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Retired) != 1 {
		t.Fatalf("tras cerrar el proceso debía retirarse: en uso %v", claves(res.InUse))
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("el store debía desaparecer: %v", err)
	}
}
