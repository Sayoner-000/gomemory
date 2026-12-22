package setup

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mem/domain"
)

func TestCodexTrustConfigPath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("CODEX_HOME", "")
	if got, err := CodexConfigPath(); err != nil || got != filepath.Join(home, ".codex", "config.toml") {
		t.Fatalf("default config: %q, %v", got, err)
	}

	custom, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("CODEX_HOME", custom)
	path := filepath.Join(custom, "config.toml")
	const config = `[[hooks.UserPromptSubmit]]
[[hooks.UserPromptSubmit.hooks]]
type = "command"
command = "mem hook user-prompt-submit --emit=json --agent codex"
`
	if err := os.WriteFile(path, []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := CodexConfigPath()
	if err != nil || got != path {
		t.Fatalf("custom config: got %q, %v; want %q", got, err, path)
	}
	ch := inspectCodexPlanEntry()
	if ch.State != domain.StateOK || !strings.Contains(ch.Detail, "$CODEX_HOME/config.toml") || strings.Contains(ch.Detail, custom) {
		t.Fatalf("wrong config in inspector: %+v", ch)
	}
}

func TestCodexTrust(t *testing.T) {
	const config = "/home/test/.codex/config.toml"
	const start = config + ":session_start:1:0"
	const prompt = config + ":user_prompt_submit:0:0"
	entry, ok := CodexPlanEntryHook()
	if !ok {
		t.Fatal("missing plan entry declaration")
	}
	hooks := map[string]any{
		"SessionStart": []any{
			map[string]any{"hooks": []any{map[string]any{"command": "external"}}},
			CodexHookGroup(CodexHook{Event: "SessionStart", Matcher: "startup|resume|clear", Sub: "session-start", Agent: "codex"}, "mem"),
		},
		"UserPromptSubmit": []any{CodexHookGroup(entry, "mem")},
	}
	for _, tc := range []struct {
		status, issue string
		enabled       bool
	}{
		{"modified", "modificado", true},
		{"untrusted", "sin autorización", true},
		{"trusted", "desactivado", false},
		{"unknown", "sin verificar", true},
		{"trusted", "", true},
		{"managed", "", true},
	} {
		t.Run(tc.status, func(t *testing.T) {
			channels := []domain.ActivationChannel{
				{Arm: domain.ArmGomemory, Scope: domain.ScopeUser, Agent: "codex", Kind: domain.KindLifecycleHook, State: domain.StateOK, Detail: "inventario"},
				{Arm: domain.ArmGomemory, Scope: domain.ScopeUser, Agent: "codex", Kind: domain.KindPlanEntry, State: domain.StateOK},
				{Arm: domain.ArmGomemory, Scope: domain.ScopeUser, Agent: "codex", Kind: domain.KindTurnReminder, State: domain.StateOK},
			}
			enabled := true
			states := map[string]codexHookStatus{
				config + ":session_start:0:0": {Enabled: &enabled, TrustStatus: "modified"},
				start:                         {Enabled: &tc.enabled, TrustStatus: tc.status},
				prompt:                        {Enabled: &enabled, TrustStatus: "trusted"},
			}
			applyCodexTrust(channels, hooks, config, states)
			if tc.issue != "" && !strings.HasPrefix(channels[0].Detail, "inventario. Revisa /hooks") {
				t.Errorf("inventory lost: %s", channels[0].Detail)
			}
			for _, ch := range channels {
				if tc.issue == "" || ch.Kind == domain.KindPlanEntry {
					if ch.State != domain.StateOK {
						t.Errorf("unaffected channel: %+v", ch)
					}
				} else if ch.State != domain.StateOutdated || !ch.NoRemedy || !strings.Contains(ch.Detail, tc.issue) {
					t.Errorf("missing trust warning: %+v", ch)
				}
			}
			applyCodexTrust(channels, hooks, config, nil)
			if !channels[1].NoRemedy || !strings.Contains(channels[1].Detail, "sin verificar") {
				t.Fatal("missing host response must not imply trusted plan entry")
			}
		})
	}
}

func TestCodexTrustProtocol(t *testing.T) {
	const init = `{"id":1,"result":{}} {"method":"notice"} `
	const data = `{"id":2,"result":{"data":[{"hooks":[{"key":"key","enabled":true,"trustStatus":"modified"}],"errors":[]}]}}`
	var requests strings.Builder
	states := queryCodexHooks(&requests, strings.NewReader(init+data))
	if states["key"].issue() != "modificado" || !strings.Contains(requests.String(), `"hooks/list"`) {
		t.Fatal("expected live hook status")
	}
	for _, bad := range []string{"", "invalid", `{"id":2,"error":{"code":-32601}}`, strings.Replace(data, `"errors":[]`, `"errors":[{}]`, 1)} {
		if queryCodexHooks(io.Discard, strings.NewReader(init+bad)) != nil {
			t.Fatal("invalid host response accepted")
		}
	}
}
