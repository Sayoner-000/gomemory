package setup

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// skillDePrueba imita la skill real en lo único que el instalador mira: es un
// cuerpo completo con su propio frontmatter. A diferencia del método de
// planificación atómica, aquí gomemory NO inyecta frontmatter por agente — la
// skill es agnóstica y se distribuye verbatim.
const skillDePrueba = `---
name: adversarial-consensus-review
description: Revisión adversarial por consenso.
---

# Adversarial Consensus Review

Cuerpo del protocolo.
`

func TestInstallExpandSkills(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	for _, agent := range []string{".claude", ".codex", filepath.Join(".config", "opencode")} {
		if err := os.MkdirAll(filepath.Join(home, agent), 0700); err != nil {
			t.Fatal(err)
		}
	}
	bodies := map[string]string{"verify-loop": "body", "search-first": "search"}
	paths, err := InstallExpandSkills(bodies)
	if err != nil || len(paths) != 6 {
		t.Fatalf("%v %v", paths, err)
	}
	paths, err = InstallExpandSkills(bodies)
	if err != nil || len(paths) != 0 {
		t.Fatalf("not idempotent: %v %v", paths, err)
	}
	fresh := t.TempDir()
	t.Setenv("HOME", fresh)
	t.Setenv("USERPROFILE", fresh)
	paths, err = InstallExpandSkills(bodies)
	if err != nil || len(paths) != 0 {
		t.Fatalf("created absent agents: %v %v", paths, err)
	}
}

// TestInstallAdversarialReviewSkill_AlcanzaLosTresAgentes cubre FR-044: la guía
// de participación debe llegar a los tres agentes que exponen un directorio de
// habilidades, no solo a Claude Code.
func TestInstallAdversarialReviewSkill_AlcanzaLosTresAgentes(t *testing.T) {
	home := homeFalso(t, ".claude", ".codex", filepath.Join(".config", "opencode"))

	escritos, err := InstallAdversarialReviewSkill(skillDePrueba)
	if err != nil {
		t.Fatalf("InstallAdversarialReviewSkill: %v", err)
	}

	esperados := []string{
		filepath.Join(home, ".claude", "skills", "adversarial-consensus-review", "SKILL.md"),
		filepath.Join(home, ".codex", "skills", "adversarial-consensus-review", "SKILL.md"),
		filepath.Join(home, filepath.Join(".config", "opencode"), "skills", "adversarial-consensus-review", "SKILL.md"),
	}
	for _, p := range esperados {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Errorf("falta %s: %v", p, err)
			continue
		}
		if string(data) != skillDePrueba {
			t.Errorf("%s: el contenido no es la skill verbatim", p)
		}
	}
	if len(escritos) != len(esperados) {
		t.Errorf("escritos = %d rutas, se esperaban %d: %v", len(escritos), len(esperados), escritos)
	}
}

// TestInstallAdversarialReviewSkill_NoCreaConfigDeAgentesNoUsados: crear
// ~/.codex para quien no usa Codex es ensuciar su directorio personal. Mismo
// criterio que InstallAtomicPlanGlobal.
func TestInstallAdversarialReviewSkill_NoCreaConfigDeAgentesNoUsados(t *testing.T) {
	home := homeFalso(t, ".claude")

	if _, err := InstallAdversarialReviewSkill(skillDePrueba); err != nil {
		t.Fatalf("InstallAdversarialReviewSkill: %v", err)
	}

	presente := filepath.Join(home, ".claude", "skills", adversarialReviewSkillName, "SKILL.md")
	if _, err := os.Stat(presente); err != nil {
		t.Errorf("no se escribió la skill del agente que sí existe: %v", err)
	}
	for _, ausente := range []string{".codex", filepath.Join(".config", "opencode")} {
		if _, err := os.Stat(filepath.Join(home, ausente)); err == nil {
			t.Errorf("se creó %s para un agente que la persona no usa", ausente)
		}
	}
}

// TestInstallAdversarialReviewSkill_Idempotente: reinstalar no debe reescribir
// un archivo ya al día. El segundo paso no reporta ninguna ruta escrita.
func TestInstallAdversarialReviewSkill_Idempotente(t *testing.T) {
	homeFalso(t, ".claude", ".codex", filepath.Join(".config", "opencode"))

	if _, err := InstallAdversarialReviewSkill(skillDePrueba); err != nil {
		t.Fatalf("primera instalación: %v", err)
	}
	escritos, err := InstallAdversarialReviewSkill(skillDePrueba)
	if err != nil {
		t.Fatalf("segunda instalación: %v", err)
	}
	if len(escritos) != 0 {
		t.Errorf("la reinstalación reescribió %v; debía ser idempotente", escritos)
	}
}

// TestInstallAdversarialReviewSkill_ActualizaVersionPrevia: si la skill cambia
// entre versiones de gomemory, la instalada debe quedar al día. Es el caso que
// distingue "idempotente" de "no vuelve a escribir nunca".
func TestInstallAdversarialReviewSkill_ActualizaVersionPrevia(t *testing.T) {
	home := homeFalso(t, ".claude")
	dest := filepath.Join(home, ".claude", "skills", "adversarial-consensus-review", "SKILL.md")

	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		t.Fatalf("preparar destino: %v", err)
	}
	if err := os.WriteFile(dest, []byte("versión antigua\n"), 0o644); err != nil {
		t.Fatalf("escribir versión antigua: %v", err)
	}

	if _, err := InstallAdversarialReviewSkill(skillDePrueba); err != nil {
		t.Fatalf("InstallAdversarialReviewSkill: %v", err)
	}

	data, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("leer destino: %v", err)
	}
	if string(data) != skillDePrueba {
		t.Errorf("la skill no se actualizó a la versión vigente")
	}
}

// TestInstallAdversarialReviewSkill_SinCuerpoNoEscribe: si la plantilla
// embebida faltara, el instalador degrada sin crear un archivo vacío que el
// agente cargaría como una skill rota.
func TestInstallAdversarialReviewSkill_SinCuerpoNoEscribe(t *testing.T) {
	home := homeFalso(t, ".claude", ".codex", filepath.Join(".config", "opencode"))

	escritos, err := InstallAdversarialReviewSkill("   \n  ")
	if err != nil {
		t.Fatalf("InstallAdversarialReviewSkill: %v", err)
	}
	if len(escritos) != 0 {
		t.Errorf("escribió %v con un cuerpo vacío", escritos)
	}
	if _, err := os.Stat(filepath.Join(home, ".claude", "skills", "adversarial-consensus-review")); err == nil {
		t.Error("creó el directorio de la skill sin tener contenido que escribir")
	}
}

// TestInstallAgentSkill_RespetaElFiltroDeAgentes: las dos habilidades que ya
// distribuye gomemory (atomic-decomposition y constitution) llegan a Claude por
// otra vía ya entregada. Instalarlas también por este canal daría DOS dueños al
// mismo archivo, que es como empiezan las divergencias. El filtro permite que
// cada artefacto tenga un solo dueño por agente.
func TestInstallAgentSkill_RespetaElFiltroDeAgentes(t *testing.T) {
	home := homeFalso(t, ".claude", ".codex", filepath.Join(".config", "opencode"))

	escritos, err := InstallAgentSkill("atomic-decomposition", skillDePrueba, "codex", "opencode")
	if err != nil {
		t.Fatalf("InstallAgentSkill: %v", err)
	}
	if len(escritos) != 2 {
		t.Errorf("escribió %d rutas, se esperaban 2: %v", len(escritos), escritos)
	}

	for _, esperado := range []string{".codex", filepath.Join(".config", "opencode")} {
		p := filepath.Join(home, esperado, "skills", "atomic-decomposition", "SKILL.md")
		if _, err := os.Stat(p); err != nil {
			t.Errorf("falta %s: %v", p, err)
		}
	}
	excluido := filepath.Join(home, ".claude", "skills", "atomic-decomposition")
	if _, err := os.Stat(excluido); err == nil {
		t.Error("escribió en Claude pese a estar excluido: el archivo tendría dos dueños")
	}
}

// TestInstallAgentSkill_SinFiltroAlcanzaTodos: omitir el filtro mantiene el
// comportamiento de la guía adversarial, que sí es dueña única en los tres.
func TestInstallAgentSkill_SinFiltroAlcanzaTodos(t *testing.T) {
	homeFalso(t, ".claude", ".codex", filepath.Join(".config", "opencode"))

	escritos, err := InstallAgentSkill("cualquiera", skillDePrueba)
	if err != nil {
		t.Fatalf("InstallAgentSkill: %v", err)
	}
	if len(escritos) != 3 {
		t.Errorf("escribió %d rutas, se esperaban 3: %v", len(escritos), escritos)
	}
}

// TestInstallExistingSkillsForAgents_CierraElHuecoSinDuplicarDueño verifica el
// reparto exacto: el método de descomposición evita Claude (ya lo recibe por
// InstallAtomicPlanGlobal, hacia la MISMA ruta global), mientras que la
// constitución sí lo incluye porque su instalador es de ámbito de proyecto y
// deja la ruta global de Claude sin dueño.
func TestInstallExistingSkillsForAgents_CierraElHuecoSinDuplicarDueño(t *testing.T) {
	home := homeFalso(t, ".claude", ".codex", filepath.Join(".config", "opencode"))

	if _, err := InstallExistingSkillsForAgents("MÉTODO ATÓMICO", "CONSTITUCIÓN"); err != nil {
		t.Fatalf("InstallExistingSkillsForAgents: %v", err)
	}

	debenExistir := []string{
		filepath.Join(home, ".codex", "skills", "atomic-decomposition", "SKILL.md"),
		filepath.Join(home, filepath.Join(".config", "opencode"), "skills", "atomic-decomposition", "SKILL.md"),
		filepath.Join(home, ".claude", "skills", "constitution", "SKILL.md"),
		filepath.Join(home, ".codex", "skills", "constitution", "SKILL.md"),
		filepath.Join(home, filepath.Join(".config", "opencode"), "skills", "constitution", "SKILL.md"),
	}
	for _, p := range debenExistir {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("falta %s: %v", p, err)
		}
	}

	noDebeExistir := filepath.Join(home, ".claude", "skills", "atomic-decomposition")
	if _, err := os.Stat(noDebeExistir); err == nil {
		t.Error("escribió atomic-decomposition en Claude: InstallAtomicPlanGlobal ya es su dueño")
	}
}

// TestInstallExistingSkillsForAgents_CuerpoAusenteNoEscribe: si una plantilla
// falta, esa habilidad se omite sin arrastrar a la otra.
func TestInstallExistingSkillsForAgents_CuerpoAusenteNoEscribe(t *testing.T) {
	home := homeFalso(t, ".codex")

	escritos, err := InstallExistingSkillsForAgents("", "CONSTITUCIÓN")
	if err != nil {
		t.Fatalf("InstallExistingSkillsForAgents: %v", err)
	}
	if len(escritos) != 1 {
		t.Errorf("escribió %d rutas, se esperaba solo la constitución: %v", len(escritos), escritos)
	}
	if _, err := os.Stat(filepath.Join(home, ".codex", "skills", "atomic-decomposition")); err == nil {
		t.Error("creó atomic-decomposition sin tener método que escribir")
	}
}

// TestSkillEmbebida_EsAgnosticaDeProveedor cubre FR-045 sobre el artefacto real
// que se distribuye: la guía no puede acoplarse a gomemory ni a un agente
// concreto, porque se instala igual en los tres.
func TestSkillEmbebida_EsAgnosticaDeProveedor(t *testing.T) {
	origen := filepath.Join("..", "..", "..", "infrastructure", "templates",
		adversarialReviewSkillName, "SKILL.md")
	data, err := os.ReadFile(origen)
	if err != nil {
		t.Fatalf("leer la skill embebida: %v", err)
	}
	cuerpo := string(data)

	prohibidos := []string{
		"gomemory", "save_memory", "get_context", "mem review",
		"Claude Code", "OpenCode", "Codex",
	}
	for _, prohibido := range prohibidos {
		if strings.Contains(cuerpo, prohibido) {
			t.Errorf("la skill menciona %q: dejaría de ser agnóstica de proveedor (FR-045)", prohibido)
		}
	}
	if !strings.HasPrefix(cuerpo, "---\n") {
		t.Error("la skill no empieza con frontmatter: los agentes no la descubrirían")
	}
}

// TestInstallDefensiveQASkill_AlcanzaLosTresAgentesSinReescribir: la auditoría
// defensiva viaja por el mismo canal que la revisión adversarial, así que debe
// cumplir sus mismas garantías: llega a los tres agentes y reinstalar no
// reescribe lo que ya está al día.
func TestInstallDefensiveQASkill_AlcanzaLosTresAgentesSinReescribir(t *testing.T) {
	home := homeFalso(t, ".claude", ".codex", filepath.Join(".config", "opencode"))
	cuerpo := "---\nname: defensive-qa-audit\ndescription: Auditoría defensiva.\n---\n\n# QA\n"

	escritos, err := InstallDefensiveQASkill(cuerpo)
	if err != nil {
		t.Fatalf("InstallDefensiveQASkill: %v", err)
	}
	for _, agente := range []string{".claude", ".codex", filepath.Join(".config", "opencode")} {
		p := filepath.Join(home, agente, "skills", "defensive-qa-audit", "SKILL.md")
		if data, err := os.ReadFile(p); err != nil || string(data) != cuerpo {
			t.Errorf("%s: falta o no es la skill verbatim (err=%v)", p, err)
		}
	}
	if len(escritos) != 3 {
		t.Errorf("escritos = %v, se esperaban 3 rutas", escritos)
	}

	if escritos, _ := InstallDefensiveQASkill(cuerpo); len(escritos) != 0 {
		t.Errorf("la reinstalación reescribió %v; debía ser idempotente", escritos)
	}
	if escritos, _ := InstallDefensiveQASkill("  \n"); len(escritos) != 0 {
		t.Errorf("escribió %v con un cuerpo vacío", escritos)
	}
}

// TestInstallDataIntensiveDesignSkill_AlcanzaLosTresAgentesSinReescribir: la
// skill de diseño de sistemas de datos (HCD-078) viaja por el mismo canal que la
// auditoría defensiva y debe cumplir sus mismas garantías.
func TestInstallDataIntensiveDesignSkill_AlcanzaLosTresAgentesSinReescribir(t *testing.T) {
	home := homeFalso(t, ".claude", ".codex", filepath.Join(".config", "opencode"))
	cuerpo := "---\nname: data-intensive-design\ndescription: Diseño de sistemas de datos.\n---\n\n# Datos\n"

	escritos, err := InstallDataIntensiveDesignSkill(cuerpo)
	if err != nil {
		t.Fatalf("InstallDataIntensiveDesignSkill: %v", err)
	}
	for _, agente := range []string{".claude", ".codex", filepath.Join(".config", "opencode")} {
		p := filepath.Join(home, agente, "skills", "data-intensive-design", "SKILL.md")
		if data, err := os.ReadFile(p); err != nil || string(data) != cuerpo {
			t.Errorf("%s: falta o no es la skill verbatim (err=%v)", p, err)
		}
	}
	if len(escritos) != 3 {
		t.Errorf("escritos = %v, se esperaban 3 rutas", escritos)
	}
	if escritos, _ := InstallDataIntensiveDesignSkill(cuerpo); len(escritos) != 0 {
		t.Errorf("la reinstalación reescribió %v; debía ser idempotente", escritos)
	}
	if escritos, _ := InstallDataIntensiveDesignSkill("  \n"); len(escritos) != 0 {
		t.Errorf("escribió %v con un cuerpo vacío", escritos)
	}
}

// TestSkillsEmbebidas_FrontmatterYCopiaDescargable: cada skill distribuida
// existe en dos sitios — la plantilla que embebe el binario y la copia
// descargable de skills/. Ninguna prueba las comparaba, así que podían
// divergir en silencio: quien la baja con curl recibiría otra versión que
// quien la recibe por mem install. Además, el `name` del frontmatter debe
// coincidir con el directorio o el agente no la empareja.
func TestSkillsEmbebidas_FrontmatterYCopiaDescargable(t *testing.T) {
	raiz := filepath.Join("..", "..", "..")
	for _, nombre := range []string{adversarialReviewSkillName, defensiveQASkillName, socraticaSkillName, dataIntensiveDesignSkillName} {
		embebida, err := os.ReadFile(filepath.Join(raiz, "infrastructure", "templates", nombre, "SKILL.md"))
		if err != nil {
			t.Fatalf("leer la skill embebida %s: %v", nombre, err)
		}
		descargable, err := os.ReadFile(filepath.Join(raiz, "skills", nombre, "SKILL.md"))
		if err != nil {
			t.Fatalf("leer la copia descargable %s: %v", nombre, err)
		}
		if string(embebida) != string(descargable) {
			t.Errorf("%s: skills/ e infrastructure/templates/ divergen", nombre)
		}
		// La plantilla de ACR trae CRLF en parte del frontmatter: se compara la
		// línea sin el fin de línea, que es lo que lee el parser YAML del agente.
		lineas := strings.SplitN(string(embebida), "\n", 3)
		if len(lineas) < 2 || lineas[0] != "---" || strings.TrimSpace(lineas[1]) != "name: "+nombre {
			t.Errorf("%s: el frontmatter no empieza con name: %s", nombre, nombre)
		}
	}
}

// C-002 (ACR 040): OpenCode 2.x descubre las skills globales en
// ~/.config/opencode/skills; ~/.opencode solo entra por el walk-up de un
// proyecto bajo el HOME. Una instalación solo-OpenCode recibe la skill.
//
// B-002: la copia antigua solo se retira si es idéntica a la instalada y no
// hay nada más en su directorio, y siempre después de escribir el destino.
func TestInstallAgentSkill_OpenCodeDestinoGlobalYMigracion(t *testing.T) {
	const body = "---\nname: verify-loop\n---\ncuerpo\n"
	legacyDir := func(home, name string) string { return filepath.Join(home, ".opencode", "skills", name) }
	seed := func(t *testing.T, dir string, files map[string]string) {
		t.Helper()
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		for n, c := range files {
			if err := os.WriteFile(filepath.Join(dir, n), []byte(c), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}

	t.Run("copia idéntica se retira", func(t *testing.T) {
		home := homeFalso(t, filepath.Join(".config", "opencode"))
		seed(t, legacyDir(home, "verify-loop"), map[string]string{"SKILL.md": body})
		written, err := InstallAgentSkill("verify-loop", body)
		want := filepath.Join(home, ".config", "opencode", "skills", "verify-loop", "SKILL.md")
		if err != nil || len(written) != 1 || written[0] != want {
			t.Fatalf("escritos = %v, err = %v; se esperaba %s", written, err, want)
		}
		if _, err := os.Stat(legacyDir(home, "verify-loop")); !os.IsNotExist(err) {
			t.Errorf("la copia idéntica debe retirarse: %v", err)
		}
	})
	t.Run("copia modificada se conserva", func(t *testing.T) {
		home := homeFalso(t, filepath.Join(".config", "opencode"))
		seed(t, legacyDir(home, "verify-loop"), map[string]string{"SKILL.md": "mi versión"})
		if _, err := InstallAgentSkill("verify-loop", body); err != nil {
			t.Fatal(err)
		}
		if got, _ := os.ReadFile(filepath.Join(legacyDir(home, "verify-loop"), "SKILL.md")); string(got) != "mi versión" {
			t.Errorf("la copia personalizada debe conservarse: %q", got)
		}
	})
	t.Run("auxiliares se conservan", func(t *testing.T) {
		home := homeFalso(t, filepath.Join(".config", "opencode"))
		seed(t, legacyDir(home, "verify-loop"), map[string]string{"SKILL.md": body, "run.sh": "#!/bin/sh\n"})
		if _, err := InstallAgentSkill("verify-loop", body); err != nil {
			t.Fatal(err)
		}
		for _, f := range []string{"SKILL.md", "run.sh"} {
			if _, err := os.Stat(filepath.Join(legacyDir(home, "verify-loop"), f)); err != nil {
				t.Errorf("%s debe conservarse: %v", f, err)
			}
		}
	})
	t.Run("fallo al escribir el destino conserva el origen", func(t *testing.T) {
		home := homeFalso(t, filepath.Join(".config", "opencode"))
		seed(t, legacyDir(home, "verify-loop"), map[string]string{"SKILL.md": body})
		// skills como archivo: el destino no puede crearse.
		if err := os.WriteFile(filepath.Join(home, ".config", "opencode", "skills"), nil, 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := InstallAgentSkill("verify-loop", body); err == nil {
			t.Fatal("se esperaba error al escribir el destino")
		}
		if _, err := os.Stat(filepath.Join(legacyDir(home, "verify-loop"), "SKILL.md")); err != nil {
			t.Errorf("sin destino completo el origen no se toca: %v", err)
		}
	})
	t.Run("skill ajena no se toca", func(t *testing.T) {
		home := homeFalso(t, filepath.Join(".config", "opencode"))
		seed(t, legacyDir(home, "mia"), map[string]string{"SKILL.md": body})
		if _, err := InstallAgentSkill("verify-loop", body); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(legacyDir(home, "mia"), "SKILL.md")); err != nil {
			t.Errorf("otra skill no se toca: %v", err)
		}
	})
}

func saltarEnWindows(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("depende de enlaces simbólicos y permisos POSIX")
	}
}

func socraticaWrapperHome(t *testing.T) (string, string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	comandos := filepath.Join(home, ".claude", "commands")
	if err := os.MkdirAll(comandos, 0o755); err != nil {
		t.Fatal(err)
	}
	return home, filepath.Join(comandos, "socratic-q.md")
}

// C-09: un envoltorio simbólico se rechaza y el archivo apuntado queda intacto.
func TestSocraticaWrapper_RechazaDestinoSimbolico(t *testing.T) {
	saltarEnWindows(t)
	home, dest := socraticaWrapperHome(t)
	apuntado := filepath.Join(home, "dotfile.md")
	if err := os.Symlink(apuntado, dest); err != nil {
		t.Fatal(err)
	}
	// IND-03: también si el archivo apuntado ya coincide con el envoltorio.
	for _, previo := range []string{"mío", "nuevo"} {
		if err := os.WriteFile(apuntado, []byte(previo), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := InstallSocraticaSkill("cuerpo", map[string]string{"socratic-q.md": "nuevo"}); err == nil {
			t.Fatalf("un destino simbólico debe rechazarse con contenido %q", previo)
		}
		if datos, _ := os.ReadFile(apuntado); string(datos) != previo {
			t.Fatalf("el archivo apuntado cambió: %q", datos)
		}
	}
}

// C-10: si no se puede completar la escritura, el envoltorio previo queda
// intacto: la escritura va a un temporal del directorio, que aquí es de solo
// lectura, y solo un rename la publica.
func TestSocraticaWrapper_FalloConservaElPrevio(t *testing.T) {
	saltarEnWindows(t)
	_, dest := socraticaWrapperHome(t)
	if err := os.WriteFile(dest, []byte("previo"), 0o644); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Dir(dest)
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	if _, err := InstallSocraticaSkill("cuerpo", map[string]string{"socratic-q.md": "nuevo"}); err == nil {
		t.Fatal("la escritura debe fallar en un directorio de solo lectura")
	}
	if datos, _ := os.ReadFile(dest); string(datos) != "previo" {
		t.Fatalf("el envoltorio previo cambió: %q", datos)
	}
}

// C-19: un directorio commands enlazado a dotfiles es un layout habitual: el
// envoltorio se escribe en su destino real y el enlace se conserva.
func TestSocraticaWrapper_EscribeAtravesDeDirectorioEnlazado(t *testing.T) {
	saltarEnWindows(t)
	home, dest := socraticaWrapperHome(t)
	comandos := filepath.Dir(dest)
	real := filepath.Join(home, "dotfiles", "commands")
	if err := os.MkdirAll(real, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(comandos); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, comandos); err != nil {
		t.Fatal(err)
	}
	if _, err := InstallSocraticaSkill("cuerpo", map[string]string{"socratic-q.md": "nuevo"}); err != nil {
		t.Fatalf("un directorio enlazado debe admitirse: %v", err)
	}
	if datos, _ := os.ReadFile(filepath.Join(real, "socratic-q.md")); string(datos) != "nuevo" {
		t.Fatalf("el envoltorio no llegó al destino real: %q", datos)
	}
	if info, err := os.Lstat(comandos); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("el enlace debe conservarse: %v", err)
	}
}
