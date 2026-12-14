package server

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"hackafarm/internal/domain"
	"hackafarm/internal/store"
)

type payload struct {
	Event  string         `json:"event"`
	State  domain.State   `json:"state"`
	Status map[string]any `json:"status"`
	Server map[string]any `json:"server"`
}

func fixture(t *testing.T) (*Server, *store.Store) {
	t.Helper()
	dir := t.TempDir()
	st := store.New(dir)
	now := time.Now().UTC()
	cfg := domain.Config{SchemaVersion: "1.0", ProjectName: "war", HackathonName: "test", Mode: "solo", Preset: "mixed", CurrentPhase: "recon", StartedAt: now, Deadline: now.Add(24 * time.Hour), DurationHours: 24, DemoModePath: "/?demo=1", TimeBlocks: []domain.TimeBlock{{Phase: "recon", Label: "Recon", EndOffsetHours: 24}}}
	brief := domain.Brief{MaxVideoSeconds: 180, Rubric: []domain.RubricItem{{ID: "impact", Weight: 100}}}
	if err := st.Init(cfg, brief, domain.IdeasFile{Ideas: []domain.Idea{}}, domain.Blueprint{}, domain.TasksFile{Tasks: []domain.Task{}}, domain.Submission{}); err != nil {
		t.Fatal(err)
	}
	srv := New(st, "127.0.0.1", 7777, "test")
	srv.homeDir = t.TempDir()
	return srv, st
}

func doJSON(t *testing.T, client *http.Client, method, url, body string, out any) *http.Response {
	t.Helper()
	var reader *strings.Reader
	if body == "" {
		reader = strings.NewReader("")
	} else {
		reader = strings.NewReader(body)
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatal(err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if out != nil {
		if err := json.NewDecoder(res.Body).Decode(out); err != nil {
			t.Fatal(err)
		}
	}
	return res
}

func TestStateAndMutationEndpoints(t *testing.T) {
	s, _ := fixture(t)
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()
	var state payload
	res := doJSON(t, ts.Client(), "GET", ts.URL+"/api/state", "", &state)
	if res.StatusCode != 200 || state.State.Config.ProjectName != "war" {
		t.Fatalf("bad state status=%d payload=%+v", res.StatusCode, state)
	}
	if state.Server["version"] != "test" {
		t.Fatalf("bad server info %+v", state.Server)
	}

	var cfg domain.Config
	res = doJSON(t, ts.Client(), "PUT", ts.URL+"/api/config", `{"deploy_url":"https://example.com","current_phase":"build"}`, &cfg)
	if res.StatusCode != 200 || cfg.DeployURL != "https://example.com" || cfg.CurrentPhase != "build" {
		t.Fatalf("bad config %d %+v", res.StatusCode, cfg)
	}

	var task domain.Task
	res = doJSON(t, ts.Client(), "POST", ts.URL+"/api/tasks", `{"id":"t1","title":"Build slice","priority":1}`, &task)
	if res.StatusCode != 200 || task.Status != "todo" || task.Priority != 1 {
		t.Fatalf("bad task %d %+v", res.StatusCode, task)
	}
	res = doJSON(t, ts.Client(), "PATCH", ts.URL+"/api/tasks/t1", `{"status":"done","notes":"verified"}`, &task)
	if res.StatusCode != 200 || task.Status != "done" || task.Title != "Build slice" {
		t.Fatalf("bad patch %d %+v", res.StatusCode, task)
	}

	var idea domain.Idea
	res = doJSON(t, ts.Client(), "POST", ts.URL+"/api/ideas", `{"id":"i1","title":"Judge copilot","rubric_scores":{"impact":9},"feasibility":8,"demo_impact":9,"risk_score":2}`, &idea)
	if res.StatusCode != 200 || idea.WeightedTotal != 85 {
		t.Fatalf("bad idea %d %+v", res.StatusCode, idea)
	}
	res = doJSON(t, ts.Client(), "POST", ts.URL+"/api/ideas/i1/select", `{}`, &map[string]string{})
	if res.StatusCode != 200 {
		t.Fatalf("select status %d", res.StatusCode)
	}
	bp, err := s.store.LoadBlueprint()
	if err != nil || bp.SelectedIdeaID != "i1" || bp.Title != "Judge copilot" {
		t.Fatalf("blueprint not copied err=%v bp=%+v", err, bp)
	}

	var report struct {
		Passed bool  `json:"passed"`
		Checks []any `json:"checks"`
	}
	res = doJSON(t, ts.Client(), "POST", ts.URL+"/api/preflight", `{}`, &report)
	if res.StatusCode != 200 || len(report.Checks) != 9 {
		t.Fatalf("bad preflight %d %+v", res.StatusCode, report)
	}
}

func TestSPAAndFallback(t *testing.T) {
	s, _ := fixture(t)
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()
	for _, path := range []string{"/", "/blueprint/deep-link"} {
		res, err := ts.Client().Get(ts.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		body := make([]byte, 2048)
		n, _ := res.Body.Read(body)
		res.Body.Close()
		if res.StatusCode != 200 || !strings.Contains(string(body[:n]), "<div id=\"root\">") {
			t.Fatalf("bad SPA %s status=%d body=%q", path, res.StatusCode, body[:n])
		}
	}
}

func TestSSEReceivesFilesystemMutation(t *testing.T) {
	s, st := fixture(t)
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s.StartWatcher(ctx)

	res, err := ts.Client().Get(ts.URL + "/api/events")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if ct := res.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("bad content type %q", ct)
	}
	lines := make(chan string, 16)
	go func() {
		scanner := bufio.NewScanner(res.Body)
		for scanner.Scan() {
			lines <- scanner.Text()
		}
		close(lines)
	}()
	select {
	case line := <-lines:
		if line != "event: state" {
			t.Fatalf("unexpected initial line %q", line)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no initial SSE event")
	}
	cfg, err := st.LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	cfg.ProjectName = "changed-by-fs"
	if err := st.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	deadline := time.After(3 * time.Second)
	seen := false
	for !seen {
		select {
		case line, ok := <-lines:
			if !ok {
				t.Fatal("SSE closed")
			}
			if strings.Contains(line, "changed-by-fs") {
				seen = true
			}
		case <-deadline:
			t.Fatal("no filesystem mutation SSE event")
		}
	}
}

func TestLANURLsAndValidation(t *testing.T) {
	if got := LANURLs("127.0.0.1", 7777); len(got) != 0 {
		t.Fatalf("unexpected LAN urls %+v", got)
	}
	s, _ := fixture(t)
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()
	res := doJSON(t, ts.Client(), "PUT", ts.URL+"/api/config", `{"current_phase":"bogus"}`, &map[string]string{})
	if res.StatusCode != 400 {
		t.Fatalf("expected validation status 400 got %d", res.StatusCode)
	}
}

func TestExportPostMortemAndNonNullArrays(t *testing.T) {
	s, _ := fixture(t)
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()

	res, err := ts.Client().Get(ts.URL + "/api/state")
	if err != nil {
		t.Fatal(err)
	}
	body := make([]byte, 128*1024)
	n, _ := res.Body.Read(body)
	res.Body.Close()
	raw := string(body[:n])
	for _, fragment := range []string{`"qa":[]`, `"judge_reports":[]`, `"pitch_segments":[]`, `"ideas":[]`, `"tasks":[]`} {
		if !strings.Contains(raw, fragment) {
			t.Fatalf("missing non-null fragment %s", fragment)
		}
	}

	var exportRes struct {
		Files   map[string]string `json:"files"`
		Written []string          `json:"written"`
	}
	res = doJSON(t, ts.Client(), "POST", ts.URL+"/api/export", `{"format":"all","write":false}`, &exportRes)
	if res.StatusCode != 200 || len(exportRes.Files) != 5 {
		t.Fatalf("bad export status=%d files=%d", res.StatusCode, len(exportRes.Files))
	}
	if exportRes.Files["hyperframes-brief.json"] == "" || exportRes.Files["README.generated.md"] == "" {
		t.Fatalf("missing export files %+v", exportRes.Files)
	}

	pm := domain.PostMortem{Placement: "finalist", FinalScore: 8.5, Worked: []string{"timeboxing"}, NextTimeRules: []string{"freeze earlier"}}
	res = doJSON(t, ts.Client(), "PUT", ts.URL+"/api/postmortem", `{"placement":"finalist","final_score":8.5,"worked":["timeboxing"],"next_time_rules":["freeze earlier"]}`, &pm)
	if res.StatusCode != 200 || pm.ProjectName != "war" || pm.Placement != "finalist" {
		t.Fatalf("bad postmortem save %d %+v", res.StatusCode, pm)
	}
	var loaded domain.PostMortem
	res = doJSON(t, ts.Client(), "GET", ts.URL+"/api/postmortem", "", &loaded)
	if res.StatusCode != 200 || loaded.Placement != "finalist" || loaded.Broke == nil || loaded.JudgeFeedback == nil {
		t.Fatalf("bad postmortem load %d %+v", res.StatusCode, loaded)
	}
}
