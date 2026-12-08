package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"mem/application/ports"
	"mem/application/usecases"
	"mem/domain"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const ownIndexMethodRelationsNotice = "Aviso: las relaciones de métodos no están resueltas en el índice propio."

// registerCodeTools expone el grafo de código indexado (Fase 1: solo Go, vía
// go/parser, sin cgo) como tools MCP separadas de las de memoria de
// registerTools. Todas son de solo lectura salvo index_project, que solo
// escribe en .memory/ — ninguna toca el código fuente del proyecto.
func registerCodeTools(server *mcp.Server, deps *Deps, root, project string) {
	addTool(server, &mcp.Tool{
		Name:        "index_project",
		Description: "Indexa (o reindexa) el código Go del proyecto en el grafo de símbolos: funciones, métodos, tipos, imports y llamadas",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in struct {
		Force bool `json:"force,omitempty" jsonschema:"Reindexar todos los archivos aunque no hayan cambiado (default false)"`
	}) (*mcp.CallToolResult, any, error) {
		ix := usecases.NewIndexer(deps.CodeGraphRepo, root, project)
		report, err := ix.IndexProject(in.Force)
		if err != nil {
			return nil, nil, fmt.Errorf("indexar proyecto: %w", err)
		}
		text := fmt.Sprintf(
			"✓ Índice actualizado en %s\nEscaneados: %d, parseados: %d, omitidos: %d, eliminados: %d\nNodos: %d, aristas: %d",
			report.Duration.Round(1e6), report.Scanned, report.Parsed, report.Skipped, report.Deleted, report.Nodes, report.Edges,
		)
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}, nil, nil
	})

	addTool(server, &mcp.Tool{
		Name:        "graph_status",
		Description: "Muestra el tamaño del grafo de código indexado: archivos, símbolos, relaciones y paquetes principales",
	}, func(ctx context.Context, req *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		status, err := deps.CodeGraphRepo.Status(project)
		if err != nil {
			return nil, nil, fmt.Errorf("estado del grafo: %w", err)
		}
		if status.Files == 0 {
			return &mcp.CallToolResult{
				Content: []mcp.Content{&mcp.TextContent{Text: "Sin código indexado todavía. Ejecuta index_project para empezar."}},
			}, nil, nil
		}
		var sb strings.Builder
		fmt.Fprintf(&sb, "Archivos: %d\nSímbolos: %d\nRelaciones: %d\n", status.Files, status.Nodes, status.Edges)
		if status.LastIndexedAt != "" {
			fmt.Fprintf(&sb, "Última indexación: %s\n", status.LastIndexedAt)
		}
		if len(status.TopPackages) > 0 {
			sb.WriteString("\nPaquetes principales:\n")
			for _, p := range status.TopPackages {
				fmt.Fprintf(&sb, "  %s: %d símbolos\n", p.Package, p.Symbols)
			}
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: sb.String()}}}, nil, nil
	})

	addTool(server, &mcp.Tool{
		Name:        "search_code",
		Description: "Busca símbolos de código (funciones, métodos, tipos) por nombre, firma o paquete",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in struct {
		Query string `json:"query" jsonschema:"Término de búsqueda"`
		Limit int    `json:"limit,omitempty" jsonschema:"Número máximo de resultados (default 10)"`
	}) (*mcp.CallToolResult, any, error) {
		limit := in.Limit
		if limit <= 0 {
			limit = 10
		}
		var fallback string
		if deps.CodeRelations != nil {
			res, relErr := deps.CodeRelations.SearchSymbols(ctx, in.Query, limit)
			if relErr == nil {
				text := formatCodeSearchResult(deps, in.Query, res)
				return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}, nil, nil
			}
			if errors.Is(relErr, ports.ErrRelationsNotInitialized) {
				maybeTriggerSafeCodeGraphInit(deps, root)
			}
			fallback = codeRelationsFallbackNotice(relErr)
		} else {
			fallback = codeRelationsFallbackNotice(nil)
		}
		nodes, err := deps.CodeGraphRepo.SearchNodes(project, in.Query, limit)
		if err != nil {
			return nil, nil, fmt.Errorf("buscar código: %w", err)
		}
		if len(nodes) == 0 {
			return &mcp.CallToolResult{
				Content: []mcp.Content{&mcp.TextContent{Text: fallback + "Sin resultados para: " + in.Query}},
			}, nil, nil
		}
		var sb strings.Builder
		sb.WriteString(fallback)
		for _, n := range nodes {
			sb.WriteString(formatCodeNodeLine(n))
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: compressDeliveredContext(deps, sb.String())}}}, nil, nil
	})

	addTool(server, &mcp.Tool{
		Name:        "get_symbol",
		Description: "Obtiene la definición de un símbolo (función/método/tipo) por nombre, con sus callers y callees directos y opcionalmente su cuerpo numerado",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in struct {
		Name        string `json:"name" jsonschema:"Nombre exacto del símbolo (ej. 'Foo' o 'Type.Method')"`
		IncludeBody bool   `json:"include_body,omitempty" jsonschema:"Incluir el cuerpo numerado del símbolo (default false)"`
	}) (*mcp.CallToolResult, any, error) {
		var fallback string
		if deps.CodeRelations != nil {
			res, relErr := deps.CodeRelations.SymbolDetails(ctx, in.Name, in.IncludeBody)
			if relErr == nil {
				text := formatCodeRelationsResult(deps, in.Name, res, in.IncludeBody)
				return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}, nil, nil
			}
			if errors.Is(relErr, ports.ErrRelationsNotInitialized) {
				maybeTriggerSafeCodeGraphInit(deps, root)
			}
			fallback = codeRelationsFallbackNotice(relErr)
		} else {
			fallback = codeRelationsFallbackNotice(nil)
		}

		nodes, err := deps.CodeGraphRepo.NodesByName(project, in.Name)
		if err != nil {
			return nil, nil, fmt.Errorf("buscar símbolo: %w", err)
		}
		if len(nodes) == 0 {
			return &mcp.CallToolResult{
				Content: []mcp.Content{&mcp.TextContent{Text: fallback + fmt.Sprintf("Símbolo %q no encontrado", in.Name)}},
			}, nil, nil
		}

		var sb strings.Builder
		sb.WriteString(fallback)
		var keep []string
		for _, n := range nodes {
			sb.WriteString(formatCodeNodeDefinition(n))

			if n.Kind == domain.NodeFunction || n.Kind == domain.NodeMethod {
				callers, _, _ := deps.CodeGraphRepo.Neighbors(project, n.ID, domain.EdgeCalls, "in", 1)
				if len(callers) > 0 {
					sb.WriteString("  Llamado por:\n")
					for _, c := range callers {
						line := formatCodeNodeLine(c)
						keep = append(keep, strings.TrimSpace(line))
						sb.WriteString("    " + line)
					}
				} else if n.Kind == domain.NodeMethod {
					sb.WriteString("  " + ownIndexMethodRelationsNotice + "\n")
				}
				callees, _, _ := deps.CodeGraphRepo.Neighbors(project, n.ID, domain.EdgeCalls, "out", 1)
				if len(callees) > 0 {
					sb.WriteString("  Llama a:\n")
					for _, c := range callees {
						line := formatCodeNodeLine(c)
						keep = append(keep, strings.TrimSpace(line))
						sb.WriteString("    " + line)
					}
				}
			}
			sb.WriteString("\n")
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: compressDeliveredContext(deps, sb.String(), keep...)}}}, nil, nil
	})

	addTool(server, &mcp.Tool{
		Name:        "list_dependencies",
		Description: "Recorre el grafo de dependencias de un símbolo (llamadas o imports) hasta cierta profundidad",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in struct {
		Name      string `json:"name" jsonschema:"Nombre exacto del símbolo de partida"`
		Direction string `json:"direction,omitempty" jsonschema:"in|out|both (default out)"`
		Kind      string `json:"kind,omitempty" jsonschema:"calls|imports|defines (default calls)"`
		Depth     int    `json:"depth,omitempty" jsonschema:"Profundidad del recorrido, máximo 3 (default 1)"`
	}) (*mcp.CallToolResult, any, error) {
		nodes, err := deps.CodeGraphRepo.NodesByName(project, in.Name)
		if err != nil || len(nodes) == 0 {
			return &mcp.CallToolResult{
				Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Símbolo %q no encontrado", in.Name)}},
			}, nil, nil
		}

		direction := in.Direction
		if direction == "" {
			direction = "out"
		}
		edgeKind, ok := domain.ValidCodeEdgeKind(in.Kind)
		if !ok {
			edgeKind = domain.EdgeCalls
		}
		depth := in.Depth
		if depth <= 0 {
			depth = 1
		}

		var sb strings.Builder
		for _, start := range nodes {
			neighbors, edges, err := deps.CodeGraphRepo.Neighbors(project, start.ID, edgeKind, direction, depth)
			if err != nil {
				continue
			}
			fmt.Fprintf(&sb, "%s (%s) — %d relaciones %s, profundidad %d:\n", start.Name, edgeKind, len(edges), direction, depth)
			if start.Kind == domain.NodeMethod && edgeKind == domain.EdgeCalls {
				sb.WriteString("  " + ownIndexMethodRelationsNotice + "\n")
			}
			for _, n := range neighbors {
				sb.WriteString("  " + formatCodeNodeLine(n))
			}
			sb.WriteString("\n")
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: sb.String()}}}, nil, nil
	})
}

func formatCodeNodeLine(n domain.CodeNode) string {
	loc := n.File
	if n.StartLine > 0 {
		loc = fmt.Sprintf("%s:%d", n.File, n.StartLine)
	}
	return fmt.Sprintf("[%d] %s %s (%s) — %s\n", n.ID, n.Kind, n.Name, n.Package, loc)
}

func formatCodeNodeDefinition(n domain.CodeNode) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "[%d] %s %s\n", n.ID, n.Kind, n.Name)
	if n.Package != "" {
		fmt.Fprintf(&sb, "  Paquete: %s\n", n.Package)
	}
	if n.File != "" {
		loc := n.File
		if n.StartLine > 0 {
			loc = fmt.Sprintf("%s:%d-%d", n.File, n.StartLine, n.EndLine)
		}
		fmt.Fprintf(&sb, "  Ubicación: %s\n", loc)
	}
	if n.Signature != "" {
		fmt.Fprintf(&sb, "  Firma: %s\n", n.Signature)
	}
	return sb.String()
}

func maybeTriggerSafeCodeGraphInit(deps *Deps, root string) {
	if deps == nil || !isSafeCodeGraphInitRoot(root) {
		return
	}
	if p, ok := deps.CodeRelations.(ports.CodeGraphProvider); ok {
		p.MaybeRefresh()
		return
	}
	for _, p := range deps.CodeProviders {
		p.MaybeRefresh()
	}
}

func isSafeCodeGraphInitRoot(root string) bool {
	if strings.TrimSpace(root) == "" {
		return false
	}
	canon, err := canonicalPath(root)
	if err != nil {
		return false
	}
	if canon == filepath.VolumeName(canon)+string(filepath.Separator) {
		return false
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		if chome, err := canonicalPath(home); err == nil && canon == chome {
			return false
		}
	}
	if tmp := os.TempDir(); tmp != "" {
		if ctmp, err := canonicalPath(tmp); err == nil && pathWithinDir(ctmp, canon) {
			return false
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "git", "-C", canon, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return false
	}
	gitRoot, err := canonicalPath(strings.TrimSpace(string(out)))
	if err != nil {
		return false
	}
	if runtime.GOOS == "windows" {
		return strings.EqualFold(gitRoot, canon)
	}
	return gitRoot == canon
}

func canonicalPath(p string) (string, error) {
	resolved, err := filepath.EvalSymlinks(p)
	if err != nil {
		resolved = p
	}
	return filepath.Abs(resolved)
}

func pathWithinDir(parent, child string) bool {
	rel, err := filepath.Rel(parent, child)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func codeRelationsFallbackNotice(err error) string {
	switch {
	case err == nil:
		return "Nota: codegraph no está disponible; respuesta desde el índice propio (solo Go).\n"
	case errors.Is(err, ports.ErrRelationsNotInitialized):
		return "Nota: codegraph no está inicializado en este proyecto; respuesta desde el índice propio (solo Go).\n"
	default:
		msg := strings.TrimSpace(err.Error())
		if i := strings.IndexByte(msg, '\n'); i >= 0 {
			msg = msg[:i]
		}
		return fmt.Sprintf("Nota: codegraph no respondió (%s); respuesta desde el índice propio (solo Go).\n", msg)
	}
}

func formatCodeSearchResult(deps *Deps, query string, res ports.CodeSearchResult) string {
	if len(res.Matches) == 0 {
		if res.Warning != "" {
			return res.Warning + "\nSin resultados para: " + query
		}
		return "Sin resultados para: " + query
	}
	var sb strings.Builder
	if res.Warning != "" {
		sb.WriteString(res.Warning + "\n")
	}
	for _, m := range res.Matches {
		loc := m.File
		if m.Line > 0 {
			loc = fmt.Sprintf("%s:%d", m.File, m.Line)
		}
		fmt.Fprintf(&sb, "%s %s — %s\n", m.Kind, m.Name, loc)
	}
	return compressDeliveredContext(deps, sb.String())
}

func formatCodeRelationLine(r ports.CodeRelation) string {
	loc := r.File
	if r.Line > 0 {
		loc = fmt.Sprintf("%s:%d", r.File, r.Line)
	}
	if r.ViaInterface {
		return fmt.Sprintf("%s %s — %s [vía interfaz]\n", r.Kind, r.Name, loc)
	}
	return fmt.Sprintf("%s %s — %s\n", r.Kind, r.Name, loc)
}

func formatCodeRelationsResult(deps *Deps, queryName string, res ports.CodeSymbolResult, includeBody bool) string {
	if len(res.Symbols) == 0 {
		if res.Warning != "" {
			return res.Warning + "\n" + fmt.Sprintf("Símbolo %q no encontrado", queryName)
		}
		return fmt.Sprintf("Símbolo %q no encontrado", queryName)
	}
	var out strings.Builder
	if res.Warning != "" {
		out.WriteString(res.Warning + "\n")
	}
	for _, s := range res.Symbols {
		var structural strings.Builder
		var keep []string
		title := s.Name
		if s.Receiver != "" {
			title = s.Receiver + "." + s.Name
		}
		fmt.Fprintf(&structural, "%s %s\n", s.Kind, title)
		if s.File != "" {
			loc := s.File
			if s.Line > 0 {
				loc = fmt.Sprintf("%s:%d", s.File, s.Line)
			}
			fmt.Fprintf(&structural, "  Ubicación: %s\n", loc)
		}
		if s.Signature != "" {
			fmt.Fprintf(&structural, "  Firma: %s\n", s.Signature)
		}
		if len(s.Callers) > 0 {
			structural.WriteString("  Llamado por:\n")
			for _, c := range s.Callers {
				line := formatCodeRelationLine(c)
				keep = append(keep, strings.TrimSpace(line))
				structural.WriteString("    " + line)
			}
		}
		if len(s.Callees) > 0 {
			structural.WriteString("  Llama a:\n")
			for _, c := range s.Callees {
				line := formatCodeRelationLine(c)
				keep = append(keep, strings.TrimSpace(line))
				structural.WriteString("    " + line)
			}
		}
		out.WriteString(compressDeliveredContext(deps, structural.String(), keep...))
		if includeBody && s.Body != "" {
			out.WriteString("  Cuerpo:\n")
			out.WriteString(s.Body)
			if !strings.HasSuffix(s.Body, "\n") {
				out.WriteString("\n")
			}
		}
		out.WriteString("\n")
	}
	return out.String()
}
