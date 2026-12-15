package domain

import "strings"

// HCDGitFlow controla si la ceremonia HCD emite consejos de Git (HCD-107).
// Por defecto es "off": HCD solo gestiona definición, TDD y evidencia (lee Git
// en solo lectura únicamente para la huella) y deja ramas, lotes, PR/MR y
// releases a gitlab-release.
type HCDGitFlow string

const (
	HCDGitFlowOff     HCDGitFlow = "off"
	HCDGitFlowBatch   HCDGitFlow = "batch"
	HCDGitFlowPerUnit HCDGitFlow = "per-unit"
)

// ValidHCDGitFlow informa si raw es un modo admitido (off|batch|per-unit).
func ValidHCDGitFlow(raw string) bool {
	switch HCDGitFlow(strings.ToLower(strings.TrimSpace(raw))) {
	case HCDGitFlowOff, HCDGitFlowBatch, HCDGitFlowPerUnit:
		return true
	default:
		return false
	}
}

// ParseHCDGitFlow normaliza raw al modo efectivo; ausente o desconocido cae a off.
func ParseHCDGitFlow(raw string) HCDGitFlow {
	v := HCDGitFlow(strings.ToLower(strings.TrimSpace(raw)))
	switch v {
	case HCDGitFlowOff, HCDGitFlowBatch, HCDGitFlowPerUnit:
		return v
	default:
		return HCDGitFlowOff
	}
}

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
// <prefijo>/HCD-NNN-<slug>. Un slug fuera de [a-z0-9-] (la forma que genera
// Slugify) se descarta y queda <prefijo>/HCD-NNN (HCD-090): el slug puede
// venir de un nombre de archivo renombrado a mano.
func SuggestedBranch(u Unit) string {
	prefix, ok := branchPrefixByKind[u.Kind]
	if !ok {
		prefix = "chore/"
	}
	name := u.ID
	if validSlug(u.Slug) {
		name += "-" + u.Slug
	}
	return prefix + name
}

func validSlug(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '-' {
			return false
		}
	}
	return true
}

// commitTypeByKind es el tipo Conventional Commits de cada tipo de unidad.
var commitTypeByKind = map[Kind]string{
	KindFeature:   "feat",
	KindEvolution: "feat",
	KindFix:       "fix",
	KindTechnical: "chore",
}

// HCDNoGitInfo informa el límite de huella en proyectos sin git sin proponer
// comandos git de escritura (HCD-107).
const HCDNoGitInfo = "el proyecto no usa git: la huella no identifica el código evaluado y el rojo se acepta por orden."

// HCDCloseBatchNotice recuerda en modo batch que el cierre no hace commit ni
// PR por unidad y delega la integración del lote a gitlab-release (HCD-107).
const HCDCloseBatchNotice = "unidad cerrada en modo lote (batch): integra o publica el lote con la skill gitlab-release."

// HCDNoGitWarning sustituye al aviso genérico de proyecto sin git en modo
// per-unit: además de explicar la huella, propone un punto de retorno antes de
// tocar código (HCD-089). El motor nunca ejecuta git de escritura.
const HCDNoGitWarning = HCDNoGitInfo +
	" Antes de tocar código, propón a la persona crear un punto de retorno: " +
	"`git init && git commit --allow-empty -m \"chore: estado inicial\"`"

// BranchWarning devuelve el aviso de rama de trabajo de una unidad activa en
// modo per-unit, o "" si no aplica (sin git, HEAD separado o rama no protegida).
func BranchWarning(u Unit, g GitState, protected []string) string {
	if !g.Repo || !IsProtectedBranch(g.Branch, protected) {
		return ""
	}
	msg := "estás en " + protectedBranchLabel(g.Branch) + ": propón a la persona trabajar " + u.ID +
		" en su propia rama con `git switch -c " + shellQuote(SuggestedBranch(u)) + "`"
	if g.Dirty {
		msg += "; hay cambios sin guardar fuera de hcd/ que pasarían a la rama nueva"
	}
	return msg
}

// CloseCommitAdvice sugiere cómo llevar al repositorio una unidad cerrada en
// modo per-unit: commit Conventional selectivo del código y de hcd/, push de la
// rama y PR. Cada argumento variable va citado con shellQuote y el título se
// censura y se sanea para Markdown antes (HCD-090). Si la rama actual no es
// apta, está protegida o vacía (HEAD separado), propone la rama de la unidad
// con `git switch -c` encadenado al commit: si la rama ya existe, el fallo
// corta la cadena y no hay commit en la rama equivocada.
func CloseCommitAdvice(u Unit, g GitState, protected []string) string {
	if !g.Repo {
		return ""
	}
	typ, ok := commitTypeByKind[u.Kind]
	if !ok {
		typ = "chore"
	}
	branch, prefix := g.Branch, ""
	if !IsSafeBranchName(branch) || IsProtectedBranch(branch, protected) {
		branch = SuggestedBranch(u)
		prefix = "git switch -c " + shellQuote(branch) + " && "
	}
	message := typ + "(hcd): " + u.ID + " " + markdownSafeTitle(u.Title)
	return "lleva " + u.ID + " al repositorio (prepara solo los archivos de la unidad y hcd/, propónlo a la persona): " +
		"`" + prefix + "git commit -m " + shellQuote(message) + "`, " +
		"`git push -u origin " + shellQuote(branch) + "` y abre el PR (skill gitlab-release)"
}

// markdownSafeTitle censura el título y lo deja en una sola línea sin
// comillas invertidas, para que el comando quede en un único fragmento de
// código Markdown (HCD-090).
func markdownSafeTitle(title string) string {
	return strings.NewReplacer("`", "'", "\n", " ").Replace(ProtectHCDField(title))
}

// protectedBranchLabel nombra la rama protegida solo si es apta; si no, no la
// muestra (HCD-090).
func protectedBranchLabel(branch string) string {
	if IsSafeBranchName(branch) {
		return "la rama protegida «" + branch + "»"
	}
	return "la rama protegida actual"
}

// HCDProtectedBranchEditWarning es el aviso no bloqueante del hook
// pre-edición cuando hay unidad activa en una rama protegida (HCD-089). La
// rama solo se nombra si es apta (HCD-090).
func HCDProtectedBranchEditWarning(branch string) string {
	return "gomemory HCD · vas a editar código de la unidad HCD activa en " + protectedBranchLabel(branch) +
		". Propón a la persona crear antes la rama de la unidad (`mem hcd show` da el comando `git switch -c …`). " +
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

// shellQuote cita s como un único argumento entre comillas simples sin usar
// nunca una barra invertida dentro de ellas: la comilla simple se escribe
// '"'"' y la barra invertida '"\\"'. Así la cita significa lo mismo en sh,
// bash, zsh (también con RC_QUOTES) y fish, que sí interpreta \' y \\
// dentro de comillas simples (HCD-090).
func shellQuote(s string) string {
	return "'" + strings.NewReplacer(`'`, `'"'"'`, `\`, `'"\\"'`).Replace(s) + "'"
}

// IsSafeBranchName informa si una rama puede aparecer en un aviso o en un
// comando sugerido (HCD-090): no vacía, igual tras ProtectHCDField, solo
// [A-Za-z0-9._/-], sin '-' inicial (git la leería como opción) ni "..". La
// lista blanca excluye también el '+' inicial, que git push lee como refspec
// forzado aunque vaya citado.
func IsSafeBranchName(branch string) bool {
	if branch == "" || strings.HasPrefix(branch, "-") || strings.Contains(branch, "..") || ProtectHCDField(branch) != branch {
		return false
	}
	for _, r := range branch {
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && !strings.ContainsRune("._/-", r) {
			return false
		}
	}
	return true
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
