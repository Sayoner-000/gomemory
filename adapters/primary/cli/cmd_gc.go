package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/dustin/go-humanize"

	"mem/adapters/primary/console"
	"mem/adapters/secondary/persistence"
	"mem/application/ports"
)

const gcDefaultOlderThanDays = 90

// gcEmptyStoreMemoryFlags se refieren a memorias: no se combinan con
// --empty-stores (HCD-081, C-11). Se miran en los argumentos originales,
// porque ParseGCFlags añade --older-than-days por defecto.
var gcEmptyStoreMemoryFlags = []string{"--older-than-days", "--project", "--all", "--type"}

func hasFlag(args []string, name string) bool {
	for _, a := range args {
		if a == name || strings.HasPrefix(a, name+"=") || a == "-"+strings.TrimPrefix(name, "--") || strings.HasPrefix(a, "-"+strings.TrimPrefix(name, "--")+"=") {
			return true
		}
	}
	return false
}

// gcEmptyStores retira los stores vacíos del almacén global (HCD-081): lista
// los retirables con su tamaño, pide confirmación (salvo --yes) y retira.
func gcEmptyStores(currentKey string, args []string) {
	yes := false
	for _, a := range args {
		switch {
		case a == "--empty-stores" || a == "-empty-stores":
		case a == "--yes" || a == "-yes" || a == "-y" || a == "--y":
			yes = true
		default:
			for _, f := range gcEmptyStoreMemoryFlags {
				if hasFlag([]string{a}, f) {
					fmt.Fprintf(os.Stderr, "Error: --empty-stores no se combina con %s, que se refiere a memorias\n", f)
					exitProcess(2)
					return
				}
			}
			fmt.Fprintf(os.Stderr, "Error: argumento no admitido con --empty-stores: %s\n", a)
			exitProcess(2)
			return
		}
	}

	now := time.Now()
	stores, omitted, err := persistence.FindEmptyStores(currentKey, now)
	if err != nil {
		fail("buscar stores vacíos: %v", err)
	}
	for _, o := range omitted {
		humanf("  %s %s omitido: %s\n", console.Mark(console.StatePending), o.Key, o.Reason)
	}
	if len(stores) == 0 {
		humanln("No hay stores vacíos que retirar.")
		// Limpia restos de retiradas anteriores aunque no haya candidatos.
		if res, err := persistence.RetireEmptyStores(nil, now); err == nil && res.Leftovers > 0 {
			humanf("✓ %d resto(s) de retiradas anteriores borrado(s).\n", res.Leftovers)
		}
		return
	}
	var total int64
	humanf("Stores vacíos sin cambios en %d días:\n", int(persistence.EmptyStoreMinAge.Hours()/24))
	for _, s := range stores {
		total += s.Bytes
		humanf("  • %s — %s\n", s.Key, humanize.Bytes(uint64(s.Bytes)))
	}
	humanf("Total: %d store(s), %s.\n", len(stores), humanize.Bytes(uint64(total)))

	if !yes {
		prompt := fmt.Sprintf("Esto retirará %d store(s) vacío(s) del almacén global. ¿Continuar?", len(stores))
		if !ConfirmAction(confirmStdin, prompt) {
			humanln("Retirada cancelada. No se borró nada.")
			return
		}
	}

	res, err := persistence.RetireEmptyStores(stores, now)
	if err != nil {
		fail("retirar stores vacíos: %v", err)
	}
	for _, s := range res.InUse {
		if cause := res.RenameErrors[s.Key]; cause != nil {
			// Sigue «en uso» (en Windows es la señal de base abierta), pero con la
			// causa a la vista para distinguir un fallo de permisos (HCD-085).
			humanf("  %s %s en uso o no se pudo renombrar (%v): se conserva\n", console.Mark(console.StatePending), s.Key, cause)
			continue
		}
		humanf("  %s %s en uso: se conserva\n", console.Mark(console.StatePending), s.Key)
	}
	for _, f := range res.Failed {
		humanf("  %s %s quedó a medias en %s: %v (se reintenta en la próxima ejecución)\n", console.Mark(console.StateFail), f.Store.Key, f.Path, f.Err)
	}
	if res.Leftovers > 0 {
		humanf("✓ %d resto(s) de retiradas anteriores borrado(s).\n", res.Leftovers)
	}
	if len(res.Retired) == 0 {
		// Sin retiros no hay éxito que anunciar: los avisos dicen por qué (HCD-083).
		humanln("No se retiró ningún store; revisa los avisos anteriores.")
		return
	}
	var liberado int64
	for _, s := range res.Retired {
		liberado += s.Bytes
	}
	humanf("✓ %d store(s) retirado(s), %s liberados.\n", len(res.Retired), humanize.Bytes(uint64(liberado)))
}

// confirmStdin es de donde mem gc lee la confirmación; las pruebas lo sustituyen.
var confirmStdin io.Reader = os.Stdin

// ParseGCFlags interpreta los flags de `mem gc`. Reutiliza ParsePurgeFlags
// (mismo PurgeFilter, mismo MaintenanceRepository.Purge) y solo cambia el
// default de OlderThanDays a 90 (FR-009) — el GC nunca se dispara solo.
func ParseGCFlags(args []string, defaultProject string) (ports.PurgeFilter, bool, error) {
	withDefault := append([]string{}, args...)
	hasOlderThanDays := false
	for _, a := range args {
		if a == "--older-than-days" || strings.HasPrefix(a, "--older-than-days=") {
			hasOlderThanDays = true
			break
		}
	}
	if !hasOlderThanDays {
		withDefault = append(withDefault, "--older-than-days", fmt.Sprintf("%d", gcDefaultOlderThanDays))
	}
	return ParsePurgeFlags(withDefault, defaultProject)
}

func CmdGC(deps *Deps, args []string) {
	root, err := deps.ProjectRepo.FindRoot()
	if err != nil {
		fail("%v", err)
	}
	defaultProject := deps.ProjectRepo.Key(root)

	if hasFlag(args, "--empty-stores") {
		gcEmptyStores(defaultProject, args)
		return
	}

	filter, yes, err := ParseGCFlags(args, defaultProject)
	if err != nil {
		fail("%v", err)
	}

	if !yes {
		prompt := fmt.Sprintf("Esto eliminará memorias de %s con más de %d días de antigüedad. ¿Continuar?",
			purgeScopeLabel(filter), filter.OlderThanDays)
		if !ConfirmAction(os.Stdin, prompt) {
			humanln("Garbage collection cancelado. No se eliminó nada.")
			return
		}
	}

	deleted, err := deps.MaintenanceRepo.Purge(filter)
	if err != nil && !avisarLimpiezaPendiente(err) {
		fail("garbage collection: %v", err)
	}
	if deps.Socratica != nil {
		if err := deps.Socratica.PurgeStale(context.Background(), defaultProject); err != nil {
			fail("garbage collection Socratica: %v", err)
		}
	}

	if deleted == 0 {
		humanln("No había memorias más viejas que el umbral indicado.")
		return
	}
	humanf("✓ %d memoria(s) eliminada(s) por garbage collection de %s.\n", deleted, purgeScopeLabel(filter))
}
