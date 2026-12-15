package cli

import (
	"context"
	"strings"
	"testing"

	"mem/domain"
)

func TestHCD107HookExpandBranchPolicy(t *testing.T) {
	// Default ("" / "off") and "batch" must NOT emit protected-branch warnings on edit.
	for _, flow := range []string{"", string(domain.HCDGitFlowOff), string(domain.HCDGitFlowBatch)} {
		var rec []recorded
		d := expandTestDeps(t, &rec)
		d.hcdActive = activeUnit
		d.settings.HCDGitFlow = flow
		writeGitHead(t, d.root, "ref: refs/heads/main\n")

		out := runHookExpand(context.Background(), d, "pre-tool", "", writePayload("s-"+flow))
		if strings.Contains(out.stdout, "rama protegida") {
			t.Fatalf("flow=%q must not warn about protected branch on edit: %s", flow, out.stdout)
		}
	}

	// Explicit opt-in "per-unit" preserves the non-blocking warning once per branch/session.
	var rec []recorded
	d := expandTestDeps(t, &rec)
	d.hcdActive = activeUnit
	d.settings.HCDGitFlow = string(domain.HCDGitFlowPerUnit)
	writeGitHead(t, d.root, "ref: refs/heads/main\n")
	out := runHookExpand(context.Background(), d, "pre-tool", "", writePayload("s-per-unit"))
	if !strings.Contains(out.stdout, "rama protegida") || !strings.Contains(out.stdout, "«main»") {
		t.Fatalf("flow=per-unit must warn about protected branch: %s", out.stdout)
	}
}
