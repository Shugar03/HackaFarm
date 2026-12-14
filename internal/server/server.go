package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"hackafarm/internal/domain"
	"hackafarm/internal/engine"
	"hackafarm/internal/exporter"
	"hackafarm/internal/learn"
	"hackafarm/internal/preflight"
	"hackafarm/internal/recon"
	"hackafarm/internal/store"
	"hackafarm/web"
)

type Server struct {
	store   *store.Store
	host    string
	port    int
	version string
	homeDir string

	mu      sync.Mutex
	clients map[chan []byte]struct{}
	writeMu sync.Mutex
}

func New(st *store.Store, host string, port int, version string) *Server {
	home, _ := os.UserHomeDir()
	return &Server{store: st, host: host, port: port, version: version, homeDir: home, clients: map[chan []byte]struct{}{}}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func decodeJSON(r *http.Request, v any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("invalid JSON body: %w", err)
	}
	return nil
}

func (s *Server) payload(event string) ([]byte, error) {
	st, err := s.store.LoadAll()
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	connected := len(s.clients)
	s.mu.Unlock()
	v := map[string]any{
		"event":     event,
		"timestamp": time.Now().UTC(),
		"state":     st,
		"status":    engine.ComputeStatus(st, time.Now()),
		"server": map[string]any{
			"host":              s.host,
			"port":              s.port,
			"lan_urls":          LANURLs(s.host, s.port),
			"connected_clients": connected,
			"version":           s.version,
		},
	}
	return json.Marshal(v)
}

func sseFrame(payload []byte) []byte {
	out := []byte("event: state\ndata: ")
	out = append(out, payload...)
	out = append(out, '\n', '\n')
	return out
}

// Broadcast sends the freshest state snapshot to every connected SSE client.
func (s *Server) Broadcast(reason string) {
	payload, err := s.payload(reason)
	if err != nil {
		payload = []byte(fmt.Sprintf(`{"event":%q,"error":%q,"timestamp":%q}`, reason, err.Error(), time.Now().UTC()))
	}
	frame := sseFrame(payload)
	s.mu.Lock()
	defer s.mu.Unlock()
	for ch := range s.clients {
		select {
		case ch <- frame:
		default:
		}
	}
}

func (s *Server) StartWatcher(ctx context.Context) {
	events, err := s.store.Watch(ctx)
	if err != nil {
		return
	}
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case _, ok := <-events:
				if !ok {
					return
				}
				s.Broadcast("fs_change")
			}
		}
	}()
}

func (s *Server) mutate(fn func() error, w http.ResponseWriter, result func() (any, error)) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if err := fn(); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	s.Broadcast("api_mutation")
	v, err := result()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/state", s.handleState)
	mux.HandleFunc("GET /api/events", s.handleEvents)
	mux.HandleFunc("PUT /api/config", s.handlePutConfig)
	mux.HandleFunc("POST /api/phase", s.handlePhase)
	mux.HandleFunc("PUT /api/brief", s.handlePutBrief)
	mux.HandleFunc("POST /api/recon/ingest", s.handleReconIngest)
	mux.HandleFunc("POST /api/ideas", s.handlePostIdea)
	mux.HandleFunc("DELETE /api/ideas/{id}", s.handleDeleteIdea)
	mux.HandleFunc("POST /api/ideas/{id}/select", s.handleSelectIdea)
	mux.HandleFunc("PUT /api/blueprint", s.handlePutBlueprint)
	mux.HandleFunc("POST /api/blueprint/freeze", s.handleFreezeBlueprint)
	mux.HandleFunc("POST /api/blueprint/decisions", s.handleDecision)
	mux.HandleFunc("POST /api/tasks", s.handlePostTask)
	mux.HandleFunc("PATCH /api/tasks/{id}", s.handlePatchTask)
	mux.HandleFunc("DELETE /api/tasks/{id}", s.handleDeleteTask)
	mux.HandleFunc("PUT /api/submission", s.handlePutSubmission)
	mux.HandleFunc("POST /api/preflight", s.handlePreflight)
	mux.HandleFunc("POST /api/export", s.handleExport)
	mux.HandleFunc("POST /api/export/hyperframes-scaffold", s.handleHyperFramesScaffold)
	mux.HandleFunc("GET /api/demo-kit", s.handleDemoKit)
	mux.HandleFunc("GET /api/postmortem", s.handleGetPostMortem)
	mux.HandleFunc("PUT /api/postmortem", s.handlePutPostMortem)
	mux.HandleFunc("GET /api/", func(w http.ResponseWriter, r *http.Request) {
		writeErr(w, http.StatusNotFound, errors.New("api endpoint not found"))
	})
	mux.HandleFunc("/", s.handleSPA)
	return mux
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	payload, err := s.payload("state")
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(payload)
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeErr(w, http.StatusInternalServerError, errors.New("streaming unsupported"))
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	ch := make(chan []byte, 16)
	s.mu.Lock()
	s.clients[ch] = struct{}{}
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.clients, ch)
		s.mu.Unlock()
		close(ch)
	}()
	payload, err := s.payload("state")
	if err == nil {
		_, _ = w.Write(sseFrame(payload))
		flusher.Flush()
	}
	heartbeat := time.NewTicker(20 * time.Second)
	defer heartbeat.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case frame := <-ch:
			_, _ = w.Write(frame)
			flusher.Flush()
		case <-heartbeat.C:
			_, _ = w.Write([]byte(": heartbeat\n\n"))
			flusher.Flush()
		}
	}
}

type configPatch struct {
	ProjectName   *string          `json:"project_name"`
	HackathonName *string          `json:"hackathon_name"`
	Mode          *string          `json:"mode"`
	Preset        *string          `json:"preset"`
	CurrentPhase  *string          `json:"current_phase"`
	DeployURL     *string          `json:"deploy_url"`
	DemoModePath  *string          `json:"demo_mode_path"`
	RepoURL       *string          `json:"repo_url"`
	VideoPath     *string          `json:"video_path"`
	Members       *[]domain.Member `json:"members"`
	Deadline      *time.Time       `json:"deadline"`
	DurationHours *float64         `json:"duration_hours"`
}

func (s *Server) handlePutConfig(w http.ResponseWriter, r *http.Request) {
	var patch configPatch
	if err := decodeJSON(r, &patch); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	var saved domain.Config
	s.mutate(func() error {
		cfg, err := s.store.LoadConfig()
		if err != nil {
			return err
		}
		recompute := false
		if patch.ProjectName != nil {
			cfg.ProjectName = *patch.ProjectName
		}
		if patch.HackathonName != nil {
			cfg.HackathonName = *patch.HackathonName
		}
		if patch.Mode != nil {
			if *patch.Mode != "solo" && *patch.Mode != "team" {
				return errors.New("mode must be solo or team")
			}
			cfg.Mode = *patch.Mode
		}
		if patch.Preset != nil {
			cfg.Preset = *patch.Preset
		}
		if patch.CurrentPhase != nil {
			if !domain.ValidPhase(*patch.CurrentPhase) {
				return errors.New("invalid current_phase")
			}
			cfg.CurrentPhase = *patch.CurrentPhase
		}
		if patch.DeployURL != nil {
			cfg.DeployURL = *patch.DeployURL
		}
		if patch.DemoModePath != nil {
			cfg.DemoModePath = *patch.DemoModePath
		}
		if patch.RepoURL != nil {
			cfg.RepoURL = *patch.RepoURL
		}
		if patch.VideoPath != nil {
			cfg.VideoPath = *patch.VideoPath
		}
		if patch.Members != nil {
			cfg.Members = *patch.Members
		}
		if patch.DurationHours != nil {
			cfg.DurationHours = *patch.DurationHours
			recompute = true
		}
		if patch.Deadline != nil {
			cfg.Deadline = patch.Deadline.UTC()
			recompute = true
		}
		if recompute {
			if cfg.DurationHours <= 0 {
				return errors.New("duration_hours must be positive")
			}
			cfg.TimeBlocks, cfg.FeatureFreezeAt, cfg.EarlySubmitAt = engine.BuildTimeBlocks(cfg.DurationHours, cfg.Mode, cfg.Deadline)
		}
		if err := s.store.SaveConfig(cfg); err != nil {
			return err
		}
		saved = cfg
		return nil
	}, w, func() (any, error) { return saved, nil })
}

func (s *Server) handlePhase(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Phase string `json:"phase"`
		Next  bool   `json:"next"`
	}
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	var saved domain.Config
	s.mutate(func() error {
		cfg, err := s.store.LoadConfig()
		if err != nil {
			return err
		}
		phase := in.Phase
		if in.Next {
			phase = domain.NextPhase(cfg.CurrentPhase)
		}
		if !domain.ValidPhase(phase) {
			return errors.New("invalid phase")
		}
		cfg.CurrentPhase = phase
		if err := s.store.SaveConfig(cfg); err != nil {
			return err
		}
		saved = cfg
		return nil
	}, w, func() (any, error) { return saved, nil })
}

func (s *Server) handlePutBrief(w http.ResponseWriter, r *http.Request) {
	var brief domain.Brief
	if err := decodeJSON(r, &brief); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if brief.MaxVideoSeconds == 0 {
		brief.MaxVideoSeconds = 180
	}
	s.mutate(func() error { return s.store.SaveBrief(brief) }, w, func() (any, error) { return brief, nil })
}

func (s *Server) handlePostIdea(w http.ResponseWriter, r *http.Request) {
	var idea domain.Idea
	if err := decodeJSON(r, &idea); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if idea.Title == "" {
		writeErr(w, http.StatusBadRequest, errors.New("idea title required"))
		return
	}
	s.mutate(func() error {
		if idea.ID == "" {
			idea.ID = fmt.Sprintf("idea-%d", time.Now().UnixNano())
		}
		if idea.RubricScores == nil {
			idea.RubricScores = map[string]float64{}
		}
		brief, err := s.store.LoadBrief()
		if err != nil {
			return err
		}
		ideas, err := s.store.LoadIdeas()
		if err != nil {
			return err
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
		return s.store.SaveIdeas(ideas)
	}, w, func() (any, error) { return idea, nil })
}

func (s *Server) handleDeleteIdea(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	s.mutate(func() error {
		ideas, err := s.store.LoadIdeas()
		if err != nil {
			return err
		}
		out := ideas.Ideas[:0]
		found := false
		for _, idea := range ideas.Ideas {
			if idea.ID == id {
				found = true
				continue
			}
			out = append(out, idea)
		}
		if !found {
			return errors.New("idea not found")
		}
		ideas.Ideas = out
		return s.store.SaveIdeas(ideas)
	}, w, func() (any, error) { return map[string]string{"deleted": id}, nil })
}

func (s *Server) handleSelectIdea(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	s.mutate(func() error {
		ideas, err := s.store.LoadIdeas()
		if err != nil {
			return err
		}
		var selected *domain.Idea
		for i := range ideas.Ideas {
			ideas.Ideas[i].Selected = ideas.Ideas[i].ID == id
			if ideas.Ideas[i].Selected {
				selected = &ideas.Ideas[i]
			}
		}
		if selected == nil {
			return errors.New("idea not found")
		}
		if err := s.store.SaveIdeas(ideas); err != nil {
			return err
		}
		bp, err := s.store.LoadBlueprint()
		if err != nil {
			return err
		}
		if !bp.Frozen {
			bp.SelectedIdeaID = selected.ID
			bp.Title = selected.Title
			bp.OneLiner = selected.OneLiner
			bp.MagicMoment = selected.MagicMoment
			if err := s.store.SaveBlueprint(bp); err != nil {
				return err
			}
		}
		return nil
	}, w, func() (any, error) { return map[string]string{"selected": id}, nil })
}

func (s *Server) handlePutBlueprint(w http.ResponseWriter, r *http.Request) {
	var bp domain.Blueprint
	if err := decodeJSON(r, &bp); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	s.mutate(func() error { return s.store.SaveBlueprint(bp) }, w, func() (any, error) { return bp, nil })
}

func (s *Server) handleFreezeBlueprint(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Frozen bool `json:"frozen"`
	}
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	var saved domain.Blueprint
	s.mutate(func() error {
		bp, err := s.store.LoadBlueprint()
		if err != nil {
			return err
		}
		bp.Frozen = in.Frozen
		for i := range bp.Contracts {
			bp.Contracts[i].Frozen = in.Frozen
		}
		if err := s.store.SaveBlueprint(bp); err != nil {
			return err
		}
		saved = bp
		return nil
	}, w, func() (any, error) { return saved, nil })
}

func (s *Server) handleDecision(w http.ResponseWriter, r *http.Request) {
	var d domain.Decision
	if err := decodeJSON(r, &d); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if d.Decision == "" {
		writeErr(w, http.StatusBadRequest, errors.New("decision required"))
		return
	}
	if d.Timestamp.IsZero() {
		d.Timestamp = time.Now().UTC()
	}
	s.mutate(func() error {
		bp, err := s.store.LoadBlueprint()
		if err != nil {
			return err
		}
		bp.Decisions = append(bp.Decisions, d)
		return s.store.SaveBlueprint(bp)
	}, w, func() (any, error) { return d, nil })
}

func validTaskStatus(status string) bool {
	return status == "todo" || status == "in_progress" || status == "blocked" || status == "done"
}

func (s *Server) handlePostTask(w http.ResponseWriter, r *http.Request) {
	var task domain.Task
	if err := decodeJSON(r, &task); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if task.Title == "" {
		writeErr(w, http.StatusBadRequest, errors.New("task title required"))
		return
	}
	s.mutate(func() error {
		if task.ID == "" {
			task.ID = fmt.Sprintf("t-%d", time.Now().UnixNano())
		}
		if task.Status == "" {
			task.Status = "todo"
		}
		if !validTaskStatus(task.Status) {
			return errors.New("invalid task status")
		}
		if task.Priority == 0 {
			task.Priority = 2
		}
		now := time.Now().UTC()
		task.CreatedAt = now
		task.UpdatedAt = now
		tasks, err := s.store.LoadTasks()
		if err != nil {
			return err
		}
		for _, existing := range tasks.Tasks {
			if existing.ID == task.ID {
				return errors.New("task id already exists")
			}
		}
		tasks.Tasks = append(tasks.Tasks, task)
		return s.store.SaveTasks(tasks)
	}, w, func() (any, error) { return task, nil })
}

type taskPatch struct {
	Title      *string   `json:"title"`
	Phase      *string   `json:"phase"`
	Status     *string   `json:"status"`
	Owner      *string   `json:"owner"`
	Priority   *int      `json:"priority"`
	OwnedPaths *[]string `json:"owned_paths"`
	Notes      *string   `json:"notes"`
}

func (s *Server) handlePatchTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var patch taskPatch
	if err := decodeJSON(r, &patch); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	var saved domain.Task
	s.mutate(func() error {
		tasks, err := s.store.LoadTasks()
		if err != nil {
			return err
		}
		for i := range tasks.Tasks {
			if tasks.Tasks[i].ID != id {
				continue
			}
			if patch.Title != nil {
				tasks.Tasks[i].Title = *patch.Title
			}
			if patch.Phase != nil {
				tasks.Tasks[i].Phase = *patch.Phase
			}
			if patch.Status != nil {
				if !validTaskStatus(*patch.Status) {
					return errors.New("invalid task status")
				}
				tasks.Tasks[i].Status = *patch.Status
			}
			if patch.Owner != nil {
				tasks.Tasks[i].Owner = *patch.Owner
			}
			if patch.Priority != nil {
				tasks.Tasks[i].Priority = *patch.Priority
			}
			if patch.OwnedPaths != nil {
				tasks.Tasks[i].OwnedPaths = *patch.OwnedPaths
			}
			if patch.Notes != nil {
				tasks.Tasks[i].Notes = *patch.Notes
			}
			tasks.Tasks[i].UpdatedAt = time.Now().UTC()
			saved = tasks.Tasks[i]
			return s.store.SaveTasks(tasks)
		}
		return errors.New("task not found")
	}, w, func() (any, error) { return saved, nil })
}

func (s *Server) handleDeleteTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	s.mutate(func() error {
		tasks, err := s.store.LoadTasks()
		if err != nil {
			return err
		}
		out := tasks.Tasks[:0]
		found := false
		for _, task := range tasks.Tasks {
			if task.ID == id {
				found = true
				continue
			}
			out = append(out, task)
		}
		if !found {
			return errors.New("task not found")
		}
		tasks.Tasks = out
		return s.store.SaveTasks(tasks)
	}, w, func() (any, error) { return map[string]string{"deleted": id}, nil })
}

func (s *Server) handlePutSubmission(w http.ResponseWriter, r *http.Request) {
	var sub domain.Submission
	if err := decodeJSON(r, &sub); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	s.mutate(func() error { return s.store.SaveSubmission(sub) }, w, func() (any, error) { return sub, nil })
}

func (s *Server) handlePreflight(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Member string `json:"member"`
	}
	if r.Body != nil && r.ContentLength != 0 {
		if err := decodeJSON(r, &in); err != nil && !errors.Is(err, io.EOF) {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
	}
	st, err := s.store.LoadAll()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, preflight.Run(s.store.Root, st, preflight.Options{Member: in.Member}))
}

func (s *Server) handleExport(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Format string `json:"format"`
		Write  bool   `json:"write"`
		OutDir string `json:"out_dir"`
	}
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if in.Format == "" {
		in.Format = "all"
	}
	st, err := s.store.LoadAll()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	files, err := exporter.Export(st, in.Format)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	written := []string{}
	if in.Write {
		outDir := in.OutDir
		if outDir == "" {
			outDir = filepath.Join(s.store.Dir(), "exports")
		} else if !filepath.IsAbs(outDir) {
			outDir = filepath.Join(s.store.Root, outDir)
		}
		written, err = exporter.WriteFiles(outDir, files)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		s.Broadcast("api_mutation")
	}
	writeJSON(w, http.StatusOK, map[string]any{"files": files, "written": written})
}

func (s *Server) handleReconIngest(w http.ResponseWriter, r *http.Request) {
	var in struct {
		URL string `json:"url"`
	}
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	snap, err := recon.IngestURL(s.store.Root, in.URL, nil)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err)
		return
	}
	s.writeMu.Lock()
	if brief, err := s.store.LoadBrief(); err == nil && brief.SubmissionURL == "" {
		brief.SubmissionURL = snap.URL
		_ = s.store.SaveBrief(brief)
	}
	s.writeMu.Unlock()
	s.Broadcast("api_mutation")
	writeJSON(w, http.StatusOK, snap)
}

func (s *Server) handleHyperFramesScaffold(w http.ResponseWriter, r *http.Request) {
	st, err := s.store.LoadAll()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	outDir := filepath.Join(s.store.Dir(), "exports", "hyperframes-video")
	written, err := exporter.ScaffoldHyperFrames(st, outDir)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	s.Broadcast("api_mutation")
	writeJSON(w, http.StatusOK, map[string]any{"dir": outDir, "written": written})
}

func (s *Server) handleDemoKit(w http.ResponseWriter, r *http.Request) {
	lang := r.URL.Query().Get("lang")
	if lang == "" {
		lang = "ts"
	}
	name, code := exporter.DemoKit(lang)
	writeJSON(w, http.StatusOK, map[string]string{"filename": name, "code": code})
}

func (s *Server) handleGetPostMortem(w http.ResponseWriter, r *http.Request) {
	pm, err := learn.LoadProject(s.store.Root)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, pm)
}

func (s *Server) handlePutPostMortem(w http.ResponseWriter, r *http.Request) {
	var pm domain.PostMortem
	if err := decodeJSON(r, &pm); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	var saved domain.PostMortem
	s.mutate(func() error {
		cfg, err := s.store.LoadConfig()
		if err == nil {
			if pm.HackathonName == "" {
				pm.HackathonName = cfg.HackathonName
			}
			if pm.ProjectName == "" {
				pm.ProjectName = cfg.ProjectName
			}
			if pm.Mode == "" {
				pm.Mode = cfg.Mode
			}
			if pm.Preset == "" {
				pm.Preset = cfg.Preset
			}
		}
		saved, err = learn.Save(s.store.Root, s.homeDir, pm, false)
		return err
	}, w, func() (any, error) { return saved, nil })
}

func (s *Server) handleSPA(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		writeErr(w, http.StatusNotFound, errors.New("api endpoint not found"))
		return
	}
	dist, err := web.DistFS()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/")
	if path == "" {
		path = "index.html"
	}
	if _, err := fs.Stat(dist, path); err != nil || strings.HasSuffix(r.URL.Path, "/") {
		path = "index.html"
	}
	b, err := fs.ReadFile(dist, path)
	if err != nil {
		writeErr(w, http.StatusNotFound, err)
		return
	}
	switch {
	case strings.HasSuffix(path, ".html"):
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
	case strings.HasSuffix(path, ".js"):
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	case strings.HasSuffix(path, ".css"):
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
	case strings.HasSuffix(path, ".svg"):
		w.Header().Set("Content-Type", "image/svg+xml")
	case strings.HasSuffix(path, ".woff2"):
		w.Header().Set("Content-Type", "font/woff2")
	case strings.HasSuffix(path, ".woff"):
		w.Header().Set("Content-Type", "font/woff")
	case strings.HasSuffix(path, ".png"):
		w.Header().Set("Content-Type", "image/png")
	case strings.HasSuffix(path, ".jpg"), strings.HasSuffix(path, ".jpeg"):
		w.Header().Set("Content-Type", "image/jpeg")
	case strings.HasSuffix(path, ".ico"):
		w.Header().Set("Content-Type", "image/x-icon")
	}
	_, _ = w.Write(b)
}

func (s *Server) ListenAndServe(ctx context.Context) error {
	s.StartWatcher(ctx)
	addr := fmt.Sprintf("%s:%d", s.host, s.port)
	if s.host == "" {
		addr = fmt.Sprintf(":%d", s.port)
	}
	srv := &http.Server{Addr: addr, Handler: s.Handler()}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()
	err := srv.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func LANURLs(host string, port int) []string {
	if host != "" && host != "0.0.0.0" && host != "::" {
		return nil
	}
	seen := map[string]bool{}
	var urls []string
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return nil
	}
	for _, addr := range addrs {
		var ip net.IP
		switch v := addr.(type) {
		case *net.IPNet:
			ip = v.IP
		case *net.IPAddr:
			ip = v.IP
		}
		if ip == nil || ip.IsLoopback() || ip.To4() == nil {
			continue
		}
		ip4 := ip.String()
		if seen[ip4] {
			continue
		}
		seen[ip4] = true
		urls = append(urls, fmt.Sprintf("http://%s:%d", ip4, port))
	}
	return urls
}
