package engine

import (
	"testing"
	"time"

	"hackafarm/internal/domain"
)

func TestBuildTimeBlocks(t *testing.T) {
	deadline := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	blocks, freeze, early := BuildTimeBlocks(24, "team", deadline)
	if len(blocks) != 7 {
		t.Fatalf("got %d blocks", len(blocks))
	}
	if blocks[0].StartOffsetHours != 0 || blocks[6].EndOffsetHours != 24 {
		t.Fatalf("bad offsets: %+v %+v", blocks[0], blocks[6])
	}
	if got := deadline.Sub(freeze).Hours(); got != 4 {
		t.Fatalf("team freeze pad %.2f", got)
	}
	if got := deadline.Sub(early).Hours(); got != 1.92 {
		t.Fatalf("early pad %.2f", got)
	}
	_, freezeSolo, _ := BuildTimeBlocks(24, "solo", deadline)
	if got := deadline.Sub(freezeSolo).Hours(); got != 2.5 {
		t.Fatalf("solo freeze pad %.2f", got)
	}
}

func TestScoreIdeaDeterministic(t *testing.T) {
	brief := DefaultBrief("mixed")
	idea := domain.Idea{RubricScores: map[string]float64{"innovation": 8, "execution": 9, "impact": 7, "demo": 9, "design": 8}, Feasibility: 8, DemoImpact: 9, RiskScore: 2}
	got := ScoreIdea(idea, brief)
	want := 80.5
	if got != want {
		t.Fatalf("score %.2f want %.2f", got, want)
	}
	if ScoreIdea(idea, brief) != got {
		t.Fatal("not deterministic")
	}
}

func TestComputeStatus(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	st := &domain.State{Config: domain.Config{StartedAt: now.Add(-12 * time.Hour), Deadline: now.Add(12 * time.Hour), DurationHours: 24, CurrentPhase: "build", TimeBlocks: []domain.TimeBlock{{Phase: "build", Label: "Build", StartOffsetHours: 5, EndOffsetHours: 20}}}, Tasks: domain.TasksFile{Tasks: []domain.Task{{Status: "done"}, {Status: "todo"}}}, Brief: domain.Brief{Rubric: []domain.RubricItem{{ID: "a", Weight: 100, Evidence: "proof"}}, Bounties: []domain.Bounty{{Targeted: true}}}}
	x := ComputeStatus(st, now)
	if x.ActiveBlock == nil || x.ActiveBlock.Phase != "build" {
		t.Fatalf("bad active block: %+v", x.ActiveBlock)
	}
	if x.Tasks["done"] != 1 || x.Tasks["todo"] != 1 {
		t.Fatalf("bad tasks %+v", x.Tasks)
	}
	if x.RubricCoveragePercent != 100 || x.TargetedBounties != 1 {
		t.Fatalf("bad coverage %+v", x)
	}
	if x.NextAction == "" {
		t.Fatal("missing next action")
	}
}
