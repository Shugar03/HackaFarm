package exporter

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strings"

	"hackafarm/internal/domain"
)

// ScaffoldHyperFrames generates a deterministic, render-ready HyperFrames HTML video composition
// under outDir (e.g. .hackafarm/exports/hyperframes-video) driven by submission.pitch_segments.
func ScaffoldHyperFrames(st *domain.State, outDir string) ([]string, error) {
	if st == nil {
		return nil, fmt.Errorf("state required")
	}
	st.Normalize()
	if outDir == "" {
		outDir = filepath.Join(".hackafarm", "exports", "hyperframes-video")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, err
	}

	title := or(st.Blueprint.Title, st.Config.ProjectName)
	oneLiner := or(st.Blueprint.OneLiner, st.Submission.Tagline)
	segments := st.Submission.PitchSegments
	if len(segments) == 0 {
		segments = []domain.PitchSegment{
			{ID: "hook", Label: "Problema", Seconds: 20, Script: "Presenta el problema concreto.", VisualCue: "Dato principal"},
			{ID: "demo", Label: "Demo en vivo", Seconds: 90, Script: "Muestra el Magic Moment en vivo.", VisualCue: "Captura de ?demo=1"},
			{ID: "arch", Label: "Arquitectura + Sponsors", Seconds: 45, Script: "Explica la arquitectura y sponsors.", VisualCue: "Diagrama"},
			{ID: "close", Label: "Impacto", Seconds: 25, Script: "Cierra con impacto y próximos pasos.", VisualCue: "Tarjeta final"},
		}
	}

	totalSec := 0
	var sceneHTML strings.Builder
	var narration strings.Builder
	var sponsors []string
	for _, b := range targeted(st) {
		sponsors = append(sponsors, b.Sponsor)
	}
	sponsorLine := strings.Join(sponsors, " · ")

	for i, seg := range segments {
		dur := seg.Seconds
		if dur <= 0 {
			dur = 15
		}
		fmt.Fprintf(&narration, "[%s - %s] %s\n%s\n\n", mmss(totalSec), mmss(totalSec+dur), seg.Label, or(seg.Script, "TBD"))
		fmt.Fprintf(&sceneHTML, `    <section class="scene" data-scene="%d" data-start="%d" data-duration="%d">
      <div class="meta">
        <span class="badge">%s</span>
        <span class="time">%s — %s</span>
      </div>
      <h1>%s</h1>
      <p class="script">%s</p>
      <div class="cue"><strong>Visual cue:</strong> %s</div>
      %s
    </section>
`, i+1, totalSec, dur,
			html.EscapeString(strings.ToUpper(or(seg.Label, seg.ID))),
			mmss(totalSec), mmss(totalSec+dur),
			html.EscapeString(title),
			html.EscapeString(or(seg.Script, oneLiner)),
			html.EscapeString(or(seg.VisualCue, "Live demo capture")),
			func() string {
				if sponsorLine == "" {
					return ""
				}
				return fmt.Sprintf(`<div class="sponsors">Sponsors: %s</div>`, html.EscapeString(sponsorLine))
			}(),
		)
		totalSec += dur
	}

	indexHTML := fmt.Sprintf(`<!doctype html>
<html lang="es">
<head>
  <meta charset="utf-8" />
  <title>%s — Demo Video (HyperFrames)</title>
  <style>
    * { box-sizing: border-box; margin: 0; padding: 0; }
    html, body { width: 1920px; height: 1080px; overflow: hidden; background: #E7E9EC; color: #121316; font-family: "Space Grotesk", system-ui, sans-serif; }
    .stage { position: relative; width: 1920px; height: 1080px; }
    .bar { position: absolute; top: 0; left: 0; right: 0; height: 10px; background: #CFD4DC; }
    .bar-fill { height: 100%%; width: 0%%; background: #FF4F00; }
    .scene { position: absolute; inset: 0; padding: 110px 140px; display: none; flex-direction: column; justify-content: center; gap: 36px; background: #F8F9FA; border: 24px solid #E7E9EC; }
    .scene.active { display: flex; }
    .meta { display: flex; justify-content: space-between; font-family: ui-monospace, monospace; font-size: 24px; color: #555B66; border-bottom: 3px solid #121316; padding-bottom: 18px; }
    .badge { background: #121316; color: #F8F9FA; padding: 6px 16px; font-weight: 700; }
    h1 { font-size: 92px; line-height: 1.02; letter-spacing: -0.03em; }
    .script { font-size: 44px; line-height: 1.35; color: #2E333B; max-width: 34ch; }
    .cue { font-size: 28px; border-left: 6px solid #FF4F00; padding-left: 24px; color: #121316; }
    .sponsors { margin-top: auto; font-family: ui-monospace, monospace; font-size: 22px; color: #C23900; font-weight: 700; }
  </style>
</head>
<body>
  <div class="stage" data-composition-id="hackafarm-demo" data-start="0" data-duration="%d" data-width="1920" data-height="1080" data-fps="30">
    <div class="bar"><div class="bar-fill" id="progress"></div></div>
%s  </div>
  <script>
    const totalDuration = %d;
    const scenes = [...document.querySelectorAll('.scene')];
    const progress = document.getElementById('progress');
    function seek(t) {
      const clamped = Math.max(0, Math.min(totalDuration, Number(t) || 0));
      progress.style.width = ((clamped / Math.max(1, totalDuration)) * 100) + '%%';
      let shown = false;
      for (const s of scenes) {
        const start = Number(s.dataset.start);
        const dur = Number(s.dataset.duration);
        const on = clamped >= start && clamped < start + dur;
        s.classList.toggle('active', on);
        if (on) shown = true;
      }
      if (!shown && scenes.length) scenes[scenes.length - 1].classList.add('active');
    }
    window.addEventListener('hf-seek', (e) => seek(e.detail?.time ?? 0));
    window.__hfSeek = seek;
    seek(0);
  </script>
</body>
</html>
`, html.EscapeString(title), totalSec, sceneHTML.String(), totalSec)

	renderGuide := fmt.Sprintf(`# Render de Video Demo con HyperFrames

Proyecto: **%s** (%ds / límite %ds)

## Pasos rápidos

1. Generar voz en off (opcional, Kokoro TTS local):
   `+"```bash"+`
   npx hyperframes tts --input narration-script.txt --output narration.wav
   `+"```"+`
2. Previsualizar y validar la composición:
   `+"```bash"+`
   npx hyperframes lint .
   npx hyperframes preview .
   `+"```"+`
3. Renderizar a MP4 1080p:
   `+"```bash"+`
   npx hyperframes render . --output ../demo.mp4
   `+"```"+`

> Tip: reemplaza las escenas de Demo con capturas reales de tu app en `+"`%s`"+` o invoca la skill `+"`hyperframes`"+` / `+"`website-to-hyperframes`"+` apuntando a esta carpeta.
`, title, totalSec, st.Brief.MaxVideoSeconds, or(st.Config.DemoModePath, "/?demo=1"))

	files := map[string]string{
		"index.html":           indexHTML,
		"narration-script.txt": narration.String(),
		"README-RENDER.md":     renderGuide,
	}
	return WriteFiles(outDir, files)
}
