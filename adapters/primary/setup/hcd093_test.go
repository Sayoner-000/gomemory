package setup

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"testing/fstest"
)

// HCD-093: cierres de setup del ACR acr_11132420 que no llegaron a main.

// C-001 y C-005: WriteConfigFile no sustituye un enlace por un archivo
// normal, tampoco uno colgante ni un archivo del plugin enlazado.
func TestHCD093WriteConfigFileRechazaEnlaces(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("crear symlinks en Windows exige privilegios")
	}
	isLink := func(t *testing.T, p string) {
		t.Helper()
		if info, err := os.Lstat(p); err != nil || info.Mode()&os.ModeSymlink == 0 {
			t.Fatalf("%s debe seguir siendo un enlace: %v", p, err)
		}
	}

	t.Run("enlace a un archivo", func(t *testing.T) {
		dir := t.TempDir()
		external := filepath.Join(t.TempDir(), "dotfiles.json")
		if err := os.WriteFile(external, []byte("de la persona"), 0o644); err != nil {
			t.Fatal(err)
		}
		link := filepath.Join(dir, "settings.json")
		if err := os.Symlink(external, link); err != nil {
			t.Fatal(err)
		}
		if err := WriteConfigFile(link, []byte("{}")); err == nil {
			t.Fatal("debe rechazar la ruta enlazada")
		}
		isLink(t, link)
		assertUntouched(t, external, []byte("de la persona"))
	})

	t.Run("enlace colgante", func(t *testing.T) {
		dir := t.TempDir()
		link := filepath.Join(dir, "settings.json")
		if err := os.Symlink(filepath.Join(dir, "no-existe.json"), link); err != nil {
			t.Fatal(err)
		}
		if err := WriteConfigFile(GlobalConfigPath(link), []byte("{}")); err == nil {
			t.Fatal("debe rechazar el enlace colgante")
		}
		isLink(t, link)
	})

	t.Run("archivo del plugin enlazado", func(t *testing.T) {
		root := t.TempDir()
		external := filepath.Join(t.TempDir(), "dotfiles.txt")
		if err := os.WriteFile(external, []byte("de la persona"), 0o644); err != nil {
			t.Fatal(err)
		}
		link := filepath.Join(root, "test.txt")
		if err := os.Symlink(external, link); err != nil {
			t.Fatal(err)
		}
		fsys := fstest.MapFS{"test.txt": {Data: []byte("de gomemory")}}
		if _, err := InstallPlugin(fsys, ".", root, &PluginContext{}); err == nil {
			t.Fatal("debe rechazar el archivo enlazado")
		}
		isLink(t, link)
		assertUntouched(t, external, []byte("de la persona"))
	})
}

// C-002: la reescritura conserva el modo y no deja temporales.
func TestHCD093WriteConfigFileConservaModoSinTemporales(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(p, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := WriteConfigFile(p, []byte(`{"a":1}`)); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(p); string(got) != `{"a":1}` {
		t.Errorf("contenido: %s", got)
	}
	if info, _ := os.Stat(p); runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Errorf("modo: %v", info.Mode().Perm())
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Errorf("no deben quedar temporales: %v", entries)
	}
}

// C-007, para cualquier agente: en el HOME, un directorio de configuración
// enlazado desde dotfiles (~/.claude, ~/.opencode) o un archivo enlazado
// (~/opencode.json) es lo que la persona eligió y se sigue; en un proyecto,
// el mismo enlace se rechaza y su destino no se toca.
func TestHCD093AgentConfigAgnostico(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("crear symlinks en Windows exige privilegios")
	}
	ref := AgentRef{HookCommand: "mem", MCPCommand: "mem", MCPArgs: []string{"mcp"}}
	// setup prepara root con .claude y .opencode enlazados a dotfiles y un
	// opencode.json enlazado a un archivo de dotfiles.
	setupRoot := func(t *testing.T, root string) string {
		dotfiles := t.TempDir()
		for _, dir := range []string{".claude", ".opencode"} {
			if err := os.MkdirAll(filepath.Join(dotfiles, dir), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(filepath.Join(dotfiles, dir), filepath.Join(root, dir)); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.WriteFile(filepath.Join(dotfiles, "opencode.json"), []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Join(dotfiles, "opencode.json"), filepath.Join(root, "opencode.json")); err != nil {
			t.Fatal(err)
		}
		return dotfiles
	}
	writers := map[string]func(root string) error{
		"constitución (claude, opencode)": func(root string) error { return InstallConstitutionWrappers(root) },
		"plan atómico (claude, opencode)": func(root string) error { return InstallAtomicPlanWrappers(root, "método") },
		"MCP de opencode":                 func(root string) error { return WriteOpenCodeMCP(root, ref) },
	}

	t.Run("HOME sigue los enlaces", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		t.Setenv("USERPROFILE", home)
		dotfiles := setupRoot(t, home)
		for name, write := range writers {
			if err := write(home); err != nil {
				t.Fatalf("%s en el HOME debe seguir el enlace: %v", name, err)
			}
		}
		for _, p := range []string{
			filepath.Join(".claude", "skills", "constitution", "SKILL.md"),
			filepath.Join(".opencode", "commands", "atomic-decomposition.md"),
		} {
			if _, err := os.Stat(filepath.Join(dotfiles, p)); err != nil {
				t.Errorf("%s debe quedar en dotfiles: %v", p, err)
			}
		}
		if data, _ := os.ReadFile(filepath.Join(dotfiles, "opencode.json")); !strings.Contains(string(data), "gomemory") {
			t.Errorf("opencode.json de dotfiles debe registrar gomemory: %s", data)
		}
		for _, p := range []string{".claude", ".opencode", "opencode.json"} {
			if info, err := os.Lstat(filepath.Join(home, p)); err != nil || info.Mode()&os.ModeSymlink == 0 {
				t.Errorf("~/%s debe seguir siendo un enlace: %v", p, err)
			}
		}
	})

	t.Run("proyecto rechaza los enlaces", func(t *testing.T) {
		t.Setenv("HOME", t.TempDir())
		project := t.TempDir()
		dotfiles := setupRoot(t, project)
		for name, write := range writers {
			if err := write(project); err == nil {
				t.Errorf("%s en un proyecto no debe escribir a través del enlace", name)
			}
		}
		if entries, _ := os.ReadDir(filepath.Join(dotfiles, ".claude")); len(entries) != 0 {
			t.Errorf("el destino del enlace no debe tocarse: %v", entries)
		}
		assertUntouched(t, filepath.Join(dotfiles, "opencode.json"), []byte("{}"))
	})
}

// C-007 con Claude Code completo: el plugin, .mcp.json y los ajustes siguen
// ~/.claude enlazado en el HOME, como uninstall.
func TestHCD093InstallClaudeCodeHomeEnlazado(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("crear symlinks en Windows exige privilegios")
	}
	home, dotfiles := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	if err := os.Symlink(dotfiles, filepath.Join(home, ".claude")); err != nil {
		t.Fatal(err)
	}
	prev := PluginFS
	PluginFS = fstest.MapFS{"plugin/claude-code/plugin.json": {Data: []byte("{}")}}
	t.Cleanup(func() { PluginFS = prev })
	if err := InstallClaudeCode(home, AgentRef{HookCommand: "mem", MCPCommand: "mem", MCPArgs: []string{"mcp"}}); err != nil {
		t.Fatalf("el ámbito del HOME debe seguir el enlace: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dotfiles, "plugins", "gomemory")); err != nil {
		t.Errorf("el plugin debe quedar en el destino de dotfiles: %v", err)
	}
	if info, err := os.Lstat(filepath.Join(home, ".claude")); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Errorf("~/.claude debe seguir siendo un enlace: %v", err)
	}
}
