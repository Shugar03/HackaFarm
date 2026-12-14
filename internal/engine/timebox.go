package engine

import (
	"math"
	"time"

	"hackafarm/internal/domain"
)

var phaseWeights = []struct {
	phase, label, milestone string
	weight                  float64
}{
	{"recon", "Recon", "Reglas, rúbrica, mercado y bounties decodificados", 0.08},
	{"ideate", "Ideación", "Idea ganadora seleccionada y validada", 0.10},
	{"blueprint", "Blueprint", "Corte vertical y contratos congelados", 0.07},
	{"build", "Build", "Magic Moment funcionando de punta a punta", 0.45},
	{"polish", "Pulido", "Demo determinista y UI de nivel producto", 0.12},
	{"package", "Entrega", "Video, README y copy de submission listos", 0.10},
	{"judge", "Jurado", "Simulacro de jurado y preflight aprobados", 0.08},
}

func BuildTimeBlocks(durationHours float64, mode string, deadline time.Time) ([]domain.TimeBlock, time.Time, time.Time) {
	blocks := make([]domain.TimeBlock, 0, len(phaseWeights))
	cursor := 0.0
	for _, p := range phaseWeights {
		span := durationHours * p.weight
		blocks = append(blocks, domain.TimeBlock{Phase: p.phase, Label: p.label, StartOffsetHours: round2(cursor), EndOffsetHours: round2(cursor + span), Milestone: p.milestone})
		cursor += span
	}
	freezePad := math.Max(2.5, durationHours*0.10)
	if mode == "team" {
		freezePad = math.Max(4, durationHours*0.15)
	}
	earlyPad := math.Min(2, durationHours*0.08)
	return blocks, deadline.Add(-time.Duration(freezePad * float64(time.Hour))), deadline.Add(-time.Duration(earlyPad * float64(time.Hour)))
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }
