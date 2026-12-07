package persistence

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Stores vacíos del almacén global (HCD-081). Un store es retirable si no es el
// proyecto actual, no tiene archivo root (registro de un proyecto instalado),
// ni mem.db ni -wal cambiaron en los últimos 7 días, y toda tabla con filas es
// derivada o efímera. La evaluación no modifica el store; la retirada salta los
// que otro proceso tiene abiertos y pasa por retiring/, fuera de projects/.

// EmptyStoreMinAge es el tiempo mínimo sin cambios para retirar un store (Q3).
const EmptyStoreMinAge = 7 * 24 * time.Hour

// retiringDir guarda, fuera de projects/, los stores renombrados mientras se
// borran: ningún recorrido de projects/ los ve.
const retiringDir = "retiring"

// tablasIgnorables son las tablas derivadas o efímeras: con filas solo en ellas,
// el store sigue siendo retirable. Cualquier otra tabla con filas, incluida una
// de un binario más nuevo, lo deja fuera.
var tablasIgnorables = map[string]bool{
	"code_files": true, "code_nodes": true, "code_edges": true, "code_pending_calls": true,
	"code_search": true, "code_search_data": true, "code_search_idx": true,
	"code_search_content": true, "code_search_docsize": true, "code_search_config": true,
	"memory_search": true, "memory_search_data": true, "memory_search_idx": true,
	"memory_search_content": true, "memory_search_docsize": true, "memory_search_config": true,
	"delivered_blocks": true, "context_deliveries": true, "channel_activity": true,
	"hook_guard_events": true, "compression_stats": true, "compression_tuning": true,
	"sqlite_sequence": true, "sqlite_stat1": true, "sqlite_stat4": true,
}

// renameStore renombra un store a retiring/; las pruebas inyectan su fallo.
var renameStore = os.Rename

// EmptyStore es un store del almacén global que se puede retirar.
type EmptyStore struct {
	Key   string
	Dir   string
	Bytes int64
}

// OmittedStore es un store que no se pudo evaluar y por eso no se retira.
type OmittedStore struct {
	Key    string
	Reason string
}

// RetireResult resume una retirada de stores.
type RetireResult struct {
	Retired []EmptyStore
	InUse   []EmptyStore
	// RenameErrors guarda, por clave, la causa de los stores de InUse que
	// siguen ahí porque falló el renombrado. En Windows ese fallo es la señal
	// de base abierta (HCD-081, Q5), así que el store sigue en InUse; la causa
	// permite distinguirlo de un problema de permisos (HCD-085).
	RenameErrors map[string]error
	// Failed son retiradas que quedaron a medias, con la ruta en retiring/.
	Failed []RetireFailure
	// Leftovers son restos de retiring/ de ejecuciones anteriores ya borrados.
	Leftovers int
}

// RetireFailure es una retirada a medias.
type RetireFailure struct {
	Store EmptyStore
	Path  string
	Err   error
}

// FindEmptyStores devuelve, ordenados por clave, los stores retirables y los
// que no se pudieron evaluar. No modifica ningún store.
func FindEmptyStores(currentKey string, now time.Time) ([]EmptyStore, []OmittedStore, error) {
	home, err := DataHome()
	if err != nil {
		return nil, nil, err
	}
	projects := filepath.Join(home, "projects")
	entries, err := os.ReadDir(projects)
	if os.IsNotExist(err) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	var retirables []EmptyStore
	var omitidos []OmittedStore
	for _, e := range entries {
		key := e.Name()
		if !e.IsDir() || key == currentKey {
			continue
		}
		dir := filepath.Join(projects, key)
		if _, err := os.Lstat(filepath.Join(dir, registryFile)); !os.IsNotExist(err) {
			continue // proyecto instalado (o root ilegible): nunca se retira
		}
		reciente, err := modificadoHaceMenosDe(dir, now)
		if err != nil {
			omitidos = append(omitidos, OmittedStore{Key: key, Reason: err.Error()})
			continue
		}
		if reciente {
			continue
		}
		vacio, err := storeVacio(filepath.Join(dir, DbName))
		if err != nil {
			omitidos = append(omitidos, OmittedStore{Key: key, Reason: err.Error()})
			continue
		}
		if vacio {
			retirables = append(retirables, EmptyStore{Key: key, Dir: dir, Bytes: tamanoDir(dir)})
		}
	}
	return retirables, omitidos, nil
}

// modificadoHaceMenosDe informa si mem.db o -wal cambiaron dentro del umbral. Una
// fecha futura cuenta como reciente: no se retira lo que no se puede fechar.
func modificadoHaceMenosDe(dir string, now time.Time) (bool, error) {
	info, err := os.Stat(filepath.Join(dir, DbName))
	if os.IsNotExist(err) {
		return false, errors.New("sin mem.db")
	}
	if err != nil {
		return false, err
	}
	ultima := info.ModTime()
	if wal, err := os.Stat(filepath.Join(dir, DbName+"-wal")); err == nil && wal.ModTime().After(ultima) {
		ultima = wal.ModTime()
	} else if err != nil && !os.IsNotExist(err) {
		return false, err
	}
	return now.Sub(ultima) < EmptyStoreMinAge, nil
}

// storeVacio abre la base sin migrar ni escribir. Sin WAL con contenido usa
// immutable=1, que no crea -wal ni -shm; con WAL usa mode=ro para leer las
// filas que solo están ahí (puede crear -shm, que no guarda datos).
func storeVacio(path string) (bool, error) {
	inmutable := true
	if wal, err := os.Stat(path + "-wal"); err == nil && wal.Size() > 0 {
		inmutable = false
	}
	db, err := sql.Open("sqlite", sqliteReadOnlyDSN(path, inmutable))
	if err != nil {
		return false, fmt.Errorf("abrir base: %w", err)
	}
	defer func() { _ = db.Close() }()
	db.SetMaxOpenConns(1)
	rows, err := db.Query(`SELECT name FROM sqlite_master WHERE type = 'table'`)
	if err != nil {
		return false, fmt.Errorf("leer base: %w", err)
	}
	var tablas []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			_ = rows.Close()
			return false, fmt.Errorf("leer base: %w", err)
		}
		tablas = append(tablas, n)
	}
	_ = rows.Close()
	if err := rows.Err(); err != nil {
		return false, fmt.Errorf("leer base: %w", err)
	}
	for _, t := range tablas {
		if tablasIgnorables[t] {
			continue
		}
		var hay bool
		if err := db.QueryRow(`SELECT EXISTS(SELECT 1 FROM "` + strings.ReplaceAll(t, `"`, `""`) + `")`).Scan(&hay); err != nil {
			return false, fmt.Errorf("leer tabla %s: %w", t, err)
		}
		if hay {
			return false, nil
		}
	}
	return true, nil
}

func tamanoDir(root string) int64 {
	var n int64
	_ = filepath.WalkDir(root, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if info, err := d.Info(); err == nil {
				n += info.Size()
			}
		}
		return nil
	})
	return n
}

// RetireEmptyStores retira los stores dados y borra antes los restos de
// retiradas anteriores en retiring/. Por store: si otro proceso tiene la base
// abierta, o cambió desde la evaluación, o no se puede renombrar, queda intacto
// y se informa en uso; si no, se renombra a retiring/ y se borra.
func RetireEmptyStores(stores []EmptyStore, now time.Time) (RetireResult, error) {
	var res RetireResult
	home, err := DataHome()
	if err != nil {
		return res, err
	}
	retiring := filepath.Join(home, retiringDir)
	if entries, err := os.ReadDir(retiring); err == nil {
		for _, e := range entries {
			if os.RemoveAll(filepath.Join(retiring, e.Name())) == nil {
				res.Leftovers++
			}
		}
	}
	if len(stores) == 0 {
		return res, nil
	}
	if err := os.MkdirAll(retiring, 0o700); err != nil {
		return res, err
	}
	sort.Slice(stores, func(i, j int) bool { return stores[i].Key < stores[j].Key })
	for _, s := range stores {
		retirado, destino, renameErr, err := retirarStore(s, retiring, now)
		switch {
		case err != nil:
			res.Failed = append(res.Failed, RetireFailure{Store: s, Path: destino, Err: err})
		case retirado:
			res.Retired = append(res.Retired, s)
		default:
			res.InUse = append(res.InUse, s)
			if renameErr != nil {
				if res.RenameErrors == nil {
					res.RenameErrors = map[string]error{}
				}
				res.RenameErrors[s.Key] = renameErr
			}
		}
	}
	return res, nil
}

// retirarStore devuelve retirado=false y err=nil si el store está en uso y
// queda intacto; renameErr lleva la causa si fue el renombrado lo que falló.
// Devuelve un error con la ruta en retiring/ si el borrado quedó a medias.
func retirarStore(s EmptyStore, retiring string, now time.Time) (retirado bool, destino string, renameErr, err error) {
	liberar, libre := bloquearStore(s.Dir)
	if !libre {
		return false, "", nil, nil
	}
	defer liberar()
	if reciente, err := modificadoHaceMenosDe(s.Dir, now); err != nil || reciente {
		return false, "", nil, nil
	}
	sufijo := make([]byte, 4)
	_, _ = rand.Read(sufijo)
	destino = filepath.Join(retiring, s.Key+"-"+hex.EncodeToString(sufijo))
	if err := renameStore(s.Dir, destino); err != nil {
		return false, "", err, nil
	}
	if err := os.RemoveAll(destino); err != nil {
		return false, destino, nil, err
	}
	return true, "", nil, nil
}
