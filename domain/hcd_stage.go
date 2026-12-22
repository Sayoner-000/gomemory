package domain

import (
	"slices"
	"strings"
)

// FingerprintNoGit es la huella de un proyecto fuera de git: no identifica el
// código evaluado.
const FingerprintNoGit = "nogit"

type TaskStatus string

const (
	TaskPending    TaskStatus = "pending"
	TaskUnverified TaskStatus = "unverified"
	TaskStale      TaskStatus = "stale"
	TaskFailed     TaskStatus = "failed"
	TaskVerified   TaskStatus = "verified"
)

// HCDState reúne lo que el caso de uso lee de una unidad; de él se derivan
// el paso, la siguiente acción y el análisis.
type HCDState struct {
	Unit         Unit
	Doc          UnitDoc
	Pending      []PendingCheck
	Evidence     []Evidence
	Approvals    []Approval
	ReviewEvents []HCDDefinitionReviewEvent
	Fingerprint  string
	// ConstitutionRev y PlaybookRev son las huellas de las normas vigentes;
	// vacías si el motor no las conoce.
	ConstitutionRev string
	PlaybookRev     string
	// MissingPaths son las rutas de CitedPaths que no existen en el
	// repositorio; las rellena el caso de uso (HCD-034).
	MissingPaths []string
}

func (s HCDState) DefinitionRevision() string { return DefinitionRevision(s.Doc) }
func (s HCDState) WorkRevision() string       { return WorkRevision(s.Doc) }

// Approved: la aprobación más reciente de la definición cubre su revisión
// actual. Editar la definición después de aprobar la deja sin aprobar.
func (s HCDState) Approved() bool {
	rev := ""
	for _, a := range s.Approvals {
		if a.Action == ApprovalApprove {
			rev = a.Revision
		}
	}
	return rev != "" && rev == s.DefinitionRevision()
}

// HasSocraticExam informa si la definición actual tiene un examen socrático completado y vigente.
func (s HCDState) HasSocraticExam() bool {
	rev := HCDReviewRevision(s.DefinitionRevision())
	for _, e := range s.ReviewEvents {
		if e.Revision == rev && e.Kind == "socratic" && e.Action == "complete" {
			return true
		}
	}
	return false
}

// SplashSatisfied informa si el requisito de splash está satisfecho para la definición actual (omitido o completado con blockers descartados).
func (s HCDState) SplashSatisfied() (bool, string) {
	rev := HCDReviewRevision(s.DefinitionRevision())
	var splashEvents []HCDDefinitionReviewEvent
	for _, e := range s.ReviewEvents {
		if e.Revision == rev && e.Kind == "splash" {
			splashEvents = append(splashEvents, e)
		}
	}
	if len(splashEvents) == 0 {
		return false, "splash decision required before approval: accept or skip"
	}
	var lastDecision string
	var lastDecisionIdx int
	for i, e := range splashEvents {
		if e.Action == "accept" || e.Action == "skip" {
			lastDecision = e.Action
			lastDecisionIdx = i
		}
	}
	if lastDecision == "" {
		return false, "splash decision required before approval: accept or skip"
	}
	if lastDecision == "skip" {
		return true, ""
	}
	postAccept := splashEvents[lastDecisionIdx+1:]
	if len(postAccept) == 0 {
		return false, "splash review in progress: completed report or explicit skip required"
	}
	lastLifecycleIdx := -1
	for i := len(postAccept) - 1; i >= 0; i-- {
		if postAccept[i].Action != "dismiss" {
			lastLifecycleIdx = i
			break
		}
	}
	if lastLifecycleIdx == -1 {
		return false, "splash review in progress: completed report or explicit skip required"
	}
	lastLifecycle := &postAccept[lastLifecycleIdx]
	switch lastLifecycle.Action {
	case "fail":
		return false, "splash review failed: completed report or explicit skip required"
	case "unavailable":
		return false, "splash review unavailable: completed report or explicit skip required"
	case "start":
		return false, "splash review in progress: completed report or explicit skip required"
	case "complete":
		dismissed := map[string]bool{}
		for _, e := range postAccept[lastLifecycleIdx+1:] {
			if e.Action == "dismiss" && e.Payload.FindingID != "" {
				dismissed[e.Payload.FindingID] = true
			}
		}
		for _, f := range lastLifecycle.Payload.Findings {
			if f.Severity == "Blocker" && !dismissed[f.ID] {
				return false, "splash Blocker finding not dismissed: " + f.ID
			}
		}
		return true, ""
	default:
		return false, "splash review in progress: completed report or explicit skip required"
	}
}

// DefinitionReviewSummary devuelve un resumen estructurado del estado de revisión de la definición actual.
func (s HCDState) DefinitionReviewSummary() map[string]any {
	rev := HCDReviewRevision(s.DefinitionRevision())
	socratic := "missing"
	var hadSocratic bool
	for _, e := range s.ReviewEvents {
		if e.Kind == "socratic" {
			if e.Revision == rev {
				if e.Action == "complete" {
					socratic = "complete"
					break
				}
				socratic = "incomplete"
			} else if e.Action == "complete" {
				hadSocratic = true
			}
		}
	}
	if socratic == "missing" && hadSocratic {
		socratic = "expired"
	}

	splash := "missing"
	var hadSplash bool
	var currentSplash []HCDDefinitionReviewEvent
	for _, e := range s.ReviewEvents {
		if e.Kind == "splash" {
			if e.Revision == rev {
				currentSplash = append(currentSplash, e)
			} else {
				hadSplash = true
			}
		}
	}
	if len(currentSplash) == 0 && hadSplash {
		splash = "expired"
	} else if len(currentSplash) > 0 {
		var lastDecision string
		var lastDecisionIdx int
		for i, e := range currentSplash {
			if e.Action == "accept" || e.Action == "skip" {
				lastDecision = e.Action
				lastDecisionIdx = i
			}
		}
		if lastDecision == "skip" {
			splash = "skipped"
		} else if lastDecision == "accept" {
			postAccept := currentSplash[lastDecisionIdx+1:]
			if len(postAccept) == 0 {
				splash = "in_progress"
			} else {
				lastLifecycleIdx := -1
				for i := len(postAccept) - 1; i >= 0; i-- {
					if postAccept[i].Action != "dismiss" {
						lastLifecycleIdx = i
						break
					}
				}
				if lastLifecycleIdx == -1 {
					splash = "in_progress"
				} else {
					lastLifecycle := &postAccept[lastLifecycleIdx]
					switch lastLifecycle.Action {
					case "fail":
						splash = "failed"
					case "unavailable":
						splash = "unavailable"
					case "start":
						splash = "in_progress"
					case "complete":
						dismissed := map[string]bool{}
						for _, e := range postAccept[lastLifecycleIdx+1:] {
							if e.Action == "dismiss" && e.Payload.FindingID != "" {
								dismissed[e.Payload.FindingID] = true
							}
						}
						var hasBlocker bool
						for _, f := range lastLifecycle.Payload.Findings {
							if f.Severity == "Blocker" && !dismissed[f.ID] {
								hasBlocker = true
								break
							}
						}
						if hasBlocker {
							splash = "pending_blockers"
						} else {
							splash = "completed"
						}
					default:
						splash = "in_progress"
					}
				}
			}
		}
	}

	rounds, openIDs, _ := splashRoundHistory(s.ReviewEvents, "")
	out := map[string]any{
		"revision":            string(rev),
		"socratic":            socratic,
		"splash":              splash,
		"splash_rounds":       rounds,
		"splash_recheck_only": rounds > 0,
	}
	if len(openIDs) > 0 {
		out["splash_open_findings"] = openIDs
	}
	return out
}

// NormsChanged: la definición aprobada (carril completo) se aprobó con otra
// Constitución u otro Playbook que los vigentes. La persona debe revisarla
// con las reglas nuevas y volver a aprobarla.
func (s HCDState) NormsChanged() bool {
	if s.Unit.Lane != LaneFull || !s.Approved() || (s.ConstitutionRev == "" && s.PlaybookRev == "") {
		return false
	}
	var last Approval
	for _, a := range s.Approvals {
		if a.Action == ApprovalApprove {
			last = a
		}
	}
	return last.ConstitutionRev != s.ConstitutionRev || last.PlaybookRev != s.PlaybookRev
}

// TaskStatuses aplica el gate de evidencia: una tarea solo está verificada si
// su evidencia más reciente vigente (misma revisión de trabajo y huella)
// pasó. Si tuvo una evidencia aprobada previa que caducó al cambiar el código
// o la revisión, se clasifica como TaskStale para distinguirla de TaskUnverified
// (casilla marcada sin evidencia) y permitir revalidación conjunta (--stale).
func (s HCDState) TaskStatuses() map[string]TaskStatus {
	rev := s.WorkRevision()
	latest := map[string]Evidence{}
	hadPassed := map[string]bool{}
	for _, e := range s.Evidence {
		if e.ExpectFail || e.Kind == EvidenceRedCorrection {
			continue
		}
		if e.Passed() {
			for _, id := range e.Tasks {
				hadPassed[id] = true
			}
		}
		if !e.Fresh(rev, s.Fingerprint) {
			continue
		}
		for _, id := range e.Tasks {
			if prev, ok := latest[id]; !ok || !e.CreatedAt.Before(prev.CreatedAt) {
				latest[id] = e
			}
		}
	}
	out := make(map[string]TaskStatus, len(s.Doc.Tasks))
	for _, t := range s.Doc.Tasks {
		e, ok := latest[t.ID]
		switch {
		case ok && e.Passed():
			out[t.ID] = TaskVerified
		case ok:
			out[t.ID] = TaskFailed
		case hadPassed[t.ID]:
			out[t.ID] = TaskStale
		case t.Done:
			out[t.ID] = TaskUnverified
		default:
			out[t.ID] = TaskPending
		}
	}
	return out
}

// Stale lista las tareas cuya evidencia previa pasó pero caducó por cambios
// posteriores de código o revisión de trabajo.
func (s HCDState) Stale() []string {
	status := s.TaskStatuses()
	var ids []string
	for _, t := range s.Doc.Tasks {
		if status[t.ID] == TaskStale {
			ids = append(ids, t.ID)
		}
	}
	return ids
}

// Unverified lista las tareas que aún no pasan el gate de evidencia.
// Mientras queden tareas pendientes, una tarea caducada cuenta como progreso
// y no figura aquí (HCD-064, Q1 → A): se reverifica una sola vez al final.
func (s HCDState) Unverified() []string {
	status := s.TaskStatuses()
	progress := staleIsProgress(status)
	var ids []string
	for _, t := range s.Doc.Tasks {
		if st := status[t.ID]; st != TaskVerified && !(progress && st == TaskStale) {
			ids = append(ids, t.ID)
		}
	}
	return ids
}

// staleIsProgress: con alguna tarea pendiente, la unidad sigue en
// implementación y cada edición caduca la evidencia anterior sin que eso
// indique un fallo. La frescura se exige cuando ya no quedan pendientes.
func staleIsProgress(status map[string]TaskStatus) bool {
	for _, st := range status {
		if st == TaskPending {
			return true
		}
	}
	return false
}

// RedMissing aplica el gate TDD: en un fix, la tarea 1 exige un rojo
// observado (el comando falló) sobre un código distinto del de su verde más
// reciente; en los demás tipos, solo las tareas que ya registraron un intento
// rojo. Antes de existir el verde, cualquier rojo observado cuenta.
func (s HCDState) RedMissing() []string {
	green := map[string]Evidence{}
	for _, e := range s.Evidence {
		if !e.Passed() {
			continue
		}
		for _, id := range e.Tasks {
			if prev, ok := green[id]; !ok || !e.CreatedAt.Before(prev.CreatedAt) {
				green[id] = e
			}
		}
	}
	attempted, observed := map[string]bool{}, map[string]bool{}
	for _, e := range s.Evidence {
		if !e.ExpectFail {
			continue
		}
		if _, corrected := s.RedAttemptCorrection(e); corrected {
			continue
		}
		for _, id := range e.Tasks {
			attempted[id] = true
			g, hasGreen := green[id]
			// Sin git la huella es constante: el orden rojo → verde es la única prueba.
			distinct := e.Fingerprint != g.Fingerprint || (g.Fingerprint == FingerprintNoGit && e.CreatedAt.Before(g.CreatedAt))
			if e.RedObserved() && (!hasGreen || distinct) {
				observed[id] = true
			}
		}
	}
	var missing []string
	for _, t := range s.Doc.Tasks {
		required := attempted[t.ID] || (s.Unit.Kind == KindFix && t.ID == "1")
		if required && !observed[t.ID] {
			missing = append(missing, t.ID)
		}
	}
	return missing
}

// Stage deriva el paso de la ceremonia. full: define → clarify → approve →
// slice → tasks → implement → verify → close. fast omite approve y slice.
func (s HCDState) Stage() Stage {
	full := s.Unit.Lane == LaneFull
	switch {
	case s.Unit.State != UnitActive:
		return StageClosed
	case len(s.Pending) > 0:
		return StageDefine
	case len(s.Doc.OpenClarifications()) > 0:
		return StageClarify
	case full && !s.Approved() && !s.HasSocraticExam():
		return StageDefine
	case full && !s.Approved():
		return StageApprove
	case full && len(s.Doc.Slices) == 0:
		return StageSlice
	case len(s.Doc.Tasks) == 0:
		return StageTasks
	}
	stage := StageClose
	for _, status := range s.TaskStatuses() {
		switch status {
		case TaskPending:
			return StageImplement
		case TaskUnverified, TaskStale, TaskFailed:
			stage = StageVerify
		}
	}
	if stage == StageClose && len(s.RedMissing()) > 0 {
		return StageVerify
	}
	return stage
}

// FusionSatisfied informa si «## Fusión» satisface la puerta para la
// work_revision y el carril actuales (HCD-131). Si falta o es inválida,
// devuelve el motivo; el código de hallazgo lo da fusionStatus.
func (s HCDState) FusionSatisfied() (bool, string) {
	ok, _, reason := s.fusionStatus()
	return ok, reason
}

func (s HCDState) fusionStatus() (bool, string, string) {
	report := s.Doc.ParseFusion()
	if !report.Present || (report.WorkRevision == "" && isPending(report.Result)) {
		return false, "FUSION-MISSING", "falta la sección «## Fusión» vigente para la revisión " + s.WorkRevision()
	}
	if report.WorkRevision == "" {
		return false, "FUSION-MISSING", "«## Fusión» no declara work_revision; la vigente es " + s.WorkRevision()
	}
	if report.WorkRevision != strings.ToLower(s.WorkRevision()) {
		return false, "FUSION-MISSING", "«## Fusión» cita la revisión " + report.WorkRevision + " en vez de la vigente " + s.WorkRevision()
	}
	if isPending(report.Result) {
		return false, "FUSION-INVALID", "falta «Resultado:» en «## Fusión» para la revisión " + s.WorkRevision()
	}
	if report.Omitted {
		if s.Unit.Lane == LaneFull {
			return false, "FUSION-INVALID", "en carril completo «## Fusión» es obligatoria y no admite omisión"
		}
		if isPending(report.OmitReason) {
			return false, "FUSION-INVALID", "«## Fusión» omitida en vía rápida debe declarar el motivo tras «omitida:»"
		}
	}
	return true, "", ""
}

// NextAction nombra la skill del paso y el motivo.
func (s HCDState) NextAction() NextStep {
	switch stage := s.Stage(); stage {
	case StageDefine:
		why := "completa la definición del documento"
		if len(s.Pending) > 0 {
			why = s.Pending[0].Message
		} else if !s.HasSocraticExam() {
			why = "la definición " + s.DefinitionRevision() + " requiere examen socrático antes de aprobar"
		}
		return NextStep{Skill: "hcd-define", Command: "show", Why: why}
	case StageClarify:
		return NextStep{Skill: "hcd-clarify", Command: "clarify", Why: "aclaración abierta: " + strings.Join(s.Doc.OpenClarifications(), ", ")}
	case StageApprove:
		return NextStep{Skill: "hcd-approve", Command: "approve", Why: "la definición " + s.DefinitionRevision() + " espera tu aprobación"}
	case StageSlice:
		return NextStep{Skill: "hcd-slice", Command: "show", Why: "la definición aprobada necesita slices"}
	case StageTasks:
		return NextStep{Skill: "hcd-tasks", Command: "show", Why: "faltan tareas atómicas en el checklist"}
	case StageImplement:
		why := "implementa la tarea " + strings.Join(s.pendingTasks(), ", ")
		if red := s.RedMissing(); len(red) > 0 {
			why = "antes del cambio, observa el rojo de la tarea " + strings.Join(red, ", ") + " con --expect-fail; después " + why
		}
		return NextStep{Skill: "hcd-implement", Command: "verify", Why: why}
	case StageVerify:
		if unverified := s.Unverified(); len(unverified) > 0 {
			if stale := s.Stale(); len(stale) > 0 && len(stale) == len(unverified) {
				if len(s.RedMissing()) == 0 {
					if ok, reason := s.FusionSatisfied(); !ok {
						return NextStep{Skill: "hcd-fusion", Command: "show", Why: reason + "; ejecuta /hcd-fusion antes de revalidar con --stale"}
					}
				}
				return NextStep{Skill: "hcd-verify", Command: "verify", Why: "evidencia caducada de la tarea " + strings.Join(stale, ", ") + ": revalida en una sola llamada con --stale"}
			}
			return NextStep{Skill: "hcd-verify", Command: "verify", Why: "falta evidencia vigente de la tarea " + strings.Join(unverified, ", ")}
		}
		return NextStep{Skill: "hcd-verify", Command: "verify", Why: "falta el rojo observado de la tarea " + strings.Join(s.RedMissing(), ", ") + ": ejecútala con --expect-fail sobre el código sin el cambio"}
	case StageClose:
		if s.NormsChanged() {
			return NextStep{Skill: "hcd-approve", Command: "approve", Why: "la Constitución o el Playbook cambiaron desde que se aprobó la definición: revísala con las reglas nuevas y vuelve a aprobarla"}
		}
		if ok, reason := s.FusionSatisfied(); !ok {
			return NextStep{Skill: "hcd-fusion", Command: "show", Why: reason + "; ejecuta /hcd-fusion antes de cerrar"}
		}
		return NextStep{Skill: "hcd-close", Command: "close", Why: "todo verificado; ejecuta analyze y pide la aprobación del cierre"}
	default:
		return NextStep{Skill: "hcd", Command: "start", Why: "la unidad está terminada; inicia o retoma otra"}
	}
}

func (s HCDState) pendingTasks() []string {
	status := s.TaskStatuses()
	var ids []string
	for _, t := range s.Doc.Tasks {
		if status[t.ID] == TaskPending {
			ids = append(ids, t.ID)
		}
	}
	return ids
}

// Analyze comprueba la coherencia de la unidad sin escribir nada. close exige
// cero hallazgos critical.
func (s HCDState) Analyze() []HCDFinding {
	var out []HCDFinding
	add := func(sev Severity, code, ref, msg string) {
		out = append(out, HCDFinding{Severity: sev, Code: code, Ref: ref, Message: msg})
	}
	for _, p := range s.Pending {
		add(SeverityCritical, p.Code, p.Field, p.Message)
	}
	for _, id := range s.Doc.OpenClarifications() {
		add(SeverityCritical, "CLARIFICATION-OPEN", id, "aclaración abierta "+id)
	}
	if s.Unit.Lane == LaneFull {
		if !s.Approved() {
			if !s.HasSocraticExam() {
				add(SeverityCritical, "SOCRATIC-MISSING", s.DefinitionRevision(), "la definición actual no tiene examen socrático vigente")
			}
			add(SeverityCritical, "APPROVAL-MISSING", s.DefinitionRevision(), "la definición actual no tiene aprobación vigente")
		}
		s.analyzeTraceability(add)
		if s.NormsChanged() {
			sev := SeverityHigh
			if s.Stage() == StageClose {
				sev = SeverityCritical
			}
			add(sev, "NORMS-CHANGED", s.ConstitutionRev+"/"+s.PlaybookRev, "la Constitución o el Playbook cambiaron desde la aprobación de la definición; revísala y vuelve a aprobarla")
		}
	}
	// La evidencia solo es crítica cuando ya toca cerrar; antes es avance normal.
	sev := SeverityMedium
	if stage := s.Stage(); stage == StageClose || stage == StageVerify {
		sev = SeverityCritical
	}
	status := s.TaskStatuses()
	progress := staleIsProgress(status)
	for _, t := range s.Doc.Tasks {
		switch status[t.ID] {
		case TaskFailed:
			add(sev, "TASK-FAILED", t.ID, "la última comprobación vigente de la tarea "+t.ID+" falló")
		case TaskStale:
			if !progress {
				add(sev, "TASK-UNVERIFIED", t.ID, "la evidencia de la tarea "+t.ID+" caducó")
			}
		case TaskPending, TaskUnverified:
			add(sev, "TASK-UNVERIFIED", t.ID, "la tarea "+t.ID+" no tiene evidencia vigente")
		}
	}
	for _, id := range s.RedMissing() {
		add(sev, "RED-MISSING", id, "la tarea "+id+" no tiene un rojo observado antes del verde")
	}
	if s.Unit.State == UnitActive && s.Stage() == StageClose {
		if ok, code, reason := s.fusionStatus(); !ok {
			add(SeverityCritical, code, s.WorkRevision(), reason)
		}
	}
	if s.Fingerprint == FingerprintNoGit {
		add(SeverityMedium, "NO-GIT", "", "sin git la huella no identifica el código; el rojo se acepta por orden")
	}
	for _, e := range s.Evidence {
		if e.Kind == EvidenceManual && e.Fresh(s.WorkRevision(), s.Fingerprint) {
			add(SeverityMedium, "EVIDENCE-MANUAL", strings.Join(e.Tasks, ","), "evidencia manual: es una observación declarada, no ejecutada")
		}
	}
	s.analyzeLenses(add)
	return out
}

// analyzeLenses aplica las lentes deterministas (HCD-034). Son avisos: nunca
// bloquean el cierre.
func (s HCDState) analyzeLenses(add func(sev Severity, code, ref, msg string)) {
	for _, t := range s.Doc.Tasks {
		if !TaskNamesFile(t) {
			add(SeverityMedium, "TASK-NO-FILE", t.ID, "la tarea "+t.ID+" no nombra el archivo o directorio que toca")
		}
	}
	if IsCheapestFiller(s.Doc.Sections[SectionCheapest]) {
		add(SeverityMedium, "CHEAPEST-FILLER", SectionCheapest, "la «"+SectionCheapest+"» es una negación sin motivo: di qué alternativa se descartó y por qué")
	}
	// Antes de verify, una ruta ausente puede ser un archivo que la unidad aún
	// va a crear (Q1).
	if stage := s.Stage(); stage == StageVerify || stage == StageClose {
		for _, p := range RepoMissingPaths(s.MissingPaths, CitedPaths(s.Doc)) {
			add(SeverityMedium, "PATH-MISSING", p, "la ruta citada "+p+" no existe en el repositorio")
		}
	}
}

func (s HCDState) analyzeTraceability(add func(sev Severity, code, ref, msg string)) {
	tasks, criteria := map[string]bool{}, map[string]bool{}
	for _, t := range s.Doc.Tasks {
		tasks[t.ID] = true
	}
	for _, st := range s.Doc.Stories {
		for _, c := range st.Criteria {
			criteria[c.ID] = true
		}
	}
	coveredTask, coveredCriterion := map[string]bool{}, map[string]bool{}
	for _, sl := range s.Doc.Slices {
		for _, id := range sl.Tasks {
			if !tasks[id] {
				add(SeverityHigh, "SLICE-REF", sl.ID, "el slice "+sl.ID+" cita la tarea inexistente "+id)
			}
			coveredTask[id] = true
		}
		for _, id := range sl.Criteria {
			if !criteria[id] {
				add(SeverityHigh, "SLICE-REF", sl.ID, "el slice "+sl.ID+" cita el criterio inexistente "+id)
			}
			coveredCriterion[id] = true
		}
		if len(sl.Tasks) == 0 {
			add(SeverityHigh, "SLICE-EMPTY", sl.ID, "el slice "+sl.ID+" no tiene tareas")
		}
	}
	for _, st := range s.Doc.Stories {
		for _, c := range st.Criteria {
			if !coveredCriterion[c.ID] {
				add(SeverityHigh, "CRITERION-UNCOVERED", c.ID, "ningún slice cubre el criterio "+c.ID+" de "+st.ID)
			}
		}
	}
	for _, t := range s.Doc.Tasks {
		if len(s.Doc.Slices) > 0 && !coveredTask[t.ID] {
			add(SeverityHigh, "TASK-ORPHAN", t.ID, "la tarea "+t.ID+" no pertenece a ningún slice")
		}
	}
}

// HasCritical informa si algún hallazgo bloquea el cierre.
func HasCritical(findings []HCDFinding) bool {
	return slices.ContainsFunc(findings, func(f HCDFinding) bool { return f.Severity == SeverityCritical })
}

// hcdCodeExtensions son las extensiones que cuentan como código para el aviso
// pre-edición (FR-025); documentación y configuración no lo disparan.
var hcdCodeExtensions = map[string]bool{
	".go": true, ".ts": true, ".tsx": true, ".js": true, ".jsx": true, ".mjs": true, ".cjs": true,
	".py": true, ".rs": true, ".java": true, ".kt": true, ".rb": true, ".php": true, ".cs": true,
	".c": true, ".cc": true, ".cpp": true, ".h": true, ".hpp": true, ".swift": true, ".sh": true,
	".sql": true, ".vue": true, ".svelte": true, ".dart": true, ".scala": true, ".ex": true, ".exs": true,
}

// IsHCDCodePath informa si editar path debería tener una unidad HCD activa.
func IsHCDCodePath(path string) bool {
	p := strings.ReplaceAll(strings.TrimSpace(path), "\\", "/")
	if p == "" || strings.HasPrefix(p, "hcd/") || strings.Contains(p, "/hcd/") {
		return false
	}
	dot := strings.LastIndex(p, ".")
	if dot < 0 || dot < strings.LastIndex(p, "/") {
		return false
	}
	return hcdCodeExtensions[strings.ToLower(p[dot:])]
}

// HCDNoUnitWarning es el aviso no bloqueante del hook pre-edición.
const HCDNoUnitWarning = "gomemory HCD · vas a editar código sin una unidad HCD activa. Si es un cambio, inícialo con /hcd (Vía rápida para lo ordinario, ceremonia completa para decisiones interdependientes). Este aviso no bloquea y no se repite en la sesión."
