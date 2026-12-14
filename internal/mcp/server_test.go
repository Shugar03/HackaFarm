package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"hackafarm/internal/domain"
	"hackafarm/internal/store"
)

func fixture(t *testing.T) *Server {
	t.Helper()
	dir := t.TempDir()
	st := store.New(dir)
	now := time.Now().UTC()
	cfg := domain.Config{SchemaVersion: "1.0", ProjectName: "mcp", Mode: "solo", Preset: "mixed", CurrentPhase: "ideate", StartedAt: now, Deadline: now.Add(24 * time.Hour), DurationHours: 24, DemoModePath: "/?demo=1"}
	brief := domain.Brief{MaxVideoSeconds: 180, Rubric: []domain.RubricItem{{ID: "impact", Weight: 100}}}
	if err := st.Init(cfg, brief, domain.IdeasFile{}, domain.Blueprint{}, domain.TasksFile{}, domain.Submission{}); err != nil {
		t.Fatal(err)
	}
	return New(st)
}

func dispatch(t *testing.T, s *Server, method string, params any) any {
	t.Helper()
	raw, err := json.Marshal(params)
	if err != nil {
		t.Fatal(err)
	}
	v, err := s.dispatch(context.Background(), request{JSONRPC: "2.0", ID: 1, Method: method, Params: raw})
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestInitializeListResourcesAndRead(t *testing.T) {
	s := fixture(t)
	init := dispatch(t, s, "initialize", nil).(map[string]any)
	if init["protocolVersion"] != ProtocolVersion {
		t.Fatalf("bad initialize %+v", init)
	}
	tools := dispatch(t, s, "tools/list", nil).(map[string]any)["tools"].([]map[string]any)
	if len(tools) != 17 {
		t.Fatalf("got %d tools", len(tools))
	}
	resources := dispatch(t, s, "resources/list", nil).(map[string]any)["resources"].([]map[string]any)
	if len(resources) != 6 {
		t.Fatalf("got %d resources", len(resources))
	}
	read := dispatch(t, s, "resources/read", map[string]any{"uri": "hackafarm://config"}).(map[string]any)
	text := read["contents"].([]map[string]any)[0]["text"].(string)
	if !strings.Contains(text, "\"project_name\": \"mcp\"") {
		t.Fatalf("bad resource %s", text)
	}
}

func TestToolAddIdeaScoresAndPersists(t *testing.T) {
	s := fixture(t)
	out := dispatch(t, s, "tools/call", map[string]any{"name": "hackafarm_add_idea", "arguments": map[string]any{"id": "a", "title": "Agent judges", "rubric_scores": map[string]float64{"impact": 9}, "feasibility": 8, "demo_impact": 9, "risk_score": 2}}).(map[string]any)
	text := out["content"].([]map[string]any)[0]["text"].(string)
	if !strings.Contains(text, "\"weighted_total\": 85") {
		t.Fatalf("missing deterministic score: %s", text)
	}
	ideas, err := s.store.LoadIdeas()
	if err != nil {
		t.Fatal(err)
	}
	if len(ideas.Ideas) != 1 || ideas.Ideas[0].WeightedTotal != 85 {
		t.Fatalf("bad persisted ideas %+v", ideas)
	}
}

func TestStdioJSONRPC(t *testing.T) {
	s := fixture(t)
	in := strings.NewReader("{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"ping\"}\n")
	var out bytes.Buffer
	if err := s.ServeStdio(context.Background(), in, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "\"result\":{}") {
		t.Fatalf("bad output %s", out.String())
	}
}

func TestUpdateConfigAndPartialTaskPreservation(t *testing.T) {
	s := fixture(t)
	dispatch(t, s, "tools/call", map[string]any{"name": "hackafarm_upsert_task", "arguments": map[string]any{"id": "t1", "title": "Build", "owner": "devin", "priority": 1, "notes": "keep", "owned_paths": []string{"web"}}})
	dispatch(t, s, "tools/call", map[string]any{"name": "hackafarm_upsert_task", "arguments": map[string]any{"id": "t1", "status": "done"}})
	tasks, err := s.store.LoadTasks()
	if err != nil {
		t.Fatal(err)
	}
	got := tasks.Tasks[0]
	if got.Owner != "devin" || got.Notes != "keep" || got.Priority != 1 || len(got.OwnedPaths) != 1 {
		t.Fatalf("partial update did not preserve fields: %+v", got)
	}
	dispatch(t, s, "tools/call", map[string]any{"name": "hackafarm_update_config", "arguments": map[string]any{"deploy_url": "https://example.com", "members": []domain.Member{{ID: "m1", Name: "Ada"}}}})
	cfg, err := s.store.LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DeployURL != "https://example.com" || len(cfg.Members) != 1 {
		t.Fatalf("bad config update %+v", cfg)
	}
	dispatch(t, s, "tools/call", map[string]any{"name": "hackafarm_save_market_intel", "arguments": map[string]any{"market_intel": map[string]any{"past_winners": []string{"Winner 2025"}, "winning_angles": []map[string]any{{"title": "Low-saturation edge inference", "why_now": "Zero cloud latency", "saturation": "low", "source": "https://example.com"}}}}})
	brief, err := s.store.LoadBrief()
	if err != nil {
		t.Fatal(err)
	}
	if len(brief.MarketIntel.PastWinners) != 1 || len(brief.MarketIntel.WinningAngles) != 1 || brief.MarketIntel.Competitors == nil {
		t.Fatalf("bad market intel persisted: %+v", brief.MarketIntel)
	}
}
