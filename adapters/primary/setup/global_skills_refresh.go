package setup

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// ManagedSkillsRefresh resume RefreshManagedGlobalSkills: Updated son los
// SKILL.md reescritos y Kept las copias distintas de la plantilla que se
// conservaron por no ser íntegras (editadas, sin marca o enlazadas).
type ManagedSkillsRefresh struct {
	Updated []string
	Kept    []string
}

// RefreshManagedGlobalSkills deja al día, en los directorios de skills de cada
// agente bajo el HOME, las skills de bodies que gomemory ya instaló (HCD-112).
//
// Es el refresco que necesita `mem update`: solo actúa donde ya hay una copia
// íntegra según su marca de procedencia (SkillMarkIntact). No crea copias en
// agentes o skills donde no existen —eso lo decide la persona con el setup
// global— y no toca una copia editada, sin marca o enlazada. Una copia íntegra
// con el contenido ya al día solo recibe la marca de la versión actual.
func RefreshManagedGlobalSkills(bodies map[string]string) (ManagedSkillsRefresh, error) {
	var out ManagedSkillsRefresh
	home, err := os.UserHomeDir()
	if err != nil {
		return out, err
	}
	names := make([]string, 0, len(bodies))
	for name := range bodies {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, t := range skillTargets {
		base := filepath.Join(append(append([]string{home}, t.dir...), t.skills...)...)
		for _, name := range names {
			body := bodies[name]
			if strings.TrimSpace(body) == "" || !filepath.IsLocal(name) || filepath.Base(name) != name {
				continue
			}
			dir := filepath.Join(base, name)
			if _, err := os.Lstat(dir); err != nil {
				continue // sin copia previa: no se instala nada nuevo
			}
			dest := filepath.Join(dir, "SKILL.md")
			content := []byte(body)
			if !SkillMarkIntact(dir) || hasSymlink(home, dest, filepath.Join(dir, skillMarkFile)) {
				if previo, err := os.ReadFile(dest); err == nil && string(previo) != body {
					out.Kept = append(out.Kept, dir)
				}
				continue
			}
			if previo, err := os.ReadFile(dest); err != nil || string(previo) != body {
				if err := writeManagedFile(dest, content); err != nil {
					return out, err
				}
				out.Updated = append(out.Updated, dest)
			}
			if _, err := writeSkillMark(dir, name, content); err != nil {
				return out, err
			}
		}
	}
	return out, nil
}

// hasSymlink dice si algún componente entre home y cada ruta es un enlace
// simbólico: el refresco no escribe a través de enlaces, ni en la carpeta del
// agente, ni en la de la skill, ni en SKILL.md o su marca.
func hasSymlink(home string, paths ...string) bool {
	for _, p := range paths {
		rel, err := filepath.Rel(home, p)
		if err != nil || !filepath.IsLocal(rel) {
			return true
		}
		cur := home
		for _, part := range strings.Split(rel, string(filepath.Separator)) {
			cur = filepath.Join(cur, part)
			info, err := os.Lstat(cur)
			if err != nil {
				if os.IsNotExist(err) {
					break
				}
				return true
			}
			if info.Mode()&os.ModeSymlink != 0 {
				return true
			}
		}
	}
	return false
}

// ExistingSkillBodies devuelve el SKILL.md exacto que InstallExistingSkillsForAgents
// escribe para atomic-decomposition y constitution, para que el refresco compare
// contra los mismos bytes.
func ExistingSkillBodies(planMethod, constitutionBody string) map[string]string {
	bodies := map[string]string{}
	if strings.TrimSpace(planMethod) != "" {
		bodies["atomic-decomposition"] = atomicPlanSkillBody(planMethod)
	}
	if strings.TrimSpace(constitutionBody) != "" {
		bodies["constitution"] = constitutionSkillBody(constitutionBody)
	}
	return bodies
}

func atomicPlanSkillBody(planMethod string) string {
	return atomicPlanSkillFrontmatter + strings.TrimSpace(planMethod) + "\n"
}

func constitutionSkillBody(body string) string {
	return constitutionSkillFrontmatter + strings.TrimSpace(body) + "\n"
}
