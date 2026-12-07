package domain

import "strings"

// GitState es lo que la ceremonia HCD lee del repositorio para sugerir la
// rama de trabajo (HCD-089). Branch vacío con Repo = HEAD separado. Dirty no
// cuenta los cambios bajo hcd/.
type GitState struct {
	Repo   bool
	Branch string
	Dirty  bool
}

// DefaultProtectedBranches son las ramas en las que no se trabaja una unidad
// HCD si el proyecto no configura otras (HCD-089).
var DefaultProtectedBranches = []string{"main", "master", "develop"}

// branchPrefixByKind deriva el prefijo de la rama de trabajo del tipo de
// unidad (HCD-089).
var branchPrefixByKind = map[Kind]string{
	KindFeature:   "feature/",
	KindEvolution: "feature/",
	KindFix:       "bugfix/",
	KindTechnical: "chore/",
}

// SuggestedBranch devuelve la rama de trabajo sugerida para la unidad:
// <prefijo>/HCD-NNN-<slug>.
func SuggestedBranch(u Unit) string {
	prefix, ok := branchPrefixByKind[u.Kind]
	if !ok {
		prefix = "chore/"
	}
	name := u.ID
	if u.Slug != "" {
		name += "-" + u.Slug
	}
	return prefix + name
}

// commitTypeByKind es el tipo Conventional Commits de cada tipo de unidad.
var commitTypeByKind = map[Kind]string{
	KindFeature:   "feat",
	KindEvolution: "feat",
	KindFix:       "fix",
	KindTechnical: "chore",
}

// HCDNoGitWarning sustituye al aviso genérico de proyecto sin git: además de
// explicar la huella, propone un punto de retorno antes de tocar código
// (HCD-089). El motor nunca ejecuta git de escritura.
const HCDNoGitWarning = "el proyecto no usa git: la huella no identifica el código evaluado y el rojo se acepta por orden. " +
	"Antes de tocar código, propón a la persona crear un punto de retorno: " +
	"`git init && git add -A && git commit -m \"chore: estado inicial\"`"

// BranchWarning devuelve el aviso de rama de trabajo de una unidad activa, o
// "" si no aplica (sin git, HEAD separado o rama no protegida).
func BranchWarning(u Unit, g GitState, protected []string) string {
	if !g.Repo || !IsProtectedBranch(g.Branch, protected) {
		return ""
	}
	msg := "estás en la rama protegida «" + g.Branch + "»: propón a la persona trabajar " + u.ID +
		" en su propia rama con `git switch -c " + SuggestedBranch(u) + "`"
	if g.Dirty {
		msg += "; hay cambios sin guardar fuera de hcd/ que pasarían a la rama nueva: si no son de esta unidad, apártalos antes con `git stash`"
	}
	return msg
}

// CloseCommitAdvice sugiere cómo llevar al repositorio una unidad cerrada:
// commit Conventional del código y de hcd/, push de la rama y PR.
func CloseCommitAdvice(u Unit, g GitState, protected []string) string {
	if !g.Repo {
		return ""
	}
	typ, ok := commitTypeByKind[u.Kind]
	if !ok {
		typ = "chore"
	}
	branch, prefix := g.Branch, ""
	if branch == "" || IsProtectedBranch(branch, protected) {
		branch = SuggestedBranch(u)
		prefix = "`git switch -c " + branch + "`, "
	}
	return "lleva " + u.ID + " al repositorio (propónlo a la persona): " + prefix +
		"`git add -A && git commit -m \"" + typ + "(hcd): " + u.ID + " " + u.Title + "\"`, " +
		"`git push -u origin " + branch + "` y abre el PR (skill gitlab-release)"
}

// HCDProtectedBranchEditWarning es el aviso no bloqueante del hook
// pre-edición cuando hay unidad activa en una rama protegida (HCD-089).
func HCDProtectedBranchEditWarning(branch string) string {
	return "gomemory HCD · vas a editar código de la unidad HCD activa en la rama protegida «" + branch +
		"». Propón a la persona crear antes la rama de la unidad (`mem hcd show` da el comando `git switch -c …`). " +
		"Este aviso no bloquea y no se repite en la sesión."
}

// BranchFromGitHead extrae la rama del contenido de .git/HEAD; "" si HEAD
// está separado o el contenido no es una referencia de rama.
func BranchFromGitHead(content string) string {
	ref, ok := strings.CutPrefix(strings.TrimSpace(content), "ref: refs/heads/")
	if !ok {
		return ""
	}
	return strings.TrimSpace(ref)
}

// IsProtectedBranch informa si branch es una rama protegida. Una lista vacía
// usa DefaultProtectedBranches; una rama vacía (HEAD separado) no lo es.
func IsProtectedBranch(branch string, protected []string) bool {
	branch = strings.TrimSpace(branch)
	if branch == "" {
		return false
	}
	list := protected
	if len(list) == 0 {
		list = DefaultProtectedBranches
	}
	for _, p := range list {
		if strings.TrimSpace(p) == branch {
			return true
		}
	}
	return false
}
