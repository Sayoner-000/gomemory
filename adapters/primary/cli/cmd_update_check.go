package cli

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"mem/adapters/secondary/persistence"
	"mem/application/ports"
	"mem/domain"
)

const passiveUpdateFlag = "--if-stale"

var defaultReleasePort func() ports.ReleasePort

// SetDefaultReleasePort inyecta desde el composition root el adaptador por
// defecto del puerto de releases (para llamadas donde Deps no lo trae).
func SetDefaultReleasePort(fn func() ports.ReleasePort) {
	defaultReleasePort = fn
}

type unavailableReleasePort struct{}

func (unavailableReleasePort) Latest(context.Context, string) (string, string, bool, error) {
	return "", "", false, errors.New("release port no configurado")
}

func (unavailableReleasePort) Checksum(context.Context, string, string) (string, error) {
	return "", errors.New("release port no configurado")
}

func releasePortOf(deps *Deps) ports.ReleasePort {
	if deps != nil && deps.ReleasePort != nil {
		return deps.ReleasePort
	}
	if defaultReleasePort != nil {
		return defaultReleasePort()
	}
	return unavailableReleasePort{}
}

func updateCheckRepoOf(deps *Deps) ports.UpdateCheckRepository {
	if deps != nil && deps.UpdateCheckRepo != nil {
		return deps.UpdateCheckRepo
	}
	return persistence.UpdateCheckRepository{}
}

// updateCheckDisabled aplica FR-031: la variable de entorno lo apaga para
// todo el usuario; el ajuste, para el proyecto.
func updateCheckDisabled(root string) bool {
	switch os.Getenv("GOMEMORY_NO_UPDATE_CHECK") {
	case "", "0", "false":
	default:
		return true
	}
	return root != "" && persistence.ReadSettings(root).UpdateCheckDisabled
}

// CmdUpdateCheck renueva la caché de versiones. Lo lanza session-start en
// segundo plano (FR-029): sin salida y siempre con código 0.
func CmdUpdateCheck(deps *Deps, args []string) {
	root, _ := persistence.FindRoot()
	if updateCheckDisabled(root) {
		return
	}
	ctx, now := context.Background(), time.Now()
	rel, repo := releasePortOf(deps), updateCheckRepoOf(deps)
	if len(args) == 1 && args[0] == passiveUpdateFlag {
		refreshPassiveUpdateCache(ctx, rel, repo, now)
		return
	}
	refreshUpdateCache(ctx, rel, repo, now)
}

// La CLI, hooks y MCP no duplican el refresco ni mantienen un lock de proyecto.
func refreshPassiveUpdateCache(ctx context.Context, rel ports.ReleasePort, repo ports.UpdateCheckRepository, now time.Time) {
	home, err := persistence.DataHome()
	if err != nil {
		return
	}
	release := tryUpdateLock(filepath.Join(home, "update-check.lock"))
	if release == nil {
		return
	}
	defer release()
	// Otro proceso pudo refrescar entre detectar la caducidad y adquirir el lock.
	if cache, ok := repo.Read(ctx); ok && !cache.Stale(now) {
		return
	}
	refreshUpdateCache(ctx, rel, repo, now)
}

// refreshUpdateCache consulta la última release con ETag y guarda el
// resultado. Un fallo conserva lo conocido (domain.UpdateCheck.RecordFailure).
func refreshUpdateCache(ctx context.Context, rel ports.ReleasePort, repo ports.UpdateCheckRepository, now time.Time) domain.UpdateCheck {
	cache, _ := repo.Read(ctx)
	tag, etag, _, err := rel.Latest(ctx, cache.ETag)
	if err != nil {
		cache = cache.RecordFailure(now, err)
	} else {
		cache = cache.RecordSuccess(now, tag, etag)
	}
	_ = repo.Write(ctx, cache)
	return cache
}

// spawnUpdateCheck lanza `mem update-check` desacoplado del hook: el arranque
// de la sesión nunca espera a la red (SC-006).
func spawnUpdateCheck(root string) {
	self, err := os.Executable()
	if err != nil {
		return
	}
	cmd := exec.Command(self, "update-check", passiveUpdateFlag)
	cmd.Dir = root
	cmd.Stdin, cmd.Stdout, cmd.Stderr = nil, nil, nil
	detach(cmd)
	if cmd.Start() == nil {
		// Un MCP vive más que el hijo; hay que recogerlo sin esperar aquí.
		go func() { _ = cmd.Wait() }()
	}
}

// tryUpdateLock reusa el lock de archivo no bloqueante de los hooks (Unix y
// Windows). El descriptor, no la existencia del archivo, mantiene el lock.
func tryUpdateLock(path string) func() {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil
	}
	if ok, err := tryLockHookFile(f); err != nil || !ok {
		_ = f.Close()
		return nil
	}
	return func() {
		_ = unlockHookFile(f)
		_ = f.Close()
	}
}

func updateNoticePath(root string) string {
	return filepath.Join(root, persistence.MemDir, ".update-notice")
}
