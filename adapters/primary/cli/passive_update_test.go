package cli

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"mem/domain"
)

func TestPassiveCLIUpdateNotice(t *testing.T) {
	t.Setenv("GOMEMORY_NO_UPDATE_CHECK", "")
	for _, tc := range []struct {
		name, cmd                             string
		args                                  []string
		tty, stale, disabled, notice, refresh bool
	}{
		{name: "bare", tty: true, notice: true},
		{name: "human command", cmd: "doctor", tty: true, notice: true},
		{name: "cache expired", cmd: "doctor", tty: true, stale: true, notice: true, refresh: true},
		{name: "disabled", cmd: "doctor", tty: true, stale: true, disabled: true},
		{name: "non-tty", cmd: "doctor", stale: true},
		{name: "JSON", cmd: "doctor", args: []string{"--json"}, tty: true, stale: true},
		{name: "events", cmd: "install", args: []string{"--events"}, tty: true, stale: true},
		{name: "version", cmd: "--version", tty: true, stale: true},
		{name: "hook", cmd: "hook", tty: true, stale: true},
		{name: "worker", cmd: "update-check", tty: true, stale: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.disabled {
				t.Setenv("GOMEMORY_NO_UPDATE_CHECK", "1")
			}
			checked := time.Now()
			if tc.stale {
				checked = checked.Add(-2 * domain.UpdateCheckTTL)
			}
			deps := &Deps{Root: t.TempDir(), UpdateCheckRepo: &lifecycleUpdateRepoStub{read: domain.UpdateCheck{Latest: "v999.0.0", CheckedAt: checked}}}
			var out bytes.Buffer
			calls := 0
			passiveCLIUpdateNotice(&out, deps, tc.cmd, tc.args, tc.tty, func(root string) {
				calls++
				if root != deps.Root {
					t.Errorf("root=%q, want %q", root, deps.Root)
				}
			})
			if got := out.String(); (got != "") != tc.notice || (tc.notice && !(strings.Contains(got, "v999.0.0") && strings.Contains(got, "mem update"))) {
				t.Fatalf("aviso inesperado: %q", got)
			}
			if calls > 1 || (calls != 0) != tc.refresh {
				t.Fatalf("refrescos=%d", calls)
			}
		})
	}
}

func TestPassiveCLIUpdateNoticeWorker(t *testing.T) {
	home := t.TempDir()
	t.Setenv("GOMEMORY_DATA_HOME", home)
	t.Setenv("GOMEMORY_NO_UPDATE_CHECK", "")
	t.Chdir(t.TempDir())
	repo := &lifecycleUpdateRepoStub{read: domain.UpdateCheck{Latest: "v999.0.0", CheckedAt: time.Now()}}
	rel := &lifecycleReleaseStub{tag: "v999.1.0"}
	deps := &Deps{ReleasePort: rel, UpdateCheckRepo: repo}
	run := func() { CmdUpdateCheck(deps, []string{passiveUpdateFlag}) }
	run()
	if repo.writes != 0 {
		t.Fatal("un hijo pasivo no debe consultar con la caché vigente")
	}
	repo.read.CheckedAt = time.Now().Add(-2 * domain.UpdateCheckTTL)
	lock := tryUpdateLock(filepath.Join(home, "update-check.lock"))
	if lock == nil {
		t.Fatal("no se pudo simular una comprobación en vuelo")
	}
	run()
	lock()
	if repo.writes != 0 {
		t.Fatal("dos hijos pasivos no deben consultar a la vez")
	}
	run()
	if repo.writes != 1 || repo.written.Latest != rel.tag {
		t.Fatalf("el siguiente hijo debe actualizar la caché vencida: %+v", repo.written)
	}
}
