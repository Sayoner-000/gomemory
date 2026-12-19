package socratica

import (
	"time"

	"mem/application/ports"
	"mem/application/usecases"
	"mem/domain"
)

func (c *socraticaCmd) toggle(on bool, args []string) int {
	name := "off"
	if on {
		name = "on"
	}
	fs := c.flags(name)
	client := fs.String("client", "", "claude | codex | opencode")
	unverified := false
	if on {
		fs.BoolVar(&unverified, "unverified", false, "activa sin evidencia de aceptación (solo para obtenerla)")
	}
	if fs.Parse(args) != nil || !domain.IsSocraticaClient(*client) {
		c.sio.errorf("Uso: mem socratica %s --client claude|codex|opencode\n", name)
		return socraticaExitUsage
	}
	if on && !domain.CapabilitiesForSocratica(*client).Interception && !unverified {
		c.sio.errorf("Intercepción no soportada en %s (sin evidencia de aceptación). No se cambió nada.\n", *client)
		c.sio.errorf("Para probarla y obtener esa evidencia: mem socratica on --client %s --unverified\n", *client)
		return socraticaExitUsage
	}
	s := c.deps.SettingsRepo.Read(c.deps.Root)
	if s.Interception == nil {
		s.Interception = map[string]bool{}
	}
	if s.InterceptionUnverified == nil {
		s.InterceptionUnverified = map[string]bool{}
	}
	s.Interception[*client] = on
	s.InterceptionUnverified[*client] = on && unverified
	if err := c.writeSettings(s); err != nil {
		c.sio.errorf("Error: %v\n", err)
		return socraticaExitUsage
	}
	switch {
	case on && unverified:
		c.sio.printf("Aviso: intercepción sin verificar en %s.\n", *client)
	case on:
		c.sio.printf("Intercepción activada en %s.\n", *client)
	default:
		c.sio.printf("Intercepción desactivada en %s.\n", *client)
	}
	return socraticaExitOK
}

// writeSettings persists and keeps the in-process use case in step, so a
// long-lived caller (the TUI) never acts on settings read at startup.
func (c *socraticaCmd) writeSettings(s ports.SettingsData) error {
	if _, err := domain.ValidateSocraticaSettings(s.SocraticaSettings); err != nil {
		return err
	}
	if err := c.deps.SettingsRepo.Write(c.deps.Root, s); err != nil {
		return err
	}
	c.u.Settings = s.SocraticaSettings
	return nil
}

func (c *socraticaCmd) status() int {
	settings, err := domain.ValidateSocraticaSettings(c.deps.SettingsRepo.Read(c.deps.Root).SocraticaSettings)
	if err != nil {
		c.sio.errorf("Error: %v\n", err)
		return socraticaExitUsage
	}
	pending, err := c.u.Pending(c.ctx, c.deps.Project)
	if err != nil {
		c.sio.errorf("Error: %v\n", err)
		return socraticaExitStorage
	}
	byClient := map[string]domain.RefinementFlow{}
	for _, r := range pending {
		byClient[r.Flow.Client] = r.Flow
	}
	for _, client := range []string{"claude", "codex", "opencode"} {
		caps := domain.CapabilitiesForSocratica(client)
		state := "desactivada"
		switch {
		case settings.Interception[client] && caps.Interception:
			state = "activa"
		case settings.Interception[client] && settings.InterceptionUnverified[client]:
			state = "sin verificar"
		}
		c.sio.printf("%-9s intercepción: %-13s capacidades: comando=%t intercepción=%t portapapeles=%t", client, state, caps.NamedCommand, caps.Interception, caps.Clipboard)
		if f, ok := byClient[client]; ok {
			c.sio.printf("  pendiente: %s (%s, hace %s)", f.ID, f.Phase, time.Since(f.UpdatedAt).Round(time.Minute))
		}
		c.sio.printf("\n")
	}
	c.sio.printf("Modo privado: %t · harness: se elige en cada flujo\n", settings.Private)
	for _, h := range c.u.Harnesses() {
		state := "disponible"
		if !h.Available {
			state = h.Reason
		}
		c.sio.printf("  %s: %s\n", h.Label, state)
	}
	return socraticaExitOK
}

func (c *socraticaCmd) pending(args []string) int {
	fs := c.flags("pending")
	resume := fs.String("resume", "", "retoma un flujo")
	cancel := fs.String("cancel", "", "cancela un flujo e imprime el original")
	if fs.Parse(args) != nil {
		return socraticaExitUsage
	}
	switch {
	case *cancel != "":
		return c.cancel(*cancel)
	case *resume != "":
		c.launcher = c.deps.SocraticaExec
		r, err := c.u.Get(c.ctx, *resume)
		if err != nil {
			c.flowError(*resume, err)
			return socraticaExitUsage
		}
		if r.Flow.Mode == domain.ModeSpecify {
			return c.showSpecify(r)
		}
		if r.Flow.Phase == domain.PhaseApproved && !r.Flow.Uncertain && !r.Flow.InFlight {
			// Approved without ack nor claim: nothing ran, back to review.
			r, err = c.u.Resume(c.ctx, *resume, usecases.OriginLocal)
			if err != nil {
				c.sio.errorf("Error: %v\n", err)
				return socraticaExitUsage
			}
		}
		return c.drive(*resume, true)
	}
	rows, err := c.u.Pending(c.ctx, c.deps.Project)
	if err != nil {
		c.sio.errorf("Error: %v\n", err)
		return socraticaExitStorage
	}
	if len(rows) == 0 {
		c.sio.printf("Sin flujos pendientes.\n")
	}
	for _, r := range rows {
		state := string(r.Flow.Phase)
		if r.Flow.Mode == domain.ModeSpecify {
			state = "specify:" + string(usecases.SpecifyView(r.Flow).Stage)
			if r.Flow.PrivateStateUnavailable {
				state = "specify:reserva"
			}
		}
		switch {
		case r.Flow.InFlight:
			state = "envío en curso"
		case r.Flow.Uncertain:
			state = "envío incierto"
		}
		c.sio.printf("%s  %-8s %-15s hace %s  %s\n", r.Flow.ID, r.Flow.Client, state, time.Since(r.Flow.UpdatedAt).Round(time.Minute), truncateRunes(r.Flow.OriginalPrompt, 50))
	}
	return socraticaExitOK
}

func (c *socraticaCmd) private(args []string) int {
	if len(args) != 1 || (args[0] != "on" && args[0] != "off") {
		c.sio.errorf("Uso: mem socratica private on|off\n")
		return socraticaExitUsage
	}
	s := c.deps.SettingsRepo.Read(c.deps.Root)
	s.Private = args[0] == "on"
	if err := c.writeSettings(s); err != nil {
		c.sio.errorf("Error: %v\n", err)
		return socraticaExitUsage
	}
	if s.Private {
		c.sio.printf("Modo privado activado: Socratica no guarda historial.\n")
	} else {
		c.sio.printf("Modo privado desactivado.\n")
	}
	return socraticaExitOK
}
