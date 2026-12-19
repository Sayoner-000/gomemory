package main

import (
	"context"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"mem/adapters/primary/cli"
	"mem/adapters/primary/setup"
	"mem/adapters/primary/tui"
	"mem/adapters/secondary/agentconfig"
	"mem/adapters/secondary/codegraph"
	"mem/adapters/secondary/expandstate"
	"mem/adapters/secondary/persistence"
	"mem/adapters/secondary/release"
	"mem/adapters/secondary/rulesfs"
	"mem/application/ports"
	"mem/application/usecases"
	"mem/domain"
)

const (
	releaseQueryTimeout = 5 * time.Second
	releaseRepo         = "Sayoner-000/gomemory"
)

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func newReleasePort() ports.ReleasePort {
	apiBase := envOr("GOMEMORY_RELEASE_API_BASE", "https://api.github.com")
	downloadBase := envOr("GOMEMORY_RELEASE_DOWNLOAD_BASE", "https://github.com/"+releaseRepo+"/releases")
	return release.New(apiBase, downloadBase, releaseRepo, releaseQueryTimeout)
}

// bootstrapDeps construye Deps para comandos que no requieren un proyecto
// con memoria ya inicializada. ProjectRepo y SettingsRepo no dependen de una
// conexión a base de datos abierta.
func bootstrapDeps() *cli.Deps {
	return &cli.Deps{
		SettingsRepo:    persistence.NewSettingsRepository(),
		ProjectRepo:     persistence.NewProjectRepository(),
		ReleasePort:     newReleasePort(),
		UpdateCheckRepo: persistence.UpdateCheckRepository{},
	}
}

//go:embed all:plugin
var pluginFS embed.FS

//go:embed all:templates
var templatesFS embed.FS

func init() {
	setup.PluginFS = pluginFS
	cli.TemplatesFS = templatesFS
	cli.SetDefaultReleasePort(newReleasePort)
	// Método de planificación atómica (feature 013): se inyecta una sola vez
	// desde la plantilla embebida — fuente única de verdad compartida por
	// `mem plan-context`, la tool MCP get_plan_context y los envoltorios
	// nativos por agente. Si la plantilla faltara, planMethod queda vacío y la
	// cadena degrada emitiendo solo el contexto, sin romper el modo plan.
	if data, err := templatesFS.ReadFile("templates/atomic-plan-method.md"); err == nil {
		cli.SetPlanMethod(string(data))
	}

	// Contenidos por defecto de los documentos fijados (feature 021). La TUI
	// necesita la plantilla para dos cosas: derivar el estado (por defecto vs
	// personalizado) y poder restaurar. Se inyectan aquí, en el composition
	// root, porque es el único lugar con acceso al sistema de archivos
	// embebido; una plantilla ausente degrada con gracia.
	docTemplates := map[string]string{}
	for _, d := range domain.PinnedDocs {
		if data, err := templatesFS.ReadFile("templates/" + d.Template); err == nil {
			docTemplates[d.Template] = string(data)
		}
	}
	tui.DocTemplates = docTemplates
}

// rootIndependentCommands no requieren un .memory/ preexistente: ellos mismos
// lo crean (init, install) o solo escriben configuración de archivos (setup,
// setup-mcp, mcp-setup, help). Despachar sin pasar por FindRoot()/NewContainer.
var rootIndependentCommands = map[string]bool{
	"init":      true,
	"install":   true,
	"setup":     true,
	"setup-mcp": true,
	"mcp-setup": true,
	"help":      true,
	"-h":        true,
	"--help":    true,
	"update":    true,
	// update-check: proceso de fondo que lanza session-start; no necesita la
	// base del proyecto (feature 034).
	"update-check": true,
	// uninstall borra el almacén global: no debe abrir antes la base del
	// proyecto actual (feature 034).
	"uninstall": true,
	// migrate --force descarta el store global previo: si el proceso lo
	// tuviera abierto, Windows no podría borrarlo.
	"migrate":   true,
	"skill":     true,
	"version":   true,
	"--version": true,
	"-v":        true,
}

func main() {
	args, noMotion := cli.PresentationArgs(os.Args[1:])
	os.Args = append(os.Args[:1], args...)
	if noMotion {
		_ = os.Setenv("GOMEMORY_NO_MOTION", "1")
	}
	// code-refresh: proceso de fondo (detached) que mantiene al día tanto el
	// grafo externo (CodeGraph: init autónomo si es proyecto nuevo, sync/index
	// si ya existe) como el índice interno incremental de gomemory (`mem index`),
	// serializados bajo .code-refresh.lock. Best-effort: cualquier fallo → exit 0.
	if len(os.Args) >= 2 && os.Args[1] == "code-refresh" {
		if root, err := persistence.FindRoot(); err == nil {
			s := persistence.ReadSettings(root)
			memDir := filepath.Join(root, persistence.MemDir)
			ctx := context.Background()
			var providers []ports.CodeGraphProvider
			if !s.CodeGraphDisabled {
				providers = codegraph.NewProviders(root, memDir, s.CodeGraphProviders)
			}
			codegraph.RefreshAllWithInternal(ctx, memDir, providers, func(context.Context) {
				db, err := persistence.Open(root)
				if err != nil {
					return
				}
				defer db.Close()
				ix := usecases.NewIndexer(persistence.NewCodeGraphRepository(db), root, persistence.ProjectKey(root))
				_, _ = ix.IndexProject(false)
			})
		}
		os.Exit(0)
	}

	// hook expand (feature 040, research R5): corre antes de cada herramienta,
	// así que arranca sin abrir la base. Solo la abre, de forma perezosa,
	// cuando tiene algo que registrar o que plegar.
	if len(os.Args) >= 3 && os.Args[1] == "hook" && os.Args[2] == "expand" {
		root, err := persistence.FindRoot()
		if err != nil {
			os.Exit(0)
		}
		cli.Run("hook", os.Args[2:], expandHookDeps(root))
		return
	}

	// Un comando desconocido (o independiente del proyecto) no abre la base: el
	// despachador da el error de siempre sin crear un store (HCD-081).
	if len(os.Args) >= 2 && (rootIndependentCommands[os.Args[1]] || !cli.IsCommand(os.Args[1])) {
		cli.Run(os.Args[1], os.Args[2:], bootstrapDeps())
		return
	}

	if len(os.Args) < 2 {
		root, err := persistence.FindRoot()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: no se pudo determinar el directorio de trabajo: %v\n", err)
			os.Exit(1)
		}

		container, err := NewContainer(root, "tui")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error al abrir TUI: %v\n", err)
			os.Exit(1)
		}
		defer closeContainer(container)

		cli.PrintPassiveUpdateNotice(container.ToDeps(), "", nil)
		if err := container.RunTUI(); err != nil {
			fmt.Fprintf(os.Stderr, "Error en TUI: %v\n", err)
			os.Exit(1)
		}
		return
	}

	root, err := resolveRootForCommand(os.Args[1], os.Args[2:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: no se pudo determinar el directorio de trabajo: %v\n", err)
		os.Exit(1)
	}

	container, err := NewContainer(root, channelForCommand(os.Args[1]))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error al inicializar: %v\n", err)
		os.Exit(1)
	}
	defer closeContainer(container)

	cli.Run(os.Args[1], os.Args[2:], container.ToDeps())
}

// expandHookDeps construye las dependencias de la ruta ligera de
// `mem hook expand`: todo lo que vive en archivos, más ExpandFull para abrir
// el container completo solo si hace falta. El proceso del hook termina con
// os.Exit, que cierra la base al salir.
func expandHookDeps(root string) *cli.Deps {
	deps := bootstrapDeps()
	memDir := filepath.Join(root, persistence.MemDir)
	deps.Root = root
	deps.Project = persistence.ProjectKey(root)
	deps.ExpandQueue = expandstate.NewQueue(memDir)
	deps.ExpandCommandOrigin = func() string { return instinctCommandOrigin(root) }
	deps.ShieldState = expandstate.NewShieldState(memDir)
	deps.RuleSource = rulesfs.New()
	deps.AgentConfig = agentconfig.New(agentHome(), root)
	// El plegado diferido puede seguir vivo en su goroutine cuando el
	// registrador lo pide: la apertura se hace una sola vez y bajo candado.
	var (
		mu      sync.Mutex
		full    *cli.Deps
		fullErr error
	)
	deps.ExpandFull = func() (*cli.Deps, error) {
		mu.Lock()
		defer mu.Unlock()
		if full == nil && fullErr == nil {
			c, err := NewContainer(root, "hook")
			if err != nil {
				fullErr = err
			} else {
				full = c.ToDeps()
			}
		}
		return full, fullErr
	}
	return deps
}

// closeContainer cierra la base de datos y deja constancia en stderr si falla:
// stdout queda libre para los hooks que emiten JSON.
func closeContainer(c *Container) {
	if err := c.Close(); err != nil {
		fmt.Fprintf(os.Stderr, "Aviso: no se pudo cerrar la base de datos: %v\n", err)
	}
}

// resolveRootForCommand determina la raíz de proyecto a usar antes de
// construir el Container. Por defecto resuelve por FindRoot() (git root o
// cwd — ver adapters/secondary/persistence.FindProjectRoot). El comando
// "mcp" es la única excepción: si trae --root explícito, ese valor manda,
// porque el proceso que lo lanza (un cliente MCP) puede no fijar el cwd al
// proyecto. Sin este caso especial, --root solo afectaría qué "project" ve
// CmdMCP internamente, pero no cambiaría a qué base de datos se conecta el
// Container ya construido — un desajuste real que este fix cierra.
func resolveRootForCommand(command string, args []string) (string, error) {
	if command == "mcp" {
		for i, a := range args {
			if a == "--root" && i+1 < len(args) {
				return filepath.Abs(args[i+1])
			}
			if v, ok := strings.CutPrefix(a, "--root="); ok {
				return filepath.Abs(v)
			}
		}
	}
	return persistence.FindRoot()
}

// channelForCommand traduce el subcomando invocado a la etiqueta de canal que
// se fija en NewContainer (feature 020). Es una traducción de hecho, no una
// lista cerrada: un subcomando no listado aquí simplemente cae en "cli", que
// es correcto — la etiqueta es descriptiva, no una autorización (FR-004).
func channelForCommand(command string) string {
	switch command {
	case "hook":
		return "hook"
	case "mcp":
		return "mcp"
	case "tui":
		return "tui"
	default:
		return "cli"
	}
}
