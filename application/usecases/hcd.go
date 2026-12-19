package usecases

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"mem/application/ports"
	"mem/domain"
)

// HCD conduce la ceremonia de las unidades de trabajo (feature 045 v2) sobre
// el núcleo ligero: un documento, evidencia y aprobaciones. El paso nunca se
// guarda: se deriva de domain.HCDState en cada consulta.
type HCD struct {
	store    ports.HCDStore
	reviews  ports.HCDDefinitionReviewRepository
	ws       ports.HCDWorkspace
	clock    ports.ClockPort
	newID    func() string
	template string
	history  ports.DecisionHistory
	project  string
	norms    hcdNorms
	// protected son las ramas protegidas del proyecto (HCD-089); vacía =
	// domain.DefaultProtectedBranches.
	protected []string
	// gitFlow controla si la ceremonia emite consejos de Git (HCD-107).
	// Vacío = domain.HCDGitFlowOff.
	gitFlow domain.HCDGitFlow
	// impact mide tests afectados, impacto por símbolo y ciclos en solo lectura (HCD-108).
	impact ports.CodeImpactAnalyzer
}

// ConfigureBranches fija las ramas protegidas del proyecto (HCD-089).
func (h *HCD) ConfigureBranches(protected []string) {
	h.protected = protected
}

// ConfigureGitFlow fija la política Git de la ceremonia (HCD-107).
func (h *HCD) ConfigureGitFlow(flow domain.HCDGitFlow) {
	h.gitFlow = domain.ParseHCDGitFlow(string(flow))
}

// ConfigureImpactAnalyzer conecta el analizador de impacto de solo lectura (HCD-108).
func (h *HCD) ConfigureImpactAnalyzer(a ports.CodeImpactAnalyzer) {
	h.impact = a
}

// hcdNorms resuelve la Constitución y el Playbook vigentes del proyecto: el
// documento fijado de la memoria o, si no hay, la plantilla por defecto.
type hcdNorms struct {
	topics                               ports.MemoryTopicQuerier
	project                              string
	constitutionDefault, playbookDefault string
	configured                           bool
}

// ConfigureNorms hace que HCD conozca las normas vigentes: cada aprobación
// guarda su huella y analyze avisa si cambian (FR-029).
func (h *HCD) ConfigureNorms(topics ports.MemoryTopicQuerier, project, constitutionDefault, playbookDefault string) {
	h.norms = hcdNorms{topics: topics, project: project, constitutionDefault: constitutionDefault, playbookDefault: playbookDefault, configured: true}
}

func (n hcdNorms) revisions() (constitution, playbook string, err error) {
	if !n.configured {
		return "", "", nil
	}
	rev := func(topic, fallback string) (string, error) {
		doc, err := ResolvePinnedDoc(n.topics, n.project, topic, fallback)
		if err != nil {
			return "", err
		}
		return domain.ContentRevision([]byte(strings.TrimSpace(doc.Content))), nil
	}
	if constitution, err = rev(domain.TopicConstitution, n.constitutionDefault); err != nil {
		return "", "", err
	}
	playbook, err = rev(domain.TopicHCDPlaybook, n.playbookDefault)
	return constitution, playbook, err
}

func NewHCD(store ports.HCDStore, ws ports.HCDWorkspace, clock ports.ClockPort, newID func() string, template string) *HCD {
	return &HCD{store: store, ws: ws, clock: clock, newID: newID, template: template}
}

// ConfigureDecisions activa el reflejo de decisiones en la memoria del
// proyecto: una ficha por unidad, actualizada en cada paso (HCD-046).
func (h *HCD) ConfigureDecisions(history ports.DecisionHistory, project string) {
	h.history, h.project = history, project
}

type HCDStartInput struct {
	Kind, Lane, Title, Why, Intent, PlanRaw, Client string
}

type HCDTaskView struct {
	domain.Task
	Status domain.TaskStatus
}

// HCDView es el estado derivado de una unidad en un momento dado.
type HCDView struct {
	State              domain.HCDState
	Unit               domain.Unit
	Stage              domain.Stage
	Next               domain.NextStep
	Tasks              []HCDTaskView
	Unverified         []string
	RedMissing         []string
	DefinitionRevision string
	WorkRevision       string
	Approved           bool
	Warnings           []string
	Git                *HCDGitInfo
	Impact             *domain.HCDImpactReport
}

func (h *HCD) Start(ctx context.Context, in HCDStartInput) (HCDView, error) {
	kind, err := domain.ParseKind(in.Kind)
	if err != nil {
		return HCDView{}, err
	}
	lane, err := domain.ParseLane(in.Lane)
	if err != nil {
		return HCDView{}, err
	}
	title, why := domain.ProtectHCDField(in.Title), domain.ProtectHCDField(in.Why)
	if title == "" || why == "" {
		return HCDView{}, fmt.Errorf("%w: la unidad necesita título y motivo del carril", domain.ErrValidation)
	}
	var (
		hasPlan bool
		plan    domain.AtomicPlan
	)
	if strings.TrimSpace(in.PlanRaw) != "" {
		plan, err = domain.ParseAtomicPlan(in.PlanRaw)
		if err != nil {
			return HCDView{}, err
		}
		hasPlan = true
	}
	now := h.clock.Now()
	diskMax := 0
	if h.ws != nil {
		diskMax, _ = h.ws.MaxUnitNumber()
	}
	unit, err := h.store.CreateActive(ctx, func(n int) domain.Unit {
		if diskMax >= n {
			n = diskMax + 1
		}
		id := fmt.Sprintf("HCD-%03d", n)
		slug := domain.Slugify(title)
		return domain.Unit{ID: id, Number: n, Title: title, Slug: slug, Kind: kind, Lane: lane, Why: why, State: domain.UnitActive, DocPath: domain.UnitDocPath(id, slug), CreatedAt: now, UpdatedAt: now}
	}, func(u domain.Unit) error {
		if hasPlan {
			return h.ws.WriteDoc(u.DocPath, []byte(domain.RenderUnitFromPlan(h.template, u, in.Intent, plan)))
		}
		return h.ws.WriteDoc(u.DocPath, []byte(domain.RenderUnitTemplate(h.template, u, in.Intent)))
	})
	if err != nil {
		return HCDView{}, err
	}
	view, err := h.recorded(h.Show(ctx, unit.ID))
	if err != nil {
		return view, err
	}
	return h.startGitAdvice(ctx, view), nil
}

// Show es una consulta: no escribe estado, documento ni evidencia. Sin id usa
// la unidad activa.
//
// Excepción (HCD-058): si el documento se movió o se editó su título a
// mano, Show adopta la ruta y el título del documento y actualiza la ficha;
// sin divergencia ni reapuntes pendientes no escribe nada.
func (h *HCD) Show(ctx context.Context, id string) (HCDView, error) {
	return h.showWith(ctx, id, "")
}

// reshow vuelve a mostrar la unidad tras una mutación que solo escribió en
// hcd/ o en la base de datos: reutiliza la huella ya calculada, porque la
// huella excluye hcd/ y nada más cambió el código (HCD-061). Verify no la usa:
// su comando puede cambiar el código.
func (h *HCD) reshow(ctx context.Context, prev HCDView) (HCDView, error) {
	return h.showWith(ctx, prev.Unit.ID, prev.State.Fingerprint)
}

// showWith es Show con una huella ya conocida; vacía, la calcula.
func (h *HCD) showWith(ctx context.Context, id, fingerprint string) (HCDView, error) {
	unit, err := h.unit(ctx, id)
	if err != nil {
		return HCDView{}, err
	}
	recovered, err := h.recoverRetarget(ctx, unit.ID)
	if err != nil {
		return HCDView{}, err
	}
	unit, data, reconciled, err := h.loadDoc(ctx, unit)
	if err != nil {
		return HCDView{}, err
	}
	view, err := h.show(ctx, unit, data, fingerprint)
	if reconciled || recovered {
		return h.recorded(view, err)
	}
	return view, err
}

func (h *HCD) show(ctx context.Context, unit domain.Unit, data []byte, fingerprint string) (HCDView, error) {
	var err error
	s := domain.HCDState{Unit: unit}
	s.Doc, s.Pending = domain.ParseUnitDoc(data, unit.Kind, unit.Lane)
	for _, p := range domain.CitedPaths(s.Doc) {
		if !h.ws.PathExists(p) {
			s.MissingPaths = append(s.MissingPaths, p)
		}
	}
	if s.Fingerprint = fingerprint; s.Fingerprint == "" {
		if s.Fingerprint, err = h.ws.Fingerprint(ctx); err != nil {
			return HCDView{}, err
		}
	}
	if s.Evidence, err = h.store.Evidence(ctx, unit.ID); err != nil {
		return HCDView{}, err
	}
	if s.Approvals, err = h.store.Approvals(ctx, unit.ID); err != nil {
		return HCDView{}, err
	}
	if h.reviews != nil {
		if s.ReviewEvents, err = h.reviews.DefinitionReviews(ctx, unit.ID); err != nil {
			return HCDView{}, err
		}
	}
	if s.ConstitutionRev, s.PlaybookRev, err = h.norms.revisions(); err != nil {
		return HCDView{}, err
	}
	return h.attachGitInfo(ctx, viewOf(s)), nil
}

func viewOf(s domain.HCDState) HCDView {
	v := HCDView{State: s, Unit: s.Unit, Stage: s.Stage(), Next: s.NextAction(), Unverified: s.Unverified(), RedMissing: s.RedMissing(), DefinitionRevision: s.DefinitionRevision(), WorkRevision: s.WorkRevision(), Approved: s.Approved()}
	status := s.TaskStatuses()
	for _, t := range s.Doc.Tasks {
		v.Tasks = append(v.Tasks, HCDTaskView{Task: t, Status: status[t.ID]})
	}
	if s.Fingerprint == domain.FingerprintNoGit {
		v.Warnings = append(v.Warnings, domain.HCDNoGitInfo)
	}
	return v
}

// Analyze es una consulta de coherencia (FR-017). Enriquecida de forma no
// bloqueante con medición de impacto y detección de ciclos si hay analizador (HCD-108).
func (h *HCD) Analyze(ctx context.Context, id string) (HCDView, []domain.HCDFinding, error) {
	view, err := h.Show(ctx, id)
	if err != nil {
		return HCDView{}, nil, err
	}
	findings := view.State.Analyze()
	if h.impact != nil {
		rep := h.computeImpact(ctx, HCDImpactInput{IncludeCycles: true})
		view.Impact = &rep
		if rep.Cycles != nil && rep.Cycles.Count > 0 {
			findings = append(findings, domain.HCDFinding{
				Severity: domain.SeverityMedium,
				Code:     "IMPORT-CYCLES",
				Ref:      fmt.Sprintf("%d", rep.Cycles.Count),
				Message:  fmt.Sprintf("se detectaron %d ciclo(s) de importación en el proyecto", rep.Cycles.Count),
			})
		}
	}
	return view, findings, nil
}

// HasActive es la consulta ligera del hook pre-edición: solo lee la tabla,
// sin git ni documento, para caber en el plazo del hook (FR-025).
func (h *HCD) HasActive(ctx context.Context) (bool, error) {
	_, ok, err := h.store.Active(ctx)
	return ok, err
}

// ActiveHCDContext alimenta la sección «HCD activo» del contexto de arranque.
func (h *HCD) ActiveHCDContext(ctx context.Context) (domain.HCDActiveContext, bool, error) {
	view, err := h.Show(ctx, "")
	if errors.Is(err, domain.ErrNotFound) {
		return domain.HCDActiveContext{}, false, nil
	}
	if err != nil {
		return domain.HCDActiveContext{}, false, err
	}
	return domain.HCDActiveContext{Unit: view.Unit, Stage: view.Stage, NextAction: view.Next, Unverified: view.Unverified}, true, nil
}

// HistoryEntry es una ficha del historial lista para guardar.
type HistoryEntry struct {
	Memory domain.Memory
	Files  []string
}

func (h *HCD) historyEntry(u domain.Unit, doc domain.UnitDoc, approvals []domain.Approval) HistoryEntry {
	d := domain.RenderHCDDigest(u, doc, approvals)
	return HistoryEntry{
		Memory: domain.Memory{Project: h.project, Type: domain.Decision, Title: d.Title, Content: d.Content, Filepath: u.DocPath, TopicKey: domain.HCDDigestTopic(u.ID)},
		Files:  d.Files,
	}
}

// HistoryEntries devuelve la ficha de cada unidad del proyecto (HCD-046).
// No calcula la huella git: la ficha solo depende del documento y de las
// aprobaciones. Una unidad cuyo documento ya no existe conserva su ficha con
// lo que guarda el motor.
func (h *HCD) HistoryEntries(ctx context.Context) ([]HistoryEntry, error) {
	units, err := h.store.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]HistoryEntry, 0, len(units))
	known := map[string]bool{}
	for _, u := range units {
		if err := domain.ValidateMemoryMetadata(u.DocPath, u.Slug); err != nil {
			return nil, err
		}
		known[u.ID] = true
		var doc domain.UnitDoc
		if data, err := h.ws.ReadDoc(u.DocPath); err == nil {
			doc, _ = domain.ParseUnitDoc(data, u.Kind, u.Lane)
		}
		approvals, err := h.store.Approvals(ctx, u.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, h.historyEntry(u, doc, approvals))
	}
	// Documentos sin fila en el motor (Q7): la unidad sale del documento y la
	// ficha no lleva aprobaciones, porque el motor no las tiene.
	paths, err := h.ws.UnitDocs()
	if err != nil {
		return nil, err
	}
	for _, p := range paths {
		if err := domain.ValidateMemoryMetadata(p, ""); err != nil {
			return nil, err
		}
		data, err := h.ws.ReadDoc(p)
		if err != nil {
			return nil, err
		}
		doc, _ := domain.ParseUnitDoc(data, "", "")
		if u, ok := domain.UnitFromDoc(p, doc); ok && !known[u.ID] {
			known[u.ID] = true
			out = append(out, h.historyEntry(u, doc, nil))
		}
	}
	return out, nil
}
