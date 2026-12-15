package usecases

import (
	"context"
	"errors"
	"fmt"
	"mem/application/ports"
	"mem/domain"
	"os"
	"strings"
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

func (h *HCD) effectiveGitFlow() domain.HCDGitFlow {
	return domain.ParseHCDGitFlow(string(h.gitFlow))
}

// HCDGitInfo expone el estado Git del espacio de trabajo como dato pasivo en
// data.git sin emitir instrucciones imperativas (HCD-107).
type HCDGitInfo struct {
	Flow            domain.HCDGitFlow `json:"flow"`
	Repo            bool              `json:"repo"`
	Branch          string            `json:"branch,omitempty"`
	Protected       bool              `json:"protected"`
	Dirty           bool              `json:"dirty"`
	SuggestedBranch string            `json:"suggested_branch,omitempty"`
}

func (h *HCD) attachGitInfo(ctx context.Context, view HCDView) HCDView {
	info := &HCDGitInfo{Flow: h.effectiveGitFlow()}
	if h.ws != nil {
		if g, err := h.ws.GitState(ctx); err == nil {
			info.Repo = g.Repo
			if domain.IsSafeBranchName(g.Branch) {
				info.Branch = g.Branch
			}
			info.Protected = g.Repo && domain.IsProtectedBranch(g.Branch, h.protected)
			info.Dirty = g.Dirty
			if g.Repo && view.Unit.ID != "" {
				info.SuggestedBranch = domain.SuggestedBranch(view.Unit)
			}
		}
	}
	view.Git = info
	return view
}

// startGitAdvice añade una sola vez al iniciar la unidad el aviso de rama
// protegida (o git init sin repo) únicamente en modo opt-in per-unit (HCD-107).
func (h *HCD) startGitAdvice(ctx context.Context, view HCDView) HCDView {
	if h.effectiveGitFlow() != domain.HCDGitFlowPerUnit || view.Unit.State != domain.UnitActive || h.ws == nil {
		return view
	}
	g, err := h.ws.GitState(ctx)
	if err != nil {
		return view
	}
	if !g.Repo {
		for i, w := range view.Warnings {
			if w == domain.HCDNoGitInfo {
				view.Warnings[i] = domain.HCDNoGitWarning
				return view
			}
		}
		view.Warnings = append(view.Warnings, domain.HCDNoGitWarning)
		return view
	}
	if w := domain.BranchWarning(view.Unit, g, h.protected); w != "" {
		view.Warnings = append(view.Warnings, w)
	}
	return view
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

type HCDClarifyInput struct {
	ID       string
	Ask      string
	Question string
	Answer   string
}

// Clarify abre una pregunta (Ask) o resuelve una abierta (Question + Answer)
// en el documento. La respuesta se refleja como decisión (FR-010).
func (h *HCD) Clarify(ctx context.Context, in HCDClarifyInput) (HCDView, string, error) {
	view, err := h.mutable(ctx, in.ID)
	if err != nil {
		return HCDView{}, "", err
	}
	data, err := h.ws.ReadDoc(view.Unit.DocPath)
	if err != nil {
		return view, "", err
	}
	ask, answer := domain.ProtectHCDField(in.Ask), domain.ProtectHCDField(in.Answer)
	var qid string
	switch {
	case ask != "" && in.Question == "" && answer == "":
		data, qid = domain.AddClarification(data, view.State.Doc, ask)
	case ask == "" && in.Question != "" && answer != "":
		if err = domain.ValidClarificationAnswer(answer); err != nil {
			return view, "", err
		}
		qid = in.Question
		if data, err = domain.AnswerClarification(data, qid, answer); err != nil {
			return view, "", err
		}
	default:
		return view, "", fmt.Errorf("%w: usa --ask \"pregunta\", o --id Qn con --answer \"respuesta\"", domain.ErrValidation)
	}
	if err = h.ws.WriteDoc(view.Unit.DocPath, data); err != nil {
		return view, "", err
	}
	next, err := h.reshow(ctx, view)
	if answer != "" {
		next, err = h.recorded(next, err)
	}
	return next, qid, err
}

type HCDApproveInput struct {
	ID, Quote, Client string
}

// Approve registra la aprobación de la revisión exacta de la definición
// (FR-011). Solo existe en el carril completo; la Vía rápida aprueba al cierre.
func (h *HCD) Approve(ctx context.Context, in HCDApproveInput) (HCDView, error) {
	view, err := h.mutable(ctx, in.ID)
	if err != nil {
		return HCDView{}, err
	}
	if view.Unit.Lane != domain.LaneFull {
		return view, fmt.Errorf("%w: la Vía rápida no aprueba la definición; se aprueba al cerrar", domain.ErrNotAllowed)
	}
	// También se reaprueba si las normas cambiaron desde la última aprobación,
	// pero nunca con faltantes ni aclaraciones abiertas: se aprobaría una
	// definición incompleta (ACR C-001).
	switch {
	case view.Stage == domain.StageDefine || view.Stage == domain.StageClarify:
		return view, fmt.Errorf("%w: la unidad está en %s: %s", domain.ErrNotAllowed, view.Stage, view.Next.Why)
	case view.Stage != domain.StageApprove && !view.State.NormsChanged():
		return view, fmt.Errorf("%w: la unidad está en %s: %s", domain.ErrNotAllowed, view.Stage, view.Next.Why)
	}
	if !domain.ValidQuote(in.Quote, view.DefinitionRevision) {
		return view, domain.ErrInvalidQuote
	}
	if err = h.approve(ctx, view, domain.ApprovalApprove, view.DefinitionRevision, in.Quote, in.Client); err != nil {
		return view, err
	}
	return h.recorded(h.reshow(ctx, view))
}

type HCDVerifyInput struct {
	ID         string
	Tasks      []string
	Stale      bool
	Command    string
	Manual     string
	ExpectFail bool
}

// verifiable son los pasos en los que ya hay tareas autorizadas que comprobar.
var verifiable = map[domain.Stage]bool{domain.StageImplement: true, domain.StageVerify: true, domain.StageClose: true}

// Verify ejecuta la comprobación y registra la evidencia con la revisión de
// trabajo y la huella del código evaluado (FR-013). Reescribe el bloque
// Evidencia y marca las tareas que pasaron.
func (h *HCD) Verify(ctx context.Context, in HCDVerifyInput) (HCDView, domain.Evidence, error) {
	view, err := h.mutable(ctx, in.ID)
	if err != nil {
		return HCDView{}, domain.Evidence{}, err
	}
	if !verifiable[view.Stage] {
		return view, domain.Evidence{}, fmt.Errorf("%w: la unidad está en %s: %s", domain.ErrNotAllowed, view.Stage, view.Next.Why)
	}
	known := map[string]bool{}
	for _, t := range view.Tasks {
		known[t.ID] = true
	}
	if in.Stale {
		if len(in.Tasks) > 0 {
			return view, domain.Evidence{}, fmt.Errorf("%w: usa --task o --stale, no ambos", domain.ErrValidation)
		}
		if in.ExpectFail {
			return view, domain.Evidence{}, fmt.Errorf("%w: --stale solo aplica a revalidación en verde, no a --expect-fail", domain.ErrValidation)
		}
		in.Tasks = view.State.Stale()
		if len(in.Tasks) == 0 {
			return view, domain.Evidence{}, fmt.Errorf("%w: no hay tareas caducadas que revalidar", domain.ErrValidation)
		}
		if strings.TrimSpace(in.Command) == "" && strings.TrimSpace(in.Manual) == "" {
			return h.verifyStaleEach(ctx, in, view)
		}
	}
	if len(in.Tasks) == 0 {
		return view, domain.Evidence{}, fmt.Errorf("%w: indica la tarea con --task o usa --stale", domain.ErrValidation)
	}
	for _, id := range in.Tasks {
		if !known[id] {
			return view, domain.Evidence{}, fmt.Errorf("%w: la tarea %s no existe", domain.ErrValidation, id)
		}
	}
	command, manual := strings.TrimSpace(in.Command), domain.ProtectHCDField(in.Manual)
	if (command == "") == (manual == "") {
		return view, domain.Evidence{}, fmt.Errorf("%w: usa un comando o --manual, no ambos", domain.ErrValidation)
	}
	if in.ExpectFail && command == "" {
		return view, domain.Evidence{}, fmt.Errorf("%w: el rojo solo se observa ejecutando un comando", domain.ErrValidation)
	}
	ev := domain.Evidence{ID: h.newID(), UnitID: view.Unit.ID, Tasks: in.Tasks, ExpectFail: in.ExpectFail, Revision: view.WorkRevision, Fingerprint: view.State.Fingerprint, CreatedAt: h.clock.Now()}
	if command != "" {
		ev.Kind, ev.Command = domain.EvidenceCommand, domain.ProtectText(command)
		exit, excerpt, err := h.ws.Run(ctx, command)
		if err != nil {
			return view, domain.Evidence{}, err
		}
		ev.ExitCode, ev.Excerpt = exit, domain.ProtectText(excerpt)
	} else {
		ev.Kind, ev.Excerpt = domain.EvidenceManual, manual
	}
	if err = h.store.AddEvidence(ctx, ev); err != nil {
		return view, domain.Evidence{}, err
	}
	data, err := h.ws.ReadDoc(view.Unit.DocPath)
	if err != nil {
		return view, ev, err
	}
	if ev.Passed() {
		data = domain.MarkTasksDone(data, ev.Tasks)
	}
	all := append(append([]domain.Evidence{}, view.State.Evidence...), ev)
	data = domain.ReplaceSection(data, domain.SectionEvidence, renderEvidence(all, view.WorkRevision, view.State.Fingerprint), domain.SectionNext)
	if err = h.ws.WriteDoc(view.Unit.DocPath, data); err != nil {
		return view, ev, err
	}
	next, err := h.Show(ctx, view.Unit.ID)
	return next, ev, err
}

// verifyStaleEach reejecuta, para cada tarea caducada, el último comando con
// el que pasó (HCD-064). Las tareas que comparten comando se agrupan en una
// sola evidencia. Las que solo pasaron con evidencia manual quedan caducadas:
// hay que volver a observarlas con --manual. Devuelve la última evidencia.
func (h *HCD) verifyStaleEach(ctx context.Context, in HCDVerifyInput, view HCDView) (HCDView, domain.Evidence, error) {
	lastGreen := map[string]domain.Evidence{}
	for _, e := range view.State.Evidence {
		if e.ExpectFail || !e.Passed() {
			continue
		}
		for _, id := range e.Tasks {
			if prev, ok := lastGreen[id]; !ok || !e.CreatedAt.Before(prev.CreatedAt) {
				lastGreen[id] = e
			}
		}
	}
	var order []string
	groups := map[string][]string{}
	var manual []string
	for _, id := range in.Tasks {
		e, ok := lastGreen[id]
		if !ok || e.Kind != domain.EvidenceCommand || strings.TrimSpace(e.Command) == "" {
			manual = append(manual, id)
			continue
		}
		if _, seen := groups[e.Command]; !seen {
			order = append(order, e.Command)
		}
		groups[e.Command] = append(groups[e.Command], id)
	}
	// HCD-070: fail-closed antes de ejecutar nada. Revalidar solo el grupo con
	// comando y devolver éxito dejaría las tareas manuales caducadas sin aviso.
	if len(manual) > 0 {
		return view, domain.Evidence{}, fmt.Errorf("%w: las tareas caducadas %s solo pasaron con evidencia manual: vuelve a observarlas con --task N --manual", domain.ErrValidation, strings.Join(manual, ", "))
	}
	if len(order) == 0 {
		return view, domain.Evidence{}, fmt.Errorf("%w: no hay tareas caducadas reejecutables", domain.ErrValidation)
	}
	var last domain.Evidence
	for _, command := range order {
		next, ev, err := h.Verify(ctx, HCDVerifyInput{ID: in.ID, Tasks: groups[command], Command: command})
		if err != nil {
			return next, ev, err
		}
		view, last = next, ev
	}
	return view, last, nil
}

type HCDCloseInput struct {
	ID, Quote, Client string
}

// Close aplica el gate de cierre: paso close, ningún hallazgo critical y la
// cita del Implementador sobre la revisión de trabajo actual (FR-018).
func (h *HCD) Close(ctx context.Context, in HCDCloseInput) (HCDView, error) {
	view, err := h.mutable(ctx, in.ID)
	if err != nil {
		return HCDView{}, err
	}
	if view.Stage != domain.StageClose {
		return view, fmt.Errorf("%w: la unidad está en %s: %s", domain.ErrNotAllowed, view.Stage, view.Next.Why)
	}
	if findings := view.State.Analyze(); domain.HasCritical(findings) {
		return view, fmt.Errorf("%w: analyze tiene hallazgos critical: %s", domain.ErrNotAllowed, criticalSummary(findings))
	}
	if !domain.ValidQuote(in.Quote, view.WorkRevision) {
		return view, domain.ErrInvalidQuote
	}
	if err = h.approve(ctx, view, domain.ApprovalClose, view.WorkRevision, in.Quote, in.Client); err != nil {
		return view, err
	}
	view.Unit.State = domain.UnitClosed
	view, err = h.finish(ctx, view, "Cerrada con aprobación sobre la revisión "+view.WorkRevision+".")
	if err != nil {
		return view, err
	}
	return h.closeAdvice(ctx, view), nil
}

// closeAdvice añade al cierre la nota o sugerencia según la política Git del
// proyecto (HCD-107): off no emite avisos; batch delega el lote a
// gitlab-release sin comandos git; per-unit sugiere commit selectivo y push.
func (h *HCD) closeAdvice(ctx context.Context, view HCDView) HCDView {
	if h.ws == nil || view.Unit.State != domain.UnitClosed {
		return view
	}
	switch h.effectiveGitFlow() {
	case domain.HCDGitFlowOff:
		return view
	case domain.HCDGitFlowBatch:
		view.Warnings = append(view.Warnings, domain.HCDCloseBatchNotice)
		return view
	case domain.HCDGitFlowPerUnit:
		g, err := h.ws.GitState(ctx)
		if err != nil {
			return view
		}
		if a := domain.CloseCommitAdvice(view.Unit, g, h.protected); a != "" {
			view.Warnings = append(view.Warnings, a)
		}
		return view
	default:
		return view
	}
}

func (h *HCD) Cancel(ctx context.Context, in HCDCloseInput) (HCDView, error) {
	view, err := h.mutable(ctx, in.ID)
	if err != nil {
		return HCDView{}, err
	}
	if domain.ProtectHCDField(in.Quote) == "" {
		return view, domain.ErrInvalidQuote
	}
	if err = h.approve(ctx, view, domain.ApprovalCancel, view.WorkRevision, in.Quote, in.Client); err != nil {
		return view, err
	}
	view.Unit.State = domain.UnitCancelled
	return h.finish(ctx, view, "Cancelada: "+domain.ProtectHCDField(in.Quote))
}

// Promote pasa una unidad de la Vía rápida a la ceremonia completa sin
// reiniciar (FR-020): añade Historias y Slices y conserva la evidencia.
func (h *HCD) Promote(ctx context.Context, id string) (HCDView, error) {
	view, err := h.mutable(ctx, id)
	if err != nil {
		return HCDView{}, err
	}
	if view.Unit.Lane == domain.LaneFull {
		return view, fmt.Errorf("%w: la unidad ya está en el carril completo", domain.ErrNotAllowed)
	}
	data, err := h.ws.ReadDoc(view.Unit.DocPath)
	if err != nil {
		return view, err
	}
	if _, ok := view.State.Doc.Sections[domain.SectionStories]; !ok {
		data = domain.ReplaceSection(data, domain.SectionStories, domain.FullSectionsTemplate, domain.SectionClarifications)
	}
	if _, ok := view.State.Doc.Sections[domain.SectionSlices]; !ok {
		data = domain.ReplaceSection(data, domain.SectionSlices, "<!-- ### VS-01. comportamiento entregable\nTareas: 1\nCriterios: C-01 -->", domain.SectionChecklist)
	}
	if err = h.ws.WriteDoc(view.Unit.DocPath, data); err != nil {
		return view, err
	}
	view.Unit.Lane, view.Unit.UpdatedAt = domain.LaneFull, h.clock.Now()
	if err = h.store.Save(ctx, view.Unit); err != nil {
		return view, err
	}
	return h.recorded(h.reshow(ctx, view))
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

type HCDRenameInput struct {
	ID, Title string
}

// Rename cambia el título de una unidad en cualquier estado (HCD-058): título,
// slug, ruta y nombre del documento y su línea `# título`. No cambia el foco,
// el estado, la evidencia ni las aprobaciones (el título no forma parte de
// las revisiones). La ficha del historial y las memorias que citaban la ruta
// vieja quedan apuntando a la nueva.
func (h *HCD) Rename(ctx context.Context, in HCDRenameInput) (HCDView, error) {
	single := strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ").Replace(in.Title)
	title := strings.Join(strings.Fields(domain.ProtectHCDField(single)), " ")
	if title == "" {
		return HCDView{}, fmt.Errorf("%w: el nuevo título no puede estar vacío", domain.ErrValidation)
	}
	view, err := h.Show(ctx, in.ID)
	if err != nil {
		return HCDView{}, err
	}
	unit, oldPath := view.Unit, view.Unit.DocPath
	slug := domain.Slugify(title)
	newPath := domain.UnitDocPath(unit.ID, slug)
	if title == unit.Title && newPath == oldPath {
		return view, nil
	}
	original, err := h.ws.ReadDoc(oldPath)
	if err != nil {
		return view, err
	}
	if newPath != oldPath {
		if err = h.ws.MoveDoc(oldPath, newPath); err != nil {
			return view, err
		}
	}
	undo := func() {
		if newPath != oldPath {
			_ = h.ws.MoveDoc(newPath, oldPath)
		}
		_ = h.ws.WriteDoc(oldPath, original)
	}
	if err = h.ws.WriteDoc(newPath, domain.ReplaceUnitTitle(original, title)); err != nil {
		undo()
		return view, err
	}
	unit.Title, unit.Slug, unit.DocPath, unit.UpdatedAt = title, slug, newPath, h.clock.Now()
	_, queueRetarget := h.history.(ports.PathRetargeter)
	if err = h.store.SaveMetadata(ctx, unit, oldPath, queueRetarget); err != nil {
		undo()
		return view, err
	}
	if _, err = h.recoverRetarget(ctx, unit.ID); err != nil {
		return view, fmt.Errorf("unidad renombrada a %s, pero falló el reapunte de memorias: %w", newPath, err)
	}
	return h.recorded(h.reshow(ctx, view))
}

// loadDoc lee el documento de la unidad y reconcilia lo hecho a mano
// (HCD-058): si no está en DocPath lo busca por su ID, y si la línea
// `# título` cambió adopta el título del documento. Persiste solo si hubo
// divergencia.
func (h *HCD) loadDoc(ctx context.Context, unit domain.Unit) (domain.Unit, []byte, bool, error) {
	if err := domain.ValidateMemoryMetadata(unit.DocPath, unit.Slug); err != nil {
		return domain.Unit{}, nil, false, err
	}
	oldPath, changed := unit.DocPath, false
	data, err := h.ws.ReadDoc(unit.DocPath)
	if errors.Is(err, os.ErrNotExist) {
		found, ferr := h.findDoc(unit.ID)
		if ferr != nil {
			return unit, nil, false, ferr
		}
		if found == "" {
			return unit, nil, false, err
		}
		if data, err = h.ws.ReadDoc(found); err != nil {
			return unit, nil, false, err
		}
		unit.DocPath, changed = found, true
		if slug := domain.SlugFromDocPath(unit.ID, found); slug != "" {
			unit.Slug = slug
		}
	}
	if err != nil {
		return unit, nil, false, err
	}
	doc, _ := domain.ParseUnitDoc(data, unit.Kind, unit.Lane)
	if t := domain.ProtectHCDField(doc.Title); t != "" && t != unit.Title {
		unit.Title, changed = t, true
	}
	if !changed {
		return unit, data, false, nil
	}
	unit.UpdatedAt = h.clock.Now()
	_, queueRetarget := h.history.(ports.PathRetargeter)
	if err = h.store.SaveMetadata(ctx, unit, oldPath, queueRetarget); err != nil {
		return unit, nil, false, err
	}
	if _, err = h.recoverRetarget(ctx, unit.ID); err != nil {
		return unit, data, true, fmt.Errorf("documento reconciliado en %s, pero falló el reapunte de memorias: %w", unit.DocPath, err)
	}
	return unit, data, true, nil
}

// findDoc busca hcd/<ID>-*.md. Sin candidatos devuelve ""; con varios no
// adivina y lo informa.
func (h *HCD) findDoc(id string) (string, error) {
	paths, err := h.ws.UnitDocs()
	if err != nil {
		return "", err
	}
	var found []string
	for _, p := range paths {
		if strings.HasPrefix(p, "hcd/"+id+"-") && strings.HasSuffix(p, ".md") {
			if err := domain.ValidateMemoryMetadata(p, ""); err != nil {
				return "", err
			}
			found = append(found, p)
		}
	}
	switch len(found) {
	case 0:
		return "", nil
	case 1:
		return found[0], nil
	}
	return "", fmt.Errorf("%w: la unidad %s tiene varios documentos (%s); deja uno solo", domain.ErrNotAllowed, id, strings.Join(found, ", "))
}

// El pendiente se elimina solo después de completar el reapunte idempotente.
// Un fallo al borrarlo también se propaga: el próximo proceso lo repetirá.
func (h *HCD) recoverRetarget(ctx context.Context, id string) (bool, error) {
	from, to, err := h.store.PendingRetarget(ctx, id)
	if err != nil || from == "" {
		return false, err
	}
	if err := domain.ValidateMemoryMetadata(from, to); err != nil {
		return false, err
	}
	retargeter, ok := h.history.(ports.PathRetargeter)
	if !ok {
		return false, fmt.Errorf("%w: historial no disponible para reapuntar %s", domain.ErrNotAllowed, id)
	}
	if err = retargeter.RetargetPath(h.project, from, to); err != nil {
		return false, err
	}
	return true, h.store.CompleteRetarget(ctx, id, from, to)
}

func (h *HCD) unit(ctx context.Context, id string) (domain.Unit, error) {
	if id != "" {
		return h.store.Get(ctx, id)
	}
	unit, ok, err := h.store.Active(ctx)
	if err != nil {
		return domain.Unit{}, err
	}
	if !ok {
		return domain.Unit{}, fmt.Errorf("%w: no hay unidad HCD activa", domain.ErrNotFound)
	}
	return unit, nil
}

// mutable carga una unidad activa y la deja como la unidad en foco.
func (h *HCD) mutable(ctx context.Context, id string) (HCDView, error) {
	view, err := h.Show(ctx, id)
	if err != nil {
		return HCDView{}, err
	}
	if view.Unit.State != domain.UnitActive {
		return view, fmt.Errorf("%w: la unidad %s está %s", domain.ErrNotAllowed, view.Unit.ID, view.Unit.State)
	}
	if !view.Unit.Active {
		if err = h.store.Activate(ctx, view.Unit.ID); err != nil {
			return view, err
		}
		view.Unit.Active = true
	}
	return view, nil
}

func (h *HCD) approve(ctx context.Context, view HCDView, action, revision, quote, client string) error {
	origin := "conversation"
	if client == "" || client == "terminal" {
		client, origin = "terminal", "terminal"
	}
	approval := domain.Approval{ID: h.newID(), UnitID: view.Unit.ID, Action: action, Revision: revision, Fingerprint: view.State.Fingerprint, Origin: origin, Client: client, Quote: domain.ProtectHCDField(quote), ConstitutionRev: view.State.ConstitutionRev, PlaybookRev: view.State.PlaybookRev, CreatedAt: h.clock.Now()}
	if action != domain.ApprovalApprove {
		return h.store.AddApproval(ctx, approval)
	}
	if h.reviews == nil {
		return fmt.Errorf("%w: definition review repository is unavailable", domain.ErrNotAllowed)
	}
	if !view.State.HasSocraticExam() {
		return fmt.Errorf("%w: socratic examination required before approval", domain.ErrNotAllowed)
	}
	if satisfied, reason := view.State.SplashSatisfied(); !satisfied {
		return fmt.Errorf("%w: %s", domain.ErrNotAllowed, reason)
	}
	var last domain.HCDReviewOperationID
	for _, e := range view.State.ReviewEvents {
		if string(e.Revision) == revision {
			last = e.OperationID
		}
	}
	if last == "" {
		return fmt.Errorf("%w: socratic examination required before approval", domain.ErrNotAllowed)
	}
	return h.reviews.AddReviewedApproval(ctx, approval, last)
}

func (h *HCD) finish(ctx context.Context, view HCDView, next string) (HCDView, error) {
	view.Unit.Active, view.Unit.UpdatedAt = false, h.clock.Now()
	if err := h.store.Save(ctx, view.Unit); err != nil {
		return view, err
	}
	if data, err := h.ws.ReadDoc(view.Unit.DocPath); err == nil {
		_ = h.ws.WriteDoc(view.Unit.DocPath, domain.ReplaceSection(data, domain.SectionNext, next, ""))
	}
	return h.recorded(h.reshow(ctx, view))
}

// recorded actualiza la ficha de la unidad con la vista recién leída y la
// devuelve tal cual. Un fallo del historial no revierte la operación HCD, que
// ya está confirmada: la ficha se regenera en el siguiente paso o con
// `mem hcd index --apply`.
func (h *HCD) recorded(view HCDView, err error) (HCDView, error) {
	if err != nil || h.history == nil {
		return view, err
	}
	entry := h.historyEntry(view.Unit, view.State.Doc, view.State.Approvals)
	_, _ = h.history.UpsertDigest(&entry.Memory, entry.Files, false)
	return view, nil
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

func criticalSummary(findings []domain.HCDFinding) string {
	var parts []string
	for _, f := range findings {
		if f.Severity == domain.SeverityCritical {
			parts = append(parts, f.Message)
		}
	}
	return strings.Join(parts, "; ")
}

func renderEvidence(all []domain.Evidence, revision, fingerprint string) string {
	var b strings.Builder
	b.WriteString("<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->\n")
	for _, e := range all {
		result := "verde"
		switch {
		case e.ExpectFail && e.RedObserved():
			result = "rojo observado"
		case e.ExpectFail:
			result = "rojo NO observado (el comando pasó)"
		case e.Kind == domain.EvidenceManual:
			result = "manual"
		case e.Kind == domain.EvidenceRedCorrection:
			result = "rectificación de intento rojo " + e.Command
		case !e.Passed():
			result = "falló"
		}
		vigencia := "vigente"
		if !e.Fresh(revision, fingerprint) {
			vigencia = "caducada"
		}
		// Hora del host con su desfase (HCD-021): en UTC sin zona, un registro
		// de las 19:42 en UTC-5 se leía como las 00:42 del día siguiente.
		fmt.Fprintf(&b, "- %s · tarea %s · %s · %s", e.CreatedAt.Local().Format("2006-01-02 15:04 -07:00"), strings.Join(e.Tasks, ","), result, vigencia)
		if e.Kind == domain.EvidenceCommand {
			fmt.Fprintf(&b, " · `%s` (salida %d)", strings.ReplaceAll(e.Command, "`", "'"), e.ExitCode)
		}
		b.WriteString("\n")
		// Sangrado: ninguna línea de salida puede abrir una sección `## `.
		for _, line := range strings.Split(strings.TrimRight(e.Excerpt, "\n"), "\n") {
			if strings.TrimSpace(line) != "" {
				b.WriteString("      " + line + "\n")
			}
		}
	}
	return b.String()
}
