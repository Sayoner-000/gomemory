package domain

import (
	"slices"
	"strings"
	"testing"
	"time"
)

var t0 = time.Date(2026, 10, 29, 0, 0, 0, 0, time.UTC)

func stateOf(t *testing.T, doc string, kind Kind, lane Lane) HCDState {
	t.Helper()
	d, pending := ParseUnitDoc([]byte(doc), kind, lane)
	return HCDState{Unit: Unit{ID: "HCD-001", Kind: kind, Lane: lane, State: UnitActive}, Doc: d, Pending: pending, Fingerprint: "f1"}
}

func green(s HCDState, fp string, at time.Time, tasks ...string) Evidence {
	return Evidence{Tasks: tasks, Kind: EvidenceCommand, Revision: s.WorkRevision(), Fingerprint: fp, CreatedAt: at}
}

func red(s HCDState, fp string, at time.Time, tasks ...string) Evidence {
	return Evidence{Tasks: tasks, Kind: EvidenceCommand, ExpectFail: true, ExitCode: 1, Revision: s.WorkRevision(), Fingerprint: fp, CreatedAt: at}
}

func socratic(s HCDState) HCDDefinitionReviewEvent {
	return HCDDefinitionReviewEvent{
		OperationID: HCDReviewOperationID("op-socratic-" + s.DefinitionRevision()),
		UnitID:      s.Unit.ID,
		Revision:    HCDReviewRevision(s.DefinitionRevision()),
		Kind:        "socratic",
		Action:      "complete",
		Client:      "antigravity",
		CreatedAt:   time.Now().UTC(),
		Payload: HCDDefinitionReviewPayload{
			Summary: "examen válido",
		},
	}
}

func approve(s HCDState) Approval {
	return Approval{Action: ApprovalApprove, Revision: s.DefinitionRevision()}
}

func TestFullLaneWalksTheWholeCeremony(t *testing.T) {
	doc := render(t, KindFeature, LaneFull)
	s := stateOf(t, doc, KindFeature, LaneFull)
	expect := func(want Stage, skill string) {
		t.Helper()
		if got := s.Stage(); got != want {
			t.Fatalf("stage = %s, want %s (pending %+v)", got, want, s.Pending)
		}
		if next := s.NextAction(); next.Skill != skill {
			t.Fatalf("next = %+v, want %s", next, skill)
		}
	}
	expect(StageDefine, "hcd-define")

	doc = fill(doc, LaneFull)
	data, _ := AddClarification([]byte(doc), s.Doc, "¿Incluye borradores?")
	doc = string(data)
	s = stateOf(t, doc, KindFeature, LaneFull)
	expect(StageClarify, "hcd-clarify")

	data, _ = AnswerClarification([]byte(doc), "Q1", "no")
	doc = string(data)
	s = stateOf(t, doc, KindFeature, LaneFull)
	expect(StageDefine, "hcd-define")
	s.ReviewEvents = []HCDDefinitionReviewEvent{socratic(s)}
	expect(StageApprove, "hcd-approve")

	approval := approve(s)
	s.Approvals = []Approval{approval}
	expect(StageSlice, "hcd-slice")

	doc = withSlice(doc)
	s = stateOf(t, doc, KindFeature, LaneFull)
	s.Approvals = []Approval{approval}
	expect(StageTasks, "hcd-tasks")

	doc = withTask(doc)
	s = stateOf(t, doc, KindFeature, LaneFull)
	s.Approvals = []Approval{approval}
	expect(StageImplement, "hcd-implement")

	doc = string(MarkTasksDone([]byte(doc), []string{"1"}))
	s = stateOf(t, doc, KindFeature, LaneFull)
	s.Approvals = []Approval{approval}
	expect(StageVerify, "hcd-verify")

	s.Evidence = []Evidence{green(s, "f1", t0, "1")}
	expect(StageClose, "hcd-fusion")
	doc = withFusionSection(doc, s.WorkRevision(), "sin hallazgos")
	s = stateOf(t, doc, KindFeature, LaneFull)
	s.Approvals = []Approval{approval}
	s.Evidence = []Evidence{green(s, "f1", t0, "1")}
	expect(StageClose, "hcd-close")
	if f := s.Analyze(); HasCritical(f) {
		t.Fatalf("clean unit has critical findings: %+v", f)
	}

	s.Unit.State = UnitClosed
	expect(StageClosed, "hcd")
}

func TestEditingDefinitionAfterApprovalReturnsToApprove(t *testing.T) {
	doc := withTask(withSlice(fill(render(t, KindFeature, LaneFull), LaneFull)))
	s := stateOf(t, doc, KindFeature, LaneFull)
	approval := approve(s)
	s.Approvals = []Approval{approval}
	if s.Stage() != StageImplement {
		t.Fatalf("stage = %s", s.Stage())
	}
	// Más tareas tras aprobar: la aprobación sigue vigente.
	s = stateOf(t, strings.Replace(doc, "## Checklist\n", "## Checklist\n- [ ] 2. Otra → go vet\n", 1), KindFeature, LaneFull)
	s.Approvals = []Approval{approval}
	if !s.Approved() {
		t.Fatal("adding a task invalidated the definition approval")
	}
	// Cambiar el alcance tras aprobar: sin nuevo examen vuelve a define; con examen vuelve a approve.
	s = stateOf(t, strings.Replace(doc, "Incluido: guardado", "Incluido: guardado y carga", 1), KindFeature, LaneFull)
	s.Approvals = []Approval{approval}
	if s.Stage() != StageDefine || s.Approved() {
		t.Fatalf("edited definition without exam: %s", s.Stage())
	}
	s.ReviewEvents = []HCDDefinitionReviewEvent{socratic(s)}
	if s.Stage() != StageApprove || s.Approved() {
		t.Fatalf("edited definition with exam: %s", s.Stage())
	}
}

func TestFastLaneSkipsApproveAndSlice(t *testing.T) {
	doc := fill(render(t, KindFix, LaneFast), LaneFast)
	s := stateOf(t, doc, KindFix, LaneFast)
	if s.Stage() != StageImplement || !strings.Contains(s.NextAction().Why, "--expect-fail") {
		t.Fatalf("fast fix: %s %+v", s.Stage(), s.NextAction())
	}
	feature := strings.Replace(fill(render(t, KindFeature, LaneFast), LaneFast), "## Checklist\n", "## Checklist\n", 1)
	if s := stateOf(t, feature, KindFeature, LaneFast); s.Stage() != StageTasks {
		t.Fatalf("fast feature without tasks: %s", s.Stage())
	}
	marked := strings.Replace(doc, "Excluido: exportación", "Excluido: [NEEDS CLARIFICATION: ¿y la exportación?]", 1)
	if s := stateOf(t, marked, KindFix, LaneFast); s.Stage() != StageClarify {
		t.Fatalf("fast with marker: %s", s.Stage())
	}
}

func TestEvidenceGoesStaleAndFailedChecksFail(t *testing.T) {
	s := stateOf(t, withTask(fill(render(t, KindFeature, LaneFast), LaneFast)), KindFeature, LaneFast)
	s.Evidence = []Evidence{green(s, "f1", t0, "1")}
	if s.Stage() != StageClose {
		t.Fatalf("stage = %s", s.Stage())
	}
	s.Fingerprint = "f2"
	if s.TaskStatuses()["1"] != TaskStale || s.Stage() != StageVerify {
		t.Fatalf("stale evidence = %s, stage = %s; want stale/verify", s.TaskStatuses()["1"], s.Stage())
	}
	if stale := s.Stale(); len(stale) != 1 || stale[0] != "1" {
		t.Fatalf("Stale() = %v, want [1]", stale)
	}
	s.Fingerprint = "f1"
	failed := green(s, "f1", t0.Add(time.Second), "1")
	failed.ExitCode = 2
	s.Evidence = append(s.Evidence, failed)
	if s.TaskStatuses()["1"] != TaskFailed || s.Stage() != StageVerify {
		t.Fatalf("later failure ignored: %s", s.Stage())
	}
}

func TestStaleVsUnverifiedDistinction(t *testing.T) {
	doc := fill(render(t, KindFeature, LaneFast), LaneFast)
	doc = strings.Replace(doc, "## Checklist\n", "## Checklist\n- [x] 1. Con verde previo → go test ./a\n- [x] 2. Marcada a mano sin verde → go test ./b\n- [ ] 3. Pendiente → go test ./c\n", 1)
	s := stateOf(t, doc, KindFeature, LaneFast)
	s.Evidence = []Evidence{green(s, "f1", t0, "1")}
	s.Fingerprint = "f2"
	st := s.TaskStatuses()
	if st["1"] != TaskStale {
		t.Fatalf("task 1 = %s, want stale", st["1"])
	}
	if st["2"] != TaskUnverified {
		t.Fatalf("task 2 = %s, want unverified", st["2"])
	}
	if st["3"] != TaskPending {
		t.Fatalf("task 3 = %s, want pending", st["3"])
	}
	if stale := s.Stale(); !slices.Equal(stale, []string{"1"}) {
		t.Fatalf("Stale() = %v, want [1]", stale)
	}
	if s.Stage() != StageImplement {
		t.Fatalf("stage with pending task 3 = %s, want implement", s.Stage())
	}
}

func TestRedGate(t *testing.T) {
	s := stateOf(t, string(MarkTasksDone([]byte(fill(render(t, KindFix, LaneFast), LaneFast)), []string{"1"})), KindFix, LaneFast)
	g := green(s, "after", t0.Add(time.Minute), "1")
	s.Fingerprint = "after"
	s.Evidence = []Evidence{g}
	if s.Stage() != StageVerify || len(s.RedMissing()) != 1 || !strings.Contains(s.NextAction().Why, "rojo") {
		t.Fatalf("fix without red: %s %v %+v", s.Stage(), s.RedMissing(), s.NextAction())
	}
	notRed := red(s, "before", t0, "1")
	notRed.ExitCode = 0
	sameCode := red(s, "after", t0, "1")
	s.Evidence = []Evidence{notRed, sameCode, g}
	if len(s.RedMissing()) != 1 {
		t.Fatal("a passing «red» or a red on the green's code was accepted")
	}
	s.Evidence = []Evidence{red(s, "before", t0, "1"), g}
	if len(s.RedMissing()) != 0 || s.Stage() != StageClose {
		t.Fatalf("valid red rejected: %v %s", s.RedMissing(), s.Stage())
	}
	// Antes del verde, el rojo sobre el código actual ya cuenta.
	s.Fingerprint = "before"
	s.Evidence = []Evidence{red(s, "before", t0, "1")}
	if len(s.RedMissing()) != 0 {
		t.Fatal("red before any green rejected")
	}
	// Sin git, cuenta el orden.
	s.Fingerprint = FingerprintNoGit
	s.Evidence = []Evidence{red(s, FingerprintNoGit, t0, "1"), green(s, FingerprintNoGit, t0.Add(time.Second), "1")}
	if len(s.RedMissing()) != 0 {
		t.Fatal("red before green rejected without git")
	}
	s.Evidence = []Evidence{green(s, FingerprintNoGit, t0, "1"), red(s, FingerprintNoGit, t0.Add(time.Second), "1")}
	if len(s.RedMissing()) != 1 {
		t.Fatal("red after green accepted without git")
	}
	// En una feature el rojo solo se exige si se intentó.
	f := stateOf(t, withTask(fill(render(t, KindFeature, LaneFast), LaneFast)), KindFeature, LaneFast)
	f.Evidence = []Evidence{green(f, "f1", t0, "1")}
	if len(f.RedMissing()) != 0 {
		t.Fatal("feature should not require red")
	}
	attempt := red(f, "f0", t0.Add(-time.Second), "1")
	attempt.ExitCode = 0
	f.Evidence = append(f.Evidence, attempt)
	if len(f.RedMissing()) != 1 {
		t.Fatal("feature with a failed red attempt must require a real red")
	}
}

func codes(findings []HCDFinding) map[string]Severity {
	out := map[string]Severity{}
	for _, f := range findings {
		out[f.Code+":"+f.Ref] = f.Severity
	}
	return out
}

func TestAnalyzeTraceability(t *testing.T) {
	doc := fill(render(t, KindFeature, LaneFull), LaneFull)
	doc = strings.Replace(doc, "- C-01: Dado un cambio, cuando guardo, entonces persiste", "- C-01: Dado un cambio, cuando guardo, entonces persiste\n- C-02: Dado un error, cuando guardo, entonces aviso", 1)
	doc = string(ReplaceSection([]byte(doc), SectionSlices, "### VS-01. Guardado\nTareas: 1, 9\nCriterios: C-01, C-07", ""))
	doc = strings.Replace(doc, "## Checklist\n", "## Checklist\n- [ ] 1. Persistir → go test\n- [ ] 2. Huérfana → go vet\n", 1)
	s := stateOf(t, doc, KindFeature, LaneFull)
	got := codes(s.Analyze())
	for key, sev := range map[string]Severity{
		"APPROVAL-MISSING:" + s.DefinitionRevision(): SeverityCritical,
		"SLICE-REF:VS-01":          SeverityHigh,
		"CRITERION-UNCOVERED:C-02": SeverityHigh,
		"TASK-ORPHAN:2":            SeverityHigh,
		"TASK-UNVERIFIED:1":        SeverityMedium,
	} {
		if got[key] != sev {
			t.Errorf("finding %s = %q, want %q (all: %v)", key, got[key], sev, got)
		}
	}
	// Con aprobación y tarea verificada fuera de plazo, la evidencia pasa a crítica.
	s.Approvals = []Approval{approve(s)}
	doc = string(MarkTasksDone([]byte(doc), []string{"1", "2"}))
	s2 := stateOf(t, doc, KindFeature, LaneFull)
	s2.Approvals = []Approval{approve(s2)}
	if got := codes(s2.Analyze()); got["TASK-UNVERIFIED:1"] != SeverityCritical {
		t.Fatalf("unverified task in verify stage must be critical: %v", got)
	}
}

func TestAnalyzeFastLaneAndManualEvidence(t *testing.T) {
	doc := withTask(fill(render(t, KindFeature, LaneFast), LaneFast))
	s := stateOf(t, doc, KindFeature, LaneFast)
	s = stateOf(t, withFusionSection(doc, s.WorkRevision(), "omitida: sin señales"), KindFeature, LaneFast)
	s.Evidence = []Evidence{{Tasks: []string{"1"}, Kind: EvidenceManual, Excerpt: "lo vi", Revision: s.WorkRevision(), Fingerprint: "f1", CreatedAt: t0}}
	findings := s.Analyze()
	if HasCritical(findings) {
		t.Fatalf("fast unit with manual evidence has critical findings: %+v", findings)
	}
	if got := codes(findings); got["EVIDENCE-MANUAL:1"] != SeverityMedium {
		t.Fatalf("manual evidence not reported: %v", got)
	}
	for _, f := range findings {
		if f.Code == "APPROVAL-MISSING" || strings.HasPrefix(f.Code, "SLICE") {
			t.Fatalf("fast lane reported full-lane finding: %+v", f)
		}
	}
}

func TestIsHCDCodePath(t *testing.T) {
	for path, want := range map[string]bool{
		"application/usecases/hcd.go": true, "/abs/web/app.TSX": true, "scripts/run.sh": true,
		"README.md": false, "hcd/HCD-001-x.md": false, "repo/hcd/notes.go": false, "go.mod": false,
		"config.yaml": false, "Makefile": false, ".github/x.v1/README": false, "": false,
	} {
		if got := IsHCDCodePath(path); got != want {
			t.Errorf("IsHCDCodePath(%q) = %v, want %v", path, got, want)
		}
	}
}

func TestNormsChangedAfterApproval(t *testing.T) {
	doc := withTask(withSlice(fill(render(t, KindFeature, LaneFull), LaneFull)))
	s := stateOf(t, doc, KindFeature, LaneFull)
	s.ConstitutionRev, s.PlaybookRev = "c1", "p1"
	a := approve(s)
	a.ConstitutionRev, a.PlaybookRev = "c1", "p1"
	s.Approvals = []Approval{a}
	if s.NormsChanged() || codes(s.Analyze())["NORMS-CHANGED:c1/p1"] != "" {
		t.Fatal("unchanged norms reported as changed")
	}
	s.ConstitutionRev = "c2"
	if !s.NormsChanged() || codes(s.Analyze())["NORMS-CHANGED:c2/p1"] != SeverityHigh {
		t.Fatalf("changed constitution must be HIGH while working: %v", codes(s.Analyze()))
	}
	// Al cerrar pasa a CRITICAL y la siguiente skill vuelve a aprobar.
	s.Doc.Tasks[0].Done = true
	s.Evidence = []Evidence{green(s, "f1", t0, "1")}
	if s.Stage() != StageClose || codes(s.Analyze())["NORMS-CHANGED:c2/p1"] != SeverityCritical || s.NextAction().Skill != "hcd-approve" {
		t.Fatalf("close with changed norms: %s %v %+v", s.Stage(), codes(s.Analyze()), s.NextAction())
	}
	// Reaprobar con las normas nuevas lo resuelve.
	s.Doc.Sections[SectionFusion] = "work_revision: " + s.WorkRevision() + "\nResultado: sin hallazgos"
	re := approve(s)
	re.ConstitutionRev, re.PlaybookRev = "c2", "p1"
	s.Approvals = append(s.Approvals, re)
	if s.NormsChanged() || HasCritical(s.Analyze()) {
		t.Fatalf("re-approval did not clear the change: %v", codes(s.Analyze()))
	}
	// La Vía rápida no aprueba definición: no aplica.
	f := stateOf(t, withTask(fill(render(t, KindFeature, LaneFast), LaneFast)), KindFeature, LaneFast)
	f.ConstitutionRev = "c9"
	if f.NormsChanged() {
		t.Fatal("fast lane has no definition approval to compare")
	}
}

// ACR C-001: todas las secciones obligatorias forman parte de la revisión que
// se aprueba; editarlas tras aprobar devuelve la unidad a approve.
func TestEditingAnyRequiredSectionInvalidatesApproval(t *testing.T) {
	doc := withTask(withSlice(fill(render(t, KindFeature, LaneFull), LaneFull)))
	s := stateOf(t, doc, KindFeature, LaneFull)
	a := approve(s)
	for _, edit := range [][2]string{
		{"se pierden datos", "se pierden datos y clientes"},
		{"## Alternativa más barata\nninguna", "## Alternativa más barata\nun script"},
	} {
		e := stateOf(t, strings.Replace(doc, edit[0], edit[1], 1), KindFeature, LaneFull)
		e.Approvals = []Approval{a}
		if e.Approved() || e.Stage() != StageDefine {
			t.Errorf("editing %q kept the approval (stage %s)", edit[0], e.Stage())
		}
		e.ReviewEvents = []HCDDefinitionReviewEvent{socratic(e)}
		if e.Approved() || e.Stage() != StageApprove {
			t.Errorf("editing %q with exam kept approval (stage %s)", edit[0], e.Stage())
		}
	}
}

// ACR acr_604f2f04 #1: un marcador en Historias, Slices o Checklist abre una
// aclaración, igual que en las secciones obligatorias comunes.
func TestMarkersInAnyWorkSectionOpenClarification(t *testing.T) {
	base := withTask(withSlice(fill(render(t, KindFeature, LaneFull), LaneFull)))
	for name, edit := range map[string][2]string{
		SectionStories:   {"Como usuario, quiero guardar, para no perder datos", "[NEEDS CLARIFICATION: ¿qué usuario?]"},
		SectionSlices:    {"### VS-01. Guardado", "### VS-01. Guardado [NEEDS CLARIFICATION: ¿incluye carga?]"},
		SectionChecklist: {"1. Persistir el cambio → go test ./x", "1. Persistir el cambio [NEEDS CLARIFICATION: ¿dónde?] → go test ./x"},
	} {
		s := stateOf(t, strings.Replace(base, edit[0], edit[1], 1), KindFeature, LaneFull)
		s.Approvals = []Approval{approve(stateOf(t, base, KindFeature, LaneFull))}
		if !slices.Contains(s.Doc.OpenClarifications(), name) || s.Stage() != StageClarify {
			t.Errorf("marker in %s: open=%v stage=%s pending=%+v", name, s.Doc.OpenClarifications(), s.Stage(), s.Pending)
		}
	}
}
