package exporter

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"hackafarm/internal/domain"
)

func Export(st *domain.State, format string) (map[string]string, error) {
	if st == nil {
		return nil, fmt.Errorf("state required")
	}
	st.Normalize()
	out := map[string]string{}
	formats := []string{format}
	if format == "all" {
		formats = []string{"readme", "devpost", "dorahacks", "hyperframes"}
	}
	for _, f := range formats {
		switch f {
		case "readme":
			out["README.generated.md"] = readme(st)
		case "devpost":
			out["DEVPOST.md"] = devpost(st)
		case "dorahacks":
			out["DORAHACKS.md"] = dorahacks(st)
		case "hyperframes":
			out["hyperframes-storyboard.md"] = storyboard(st)
			b, err := json.MarshalIndent(hyperframesBrief(st), "", "  ")
			if err != nil {
				return nil, err
			}
			out["hyperframes-brief.json"] = string(b) + "\n"
		default:
			return nil, fmt.Errorf("unsupported export format %q", f)
		}
	}
	return out, nil
}

func WriteFiles(outDir string, files map[string]string) ([]string, error) {
	if outDir == "" {
		outDir = filepath.Join(".hackafarm", "exports")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, err
	}
	written := []string{}
	for name, body := range files {
		path := filepath.Join(outDir, filepath.Base(name))
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			return written, err
		}
		written = append(written, path)
	}
	return written, nil
}

func or(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return strings.TrimSpace(v)
}

func list(items []string, empty string) string {
	if len(items) == 0 {
		return "- " + empty + "\n"
	}
	var b strings.Builder
	for _, x := range items {
		fmt.Fprintf(&b, "- %s\n", x)
	}
	return b.String()
}

func targeted(st *domain.State) []domain.Bounty {
	out := []domain.Bounty{}
	for _, b := range st.Brief.Bounties {
		if b.Targeted {
			out = append(out, b)
		}
	}
	return out
}

func readme(st *domain.State) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n%s\n\n", or(st.Blueprint.Title, st.Config.ProjectName), or(st.Blueprint.OneLiner, "Built under hackathon time pressure."))
	fmt.Fprintf(&b, "## Magic Moment\n\n%s\n\n", or(st.Blueprint.MagicMoment, "A concise live proof that the system works."))
	fmt.Fprintf(&b, "## Live Demo & Demo Mode\n\n- Deployment: %s\n- Demo Mode: `%s`\n- Repository: %s\n\n", or(st.Config.DeployURL, "TBD"), or(st.Config.DemoModePath, "/?demo=1"), or(st.Config.RepoURL, "TBD"))
	fmt.Fprintf(&b, "## Architecture & Stack\n\n%s\n", list(st.Blueprint.Stack, "Architecture documented in blueprint.json"))
	fmt.Fprintf(&b, "\n## Targeted Sponsor Bounties\n\n")
	bs := targeted(st)
	if len(bs) == 0 {
		b.WriteString("No sponsor bounties targeted yet.\n")
	}
	for _, x := range bs {
		fmt.Fprintf(&b, "### %s — %s\n\n- Prize: %s\n- Code evidence: %s\n- README evidence: %v\n- Video evidence: %v\n\n", x.Sponsor, x.ID, or(x.Prize, "TBD"), or(x.CodeEvidence, "missing"), x.InReadme, x.InVideo)
	}
	fmt.Fprintf(&b, "## Rubric Alignment\n\n| Criterion | Weight | Evidence | Self-score |\n|---|---:|---|---:|\n")
	for _, r := range st.Brief.Rubric {
		fmt.Fprintf(&b, "| %s | %.0f | %s | %.1f |\n", r.Name, r.Weight, or(r.Evidence, "pending"), r.Score)
	}
	fmt.Fprintf(&b, "\n## Team Ownership\n\n")
	if len(st.Config.Members) == 0 {
		b.WriteString("Solo operator.\n")
	}
	for _, m := range st.Config.Members {
		fmt.Fprintf(&b, "- **%s** (`%s`) — %s — paths: `%s`\n", m.Name, m.ID, or(m.Role, "operator"), strings.Join(m.OwnedPaths, "`, `"))
	}
	fmt.Fprintf(&b, "\n## Local Run\n\nDocument installation, environment variables, seed data, and deterministic Demo Mode startup here.\n")
	return b.String()
}

func devpost(st *domain.State) string {
	s := st.Submission
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n## Tagline\n\n%s\n\n", or(st.Blueprint.Title, st.Config.ProjectName), or(s.Tagline, or(st.Blueprint.OneLiner, "TBD")))
	sections := [][2]string{{"Inspiration", s.Inspiration}, {"What it does", s.WhatItDoes}, {"How we built it", s.HowWeBuiltIt}, {"Challenges we ran into", s.Challenges}, {"Accomplishments", s.Accomplishments}, {"What we learned", s.WhatWeLearned}, {"What's next", s.WhatsNext}}
	for _, sec := range sections {
		fmt.Fprintf(&b, "## %s\n\n%s\n\n", sec[0], or(sec[1], "TBD"))
	}
	fmt.Fprintf(&b, "## Built With\n\n%s\n", list(st.Blueprint.Stack, "TBD"))
	fmt.Fprintf(&b, "\n## Links\n\n- Live demo: %s\n- Repository: %s\n- Video: %s\n", or(st.Config.DeployURL, "TBD"), or(st.Config.RepoURL, "TBD"), or(st.Config.VideoPath, "TBD"))
	return b.String()
}

func dorahacks(st *domain.State) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s — BUIDL Submission\n\n## Vision\n\n%s\n\n## Technical Architecture\n\n%s\n## Track & Sponsor Bounties\n\n", or(st.Blueprint.Title, st.Config.ProjectName), or(st.Submission.WhatItDoes, or(st.Blueprint.OneLiner, "TBD")), list(st.Blueprint.Stack, "TBD"))
	fmt.Fprintf(&b, "- Track: %s\n", or(st.Brief.Track, "TBD"))
	for _, x := range targeted(st) {
		fmt.Fprintf(&b, "- %s / %s — evidence: %s\n", x.Sponsor, x.ID, or(x.CodeEvidence, "pending"))
	}
	fmt.Fprintf(&b, "\n## Demo Verification\n\n- Deployment: %s\n- Deterministic Demo Mode: `%s`\n- Video: %s\n\n## Roadmap\n\n%s\n", or(st.Config.DeployURL, "TBD"), or(st.Config.DemoModePath, "/?demo=1"), or(st.Config.VideoPath, "TBD"), or(st.Submission.WhatsNext, "TBD"))
	return b.String()
}

func sceneTimes(st *domain.State) ([]map[string]any, int) {
	scenes := []map[string]any{}
	start := 0
	for _, seg := range st.Submission.PitchSegments {
		scenes = append(scenes, map[string]any{"id": seg.ID, "label": seg.Label, "start_sec": start, "duration_sec": seg.Seconds, "narration": seg.Script, "visual_cue": seg.VisualCue, "lower_third": strings.ToUpper(seg.Label)})
		start += seg.Seconds
	}
	return scenes, start
}

func mmss(sec int) string { return fmt.Sprintf("%02d:%02d", sec/60, sec%60) }

func storyboard(st *domain.State) string {
	total := 0
	for _, seg := range st.Submission.PitchSegments {
		total += seg.Seconds
	}
	max := st.Brief.MaxVideoSeconds
	var b strings.Builder
	fmt.Fprintf(&b, "# HyperFrames Storyboard — %s\n\nDuration budget: %s / %s", or(st.Blueprint.Title, st.Config.ProjectName), mmss(total), mmss(max))
	if total > max {
		b.WriteString(" — OVER LIMIT\n")
	} else {
		b.WriteString("\n")
	}
	b.WriteString("\n## Sponsor Callouts\n\n")
	for _, x := range targeted(st) {
		fmt.Fprintf(&b, "- Mention %s bounty `%s` during architecture/sponsor proof.\n", x.Sponsor, x.ID)
	}
	b.WriteString("\n## Scenes\n\n")
	pos := 0
	for _, seg := range st.Submission.PitchSegments {
		end := pos + seg.Seconds
		fmt.Fprintf(&b, "### %s–%s — %s\n\n**Narration / TTS**\n\n%s\n\n**Visual cue**\n\n%s\n\n", mmss(pos), mmss(end), or(seg.Label, seg.ID), or(seg.Script, "TBD"), or(seg.VisualCue, "TBD"))
		pos = end
	}
	return b.String()
}

func hyperframesBrief(st *domain.State) map[string]any {
	scenes, total := sceneTimes(st)
	max := st.Brief.MaxVideoSeconds
	return map[string]any{"fps": 30, "width": 1920, "height": 1080, "max_duration_seconds": max, "total_duration_seconds": total, "over_limit": total > max, "scenes": scenes}
}
