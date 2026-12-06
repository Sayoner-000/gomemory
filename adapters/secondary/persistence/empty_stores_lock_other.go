//go:build !unix

package persistence

// bloquearStore no tiene equivalente fuera de Unix: en Windows, renombrar el
// directorio de una base abierta falla y el store queda en uso (HCD-081).
func bloquearStore(string) (func(), bool) { return func() {}, true }
