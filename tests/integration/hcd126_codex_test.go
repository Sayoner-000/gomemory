package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestHCD126Acceptance(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("test POSIX: requiere /bin/sh")
	}
	bin := buildMemBinary(t)
	suffixes := []string{"session_start:0:0", "session_start:1:0", "session_start:2:0", "stop:0:0", "stop:1:0",
		"subagent_stop:0:0", "user_prompt_submit:0:0", "user_prompt_submit:1:0", "pre_tool_use:0:0", "post_tool_use:0:0"}
	const script = `#!/bin/sh
set -eu
case "$1" in
  --version) echo 'codex-cli 0.167.0'; exit 0 ;;
  app-server) ;;
  *) exit 1 ;;
esac
read -r init
echo '{"id":1,"result":{}}'
read -r initialized
read -r list
printf '%s\n' "$FAKE_CODEX_HOOKS"
`
	cases := []struct{ name, post, want, detail string }{
		{"all_trusted", "trusted", "ok", ""},
		{"post_compact_modified", "modified", "outdated", "post-compact (modificado)"},
		{"post_compact_untrusted", "untrusted", "outdated", "post-compact (sin autorización)"},
		{"no_codex_in_path", "", "outdated", "post-compact (sin verificar)"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			work, home, data, codexHome, pathDir := t.TempDir(), t.TempDir(), t.TempDir(), t.TempDir(), t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("USERPROFILE", home)
			t.Setenv("GOMEMORY_DATA_HOME", data)
			t.Setenv("CODEX_HOME", codexHome)
			t.Setenv("PATH", pathDir)
			if tc.post != "" {
				fake := filepath.Join(pathDir, "codex")
				if err := os.WriteFile(fake, []byte(script), 0o700); err != nil {
					t.Fatalf("no se pudo crear codex falso: %v", err)
				}
			}
			run := func(args ...string) []byte {
				t.Helper()
				cmd := exec.Command(bin, args...)
				cmd.Dir = work
				out, err := cmd.Output()
				if err != nil {
					t.Fatalf("mem %v: %v", args, err)
				}
				return out
			}
			run("setup-mcp", "--scope", "global", "--agents", "codex")
			cfg, err := filepath.EvalSymlinks(filepath.Join(codexHome, "config.toml"))
			if err != nil {
				t.Fatalf("setup-mcp no creó $CODEX_HOME/config.toml: %v", err)
			}
			hooks := make([]map[string]any, 0, len(suffixes))
			for _, s := range suffixes {
				trust := "trusted"
				if s == "session_start:1:0" && tc.post != "" {
					trust = tc.post
				}
				hooks = append(hooks, map[string]any{"key": cfg + ":" + s, "enabled": true, "trustStatus": trust})
			}
			resp, err := json.Marshal(map[string]any{"id": 2, "result": map[string]any{
				"data": []any{map[string]any{"errors": []any{}, "hooks": hooks}}}})
			if err != nil {
				t.Fatalf("json.Marshal respuesta hooks/list: %v", err)
			}
			t.Setenv("FAKE_CODEX_HOOKS", string(resp))
			out := run("doctor", "--json")
			type channel struct{ Agent, Kind, State, Detail string }
			var rep struct{ Channels []channel }
			if err := json.Unmarshal(out, &rep); err != nil {
				t.Fatalf("doctor --json: %v", err)
			}
			got := make(map[string]channel)
			for _, c := range rep.Channels {
				if c.Agent == "codex" {
					got[c.Kind] = c
				}
			}
			if sc := got["server_config"]; sc.State != "ok" {
				t.Errorf("registro ausente tras setup-mcp: %+v", sc)
			}
			lh := got["lifecycle_hook"]
			if lh.State != tc.want {
				t.Errorf("lifecycle_hook: state=%q, se esperaba %q; detail=%q", lh.State, tc.want, lh.Detail)
			}
			if tc.detail != "" && !strings.Contains(lh.Detail, tc.detail) {
				t.Errorf("lifecycle_hook detail=%q no contiene %q", lh.Detail, tc.detail)
			}
			if tc.post != "" && strings.Contains(lh.Detail, "sin verificar") {
				t.Errorf("lifecycle_hook detail=%q no debería contener \"sin verificar\" con codex presente", lh.Detail)
			}
			if tc.post == "trusted" && strings.Contains(lh.Detail, "post-compact (") {
				t.Errorf("lifecycle_hook detail=%q no debería reportar post-compact con todo trusted", lh.Detail)
			}
		})
	}
}
