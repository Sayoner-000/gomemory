package usecases

import (
	"fmt"
	"testing"

	"mem/domain"
)

// countingConsensus cuenta las lecturas de re-juicios hallazgo a hallazgo.
type countingConsensus struct {
	*memoryConsensusRepository
	perFinding int
}

func (c *countingConsensus) ListReJudgments(project, reviewID, localID string) ([]domain.ReJudgment, error) {
	c.perFinding++
	return c.memoryConsensusRepository.ListReJudgments(project, reviewID, localID)
}

// TestHCD092BuildReviewStatusSinConsultaPorHallazgo: el estado de una revisión
// lee los re-juicios de toda la revisión de una vez (HCD-092). Una lectura por
// hallazgo eran tres consultas SQLite cada una y hacía pasar de 2 s el estado
// con 1000 hallazgos en Windows (SC-008).
func TestHCD092BuildReviewStatusSinConsultaPorHallazgo(t *testing.T) {
	const project, total = "p", 50
	reviews := newMemoryReviewRepository()
	consensus := &countingConsensus{memoryConsensusRepository: newMemoryConsensusRepository()}
	review := &domain.Review{ID: "r1", Project: project, Round: 1}
	key := reviewKey(project, review.ID)
	for i := 1; i <= total; i++ {
		id := fmt.Sprintf("C-%03d", i)
		consensus.findings[key] = append(consensus.findings[key], domain.ConsensusFinding{
			ConsensusLocalID: id, Status: domain.ConsensusConfirmed, Severity: domain.SeverityLow,
		})
		consensus.rejudgment[rejudgmentKey(project, review.ID, id)] = []domain.ReJudgment{
			{Round: 0, ConsensusLocalID: id, Reviewer: domain.ReviewerB, State: domain.ReJudgmentUnresolved},
			{Round: 1, ConsensusLocalID: id, Reviewer: domain.ReviewerA, State: domain.ReJudgmentResolved},
		}
	}

	got, err := BuildReviewStatus(reviews, consensus, project, review)
	if err != nil {
		t.Fatal(err)
	}
	if consensus.perFinding != 0 {
		t.Fatalf("BuildReviewStatus leyó los re-juicios hallazgo a hallazgo: %d lecturas para %d hallazgos", consensus.perFinding, total)
	}
	if len(got.Findings) != total {
		t.Fatalf("hallazgos = %d, want %d", len(got.Findings), total)
	}
	for _, f := range got.Findings {
		if len(f.ByReviewer) != 1 || f.ByReviewer[domain.ReviewerA] != domain.ReJudgmentResolved {
			t.Fatalf("%s: solo el re-juicio de la ronda vigente: %v", f.ConsensusLocalID, f.ByReviewer)
		}
	}
}
