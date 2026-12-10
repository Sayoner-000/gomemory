package setup

import (
	"strings"
	"testing"
)

// HCD-099 (E): el PreToolUse de ask_question deja el aviso de guardar las
// decisiones respondidas; sin el matcher, agy no llama al hook.
func TestHCD099MatcherAskQuestion(t *testing.T) {
	group := agyLifecycleGroup(AgentRef{HookCommand: "mem"})
	entries, _ := group["PreToolUse"].([]any)
	if len(entries) == 0 {
		t.Fatal("sin PreToolUse en el grupo de agy")
	}
	entry, _ := entries[0].(map[string]any)
	matcher, _ := entry["matcher"].(string)
	for _, tool := range strings.Split(matcher, "|") {
		if tool == "ask_question" {
			return
		}
	}
	t.Fatalf("el matcher PreToolUse de agy no incluye ask_question: %q", matcher)
}
