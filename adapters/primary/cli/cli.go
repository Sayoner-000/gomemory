package cli

import (
	"fmt"
	"os"
	"strings"

	"mem/adapters/primary/console"

	"mem/adapters/primary/tui"
	"mem/version"
)

func LaunchTUI(deps *Deps) {
	root, err := deps.ProjectRepo.FindRoot()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: no se pudo determinar el directorio de trabajo: %v\n", err)
		os.Exit(1)
	}

	project := deps.ProjectRepo.Key(root)

	var hcdStarter tui.HCDStarter
	if deps.HCD != nil {
		hcdStarter = deps.HCD
	}
	if err := tui.Run(tui.Config{
		MemoryRepo:      deps.MemoryRepo,
		RelationRepo:    deps.RelationRepo,
		SettingsRepo:    deps.SettingsRepo,
		MaintenanceRepo: deps.MaintenanceRepo,
		CodeProvider:    deps.TUIProvider,
		Root:            root,
		Project:         project,
		Usage: tui.UsageDeps{
			HCD:           hcdStarter,
			Socratica:     tui.SocraticaDeps{Flow: deps.Socratica, Launcher: deps.SocraticaExec},
			CodeProviders: deps.TUIProviders,
			SessionRepo:   deps.SessionRepo,
			UsageRepo:     deps.UsageRepo,
			TokenCounter:  deps.TokenCounter,
			Compressor:    deps.Compressor,
			SpecKitReader: deps.SpecKitReader,
		},
	}); err != nil {
		fmt.Fprintf(os.Stderr, "Error en TUI: %v\n", err)
		os.Exit(1)
	}
}

// Usage muestra el índice compacto: una línea por comando, agrupada por
// flujo. Los flags y ejemplos viven en mem help <comando> (helpReference).
func Usage() {
	env := console.DetectEnv()
	text := helpIndexText()
	if env.StdoutTTY && env.Getenv("CI") == "" {
		// La cabecera ya muestra marca y versión; la línea de título sobra.
		_, text, _ = strings.Cut(text, "\n\n")
	}
	fmt.Print(console.NewLayout(env).Document(text))
}

type helpEntry struct{ command, summary string }

var helpIndex = []struct {
	title    string
	commands []helpEntry
}{
	{"MEMORIA DIARIA", []helpEntry{
		{"save", "Guardar un aprendizaje"},
		{"capture", "Guardar con qué, por qué, dónde y qué se aprendió"},
		{"search", "Buscar en la memoria"},
		{"get", "Ver una memoria por ID"},
		{"list", "Memorias recientes (alias: log)"},
		{"compare", "Comparar dos memorias y guardar el veredicto (alias: judge)"},
		{"forget", "Borrar una memoria por ID"},
	}},
	{"CONTEXTO Y AHORRO", []helpEntry{
		{"context", "Contexto de memoria del proyecto"},
		{"plan-context", "Método de planificación atómica más contexto"},
		{"mass", "Ranking de masa de las memorias"},
		{"pack", "Paquetes de contexto: build · show · stats · savings"},
		{"usage", "Tokens ahorrados al emitir contexto"},
	}},
	{"SESIONES", []helpEntry{
		{"session", "Sesiones de trabajo: start · end · list"},
		{"wrap", "Ejecutar un comando y ofrecer guardarlo"},
	}},
	{"REVISIÓN ADVERSARIAL", []helpEntry{
		{"review", "Abrir y seguir revisiones ACR"},
	}},
	{"PROMPTS", []helpEntry{
		{"socratica", "Refinar un prompt con aprobación: refine · pending · history · on/off"},
		{"hcd", "Conducir una unidad de trabajo HCD: start · clarify · review · approve · verify · analyze · close"},
	}},
	{"CÓDIGO Y ARQUITECTURA", []helpEntry{
		{"index", "Indexar el código y los grafos externos"},
	}},
	{"INSTALACIÓN E INTEGRACIÓN", []helpEntry{
		{"install", "Configurar memoria y agentes en un proyecto"},
		{"uninstall", "Desinstalar gomemory"},
		{"update", "Actualizar el binario y la integración"},
		{"doctor", "Diagnóstico de la integración"},
		{"expand", "Supertools: status · on/off · rules · instincts"},
		{"settings", "Ver o cambiar la configuración"},
		{"setup-mcp", "Registrar el servidor MCP en agentes"},
		{"setup", "Instalar el plugin de un agente"},
		{"seed", "Sembrar las memorias por defecto"},
		{"init", "Inicializar el proyecto (opcional)"},
		{"migrate", "Migrar una base legada al store global"},
	}},
	{"DOCUMENTOS Y PORTABILIDAD", []helpEntry{
		{"docs", "Documentos fijados del proyecto"},
		{"constitution", "Constitución vigente"},
		{"playbook", "Playbook HCD del proyecto"},
		{"rules", "Reglas de trabajo vigentes"},
		{"export", "Exportar memorias a JSON portable"},
		{"import", "Importar un bundle JSON"},
	}},
	{"MANTENIMIENTO", []helpEntry{
		{"purge", "Vaciar memorias"},
		{"compact", "Compactar la base de datos"},
		{"gc", "Retirar memorias viejas"},
		{"consolidate", "Fundir memorias redundantes"},
		{"sanitize", "Sanear contenido privado histórico"},
		{"optimize", "Optimizar relaciones, grafos e índices"},
	}},
	{"SISTEMA", []helpEntry{
		{"project", "Proyecto actual y su base"},
		{"tui", "Abrir la interfaz TUI"},
		{"octopus", "Enrutar trabajo: inline o delegar"},
		{"mcp", "Servidor MCP para agentes"},
		{"hook", "Entrada de hooks de agentes (uso interno)"},
		{"version", "Versión instalada"},
	}},
}

func helpIndexText() string {
	var b strings.Builder
	fmt.Fprintf(&b, "gomemory %s — Memoria colectiva para agentes AI\n\n", version.Version)
	b.WriteString("INICIO RÁPIDO\n")
	for _, row := range [][2]string{
		{"mem", "Abrir la interfaz TUI"},
		{"mem install .", "Configurar memoria y agentes en este proyecto"},
		{"mem save \"aprendizaje\"", "Guardar lo que aprendiste"},
		{"mem search \"tema\"", "Recuperarlo después"},
	} {
		fmt.Fprintf(&b, "  %-24s %s\n", row[0], row[1])
	}
	for _, group := range helpIndex {
		b.WriteString("\n" + group.title + "\n")
		for _, entry := range group.commands {
			fmt.Fprintf(&b, "  %-24s %s\n", "mem "+entry.command, entry.summary)
		}
	}
	b.WriteString("\nOPCIONES\n")
	fmt.Fprintf(&b, "  %-24s %s\n", "mem --no-motion <cmd>", "Sin animaciones (conserva los colores)")
	fmt.Fprintf(&b, "  %-24s %s\n", "--json", "Salida legible por máquina donde aplique")
	b.WriteString("\nUsa mem help <comando> para ver flags y ejemplos\n")
	return b.String()
}

func helpReference() string {
	return fmt.Sprintf("gomemory %s — Memoria colectiva para agentes AI\n", version.Version) + `
Uso:
  mem                              Abrir interfaz TUI (sin argumentos abre el menú)

INICIO RÁPIDO
  mem install .                    Configurar memoria y agentes en este proyecto
  mem save -t "Decisión" -y decision "Lo que aprendimos"
  mem search "tema"                Recuperar aprendizajes
  mem help <comando>               Ayuda de una familia de comandos

COMMANDS

  Memoria diaria
  mem save [flags] <texto>         Guardar un aprendizaje
    -t, --title    Título descriptivo
    -y, --type     Tipo: learning|decision|architecture|bugfix|pattern|discovery|preference
    -f, --filepath Archivo relacionado
  mem capture [flags]              Guardar aprendizaje estructurado (What/Why/Where/Learned)
    -w, --what      ¿Qué se hizo?
    -y, --why       ¿Por qué?
    -f, --where     Archivos afectados
    -l, --learned   ¿Qué se aprendió?
    -t, --type      Tipo (default: learning)
    -i              Modo interactivo
  mem search <query>               Buscar en la memoria
  mem get <id>                     Obtener el detalle de una memoria por ID (drill-down, feature 020)
  mem list [-n|--limit N]          Listar memorias recientes
  mem log [-n|--limit N]           Alias de list
  mem compare [flags] <id1> <id2>  Comparar dos memorias y persistir veredicto
    -r, --relation  related|compatible|scoped|conflicts_with|supersedes|not_conflict
    -c, --confidence  Confianza 0.0-1.0 (default: 1.0)
    -m, --reasoning   Razonamiento del veredicto
  mem compare list [-n N]          Listar relaciones guardadas
  mem judge ...                    Alias de compare
  mem forget <id>                  Borrar una memoria por ID (irreversible)

  Contexto y ahorro
  mem context [-w|--write]         Mostrar contexto de memoria
  mem plan-context                 Método de planificación atómica + contexto (modo plan)
  mem mass [--task T] [--top N]    Ranking de masa: centralidad sembrada, no importancia ni corrección
  mem pack build --task T --max-tokens N
                                   Armar un paquete de contexto acotado a la tarea y al presupuesto
  mem pack show|compress|stats|retrieve|savings|tune|purge
                                   Ver, comprimir, medir y recuperar paquetes (savings = ahorro por
                                   compresor; usage = ahorro por emisión de contexto)
  mem usage [--session ID|--all] [--json]
                                   Cuántos tokens ahorró gomemory al emitir contexto (medido)

  Sesiones
  mem session start                Iniciar nueva sesión
  mem session end [-s|--summary]   Finalizar sesión actual
  mem session list [-n N]          Listar sesiones recientes
  mem wrap <comando> [args...]     Ejecutar comando y preguntar si guardar

  Revisión adversarial
  mem review --diff|--commit|--file  Congelar un target y abrir una revisión adversarial (ACR)
  mem review status [<id>]         Etapa de la revisión abierta, o de <id>
  mem review history [--limit N]   Listar revisiones del proyecto
  mem review show <id>             Detalle completo: target, revisores, consenso, correcciones, veredicto

  Instalación e integración
  mem init [--force]               Ya no es obligatorio: el store global se crea solo al primer uso
  mem migrate [--force]            Migrar .memory/mem.db legado (instalación por proyecto) al store global
  mem install [dir]                Instalar gomemory en un proyecto
    --agents a,b  --scope project|global  --yes  --events
                                    Elegir agentes y alcance; --events emite NDJSON v1 sin prompts
  mem uninstall [dir] [--yes]      Desinstalar gomemory por completo (reverso de install)
  mem seed                         Sembrar las memorias por defecto del proyecto actual
  mem setup [--port 9735] <agent>  Instalar plugin para opencode|claude-code (flags ANTES del agente)
  mem setup-mcp [--agents a,b,c]   Configurar MCP: opencode, claude, cursor, codex, all
  mem settings [--auto-approve=true|false] [--show]
                                   Ver o cambiar auto-approve de las tools MCP
  mem expand [status] [--json]     Estado, cableado y activaciones de supertools
  mem expand on|off [rules|shield|flow|instincts]
                                   Activar o desactivar todas o una supertool
  mem expand rules [--json]        Listar reglas y errores
  mem expand rules --check [--event bash|file|prompt|stop] [--json]
                                   Evaluar stdin o diff (0 allow, 1 warn, 2 block, 3 ilegible)
  mem expand instincts list [--json] [--all]
  mem expand instincts confirm|reject|evolve <slug>
                                   Revisar, confirmar, rechazar o convertir en skill
  mem doctor [--shield] [--json]    Diagnóstico del estado de la integración

  Documentos y portabilidad
  mem docs [list]                  Documentos fijados del proyecto (reglas de trabajo, constitución)
    show|export <alias> [-o f]      Ver o exportar el contenido vigente (sin -o: stdout limpio)
    export --all -o <dir>           Exportar todo el catálogo a un directorio
    import <alias> <archivo>        Reemplazar el contenido desde un archivo
    import --topic <clave> <arch>   Importar a cualquier clave, dentro o fuera del catálogo
    reset <alias>                   Restaurar el contenido por defecto
  mem constitution [--sync]        Ver la constitución vigente (atajo de docs show constitution)
                                   --sync la refleja en .specify/memory/constitution.md si hay spec-kit
  mem playbook [--sync]            Ver el Playbook HCD fijado del proyecto
                                   --sync lo exporta a hcd/hcd-playbook.md si existe hcd/
  mem hcd <comando> [unidad]      Motor HCD: ceremonia completa y Vía rápida
                                   Lo conducen las skills /hcd y hcd-*; la terminal es la vía de respaldo
    start --kind fix|feature|evolution|technical --lane fast|full --title "…" --why "…" [--intent "…"]
    show · next [unidad]                            Paso y siguiente skill (no escriben)
    clarify --ask "…" · clarify --id Qn --answer "…"
    review --kind socratic|splash --action <acción> --revision <rev> --operation-id <id> …
    approve --quote "…"                             Aprueba la definición (solo carril full)
    verify --task N[,M] [--expect-fail] -- '<comando>' · verify --task N --manual "…"
    analyze                                         Coherencia de la unidad (no escribe)
    close --quote "…" · cancel --quote "…" · promote
    Comunes: --json --client claude|codex|opencode|antigravity|gemini|pi|terminal|tui (antes de «--»)
  mem rules                        Ver las reglas de trabajo vigentes (atajo de docs show rules)
  mem export [--out <archivo>]     Exportar memorias + relaciones a un JSON portable (cross-OS)
                                   (default gomemory-export-<proyecto>-<YYYYMMDD>.json)
  mem import <archivo>             Importar un bundle al proyecto actual (append con dedup por
                                   contenido, preserva timestamps, remapea proyecto y relaciones)

  Mantenimiento
  mem purge [flags]                Vaciar memorias (proyecto actual por defecto)
    --project <nombre>  Proyecto objetivo (default: actual)
    --all                Purgar TODOS los proyectos del archivo
    --type <tipo>        Filtrar por tipo de memoria
    --older-than-days N  Solo memorias más viejas que N días
    --yes                Omitir el prompt de confirmación
  mem compact                      Compactar .memory/mem.db (recupera espacio, no borra nada)
  mem gc [flags]                   Garbage collection a demanda (memorias viejas)
    --project <nombre>  Proyecto objetivo (default: actual)
    --all                Aplicar a todos los proyectos
    --older-than-days N  Umbral de retención (default: 90)
    --yes                Omitir el prompt de confirmación
    --empty-stores       Retirar del almacén global los stores vacíos sin uso en 7 días
                         (no se combina con --project, --all, --older-than-days ni --type)
  mem consolidate [--apply]        Fundir memorias redundantes (topic_key + actividad duplicada)
                                   Sin --apply solo previsualiza (nada se modifica)
  mem sanitize [--apply]           Sanear resúmenes, razonamientos y diagnósticos guardados con
                                   contenido privado (sin --apply solo previsualiza)
    --json               Informe como un objeto JSON
    --timeout <duración> Tiempo máximo de la operación (default: 60s)
  mem optimize [flags]             Optimizar relaciones, grafo interno y verificación de índices
    --dry-run            Simular la optimización sin aplicar cambios en disco
    --yes, -y            Confirmar y aplicar cambios sin preguntar
    --target T           Ámbito: all (defecto), internal o external
    --reindex-external   Reindexar proveedores externos desactualizados

  Código y arquitectura
  mem index [--force]              Indexar el código Go del proyecto (grafo de símbolos)

  Sistema
  mem project                      Detectar proyecto actual y mostrar información
  mem mcp [--root <dir>]           Servidor MCP para agentes AI
  mem hook <evento>                Entrypoint de hooks de agentes (uso interno, invocado por Claude Code/OpenCode)
  mem octopus route <objetivo> [--class C] [--files a,b] [--read-only] [--json]
                                   Enrutar una unidad de trabajo: inline o delegar
                                   Módulo opt-in: se activa en TUI → Configuración → "Octopus AAR"
  mem socratica refine [--mode refine|scrutiny] [--client <agente>] [--print [--raw]] [texto|-]
                                   Elegir harness por flujo, refinar con hasta 3 preguntas y aprobar
                                   --client elige el mismo harness para refinar y ejecutar; obligatorio sin TTY
  mem socratica history|status|pending [--resume <id>|--cancel <id>]
                                   Historial, estado por agente y flujos pendientes de Socratica
  mem socratica on|off --client <agente> · mem socratica private on|off
                                   Intercepción automática (solo con evidencia) y modo privado
  mem tui                          Abrir interfaz TUI explícitamente
  mem update [--check] [--version vX.Y.Z]
                                    Actualizar el binario y refrescar la integración del proyecto
  mem update-check                 Consultar actualizaciones en segundo plano (uso interno)
  mem version                      Mostrar la versión instalada
  mem help                         Mostrar esta ayuda

EJEMPLOS COMUNES
  mem save -t "usamos SQLite" -y decision "Base de datos SQLite"
                                   Guardar una decisión
  mem search "autenticación"       Buscar en la memoria
  mem context --write              Volcar el contexto del proyecto a .memory/context.md
  mem pack build --task "revisar auth" --max-tokens 4000
                                   Paquete de contexto acotado a la tarea
  mem pack savings                 Ahorro por compresor (cfr. mem usage: ahorro por emisión)
  mem usage                        Ahorro por emisión en la sesión activa
  mem session end -s "módulo de búsqueda"
                                   Cerrar la sesión con resumen
  mem install ~/proyectos/mi-app   Instalar en otro proyecto
  mem setup-mcp --agents codex,cursor
                                   Configurar MCP en varios agentes
  mem export                       Volcar la memoria a un JSON portable

OPCIONES
  mem --no-motion <comando>         Desactivar animaciones (conserva los colores)
  GOMEMORY_NO_MOTION=1              Desactivar movimiento mediante el entorno
  --json                           Salida legible por máquina (donde aplique: pack, usage, doctor)
  --help                           Esta ayuda (mem help)
`
}
