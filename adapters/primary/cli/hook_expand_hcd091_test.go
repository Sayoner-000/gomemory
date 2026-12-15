package cli

import (
	"context"
	"os"
	"strings"
	"testing"
)

// HCD-091 (H-04): el aviso de rama protegida se emite una vez por rama y
// sesión, y el archivo de estado no guarda el nombre de la rama.
func TestHCD091HookAvisoPorRama(t *testing.T) {
	var rec []recorded
	d := expandTestDeps(t, &rec)
	d.hcdActive = activeUnit
	d.settings.HCDGitFlow = "per-unit"
	edit := func(branch string) string {
		writeGitHead(t, d.root, "ref: refs/heads/"+branch+"\n")
		return runHookExpand(context.Background(), d, "pre-tool", "", writePayload("s1")).stdout
	}

	if out := edit("main"); !strings.Contains(out, "«main»") {
		t.Fatalf("primera edición en main debe avisar: %s", out)
	}
	if out := edit("develop"); !strings.Contains(out, "«develop»") {
		t.Fatalf("al pasar a develop en la misma sesión debe avisar de develop: %s", out)
	}
	for _, branch := range []string{"develop", "main"} {
		if out := edit(branch); strings.Contains(out, "rama protegida") {
			t.Fatalf("%s ya avisó en la sesión; no debe repetirse: %s", branch, out)
		}
	}

	data, err := os.ReadFile(expandEpisodePath(d.root, expandSessionKey("s1")))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "main") || strings.Contains(string(data), "develop") {
		t.Fatalf("el estado de la sesión no debe guardar el nombre de la rama: %q", data)
	}
	if !episodeHasKey(data, protectedBranchEpisodeKey("main")) || episodeHasKey(data, protectedBranchEpisodeKey("trunk")) {
		t.Fatalf("claves por rama mal reconocidas: %q", data)
	}
}
