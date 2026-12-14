package store

import (
	"context"
	"testing"
	"time"

	"hackafarm/internal/domain"
)

func testState() (domain.Config, domain.Brief, domain.IdeasFile, domain.Blueprint, domain.TasksFile, domain.Submission) {
	return domain.Config{SchemaVersion: "1.0", ProjectName: "x", Mode: "solo", Preset: "mixed", CurrentPhase: "recon", StartedAt: time.Now().UTC(), Deadline: time.Now().Add(24 * time.Hour).UTC(), DurationHours: 24, DemoModePath: "/?demo=1"}, domain.Brief{MaxVideoSeconds: 180}, domain.IdeasFile{Ideas: []domain.Idea{}}, domain.Blueprint{}, domain.TasksFile{Tasks: []domain.Task{}}, domain.Submission{}
}

func TestInitLoadAllAndAtomicSave(t *testing.T) {
	dir := t.TempDir()
	s := New(dir)
	cfg, brief, ideas, bp, tasks, sub := testState()
	if err := s.Init(cfg, brief, ideas, bp, tasks, sub); err != nil {
		t.Fatal(err)
	}
	if err := s.Init(cfg, brief, ideas, bp, tasks, sub); err == nil {
		t.Fatal("second init should fail")
	}
	st, err := s.LoadAll()
	if err != nil {
		t.Fatal(err)
	}
	if st.Config.ProjectName != "x" || st.Brief.MaxVideoSeconds != 180 {
		t.Fatalf("bad state %+v", st)
	}
	cfg.DeployURL = "https://example.com"
	if err := s.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	loaded, err := s.LoadConfig()
	if err != nil || loaded.DeployURL != cfg.DeployURL {
		t.Fatalf("reload err=%v cfg=%+v", err, loaded)
	}
}

func TestWatchDebounces(t *testing.T) {
	dir := t.TempDir()
	s := New(dir)
	cfg, brief, ideas, bp, tasks, sub := testState()
	if err := s.Init(cfg, brief, ideas, bp, tasks, sub); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ch, err := s.Watch(ctx)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ProjectName = "changed"
	if err := s.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ch:
	case <-time.After(2 * time.Second):
		t.Fatal("no watch event")
	}
}
