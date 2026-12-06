package cli

import (
	"time"

	"github.com/dustin/go-humanize"

	"mem/adapters/secondary/persistence"
)

// doctorEmptyStoresJSON es la clave empty_stores de mem doctor --json (HCD-081):
// cuántos stores son retirables y cuánto ocupan. Se omite si no hay ninguno.
type doctorEmptyStoresJSON struct {
	Count int   `json:"count"`
	Bytes int64 `json:"bytes"`
}

// doctorEmptyStores evalúa el almacén global sin modificar ningún store. Es
// informativo: no cuenta como problema y --fix no lo repara.
func doctorEmptyStores(root string) *doctorEmptyStoresJSON {
	current := ""
	if root != "" {
		current = persistence.ProjectKey(root)
	}
	stores, _, err := persistence.FindEmptyStores(current, time.Now())
	if err != nil || len(stores) == 0 {
		return nil
	}
	out := &doctorEmptyStoresJSON{Count: len(stores)}
	for _, s := range stores {
		out.Bytes += s.Bytes
	}
	return out
}

func printDoctorEmptyStores(es *doctorEmptyStoresJSON) {
	if es == nil {
		return
	}
	humanf("\nAlmacén global: %d store(s) vacío(s) sin uso en %d días (%s). Retíralos con: mem gc --empty-stores\n",
		es.Count, int(persistence.EmptyStoreMinAge.Hours()/24), humanize.Bytes(uint64(es.Bytes)))
}
