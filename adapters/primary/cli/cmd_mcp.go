package cli

import (
	"context"
	"errors"
	"fmt"
	"log"
	"mem/adapters/primary/cli/review"
	"mem/adapters/primary/cli/socratica"
	"mem/application/ports"
	"strings"
	"time"

	"mem/application/usecases"
	"mem/domain"
	"mem/version"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func getMemoryProtocolReminder(lang string) string {
	if lang == "" {
		lang = "es"
	}
	tmpl, err := getCatalog().GetTemplate(lang, "get_context")
	if err == nil && strings.TrimSpace(tmpl) != "" {
		return strings.TrimSpace(tmpl)
	}
	return memoryProtocolReminder
}

// CmdMCP arranca el servidor MCP stdio. root y project ya vienen resueltos
// por el composition root (infrastructure.NewContainer, vía
// resolveRootForCommand) — respeta --root si se pasó, o el cwd (git root o
// cwd si no hay .git) en caso contrario. No se re-resuelven aquí: hacerlo
// llevaría a un desajuste entre la base de datos ya abierta en deps y el
// "project" usado para filtrar, si --root difiere del cwd real.
func CmdMCP(deps *Deps, args []string) {
	root := deps.Root
	project := deps.Project

	server := newMCPServer(deps, root, project)

	// Auto-start session on MCP server start (best-effort, no debe romper el server)
	// Sin conversación registrada (cliente sin hook de arranque), el MCP abre
	// una local; con una ya registrada no la toca: el MCP arranca también a
	// mitad de una conversación (feature 035, FR-017). Sustituye a los
	// reinicios sueltos de huella y refuerzo, que casi nunca corrían porque
	// session-start ya había abierto la sesión.
	if _, ok := readConversation(root); !ok {
		beginConversation(deps, root, "")
	}
	// La sesión, en segundo plano (HCD-036): el MCP arranca a la vez que el hook
	// SessionStart de su host, y abrirla antes de que el hook publique el enlace
	// dejaba una sesión huérfana además de la del agente.
	go autoStartMCPSession(deps, project)

	// Siembra oportunista (feature 021): desde v1.9 el MCP puede registrarse en
	// ámbito global y muchos proyectos nunca ejecutan `mem install`. Este es el
	// otro punto de entrada que hace cierta la promesa de que las reglas y la
	// constitución "se agregan solas". Best-effort, igual que el auto-arranque
	// de sesión de arriba: nunca impide servir.
	if rep, err := seedProject(deps, project); err != nil {
		log.Printf("Siembra de memorias por defecto incompleta: %v", err)
	} else {
		if len(rep.Created) > 0 {
			log.Printf("Sembradas %d memoria(s) por defecto para el proyecto '%s'", len(rep.Created), project)
		}
		if len(rep.Upgraded) > 0 {
			log.Printf("Actualizadas a la plantilla vigente %d memoria(s) por defecto sin ediciones propias en '%s'", len(rep.Upgraded), project)
		}
	}

	log.Printf("MCP server iniciado para proyecto '%s'", project)
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}

// mcpBindingWait es cuánto espera el MCP a que el hook SessionStart de su host
// publique el enlace antes de abrir una sesión local (cliente sin hooks).
const mcpBindingWait = 5 * time.Second

// autoStartMCPSession abre la sesión del MCP si nadie lo hizo: primero espera
// el enlace con su host; con él, la sesión ya la abrió el hook.
func autoStartMCPSession(deps *Deps, project string) {
	if deps.HostBinding != nil {
		for deadline := time.Now().Add(mcpBindingWait); time.Now().Before(deadline); time.Sleep(250 * time.Millisecond) {
			if _, ok := deps.HostBinding.Lookup(); ok {
				// La caché del resolver guarda un fallo 250 ms: se deja vencer.
				time.Sleep(300 * time.Millisecond)
				break
			}
		}
	}
	if active, _ := deps.SessionRepo.Active(project); active == nil {
		if sess, err := deps.SessionRepo.Start(project); err == nil {
			log.Printf("Sesión auto-iniciada (id=%s) para proyecto '%s'", sess.ID[:8], project)
		}
	}
}

// newMCPServer construye el servidor MCP con sus tools, recursos y
// middlewares — extraído de CmdMCP para que measurePublishedSchemas y los
// tests puedan levantar el servidor real sobre un transporte en memoria sin
// pasar por stdio (feature 020, research.md §3).
func newMCPServer(deps *Deps, root, project string) *mcp.Server {
	// El idioma configurado del proyecto elige la plantilla de las
	// instrucciones (HCD-101, H-03); vacío es el predeterminado.
	lang := ""
	if deps != nil && deps.SettingsRepo != nil {
		lang = deps.SettingsRepo.Read(root).Language
	}
	// Instructions viaja en la respuesta initialize del MCP: el protocolo de
	// memoria queda disponible para cualquier cliente MCP compatible, sin
	// depender de archivos de instrucciones. Algunos clientes truncan este
	// texto: por eso las reglas van antes que la lista de herramientas.
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "gomemory",
		Version: version.Version,
	}, &mcp.ServerOptions{
		Instructions: buildIntegrationBlock(lang),
		// HCD-073 (Q1): un ServerCapabilities no nulo sustituye el valor por
		// defecto del SDK (que anuncia logging). gomemory no emite logs MCP y
		// Logging es obsoleto en 2026-07-28; tools y resources siguen
		// infiriéndose de lo registrado.
		Capabilities: &mcp.ServerCapabilities{},
		// HCD-073 (Q3): resources/read devuelve memoria del proyecto y la lista de
		// tools varía con el proyecto (Octopus), así que ningún resultado se
		// declara cacheable por intermediarios compartidos. ttlMs 0: inmediatamente
		// obsoleto. El valor por defecto del SDK es "public".
		SetCacheable: func(_ context.Context, _ mcp.Request, c *mcp.Cacheable) {
			c.CacheScope = "private"
			c.TTLMs = 0
		},
	})

	registerTools(server, deps, project)
	registerCodeTools(server, deps, root, project)
	// Octopus AAR (feature 027) se registra SOLO con el módulo encendido: con el
	// interruptor apagado, la superficie MCP debe ser byte a byte la de antes de
	// esta funcionalidad (INV-AAR-019). Ver domain.MCPToolsFor.
	if deps.SettingsRepo != nil && deps.SettingsRepo.Read(root).OctopusEnabled {
		registerOctopusTools(server, deps)
	}
	registerResources(server, deps, project)

	// Huella de contexto (feature 008): choke point único que suma los bytes
	// emitidos en cada CallToolResult. Es el proxy honesto de cuánto contexto
	// aporta gomemory a la sesión (no podemos leer la ventana del cliente). El
	// hook de fin de turno lo consulta para sugerir compactar. Fire-and-forget.
	server.AddReceivingMiddleware(func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			res, err := next(ctx, method, req)
			if err == nil {
				footprintAdd(root, callToolResultTextLen(res))
			}
			return res, err
		}
	})

	// Registro de uso — canal "mcp" (feature 020, FR-005): respaldo para las
	// operaciones que NO optimizan y por tanto no llaman a recordUsage por su
	// cuenta. Sin este respaldo, el porcentaje de reducción del reporte se
	// calcularía solo sobre el subconjunto que sí recorta, sesgado al alza.
	// selfReportingTools son las que YA se registran dentro de su propio
	// handler (o, para get_context, dentro del Builder concreto que
	// container.go cablea) — este middleware las salta para no contarlas dos
	// veces.
	server.AddReceivingMiddleware(func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			res, err := next(ctx, method, req)
			if err == nil && method == "tools/call" {
				// El middleware ve los params SIN parsear (CallToolParamsRaw,
				// no CallToolParams): el SDK los decodifica al tipo propio de
				// cada tool más adentro, dentro de AddTool. Name es lo único
				// que necesitamos aquí.
				if params, ok := req.GetParams().(*mcp.CallToolParamsRaw); ok && !selfReportingTools[params.Name] {
					n := callToolResultTextLen(res)
					recordUsage(deps, toolOperation(params.Name), n, n)
				}
			}
			return res, err
		}
	})

	return server
}

func registerTools(server *mcp.Server, deps *Deps, project string) {
	updateNotice := newMCPUpdateNotice(deps, project)
	review.RegisterTools(server, deps, project)
	socratica.RegisterTools(server, deps, project)

	addTool(server, &mcp.Tool{
		Name: "save_memory",
		Description: "Guarda un aprendizaje, decisión, bugfix, patrón o descubrimiento en la memoria del " +
			"proyecto. Llámala PROACTIVAMENTE, sin esperar a que el usuario lo pida, inmediatamente después " +
			"de: una decisión técnica, un bug corregido (con causa raíz), un patrón establecido, un " +
			"descubrimiento no obvio, o una preferencia que el usuario exprese sobre cómo trabajar contigo.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in struct {
		Title    string `json:"title" jsonschema:"Título descriptivo de la memoria"`
		Type     string `json:"type" jsonschema:"Tipo: learning|decision|architecture|bugfix|pattern|discovery|preference"`
		Content  string `json:"content" jsonschema:"Contenido del aprendizaje"`
		Filepath string `json:"filepath,omitempty" jsonschema:"Archivo relacionado (opcional)"`
		TopicKey string `json:"topic_key,omitempty" jsonschema:"Clave de tópico opcional: si repites un topic_key ya guardado, se ACTUALIZA esa memoria en vez de crear otra (evita duplicados)"`
	}) (*mcp.CallToolResult, any, error) {
		memType := domain.ValidMemoryType(in.Type)
		var sessionID string
		sess, _ := deps.SessionRepo.Active(project)
		if sess != nil {
			sessionID = sess.ID
		}
		mem := domain.Memory{
			Project:   project,
			SessionID: sessionID,
			Type:      memType,
			Title:     in.Title,
			Content:   in.Content,
			Filepath:  in.Filepath,
			TopicKey:  in.TopicKey,
		}
		id, gate, err := usecases.SaveWithGate(deps.MemoryRepo, &mem)
		if err != nil {
			return nil, nil, fmt.Errorf("guardar memoria: %w", err)
		}
		text := fmt.Sprintf("✓ Memoria guardada (id=%d)", id)
		if notice := formatGateNotice(gate); notice != "" {
			text += "\n" + notice
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: text}},
		}, nil, nil
	})

	addTool(server, &mcp.Tool{
		Name:        "search_memories",
		Description: "Busca en todas las memorias del proyecto por texto",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in struct {
		Query string `json:"query" jsonschema:"Término de búsqueda"`
		Limit int    `json:"limit,omitempty" jsonschema:"Número máximo de resultados (default 10)"`
	}) (*mcp.CallToolResult, any, error) {
		limit := in.Limit
		if limit <= 0 {
			limit = 10
		}
		mems, err := deps.MemoryRepo.Search(project, in.Query, limit)
		if err != nil {
			return nil, nil, fmt.Errorf("buscar: %w", err)
		}
		if len(mems) == 0 {
			return &mcp.CallToolResult{
				Content: []mcp.Content{&mcp.TextContent{Text: "Sin resultados para: " + in.Query}},
			}, nil, nil
		}
		out := deliverSearchDoc(deps, renderSearchResults(mems))
		recordUsage(deps, domain.OpSearchMemories, rawCharsOf(mems, len(out)), len(out))
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: out}},
		}, nil, nil
	})

	addTool(server, &mcp.Tool{
		Name:        "list_memories",
		Description: "Lista las memorias más recientes del proyecto",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in struct {
		Limit int `json:"limit,omitempty" jsonschema:"Número máximo (default 20)"`
	}) (*mcp.CallToolResult, any, error) {
		limit := in.Limit
		if limit <= 0 {
			limit = 20
		}
		mems, err := deps.MemoryRepo.List(project, limit)
		if err != nil {
			return nil, nil, fmt.Errorf("listar: %w", err)
		}
		if len(mems) == 0 {
			return &mcp.CallToolResult{
				Content: []mcp.Content{&mcp.TextContent{Text: "No hay memorias guardadas."}},
			}, nil, nil
		}
		out := renderMemoryList(mems)
		recordUsage(deps, domain.OpListMemories, rawCharsOf(mems, len(out)), len(out))
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: out}},
		}, nil, nil
	})

	addTool(server, &mcp.Tool{
		Name:        "get_memory",
		Description: "Obtiene una memoria específica por su ID",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in struct {
		ID int `json:"id" jsonschema:"ID de la memoria"`
	}) (*mcp.CallToolResult, any, error) {
		m, err := deps.MemoryRepo.Get(project, int64(in.ID))
		if err != nil {
			return nil, nil, err
		}
		if m == nil {
			return &mcp.CallToolResult{
				Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Memoria %d no encontrada", in.ID)}},
			}, nil, nil
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: compressDeliveredContext(deps, renderMemoryDetail(*m))}},
		}, nil, nil
	})

	addTool(server, &mcp.Tool{
		Name: "start_session",
		Description: "Inicia una nueva sesión de trabajo (las próximas memorias se asocian a ella). " +
			"Normalmente no hace falta llamarla a mano: el servidor ya abre una sesión automáticamente " +
			"al conectarse si no hay ninguna activa.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		active, _ := deps.SessionRepo.Active(project)
		if active != nil {
			return &mcp.CallToolResult{
				Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("⚠ Ya hay una sesión activa desde %s", active.CreatedAt)}},
			}, nil, nil
		}
		sess, err := deps.SessionRepo.Start(project)
		if err != nil {
			return nil, nil, fmt.Errorf("iniciar sesión: %w", err)
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("✓ Sesión iniciada: %s", sess.ID[:8])}},
		}, nil, nil
	})

	addTool(server, &mcp.Tool{
		Name: "end_session",
		Description: "Finaliza la sesión de trabajo activa con un resumen. Llámala antes de dar la tarea " +
			"por terminada, no solo cuando el usuario lo pida explícitamente. Estructura el resumen en " +
			"secciones breves — Objetivo, Hallazgos, Logrado, Próximos pasos, Archivos — para que la " +
			"próxima sesión lo recupere compacto y accionable.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in struct {
		Summary string `json:"summary,omitempty" jsonschema:"Resumen estructurado: Objetivo / Hallazgos / Logrado / Próximos pasos / Archivos"`
	}) (*mcp.CallToolResult, any, error) {
		sess, err := deps.SessionRepo.Active(project)
		if err != nil {
			return nil, nil, err
		}
		if sess == nil {
			return &mcp.CallToolResult{
				Content: []mcp.Content{&mcp.TextContent{Text: "No hay sesión activa para cerrar"}},
			}, nil, nil
		}
		if err := deps.SessionRepo.End(sess.ID, in.Summary); err != nil {
			return nil, nil, fmt.Errorf("cerrar sesión: %w", err)
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("✓ Sesión %s finalizada", sess.ID[:8])}},
		}, nil, nil
	})

	// save_session_summary (feature 030, US2): persiste el resumen SIN cerrar
	// la sesión. Existe porque end_session era la única vía para guardar un
	// resumen y hookPostCompact no abría una sesión nueva tras compactar: toda
	// memoria guardada después quedaba sin sesión asociada (research.md R4).
	// Igual que save_memory, si no hay sesión activa abre una — así el
	// resumen nunca se pierde por no haber una sesión previa.
	addTool(server, &mcp.Tool{
		Name: domain.ToolSaveSessionSummary,
		Description: "Guarda o actualiza el resumen de la sesión de memoria activa sin cerrarla. " +
			"Úsala tras una compactación de la conversación, con el resumen de lo trabajado hasta ese punto.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in struct {
		Summary string `json:"summary" jsonschema:"Resumen de lo trabajado hasta ahora en la sesión"`
	}) (*mcp.CallToolResult, any, error) {
		if strings.TrimSpace(in.Summary) == "" {
			return nil, nil, fmt.Errorf("save_session_summary: summary no puede estar vacío")
		}
		if deps.SessionSummaries == nil {
			return nil, nil, fmt.Errorf("save_session_summary: no disponible")
		}
		sess, err := deps.SessionRepo.Active(project)
		if err != nil {
			return nil, nil, err
		}
		if sess == nil {
			sess, err = deps.SessionRepo.Start(project)
			if err != nil {
				return nil, nil, fmt.Errorf("abrir sesión: %w", err)
			}
		}
		if err := deps.SessionSummaries.UpdateSummary(sess.ID, in.Summary); err != nil {
			return nil, nil, fmt.Errorf("guardar resumen de sesión: %w", err)
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("✓ Resumen de la sesión %s actualizado", sess.ID[:8])}},
		}, nil, nil
	})

	addTool(server, &mcp.Tool{
		Name:        "forget_memory",
		Description: "Borra una memoria específica del proyecto por su ID (irreversible)",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in struct {
		ID int `json:"id" jsonschema:"ID de la memoria a borrar"`
	}) (*mcp.CallToolResult, any, error) {
		texto, err := forgetMemoryText(deps.MemoryRepo, project, int64(in.ID))
		if err != nil {
			return nil, nil, err
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: texto}}}, nil, nil
	})

	addTool(server, &mcp.Tool{
		Name: "judge_memories",
		Description: "Actúa como juez imparcial entre dos memorias que se contradicen: relee el código/archivo " +
			"fuente actual para verificar cuál refleja los hechos reales (no asumas que la más reciente gana) y " +
			"registra el veredicto",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in struct {
		IDA        int     `json:"id_a" jsonschema:"ID de la primera memoria"`
		IDB        int     `json:"id_b" jsonschema:"ID de la segunda memoria"`
		Verdict    string  `json:"verdict" jsonschema:"Veredicto: related|compatible|scoped|conflicts_with|supersedes|not_conflict"`
		Confidence float64 `json:"confidence,omitempty" jsonschema:"Confianza del veredicto (0.0-1.0, default 1.0)"`
		Reasoning  string  `json:"reasoning" jsonschema:"Por qué se llegó a este veredicto — obligatorio, debe citar los hechos verificados"`
	}) (*mcp.CallToolResult, any, error) {
		if strings.TrimSpace(in.Reasoning) == "" {
			return nil, nil, fmt.Errorf("reasoning es obligatorio: explica qué hechos verificaste para llegar a este veredicto")
		}
		confidence := in.Confidence
		if confidence <= 0 {
			confidence = 1.0
		}

		memA, err := deps.MemoryRepo.Get(project, int64(in.IDA))
		if err != nil {
			return nil, nil, fmt.Errorf("obtener memoria %d: %w", in.IDA, err)
		}
		if memA == nil {
			return nil, nil, fmt.Errorf("memoria %d no encontrada", in.IDA)
		}
		memB, err := deps.MemoryRepo.Get(project, int64(in.IDB))
		if err != nil {
			return nil, nil, fmt.Errorf("obtener memoria %d: %w", in.IDB, err)
		}
		if memB == nil {
			return nil, nil, fmt.Errorf("memoria %d no encontrada", in.IDB)
		}
		_ = memA
		_ = memB

		relType := domain.ValidRelationType(in.Verdict)
		rel, updated, err := usecases.RecordVerdict(deps.RelationRepo, project, int64(in.IDA), int64(in.IDB), relType, confidence, in.Reasoning)
		if err != nil {
			return nil, nil, err
		}
		verb := "guardado"
		if updated {
			verb = "actualizado"
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("✓ Veredicto %s (id=%d): %d ↔ %d → %s", verb, rel.ID, in.IDA, in.IDB, relType)}},
		}, nil, nil
	})

	addTool(server, &mcp.Tool{
		Name: "get_context",
		Description: "Obtiene el contexto completo del proyecto como markdown: arquitectura, decisiones, " +
			"bugs, aprendizajes, sesiones previas. Llámala SIEMPRE al inicio de una sesión de trabajo, " +
			"antes de cualquier otra acción — la respuesta incluye el protocolo de memoria activo. " +
			"Con full=true entrega también lo ya enviado en esta sesión (úsalo si eres un subagente o no lo tienes).",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in struct {
		Full bool `json:"full,omitempty" jsonschema:"Entregar todo aunque ya se haya enviado en esta sesión (subagente, salida truncada, compactación)"`
	}) (*mcp.CallToolResult, any, error) {
		lang := ""
		if deps.SettingsRepo != nil {
			lang = deps.SettingsRepo.Read(deps.Root).Language
		}
		output, err := contextBuilderForLang(deps, lang).Build()
		if err != nil {
			return nil, nil, fmt.Errorf("generar contexto: %w", err)
		}
		// Se anota lo entregado para que get_plan_context no reenvíe el mismo
		// historial en esta sesión (feature 023, FR-006). Es la ruta por la que
		// el agente lo pide de verdad, así que sin esto la supresión no se
		// aplicaría nunca en uso real. Con full=true no se anota: es la vía de
		// recuperación de quien no tiene el contexto (ver deliverContextDocFull).
		if deps.DeliveryLog != nil && !in.Full {
			_ = deps.DeliveryLog.Record(ports.DeliveryContext, usecases.HashDeContenido(output))
		}
		text := getMemoryProtocolReminder(lang) + "\n\n" + deliverContextDocFull(deps, output, in.Full)
		if notice := updateNotice(); notice != "" {
			text = "Informa a la persona: " + notice + "\n\n" + text
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: text}},
		}, nil, nil
	})

	// get_plan_context (feature 013): método de descomposición atómica +
	// contexto histórico en UNA sola llamada, para que el agente la invoque una
	// vez al entrar en modo plan en vez de encadenar dos pasos que puede
	// ejecutar a medias. La descripción es parte del contrato: es lo que el
	// agente lee para decidir cuándo llamarla, así que enumera el disparador.
	addTool(server, &mcp.Tool{
		Name: "get_plan_context",
		Description: "Obtiene el método de descomposición atómica y el contexto histórico del proyecto " +
			"para planificar. Llámala SIEMPRE al entrar en modo plan, ANTES de redactar el plan: " +
			"cuando entres en un modo de planificación, cuando la persona invoque un comando de " +
			"planificación, o cuando la solicitud pida un plan, un enfoque o una estrategia antes de " +
			"tocar código. Aplica el método que devuelve al redactar el plan, y en modo plan entrega " +
			"el árbol de tareas y detente sin ejecutar. Con full=true entrega también lo ya enviado " +
			"en esta sesión (úsalo si eres un subagente o no lo tienes).",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in struct {
		Full bool `json:"full,omitempty" jsonschema:"Entregar todo aunque ya se haya enviado en esta sesión (subagente, salida truncada, compactación)"`
	}) (*mcp.CallToolResult, any, error) {
		// Nunca propaga error: un modo plan no puede quedar interrumpido porque
		// la memoria no esté disponible (FR-034). Un output vacío significa que
		// la funcionalidad está apagada por configuración (FR-032) y se respeta
		// tal cual — no se repone el método, o el interruptor no serviría.
		lang := ""
		if deps.SettingsRepo != nil {
			lang = deps.SettingsRepo.Read(deps.Root).Language
		}
		output, err := buildPlanContextDocFull(deps, in.Full)
		if err != nil {
			output = planMethod
			if lang != "" {
				if tmpl, err := getCatalog().GetTemplate(lang, "atomic_plan"); err == nil && tmpl != "" {
					output = tmpl
				}
			}
		}
		// memoryProtocolReminder va SIEMPRE que haya contenido, igual que en
		// get_context. Corrige un hueco real: una sesión que solo planifica
		// (nunca llama a get_context) no recibía el recordatorio general de
		// protocolo — guardar proactivamente, juez imparcial, privacidad,
		// end_session — por ninguna de las otras capas si el cliente MCP no
		// muestra initialize.instructions. Se omite deliberadamente cuando
		// output=="" (apagado por configuración, FR-032): un recordatorio sobre
		// contenido vacío contradiría al interruptor.
		if output != "" {
			output = getMemoryProtocolReminder(lang) + "\n\n" + output
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: output}},
		}, nil, nil
	})

	// pack_build (feature 015): Context Optimization Engine. Mismo caso de uso
	// que `mem pack build` (agnóstico de cliente MCP y de proveedor de LLM —
	// ver specs/015-context-optimization/contracts/mcp-tools.md "Regla de oro").
	addTool(server, &mcp.Tool{
		Name: "pack_build",
		Description: "Construye un ContextPack: recupera memorias relevantes a una tarea, elimina " +
			"duplicados, clasifica por prioridad, comprime lo no crítico y arma un paquete que nunca " +
			"excede el presupuesto de tokens pedido ni descarta contenido crítico en silencio.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in struct {
		Task           string  `json:"task" jsonschema:"Descripción de la tarea"`
		Project        string  `json:"project,omitempty" jsonschema:"Proyecto objetivo (default: proyecto actual)"`
		MaxTokens      int     `json:"max_tokens" jsonschema:"Presupuesto total de tokens, > 0"`
		MinRelevance   float64 `json:"min_relevance,omitempty" jsonschema:"Relevancia mínima 0-1"`
		MaxItems       int     `json:"max_items,omitempty" jsonschema:"Tope de candidatos antes de rankear"`
		IncludeSpeckit bool    `json:"include_speckit,omitempty" jsonschema:"Incluir artefactos de Spec Kit de la feature activa"`
		NoCodeGraph    bool    `json:"no_code_graph,omitempty" jsonschema:"Desactiva la señal de grafo de código externo para esta llamada"`
		Receipt        bool    `json:"receipt,omitempty" jsonschema:"Incluir el recibo de procedencia y la contabilidad ampliada (cuentan en el presupuesto)"`
	}) (*mcp.CallToolResult, any, error) {
		proj := in.Project
		if proj == "" {
			proj = project
		}
		out, err := buildPackOutput(deps, usecases.ContextRequest{
			Task:             in.Task,
			Project:          proj,
			MaxTokens:        in.MaxTokens,
			MinRelevance:     float32(in.MinRelevance),
			MaxItems:         in.MaxItems,
			IncludeSpecKit:   in.IncludeSpeckit,
			Root:             deps.Root,
			IncludeCodeGraph: !in.NoCodeGraph,
			CodeProviders:    deps.CodeProviders,
			Recorder:         deps.UsageRecorder,
			Relations:        deps.RelationRepo,
			Compression:      deps.CompressionLevel,
			Receipt:          in.Receipt,
		}, false)
		if err != nil {
			return nil, nil, err
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: out}},
		}, nil, nil
	})

	// pack_show/pack_stats (feature 015): igual que sus contrapartes CLI, son
	// stateless — reciben un ContextPack ya construido (p. ej. por pack_build)
	// y solo lo reformatean. Ningún estado se recuerda entre llamadas.
	addTool(server, &mcp.Tool{
		Name:        "pack_show",
		Description: "Reformatea en Markdown legible un ContextPack ya construido (p. ej. por pack_build).",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in struct {
		Pack domain.ContextPack `json:"pack" jsonschema:"ContextPack a mostrar"`
	}) (*mcp.CallToolResult, any, error) {
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: formatContextPack(in.Pack)}},
		}, nil, nil
	})

	addTool(server, &mcp.Tool{
		Name:        "pack_stats",
		Description: "Devuelve solo el bloque de estadísticas de reducción de un ContextPack ya construido.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in struct {
		Pack domain.ContextPack `json:"pack" jsonschema:"ContextPack del que reportar estadísticas"`
	}) (*mcp.CallToolResult, any, error) {
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: FormatContextStats(in.Pack.Stats)}},
		}, nil, nil
	})

	addTool(server, &mcp.Tool{
		Name: "pack_compress",
		Description: "Comprime un texto arbitrario de forma determinista (sin retrieval ni presupuesto) " +
			"y reporta el costo en tokens antes/después. level=max aplica el motor nativo: las partes " +
			"omitidas quedan marcadas con ⟦mem⟧ … ref=X y se recuperan con pack_retrieve.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in struct {
		Text    string `json:"text" jsonschema:"Texto a comprimir"`
		Level   string `json:"level,omitempty" jsonschema:"none, structural o max (default: el nivel del proyecto)"`
		Compare bool   `json:"compare,omitempty" jsonschema:"Devolver la tabla comparativa de los tres niveles en vez del contenido"`
	}) (*mcp.CallToolResult, any, error) {
		level, err := levelArg(deps, in.Level)
		if err != nil {
			return nil, nil, err
		}
		if in.Compare {
			return &mcp.CallToolResult{
				Content: []mcp.Content{&mcp.TextContent{Text: FormatCompare(deps.Compressor, in.Text)}},
			}, nil, nil
		}
		result, err := CompressTextAt(deps.Compressor, level, in.Text)
		if err != nil {
			return nil, nil, err
		}
		if deps.UsageRecorder != nil {
			deps.UsageRecorder.Record(domain.OpCompressPack, result.RawTokens, result.Tokens)
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: result.Content}},
		}, result, nil
	})

	// pack_savings (feature 033, FR-026): informe de ahorro por compresor.
	addTool(server, &mcp.Tool{
		Name:        "pack_savings",
		Description: "Informe de ahorro del motor de compresión de gomemory en este proyecto: tokens antes/después por compresor, tasa de recuperación, degradaciones, latencia, ajustes adaptativos y espacio de originales.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		rctx, cancel := context.WithTimeout(ctx, 2*domain.StoreTimeout)
		defer cancel()
		rep, err := savingsReport(deps, rctx)
		if err != nil {
			return nil, nil, err
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: rep.Format()}}}, nil, nil
	})

	// pack_retrieve (feature 033): devuelve el original exacto de una omisión
	// ⟦mem⟧. Solo lee, así que es auto-aprobable.
	addTool(server, &mcp.Tool{
		Name: "pack_retrieve",
		Description: "Devuelve íntegro, byte a byte, el contenido original que gomemory omitió al comprimir. " +
			"Úsala cuando veas una marca ⟦mem⟧ … ref=X y necesites lo omitido: pack_retrieve(ref=X).",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in struct {
		Ref     string `json:"ref" jsonschema:"Referencia de la marca ⟦mem⟧ (ref=X)"`
		Project string `json:"project,omitempty" jsonschema:"Proyecto que guardó la ref (default: proyecto actual), como en pack_build"`
	}) (*mcp.CallToolResult, any, error) {
		proj := in.Project
		if proj == "" {
			proj = project
		}
		rctx, cancel := context.WithTimeout(ctx, domain.RetrieveTimeout)
		defer cancel()
		content, meta, err := usecases.RetrieveOriginal(rctx, deps.OriginalStore, proj, in.Ref)
		if err != nil {
			return nil, nil, err
		}
		_, _ = usecases.RecordRetrievalAndTune(rctx, deps.CompressionStats, deps.CompressionTuning, proj, meta, deps.CompressionAdaptiveThreshold)
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: content}},
		}, nil, nil
	})

	registerHistoryTools(server, deps)
}

func registerResources(server *mcp.Server, deps *Deps, project string) {
	server.AddResource(&mcp.Resource{
		URI:         "mem://context",
		Name:        "Project Context",
		Description: "Contexto completo del proyecto en markdown, con el protocolo de memoria activo",
		MIMEType:    "text/markdown",
	}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		lang := ""
		if deps.SettingsRepo != nil {
			lang = deps.SettingsRepo.Read(deps.Root).Language
		}
		output, err := contextBuilderForLang(deps, lang).Build()
		if err != nil {
			return nil, err
		}
		return &mcp.ReadResourceResult{
			Contents: []*mcp.ResourceContents{
				{URI: "mem://context", Text: getMemoryProtocolReminder(lang) + "\n\n" + output, MIMEType: "text/markdown"},
			},
		}, nil
	})

	server.AddResourceTemplate(&mcp.ResourceTemplate{
		URITemplate: "mem://memory/{id}",
		Name:        "Memory by ID",
		Description: "Obtiene una memoria específica por su ID numérico",
		MIMEType:    "text/plain",
	}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		idStr := strings.TrimPrefix(req.Params.URI, "mem://memory/")
		var id int
		if _, err := fmt.Sscanf(idStr, "%d", &id); err != nil {
			return nil, fmt.Errorf("id inválido: %s", idStr)
		}
		// Get por ID, no List: una memoria fuera de las más recientes también
		// debe resolverse.
		m, err := deps.MemoryRepo.Get(project, int64(id))
		if err != nil {
			return nil, err
		}
		if m == nil {
			return nil, fmt.Errorf("memoria %d no encontrada", id)
		}
		text := fmt.Sprintf("ID: %d\nTipo: %s\nTítulo: %s\nFecha: %s\n\n%s", m.ID, m.Type, m.Title, m.CreatedAt, m.Content)
		return &mcp.ReadResourceResult{
			Contents: []*mcp.ResourceContents{
				{URI: req.Params.URI, Text: text},
			},
		}, nil
	})
}

// forgetMemoryText borra una memoria y devuelve el texto de la tool.
func forgetMemoryText(repo ports.MemoryRepository, project string, id int64) (string, error) {
	deleted, err := repo.Delete(project, id)
	if err != nil && !errors.Is(err, domain.ErrLimpiezaPendiente) {
		return "", fmt.Errorf("borrar memoria: %w", err)
	}
	if !deleted {
		return fmt.Sprintf("Memoria %d no encontrada", id), nil
	}
	if err != nil {
		return fmt.Sprintf("✓ Memoria %d eliminada\nlimpieza_pendiente: %v", id, err), nil
	}
	return fmt.Sprintf("✓ Memoria %d eliminada", id), nil
}
