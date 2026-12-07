package setup

import (
	"fmt"
	"os"
	"path/filepath"

	"mem/adapters/secondary/atomicfs"
	"mem/adapters/secondary/configpath"
)

// ProjectConfigPath devuelve root/rel… y se niega a seguir un symlink en
// cualquiera de sus componentes bajo root: el destino puede estar fuera del
// repositorio (o ser la configuración global del agente), e install, update y
// uninstall lo reescribirían (ADM 2026-10-22). Ver configpath.Project.
func ProjectConfigPath(root string, rel ...string) (string, error) {
	return configpath.Project(root, rel...)
}

// AgentConfigPath devuelve la ruta de una configuración de agente bajo root,
// para cualquier agente: en un proyecto, con la protección de
// ProjectConfigPath (ningún tramo enlazado); en el HOME (ámbito global), el
// enlace se sigue, porque un ~/.claude, ~/.codex, ~/.cursor o ~/.opencode
// enlazado desde un repositorio de dotfiles es la configuración que la persona
// eligió (HCD-093, C-007 de acr_11132420, generalizado a todos los agentes).
// Install, update y uninstall usan la misma regla. Ver configpath.ForRoot.
func AgentConfigPath(root string, rel ...string) (string, error) {
	return configpath.ForRoot(root, rel...)
}

// ClaudeSettingsPath devuelve el .claude/settings.json de root con la regla de
// AgentConfigPath.
func ClaudeSettingsPath(root string) (string, error) {
	return AgentConfigPath(root, ".claude", "settings.json")
}

// ClaudePluginDir devuelve el directorio del plugin de gomemory en root con la
// regla de AgentConfigPath. uninstall lo borra con RemoveAll: con un tramo
// enlazado en un proyecto, borraría fuera del repositorio.
func ClaudePluginDir(root string) (string, error) {
	return AgentConfigPath(root, ".claude", "plugins", "gomemory")
}

// GlobalConfigPath resuelve una configuración de ámbito usuario hasta su
// destino real, porque WriteConfigFile no escribe sobre un enlace. Un enlace
// colgante se devuelve tal cual y WriteConfigFile lo rechaza: crear su destino
// escribiría donde la persona no lo eligió. Ver configpath.Global.
func GlobalConfigPath(path string) string {
	return configpath.Global(path)
}

// WriteConfigFile escribe data en path con un temporal y un reemplazo
// atómico, que sustituye la entrada del directorio sin seguir un enlace creado
// entre la comprobación y la escritura. Un path que ya es un enlace se
// rechaza: el reemplazo lo convertiría en un archivo normal y la persona
// perdería el enlace (de dotfiles, por ejemplo) sin aviso; quien deba seguirlo
// lo resuelve antes con GlobalConfigPath (HCD-093, C-001 y C-005 de
// acr_11132420). Conserva el modo del archivo existente: un 0600 no pasa a ser
// legible por otros usuarios. Un archivo nuevo queda 0644.
func WriteConfigFile(path string, data []byte) error {
	mode := os.FileMode(0o644)
	if info, err := os.Lstat(path); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("%s es un enlace simbólico: gomemory no lo reemplaza por un archivo", path)
		}
		if info.Mode().IsRegular() {
			mode = info.Mode().Perm()
		}
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".gomemory-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	_, werr := tmp.Write(data)
	if werr == nil {
		// Sin sync, un corte tras el reemplazo podía dejar el archivo vacío (C-002).
		werr = tmp.Sync()
	}
	cerr := tmp.Close()
	if werr == nil && cerr == nil {
		werr = os.Chmod(name, mode)
	}
	if werr == nil && cerr == nil {
		werr = atomicfs.Replace(name, path)
	}
	if werr != nil || cerr != nil {
		_ = os.Remove(name)
		if werr != nil {
			return werr
		}
		return cerr
	}
	return nil
}
