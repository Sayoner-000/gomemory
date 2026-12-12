package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"mem/adapters/primary/console"
	"mem/adapters/secondary/persistence"
	"mem/application/usecases"
	"mem/domain"
	"mem/version"

	"github.com/charmbracelet/x/term"
)

// PrintPassiveUpdateNotice keeps scripted CLI output and protocol streams untouched.
func PrintPassiveUpdateNotice(deps *Deps, cmd string, args []string) {
	e := console.DetectEnv()
	if !e.StdinTTY || !e.StdoutTTY || os.Getenv("CI") != "" || !term.IsTerminal(os.Stderr.Fd()) {
		return
	}
	passiveCLIUpdateNotice(os.Stderr, deps, cmd, args, true, spawnUpdateCheck)
}

func passiveCLIUpdateNotice(out io.Writer, deps *Deps, cmd string, args []string, interactive bool, refresh func(string)) {
	if !interactive || !humanUpdateNoticeCommand(cmd, args) {
		return
	}
	root := ""
	if deps != nil {
		root = deps.Root
	}
	if root == "" {
		root, _ = persistence.FindRoot()
	}
	d := cachedUpdateNotice(deps, root, "", domain.UpdateNotice{}, refresh)
	if d.Notice != "" {
		_, _ = fmt.Fprintln(out, d.Notice)
	}
}

func humanUpdateNoticeCommand(cmd string, args []string) bool {
	for _, arg := range args {
		switch strings.SplitN(arg, "=", 2)[0] {
		case "--events", "--json", "-json", "--format", "-format", "--yes", "-y", "-yes":
			return false
		}
	}
	switch cmd {
	case "", "tui", "install", "context", "plan-context", "get", "lang", "language":
		return true
	default:
		return commandHasBanner(cmd, args)
	}
}

// newMCPUpdateNotice shares the SessionStart receipt. The local receipt also
// covers the short window before an asynchronous MCP session has an ID.
func newMCPUpdateNotice(deps *Deps, project string) func() string {
	var mu sync.Mutex
	var local domain.UpdateNotice
	refresh := mcpUpdateRefresh(deps)
	return func() string {
		mu.Lock()
		defer mu.Unlock()
		if deps.Root == "" || updateCheckDisabled(deps.Root) {
			return ""
		}
		sessionID := ""
		if deps.SessionRepo != nil {
			if session, _ := deps.SessionRepo.Active(project); session != nil {
				sessionID = session.ID
			}
		}
		last := readUpdateNotice(deps.Root)
		if local.Version != "" && (local.Session == sessionID || local.Session == "") {
			if local.Session == "" && sessionID != "" {
				// The first MCP call sometimes wins the race with session setup.
				// Associate the locally delivered notice without overriding a hook receipt.
				local.Session = sessionID
				if last.Session != sessionID {
					if release := claimUpdateNotice(deps.Root, local); release != nil {
						_ = writeUpdateNotice(deps.Root, local)
						release()
					}
				}
			}
			if last.Session != sessionID || last.Version == "" {
				last = local
			}
		}
		d := cachedUpdateNotice(deps, deps.Root, sessionID, last, nil)
		if d.RefreshNeeded && refresh != nil {
			go refresh(deps.Root)
		}
		if d.Mark == nil {
			return ""
		}
		if sessionID != "" {
			release := claimUpdateNotice(deps.Root, *d.Mark)
			if release == nil {
				return ""
			}
			defer release()
			_ = writeUpdateNotice(deps.Root, *d.Mark)
		}
		local = *d.Mark
		return d.Notice
	}
}

// mcpUpdateRefresh usa los puertos del servidor en el mismo proceso. Reiniciar el
// ejecutable desde get_context lanzaba suites hijas en pruebas y retenía su cwd
// en Windows. Un servidor sin puerto explícito no debe salir a la red.
func mcpUpdateRefresh(deps *Deps) func(string) {
	if deps.ReleasePort == nil || deps.UpdateCheckRepo == nil {
		return nil
	}
	return func(root string) {
		if !updateCheckDisabled(root) {
			refreshPassiveUpdateCache(context.Background(), deps.ReleasePort, deps.UpdateCheckRepo, time.Now())
		}
	}
}

// claimUpdateNotice cierra la carrera entre get_context y SessionStart. Ambos
// canales vuelven a leer el recibo con el lock antes de emitir o marcar.
func claimUpdateNotice(root string, mark domain.UpdateNotice) func() {
	release := tryUpdateLock(updateNoticePath(root) + ".lock")
	if release == nil {
		return nil
	}
	if readUpdateNotice(root) == mark {
		release()
		return nil
	}
	return release
}

func cachedUpdateNotice(deps *Deps, root, sessionID string, last domain.UpdateNotice, refresh func(string)) usecases.UpdateNoticeDecision {
	if updateCheckDisabled(root) {
		return usecases.UpdateNoticeDecision{}
	}
	cache, ok := updateCheckRepoOf(deps).Read(context.Background())
	d := usecases.DecideUpdateNotice(usecases.UpdateNoticeInput{
		Current:    version.Version,
		Cache:      cache,
		CacheOK:    ok,
		Now:        time.Now(),
		LastNotice: last,
		SessionID:  sessionID,
	})
	if d.RefreshNeeded && refresh != nil {
		refresh(root)
	}
	return d
}
