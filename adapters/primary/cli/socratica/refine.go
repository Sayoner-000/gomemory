package socratica

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"mem/adapters/primary/cli/clikit"
	"mem/adapters/primary/console"
	"mem/application/ports"
	"mem/application/usecases"
	"mem/domain"
)

func (c *socraticaCmd) refine(args []string) int {
	fs := c.flags("refine")
	mode := fs.String("mode", "refine", "refine | scrutiny")
	client := fs.String("client", "", "harness para refinar y ejecutar: claude | codex | opencode")
	printOnly := fs.Bool("print", false, "imprime el prompt aprobado en vez de lanzar el agente")
	raw := fs.Bool("raw", false, "con --print, sin el prefijo >")
	if fs.Parse(args) != nil {
		return socraticaExitUsage
	}
	c.printOnly = *printOnly
	if *mode != string(domain.ModeRefine) && *mode != string(domain.ModeScrutiny) {
		c.sio.errorf("Error: --mode debe ser refine o scrutiny\n")
		return socraticaExitUsage
	}
	promptOut := c.sio.out
	if c.sio.outScreen {
		// On a terminal the printed prompt is painted, not piped.
		promptOut = clikit.TerminalSafe{W: promptOut}
	}
	if *printOnly && c.sio.env != nil {
		// Keep stdout exclusively for the approved prompt.
		c.sio.out, c.sio.outScreen = c.sio.err, c.sio.errScreen
		if c.sio.ui != nil {
			if console.DetectMode(*c.sio.env, false) == console.ModeRich {
				in := c.sio.richIn
				if in == nil {
					in = c.sio.in
				}
				c.sio.ui = console.NewRich(in, c.sio.out)
			} else {
				c.sio.ui = console.NewPlain(c.sio.in, c.sio.out)
			}
		}
	}
	text, err := c.readPrompt(fs.Args())
	if err != nil {
		c.sio.errorf("Error: %v\n", err)
		return socraticaExitUsage
	}
	target := *client
	if target == "" {
		if !c.sio.tty {
			c.sio.errorf("Sin terminal interactiva, elige el harness con --client claude|codex|opencode. Tu prompt queda intacto.\n")
			c.sio.printf("%s\n", text)
			return socraticaExitNoGenerator
		}
		target, err = c.chooseHarness()
		if errors.Is(err, console.ErrCanceled) {
			c.sio.printf("Cancelado. Tu prompt original:\n%s\n", text)
			return socraticaExitOK
		}
		if err != nil {
			c.sio.errorf("%v\n", err)
			c.sio.printf("%s\n", text)
			return socraticaExitNoGenerator
		}
	}
	if !domain.IsSocraticaClient(target) || (*mode != string(domain.ModeRefine) && *mode != string(domain.ModeScrutiny)) {
		c.sio.errorf("Error: --client debe ser claude, codex u opencode y --mode refine o scrutiny\n")
		return socraticaExitUsage
	}
	if !c.u.HarnessAvailable(target) {
		c.sio.errorf("%s no está disponible para refinar; revisa mem socratica status. Tu prompt queda intacto:\n", target)
		c.sio.printf("%s\n", text)
		return socraticaExitNoGenerator
	}
	c.launcher = c.deps.SocraticaExec
	if *printOnly {
		c.launcher = c.deps.SocraticaPrint(promptOut, *raw)
	}
	// Acknowledge immediately, before the generator runs (FR-017).
	c.sio.printf("Generando preguntas con %s…\n", target)
	r, err := c.u.Start(c.ctx, c.deps.Project, target, domain.SocraticaMode(*mode), text)
	if err != nil {
		c.sio.errorf("Error: %v\n", err)
		return socraticaExitUsage
	}
	if r.Flow.Recovered {
		c.sio.printf("Retomando el flujo pendiente %s de %s.\n", r.Flow.ID, r.Flow.Client)
	}
	return c.drive(r.Flow.ID, true)
}

func (c *socraticaCmd) chooseHarness(exclude ...string) (string, error) {
	return clikit.SelectSocraticHarness(c.u.Harnesses(), c.sio.ui, c.sio.in, c.sio.out, func(label, reason string) {
		c.sio.printf("  − %s: %s\n", label, reason)
	}, exclude...)
}

// A progress panel owns the terminal only while the model is running. Stop it
// before any prompt or child process can read/write the same terminal.
func (c *socraticaCmd) generate(id, client string, event domain.Event) (usecases.SocraticaResult, error) {
	label := "Generando preguntas con " + client
	if r, err := c.u.Get(c.ctx, id); err == nil && (r.Flow.Phase == domain.PhaseRewriting || r.Flow.LastStablePhase == domain.PhaseRewriting || event.Kind == "answer" || event.Kind == "skip" || event.Kind == "skip_rest") {
		label = "Reescribiendo con " + client
	}
	if !c.sio.tty || c.sio.env == nil {
		return c.u.Apply(c.ctx, id, event, usecases.OriginLocal)
	}
	flow := console.NewFlow(c.sio.out, *c.sio.env, "Socratica")
	defer flow.Stop()
	flow.Plan(label)
	flow.Progress(label)
	r, err := c.u.Apply(c.ctx, id, event, usecases.OriginLocal)
	step := console.StepResult{Name: label}
	if err != nil {
		step.Status = console.StepFail
		step.Detail = "No se pudo completar la generación"
	}
	flow.Done(step)
	flow.End("")
	return r, err
}

// readPrompt takes the text from the arguments, from stdin with "-", or asks
// for it on a TTY.
func (c *socraticaCmd) readPrompt(rest []string) (string, error) {
	text := strings.Join(rest, " ")
	switch {
	case text == "-":
		// Acotado como todo stdin de mem (H-03, auditoría 2026-10-16).
		data, err := clikit.ReadBounded(c.sio.in, socraticaPromptMax)
		if err != nil {
			return "", err
		}
		text = string(data)
	case text == "" && c.sio.tty:
		c.sio.printf("Tu prompt: ")
		line, err := c.sio.readLine()
		if err != nil {
			return "", fmt.Errorf("no se recibió ningún prompt")
		}
		text = line
	}
	if strings.TrimSpace(text) == "" {
		return "", fmt.Errorf("falta el prompt (texto, - para stdin, o ejecútalo en una terminal)")
	}
	return text, nil
}

// drive runs the flow from its current phase until a terminal answer, an
// explicit exit or the end of the input.
func (c *socraticaCmd) drive(id string, resume bool) int {
	r, err := c.u.Get(c.ctx, id)
	if err == nil && r.Flow.Mode == domain.ModeSpecify {
		return c.showSpecify(r)
	}
	if err == nil && resume && (r.Flow.Phase == domain.PhaseCaptured || r.Flow.Phase == domain.PhaseRewriting) {
		r, err = c.generate(id, r.Flow.Client, domain.Event{Kind: "resume"})
	}
	for {
		if err != nil {
			if errors.Is(err, console.ErrCanceled) {
				c.sio.printf("Flujo pendiente; puedes retomarlo con mem socratica pending --resume %s\n", id)
				return socraticaExitOK
			}
			current, getErr := c.u.Get(c.ctx, id)
			if getErr != nil || current.Flow.Phase != domain.PhaseFailed {
				c.sio.errorf("Error: %v\n", err)
				return socraticaExitUsage
			}
			r, err = current, nil
		}
		f := r.Flow
		switch {
		case f.InFlight:
			c.sio.printf("Envío en curso: otro proceso está despachando este flujo. No se cambió nada.\n")
			return socraticaExitUsage
		case f.Uncertain:
			return c.reconcile(f)
		}
		switch f.Phase {
		case domain.PhaseQuestions:
			r, err = c.ask(f)
		case domain.PhaseCaptured, domain.PhaseRewriting:
			r, err = c.generate(id, f.Client, domain.Event{Kind: "resume"})
		case domain.PhaseReview, domain.PhaseApproved:
			return c.review(f)
		case domain.PhaseFailed:
			return c.failed(f)
		case domain.PhaseDispatched:
			c.sio.printf("Ya enviado (%s).\n", f.DispatchID)
			return socraticaExitOK
		case domain.PhaseCancelled:
			c.sio.printf("%s\n", f.OriginalPrompt)
			return socraticaExitOK
		default:
			return socraticaExitUsage
		}
	}
}

// ask asks the next unanswered question. Without a TTY the remaining ones
// are skipped: an unanswered question counts as omitted.
func (c *socraticaCmd) ask(f domain.RefinementFlow) (usecases.SocraticaResult, error) {
	if !c.sio.tty {
		return c.u.Apply(c.ctx, f.ID, domain.Event{Kind: "skip_rest"}, usecases.OriginLocal)
	}
	i := len(f.Answers)
	q := f.Questions[i]
	if c.sio.ui != nil {
		opts := make([]console.Option, 0, len(q.Options)+3)
		for n, o := range q.Options {
			opts = append(opts, console.Option{Value: fmt.Sprint(n), Label: o})
		}
		opts = append(opts, console.Option{Value: "other", Label: "Otra respuesta"}, console.Option{Value: "skip", Label: "Omitir pregunta"}, console.Option{Value: "skip_rest", Label: "Omitir el resto y mejorar"})
		choice, err := c.sio.ui.Select(fmt.Sprintf("Pregunta %d de %d · %s", i+1, len(f.Questions), q.Text), opts)
		if err != nil {
			return usecases.SocraticaResult{}, console.ErrCanceled
		}
		ev := domain.Event{Kind: "answer", Answer: domain.Answer{QuestionIndex: i}}
		switch choice {
		case "skip", "skip_rest":
			ev.Kind = choice
		case "other":
			c.sio.printf("Tu respuesta: ")
			custom, readErr := c.sio.readLine()
			if readErr != nil || strings.TrimSpace(custom) == "" {
				return usecases.SocraticaResult{}, console.ErrCanceled
			}
			ev.Answer.Custom = custom
		default:
			var n int
			if _, err := fmt.Sscanf(choice, "%d", &n); err != nil || n < 0 || n >= len(q.Options) {
				return c.u.Get(c.ctx, f.ID)
			}
			ev.Answer.Choice = q.Options[n]
		}
		return c.answer(f, ev)
	}
	c.sio.printf("\nPregunta %d de %d: %s\n", i+1, len(f.Questions), q.Text)
	for n, o := range q.Options {
		c.sio.printf("  %d) %s\n", n+1, o)
	}
	c.sio.printf("  o) Otra (escríbela)   s) Omitir   S) Omitir el resto y mejorar ya\n> ")
	for {
		line, err := c.sio.readLine()
		if err != nil {
			return c.answer(f, domain.Event{Kind: "skip_rest"})
		}
		switch line = strings.TrimSpace(line); line {
		case "S":
			return c.answer(f, domain.Event{Kind: "skip_rest"})
		case "s":
			return c.answer(f, domain.Event{Kind: "skip"})
		case "o":
			c.sio.printf("Tu respuesta: ")
			custom, err := c.sio.readLine()
			if err == nil && strings.TrimSpace(custom) != "" {
				return c.answer(f, domain.Event{Kind: "answer", Answer: domain.Answer{QuestionIndex: i, Custom: custom}})
			}
		default:
			var n int
			if _, err := fmt.Sscanf(line, "%d", &n); err == nil && n >= 1 && n <= len(q.Options) {
				return c.answer(f, domain.Event{Kind: "answer", Answer: domain.Answer{QuestionIndex: i, Choice: q.Options[n-1]}})
			}
		}
		c.sio.printf("Elige un número, o, s o S: ")
	}
}

func (c *socraticaCmd) answer(f domain.RefinementFlow, ev domain.Event) (usecases.SocraticaResult, error) {
	if ev.Kind == "skip_rest" || len(f.Answers)+1 == len(f.Questions) {
		return c.generate(f.ID, f.Client, ev)
	}
	return c.u.Apply(c.ctx, f.ID, ev, usecases.OriginLocal)
}

func (c *socraticaCmd) action(title, fallback string, opts []console.Option) (string, error) {
	if c.sio.ui != nil {
		return c.sio.ui.Select(title, opts)
	}
	c.sio.printf("%s", fallback)
	return c.sio.readLine()
}

func (c *socraticaCmd) printReview(f domain.RefinementFlow) {
	if c.sio.env != nil && c.sio.tty {
		layout := console.NewLayout(*c.sio.env)
		c.sio.printf("\n%s\n", rendered(layout.Panel("Revisión · "+f.Client, "Original", "", strings.Split(domain.StripTerminalControls(f.OriginalPrompt), "\n"))))
		c.sio.printf("%s\n", rendered(layout.Panel("Propuesta", "", "", strings.Split(domain.StripTerminalControls(f.ProposedPrompt), "\n"))))
	} else {
		c.sio.printf("\n── Original ──\n%s\n\n── Propuesta ──\n%s\n\n", f.OriginalPrompt, f.ProposedPrompt)
	}
	c.sio.printf("Palabras: %d → %d · adiciones: %d\n", domain.WordCount(f.OriginalPrompt), domain.WordCount(f.ProposedPrompt), len(f.Additions))
	for _, a := range f.Additions {
		c.sio.printf("  + %s\n", a)
	}
	if s := f.Scrutiny; s != nil {
		c.sio.printf("\n── Síntesis ──\n%s\n", s.Restatement)
		for _, a := range s.Assumptions {
			c.sio.printf("  · [%s] %s\n", a.Kind, a.Text)
		}
		if s.StrongestSupport != "" {
			c.sio.printf("A favor: %s\n", s.StrongestSupport)
		}
		if s.StrongestObjection != "" {
			c.sio.printf("Objeción más fuerte: %s\n", s.StrongestObjection)
		}
		for _, h := range s.Hypotheses {
			c.sio.printf("Hipótesis: %s\n", strings.TrimPrefix(h, "Hipótesis: "))
		}
	}
}

// review shows the proposal and its actions. Without a TTY it only prints:
// the flow stays pending for `pending --resume`.
func (c *socraticaCmd) review(f domain.RefinementFlow) int {
	c.printReview(f)
	if !c.sio.tty {
		c.sio.printf("\nSin terminal interactiva no se ejecuta nada. Retómalo con: mem socratica pending --resume %s\n", f.ID)
		return socraticaExitOK
	}
	for {
		offered := c.u.LocalActions(f, !c.printOnly)
		var opts []console.Option
		var hints []string
		for _, m := range []struct {
			action usecases.SocraticaAction
			opt    console.Option
			hint   string
		}{
			{usecases.ActionExecute, console.Option{Value: "e", Label: "Ejecutar en " + f.Client}, "[e]jecutar"},
			{usecases.ActionEdit, console.Option{Value: "d", Label: "Editar propuesta"}, "[d]itar"},
			{usecases.ActionCopy, console.Option{Value: "c", Label: "Copiar propuesta"}, "[c]opiar"},
			{usecases.ActionCancel, console.Option{Value: "x", Label: "Cancelar", Hint: "conservar el original"}, "[x]cancelar"},
		} {
			if slices.Contains(offered, m.action) {
				opts, hints = append(opts, m.opt), append(hints, m.hint)
			}
		}
		line, err := c.action("Socratica · ¿Qué quieres hacer con la propuesta?", "\n"+strings.Join(hints, " ")+": ", opts)
		if err != nil {
			return socraticaExitOK
		}
		key := strings.TrimSpace(line)
		// Only the keys of the actions LocalActions offers are accepted.
		if !slices.ContainsFunc(opts, func(o console.Option) bool { return o.Value == key }) {
			continue
		}
		switch key {
		case "e":
			return c.execute(f)
		case "d":
			edited, ok := c.readEdit()
			if !ok {
				continue
			}
			r, err := c.u.Apply(c.ctx, f.ID, domain.Event{Kind: "edit", Proposed: edited}, usecases.OriginLocal)
			if err != nil {
				c.sio.errorf("Error: %v\n", err)
				continue
			}
			f = r.Flow
			c.printReview(f)
		case "c":
			c.copy(f.ProposedPrompt)
		case "x":
			return c.cancel(f.ID)
		}
	}
}

// readEdit reads lines until one containing only ".".
func (c *socraticaCmd) readEdit() (string, bool) {
	c.sio.printf("Escribe el prompt editado y termina con una línea que contenga solo «.»:\n")
	var lines []string
	for {
		line, err := c.sio.readLine()
		if err != nil || line == "." {
			break
		}
		lines = append(lines, line)
	}
	text := strings.Join(lines, "\n")
	return text, strings.TrimSpace(text) != ""
}

// copy uses OSC 52 on a terminal that is not dumb; otherwise it prints a
// delimited block to copy by hand. No system utility is invoked.
func (c *socraticaCmd) copy(text string) {
	text = domain.StripTerminalControls(domain.ProtectText(text))
	if c.sio.tty && os.Getenv("TERM") != "dumb" && os.Getenv("TERM") != "" {
		_, _ = fmt.Fprintf(c.sio.out, "\x1b]52;c;%s\x07", base64.StdEncoding.EncodeToString([]byte(text)))
		c.sio.printf("Copiado al portapapeles (OSC 52). Si tu terminal no lo admite, cópialo de aquí:\n")
	}
	c.sio.printf("-----8<-----\n%s\n-----8<-----\n", text)
}

func (c *socraticaCmd) cancel(id string) int {
	r, err := c.u.Apply(c.ctx, id, domain.Event{Kind: "cancel"}, usecases.OriginLocal)
	if err != nil {
		c.flowError(id, err)
		return socraticaExitUsage
	}
	if r.Flow.InFlight {
		c.sio.printf("Envío en curso: otro proceso está despachando este flujo. No se cambió nada.\n")
		return socraticaExitUsage
	}
	if r.Flow.OriginalPrompt == "" {
		c.sio.printf("Cancelado. El original no está disponible en esta instancia.\n")
		return socraticaExitOK
	}
	c.sio.printf("Cancelado. Tu prompt original:\n%s\n", r.Flow.OriginalPrompt)
	return socraticaExitOK
}

// flowError reports a failure to load flow id: an unknown id reads as such,
// and any other failure keeps its own cause instead of posing as "not found".
func (c *socraticaCmd) flowError(id string, err error) {
	if errors.Is(err, domain.ErrNotFound) {
		c.sio.errorf("Error: no existe el flujo %s\n", id)
		return
	}
	c.sio.errorf("Error: %v\n", err)
}

// showSpecify only reports a specify flow: its preparation belongs to the
// agent, so the generic local routes (generate, review, edit, execute) never
// see it. Reading starts nothing and consumes nothing.
func (c *socraticaCmd) showSpecify(r usecases.SocraticaResult) int {
	f := r.Flow
	v := usecases.SpecifyView(f)
	c.sio.printf("Flujo %s · modo specify · %s\n", f.ID, f.Client)
	if f.PrivateStateUnavailable {
		c.sio.printf("Reserva privada: el contenido solo existe en la instancia que lo inició; esta consulta no puede mostrarlo ni recuperarlo.\nPuedes cancelar la reserva y empezar de nuevo: mem socratica pending --cancel %s\n", f.ID)
		return socraticaExitOK
	}
	c.sio.printf("Fase: %s · Etapa: %s · Revisión: %d · Preguntas: %d/%d\n", f.Phase, v.Stage, f.Revision, v.QuestionsUsed, domain.MaxSocraticaQuestions)
	c.sio.printf("Original:\n%s\n", f.OriginalPrompt)
	switch {
	case f.InFlight:
		c.sio.printf("Envío en curso: otro proceso está despachando este flujo.\n")
	case f.Uncertain:
		c.sio.printf("Envío incierto: puede que ya se haya enviado; decídelo desde el agente (reenviar o marcar como enviado).\n")
	case f.Phase == domain.PhaseReview:
		c.sio.printf("Preparación comprobada: pendiente de que la persona la revise y elija «Aprobar y generar especificación» en el agente.\n")
	case f.Phase == domain.PhaseApproved:
		c.sio.printf("Aprobado, sin enviar: el agente confirma y entrega a Spec Kit.\n")
	case f.Phase == domain.PhaseDispatched:
		c.sio.printf("Ya enviado (%s).\n", f.DispatchID)
	}
	for _, check := range v.PendingChecks {
		c.sio.printf("  - %s @ %s: %s\n", check.Code, check.Path, check.Message)
	}
	// A terminal flow can neither be resumed nor cancelled.
	if f.Phase.Terminal() {
		c.sio.printf("Aquí solo se consulta; el resultado o un reenvío se gestionan desde el agente (%s) con socratica_flow.\n", f.Client)
		return socraticaExitOK
	}
	c.sio.printf("Esto se prepara desde el agente: retómalo en %s con socratica_flow (get o resume). Aquí solo se consulta; no se genera ni se ejecuta nada.\nPara descartarlo: mem socratica pending --cancel %s\n", f.Client, f.ID)
	return socraticaExitOK
}

// execute delegates the whole dispatch to the use case (R4).
func (c *socraticaCmd) execute(f domain.RefinementFlow) int {
	if !c.sio.tty {
		c.sio.printf("Sin terminal interactiva no se ejecuta nada.\n")
		return socraticaExitOK
	}
	launcher := c.launcher
	if launcher == nil {
		launcher = c.deps.SocraticaExec
	}
	r, err := c.u.Execute(c.ctx, f.ID, f.Client, launcher)
	switch {
	case errors.Is(err, usecases.ErrDispatchUnconfirmed):
		c.sio.errorf("Error: el agente arrancó pero no se pudo confirmar el envío; no reintentes. Revísalo con: mem socratica pending --resume %s\n", f.ID)
		return socraticaExitUsage
	case errors.Is(err, usecases.ErrDispatchUncertain):
		c.sio.errorf("Puede que ya se haya enviado. Decide con: mem socratica pending --resume %s\n", f.ID)
		return socraticaExitUsage
	case errors.Is(err, ports.ErrLaunchFailed):
		c.sio.errorf("No se pudo arrancar %s: %v\nEl flujo queda aprobado sin confirmar; retómalo con: mem socratica pending --resume %s\n", f.Client, err, f.ID)
		return socraticaExitUsage
	case err != nil:
		c.sio.errorf("Error: %v\n", err)
		return socraticaExitUsage
	case r.Flow.InFlight:
		c.sio.printf("Envío en curso: otro proceso está despachando este flujo. No se cambió nada.\n")
		return socraticaExitUsage
	case r.Flow.AlreadyDispatched:
		c.sio.printf("Ya enviado (%s).\n", r.Flow.DispatchID)
		return socraticaExitOK
	}
	// stderr: with --print, stdout carries only the prompt.
	c.sio.errorf("Enviado a %s (%s).\n", f.Client, r.Flow.DispatchID)
	return socraticaExitOK
}

// failed keeps the original byte for byte and asks for an explicit choice
// (FR-016); "send my original" goes through Execute with send_original.
func (c *socraticaCmd) failed(f domain.RefinementFlow) int {
	info := c.u.ExplainFailure(f.LastError)
	c.sio.printf("\nNo se pudo generar: %s\nTu prompt original queda intacto:\n%s\n", info.Message, f.OriginalPrompt)
	if !c.sio.tty {
		return socraticaExitUsage
	}
	offered := c.u.LocalActions(f, !c.printOnly)
	for {
		opts := []console.Option{{Value: "h", Label: "Cambiar harness", Hint: "conservar el prompt y volver a refinar"}, {Value: "x", Label: "Cancelar", Hint: "conservar el original"}, {Value: "o", Label: "Enviar mi original", Hint: "ejecutar sin refinamiento"}}
		if slices.Contains(offered, usecases.ActionAssist) {
			opts = append([]console.Option{{Value: "a", Label: "Continuar asistido en " + f.Client, Hint: "preguntas y propuesta dentro del harness; sin ejecutar la tarea"}}, opts...)
		}
		fallback := "\n[h]cambiar harness [o]riginal [x]cancelar: "
		if slices.Contains(offered, usecases.ActionRetry) {
			opts = append(opts, console.Option{Value: "r", Label: "Reintentar con " + f.Client, Hint: "misma configuración"})
			fallback = "\n[r]eintentar [o]riginal [x]cancelar [h]cambiar harness: "
		}
		if slices.Contains(offered, usecases.ActionAssist) {
			fallback += "[a]continuar asistido: "
		}
		line, err := c.action("Socratica · No se pudo generar con "+f.Client, fallback, opts)
		if err != nil {
			return socraticaExitUsage
		}
		switch strings.TrimSpace(line) {
		case "a":
			if !slices.Contains(offered, usecases.ActionAssist) {
				continue
			}
			c.sio.printf("Abriendo Socratica asistida en %s. Tu original se refina en la conversación; todavía no se ejecuta.\n", f.Client)
			if err := c.u.Assist(c.ctx, f.ID, c.deps.SocraticaExec); err != nil {
				c.sio.errorf("No se pudo abrir la sesión asistida: %v\n", err)
				return socraticaExitUsage
			}
			c.sio.printf("Sesión asistida terminada. Consulta el flujo con mem socratica pending.\n")
			return socraticaExitOK
		case "h":
			return c.changeHarness(f)
		case "r":
			if !slices.Contains(offered, usecases.ActionRetry) {
				c.sio.printf("Elige otro harness o corrige su configuración antes de continuar.\n")
				continue
			}
			if _, err := c.generate(f.ID, f.Client, domain.Event{Kind: "retry"}); err != nil {
				current, getErr := c.u.Get(c.ctx, f.ID)
				if getErr != nil {
					c.sio.errorf("Error: %v\n", err)
					return socraticaExitUsage
				}
				f = current.Flow
				info = c.u.ExplainFailure(f.LastError)
				c.sio.printf("\nNo se pudo generar: %s\n", info.Message)
				continue
			}
			return c.drive(f.ID, false)
		case "o":
			return c.execute(f)
		case "x":
			return c.cancel(f.ID)
		}
	}
}

func (c *socraticaCmd) changeHarness(f domain.RefinementFlow) int {
	client, err := c.chooseHarness(f.Client)
	if errors.Is(err, console.ErrCanceled) {
		return socraticaExitOK
	}
	if err != nil {
		c.sio.errorf("No hay otro harness disponible. El original sigue en el flujo %s.\n", f.ID)
		return socraticaExitNoGenerator
	}
	r, err := c.u.ChangeHarness(c.ctx, f.ID, client)
	if err != nil {
		c.sio.errorf("Error: %v\n", err)
		return socraticaExitUsage
	}
	c.sio.printf("Generando preguntas con %s…\n", client)
	return c.drive(r.Flow.ID, true)
}

// reconcile handles a claim without ack: the person decides, never mem.
func (c *socraticaCmd) reconcile(f domain.RefinementFlow) int {
	c.sio.printf("Puede que ya se haya enviado (%s). No se relanza nada automáticamente.\n", f.DispatchID)
	if !c.sio.tty {
		return socraticaExitUsage
	}
	for {
		line, err := c.action("Socratica · Conciliar envío", "[m]arcar enviado [r]eenviar [x]cancelar: ", []console.Option{{Value: "m", Label: "Marcar como enviado"}, {Value: "r", Label: "Reenviar", Hint: "puede duplicar una tarea ya iniciada"}, {Value: "x", Label: "Cancelar"}})
		if err != nil {
			return socraticaExitUsage
		}
		action := map[string]usecases.SocraticaAction{"m": usecases.ActionMarkDispatched, "r": usecases.ActionResend, "x": usecases.ActionCancel}[strings.TrimSpace(line)]
		if action == "" || !slices.Contains(c.u.LocalActions(f, !c.printOnly), action) {
			continue
		}
		kind := string(action)
		r, err := c.u.Apply(c.ctx, f.ID, domain.Event{Kind: kind, DispatchID: f.DispatchID}, usecases.OriginLocal)
		if err != nil {
			c.sio.errorf("Error: %v\n", err)
			return socraticaExitUsage
		}
		if r.Flow.InFlight {
			c.sio.printf("Envío en curso: otro proceso está despachando este flujo. No se cambió nada.\n")
			return socraticaExitUsage
		}
		switch kind {
		case "mark_dispatched":
			c.sio.printf("Marcado como enviado.\n")
			return socraticaExitOK
		case "cancel":
			c.sio.printf("Cancelado. Tu prompt original:\n%s\n", r.Flow.OriginalPrompt)
			return socraticaExitOK
		}
		return c.execute(r.Flow)
	}
}
