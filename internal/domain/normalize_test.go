package domain

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestNormalizeProducesNonNullSlicesAndMaps(t *testing.T) {
	st := &State{}
	st.Normalize()
	b, err := json.Marshal(st)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{`"members":[]`, `"time_blocks":[]`, `"hard_rules":[]`, `"rubric":[]`, `"bounties":[]`, `"judges":[]`, `"past_winners":[]`, `"competitors":[]`, `"winning_angles":[]`, `"pain_proof_stats":[]`, `"sources":[]`, `"ideas":[]`, `"vertical_slice":[]`, `"out_of_scope":[]`, `"stack":[]`, `"contracts":[]`, `"decisions":[]`, `"tasks":[]`, `"pitch_segments":[]`, `"qa":[]`, `"judge_reports":[]`} {
		if !strings.Contains(string(b), key) {
			t.Fatalf("missing non-null fragment %s in %s", key, b)
		}
	}
	ideas := IdeasFile{Ideas: []Idea{{ID: "x"}}}
	ideas.Normalize()
	if ideas.Ideas[0].RubricScores == nil || ideas.Ideas[0].Risks == nil || ideas.Ideas[0].TargetBounties == nil {
		t.Fatalf("nested idea values not normalized %+v", ideas.Ideas[0])
	}
	pm := &PostMortem{}
	pm.Normalize()
	if pm.Worked == nil || pm.Broke == nil || pm.JudgeFeedback == nil || pm.NextTimeRules == nil {
		t.Fatal("postmortem slices not normalized")
	}
}
