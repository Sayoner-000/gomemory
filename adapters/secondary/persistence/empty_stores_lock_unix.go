//go:build unix

package persistence

import (
	"os"
	"path/filepath"
	"syscall"
)

// shmDMSByte es el byte «dead man switch» de -shm (UNIX_SHM_DMS = 128 en el
// SQLite de modernc v1.62.0): cada conexión WAL lo mantiene con un bloqueo
// compartido mientras la base está abierta.
const shmDMSByte = 128

// bloquearStore toma sin espera el bloqueo exclusivo del byte DMS de -shm, que
// crea si no existe. Si otro proceso tiene la base abierta, falla y el store
// está en uso. Mientras se mantiene, otro proceso no puede abrir la base en WAL.
// El bloqueo fcntl es por proceso: no detecta conexiones del propio proceso.
func bloquearStore(dir string) (func(), bool) {
	f, err := os.OpenFile(filepath.Join(dir, DbName+"-shm"), os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return func() {}, false
	}
	lk := syscall.Flock_t{Type: syscall.F_WRLCK, Whence: 0, Start: shmDMSByte, Len: 1}
	if err := syscall.FcntlFlock(f.Fd(), syscall.F_SETLK, &lk); err != nil {
		_ = f.Close()
		return func() {}, false
	}
	return func() { _ = f.Close() }, true
}
