package exporter

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"hackafarm/internal/domain"
)

func TestScaffoldHyperFramesAndDemoKit(t *testing.T) {
	st := &domain.State{
		Config: domain.Config{ProjectName: "HackaFarm", DemoModePath: "/?demo=1"},
		Brief: domain.Brief{
			MaxVideoSeconds: 180,
			Bounties:        []domain.Bounty{{ID: "b1", Sponsor: "SponsorX", Targeted: true}},
		},
		Blueprint: domain.Blueprint{Title: "HackaFarm", OneLiner: "Win hackathons"},
		Submission: domain.Submission{
			PitchSegments: []domain.PitchSegment{
				{ID: "hook", Label: "Gancho", Seconds: 20, Script: "El 80% falla en la demo.", VisualCue: "Stat card"},
				{ID: "demo", Label: "Demo", Seconds: 90, Script: "Flujo en vivo.", VisualCue: "Captura ?demo=1"},
			},
		},
	}

	dir := t.TempDir()
	written, err := ScaffoldHyperFrames(st, dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(written) != 3 {
		t.Fatalf("expected 3 scaffold files, got %d", len(written))
	}
	htmlBytes, err := os.ReadFile(filepath.Join(dir, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	html := string(htmlBytes)
	if !strings.Contains(html, `data-composition-id="hackafarm-demo"`) || !strings.Contains(html, `data-duration="110"`) || !strings.Contains(html, "SponsorX") {
		t.Fatalf("invalid hyperframes html: %s", html)
	}

	kitPath, err := WriteDemoKit(dir, "ts")
	if err != nil {
		t.Fatal(err)
	}
	kitBytes, err := os.ReadFile(kitPath)
	if err != nil || !strings.Contains(string(kitBytes), "withDemoFallback") {
		t.Fatalf("invalid demo kit: %v", err)
	}
}
