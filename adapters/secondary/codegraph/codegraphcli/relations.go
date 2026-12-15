package codegraphcli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"mem/application/ports"
)

const (
	queryTimeout             = 3 * time.Second
	maxViaInterfaceRelations = 20
)

var (
	_ ports.CodeRelations = (*Provider)(nil)

	// allowedQuerySubcommands fija la lista blanca estricta del adaptador de
	// consulta (HCD-096, C-09). Nunca incluye init, index, install, uninstall,
	// uninit ni upgrade.
	allowedQuerySubcommands = map[string]bool{
		"status":   true,
		"sync":     true,
		"query":    true,
		"callers":  true,
		"callees":  true,
		"node":     true,
		"affected": true,
		"impact":   true,
		"cycles":   true,
	}
)

// runAllowed ejecuta un subcomando de codegraph solo si está en la lista
// blanca y siempre con un plazo máximo de 3 s.
func (p *Provider) runAllowed(ctx context.Context, subcmd string, args ...string) ([]byte, error) {
	if !allowedQuerySubcommands[subcmd] {
		return nil, fmt.Errorf("subcomando de codegraph no permitido: %q", subcmd)
	}
	if p.binPath == "" {
		return nil, ports.ErrRelationsUnavailable
	}
	cctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	fullArgs := append([]string{subcmd}, args...)
	cmd := exec.CommandContext(cctx, p.binPath, fullArgs...)
	cmd.WaitDelay = 200 * time.Millisecond
	out, err := cmd.Output()
	if err != nil {
		if errors.Is(cctx.Err(), context.DeadlineExceeded) {
			return nil, fmt.Errorf("codegraph %s: plazo de %s vencido: %w", subcmd, queryTimeout, cctx.Err())
		}
		return nil, fmt.Errorf("codegraph %s: %w", subcmd, err)
	}
	return out, nil
}

// ensureRelationsReady comprueba el estado de codegraph y sincroniza si hay
// cambios pendientes. Si el plazo de sync vence o falla, avisa e intenta
// disparar MaybeRefresh (sujeto a su límite de 60 s).
func (p *Provider) ensureRelationsReady(ctx context.Context) (stale bool, warning string, err error) {
	data, err := p.runAllowed(ctx, "status", "--json", p.root)
	if err != nil {
		return false, "", fmt.Errorf("%w: %v", ports.ErrRelationsUnavailable, err)
	}
	var current status
	if json.Unmarshal(data, &current) != nil || current.ProjectPath != p.root {
		return false, "", fmt.Errorf("%w: respuesta de status inesperada", ports.ErrRelationsUnavailable)
	}
	if !current.Initialized {
		return false, "", ports.ErrRelationsNotInitialized
	}
	if current.pending() > 0 {
		if _, syncErr := p.runAllowed(ctx, "sync", "-q", p.root); syncErr != nil {
			p.MaybeRefresh()
			return true, "Aviso: la sincronización de codegraph no completó a tiempo; las relaciones pueden estar desfasadas.", nil
		}
	}
	return false, "", nil
}

func (p *Provider) SearchSymbols(ctx context.Context, query string, limit int) (ports.CodeSearchResult, error) {
	stale, warning, err := p.ensureRelationsReady(ctx)
	if err != nil {
		return ports.CodeSearchResult{}, err
	}
	if limit <= 0 {
		limit = 10
	}
	out, err := p.runAllowed(ctx, "query", "-p", p.root, "-l", strconv.Itoa(limit), query)
	if err != nil {
		return ports.CodeSearchResult{}, err
	}
	return ports.CodeSearchResult{
		Matches: parseQueryOutput(string(out)),
		Stale:   stale,
		Warning: warning,
	}, nil
}

func (p *Provider) SymbolDetails(ctx context.Context, name string, includeBody bool) (ports.CodeSymbolResult, error) {
	stale, warning, err := p.ensureRelationsReady(ctx)
	if err != nil {
		return ports.CodeSymbolResult{}, err
	}
	wantReceiver, wantBase := splitSymbolName(name)
	out, err := p.runAllowed(ctx, "query", "-p", p.root, "-l", "20", name)
	if err != nil {
		return ports.CodeSymbolResult{}, err
	}
	matches := parseQueryOutput(string(out))
	filtered := make([]ports.CodeSymbolMatch, 0, len(matches))
	for _, m := range matches {
		if m.Name == wantBase {
			filtered = append(filtered, m)
		}
	}
	if len(filtered) == 0 {
		return ports.CodeSymbolResult{Stale: stale, Warning: warning}, nil
	}

	details := make([]ports.CodeSymbolDetail, 0, len(filtered))
	for _, m := range filtered {
		detail := ports.CodeSymbolDetail{
			Kind:      m.Kind,
			Name:      m.Name,
			Receiver:  wantReceiver,
			File:      m.File,
			Line:      m.Line,
			Signature: m.Signature,
		}
		if m.Kind == "function" || m.Kind == "method" {
			callersOut, cErr := p.runAllowed(ctx, "callers", "-p", p.root, "-f", m.File, "-l", "50", m.Name)
			if cErr != nil {
				return ports.CodeSymbolResult{}, cErr
			}
			recv, callers := parseRelationsOutput(string(callersOut), m.File, m.Line)
			if wantReceiver != "" && recv != "" && recv != wantReceiver {
				continue
			}
			if recv != "" {
				detail.Receiver = recv
			}
			detail.Callers = p.expandInterfaceCallers(ctx, m, callers)

			calleesOut, ceErr := p.runAllowed(ctx, "callees", "-p", p.root, "-f", m.File, "-l", "50", m.Name)
			if ceErr != nil {
				return ports.CodeSymbolResult{}, ceErr
			}
			_, callees := parseRelationsOutput(string(calleesOut), m.File, m.Line)
			detail.Callees = callees
		}
		if includeBody {
			nodeOut, nErr := p.runAllowed(ctx, "node", "-p", p.root, "-f", m.File, m.Name)
			if nErr != nil {
				return ports.CodeSymbolResult{}, nErr
			}
			detail.Body = extractNodeBody(string(nodeOut))
		}
		details = append(details, detail)
	}
	return ports.CodeSymbolResult{
		Symbols: details,
		Stale:   stale,
		Warning: warning,
	}, nil
}

// expandInterfaceCallers sigue un único salto sobre llamadores que representan
// el método de interfaz correspondiente (mismo nombre y kind=method en otra
// ubicación) y los marca como ViaInterface con un tope de 20 líneas (S3).
func (p *Provider) expandInterfaceCallers(ctx context.Context, def ports.CodeSymbolMatch, direct []ports.CodeRelation) []ports.CodeRelation {
	out := make([]ports.CodeRelation, 0, len(direct))
	seen := make(map[string]bool, len(direct))
	key := func(r ports.CodeRelation) string {
		return fmt.Sprintf("%s|%s|%d", r.Name, r.File, r.Line)
	}
	for _, c := range direct {
		out = append(out, c)
		seen[key(c)] = true
	}
	added := 0
	for _, c := range direct {
		if added >= maxViaInterfaceRelations {
			break
		}
		if c.Kind != "method" || c.Name != def.Name || (c.File == def.File && c.Line == def.Line) {
			continue
		}
		hopOut, err := p.runAllowed(ctx, "callers", "-p", p.root, "-f", c.File, "-l", strconv.Itoa(maxViaInterfaceRelations), c.Name)
		if err != nil {
			continue
		}
		_, hopCallers := parseRelationsOutput(string(hopOut), c.File, c.Line)
		for _, hc := range hopCallers {
			if added >= maxViaInterfaceRelations {
				break
			}
			if seen[key(hc)] {
				continue
			}
			hc.ViaInterface = true
			out = append(out, hc)
			seen[key(hc)] = true
			added++
		}
	}
	return out
}

func splitSymbolName(name string) (receiver, base string) {
	if idx := strings.LastIndex(name, "."); idx > 0 && idx < len(name)-1 {
		return name[:idx], name[idx+1:]
	}
	return "", name
}

// parseQueryOutput interpreta la salida en texto de `codegraph query`:
//
//	method      Refresh
//	  adapters/secondary/codegraph/codegraphcli/provider.go:139
//	  (ctx context.Context)
func parseQueryOutput(out string) []ports.CodeSymbolMatch {
	lines := strings.Split(out, "\n")
	var matches []ports.CodeSymbolMatch
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if line == "" || strings.HasPrefix(line, " ") || strings.HasPrefix(line, "Search Results") || strings.HasPrefix(line, "No ") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		m := ports.CodeSymbolMatch{Kind: fields[0], Name: fields[1]}
		if i+1 < len(lines) && strings.HasPrefix(lines[i+1], "  ") {
			file, lineNum := parseLocationLine(strings.TrimSpace(lines[i+1]))
			if file != "" {
				m.File = file
				m.Line = lineNum
				i++
			}
		}
		if i+1 < len(lines) && strings.HasPrefix(lines[i+1], "  ") {
			sig := strings.TrimSpace(lines[i+1])
			if sig != "" {
				m.Signature = sig
				i++
			}
		}
		if m.File != "" {
			matches = append(matches, m)
		}
	}
	return matches
}

// parseRelationsOutput interpreta la salida en texto de `codegraph callers` o
// `codegraph callees` y devuelve el receptor (si aparece como `Tipo::Método`)
// y las relaciones correspondientes a targetFile/targetLine.
func parseRelationsOutput(out, targetFile string, targetLine int) (receiver string, rels []ports.CodeRelation) {
	type section struct {
		receiver string
		file     string
		line     int
		rels     []ports.CodeRelation
	}
	lines := strings.Split(out, "\n")
	var sections []section
	cur := -1
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if line == "" || strings.HasPrefix(line, "Callers of ") || strings.HasPrefix(line, "Callees of ") || strings.HasPrefix(line, "No ") {
			continue
		}
		if !strings.HasPrefix(line, " ") && strings.Contains(line, " — ") {
			// Cabecera de definición: `method Provider::Refresh (go) — path/file.go:139`
			left, right, _ := strings.Cut(line, " — ")
			right = strings.TrimSpace(right)
			// Puede terminar en ` (N):` cuando hay varias definiciones.
			if idx := strings.LastIndex(right, " ("); idx > 0 {
				right = strings.TrimSpace(right[:idx])
			}
			f, l := parseLocationLine(right)
			var recv string
			if parts := strings.Fields(left); len(parts) >= 2 {
				if r, _, ok := strings.Cut(parts[1], "::"); ok {
					recv = r
				}
			}
			sections = append(sections, section{receiver: recv, file: f, line: l})
			cur = len(sections) - 1
			continue
		}
		if cur < 0 || strings.HasPrefix(line, " ") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		rel := ports.CodeRelation{Kind: fields[0], Name: fields[1]}
		if i+1 < len(lines) && strings.HasPrefix(lines[i+1], "  ") {
			f, l := parseLocationLine(strings.TrimSpace(lines[i+1]))
			if f != "" {
				rel.File = f
				rel.Line = l
				i++
			}
		}
		if rel.File != "" {
			sections[cur].rels = append(sections[cur].rels, rel)
		}
	}
	if len(sections) == 0 {
		return "", nil
	}
	if len(sections) == 1 {
		return sections[0].receiver, sections[0].rels
	}
	for _, s := range sections {
		if s.file == targetFile && (targetLine == 0 || s.line == targetLine) {
			return s.receiver, s.rels
		}
	}
	for _, s := range sections {
		if s.file == targetFile {
			return s.receiver, s.rels
		}
	}
	return sections[0].receiver, sections[0].rels
}

// parseLocationLine convierte `path/to/file.go:82, 84` en (`path/to/file.go`, 82).
func parseLocationLine(s string) (string, int) {
	idx := strings.LastIndex(s, ":")
	if idx <= 0 {
		return "", 0
	}
	file := s[:idx]
	rest := s[idx+1:]
	if comma := strings.Index(rest, ","); comma >= 0 {
		rest = rest[:comma]
	}
	n, err := strconv.Atoi(strings.TrimSpace(rest))
	if err != nil {
		return file, 0
	}
	return file, n
}

// extractNodeBody extrae el primer bloque de código cercado (```...```) de la
// salida de `codegraph node`.
func extractNodeBody(out string) string {
	lines := strings.Split(out, "\n")
	inFence := false
	var body []string
	for _, line := range lines {
		if strings.HasPrefix(line, "```") {
			if inFence {
				break
			}
			inFence = true
			continue
		}
		if inFence {
			body = append(body, line)
		}
	}
	return strings.Join(body, "\n")
}
