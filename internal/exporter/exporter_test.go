package exporter

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"hackafarm/internal/domain"
)

func fixture() *domain.State {
	return &domain.State{
		Config:     domain.Config{ProjectName: "HackaFarm", HackathonName: "Test", Mode: "solo", Preset: "mixed", DemoModePath: "/?demo=1", DeployURL: "https://demo.example", RepoURL: "https://repo.example", VideoPath: "demo.mp4"},
		Brief:      domain.Brief{Track: "AI", MaxVideoSeconds: 60, Rubric: []domain.RubricItem{{Name: "Impact", Weight: 100, Evidence: "live demo", Score: 8}}, Bounties: []domain.Bounty{{ID: "b1", Sponsor: "Sponsor", Prize: "$1k", Targeted: true, CodeEvidence: "internal/x"}}},
		Blueprint:  domain.Blueprint{Title: "HackaFarm", OneLiner: "Win hackathons tactically", MagicMoment: "War room updates live", Stack: []string{"Go", "React"}},
		Submission: domain.Submission{Tagline: "Tactical hackathon OS", WhatItDoes: "Coordinates the hackathon", PitchSegments: []domain.PitchSegment{{ID: "s1", Label: "Hook", Seconds: 20, Script: "Hook narration", VisualCue: "Countdown"}}},
	}
}

func TestExportAllAndHyperFramesBrief(t *testing.T) {
	files, err := Export(fixture(), "all")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 5 {
		t.Fatalf("expected 5 files got %d: %+v", len(files), files)
	}
	for _, key := range []string{"README.generated.md", "DEVPOST.md", "DORAHACKS.md", "hyperframes-storyboard.md", "hyperframes-brief.json"} {
		if files[key] == "" {
			t.Fatalf("missing %s", key)
		}
	}
	if !strings.Contains(files["README.generated.md"], "Magic Moment") || !strings.Contains(files["DEVPOST.md"], "## Inspiration") || !strings.Contains(files["hyperframes-storyboard.md"], "00:00–00:20") {
		t.Fatal("export content incomplete")
	}
	var brief struct {
		FPS    int `json:"fps"`
		Width  int `json:"width"`
		Scenes []struct {
			StartSec    int `json:"start_sec"`
			DurationSec int `json:"duration_sec"`
		} `json:"scenes"`
	}
	if err := json.Unmarshal([]byte(files["hyperframes-brief.json"]), &brief); err != nil {
		t.Fatal(err)
	}
	if brief.FPS != 30 || brief.Width != 1920 || len(brief.Scenes) != 1 || brief.Scenes[0].DurationSec != 20 {
		t.Fatalf("bad hyperframes brief %+v", brief)
	}
}

func TestWriteFiles(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{"a.md": "alpha", "b.md": "beta"}
	written, err := WriteFiles(filepath.Join(dir, "exports"), files)
	if err != nil {
		t.Fatal(err)
	}
	if len(written) != 2 {
		t.Fatalf("written %+v", written)
	}
	b, err := os.ReadFile(filepath.Join(dir, "exports", "a.md"))
	if err != nil || string(b) != "alpha" {
		t.Fatalf("bad write %q err=%v", b, err)
	}
}
