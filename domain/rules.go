package domain

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

// Reglas de la supertool rules (feature 040, contracts/rules-format.md):
// reglas propias en .gomemory/rules/*.md más la regla de serie
// destructive-shell. Todo es puro; la carga desde disco la hace el
// adaptador rulesfs.

// RuleEvent es el evento sobre el que actúa una regla.
type RuleEvent string

const (
	RuleEventBash   RuleEvent = "bash"
	RuleEventFile   RuleEvent = "file"
	RuleEventPrompt RuleEvent = "prompt"
	RuleEventStop   RuleEvent = "stop"
	RuleEventAny    RuleEvent = "any"
)

// MatchKind es el tipo de coincidencia del patrón.
type MatchKind string

const (
	MatchContains MatchKind = "contains"
	MatchRegex    MatchKind = "regex"
)

// RuleAction es lo que hace una regla al coincidir (y el veredicto).
type RuleAction string

const (
	RuleAllow RuleAction = "allow"
	RuleWarn  RuleAction = "warn"
	RuleBlock RuleAction = "block"
)

// Origen de una regla.
const (
	RuleOriginBuiltin = "builtin"
	RuleOriginProject = "project"
)

// Topes de una regla (contracts/rules-format.md).
const (
	RuleFileMaxBytes    = 16 * 1024
	RuleMaxCount        = 64
	RulePatternMaxRunes = 512
	RuleMessageMaxBytes = 2 * 1024
)

var ruleNameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

// Rule es una regla ya validada. re se compila al parsear (o con Compile
// tras leerla de la caché, que no guarda expresiones compiladas).
type Rule struct {
	Name      string     `json:"name"`
	Event     RuleEvent  `json:"event"`
	Match     MatchKind  `json:"match"`
	Pattern   string     `json:"pattern"`
	Action    RuleAction `json:"action"`
	Enabled   bool       `json:"enabled"`
	Overrides string     `json:"overrides,omitempty"`
	Message   string     `json:"message"`
	Origin    string     `json:"origin"`
	Source    string     `json:"source,omitempty"`

	re      *regexp.Regexp
	builtin func(RuleInput) (RuleAction, string)
}

// RuleLoadError describe una regla que no se pudo cargar. No impide cargar
// las demás.
type RuleLoadError struct {
	Source string `json:"source"`
	Reason string `json:"reason"`
}

func (e *RuleLoadError) Error() string { return e.Source + ": " + e.Reason }

// RuleInput es la entrada que se evalúa, según el evento.
type RuleInput struct {
	Command     string
	FilePaths   []string
	Content     string
	Prompt      string
	LastMessage string
	// IndexedExtensions son las extensiones (".go") que cubre un grafo de
	// código del proyecto. Las calcula el adaptador; vacío = sin grafo, y
	// graph-before-grep no actúa (HCD-027).
	IndexedExtensions []string
	// GraphCoverage devuelve las extensiones que indexa el grafo que cubre
	// una ruta concreta de un comando, aunque esté fuera del proyecto de la
	// sesión (un agente en el proyecto A que lee el código de B). nil o vacío:
	// ningún grafo cubre esa ruta, o es un directorio sin código indexado. La
	// calcula el adaptador, que es quien puede mirar el disco.
	GraphCoverage func(path string) []string
	// Agent es el runtime que ejecuta el comando: claude, opencode, codex u
	// otro. Las reglas que piden una herramienta nativa solo bloquean donde
	// esa herramienta existe; Codex no tiene lectura ni búsqueda nativas.
	Agent string
}

// HasNativeReadTools dice si el runtime tiene herramientas nativas para leer
// y buscar archivos (Read/Grep/Glob en Claude Code; read/grep/glob en
// OpenCode). En los demás el shell es la vía legítima y solo se avisa.
func (in RuleInput) HasNativeReadTools() bool {
	return in.Agent == "claude" || in.Agent == "opencode"
}

// nativeReadTool nombra la herramienta nativa de lectura del runtime.
func (in RuleInput) nativeReadTool() string {
	if in.Agent == "opencode" {
		return "read"
	}
	return "Read"
}

// nativeGrepTool nombra la herramienta nativa de búsqueda del runtime.
func (in RuleInput) nativeGrepTool() string {
	if in.Agent == "opencode" {
		return "grep/glob"
	}
	return "Grep/Glob"
}

// RuleVerdict es el resultado de evaluar las reglas para un evento.
type RuleVerdict struct {
	Action           RuleAction
	Reason           string
	Rule             string
	NativeRestricted bool // a matching native-tools rule, even if another rule wins
}

// ParseRule valida una regla propia. source es el nombre del archivo; si el
// frontmatter no trae name, se deriva de él.
func ParseRule(source string, raw []byte) (Rule, error) {
	fail := func(format string, args ...any) (Rule, error) {
		return Rule{}, &RuleLoadError{Source: source, Reason: fmt.Sprintf(format, args...)}
	}
	if len(raw) > RuleFileMaxBytes {
		return fail("supera %d bytes", RuleFileMaxBytes)
	}
	fm, body, ok := ParseFrontmatter(raw)
	if !ok {
		return fail("falta el frontmatter (--- … ---)")
	}
	r := Rule{Origin: RuleOriginProject, Source: source, Enabled: true, Match: MatchContains}
	r.Name = strings.ToLower(fm["name"])
	if r.Name == "" {
		r.Name = strings.ToLower(strings.TrimSuffix(filepath.Base(source), ".md"))
	}
	if !ruleNameRe.MatchString(r.Name) {
		return fail("nombre inválido %q (minúsculas, dígitos y guiones, hasta 64)", r.Name)
	}
	switch e := RuleEvent(fm["event"]); e {
	case RuleEventBash, RuleEventFile, RuleEventPrompt, RuleEventStop, RuleEventAny:
		r.Event = e
	default:
		return fail("event inválido %q (bash|file|prompt|stop|any)", fm["event"])
	}
	if m := fm["match"]; m != "" {
		switch MatchKind(m) {
		case MatchContains, MatchRegex:
			r.Match = MatchKind(m)
		default:
			return fail("match inválido %q (contains|regex)", m)
		}
	}
	switch a := RuleAction(fm["action"]); a {
	case RuleWarn, RuleBlock:
		r.Action = a
	default:
		return fail("action inválida %q (warn|block)", fm["action"])
	}
	if v, set := fm["enabled"]; set {
		switch strings.ToLower(v) {
		case "false", "no", "0":
			r.Enabled = false
		case "true", "yes", "1", "":
		default:
			return fail("enabled inválido %q", v)
		}
	}
	r.Pattern = fm["pattern"]
	if strings.TrimSpace(r.Pattern) == "" {
		return fail("pattern vacío")
	}
	if len([]rune(r.Pattern)) > RulePatternMaxRunes {
		return fail("pattern supera %d caracteres", RulePatternMaxRunes)
	}
	r.Overrides = strings.ToLower(fm["overrides"])
	r.Message = capBytes(strings.TrimSpace(StripTerminalControls(body)), RuleMessageMaxBytes)
	if err := r.Compile(); err != nil {
		return fail("%v", err)
	}
	return r, nil
}

// Compile prepara la expresión regular de una regla leída de la caché.
// RE2 garantiza tiempo lineal: no hay backtracking catastrófico.
func (r *Rule) Compile() error {
	if r.Match != MatchRegex {
		return nil
	}
	re, err := regexp.Compile(r.Pattern)
	if err != nil {
		return fmt.Errorf("regex inválida: %v", err)
	}
	r.re = re
	return nil
}

func capBytes(s string, max int) string {
	if len(s) <= max {
		return s
	}
	cut := max
	for cut > 0 && !isRuneStart(s[cut]) {
		cut--
	}
	return s[:cut]
}

func isRuneStart(b byte) bool { return b&0xC0 != 0x80 }

// EvaluateRules evalúa rules (la de serie primero, después las propias en
// el orden recibido) y devuelve la decisión más restrictiva: block > warn
// > allow; con empate gana la primera. Una regla propia con
// `overrides: <nombre>` sustituye a la regla de serie de ese nombre.
func EvaluateRules(target RuleEvent, in RuleInput, rules []Rule) RuleVerdict {
	overridden := map[string]bool{}
	for _, r := range rules {
		if r.Origin != RuleOriginBuiltin && r.Overrides != "" {
			overridden[r.Overrides] = true
		}
	}
	best := RuleVerdict{Action: RuleAllow}
	for _, r := range rules {
		if !r.Enabled || (r.Origin == RuleOriginBuiltin && overridden[r.Name]) {
			continue
		}
		if r.Event != target && r.Event != RuleEventAny {
			continue
		}
		action, detail := r.evaluate(target, in)
		if action == RuleWarn || action == RuleBlock {
			best.NativeRestricted = best.NativeRestricted || nativeToolRule(r.Name) || nativeToolRule(r.Overrides)
		}
		if rank(action) <= rank(best.Action) {
			continue
		}
		msg := r.Message
		if msg == "" {
			msg = detail
		}
		best.Action, best.Rule, best.Reason = action, r.Name, ruleReason(action, r.Name, msg)
	}
	return best
}

func nativeToolRule(name string) bool {
	switch name {
	case NativeReadOverShellRule, NativeEditOverScriptsRule, GraphBeforeGrepRule:
		return true
	}
	return false
}

func rank(a RuleAction) int {
	switch a {
	case RuleBlock:
		return 2
	case RuleWarn:
		return 1
	}
	return 0
}

func ruleReason(action RuleAction, name, msg string) string {
	if action == RuleBlock {
		return fmt.Sprintf("gomemory expand · regla %s: %s. Si es intencionado, ejecútalo tú en tu terminal o desactiva la regla (mem expand off rules).", name, strings.TrimSuffix(msg, "."))
	}
	return fmt.Sprintf("regla %s: %s", name, msg)
}

func (r Rule) evaluate(target RuleEvent, in RuleInput) (RuleAction, string) {
	if r.builtin != nil {
		return r.builtin(in)
	}
	if r.Match == MatchRegex && r.re == nil && r.Compile() != nil {
		return RuleAllow, ""
	}
	for _, text := range ruleTexts(target, in) {
		if text == "" {
			continue
		}
		if r.Match == MatchRegex {
			if r.re.MatchString(text) {
				return r.Action, ""
			}
		} else if strings.Contains(strings.ToLower(text), strings.ToLower(r.Pattern)) {
			return r.Action, ""
		}
	}
	return RuleAllow, ""
}

// ruleTexts devuelve los textos que se comparan con el patrón. En file,
// cada ruta y el contenido se evalúan por separado, para que `\.env$` se
// refiera a la ruta y no al final de todo el texto.
func ruleTexts(target RuleEvent, in RuleInput) []string {
	switch target {
	case RuleEventBash:
		return []string{in.Command}
	case RuleEventFile:
		return append(append([]string{}, in.FilePaths...), in.Content)
	case RuleEventPrompt:
		return []string{in.Prompt}
	case RuleEventStop:
		return []string{in.LastMessage}
	}
	return nil
}

// BuiltinRules devuelve las reglas de serie: destructive-shell,
// graph-before-grep (HCD-027), native-edit-over-scripts (HCD-001) y
// native-read-over-shell.
func BuiltinRules() []Rule {
	return []Rule{{
		Name:    "destructive-shell",
		Event:   RuleEventBash,
		Action:  RuleBlock,
		Enabled: true,
		Origin:  RuleOriginBuiltin,
		Message: "",
		builtin: evalDestructiveShell,
	}, {
		Name:    GraphBeforeGrepRule,
		Event:   RuleEventBash,
		Action:  RuleBlock,
		Enabled: true,
		Origin:  RuleOriginBuiltin,
		builtin: evalGraphBeforeGrep,
	}, {
		Name:    NativeEditOverScriptsRule,
		Event:   RuleEventBash,
		Action:  RuleBlock,
		Enabled: true,
		Origin:  RuleOriginBuiltin,
		builtin: evalNativeEditOverScripts,
	}, {
		Name:    NativeReadOverShellRule,
		Event:   RuleEventBash,
		Action:  RuleBlock,
		Enabled: true,
		Origin:  RuleOriginBuiltin,
		builtin: evalNativeReadOverShell,
	}}
}

// ParseApplyPatch extrae de un parche de Codex (apply_patch) las rutas de
// sus cabeceras y el contenido añadido (líneas `+`), para evaluar reglas
// file en Codex (research R7; parches reales en evidence/codex-probe.md).
func ParseApplyPatch(patch string) (paths []string, body string) {
	if !strings.Contains(patch, "*** Begin Patch") {
		return nil, ""
	}
	var added []string
	for _, line := range strings.Split(patch, "\n") {
		switch {
		case strings.HasPrefix(line, "*** Add File: "):
			paths = append(paths, strings.TrimPrefix(line, "*** Add File: "))
		case strings.HasPrefix(line, "*** Update File: "):
			paths = append(paths, strings.TrimPrefix(line, "*** Update File: "))
		case strings.HasPrefix(line, "*** Delete File: "):
			paths = append(paths, strings.TrimPrefix(line, "*** Delete File: "))
		case strings.HasPrefix(line, "*** Move to: "):
			paths = append(paths, strings.TrimPrefix(line, "*** Move to: "))
		case strings.HasPrefix(line, "+"):
			added = append(added, strings.TrimPrefix(line, "+"))
		}
	}
	return paths, strings.Join(added, "\n")
}
