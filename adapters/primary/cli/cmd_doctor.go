package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"mem/adapters/primary/console"
	"mem/application/usecases"
	"mem/domain"
	"mem/version"
)

// doctorChannelJSON es la forma JSON de un domain.ActivationChannel,
// documentada en contracts/doctor-report.md.
type doctorChannelJSON struct {
	Arm    string `json:"arm"`
	Agent  string `json:"agent"`
	Scope  string `json:"scope"`
	Kind   string `json:"kind"`
	State  string `json:"state"`
	Detail string `json:"detail,omitempty"`

	// Efecto y Remedio hacen accionable la salida legible por máquina (FR-007):
	// quien la consume no debería tener que reimplementar la traducción de
	// mecanismo a consecuencia. Solo se pueblan en los canales rotos: en uno
	// sano no hay nada que corregir, y en una degradación declarada tampoco.
	Efecto          string `json:"efecto,omitempty"`
	Remedio         string `json:"remedio,omitempty"`
	RemedioAdvierte string `json:"remedio_advierte,omitempty"`
}

type doctorReportJSON struct {
	Shield       *domain.ShieldReport `json:"shield,omitempty"`
	Version      string               `json:"version"`
	Problems     int                  `json:"problems"`
	Channels     []doctorChannelJSON  `json:"channels"`
	Degradations []string             `json:"degradations"`
	OpenCode     *doctorOpenCodeJSON  `json:"opencode,omitempty"`
	// Compression (feature 033, FR-029): estado del motor nativo.
	Compression doctorCompressionJSON `json:"compression"`
	// Binary (feature 034, FR-033): binario global, copias locales y aviso de
	// versión. La clave "version" ya es la versión de gomemory.
	Binary doctorBinaryJSON `json:"binary"`
	// Fixes (HCD-063): solo con --fix; problems ya refleja el estado final.
	Fixes *doctorFixReportJSON `json:"fixes,omitempty"`
	// EmptyStores (HCD-081): stores retirables del almacén global; informativo.
	EmptyStores *doctorEmptyStoresJSON `json:"empty_stores,omitempty"`
	// SearchIndex (HCD-087): memorias fuera del índice de búsqueda o desfasadas.
	SearchIndex *doctorSearchIndexJSON `json:"search_index,omitempty"`
}

// CmdDoctor implementa `mem doctor [--json] [--strict] [--fix]`: el reporte
// de cobertura de los dos brazos (feature 019, contracts/doctor-report.md).
// Sin --strict, termina SIEMPRE con código 0 — un diagnóstico no debe romper
// el flujo de quien lo consulta. Con --fix aplica las correcciones de lo que
// gestiona gomemory y vuelve a diagnosticar (HCD-063).
func CmdDoctor(deps *Deps, args []string) {
	fs := newFlagSet("doctor", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "Salida JSON estable, para scripts")
	strict := fs.Bool("strict", false, "Terminar con código != 0 si hay problemas")
	shield := fs.Bool("shield", false, "Escanear configuración de agentes en solo lectura")
	fix := fs.Bool("fix", false, "Aplicar las correcciones de lo que gestiona gomemory y volver a diagnosticar")
	dryRun := fs.Bool("dry-run", false, "Con --fix: mostrar el plan sin ejecutar nada")
	yes := fs.Bool("yes", false, "Con --fix: aplicar sin preguntar, también lo que afecta a toda la máquina")
	fs.BoolVar(yes, "y", false, "Alias de --yes")
	if err := fs.Parse(args); err != nil {
		return
	}

	root := deps.Root
	if root == "" {
		root, _ = deps.ProjectRepo.FindRoot()
	}

	st := collectDoctor(deps, root)
	var fixes *doctorFixReportJSON
	if *fix {
		mode := fixConfirm
		switch {
		case *dryRun:
			mode = fixSimulate
		case *yes:
			mode = fixAll
		case *asJSON:
			// Un script que lee JSON no puede contestar preguntas.
			mode = fixSimulate
		}
		var rep doctorFixReportJSON
		st, rep = runDoctorFix(deps, root, st, mode, !*asJSON)
		fixes = &rep
	}
	report, openCode, problems := st.report, st.openCode, st.problems
	compressionState, binaryState := st.compression, st.binary
	emptyStores := doctorEmptyStores(root)
	var shieldReport *domain.ShieldReport
	if *shield {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		r := usecases.ShieldScan(ctx, deps.AgentConfig, deps.ShieldState)
		cancel()
		shieldReport = &r
	}

	if *asJSON {
		out := doctorReportJSON{
			Shield:       shieldReport,
			Version:      version.Version,
			Problems:     problems,
			Degradations: report.Degradations,
			OpenCode:     openCodeJSON(openCode),
			Compression:  compressionState,
			Binary:       binaryState,
			Fixes:        fixes,
			EmptyStores:  emptyStores,
			SearchIndex:  st.searchIndex,
		}
		if out.Degradations == nil {
			out.Degradations = []string{}
		}
		for _, c := range report.Channels {
			fila := doctorChannelJSON{
				Arm: string(c.Arm), Agent: c.Agent, Scope: string(c.Scope),
				Kind: string(c.Kind), State: string(c.State), Detail: c.Detail,
			}
			switch c.State {
			case domain.StateOutdated, domain.StateDuplicated, domain.StateMissing:
				if c.Arm == domain.ArmGomemory && !c.NoRemedy {
					r := domain.CorreccionPara(c.Agent, c.Scope)
					fila.Efecto = domain.EfectoDelCanal(c.Kind)
					fila.Remedio = r.Comando
					fila.RemedioAdvierte = r.Advertencia
				}
			}
			out.Channels = append(out.Channels, fila)
		}
		data, _ := json.MarshalIndent(out, "", "  ")
		fmt.Println(string(data))
	} else {
		// Todo el informe se presenta de una vez para que cada sección
		// pueda ir en su panel.
		console.BeginPage()
		printDoctorHuman(report, deps)
		printDoctorOpenCode(openCode)
		printDoctorCompression(compressionState)
		printDoctorBinary(binaryState)
		printDoctorEmptyStores(emptyStores)
		printDoctorSearchIndex(st.searchIndex)
		if shieldReport != nil {
			humanln("\nShield")
			for _, f := range shieldReport.Findings {
				humanf("  %s %s:%d %s — %s\n", f.Severity, f.File, f.Line, f.Category, f.Detail)
			}
			for _, p := range shieldReport.Skipped {
				humanf("  skipped: %s\n", p)
			}
		}
		if deps.SettingsRepo != nil {
			printDoctorCodeGraphMCP(deps.SettingsRepo.Read(root), root)
		}
		printDoctorHookGuard(doctorHookGuardState(deps, root))
		console.EndPage()
	}

	if shieldReport != nil {
		if code := shieldExitCode(*shieldReport); code > 0 {
			os.Exit(code)
		}
	}
	if *strict && problems > 0 {
		os.Exit(1)
	}
}

func shieldExitCode(r domain.ShieldReport) int {
	code := 0
	for _, f := range r.Findings {
		if f.Severity == "critical" {
			return 2
		}
		if f.Severity == "high" {
			code = 1
		}
	}
	return code
}

func printDoctorHuman(report domain.CoverageReport, deps *Deps) {
	if env := console.DetectEnv(); humanTerminal(env) {
		humanf("%s", doctorAgentGroups(report))
	} else {
		humanf("mem doctor — %d canal(es), %d problema(s)\n\n", len(report.Channels), report.Problems())
		for _, c := range report.Channels {
			humanf("  %s %-10s %-10s %-8s %-14s %s\n", doctorSymbol(c.State), c.Arm, c.Agent, c.Scope, c.Kind, c.Detail)
		}
	}
	if len(report.Degradations) > 0 {
		humanln("\nDegradaciones declaradas (no requieren acción):")
		for _, d := range report.Degradations {
			humanln("  - " + d)
		}
	}
	printDoctorRemedies(report)
	printDoctorLiveness(deps)
	printDoctorCompaction(report)
}

// doctorAgentGroups agrupa los canales por agente como secciones "agente
// (n canales · m problemas):" que la consola presenta en paneles; los
// canales del brazo extensor llevan su proveedor como prefijo.
func doctorAgentGroups(report domain.CoverageReport) string {
	var order []string
	byAgent := map[string][]domain.ActivationChannel{}
	for _, c := range report.Channels {
		if _, ok := byAgent[c.Agent]; !ok {
			order = append(order, c.Agent)
		}
		byAgent[c.Agent] = append(byAgent[c.Agent], c)
	}
	var b strings.Builder
	if n := report.Problems(); n > 0 {
		fmt.Fprintf(&b, "✗ %d %s en %d canales de %d agentes\n", n, pluralES(n, "problema", "problemas"), len(report.Channels), len(order))
	} else {
		fmt.Fprintf(&b, "✓ Integración sana: %d canales de %d agentes\n", len(report.Channels), len(order))
	}
	for _, agent := range order {
		problems := 0
		var rows strings.Builder
		for _, c := range byAgent[agent] {
			if c.State == domain.StateOutdated || c.State == domain.StateDuplicated || c.State == domain.StateMissing {
				problems++
			}
			detail := c.Detail
			if c.Arm != domain.ArmGomemory {
				detail = "[" + string(c.Arm) + "] " + detail
			}
			fmt.Fprintf(&rows, "  %s %-8s %-14s %s\n", doctorSymbol(c.State), c.Scope, c.Kind, detail)
		}
		meta := fmt.Sprintf("%d canales", len(byAgent[agent]))
		if problems > 0 {
			meta += fmt.Sprintf(" · %d %s", problems, pluralES(problems, "problema", "problemas"))
		}
		fmt.Fprintf(&b, "\n%s (%s):\n%s", agent, meta, rows.String())
	}
	return b.String()
}

func pluralES(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// installedAgentNames devuelve los nombres de agente que tienen al menos un
// canal en un estado distinto de missing/not_applicable — la misma señal que
// ya usa el resto del reporte para distinguir "instalado" de "no detectado".
func installedAgentNames(report domain.CoverageReport) []string {
	seen := map[string]bool{}
	var out []string
	for _, c := range report.Channels {
		if c.State == domain.StateMissing || c.State == domain.StateNotApplicable {
			continue
		}
		if !seen[c.Agent] {
			seen[c.Agent] = true
			out = append(out, c.Agent)
		}
	}
	return out
}

// printDoctorCompaction lista, por cada agente instalado, las capacidades de
// compactación sin pérdida de memoria (feature 030) que la integración
// aprovecha, con "sí" o el motivo declarado de ausencia (INV-C1). Recorre
// domain.KnownAgents en su orden fijo, para una salida estable — nunca el
// orden de un mapa.
func printDoctorCompaction(report domain.CoverageReport) {
	installed := map[string]bool{}
	for _, name := range installedAgentNames(report) {
		installed[name] = true
	}

	var impreso bool
	for _, agent := range domain.KnownAgents {
		if !installed[agent.Name] {
			continue
		}
		if !impreso {
			humanln("\nCompactación sin pérdida de memoria (feature 030), por agente instalado:")
			impreso = true
		}
		humanf("  %s:\n", agent.Name)
		for _, cap := range domain.AllCompactionCapabilities() {
			if agent.Compaction[cap] {
				humanf("    %-24s sí\n", cap)
			} else {
				humanf("    %-24s %s\n", cap, agent.CompactionUnavailable[cap])
			}
		}
	}
}

func doctorSymbol(state domain.ChannelState) string {
	switch state {
	case domain.StateOutdated, domain.StateDuplicated, domain.StateMissing:
		return "✗"
	case domain.StateNotApplicable:
		return "−"
	default:
		return "✓"
	}
}

// printDoctorRemedies explica qué se pierde en cada canal roto y cómo
// restablecerlo.
//
// Antes, el informe nombraba el archivo ausente y nada más: quien lo leía tenía
// que conocer el sistema por dentro para saber si le importaba y para encontrar
// el comando. Las correcciones se agrupan porque varios canales caídos suelen
// restablecerse con el mismo comando (FR-004); repetirlo una vez por canal
// sugeriría que hay que ejecutarlo varias veces.
func printDoctorRemedies(report domain.CoverageReport) {
	type grupo struct {
		correccion domain.Correccion
		canales    []string
		efectos    []string
	}
	var orden []string
	grupos := map[string]*grupo{}
	var sinCorreccion []domain.ActivationChannel

	for _, c := range report.Channels {
		switch c.State {
		case domain.StateOutdated, domain.StateDuplicated, domain.StateMissing:
		default:
			continue
		}
		if c.Arm != domain.ArmGomemory {
			continue // el brazo extensor es de solo lectura: se observa, no se corrige
		}
		if c.NoRemedy {
			sinCorreccion = append(sinCorreccion, c)
			continue
		}
		r := domain.CorreccionPara(c.Agent, c.Scope)
		if _, visto := grupos[r.Comando]; !visto {
			grupos[r.Comando] = &grupo{correccion: r}
			orden = append(orden, r.Comando)
		}
		g := grupos[r.Comando]
		g.canales = append(g.canales, fmt.Sprintf("%s · %s · %s", c.Agent, c.Scope, c.Kind))
		g.efectos = append(g.efectos, domain.EfectoDelCanal(c.Kind))
	}

	if len(sinCorreccion) > 0 {
		// HCD-088: problemas que ningún comando de gomemory resuelve.
		humanln("\nSin corrección automática:")
		for _, c := range sinCorreccion {
			humanf("  %s · %s · %s: %s\n", c.Agent, c.Scope, c.Kind, c.Detail)
		}
	}
	if len(orden) == 0 {
		if report.Problems() == 0 {
			humanln("\n✓ Sin problemas: todos los canales activos funcionan.")
		}
		return
	}

	humanln("\nQué hacer:")
	for _, cmd := range orden {
		g := grupos[cmd]
		humanf("\n  Afecta a %d canal(es): %s\n", len(g.canales), strings.Join(g.canales, ", "))
		for _, e := range dedupeStrings(g.efectos) {
			humanf("    • %s\n", e)
		}
		if g.correccion.Advertencia != "" {
			humanf("    ⚠ %s\n", g.correccion.Advertencia)
		}
		humanf("    → %s\n", g.correccion.Comando)
	}
}

// dedupeStrings conserva el orden y descarta repeticiones: varios canales del
// mismo agente suelen perder lo mismo, y listarlo dos veces no añade nada.
func dedupeStrings(in []string) []string {
	vistos := map[string]bool{}
	var out []string
	for _, s := range in {
		if vistos[s] {
			continue
		}
		vistos[s] = true
		out = append(out, s)
	}
	return out
}

// canalesDeInyeccion son los canales cuya salud no se puede deducir de que el
// artefacto exista: dependen de que el agente los invoque de verdad.
//
// claude deja rastro desde hookPlanEntered (su única puerta de plan_entry) y
// opencode desde el complemento; sin esos rastros, un canal roto era
// indistinguible de uno sano.
var canalesDeInyeccion = []struct{ agent, scope, kind string }{
	{"opencode", "user", "plan_entry"},
	{"claude", "user", "plan_entry"},
}

// printDoctorLiveness reporta los canales que no responden.
//
// Solo se imprime cuando hay algo que decir: un canal sano, o inactivo porque
// nadie trabajó, no merece una línea. El informe gana credibilidad al no
// alarmar sin motivo (FR-011).
func printDoctorLiveness(deps *Deps) {
	if deps == nil || deps.ChannelActivity == nil {
		return
	}
	umbral := domain.DefaultLivenessThreshold
	ahora := time.Now()

	var avisos []string
	for _, c := range canalesDeInyeccion {
		fired, lastErr, ok := deps.ChannelActivity.Last(c.agent, c.scope, c.kind)
		if !ok && lastErr == "" && fired.IsZero() {
			// Sin ningún registro: puede que este agente no se use aquí.
			// Se consulta igual el número de sesiones para no callar un canal
			// que nunca respondió habiendo trabajo. Un conteo desconocido
			// (-1) tampoco alcanza para acusar: no hay evidencia en ninguna
			// dirección.
			if deps.ChannelActivity.SessionsSince(ahora.Add(-umbral)) <= 0 {
				continue
			}
		}
		desde := fired
		if desde.IsZero() {
			desde = ahora.Add(-umbral)
		}
		sesiones := deps.ChannelActivity.SessionsSince(desde)
		veredicto, detalle := domain.EvaluateLiveness(fired, sesiones, umbral, ahora)
		if veredicto != domain.LivenessStale {
			continue
		}
		aviso := fmt.Sprintf("  ⚠ %s · %s · %s: %s", c.agent, c.scope, c.kind, detalle)
		if lastErr != "" {
			aviso += fmt.Sprintf("\n      último fallo registrado: %s", lastErr)
		}
		aviso += fmt.Sprintf("\n      %s", domain.EfectoDelCanal(domain.ChannelKind(c.kind)))
		r := domain.CorreccionPara(c.agent, domain.AgentScope(c.scope))
		aviso += fmt.Sprintf("\n      → %s", r.Comando)
		avisos = append(avisos, aviso)
	}

	if len(avisos) == 0 {
		return
	}
	humanln("\nCanales que no responden:")
	for _, a := range avisos {
		humanln(a)
	}
}
