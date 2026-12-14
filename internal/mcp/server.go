package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"hackafarm/internal/domain"
	"hackafarm/internal/engine"
	"hackafarm/internal/exporter"
	"hackafarm/internal/learn"
	"hackafarm/internal/preflight"
	"hackafarm/internal/recon"
	"hackafarm/internal/store"
)

const ProtocolVersion = "2024-11-05"

type Server struct {
	store *store.Store
	mu    sync.Mutex
}

func New(st *store.Store) *Server { return &Server{store: st} }

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type response struct {
	JSONRPC string    `json:"jsonrpc"`
	ID      any       `json:"id,omitempty"`
	Result  any       `json:"result,omitempty"`
	Error   *rpcError `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (s *Server) ServeStdio(ctx context.Context, in io.Reader, out io.Writer) error {
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
	enc := json.NewEncoder(out)
	for sc.Scan() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		var req request
		if err := json.Unmarshal(line, &req); err != nil {
			_ = enc.Encode(response{JSONRPC: "2.0", Error: &rpcError{Code: -32700, Message: err.Error()}})
			continue
		}
		res := s.handle(ctx, req)
		if res != nil {
			if err := enc.Encode(res); err != nil {
				return err
			}
		}
	}
	return sc.Err()
}

func (s *Server) HTTPHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/mcp", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		res := s.handle(r.Context(), req)
		if res == nil {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(res)
	})
	return mux
}

func (s *Server) handle(ctx context.Context, req request) *response {
	res, err := s.dispatch(ctx, req)
	if err != nil {
		return &response{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32603, Message: err.Error()}}
	}
	if req.ID == nil {
		return nil
	}
	return &response{JSONRPC: "2.0", ID: req.ID, Result: res}
}

func (s *Server) dispatch(ctx context.Context, req request) (any, error) {
	switch req.Method {
	case "initialize":
		return map[string]any{"protocolVersion": ProtocolVersion, "capabilities": map[string]any{"tools": map[string]any{}, "resources": map[string]any{}}, "serverInfo": map[string]any{"name": "hackafarm", "version": "0.1.0"}}, nil
	case "notifications/initialized":
		return nil, nil
	case "ping":
		return map[string]any{}, nil
	case "tools/list":
		return map[string]any{"tools": toolList()}, nil
	case "resources/list":
		return map[string]any{"resources": resourceList()}, nil
	case "resources/read":
		return s.readResource(req.Params)
	case "tools/call":
		return s.callTool(ctx, req.Params)
	default:
		return nil, fmt.Errorf("method not found: %s", req.Method)
	}
}

func toolList() []map[string]any {
	obj := func(required ...string) map[string]any {
		if required == nil {
			required = []string{}
		}
		return map[string]any{"type": "object", "properties": map[string]any{}, "required": required}
	}
	schema := func(props map[string]any, required ...string) map[string]any {
		m := obj(required...)
		m["properties"] = props
		return m
	}
	str := func(desc string) map[string]any { return map[string]any{"type": "string", "description": desc} }
	num := func(desc string) map[string]any { return map[string]any{"type": "number", "description": desc} }
	return []map[string]any{
		{"name": "hackafarm_get_context", "description": "Read full hackathon state plus computed status", "inputSchema": obj()},
		{"name": "hackafarm_set_phase", "description": "Set current lifecycle phase", "inputSchema": schema(map[string]any{"phase": str("recon, ideate, blueprint, build, polish, package or judge")}, "phase")},
		{"name": "hackafarm_update_config", "description": "Update deployment, repository, video and team member config fields", "inputSchema": schema(map[string]any{"deploy_url": str("deployment URL"), "demo_mode_path": str("demo mode path"), "repo_url": str("repository URL"), "video_path": str("demo video path"), "members": map[string]any{"type": "array"}})},
		{"name": "hackafarm_save_brief", "description": "Validate and save brief.json", "inputSchema": schema(map[string]any{"brief": map[string]any{"type": "object"}}, "brief")},
		{"name": "hackafarm_save_market_intel", "description": "Save researched past winners, competitors, winning angles, pain stats and sources into brief.json", "inputSchema": schema(map[string]any{"market_intel": map[string]any{"type": "object"}}, "market_intel")},
		{"name": "hackafarm_ingest_url", "description": "Fetch and clean a hackathon rules/prizes URL into .hackafarm/recon-source.md", "inputSchema": schema(map[string]any{"url": str("public hackathon URL")}, "url")},
		{"name": "hackafarm_add_idea", "description": "Add an idea and score it deterministically", "inputSchema": schema(map[string]any{"id": str("stable idea id"), "title": str("idea title"), "one_liner": str("one sentence pitch"), "magic_moment": str("judge-visible wow moment"), "feasibility": num("0-10"), "demo_impact": num("0-10"), "risk_score": num("0-10"), "rubric_scores": map[string]any{"type": "object"}}, "title")},
		{"name": "hackafarm_select_idea", "description": "Select winning idea", "inputSchema": schema(map[string]any{"id": str("idea id")}, "id")},
		{"name": "hackafarm_freeze_blueprint", "description": "Freeze blueprint after saving optional updates", "inputSchema": schema(map[string]any{"blueprint": map[string]any{"type": "object"}})},
		{"name": "hackafarm_upsert_task", "description": "Create or update task", "inputSchema": schema(map[string]any{"id": str("task id"), "title": str("title"), "phase": str("phase"), "status": str("todo, in_progress, blocked or done"), "owner": str("owner"), "priority": num("1-3")}, "id")},
		{"name": "hackafarm_log_decision", "description": "Append architecture/scope decision", "inputSchema": schema(map[string]any{"author": str("author"), "decision": str("decision"), "rationale": str("rationale")}, "decision")},
		{"name": "hackafarm_run_preflight", "description": "Run deterministic preflight checks", "inputSchema": schema(map[string]any{"member": str("optional team member id")})},
		{"name": "hackafarm_save_submission", "description": "Save submission.json", "inputSchema": schema(map[string]any{"submission": map[string]any{"type": "object"}}, "submission")},
		{"name": "hackafarm_record_judge_report", "description": "Append adversarial judge report", "inputSchema": schema(map[string]any{"estimated_total": num("estimated total"), "summary": str("summary"), "personas": map[string]any{"type": "array"}}, "estimated_total")},
		{"name": "hackafarm_export_submission", "description": "Generate README, Devpost, DoraHacks and HyperFrames submission exports", "inputSchema": schema(map[string]any{"format": str("all, readme, devpost, dorahacks or hyperframes"), "write": map[string]any{"type": "boolean"}, "out_dir": str("optional output directory")})},
		{"name": "hackafarm_scaffold_hyperframes", "description": "Generate a render-ready HyperFrames HTML video composition from submission pitch segments", "inputSchema": schema(map[string]any{"out_dir": str("optional output directory")})},
		{"name": "hackafarm_record_postmortem", "description": "Record post-hackathon post-mortem learning journal", "inputSchema": schema(map[string]any{"placement": str("placement"), "final_score": num("final score"), "worked": map[string]any{"type": "array"}, "broke": map[string]any{"type": "array"}, "judge_feedback": map[string]any{"type": "array"}, "next_time_rules": map[string]any{"type": "array"}, "no_global": map[string]any{"type": "boolean"}})},
	}
}

func resourceList() []map[string]any {
	out := []map[string]any{}
	for _, x := range []struct{ uri, name string }{
		{"hackafarm://state", "Full state"}, {"hackafarm://config", "Config"}, {"hackafarm://brief", "Brief"}, {"hackafarm://blueprint", "Blueprint"}, {"hackafarm://tasks", "Tasks"}, {"hackafarm://submission", "Submission"},
	} {
		out = append(out, map[string]any{"uri": x.uri, "name": x.name, "mimeType": "application/json"})
	}
	return out
}

func (s *Server) readResource(raw json.RawMessage) (any, error) {
	var p struct {
		URI string `json:"uri"`
	}
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, err
	}
	st, err := s.store.LoadAll()
	if err != nil {
		return nil, err
	}
	var v any
	switch p.URI {
	case "hackafarm://state":
		v = st
	case "hackafarm://config":
		v = st.Config
	case "hackafarm://brief":
		v = st.Brief
	case "hackafarm://blueprint":
		v = st.Blueprint
	case "hackafarm://tasks":
		v = st.Tasks
	case "hackafarm://submission":
		v = st.Submission
	default:
		return nil, fmt.Errorf("unknown resource %s", p.URI)
	}
	b, _ := json.MarshalIndent(v, "", "  ")
	return map[string]any{"contents": []map[string]any{{"uri": p.URI, "mimeType": "application/json", "text": string(b)}}}, nil
}

func toolText(v any) (map[string]any, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, err
	}
	return map[string]any{"content": []map[string]any{{"type": "text", "text": string(b)}}}, nil
}

func (s *Server) callTool(ctx context.Context, raw json.RawMessage) (any, error) {
	var p struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, err
	}
	if len(p.Arguments) == 0 {
		p.Arguments = []byte(`{}`)
	}
	mutation := map[string]bool{"hackafarm_set_phase": true, "hackafarm_update_config": true, "hackafarm_save_brief": true, "hackafarm_save_market_intel": true, "hackafarm_ingest_url": true, "hackafarm_add_idea": true, "hackafarm_select_idea": true, "hackafarm_freeze_blueprint": true, "hackafarm_upsert_task": true, "hackafarm_log_decision": true, "hackafarm_save_submission": true, "hackafarm_record_judge_report": true, "hackafarm_export_submission": true, "hackafarm_scaffold_hyperframes": true, "hackafarm_record_postmortem": true}[p.Name]
	if mutation {
		s.mu.Lock()
		defer s.mu.Unlock()
	}
	switch p.Name {
	case "hackafarm_get_context":
		st, err := s.store.LoadAll()
		if err != nil {
			return nil, err
		}
		return toolText(map[string]any{"state": st, "status": engine.ComputeStatus(st, time.Now())})
	case "hackafarm_set_phase":
		var a struct {
			Phase string `json:"phase"`
		}
		if err := json.Unmarshal(p.Arguments, &a); err != nil {
			return nil, err
		}
		if !domain.ValidPhase(a.Phase) {
			return nil, fmt.Errorf("invalid phase %q", a.Phase)
		}
		cfg, err := s.store.LoadConfig()
		if err != nil {
			return nil, err
		}
		cfg.CurrentPhase = a.Phase
		if err := s.store.SaveConfig(cfg); err != nil {
			return nil, err
		}
		return toolText(cfg)
	case "hackafarm_update_config":
		var a struct {
			DeployURL    *string          `json:"deploy_url"`
			DemoModePath *string          `json:"demo_mode_path"`
			RepoURL      *string          `json:"repo_url"`
			VideoPath    *string          `json:"video_path"`
			Members      *[]domain.Member `json:"members"`
		}
		if err := json.Unmarshal(p.Arguments, &a); err != nil {
			return nil, err
		}
		cfg, err := s.store.LoadConfig()
		if err != nil {
			return nil, err
		}
		if a.DeployURL != nil {
			cfg.DeployURL = *a.DeployURL
		}
		if a.DemoModePath != nil {
			cfg.DemoModePath = *a.DemoModePath
		}
		if a.RepoURL != nil {
			cfg.RepoURL = *a.RepoURL
		}
		if a.VideoPath != nil {
			cfg.VideoPath = *a.VideoPath
		}
		if a.Members != nil {
			cfg.Members = *a.Members
		}
		if err := s.store.SaveConfig(cfg); err != nil {
			return nil, err
		}
		return toolText(cfg)
	case "hackafarm_save_brief":
		var a struct {
			Brief domain.Brief `json:"brief"`
		}
		if err := json.Unmarshal(p.Arguments, &a); err != nil {
			return nil, err
		}
		if a.Brief.MaxVideoSeconds == 0 {
			a.Brief.MaxVideoSeconds = 180
		}
		if err := s.store.SaveBrief(a.Brief); err != nil {
			return nil, err
		}
		return toolText(a.Brief)
	case "hackafarm_save_market_intel":
		var a struct {
			MarketIntel domain.MarketIntel `json:"market_intel"`
		}
		if err := json.Unmarshal(p.Arguments, &a); err != nil {
			return nil, err
		}
		brief, err := s.store.LoadBrief()
		if err != nil {
			return nil, err
		}
		a.MarketIntel.Normalize()
		brief.MarketIntel = a.MarketIntel
		if err := s.store.SaveBrief(brief); err != nil {
			return nil, err
		}
		return toolText(brief.MarketIntel)
	case "hackafarm_ingest_url":
		var a struct {
			URL string `json:"url"`
		}
		if err := json.Unmarshal(p.Arguments, &a); err != nil {
			return nil, err
		}
		snap, err := recon.IngestURL(s.store.Root, a.URL, nil)
		if err != nil {
			return nil, err
		}
		if brief, err := s.store.LoadBrief(); err == nil && brief.SubmissionURL == "" {
			brief.SubmissionURL = snap.URL
			_ = s.store.SaveBrief(brief)
		}
		return toolText(snap)
	case "hackafarm_add_idea":
		return s.addIdea(p.Arguments)
	case "hackafarm_select_idea":
		var a struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(p.Arguments, &a); err != nil {
			return nil, err
		}
		ideas, err := s.store.LoadIdeas()
		if err != nil {
			return nil, err
		}
		found := false
		for i := range ideas.Ideas {
			ideas.Ideas[i].Selected = ideas.Ideas[i].ID == a.ID
			found = found || ideas.Ideas[i].Selected
		}
		if !found {
			return nil, fmt.Errorf("idea %q not found", a.ID)
		}
		if err := s.store.SaveIdeas(ideas); err != nil {
			return nil, err
		}
		return toolText(ideas)
	case "hackafarm_freeze_blueprint":
		var a struct {
			Blueprint *domain.Blueprint `json:"blueprint"`
		}
		_ = json.Unmarshal(p.Arguments, &a)
		bp, err := s.store.LoadBlueprint()
		if err != nil {
			return nil, err
		}
		if a.Blueprint != nil {
			bp = *a.Blueprint
		}
		bp.Frozen = true
		for i := range bp.Contracts {
			bp.Contracts[i].Frozen = true
		}
		if err := s.store.SaveBlueprint(bp); err != nil {
			return nil, err
		}
		return toolText(bp)
	case "hackafarm_upsert_task":
		return s.upsertTask(p.Arguments)
	case "hackafarm_log_decision":
		var a domain.Decision
		if err := json.Unmarshal(p.Arguments, &a); err != nil {
			return nil, err
		}
		if a.Timestamp.IsZero() {
			a.Timestamp = time.Now().UTC()
		}
		bp, err := s.store.LoadBlueprint()
		if err != nil {
			return nil, err
		}
		bp.Decisions = append(bp.Decisions, a)
		if err := s.store.SaveBlueprint(bp); err != nil {
			return nil, err
		}
		return toolText(bp)
	case "hackafarm_run_preflight":
		var a struct {
			Member string `json:"member"`
		}
		_ = json.Unmarshal(p.Arguments, &a)
		st, err := s.store.LoadAll()
		if err != nil {
			return nil, err
		}
		rep := preflight.Run(s.store.Root, st, preflight.Options{Member: a.Member})
		return toolText(rep)
	case "hackafarm_save_submission":
		var a struct {
			Submission domain.Submission `json:"submission"`
		}
		if err := json.Unmarshal(p.Arguments, &a); err != nil {
			return nil, err
		}
		if err := s.store.SaveSubmission(a.Submission); err != nil {
			return nil, err
		}
		return toolText(a.Submission)
	case "hackafarm_record_judge_report":
		var a domain.JudgeReport
		if err := json.Unmarshal(p.Arguments, &a); err != nil {
			return nil, err
		}
		if a.EvaluatedAt.IsZero() {
			a.EvaluatedAt = time.Now().UTC()
		}
		sub, err := s.store.LoadSubmission()
		if err != nil {
			return nil, err
		}
		sub.JudgeReports = append(sub.JudgeReports, a)
		if err := s.store.SaveSubmission(sub); err != nil {
			return nil, err
		}
		return toolText(sub)

	case "hackafarm_export_submission":
		var a struct {
			Format string `json:"format"`
			Write  bool   `json:"write"`
			OutDir string `json:"out_dir"`
		}
		_ = json.Unmarshal(p.Arguments, &a)
		if a.Format == "" {
			a.Format = "all"
		}
		st, err := s.store.LoadAll()
		if err != nil {
			return nil, err
		}
		files, err := exporter.Export(st, a.Format)
		if err != nil {
			return nil, err
		}
		written := []string{}
		if a.Write {
			outDir := a.OutDir
			if outDir == "" {
				outDir = filepath.Join(s.store.Dir(), "exports")
			} else if !filepath.IsAbs(outDir) {
				outDir = filepath.Join(s.store.Root, outDir)
			}
			written, err = exporter.WriteFiles(outDir, files)
			if err != nil {
				return nil, err
			}
		}
		return toolText(map[string]any{"files": files, "written": written})
	case "hackafarm_scaffold_hyperframes":
		var a struct {
			OutDir string `json:"out_dir"`
		}
		_ = json.Unmarshal(p.Arguments, &a)
		st, err := s.store.LoadAll()
		if err != nil {
			return nil, err
		}
		outDir := a.OutDir
		if outDir == "" {
			outDir = filepath.Join(s.store.Dir(), "exports", "hyperframes-video")
		} else if !filepath.IsAbs(outDir) {
			outDir = filepath.Join(s.store.Root, outDir)
		}
		written, err := exporter.ScaffoldHyperFrames(st, outDir)
		if err != nil {
			return nil, err
		}
		return toolText(map[string]any{"written": written, "dir": outDir})
	case "hackafarm_record_postmortem":
		var a domain.PostMortem
		if err := json.Unmarshal(p.Arguments, &a); err != nil {
			return nil, err
		}
		var opts struct {
			NoGlobal bool `json:"no_global"`
		}
		_ = json.Unmarshal(p.Arguments, &opts)
		cfg, err := s.store.LoadConfig()
		if err != nil {
			return nil, err
		}
		if a.HackathonName == "" {
			a.HackathonName = cfg.HackathonName
		}
		if a.ProjectName == "" {
			a.ProjectName = cfg.ProjectName
		}
		if a.Mode == "" {
			a.Mode = cfg.Mode
		}
		if a.Preset == "" {
			a.Preset = cfg.Preset
		}
		pm, err := learn.Save(s.store.Root, "", a, opts.NoGlobal)
		if err != nil {
			return nil, err
		}
		return toolText(pm)
	default:
		return nil, fmt.Errorf("unknown tool %s", p.Name)
	}
}

func (s *Server) addIdea(raw json.RawMessage) (any, error) {
	var idea domain.Idea
	if err := json.Unmarshal(raw, &idea); err != nil {
		return nil, err
	}
	if idea.ID == "" {
		idea.ID = fmt.Sprintf("idea-%d", time.Now().UnixNano())
	}
	if idea.RubricScores == nil {
		idea.RubricScores = map[string]float64{}
	}
	brief, err := s.store.LoadBrief()
	if err != nil {
		return nil, err
	}
	ideas, err := s.store.LoadIdeas()
	if err != nil {
		return nil, err
	}
	idea.WeightedTotal = engine.ScoreIdea(idea, brief)
	replaced := false
	for i := range ideas.Ideas {
		if ideas.Ideas[i].ID == idea.ID {
			ideas.Ideas[i] = idea
			replaced = true
			break
		}
	}
	if !replaced {
		ideas.Ideas = append(ideas.Ideas, idea)
	}
	if err := s.store.SaveIdeas(ideas); err != nil {
		return nil, err
	}
	return toolText(idea)
}

func (s *Server) upsertTask(raw json.RawMessage) (any, error) {
	var in domain.Task
	if err := json.Unmarshal(raw, &in); err != nil {
		return nil, err
	}
	if in.ID == "" {
		return nil, fmt.Errorf("task id required")
	}
	if in.Status == "" {
		in.Status = "todo"
	}
	tasks, err := s.store.LoadTasks()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	in.UpdatedAt = now
	found := false
	for i := range tasks.Tasks {
		if tasks.Tasks[i].ID == in.ID {
			if in.Title == "" {
				in.Title = tasks.Tasks[i].Title
			}
			if in.Phase == "" {
				in.Phase = tasks.Tasks[i].Phase
			}
			if in.Owner == "" {
				in.Owner = tasks.Tasks[i].Owner
			}
			if in.Notes == "" {
				in.Notes = tasks.Tasks[i].Notes
			}
			if in.OwnedPaths == nil {
				in.OwnedPaths = tasks.Tasks[i].OwnedPaths
			}
			if in.Priority == 0 {
				in.Priority = tasks.Tasks[i].Priority
			}
			if in.CreatedAt.IsZero() {
				in.CreatedAt = tasks.Tasks[i].CreatedAt
			}
			tasks.Tasks[i] = in
			found = true
			break
		}
	}
	if !found {
		if in.Priority == 0 {
			in.Priority = 2
		}
		in.CreatedAt = now
		tasks.Tasks = append(tasks.Tasks, in)
	}
	if err := s.store.SaveTasks(tasks); err != nil {
		return nil, err
	}
	return toolText(in)
}

func ServeHTTP(ctx context.Context, st *store.Store, addr string) error {
	srv := &http.Server{Addr: addr, Handler: New(st).HTTPHandler()}
	go func() { <-ctx.Done(); _ = srv.Shutdown(context.Background()) }()
	err := srv.ListenAndServe()
	if err == http.ErrServerClosed {
		return nil
	}
	return err
}

var _ = os.Stdin
