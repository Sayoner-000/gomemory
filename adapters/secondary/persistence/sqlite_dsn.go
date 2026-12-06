package persistence

import (
	"fmt"
	"path/filepath"
	"strings"
)

// sqliteDSN configura cada conexión del pool, no solo la primera.
// busy_timeout va primero para esperar bloqueos al activar WAL.
// WAL permite lecturas concurrentes con el escritor.
// NORMAL reduce sincronizaciones: conserva commits ante una caída del proceso,
// pero un corte de energía puede perder la última escritura sin corromper la base.
// cache_size reserva hasta unos 16 MB bajo demanda.
// temp_store evita archivos temporales para ordenar y agregar.
// mmap_size permite lectura mapeada hasta 256 MB cuando el sistema la admite.
// secure_delete sobrescribe lo que se libera, también en las fusiones del índice
// FTS5: sin esto el texto borrado sobrevive en páginas libres.
// journal_size_limit acota el WAL retenido tras un checkpoint a 64 MB.
// immediate evita carreras al promover una transacción lectora a escritora.
// sqliteReadOnlyDSN abre una base sin escribir en ella, para evaluar stores del
// almacén global (HCD-081). Sin los pragmas de sqliteDSN, que escriben (WAL).
// immutable=1 no crea -wal ni -shm; mode=ro lee también las filas del WAL.
func sqliteReadOnlyDSN(path string, immutable bool) string {
	modo := "mode=ro"
	if immutable {
		modo = "immutable=1"
	}
	escapada := strings.NewReplacer("%", "%25", "?", "%3f", "#", "%23").Replace(filepath.ToSlash(path))
	return "file:" + escapada + "?" + modo
}

func sqliteDSN(path string, busyMs int) string {
	return fmt.Sprintf("%s?_pragma=busy_timeout(%d)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=cache_size(-16000)&_pragma=temp_store(MEMORY)&_pragma=mmap_size(268435456)&_pragma=secure_delete(ON)&_pragma=journal_size_limit(67108864)&_txlock=immediate", path, busyMs)
}
