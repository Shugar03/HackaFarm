package engine

import (
	"fmt"
	"time"

	"hackafarm/internal/domain"
)

type Status struct {
	RemainingSeconds      int64             `json:"remaining_seconds"`
	RemainingHuman        string            `json:"remaining_human"`
	ActiveBlock           *domain.TimeBlock `json:"active_block,omitempty"`
	ProgressPercent       float64           `json:"progress_percent"`
	IsFeatureFreeze       bool              `json:"is_feature_freeze"`
	IsEarlySubmitWindow   bool              `json:"is_early_submit_window"`
	IsOverdue             bool              `json:"is_overdue"`
	Tasks                 map[string]int    `json:"tasks"`
	RubricCoveragePercent float64           `json:"rubric_coverage_percent"`
	TargetedBounties      int               `json:"targeted_bounties"`
	NextAction            string            `json:"next_action"`
}

func ComputeStatus(st *domain.State, now time.Time) Status {
	cfg := st.Config
	remain := cfg.Deadline.Sub(now)
	progress := 0.0
	if cfg.DurationHours > 0 {
		progress = now.Sub(cfg.StartedAt).Hours() / cfg.DurationHours * 100
	}
	if progress < 0 {
		progress = 0
	}
	if progress > 100 {
		progress = 100
	}
	out := Status{RemainingSeconds: int64(remain.Seconds()), RemainingHuman: remain.Round(time.Minute).String(), ProgressPercent: round2(progress), IsOverdue: remain < 0, Tasks: map[string]int{"todo": 0, "in_progress": 0, "blocked": 0, "done": 0}}
	if !cfg.FeatureFreezeAt.IsZero() {
		out.IsFeatureFreeze = !now.Before(cfg.FeatureFreezeAt)
	}
	if !cfg.EarlySubmitAt.IsZero() {
		out.IsEarlySubmitWindow = !now.Before(cfg.EarlySubmitAt)
	}
	elapsed := now.Sub(cfg.StartedAt).Hours()
	for i := range cfg.TimeBlocks {
		b := cfg.TimeBlocks[i]
		if elapsed >= b.StartOffsetHours && elapsed < b.EndOffsetHours {
			bb := b
			out.ActiveBlock = &bb
			break
		}
	}
	for _, t := range st.Tasks.Tasks {
		out.Tasks[t.Status]++
	}
	covered := 0
	for _, r := range st.Brief.Rubric {
		if r.Evidence != "" {
			covered++
		}
	}
	if len(st.Brief.Rubric) > 0 {
		out.RubricCoveragePercent = round2(float64(covered) * 100 / float64(len(st.Brief.Rubric)))
	}
	for _, b := range st.Brief.Bounties {
		if b.Targeted {
			out.TargetedBounties++
		}
	}
	out.NextAction = nextAction(st, &out)
	return out
}

func nextAction(st *domain.State, s *Status) string {
	if s.IsOverdue {
		return "Entrega de inmediato: el plazo ya venció"
	}
	if s.Tasks["blocked"] > 0 {
		return fmt.Sprintf("Desbloquea %d tarea(s) antes de sumar alcance", s.Tasks["blocked"])
	}
	if !st.Blueprint.Frozen && st.Config.CurrentPhase != "recon" && st.Config.CurrentPhase != "ideate" {
		return "Congela el corte vertical del Blueprint y la spec del Modo Demo"
	}
	if s.IsFeatureFreeze && s.Tasks["todo"]+s.Tasks["in_progress"] > 0 {
		return "Feature Freeze activo: cero features nuevas, cierra empaquetado y entrega"
	}
	if st.Config.VideoPath == "" && (st.Config.CurrentPhase == "package" || s.IsEarlySubmitWindow) {
		return "Graba el video demo y configura la ruta del video"
	}
	if s.RubricCoveragePercent < 100 && st.Config.CurrentPhase == "judge" {
		return "Adjunta evidencia concreta en cada criterio de la rúbrica antes de entregar"
	}
	switch st.Config.CurrentPhase {
	case "recon":
		return "Completa Recon: reglas duras, pesos de rúbrica, mercado, jueces y bounties"
	case "ideate":
		return "Genera 5–8 ideas, puntúalas y selecciona el Magic Moment más fuerte"
	case "blueprint":
		return "Congela corte vertical, contratos de API, ownership y Modo Demo (?demo=1)"
	case "build":
		return "Construye solo el corte vertical congelado; haz que el Magic Moment no falle"
	case "polish":
		return "Pule UX, resiliencia en vivo, Modo Demo y evidencia de sponsors"
	case "package":
		return "Prepara README, video demo, texto de entrega y prueba del deploy"
	case "judge":
		return "Corre el jurado simulado, cierra huecos críticos y pasa Preflight sin bloqueantes"
	}
	return "Avanza a la siguiente fase de la hackathon"
}
