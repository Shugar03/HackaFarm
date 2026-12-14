package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"hackafarm/internal/agents"
	"hackafarm/internal/domain"
	"hackafarm/internal/engine"
	"hackafarm/internal/exporter"
	"hackafarm/internal/learn"
	mcpserver "hackafarm/internal/mcp"
	"hackafarm/internal/preflight"
	"hackafarm/internal/recon"
	warroom "hackafarm/internal/server"
	"hackafarm/internal/store"
)

var version = "0.1.0"
var dirFlag string
var jsonOut bool

func main() {
	if err := rootCmd().Execute(); err != nil {
		if jsonOut {
			b, _ := json.Marshal(map[string]string{"error": err.Error()})
			fmt.Fprintln(os.Stderr, string(b))
		} else {
			fmt.Fprintln(os.Stderr, "error:", err)
		}
		os.Exit(1)
	}
}

func rootCmd() *cobra.Command {
	root := &cobra.Command{Use: "hackafarm", Short: "Tactical cyberpunk war room for winning hackathons", SilenceUsage: true, SilenceErrors: true}
	root.PersistentFlags().StringVar(&dirFlag, "dir", ".", "project directory containing .hackafarm")
	root.PersistentFlags().BoolVar(&jsonOut, "json", false, "emit stable JSON output")
	root.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		if cmd.Name() == "init" || cmd.Name() == "version" || cmd.Name() == "mcp-config" {
			return nil
		}
		if cmd.Name() == "sync" {
			return nil
		}
		if !store.New(dirFlag).Exists() {
			return fmt.Errorf("no .hackafarm found in %s (run hackafarm init first)", dirFlag)
		}
		return nil
	}
	root.AddCommand(initCmd(), reconCmd(), statusCmd(), phaseCmd(), taskCmd(), ideaCmd(), blueprintCmd(), preflightCmd(), exportCmd(), demoKitCmd(), learnCmd(), guardCmd(), agentsCmd(), mcpCmd(), uiCmd(), versionCmd())
	return root
}

func st() *store.Store { return store.New(dirFlag) }
func emit(cmd *cobra.Command, v any, human func() string) error {
	if jsonOut {
		b, _ := json.MarshalIndent(v, "", "  ")
		fmt.Fprintln(cmd.OutOrStdout(), string(b))
		return nil
	}
	fmt.Fprintln(cmd.OutOrStdout(), human())
	return nil
}
func mustState() (*domain.State, error) { return st().LoadAll() }

func initCmd() *cobra.Command {
	var name, hackathon, mode, preset, deadline, syncTargets string
	var hours float64
	c := &cobra.Command{Use: "init", Short: "Initialize a local-first hackathon war room", RunE: func(cmd *cobra.Command, args []string) error {
		if name == "" {
			name = "hackafarm-project"
		}
		if hackathon == "" {
			hackathon = "Hackathon"
		}
		if mode == "" {
			mode = "solo"
		}
		if preset == "" {
			preset = "mixed"
		}
		if mode != "solo" && mode != "team" {
			return fmt.Errorf("mode must be solo or team")
		}
		if preset != "mixed" && preset != "ai-agents" && preset != "saas" && preset != "web3" {
			return fmt.Errorf("preset must be mixed, ai-agents, saas or web3")
		}
		if hours <= 0 {
			hours = 24
		}
		start := time.Now().UTC()
		end := start.Add(time.Duration(hours * float64(time.Hour)))
		if deadline != "" {
			var err error
			end, err = time.Parse(time.RFC3339, deadline)
			if err != nil {
				return fmt.Errorf("deadline must be RFC3339: %w", err)
			}
			hours = end.Sub(start).Hours()
		}
		blocks, freeze, early := engine.BuildTimeBlocks(hours, mode, end)
		cfg := domain.Config{SchemaVersion: "1.0", ProjectName: name, HackathonName: hackathon, Mode: mode, Preset: preset, CurrentPhase: "recon", StartedAt: start, Deadline: end, DurationHours: hours, FeatureFreezeAt: freeze, EarlySubmitAt: early, Members: []domain.Member{}, TimeBlocks: blocks, DemoModePath: "/?demo=1"}
		brief := engine.DefaultBrief(preset)
		if brief.HardRules == nil {
			brief.HardRules = []domain.HardRule{}
		}
		if brief.Rubric == nil {
			brief.Rubric = []domain.RubricItem{}
		}
		if brief.Bounties == nil {
			brief.Bounties = []domain.Bounty{}
		}
		if brief.Judges == nil {
			brief.Judges = []domain.Judge{}
		}
		bp := domain.Blueprint{VerticalSlice: []string{}, OutOfScope: []string{}, Stack: []string{}, Contracts: []domain.Contract{}, Decisions: []domain.Decision{}}
		sub := domain.Submission{PitchSegments: engine.DefaultPitchSegments(preset), QA: []domain.QA{}, JudgeReports: []domain.JudgeReport{}}
		if err := st().Init(cfg, brief, domain.IdeasFile{Ideas: []domain.Idea{}}, bp, engine.DefaultTasks(mode), sub); err != nil {
			return err
		}
		synced := []string{}
		if syncTargets != "" {
			var err error
			synced, err = agents.Sync(dirFlag, strings.Split(syncTargets, ","), true)
			if err != nil {
				return err
			}
		}
		out := map[string]any{"config": cfg, "initialized": true, "synced_files": synced}
		return emit(cmd, out, func() string {
			return fmt.Sprintf("[HACKAFARM // ONLINE] %s\nDeadline: %s\nFeature freeze: %s\nPhase: recon", name, end.Format(time.RFC3339), freeze.Format(time.RFC3339))
		})
	}}
	c.Flags().StringVar(&name, "name", "", "project name")
	c.Flags().StringVar(&hackathon, "hackathon", "", "hackathon name")
	c.Flags().StringVar(&mode, "mode", "solo", "solo or team")
	c.Flags().StringVar(&preset, "preset", "mixed", "mixed, ai-agents, saas or web3")
	c.Flags().Float64Var(&hours, "hours", 24, "duration in hours")
	c.Flags().StringVar(&deadline, "deadline", "", "RFC3339 deadline (overrides hours)")
	c.Flags().StringVar(&syncTargets, "sync-agents", "", "comma-separated agent targets to sync")
	return c
}

func statusCmd() *cobra.Command {
	return &cobra.Command{Use: "status", Short: "Show tactical hackathon status", RunE: func(cmd *cobra.Command, args []string) error {
		s, err := mustState()
		if err != nil {
			return err
		}
		x := engine.ComputeStatus(s, time.Now())
		return emit(cmd, x, func() string {
			blk := "none"
			if x.ActiveBlock != nil {
				blk = x.ActiveBlock.Label
			}
			return fmt.Sprintf("[HACKAFARM // STATUS] %s // %s\nphase=%s block=%s remaining=%s progress=%.1f%%\nfreeze=%v early-submit=%v overdue=%v\nnext: %s", s.Config.ProjectName, s.Config.HackathonName, s.Config.CurrentPhase, blk, x.RemainingHuman, x.ProgressPercent, x.IsFeatureFreeze, x.IsEarlySubmitWindow, x.IsOverdue, x.NextAction)
		})
	}}
}

func phaseCmd() *cobra.Command {
	c := &cobra.Command{Use: "phase", Short: "Inspect or change lifecycle phase"}
	next := &cobra.Command{Use: "next", RunE: func(cmd *cobra.Command, args []string) error {
		return setPhase(domain.NextPhase(loadCfg().CurrentPhase), cmd)
	}}
	set := &cobra.Command{Use: "set <phase>", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error { return setPhase(args[0], cmd) }}
	c.AddCommand(next, set)
	return c
}
func loadCfg() domain.Config { c, _ := st().LoadConfig(); return c }
func setPhase(p string, cmd *cobra.Command) error {
	if !domain.ValidPhase(p) {
		return fmt.Errorf("invalid phase %q", p)
	}
	cfg, err := st().LoadConfig()
	if err != nil {
		return err
	}
	cfg.CurrentPhase = p
	if err := st().SaveConfig(cfg); err != nil {
		return err
	}
	return emit(cmd, cfg, func() string { return "phase set to " + p })
}

func taskCmd() *cobra.Command {
	c := &cobra.Command{Use: "task", Short: "Manage tasks"}
	var title, phase, owner, notes, id, status string
	var priority int
	add := &cobra.Command{Use: "add", RunE: func(cmd *cobra.Command, args []string) error {
		if title == "" {
			return fmt.Errorf("--title required")
		}
		if id == "" {
			id = fmt.Sprintf("t-%d", time.Now().UnixNano())
		}
		if phase == "" {
			phase = loadCfg().CurrentPhase
		}
		if priority == 0 {
			priority = 2
		}
		return upsertTask(cmd, domain.Task{ID: id, Title: title, Phase: phase, Status: "todo", Owner: owner, Priority: priority, Notes: notes})
	}}
	list := &cobra.Command{Use: "list", RunE: func(cmd *cobra.Command, args []string) error {
		t, err := st().LoadTasks()
		if err != nil {
			return err
		}
		return emit(cmd, t, func() string {
			lines := []string{}
			for _, x := range t.Tasks {
				lines = append(lines, fmt.Sprintf("%s [%s] p%d %s", x.ID, x.Status, x.Priority, x.Title))
			}
			return strings.Join(lines, "\n")
		})
	}}
	up := &cobra.Command{Use: "update", RunE: func(cmd *cobra.Command, args []string) error {
		if id == "" {
			return fmt.Errorf("--id required")
		}
		return upsertTask(cmd, domain.Task{ID: id, Title: title, Phase: phase, Status: status, Owner: owner, Priority: priority, Notes: notes})
	}}
	done := &cobra.Command{Use: "done", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		return upsertTask(cmd, domain.Task{ID: args[0], Status: "done"})
	}}
	for _, x := range []*cobra.Command{add, up} {
		x.Flags().StringVar(&id, "id", "", "task id")
		x.Flags().StringVar(&title, "title", "", "title")
		x.Flags().StringVar(&phase, "phase", "", "phase")
		x.Flags().StringVar(&owner, "owner", "", "owner")
		x.Flags().StringVar(&notes, "notes", "", "notes")
		x.Flags().IntVar(&priority, "priority", 0, "priority 1-3")
	}
	up.Flags().StringVar(&status, "status", "", "status")
	c.AddCommand(add, list, up, done)
	return c
}
func upsertTask(cmd *cobra.Command, in domain.Task) error {
	t, err := st().LoadTasks()
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	in.UpdatedAt = now
	if in.Status == "" {
		in.Status = "todo"
	}
	found := false
	for i := range t.Tasks {
		if t.Tasks[i].ID == in.ID {
			old := t.Tasks[i]
			if in.Title == "" {
				in.Title = old.Title
			}
			if in.Phase == "" {
				in.Phase = old.Phase
			}
			if in.Owner == "" {
				in.Owner = old.Owner
			}
			if in.Priority == 0 {
				in.Priority = old.Priority
			}
			if in.Notes == "" {
				in.Notes = old.Notes
			}
			in.CreatedAt = old.CreatedAt
			in.OwnedPaths = old.OwnedPaths
			t.Tasks[i] = in
			found = true
		}
	}
	if !found {
		if in.Priority == 0 {
			in.Priority = 2
		}
		in.CreatedAt = now
		t.Tasks = append(t.Tasks, in)
	}
	if err := st().SaveTasks(t); err != nil {
		return err
	}
	return emit(cmd, in, func() string { return "task saved: " + in.ID })
}

func ideaCmd() *cobra.Command {
	c := &cobra.Command{Use: "idea", Short: "Generate-score-select ideas"}
	var id, title, one, magic, rubricKV string
	var feas, impact, risk float64
	add := &cobra.Command{Use: "add", RunE: func(cmd *cobra.Command, args []string) error {
		if title == "" {
			return fmt.Errorf("--title required")
		}
		if id == "" {
			id = fmt.Sprintf("idea-%d", time.Now().UnixNano())
		}
		brief, _ := st().LoadBrief()
		ideas, err := st().LoadIdeas()
		if err != nil {
			return err
		}
		scores := map[string]float64{}
		if rubricKV != "" {
			for _, part := range strings.Split(rubricKV, ",") {
				kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
				if len(kv) == 2 {
					if v, err := strconv.ParseFloat(strings.TrimSpace(kv[1]), 64); err == nil {
						scores[strings.TrimSpace(kv[0])] = v
					}
				}
			}
		}
		x := domain.Idea{ID: id, Title: title, OneLiner: one, MagicMoment: magic, Feasibility: feas, DemoImpact: impact, RiskScore: risk, RubricScores: scores}
		x.WeightedTotal = engine.ScoreIdea(x, brief)
		ideas.Ideas = append(ideas.Ideas, x)
		if err := st().SaveIdeas(ideas); err != nil {
			return err
		}
		return emit(cmd, x, func() string { return fmt.Sprintf("idea %s score %.2f", x.ID, x.WeightedTotal) })
	}}
	list := &cobra.Command{Use: "list", RunE: func(cmd *cobra.Command, args []string) error {
		x, err := st().LoadIdeas()
		if err != nil {
			return err
		}
		return emit(cmd, x, func() string {
			o := []string{}
			for _, i := range x.Ideas {
				o = append(o, fmt.Sprintf("%s %.2f %s", i.ID, i.WeightedTotal, i.Title))
			}
			return strings.Join(o, "\n")
		})
	}}
	score := &cobra.Command{Use: "score", RunE: func(cmd *cobra.Command, args []string) error {
		ideas, err := st().LoadIdeas()
		if err != nil {
			return err
		}
		brief, _ := st().LoadBrief()
		for i := range ideas.Ideas {
			ideas.Ideas[i].WeightedTotal = engine.ScoreIdea(ideas.Ideas[i], brief)
		}
		if err := st().SaveIdeas(ideas); err != nil {
			return err
		}
		return emit(cmd, ideas, func() string { return "ideas rescored" })
	}}
	sel := &cobra.Command{Use: "select <id>", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		ideas, err := st().LoadIdeas()
		if err != nil {
			return err
		}
		ok := false
		for i := range ideas.Ideas {
			ideas.Ideas[i].Selected = ideas.Ideas[i].ID == args[0]
			ok = ok || ideas.Ideas[i].Selected
		}
		if !ok {
			return fmt.Errorf("idea not found")
		}
		if err := st().SaveIdeas(ideas); err != nil {
			return err
		}
		return emit(cmd, ideas, func() string { return "idea selected: " + args[0] })
	}}
	add.Flags().StringVar(&id, "id", "", "id")
	add.Flags().StringVar(&title, "title", "", "title")
	add.Flags().StringVar(&one, "one-liner", "", "one liner")
	add.Flags().StringVar(&magic, "magic-moment", "", "magic moment")
	add.Flags().Float64Var(&feas, "feasibility", 5, "0-10")
	add.Flags().Float64Var(&impact, "demo-impact", 5, "0-10")
	add.Flags().Float64Var(&risk, "risk", 5, "0-10")
	add.Flags().StringVar(&rubricKV, "rubric", "", "comma-separated criterion=score pairs (e.g. innovation=9,execution=8)")
	c.AddCommand(add, list, score, sel)
	return c
}

func blueprintCmd() *cobra.Command {
	c := &cobra.Command{Use: "blueprint", Short: "Inspect and freeze blueprint"}
	show := &cobra.Command{Use: "show", RunE: func(cmd *cobra.Command, args []string) error {
		x, err := st().LoadBlueprint()
		if err != nil {
			return err
		}
		return emit(cmd, x, func() string {
			return fmt.Sprintf("frozen=%v slice=%d contracts=%d", x.Frozen, len(x.VerticalSlice), len(x.Contracts))
		})
	}}
	freeze := &cobra.Command{Use: "freeze", RunE: func(cmd *cobra.Command, args []string) error {
		x, err := st().LoadBlueprint()
		if err != nil {
			return err
		}
		x.Frozen = true
		for i := range x.Contracts {
			x.Contracts[i].Frozen = true
		}
		if err := st().SaveBlueprint(x); err != nil {
			return err
		}
		return emit(cmd, x, func() string { return "blueprint frozen" })
	}}
	var name, method, path, req, res, owner string
	contract := &cobra.Command{Use: "add-contract", RunE: func(cmd *cobra.Command, args []string) error {
		x, err := st().LoadBlueprint()
		if err != nil {
			return err
		}
		x.Contracts = append(x.Contracts, domain.Contract{Name: name, Method: method, Path: path, Request: req, Response: res, Owner: owner})
		if err := st().SaveBlueprint(x); err != nil {
			return err
		}
		return emit(cmd, x, func() string { return "contract added" })
	}}
	contract.Flags().StringVar(&name, "name", "", "name")
	contract.Flags().StringVar(&method, "method", "GET", "method")
	contract.Flags().StringVar(&path, "path", "", "path")
	contract.Flags().StringVar(&req, "request", "", "request schema")
	contract.Flags().StringVar(&res, "response", "", "response schema")
	contract.Flags().StringVar(&owner, "owner", "", "owner")
	var author, decision, rationale string
	log := &cobra.Command{Use: "log-decision", RunE: func(cmd *cobra.Command, args []string) error {
		x, err := st().LoadBlueprint()
		if err != nil {
			return err
		}
		x.Decisions = append(x.Decisions, domain.Decision{Timestamp: time.Now().UTC(), Author: author, Decision: decision, Rationale: rationale})
		if err := st().SaveBlueprint(x); err != nil {
			return err
		}
		return emit(cmd, x, func() string { return "decision logged" })
	}}
	log.Flags().StringVar(&author, "author", "", "author")
	log.Flags().StringVar(&decision, "decision", "", "decision")
	log.Flags().StringVar(&rationale, "rationale", "", "rationale")
	c.AddCommand(show, freeze, contract, log)
	return c
}

func preflightCmd() *cobra.Command {
	var member string
	c := &cobra.Command{Use: "preflight", Short: "Run deterministic submission preflight", RunE: func(cmd *cobra.Command, args []string) error {
		s, err := mustState()
		if err != nil {
			return err
		}
		rep := preflight.Run(dirFlag, s, preflight.Options{Member: member})
		_ = emit(cmd, rep, func() string {
			lines := []string{fmt.Sprintf("passed=%v blockers=%d warnings=%d", rep.Passed, rep.Blockers, rep.Warnings)}
			for _, x := range rep.Checks {
				lines = append(lines, fmt.Sprintf("%-12s %-8s %s", x.ID, x.Status, x.Message))
			}
			return strings.Join(lines, "\n")
		})
		if rep.Blockers > 0 {
			os.Exit(2)
		}
		return nil
	}}
	c.Flags().StringVar(&member, "member", "", "team member id")
	return c
}

func reconCmd() *cobra.Command {
	var url string
	c := &cobra.Command{Use: "recon", Short: "Ingest hackathon rules/prizes URL into .hackafarm/recon-source.md", RunE: func(cmd *cobra.Command, args []string) error {
		if url == "" {
			return fmt.Errorf("--url required")
		}
		snap, err := recon.IngestURL(dirFlag, url, nil)
		if err != nil {
			return err
		}
		brief, err := st().LoadBrief()
		if err == nil && brief.SubmissionURL == "" {
			brief.SubmissionURL = snap.URL
			_ = st().SaveBrief(brief)
		}
		return emit(cmd, snap, func() string {
			return fmt.Sprintf("[HACKAFARM // RECON] %s\nTitle: %s\nPrizes: %s\nSaved: %s", snap.URL, snap.Title, strings.Join(snap.DetectedPrizes, ", "), snap.SavedMarkdown)
		})
	}}
	c.Flags().StringVar(&url, "url", "", "hackathon page URL to ingest")
	return c
}

func demoKitCmd() *cobra.Command {
	var lang, outDir string
	c := &cobra.Command{Use: "demo-kit", Short: "Generate drop-in deterministic ?demo=1 helper (demoMode.ts or demoMode.js)", RunE: func(cmd *cobra.Command, args []string) error {
		out := outDir
		if out == "" {
			out = filepath.Join(st().Dir(), "exports")
		} else if !filepath.IsAbs(out) {
			out = filepath.Join(dirFlag, out)
		}
		path, err := exporter.WriteDemoKit(out, lang)
		if err != nil {
			return err
		}
		return emit(cmd, map[string]string{"written": path, "lang": lang}, func() string {
			return "demo-kit generated: " + path
		})
	}}
	c.Flags().StringVar(&lang, "lang", "ts", "ts or js")
	c.Flags().StringVar(&outDir, "out", "", "output directory (default .hackafarm/exports)")
	return c
}

func exportCmd() *cobra.Command {
	var format, outDir string
	var scaffold bool
	c := &cobra.Command{Use: "export", Short: "Generate submission and HyperFrames export artifacts", RunE: func(cmd *cobra.Command, args []string) error {
		state, err := mustState()
		if err != nil {
			return err
		}
		files, err := exporter.Export(state, format)
		if err != nil {
			return err
		}
		out := outDir
		if out == "" {
			out = filepath.Join(st().Dir(), "exports")
		} else if !filepath.IsAbs(out) {
			out = filepath.Join(dirFlag, out)
		}
		written, err := exporter.WriteFiles(out, files)
		if err != nil {
			return err
		}
		scaffoldFiles := []string{}
		if scaffold {
			scaffoldFiles, err = exporter.ScaffoldHyperFrames(state, filepath.Join(out, "hyperframes-video"))
			if err != nil {
				return err
			}
		}
		return emit(cmd, map[string]any{"files": files, "written": written, "scaffold": scaffoldFiles}, func() string {
			return fmt.Sprintf("exported %d files (+%d hyperframes scaffold) to %s", len(written), len(scaffoldFiles), out)
		})
	}}
	c.Flags().StringVar(&format, "format", "all", "all, readme, devpost, dorahacks or hyperframes")
	c.Flags().StringVar(&outDir, "out", "", "output directory (default .hackafarm/exports)")
	c.Flags().BoolVar(&scaffold, "scaffold", false, "also generate renderable HyperFrames HTML composition in hyperframes-video/")
	return c
}

func learnCmd() *cobra.Command {
	var placement string
	var score float64
	var worked, broke, feedback, rules []string
	var list, noGlobal bool
	c := &cobra.Command{Use: "learn", Short: "Record or inspect post-hackathon learning journal", RunE: func(cmd *cobra.Command, args []string) error {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		if list {
			h, err := learn.LoadHistory(home)
			if err != nil {
				return err
			}
			return emit(cmd, h, func() string {
				lines := []string{}
				for _, x := range h.Entries {
					lines = append(lines, fmt.Sprintf("%s // %s placement=%s score=%.1f rules=%d", x.HackathonName, x.ProjectName, x.Placement, x.FinalScore, len(x.NextTimeRules)))
				}
				return strings.Join(lines, "\n")
			})
		}
		cfg, err := st().LoadConfig()
		if err != nil {
			return err
		}
		pm, _ := learn.LoadProject(dirFlag)
		pm.HackathonName = cfg.HackathonName
		pm.ProjectName = cfg.ProjectName
		pm.Mode = cfg.Mode
		pm.Preset = cfg.Preset
		if placement != "" {
			pm.Placement = placement
		}
		if score != 0 {
			pm.FinalScore = score
		}
		if len(worked) > 0 {
			pm.Worked = worked
		}
		if len(broke) > 0 {
			pm.Broke = broke
		}
		if len(feedback) > 0 {
			pm.JudgeFeedback = feedback
		}
		if len(rules) > 0 {
			pm.NextTimeRules = rules
		}
		pm, err = learn.Save(dirFlag, home, pm, noGlobal)
		if err != nil {
			return err
		}
		return emit(cmd, pm, func() string { return "post-mortem recorded" })
	}}
	c.Flags().StringVar(&placement, "placement", "", "placement/result")
	c.Flags().Float64Var(&score, "score", 0, "final score")
	c.Flags().StringArrayVar(&worked, "worked", nil, "thing that worked (repeatable)")
	c.Flags().StringArrayVar(&broke, "broke", nil, "thing that broke (repeatable)")
	c.Flags().StringArrayVar(&feedback, "feedback", nil, "judge feedback (repeatable)")
	c.Flags().StringArrayVar(&rules, "rule", nil, "rule for next time (repeatable)")
	c.Flags().BoolVar(&list, "list", false, "list global learning history")
	c.Flags().BoolVar(&noGlobal, "no-global", false, "do not update ~/.hackafarm/history.json")
	return c
}

func guardCmd() *cobra.Command {
	c := &cobra.Command{Use: "guard", Short: "Team ownership and secret guardrails"}
	var member string
	var strict bool
	check := &cobra.Command{Use: "check", RunE: func(cmd *cobra.Command, args []string) error {
		state, err := mustState()
		if err != nil {
			return err
		}
		rep := preflight.Run(dirFlag, state, preflight.Options{Member: member})
		focused := []preflight.Check{}
		secretBlocker := false
		ownershipViolation := false
		for _, x := range rep.Checks {
			if x.ID != "secrets" && x.ID != "ownership" {
				continue
			}
			focused = append(focused, x)
			if x.ID == "secrets" && x.Status == "fail" {
				secretBlocker = true
			}
			if x.ID == "ownership" && (x.Status == "fail" || x.Status == "warn") {
				ownershipViolation = true
			}
		}
		out := map[string]any{"checks": focused, "secret_blocker": secretBlocker, "ownership_violation": ownershipViolation}
		_ = emit(cmd, out, func() string {
			lines := []string{}
			for _, x := range focused {
				lines = append(lines, fmt.Sprintf("%s %s %s", x.ID, x.Status, x.Message))
			}
			return strings.Join(lines, "\n")
		})
		if secretBlocker || (strict && ownershipViolation) {
			os.Exit(2)
		}
		return nil
	}}
	check.Flags().StringVar(&member, "member", "", "team member id")
	check.Flags().BoolVar(&strict, "strict", false, "exit 2 on ownership violations")
	var force bool
	hook := &cobra.Command{Use: "install-hook", RunE: func(cmd *cobra.Command, args []string) error {
		hooks := filepath.Join(dirFlag, ".git", "hooks")
		if _, err := os.Stat(hooks); err != nil {
			return fmt.Errorf("git hooks directory not found; initialize git first")
		}
		path := filepath.Join(hooks, "pre-commit")
		if _, err := os.Stat(path); err == nil && !force {
			return fmt.Errorf("pre-commit hook already exists; pass --force to overwrite")
		}
		exe, err := os.Executable()
		if err != nil {
			exe = "hackafarm"
		}
		root, _ := filepath.Abs(dirFlag)
		body := fmt.Sprintf("#!/bin/sh\ncd %q || exit 1\n%q guard check --dir %q\n", root, exe, root)
		if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
			return err
		}
		return emit(cmd, map[string]string{"hook": path}, func() string { return "pre-commit guard installed" })
	}}
	hook.Flags().BoolVar(&force, "force", false, "overwrite existing hook")
	c.AddCommand(check, hook)
	return c
}

func agentsCmd() *cobra.Command {
	c := &cobra.Command{Use: "agents", Short: "Synchronize agent skills and MCP config"}
	var targets string
	var force bool
	sync := &cobra.Command{Use: "sync", RunE: func(cmd *cobra.Command, args []string) error {
		t := []string{}
		if targets != "" {
			t = strings.Split(targets, ",")
		}
		w, err := agents.Sync(dirFlag, t, force)
		if err != nil {
			return err
		}
		return emit(cmd, map[string]any{"written": w}, func() string { return fmt.Sprintf("synchronized %d files", len(w)) })
	}}
	sync.Flags().StringVar(&targets, "targets", "devin,agents", "comma-separated targets")
	sync.Flags().BoolVar(&force, "force", false, "overwrite existing skills")
	var client, binary string
	mc := &cobra.Command{Use: "mcp-config", RunE: func(cmd *cobra.Command, args []string) error {
		x, err := agents.MCPConfig(client, binary)
		if err != nil {
			return err
		}
		fmt.Fprint(cmd.OutOrStdout(), x)
		return nil
	}}
	mc.Flags().StringVar(&client, "client", "all", "devin, claude, codex, cursor or all")
	mc.Flags().StringVar(&binary, "binary", "hackafarm", "hackafarm binary path")
	c.AddCommand(sync, mc)
	return c
}

func mcpCmd() *cobra.Command {
	var transport, addr string
	c := &cobra.Command{Use: "mcp", Short: "Run native MCP server", RunE: func(cmd *cobra.Command, args []string) error {
		s := mcpserver.New(st())
		if transport == "http" {
			return mcpserver.ServeHTTP(context.Background(), st(), addr)
		}
		return s.ServeStdio(context.Background(), os.Stdin, cmd.OutOrStdout())
	}}
	c.Flags().StringVar(&transport, "transport", "stdio", "stdio or http")
	c.Flags().StringVar(&addr, "addr", ":7778", "HTTP listen address")
	return c
}

func uiCmd() *cobra.Command {
	var host string
	var port int
	var openBrowser bool
	c := &cobra.Command{Use: "ui", Short: "Launch Tactical War Room UI", RunE: func(cmd *cobra.Command, args []string) error {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		srv := warroom.New(st(), host, port, version)
		local := fmt.Sprintf("http://%s:%d", host, port)
		if host == "" || host == "0.0.0.0" {
			local = fmt.Sprintf("http://127.0.0.1:%d", port)
		}
		out := cmd.OutOrStdout()
		fmt.Fprintf(out, "[HACKAFARM // WAR ROOM]\nlocal: %s\n", local)
		for _, url := range warroom.LANURLs(host, port) {
			fmt.Fprintf(out, "lan:   %s\n", url)
		}
		fmt.Fprintln(out, "ctrl+c: shutdown")
		if openBrowser {
			_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", local).Start()
		}
		return srv.ListenAndServe(ctx)
	}}
	c.Flags().StringVar(&host, "host", "127.0.0.1", "host/interface to bind")
	c.Flags().IntVar(&port, "port", 7777, "port to bind")
	c.Flags().BoolVar(&openBrowser, "open", false, "open browser after startup")
	return c
}
func versionCmd() *cobra.Command {
	return &cobra.Command{Use: "version", Short: "Print version", Run: func(cmd *cobra.Command, args []string) { fmt.Fprintln(cmd.OutOrStdout(), version) }}
}
