package setup

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"time"

	"mem/domain"
)

// CheckCodexHookTrust is a doctor-only check. Installation must keep using
// registration, not trust: rewriting a modified hook cannot authorize it.
func CheckCodexHookTrust(channels []domain.ActivationChannel) {
	for _, ch := range channels {
		if ch.Agent != "codex" || ch.State != domain.StateOK ||
			(ch.Kind != domain.KindLifecycleHook && ch.Kind != domain.KindPlanEntry) {
			continue
		}
		cfg, err := readCodexConfig()
		if err != nil {
			return
		}
		hooks, _ := cfg["hooks"].(map[string]any)
		path, _ := CodexConfigPath()
		applyCodexTrust(channels, hooks, path, listCodexHooks())
		return
	}
}

// hooks/list keys include the absolute config path and zero-based TOML indices.
var codexEventKeys = map[string]string{
	"SessionStart": "session_start", "UserPromptSubmit": "user_prompt_submit",
	"SubagentStop": "subagent_stop", "Stop": "stop",
	"PreToolUse": "pre_tool_use", "PostToolUse": "post_tool_use",
}

type codexHookStatus struct {
	Key         string `json:"key"`
	TrustStatus string `json:"trustStatus"`
	Enabled     *bool  `json:"enabled"`
}

func (s codexHookStatus) issue() string {
	if s.Enabled == nil {
		return "sin verificar"
	}
	if !*s.Enabled {
		return "desactivado"
	}
	switch s.TrustStatus {
	case "trusted", "managed":
		return ""
	case "modified":
		return "modificado"
	case "untrusted":
		return "sin autorización"
	default:
		return "sin verificar"
	}
}

func applyCodexTrust(channels []domain.ActivationChannel, hooks map[string]any, path string, states map[string]codexHookStatus) {
	var lifecycle, plan, reminder []string
	for _, h := range CodexGomemoryHooks() {
		var issue string
		active := codexHookMatches(hooks, h, func(group, action int) bool {
			key := fmt.Sprintf("%s:%s:%d:%d", path, codexEventKeys[h.Event], group, action)
			issue = states[key].issue()
			return issue == ""
		})
		if active || issue == "" { // Missing registrations already have a repair path.
			continue
		}
		item := h.Sub + " (" + issue + ")"
		if h.SostieneEntradaDePlan() {
			plan = append(plan, item)
		} else {
			lifecycle = append(lifecycle, item)
		}
		if h.SostieneEntradaDePlan() || h.Sub == "session-start" || h.Sub == "post-compact" {
			reminder = append(reminder, item)
		}
	}
	for i := range channels {
		ch := &channels[i]
		if ch.Agent != "codex" || ch.Arm != domain.ArmGomemory || ch.Scope != domain.ScopeUser || ch.State != domain.StateOK {
			continue
		}
		var issues []string
		switch ch.Kind {
		case domain.KindLifecycleHook:
			issues = lifecycle
		case domain.KindPlanEntry:
			issues = plan
		case domain.KindTurnReminder:
			issues = reminder
		}
		if len(issues) > 0 {
			ch.State, ch.NoRemedy = domain.StateOutdated, true
			if ch.Detail != "" {
				ch.Detail += ". "
			}
			ch.Detail += "Revisa /hooks en Codex: " + strings.Join(issues, ", ")
		}
	}
}

// A stored trusted_hash alone is not evidence: Codex retains it after edits.
// Ask the host once, without starting a thread, sending a prompt or trusting hooks.
func listCodexHooks() map[string]codexHookStatus {
	return runCodexHooks(4*time.Second, "codex", "app-server")
}

func runCodexHooks(timeout time.Duration, executable string, args ...string) map[string]codexHookStatus {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, executable, args...)
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil
	}
	defer in.Close()
	out, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		return nil
	}
	defer func() {
		cancel()
		_ = cmd.Wait()
	}()
	stop := context.AfterFunc(ctx, func() { _ = out.Close() })
	defer stop()
	return queryCodexHooks(in, io.LimitReader(out, 4<<20))
}

type codexListEntry struct {
	Hooks  []codexHookStatus `json:"hooks"`
	Errors []json.RawMessage `json:"errors"`
}

func queryCodexHooks(in io.Writer, out io.Reader) map[string]codexHookStatus {
	dec := json.NewDecoder(out)
	const initialize = `{"id":1,"method":"initialize","params":{"clientInfo":{"name":"gomemory_doctor","version":"1"},"capabilities":{"experimentalApi":true}}}`
	if _, err := fmt.Fprintln(in, initialize); err != nil || readCodexReply(dec, 1) == nil {
		return nil
	}
	const list = `{"method":"initialized"}
{"id":2,"method":"hooks/list","params":{"cwds":[]}}`
	if _, err := fmt.Fprintln(in, list); err != nil {
		return nil
	}
	var result struct {
		Data []codexListEntry `json:"data"`
	}
	if json.Unmarshal(readCodexReply(dec, 2), &result) != nil || len(result.Data) != 1 || len(result.Data[0].Errors) != 0 {
		return nil
	}
	states := make(map[string]codexHookStatus)
	for _, h := range result.Data[0].Hooks {
		states[h.Key] = h
	}
	return states
}

// Notifications may interleave the replies. JSON-RPC errors have no result.
func readCodexReply(dec *json.Decoder, id int) json.RawMessage {
	for {
		var reply struct {
			ID     int             `json:"id"`
			Result json.RawMessage `json:"result"`
		}
		if dec.Decode(&reply) != nil {
			return nil
		}
		if reply.ID == id {
			// Both initialize and hooks/list return objects, never null.
			if len(reply.Result) == 0 || reply.Result[0] != '{' {
				return nil
			}
			return reply.Result
		}
	}
}
