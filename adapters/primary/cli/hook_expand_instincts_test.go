package cli

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"mem/adapters/secondary/expandstate"
	"mem/application/usecases"
	"mem/domain"
)

func instinctHookPayload(t *testing.T, id, command string) []byte {
	t.Helper()
	data, err := json.Marshal(map[string]any{
		"tool_name": "Bash", "session_id": "instinct-hook-test", "tool_use_id": id,
		"tool_input": map[string]string{"command": command},
	})
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func instinctHookTestDeps(t *testing.T) (hookExpandDeps, *expandstate.Queue) {
	t.Helper()
	var recordedEvents []recorded
	d := expandTestDeps(t, &recordedEvents)
	q := expandstate.NewQueue(d.root)
	d.hook = usecases.ExpandHookDeps{
		Rules:     usecases.ExpandRules{Source: expandStaticRules(domain.BuiltinRules()), Root: d.root},
		Instincts: &usecases.Instincts{Queue: q},
	}
	return d, q
}

func TestInstinctHookWarningDoesNotTeach(t *testing.T) {
	ctx := context.Background()
	d, q := instinctHookTestDeps(t)
	warned := instinctHookPayload(t, "warned-use", `awk '{print}' main.go`)
	allowed := instinctHookPayload(t, "allowed-use", `awk '{print}'`)
	out := runHookExpand(ctx, d, "pre-tool", "json", warned)
	if !strings.Contains(out.stdout+out.stderr, domain.NativeReadOverShellRule) || strings.Contains(out.stdout, `"permissionDecision":"deny"`) {
		t.Fatalf("expected a native warning without a denial: %+v", out)
	}
	// A separate warning wins the rendered verdict but cannot hide the
	// native warning from the learning filter or veto the other invocation.
	rules := []domain.Rule{{Name: "project-warning", Event: domain.RuleEventBash, Pattern: "awk", Action: domain.RuleWarn, Enabled: true, Origin: domain.RuleOriginProject}}
	rules = append(rules, domain.BuiltinRules()...)
	d.hook.Rules = usecases.ExpandRules{Source: expandStaticRules(rules), Root: d.root}
	masked := instinctHookPayload(t, "masked-use", `awk '{print}' main.go`)
	out = runHookExpand(ctx, d, "pre-tool", "json", masked)
	if !strings.Contains(out.stdout+out.stderr, "project-warning") || strings.Contains(out.stdout+out.stderr, domain.NativeReadOverShellRule) {
		t.Fatalf("expected the unrelated warning to win rendering: %+v", out)
	}
	runHookExpand(ctx, d, "pre-tool", "json", allowed)
	runHookExpand(ctx, d, "post-tool", "json", instinctHookPayload(t, "allowed-use", "")) // a host may omit arguments on completion
	runHookExpand(ctx, d, "post-tool", "json", masked)
	runHookExpand(ctx, d, "post-tool", "json", warned)
	runHookExpand(ctx, d, "post-tool", "json", allowed) // a repeated completion cannot be learned twice
	runHookExpand(ctx, d, "post-tool", "json", instinctHookPayload(t, "missing-pre", `awk '{print}'`))
	withoutID := instinctHookPayload(t, "", `awk '{print}'`)
	runHookExpand(ctx, d, "pre-tool", "json", withoutID)
	runHookExpand(ctx, d, "post-tool", "json", withoutID)
	batch, err := q.ReadBatch(ctx, 10)
	if err != nil || len(batch) != 1 || batch[0].Key != "cmd:awk" {
		t.Fatalf("expected the one allowed observation, got %d, %v", len(batch), err)
	}
}

func TestInstinctHookBlockDoesNotTeach(t *testing.T) {
	ctx := context.Background()
	d, q := instinctHookTestDeps(t)
	blocked := instinctHookPayload(t, "blocked-use", `awk '{print}' main.go`)
	out := runHookExpand(ctx, d, "pre-tool", "claude", blocked)
	if !strings.Contains(out.stdout, `"permissionDecision":"deny"`) || !strings.Contains(out.stdout, domain.NativeReadOverShellRule) {
		t.Fatalf("expected a native denial: %+v", out)
	}
	// An obeyed denial has no post event. A turn boundary still must not learn it.
	runHookExpand(ctx, d, "stop", "", []byte(`{"session_id":"instinct-hook-test"}`))
	batch, err := q.ReadBatch(ctx, 10)
	if err != nil || len(batch) != 0 {
		t.Fatalf("expected no observation, got %d, %v", len(batch), err)
	}
}
