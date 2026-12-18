package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"mem/adapters/primary/console"
	"mem/adapters/primary/setup"
	"mem/adapters/secondary/atomicfs"
	"mem/adapters/secondary/persistence"
	"mem/domain"
)

// globalScopeAgents son los agentes que soportan registrar gomemory una sola
// vez a nivel de usuario/máquina, en vez de por proyecto (ver
// specs/005-global-mcp-store). Cursor no tiene un
// mecanismo de config MCP a nivel de usuario conocido — se documenta como
// limitación de esos agentes, no de gomemory (contracts/cli-contracts.md).
//
// OpenCode se confirmó empíricamente con `opencode debug config`: mergea
// ~/.config/opencode/opencode.json (scope usuario) con el opencode.json del
// proyecto, mismo esquema "mcp". La limitación documentada en
// specs/005-global-mcp-store/tasks.md T027 quedó obsoleta.
// globalHookWriters asocia cada agente con el mecanismo que le escribe sus
// hooks de ámbito de usuario. La correspondencia vive en una tabla y no fijada
// en el flujo (FR-019): un agente sin entrada aquí simplemente no recibe hooks
// globales, y eso es un dato consultable, no una omisión escondida en un if.
var globalHookWriters = map[string]func(home string, ref setup.AgentRef) error{
	"claude": setup.WriteClaudeHooksGlobal,
}

var globalScopeAgents = map[string]bool{
	"claude":   true,
	"codex":    true,
	"opencode": true,
	"agy":      true,
}

// defaultAgentList es el valor por defecto de --agents.
//
// Codex entró aquí al cerrarse su ciclo de inyección por turno. Antes estaba
// declarado en globalScopeAgents pero ausente del defecto, así que
// `mem setup-mcp --scope global` sin argumentos no lo registraba nunca: quien
// no supiera pasar `--agents codex` se quedaba sin su ciclo de memoria entero,
// y nada lo advertía porque el comando terminaba en éxito.
//
// La invariante que lo sostiene está en TestAgentesPorDefecto_IncluyenCodex:
// todo agente del defecto debe existir en globalScopeAgents, para que este
// valor no pueda volver a prometer lo que el flujo no cumple.
//
// agy entró por el mismo motivo (HCD-021); setupAgyGlobal no crea su
// configuración en máquinas donde agy no está instalado.
const defaultAgentList = "opencode,claude,codex,agy"

var codexConfigMu sync.Mutex

func CmdMCPSetup(deps *Deps, args []string) {
	fs := newFlagSet("setup-mcp", flag.ContinueOnError)
	target := fs.String("target", ".", "Directorio del proyecto donde instalar configs (solo aplica a --scope project)")
	agents := fs.String("agents", defaultAgentList, "Agentes objetivo (separados por coma): opencode, claude, cursor, codex, agy, all")
	scope := fs.String("scope", "project", "project (default, por repo) o global (una vez por máquina — claude, codex, opencode)")
	if err := fs.Parse(args); err != nil {
		return
	}

	agentList := strings.Split(*agents, ",")
	// Reporte sin preguntas: se presenta completo, con la estructura de Layout
	// (como mem doctor).
	console.BeginPage()
	defer console.EndPage()

	if *scope == "global" {
		runGlobalScopeSetup(agentList)
		return
	}
	if *scope != "project" {
		fail("--scope inválido: %q (valores válidos: project, global)", *scope)
	}

	root := *target
	if root == "." {
		var err error
		root, err = deps.ProjectRepo.FindRoot()
		if err != nil {
			root = "."
		}
	}

	absRoot, err := filepath.Abs(root)
	if err != nil {
		fail("ruta inválida: %v", err)
	}

	humanf("Agentes (proyecto %s):\n", displayPath(absRoot))

	generated := 0

	for _, agent := range agentList {
		agent = strings.TrimSpace(agent)
		switch agent {
		case "opencode":
			if setupOpenCode(absRoot) {
				generated++
			}
		case "claude":
			if setupClaude(absRoot) {
				generated++
			}
		case "cursor":
			if setupCursor(absRoot) {
				generated++
			}
		case "codex":
			if setupCodex(absRoot) {
				generated++
			}
		case "all":
			if setupOpenCode(absRoot) {
				generated++
			}
			if setupClaude(absRoot) {
				generated++
			}
			if setupCursor(absRoot) {
				generated++
			}
			if setupCodex(absRoot) {
				generated++
			}
		default:
			humanf("  ⚠ Agente desconocido: %s (opciones: opencode, claude, cursor, codex, all)\n", agent)
		}
	}

	humanln()
	if generated > 0 {
		humanf("✓ %d configuraciones MCP generadas. Reinicia el agente para que las detecte.\n", generated)
	} else {
		humanln("○ No se generaron configuraciones nuevas (ya existen o agentes no encontrados).")
	}
}

// skillSummary resume en una línea los archivos instalados de una familia de
// habilidades: cuántos son y en qué carpetas, en vez de una línea por archivo.
// Devuelve false si la familia no escribió nada.
func skillSummary(label string, paths []string) bool {
	if len(paths) == 0 {
		return false
	}
	var dirs []string
	seen := map[string]bool{}
	for _, p := range paths {
		dir := filepath.Dir(p)
		for _, anchor := range []string{"skills", "commands", "agents"} {
			if i := strings.LastIndex(p, string(filepath.Separator)+anchor+string(filepath.Separator)); i >= 0 {
				dir = p[:i+len(anchor)+1]
				break
			}
		}
		if d := displayPath(dir); !seen[d] {
			seen[d] = true
			dirs = append(dirs, d)
		}
	}
	humanf("  ✓ %s: %d archivo(s) en %s\n", label, len(paths), strings.Join(dirs, ", "))
	return true
}

// runGlobalScopeSetup registra gomemory una sola vez a nivel de usuario, para
// los agentes que lo soportan. cwd es irrelevante aquí: no hay "target",
// porque el registro global aplica a todos los proyectos por igual.
func runGlobalScopeSetup(agentList []string) map[string]bool {
	humanln("Agentes (scope global, una vez para todos los proyectos):")

	ref := binRefFor(".")
	generated := 0
	solicitados := map[string]bool{}
	registered := map[string]bool{}

	for _, agent := range agentList {
		agent = strings.TrimSpace(agent)
		if agent == "all" {
			for a := range globalScopeAgents {
				solicitados[a] = true
				registered[a] = runGlobalScopeAgent(a, ref)
				if registered[a] {
					generated++
				}
			}
			continue
		}
		if !globalScopeAgents[agent] {
			humanf("  ⚠ %s no soporta --scope global (solo por proyecto): usa 'mem setup-mcp --scope project --agents %s --target <dir>'\n", agent, agent)
			continue
		}
		solicitados[agent] = true
		registered[agent] = runGlobalScopeAgent(agent, ref)
		if registered[agent] {
			generated++
		}
	}

	// Hooks del modo plan atómico en ámbito de usuario (feature 019, Historia
	// 4): independiente de si el registro MCP tuvo éxito (no depende de que
	// el CLI `claude` esté en PATH), recorre los agentes del registro de
	// capacidades que declaren ámbito de usuario y les escribe los hooks —
	// mismo mecanismo, misma idempotencia, que el ámbito de proyecto. Sin
	// esto, "habilitar una vez" solo cubría el texto, nunca el determinismo
	// de la Historia 1 (research.md §7).
	// Hooks del modo plan en ámbito de usuario, para los agentes SOLICITADOS.
	//
	// El bucle recorría el registro de capacidades pero fijaba el nombre de un
	// agente e ignoraba la selección recibida: parecía genérico y no lo era.
	// El efecto no era cosmético — creaba el directorio de configuración de un
	// agente que nadie había pedido, y eso hacía que InstallAtomicPlanGlobal,
	// que solo escribe donde el directorio ya existe, lo encontrara recién
	// creado y añadiera dos artefactos más. Un filtro fijo en cascada hacia
	// tres archivos ajenos a la petición.
	//
	// Ahora el despacho va por tabla: un agente con escritor de hooks de ámbito
	// de usuario lo recibe si fue solicitado, y ninguno más.
	humanln()
	humanln("Integración:")
	if home, homeErr := os.UserHomeDir(); homeErr == nil {
		for _, agent := range domain.KnownAgents {
			if !solicitados[agent.Name] || !agent.Scopes[domain.ScopeUser] {
				continue
			}
			escribir, tiene := globalHookWriters[agent.Name]
			if !tiene {
				continue // sin mecanismo de hooks globales: declarado, no omitido
			}
			agentRef := setup.AgentRef{HookCommand: ref.HookCommand, MCPCommand: ref.MCPCommand, MCPArgs: ref.MCPArgs}
			if err := escribir(home, agentRef); err != nil {
				humanf("  ⚠ hooks de modo plan (scope global, %s): %v\n", agent.Name, err)
			} else {
				humanf("  ✓ hooks de modo plan: %s\n", displayPath(filepath.Join(home, ".claude", "settings.json")))
				// Un proyecto instalado cuando el global no tenía estos hooks
				// los registró él mismo; ahora correrían dos veces. Solo se
				// conoce el proyecto del cwd: los demás los corrige su
				// `mem update` (feature 035, FR-001).
				if agent.Name == "claude" {
					if root, err := persistence.FindRoot(); err == nil {
						dedupProjectHooksReport(root)
					}
				}
			}
		}
	}

	// Planificación atómica en scope global (spec 013, Historia 3): además del
	// registro del servidor MCP, se instala el envoltorio nativo de cada agente.
	// El protocolo y el baseline llegan por MCP, hooks y contexto, así que los
	// bloques que dejaron versiones anteriores se retiran con copia (HCD-009).
	//
	// Cursor queda deliberadamente fuera: no aparece en globalScopeAgents
	// porque no tiene un scope de usuario equivalente. Se configura por
	// proyecto y recibe el protocolo en el initialize de MCP.
	written, err := setup.InstallAtomicPlanGlobal(PlanMethod())
	if err != nil {
		humanf("  ⚠ planificación atómica (scope global): %v\n", err)
	}
	if home, homeErr := os.UserHomeDir(); homeErr == nil {
		retired, errs := retireGlobalBlocks(setup.GlobalInstructionPaths(home, solicitados), time.Now().Format("20060102-150405"))
		for _, p := range retired {
			humanf("  ✓ bloques de gomemory retirados de %s (copia junto al archivo)\n", displayPath(p))
		}
		for _, e := range errs {
			humanf("  ⚠ %v\n", e)
		}
		omitidos := map[string]bool{}
		for _, agent := range domain.KnownAgents {
			omitidos[agent.Name] = !solicitados[agent.Name]
		}
		for _, p := range omittedGlobalBlocks(setup.GlobalInstructionPaths(home, omitidos)) {
			humanf("  ○ %s conserva bloques de gomemory: su agente no se eligió\n", displayPath(p))
		}
	}
	humanln()
	humanln("Habilidades:")
	skillsWritten := false
	skillsWritten = skillSummary("planificación atómica", written) || skillsWritten

	// Guía de revisión adversarial por consenso (spec 027, FR-044): se
	// distribuye solo en scope global y no por proyecto, porque es un protocolo
	// de trabajo del usuario, no configuración de un repositorio concreto.
	//
	// Es autosuficiente: no depende de las herramientas de gomemory ni de que
	// haya memoria persistente, así que instalarla no promete nada que el
	// binario no pueda cumplir hoy.
	skills, err := setup.InstallAdversarialReviewSkill(embeddedTemplate("adversarial-consensus-review/SKILL.md"))
	if err != nil {
		humanf("  ⚠ revisión adversarial (scope global): %v\n", err)
	}
	skillsWritten = skillSummary("revisión adversarial", skills) || skillsWritten
	written = append(written, skills...)

	// Subagente splash (HCD-047): el revisor sin contexto, definido como agente
	// propio en los cuatro runtimes (Codex y agy desde HCD-051).
	splash, err := setup.InstallSplashAgent(map[string]string{
		"claude":   embeddedTemplate("agents/claude/splash.md"),
		"opencode": embeddedTemplate("agents/opencode/splash.md"),
		"codex":    embeddedTemplate("agents/codex/splash.toml"),
		"agy":      embeddedTemplate("agents/agy/splash.md"),
	})
	if err != nil {
		humanf("  ⚠ agente splash (scope global): %v\n", err)
	}
	skillsWritten = skillSummary("agente splash", splash) || skillsWritten
	written = append(written, splash...)

	// Auditoría defensiva multilenguaje: mismo canal y mismo criterio de ámbito
	// que la revisión adversarial — es un método de trabajo del usuario.
	auditoria, err := setup.InstallDefensiveQASkill(embeddedTemplate("defensive-qa-audit/SKILL.md"))
	if err != nil {
		humanf("  ⚠ auditoría defensiva (scope global): %v\n", err)
	}
	skillsWritten = skillSummary("auditoría defensiva", auditoria) || skillsWritten
	written = append(written, auditoria...)

	// Diseño y revisión de sistemas de datos (HCD-078): mismo canal y ámbito.
	datos, err := setup.InstallDataIntensiveDesignSkill(embeddedTemplate("data-intensive-design/SKILL.md"))
	if err != nil {
		humanf("  ⚠ diseño de sistemas de datos (scope global): %v\n", err)
	}
	skillsWritten = skillSummary("diseño de sistemas de datos", datos) || skillsWritten
	written = append(written, datos...)

	release, err := setup.InstallGitlabReleaseSkill(embeddedTemplate("gitlab-release/SKILL.md"))
	if err != nil {
		humanf("  ⚠ gitlab-release (scope global): %v\n", err)
	}
	skillsWritten = skillSummary("gitlab-release", release) || skillsWritten
	written = append(written, release...)

	// Socratica: habilidad más envoltorios finos de /socratica, /socratic-q y /socratica-hu,
	// por el mismo canal y con el mismo criterio de ámbito.
	socratica, err := setup.InstallSocraticaSkill(embeddedTemplate("socratica/SKILL.md"), map[string]string{
		"socratica.md":  embeddedTemplate("socratica/commands/socratica.md"),
		"socratic-q.md": embeddedTemplate("socratica/commands/socratic-q.md"),
		// Modo specify (feature 042): Claude Code y OpenCode.
		"socratica-hu.md": embeddedTemplate("socratica/commands/socratica-hu.md"),
	})
	if err != nil {
		humanf("  ⚠ socratica (scope global): %v\n", err)
	}
	skillsWritten = skillSummary("socratica", socratica) || skillsWritten
	written = append(written, socratica...)

	hcdPaths, hcdErr := installHCDSkills()
	if hcdErr != nil {
		humanf("  ⚠ HCD skills: %v\n", hcdErr)
	}
	skillsWritten = skillSummary("HCD", hcdPaths) || skillsWritten
	written = append(written, hcdPaths...)

	expanded, err := setup.InstallExpandSkills(expandSkillBodies())
	if err != nil {
		humanf("  ⚠ expand skills: %v\n", err)
	}
	skillsWritten = skillSummary("expand", expanded) || skillsWritten
	written = append(written, expanded...)

	// Habilidades ya existentes hacia Codex y OpenCode. Cierra un hueco abierto
	// desde las features 013/021: gomemory escribía habilidades solo en
	// `.claude/skills/`, así que estos dos agentes nunca recibieron el método de
	// descomposición ni la constitución como habilidad descubrible.
	previas, err := setup.InstallExistingSkillsForAgents(PlanMethod(), setup.ConstitutionSkillBody())
	if err != nil {
		humanf("  ⚠ habilidades existentes (scope global): %v\n", err)
	}
	skillsWritten = skillSummary("constitución y planificación", previas) || skillsWritten
	written = append(written, previas...)
	if !skillsWritten {
		humanln("  ✓ todas al día (sin cambios)")
	}

	humanln()
	if generated > 0 || len(written) > 0 {
		humanf("✓ %d registro(s) global(es) completados. Reinicia el agente para que los detecte.\n", generated)
	} else {
		humanln("○ No se completó ningún registro global nuevo.")
	}
	return registered
}

func runGlobalScopeAgent(agent string, ref BinRef) bool {
	switch agent {
	case "claude":
		return setupClaudeGlobal(ref)
	case "codex":
		return setupCodexGlobal(ref)
	case "opencode":
		return setupOpenCodeGlobal(ref)
	case "agy":
		return setupAgyGlobal(ref)
	default:
		return false
	}
}

// setupOpenCodeGlobal instala el plugin (ya global por naturaleza) y registra
// el MCP en ~/.config/opencode/opencode.json, para todos los proyectos.
func setupOpenCodeGlobal(ref BinRef) bool {
	agentRef := setup.AgentRef{
		HookCommand: ref.HookCommand,
		MCPCommand:  ref.MCPCommand,
		MCPArgs:     ref.MCPArgs,
	}
	if err := setup.InstallOpenCodeGlobal(agentRef); err != nil {
		humanf("  ⚠ opencode: %v\n", err)
		return false
	}
	return true
}

// setupAgyGlobal registra gomemory en ~/.gemini/config, común a todos los
// proyectos de agy, con copia previa de cada archivo que cambie.
func setupAgyGlobal(ref BinRef) bool {
	home, err := os.UserHomeDir()
	if err != nil {
		humanf("  ⚠ agy: no se pudo determinar el home: %v\n", err)
		return false
	}
	// agy va en el defecto de --agents: sin él instalado no se crea su config.
	if !agentDetected(home, "agy") {
		humanln("  ○ agy: no instalado (ni `agy` en el PATH ni ~/.gemini/config); se omite")
		return false
	}
	changed, err := setup.InstallAgyGlobal(home, setup.AgentRef{HookCommand: ref.HookCommand, MCPCommand: ref.MCPCommand, MCPArgs: ref.MCPArgs}, time.Now())
	if err != nil {
		humanf("  ⚠ agy: %v\n", err)
		return false
	}
	if len(changed) == 0 {
		humanln("  ✓ agy: ya registrado en ~/.gemini/config (sin cambios)")
	}
	for _, path := range changed {
		humanf("  ✓ agy: %s\n", displayPath(path))
	}
	return true
}

// setupClaudeGlobal registra gomemory en el scope de usuario de Claude Code
// (aplica a todos los proyectos, `~/.claude.json` → mcpServers.gomemory) vía
// el propio CLI `claude mcp add` — se delega la escritura del archivo a la
// herramienta que lo posee, en vez de que gomemory edite ese JSON a mano
// (es un archivo grande y con formato propio; editarlo directamente arriesga
// corromper estado no relacionado con gomemory).
//
// Antes de registrar, verifica si ya existe una entrada "gomemory" en scope
// user que apunte a un comando distinto (colisión de nombre con otra
// herramienta, ver FR-008) y se detiene pidiendo resolución manual en vez de
// sobrescribirla en silencio.
func setupClaudeGlobal(ref BinRef) bool {
	if _, err := exec.LookPath("claude"); err != nil {
		humanln("  ⚠ claude: no se encontró el CLI 'claude' en el PATH, no se puede registrar en scope global")
		return false
	}

	existing, err := readClaudeUserMCPEntry("gomemory")
	if err != nil {
		humanf("  ⚠ claude: no se pudo leer ~/.claude.json: %v\n", err)
		return false
	}
	if existing != nil {
		if existing.Command == ref.MCPCommand {
			humanln("  ✓ claude: ya registrado en scope global (~/.claude.json)")
			return true
		}
		humanf("  ⚠ claude: ya existe una entrada global 'gomemory' apuntando a %q (no a %q) — "+
			"probablemente de otra herramienta. Resuélvelo manualmente antes de continuar: "+
			"'claude mcp remove gomemory -s user' o renombra la entrada existente.\n", existing.Command, ref.MCPCommand)
		return false
	}

	cmdArgs := append([]string{"mcp", "add", "-s", "user", "gomemory", ref.MCPCommand}, ref.MCPArgs...)
	cmd := exec.Command("claude", cmdArgs...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		humanf("  ⚠ claude: error al registrar en scope global: %v\n%s\n", err, out)
		return false
	}
	humanln("  ✓ claude: registrado en scope global (~/.claude.json)")
	return true
}

type claudeMCPEntry struct {
	Command string `json:"command"`
}

// claudeUserConfigPath resuelve la ruta de ~/.claude.json. Acepta un override
// por variable de entorno únicamente para poder probar la lógica de
// lectura/conflicto sin tocar el ~/.claude.json real de la máquina que corre
// los tests.
func claudeUserConfigPath() (string, error) {
	if v := os.Getenv("GOMEMORY_CLAUDE_CONFIG"); v != "" {
		return v, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".claude.json"), nil
}

// readClaudeUserMCPEntry lee (sin escribir nada) la entrada `name` del
// mcpServers de nivel usuario en ~/.claude.json, si existe.
func readClaudeUserMCPEntry(name string) (*claudeMCPEntry, error) {
	path, err := claudeUserConfigPath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var doc struct {
		McpServers map[string]claudeMCPEntry `json:"mcpServers"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("parsear ~/.claude.json: %w", err)
	}
	entry, ok := doc.McpServers[name]
	if !ok {
		return nil, nil
	}
	return &entry, nil
}

// setupCodexGlobal simplifica el registro de Codex a una sola tabla TOML
// global `[mcp_servers.gomemory]`, sin `cwd` ni sufijo por proyecto: el
// server ya resuelve el proyecto por git-root del cwd del proceso que Codex
// lance, así que una entrada por proyecto (el esquema anterior,
// `gomemory_<key>` con `cwd` fijo) ya no es necesaria.

func setupCodexGlobal(ref BinRef) bool {
	codexConfigMu.Lock()
	defer codexConfigMu.Unlock()

	homeDir, err := os.UserHomeDir()
	if err != nil {
		humanf("  ⚠ codex: no se pudo determinar el home: %v\n", err)
		return false
	}
	codexDir := filepath.Join(homeDir, ".codex")
	if err := os.MkdirAll(codexDir, 0755); err != nil {
		humanf("  ⚠ codex: error al crear %s: %v\n", codexDir, err)
		return false
	}
	cfgPath := filepath.Join(codexDir, "config.toml")
	hooksPath := filepath.Join(codexDir, "hooks.json")

	data, readErr := os.ReadFile(cfgPath)
	if readErr != nil && !os.IsNotExist(readErr) {
		humanf("  ⚠ codex: error al leer config.toml: %v\n", readErr)
		return false
	}
	originalData := append([]byte(nil), data...)
	original := string(data)
	hooksData, hooksReadErr := os.ReadFile(hooksPath)
	hooksMigrated := 0
	hooksConsolidated := false
	if hooksReadErr == nil {
		candidate, count, migrateErr := consolidateCodexHooks(data, hooksData)
		if migrateErr != nil {
			humanf("  ⚠ codex: hooks.json no se migró; se conserva intacto: %v\n", migrateErr)
		} else {
			original = string(candidate)
			hooksMigrated = count
			hooksConsolidated = true
		}
	} else if !os.IsNotExist(hooksReadErr) {
		humanf("  ⚠ codex: error al leer hooks.json; se conserva intacto: %v\n", hooksReadErr)
	}
	migrated, removed := migrateLegacyCodexTables(original)
	if !hasCodexGlobalTable(migrated) {
		if migrated != "" && !strings.HasSuffix(migrated, "\n") {
			migrated += "\n"
		}
		migrated += fmt.Sprintf("\n[mcp_servers.gomemory]\ncommand = %q\nargs = [%q]\n", ref.MCPCommand, "mcp")
	}

	// El registro MCP da a Codex la CAPACIDAD de consultar memoria; los hooks
	// son los que hacen que gomemory EJERZA su ciclo (inyectar contexto al
	// arrancar, registrar la actividad al cerrar cada turno). Sin ellos, Codex
	// corría sobre un solo canal de cinco y `mem doctor` ni lo reportaba.
	hooksAdded := 0
	if conHooks, añadidos, err := ensureCodexGomemoryHooks([]byte(migrated), ref.MCPCommand); err != nil {
		humanf("  ⚠ codex: no se pudieron registrar los hooks de gomemory; el resto del archivo no se toca: %v\n", err)
	} else {
		migrated = string(conHooks)
		hooksAdded = añadidos
	}

	// HCD-014: el antiguo updatedMCPToolOutput sigue retirado. Solo la versión
	// comprobada recibe el nuevo borde shell continue:false; cada ejecución
	// respeta tool_output_compression y vuelve a comprobar la versión del host.
	shellSupported := setup.CodexShellFeedbackSupported()
	if candidate, changed, err := syncCodexShellFeedbackHook([]byte(migrated), ref.MCPCommand, shellSupported); err == nil && changed {
		migrated = string(candidate)
		if shellSupported {
			humanln("  ✓ codex: hook shell recuperable registrado para la versión comprobada; requiere confiar el hook en Codex")
		} else {
			humanln("  ✓ codex: retirado el hook de salida no compatible con una versión comprobada")
		}
	}

	if migrated == string(originalData) && !hooksConsolidated {
		humanln("  ✓ codex: ~/.codex/config.toml ya tiene el registro global de gomemory")
		return true
	}

	mode := os.FileMode(0644)
	if info, statErr := os.Stat(cfgPath); statErr == nil {
		mode = info.Mode().Perm()
	}
	if removed > 0 || hooksConsolidated || hooksAdded > 0 {
		backupPath, backupErr := backupCodexConfig(cfgPath, originalData, mode)
		if backupErr != nil {
			humanf("  ⚠ codex: no se pudo respaldar config.toml; no se modifica: %v\n", backupErr)
			return false
		}
		humanf("  ✓ codex: respaldo legado creado en %s\n", displayPath(backupPath))
	}
	var hooksBackupPath string
	if hooksConsolidated {
		hooksMode := os.FileMode(0644)
		if info, statErr := os.Stat(hooksPath); statErr == nil {
			hooksMode = info.Mode().Perm()
		}
		var backupErr error
		hooksBackupPath, backupErr = backupExistingFile(hooksPath, hooksData, hooksMode)
		if backupErr != nil {
			humanf("  ⚠ codex: no se pudo respaldar hooks.json; no se modifica: %v\n", backupErr)
			return false
		}
	}

	if err := writeFileAtomic(cfgPath, []byte(migrated), mode); err != nil {
		humanf("  ⚠ codex: error al escribir config.toml: %v\n", err)
		return false
	}
	if hooksBackupPath != "" {
		if err := removeLegacyHooksJSON(hooksPath); err != nil {
			_ = writeFileAtomic(cfgPath, originalData, mode)
			humanf("  ⚠ codex: no se pudo retirar hooks.json; config.toml fue restaurado: %v\n", err)
			return false
		}
		humanf("  ✓ codex: hooks.json consolidado en config.toml (%d grupo(s) añadido(s)); respaldo en %s\n", hooksMigrated, hooksBackupPath)
	}
	if removed > 0 {
		humanf("  ✓ codex: %d registro(s) gomemory_* legado(s) migrado(s)\n", removed)
	}
	if hooksAdded > 0 {
		humanf("  ✓ codex: %d hook(s) del ciclo de gomemory registrado(s) en config.toml\n", hooksAdded)
		humanln("  ○ codex: autoriza los hooks nuevos o actualizados en tu próxima sesión de Codex para que queden activos")
	}
	humanln("  ✓ codex: ~/.codex/config.toml actualizado con registro global (gomemory)")
	return true
}

func migrateLegacyCodexTables(content string) (string, int) {
	lines := strings.SplitAfter(content, "\n")
	var out strings.Builder
	dropping := false
	removed := 0
	for _, line := range lines {
		if isTOMLTableHeader(line) {
			dropping = isLegacyCodexTable(line)
			if dropping {
				removed++
				continue
			}
		}
		if !dropping {
			out.WriteString(line)
		}
	}
	return out.String(), removed
}

func isTOMLTableHeader(line string) bool {
	line = strings.TrimSpace(line)
	if comment := strings.IndexByte(line, '#'); comment >= 0 {
		line = strings.TrimSpace(line[:comment])
	}
	return strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") && !strings.Contains(line, "=")
}

func codexTableKey(line string) string {
	line = strings.TrimSpace(line)
	if comment := strings.IndexByte(line, '#'); comment >= 0 {
		line = strings.TrimSpace(line[:comment])
	}
	const prefix = "[mcp_servers."
	if !strings.HasPrefix(line, prefix) || !strings.HasSuffix(line, "]") {
		return ""
	}
	key := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(line, prefix), "]"))
	if len(key) >= 2 && key[0] == '"' && key[len(key)-1] == '"' {
		key = key[1 : len(key)-1]
	}
	return key
}

func isLegacyCodexTable(line string) bool {
	key := codexTableKey(line)
	return strings.HasPrefix(key, "gomemory_") || strings.HasPrefix(key, `"gomemory_`)
}

func hasCodexGlobalTable(content string) bool {
	for _, line := range strings.Split(content, "\n") {
		if codexTableKey(line) == "gomemory" {
			return true
		}
	}
	return false
}

func backupCodexConfig(path string, data []byte, mode os.FileMode) (string, error) {
	for attempt := 0; attempt < 10; attempt++ {
		stamp := time.Now().UTC().Format("20060102T150405.000000000Z")
		backupPath := fmt.Sprintf("%s.gomemory-legacy-%s.bak", path, stamp)
		f, err := os.OpenFile(backupPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
		if os.IsExist(err) {
			continue
		}
		if err != nil {
			return "", err
		}
		if _, err = f.Write(data); err == nil {
			err = f.Sync()
		}
		closeErr := f.Close()
		if err != nil {
			return "", err
		}
		if closeErr != nil {
			return "", closeErr
		}
		return backupPath, nil
	}
	return "", fmt.Errorf("no se pudo reservar un nombre único para el respaldo")
}

func writeFileAtomic(path string, data []byte, mode os.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".config.toml.gomemory-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	committed := false
	defer func() {
		_ = tmp.Close()
		if !committed {
			_ = os.Remove(tmpPath)
		}
	}()
	if err := tmp.Chmod(mode); err != nil {
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := atomicfs.Replace(tmpPath, path); err != nil {
		return err
	}
	committed = true
	return nil
}

func setupOpenCode(root string) bool {
	br := binRefFor(root)
	ref := setup.AgentRef{
		HookCommand: br.HookCommand,
		MCPCommand:  br.MCPCommand,
		MCPArgs:     br.MCPArgs,
	}
	if err := setup.WriteOpenCodeMCP(root, ref); err != nil {
		humanf("  ⚠ opencode: %v\n", err)
		return false
	}
	humanf("  ✓ opencode: MCP configurado en %s\n", filepath.Join(root, "opencode.json"))
	return true
}

func setupClaude(root string) bool {
	ref := binRefFor(root)
	mcpPath, err := setup.AgentConfigPath(root, ".mcp.json")
	if err != nil {
		humanf("  ⚠ claude: %v\n", err)
		return false
	}
	if data, err := os.ReadFile(mcpPath); err == nil {
		var existing map[string]interface{}
		if json.Unmarshal(data, &existing) == nil {
			if ms, ok := existing["mcpServers"].(map[string]interface{}); ok {
				if _, has := ms["gomemory"]; has {
					humanln("  ✓ claude: .mcp.json ya configurado")
					return true
				}
			}
		}
	}

	mcpCfg := map[string]interface{}{
		"mcpServers": map[string]interface{}{
			"gomemory": map[string]interface{}{
				"command": ref.MCPCommand,
				"args":    ref.MCPArgs,
			},
		},
	}
	data, _ := json.MarshalIndent(mcpCfg, "", "  ")
	if err := setup.WriteConfigFile(mcpPath, data); err != nil {
		humanf("  ⚠ claude: error al escribir .mcp.json: %v\n", err)
		return false
	}
	humanln("  ✓ claude: .mcp.json creado/actualizado")

	return true
}

func setupCursor(root string) bool {
	ref := binRefFor(root)
	mcpPath, err := setup.AgentConfigPath(root, ".cursor", "mcp.json")
	if err != nil {
		humanf("  ⚠ cursor: %v\n", err)
		return false
	}
	if err := os.MkdirAll(filepath.Dir(mcpPath), 0755); err != nil {
		humanf("  ⚠ cursor: error al crear directorio: %v\n", err)
		return false
	}

	mcpCfg := map[string]interface{}{
		"mcpServers": map[string]interface{}{
			"gomemory": map[string]interface{}{
				"command": ref.MCPCommand,
				"args":    ref.MCPArgs,
			},
		},
	}

	var existing map[string]interface{}
	if data, _ := os.ReadFile(mcpPath); data != nil {
		if err := json.Unmarshal(data, &existing); err != nil {
			humanf("  ⚠ cursor: configuración inválida: %v\n", err)
			return false
		}
	}
	if existing == nil {
		existing = mcpCfg
	} else {
		ms, _ := existing["mcpServers"].(map[string]interface{})
		if ms == nil {
			ms = make(map[string]interface{})
		}
		if _, has := ms["gomemory"]; has {
			humanln("  ✓ cursor: .cursor/mcp.json ya configurado")
			return true
		}
		ms["gomemory"] = map[string]interface{}{
			"command": ref.MCPCommand,
			"args":    ref.MCPArgs,
		}
		existing["mcpServers"] = ms
	}

	data, _ := json.MarshalIndent(existing, "", "  ")
	if err := setup.WriteConfigFile(mcpPath, data); err != nil {
		humanf("  ⚠ cursor: error al escribir .cursor/mcp.json: %v\n", err)
		return false
	}
	humanln("  ✓ cursor: .cursor/mcp.json creado/actualizado")
	return true
}

func setupCodex(root string) bool {
	humanln("  ○ codex: el registro MCP es global; se reutiliza para todos los proyectos")
	return setupCodexGlobal(binRefFor(root))
}

// RunGlobalScopeSetupForTest expone el registro de ámbito global a los
// contratos de tests/contract, que viven fuera del paquete. No añade
// comportamiento: solo hace verificable el contrato C8.
func RunGlobalScopeSetupForTest(agents []string) { runGlobalScopeSetup(agents) }

// expandSkillBodies devuelve las cinco skills de expand (feature 040,
// FR-019) desde la plantilla embebida.
func expandSkillBodies() map[string]string {
	bodies := map[string]string{}
	for _, name := range []string{"verify-loop", "search-first", "iterative-retrieval", "strategic-compact", "instincts"} {
		bodies[name] = embeddedTemplate("expand/" + name + "/SKILL.md")
	}
	return bodies
}

// installHCDSkills escribe las skills HCD y sus comandos de OpenCode en los
// harness presentes. Viven en el HOME, así que las instalan los dos ámbitos.
// globalOnlySkillBodies son las skills que solo instala el alcance global
// (runGlobalScopeSetup), con los mismos bytes que escribe ese flujo.
func globalOnlySkillBodies() map[string]string {
	bodies := setup.ExistingSkillBodies(PlanMethod(), setup.ConstitutionSkillBody())
	for _, name := range []string{
		"adversarial-consensus-review",
		"defensive-qa-audit",
		"data-intensive-design",
		"gitlab-release",
		"socratica",
	} {
		bodies[name] = embeddedTemplate(name + "/SKILL.md")
	}
	return bodies
}

// refreshManagedGlobalSkills actualiza las copias íntegras ya instaladas de
// esas skills e informa las que conserva (HCD-112).
func refreshManagedGlobalSkills() error {
	r, err := setup.RefreshManagedGlobalSkills(globalOnlySkillBodies())
	if len(r.Updated) > 0 {
		humanf("  ✓ Skills globales actualizadas: %d archivo(s)\n", len(r.Updated))
	}
	for _, dir := range r.Kept {
		humanf("  ○ %s se conserva: está editada o no tiene marca de gomemory\n", displayPath(dir))
	}
	return err
}

func installHCDSkills() ([]string, error) {
	bodies, wrappers := map[string]string{}, map[string]string{}
	for _, name := range setup.HCDSkillNames {
		bodies[name] = embeddedTemplate("hcd/" + name + "/SKILL.md")
		wrappers[name+".md"] = embeddedTemplate("hcd/commands/" + name + ".md")
	}
	return setup.InstallHCDSkills(bodies, wrappers)
}
