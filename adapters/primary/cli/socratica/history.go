package socratica

import (
	"encoding/json"
	"strings"

	"mem/application/usecases"
	"mem/domain"
)

func (c *socraticaCmd) history(args []string) int {
	fs := c.flags("history")
	client := fs.String("client", "", "filtra por agente")
	show := fs.String("show", "", "muestra un registro completo")
	asJSON := fs.Bool("json", false, "salida JSON")
	if fs.Parse(args) != nil {
		return socraticaExitUsage
	}
	rows, err := c.u.History(c.ctx, c.deps.Project, *client)
	if err != nil {
		c.sio.errorf("Error: %v\n", err)
		return socraticaExitUsage
	}
	if *show != "" {
		return c.showHistory(rows, *show)
	}
	if *asJSON {
		data, err := json.MarshalIndent(rows, "", "  ")
		if err != nil {
			return socraticaExitUsage
		}
		c.sio.printf("%s\n", data)
		return socraticaExitOK
	}
	if len(rows) == 0 {
		c.sio.printf("Sin historial de Socratica.\n")
		return socraticaExitOK
	}
	for _, h := range rows {
		c.sio.printf("%s  %s  %-8s %-8s %d→%d  %s\n", h.ID, h.CompletedAt.Local().Format("2006-01-02 15:04"), h.Client, h.Mode, h.WordsBefore, h.WordsAfter, truncateRunes(h.OriginalPrompt, 50))
	}
	return socraticaExitOK
}

func (c *socraticaCmd) showHistory(rows []domain.RefinementHistory, id string) int {
	for _, h := range rows {
		if h.ID != id && h.FlowID != id {
			continue
		}
		c.sio.printf("── Original ──\n%s\n\n── Propuesta ──\n%s\n", h.OriginalPrompt, h.ProposedPrompt)
		if h.ApprovedPrompt != "" {
			c.sio.printf("\n── Aprobado ──\n%s\n", h.ApprovedPrompt)
		}
		r, err := c.u.Get(c.ctx, h.FlowID)
		if err != nil || r.Flow.Phase != domain.PhaseDispatched {
			return socraticaExitOK
		}
		// A consumed authorization is never resent automatically (I10).
		c.sio.printf("\nYa enviado (%s).\n", r.Flow.DispatchID)
		// A specify flow is resent by the agent only: the local executor refuses
		// it, and resending here would already have dropped its outcome.
		if r.Flow.Mode == domain.ModeSpecify {
			c.sio.printf("El reenvío de specify se decide desde el agente (%s) con socratica_flow; aquí solo se consulta.\n", r.Flow.Client)
			return socraticaExitOK
		}
		if !c.sio.tty {
			return socraticaExitOK
		}
		c.sio.printf("[r]eenviar (autorización nueva) o Intro para salir: ")
		if line, err := c.sio.readLine(); err != nil || strings.TrimSpace(line) != "r" {
			return socraticaExitOK
		}
		c.sio.printf("¿Seguro? La tarea podría ejecutarse dos veces. Escribe «reenviar» para confirmar: ")
		if line, err := c.sio.readLine(); err != nil || strings.TrimSpace(line) != "reenviar" {
			c.sio.printf("No se reenvió nada.\n")
			return socraticaExitOK
		}
		resent, err := c.u.Apply(c.ctx, r.Flow.ID, domain.Event{Kind: "force_resend", DispatchID: r.Flow.DispatchID}, usecases.OriginLocal)
		if err != nil {
			c.sio.errorf("Error: %v\n", err)
			return socraticaExitUsage
		}
		return c.execute(resent.Flow)
	}
	c.sio.errorf("No existe el registro %s en el historial.\n", id)
	return socraticaExitUsage
}
