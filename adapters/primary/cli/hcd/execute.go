package hcd

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mem/adapters/primary/cli/clikit"
	"mem/application/usecases"
	"mem/domain"
	"os"
	"runtime"
	"strconv"
	"strings"
)

var (
	commands = map[string]bool{"start": true, "show": true, "next": true, "clarify": true, "review": true, "approve": true, "verify": true, "analyze": true, "impact": true, "close": true, "cancel": true, "promote": true, "rename": true, "index": true, "history": true, "rectify-red": true}
	clients  = map[string]bool{"terminal": true, "claude": true, "codex": true, "opencode": true, "tui": true, "antigravity": true, "gemini": true, "agy": true, "pi": true}
	// Flags que admite cada comando, además de --json y --client.
	allowedFlags = map[string]map[string]bool{
		"start":       {"kind": true, "lane": true, "title": true, "why": true, "intent": true, "from-plan": true},
		"show":        {},
		"next":        {},
		"clarify":     {"ask": true, "id": true, "answer": true},
		"review":      {"kind": true, "action": true, "revision": true, "operation-id": true, "input": true, "quote": true, "attempt": true, "attempt-id": true, "reason": true, "finding": true, "finding-id": true, "id": true, "recheck": true},
		"approve":     {"quote": true},
		"verify":      {"task": true, "stale": true, "expect-fail": true, "manual": true},
		"rectify-red": {"evidence": true, "reason": true, "quote": true},
		"analyze":     {},
		"close":       {"quote": true},
		"cancel":      {"quote": true},
		"promote":     {},
		"rename":      {"title": true},
		"index":       {"apply": true},
		"history":     {"file": true},
		"impact":      {"files": true, "symbol": true, "file": true, "depth": true, "cycles": true},
	}
	boolFlags = map[string]bool{"json": true, "expect-fail": true, "apply": true, "stale": true, "recheck": true, "cycles": true}
)

type parsed struct {
	command, id, client, run string
	flags                    map[string]string
	json                     bool
}

func parse(args []string) (parsed, error) {
	p := parsed{command: args[0], flags: map[string]string{}, client: "terminal"}
	rest := args[1:]
	for i, a := range rest {
		if a == "--" {
			run, err := joinCommand(rest[i+1:], runtime.GOOS)
			if err != nil {
				return p, err
			}
			p.run = run
			rest = rest[:i]
			break
		}
	}
	for _, a := range rest {
		if a == "--json" {
			p.json = true
		}
	}
	if !commands[p.command] {
		return p, fmt.Errorf("comando desconocido: %s", p.command)
	}
	for i := 0; i < len(rest); i++ {
		a := rest[i]
		if !strings.HasPrefix(a, "--") {
			if p.id != "" {
				return p, fmt.Errorf("solo se admite una unidad")
			}
			p.id = a
			continue
		}
		key, value, has := strings.Cut(strings.TrimPrefix(a, "--"), "=")
		if key != "json" && key != "client" && !allowedFlags[p.command][key] {
			return p, fmt.Errorf("flag no admitido en %s: --%s", p.command, key)
		}
		if !has && !boolFlags[key] {
			if i+1 >= len(rest) {
				return p, fmt.Errorf("falta valor: --%s", key)
			}
			i++
			value = rest[i]
		}
		if key == "client" {
			if !clients[value] {
				return p, fmt.Errorf("cliente inválido: %s", value)
			}
			p.client = value
			continue
		}
		if boolFlags[key] && !has {
			value = "true"
		}
		p.flags[key] = value
	}
	if p.run != "" && p.command != "verify" {
		return p, fmt.Errorf("solo verify admite un comando tras --")
	}
	return p, nil
}

// joinCommand convierte los argumentos tras «--» en la línea que ejecuta el
// shell (sh -c o cmd /C). Un solo argumento es ya una línea de shell y se
// conserva tal cual. Con varios, cada uno debe llegar intacto (HCD-119): unirlos
// con espacios dejaba que el shell reinterpretara |, ;, comillas y espacios, y
// `sh -c 'exit 3'` acababa en verde. En sh se entrecomilla cada argumento; en
// cmd no hay entrecomillado fiable (Go reescapa las comillas), así que un
// argumento con espacios o metacaracteres se rechaza (Q1).
func joinCommand(args []string, goos string) (string, error) {
	if len(args) == 1 {
		return args[0], nil
	}
	parts := make([]string, len(args))
	for i, a := range args {
		if goos == "windows" {
			if a == "" || strings.ContainsAny(a, " \t\r\n&|<>^()\"%!") {
				return "", fmt.Errorf("el argumento %q tras -- tiene espacios o metacaracteres de cmd: pasa el comando como una sola cadena, por ejemplo -- \"go test ./... -run X\"", a)
			}
			parts[i] = a
			continue
		}
		parts[i] = shellQuote(a)
	}
	return strings.Join(parts, " "), nil
}

// shellQuote deja intactos los argumentos sin caracteres especiales para sh y
// encierra el resto entre comillas simples, que sh no interpreta por dentro.
func shellQuote(a string) string {
	if a != "" && strings.Trim(a, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_-./=:,+@") == "" {
		return a
	}
	return "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
}

func execute(deps *clikit.Deps, args []string, out, errOut io.Writer) int {
	return executeWithStdin(deps, args, os.Stdin, out, errOut)
}

const maxReviewInputBytes = 1 << 20 // 1 MiB

func decodeStrictReviewPayload(r io.Reader) (domain.HCDDefinitionReviewPayload, error) {
	var payload domain.HCDDefinitionReviewPayload
	raw, err := io.ReadAll(io.LimitReader(r, maxReviewInputBytes+1))
	if err != nil {
		return payload, err
	}
	if len(raw) > maxReviewInputBytes {
		return payload, fmt.Errorf("el archivo de entrada supera el límite de %d bytes", maxReviewInputBytes)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&payload); err != nil {
		return payload, err
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return payload, fmt.Errorf("contenido adicional inesperado tras el objeto JSON")
	}
	return payload, nil
}

func executeWithStdin(deps *clikit.Deps, args []string, stdin io.Reader, out, errOut io.Writer) int {
	p, err := parse(args)
	if err != nil {
		return emitError(out, errOut, p.json, "usage", err.Error())
	}
	if p.command == "index" || p.command == "history" {
		return executeHistory(deps, p, out, errOut)
	}
	if deps == nil || deps.HCD == nil {
		return emitError(out, errOut, p.json, "internal", "HCD no está conectado")
	}
	uc, ctx := deps.HCD, context.Background()
	var view usecases.HCDView
	var findings []domain.HCDFinding
	data := map[string]any{}
	switch p.command {
	case "start":
		planRaw := ""
		if planRef := p.flags["from-plan"]; planRef != "" {
			var r io.Reader
			if planRef == "-" {
				r = stdin
			} else {
				f, openErr := os.Open(planRef)
				if openErr != nil {
					return emitError(out, errOut, p.json, "validation", fmt.Sprintf("no se pudo leer el plan: %v", openErr))
				}
				defer f.Close()
				r = f
			}
			raw, readErr := io.ReadAll(io.LimitReader(r, maxReviewInputBytes+1))
			if readErr != nil {
				return emitError(out, errOut, p.json, "validation", fmt.Sprintf("no se pudo leer el plan: %v", readErr))
			}
			if len(raw) > maxReviewInputBytes {
				return emitError(out, errOut, p.json, "validation", fmt.Sprintf("el plan supera el límite de %d bytes", maxReviewInputBytes))
			}
			planRaw = string(raw)
		}
		view, err = uc.Start(ctx, usecases.HCDStartInput{Kind: p.flags["kind"], Lane: p.flags["lane"], Title: p.flags["title"], Why: p.flags["why"], Intent: p.flags["intent"], PlanRaw: planRaw, Client: p.client})
	case "show", "next":
		view, err = uc.Show(ctx, p.id)
	case "clarify":
		var qid string
		view, qid, err = uc.Clarify(ctx, usecases.HCDClarifyInput{ID: p.id, Ask: p.flags["ask"], Question: p.flags["id"], Answer: p.flags["answer"]})
		data["clarification"] = qid
	case "review":
		kind := p.flags["kind"]
		action := p.flags["action"]
		rev := p.flags["revision"]
		opID := p.flags["operation-id"]
		if kind == "" || action == "" || rev == "" || opID == "" {
			return emitError(out, errOut, p.json, "usage", "review requiere --kind, --action, --revision y --operation-id")
		}
		var payload domain.HCDDefinitionReviewPayload
		inputRef := p.flags["input"]
		if inputRef != "" {
			var r io.Reader
			if inputRef == "-" {
				r = stdin
			} else {
				f, err := os.Open(inputRef)
				if err != nil {
					return emitError(out, errOut, p.json, "validation", fmt.Sprintf("no se pudo leer el archivo de entrada: %v", err))
				}
				defer f.Close()
				r = f
			}
			var decodeErr error
			payload, decodeErr = decodeStrictReviewPayload(r)
			if decodeErr != nil {
				return emitError(out, errOut, p.json, "validation", fmt.Sprintf("entrada de examen inválida: %v", decodeErr))
			}
		}
		if q := p.flags["quote"]; q != "" {
			payload.Quote = q
		}
		if att := p.flags["attempt"]; att != "" {
			payload.AttemptID = att
		} else if att := p.flags["attempt-id"]; att != "" {
			payload.AttemptID = att
		}
		if r := p.flags["reason"]; r != "" {
			payload.Reason = r
		}
		if f := p.flags["finding"]; f != "" {
			payload.FindingID = f
		} else if f := p.flags["finding-id"]; f != "" {
			payload.FindingID = f
		} else if f := p.flags["id"]; f != "" {
			payload.FindingID = f
		}
		if p.flags["recheck"] == "true" {
			payload.Recheck = true
		}

		var event domain.HCDDefinitionReviewEvent
		view, event, err = uc.RecordDefinitionReview(ctx, usecases.HCDDefinitionReviewInput{
			ID:          p.id,
			Revision:    domain.HCDReviewRevision(rev),
			OperationID: domain.HCDReviewOperationID(opID),
			Kind:        kind,
			Action:      action,
			Client:      p.client,
			Payload:     payload,
		})
		if err == nil {
			evData := map[string]any{
				"operation_id": string(event.OperationID),
				"revision":     string(event.Revision),
				"kind":         event.Kind,
				"action":       event.Action,
				"client":       event.Client,
			}
			if event.Payload.Recheck {
				evData["recheck"] = true
			}
			data["event"] = evData
		}
	case "approve":
		view, err = uc.Approve(ctx, usecases.HCDApproveInput{ID: p.id, Quote: p.flags["quote"], Client: p.client})
	case "analyze":
		view, findings, err = uc.Analyze(ctx, p.id)
	case "impact":
		depth := 0
		if rawDepth := strings.TrimSpace(p.flags["depth"]); rawDepth != "" {
			parsedDepth, convErr := strconv.Atoi(rawDepth)
			if convErr != nil || parsedDepth < 1 {
				return emitError(out, errOut, p.json, "validation", fmt.Sprintf("--depth inválido: %q", rawDepth))
			}
			depth = parsedDepth
		}
		var rep domain.HCDImpactReport
		view, rep, err = uc.Impact(ctx, usecases.HCDImpactInput{
			ID:            p.id,
			Files:         splitList(p.flags["files"]),
			Symbol:        p.flags["symbol"],
			File:          p.flags["file"],
			Depth:         depth,
			IncludeCycles: p.flags["cycles"] == "true",
		})
		if err == nil {
			data["impact"] = &rep
		}
	case "verify":
		var ev domain.Evidence
		view, ev, err = uc.Verify(ctx, usecases.HCDVerifyInput{ID: p.id, Tasks: splitList(p.flags["task"]), Stale: p.flags["stale"] == "true", Command: p.run, Manual: p.flags["manual"], ExpectFail: p.flags["expect-fail"] == "true"})
		if err == nil {
			data["evidence"] = map[string]any{"id": ev.ID, "tasks": ev.Tasks, "kind": ev.Kind, "expect_fail": ev.ExpectFail, "exit_code": ev.ExitCode, "passed": ev.Passed(), "red_observed": ev.RedObserved(), "excerpt": ev.Excerpt}
		}
	case "rectify-red":
		var ev domain.Evidence
		view, ev, err = uc.RectifyRed(ctx, usecases.HCDRectifyRedInput{ID: p.id, EvidenceID: p.flags["evidence"], Reason: p.flags["reason"], Quote: p.flags["quote"], Client: p.client})
		if err == nil {
			data["rectification"] = map[string]any{"id": ev.ID, "original_id": ev.Command, "tasks": ev.Tasks, "kind": ev.Kind, "details": ev.Excerpt}
		}
	case "close":
		view, err = uc.Close(ctx, usecases.HCDCloseInput{ID: p.id, Quote: p.flags["quote"], Client: p.client})
	case "cancel":
		view, err = uc.Cancel(ctx, usecases.HCDCloseInput{ID: p.id, Quote: p.flags["quote"], Client: p.client})
	case "promote":
		view, err = uc.Promote(ctx, p.id)
	case "rename":
		view, err = uc.Rename(ctx, usecases.HCDRenameInput{ID: p.id, Title: p.flags["title"]})
		if err == nil {
			data["title"] = view.Unit.Title
		}
	}
	if err != nil {
		return emitError(out, errOut, p.json, errorCode(err), err.Error())
	}
	response := toResponse(view, findings, data)
	if p.json {
		if e := emitJSON(out, response); e != nil {
			return 1
		}
		return 0
	}
	printText(out, response)
	return 0
}

func errorCode(err error) string {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return "not_found"
	case errors.Is(err, domain.ErrInvalidQuote):
		return "invalid_quote"
	case errors.Is(err, domain.ErrNotAllowed):
		return "not_allowed"
	case errors.Is(err, domain.ErrValidation):
		return "validation"
	default:
		return "internal"
	}
}

func toResponse(v usecases.HCDView, findings []domain.HCDFinding, data map[string]any) Response {
	if data == nil {
		data = map[string]any{}
	}
	if _, ok := data["definition_review"]; !ok {
		data["definition_review"] = v.State.DefinitionReviewSummary()
	}
	if v.Git != nil {
		data["git"] = v.Git
	}
	if v.Impact != nil {
		if _, ok := data["impact"]; !ok {
			data["impact"] = v.Impact
		}
	}
	var attempts []map[string]any
	for _, e := range v.State.Evidence {
		if e.Kind == domain.EvidenceCommand && e.ExpectFail && e.ExitCode == 0 {
			_, corrected := v.State.RedAttemptCorrection(e)
			attempts = append(attempts, map[string]any{"id": e.ID, "tasks": e.Tasks, "revision": e.Revision, "rectified": corrected})
		}
	}
	data["unobserved_red_attempts"] = attempts
	r := Response{ProtocolVersion: ProtocolVersion, OK: true, UnitID: v.Unit.ID, Kind: string(v.Unit.Kind), Lane: string(v.Unit.Lane), State: string(v.Unit.State), Stage: string(v.Stage), DocPath: v.Unit.DocPath, DefinitionRev: v.DefinitionRevision, WorkRev: v.WorkRevision, Approved: v.Approved, ConstitutionRev: v.State.ConstitutionRev, PlaybookRev: v.State.PlaybookRev, NormsChanged: v.State.NormsChanged(), Fingerprint: v.State.Fingerprint, RedMissing: v.RedMissing, NextAction: NextAction{Skill: v.Next.Skill, Command: v.Next.Command, Why: v.Next.Why}, Warnings: v.Warnings, Data: data}
	for _, t := range v.Tasks {
		r.Tasks = append(r.Tasks, Task{ID: t.ID, Text: t.Text, Check: t.Check, Status: string(t.Status)})
	}
	for _, f := range findings {
		r.Findings = append(r.Findings, Finding{Severity: string(f.Severity), Code: f.Code, Ref: f.Ref, Message: f.Message})
	}
	for _, c := range v.State.Pending {
		r.PendingChecks = append(r.PendingChecks, PendingCheck{Code: c.Code, Field: c.Field, Message: c.Message})
	}
	return r
}

func printText(w io.Writer, r Response) {
	fmt.Fprintf(w, "%s · %s · %s · paso %s · %s\n", r.UnitID, r.Kind, r.Lane, r.Stage, r.DocPath)
	for _, c := range r.PendingChecks {
		fmt.Fprintf(w, "  falta: %s\n", c.Message)
	}
	for _, t := range r.Tasks {
		fmt.Fprintf(w, "  [%s] %s. %s\n", t.Status, t.ID, t.Text)
	}
	for _, f := range r.Findings {
		fmt.Fprintf(w, "  %s %s %s: %s\n", f.Severity, f.Code, f.Ref, f.Message)
	}
	if len(r.RedMissing) > 0 {
		fmt.Fprintf(w, "  rojo pendiente: %s\n", strings.Join(r.RedMissing, ", "))
	}
	for _, warning := range r.Warnings {
		fmt.Fprintf(w, "  aviso: %s\n", warning)
	}
	if rep, ok := r.Data["impact"].(*domain.HCDImpactReport); ok && rep != nil {
		fmt.Fprintf(w, "Impacto (%s · cobertura %s): %d archivo(s), %d prueba(s) afectada(s)\n", rep.Source, rep.Coverage, len(rep.ChangedFiles), len(rep.AffectedTests))
		for _, cmd := range rep.SuggestedCommands {
			fmt.Fprintf(w, "  sugerido: %s\n", cmd)
		}
		if rep.SymbolImpact != nil {
			fmt.Fprintf(w, "  símbolo %s (d=%d): %d afectado(s)\n", rep.SymbolImpact.Symbol, rep.SymbolImpact.Depth, rep.SymbolImpact.TotalAffected)
		}
		if rep.Cycles != nil {
			fmt.Fprintf(w, "  ciclos: %d\n", rep.Cycles.Count)
		}
		if rep.Warning != "" {
			fmt.Fprintf(w, "  aviso: %s\n", rep.Warning)
		}
	}
	fmt.Fprintf(w, "Siguiente: /%s — %s\n", r.NextAction.Skill, r.NextAction.Why)
}

func splitList(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}
