package engine

import (
	"math"

	"hackafarm/internal/domain"
)

// ScoreIdea is deterministic: weighted rubric average (60%), feasibility (20%),
// demo impact (20%), minus risk_score*1.5 on the 0-100 scale.
func ScoreIdea(idea domain.Idea, brief domain.Brief) float64 {
	weighted, weights := 0.0, 0.0
	for _, r := range brief.Rubric {
		if r.Weight <= 0 {
			continue
		}
		weights += r.Weight
		weighted += clamp10(idea.RubricScores[r.ID]) * r.Weight
	}
	rubric := 0.0
	if weights > 0 {
		rubric = weighted / weights
	}
	score := rubric*6 + clamp10(idea.Feasibility)*2 + clamp10(idea.DemoImpact)*2 - clamp10(idea.RiskScore)*1.5
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}
	return math.Round(score*100) / 100
}

func clamp10(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 10 {
		return 10
	}
	return v
}
