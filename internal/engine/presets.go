package engine

import "hackafarm/internal/domain"

func DefaultBrief(preset string) domain.Brief {
	if preset == "" {
		preset = "mixed"
	}
	b := domain.Brief{Theme: "Por definir durante Recon", Track: preset, MaxVideoSeconds: 180,
		HardRules: []domain.HardRule{
			{ID: "license", Description: "El repositorio incluye una licencia open source (LICENSE)", CheckType: "license"},
			{ID: "video-length", Description: "El video demo respeta el límite máximo de duración", CheckType: "video_max_seconds"},
		},
		Rubric: []domain.RubricItem{
			{ID: "innovation", Name: "Innovación", Weight: 25, Description: "Originalidad, ángulo diferenciador y ambición"},
			{ID: "execution", Name: "Ejecución técnica", Weight: 25, Description: "Implementación real funcionando de punta a punta"},
			{ID: "impact", Name: "Impacto", Weight: 20, Description: "Utilidad real y valor para usuarios o mercado"},
			{ID: "demo", Name: "Calidad de demo", Weight: 20, Description: "Claridad, fiabilidad en vivo y factor wow"},
			{ID: "design", Name: "Experiencia de usuario", Weight: 10, Description: "Pulido visual y facilidad de uso"},
		},
	}
	switch preset {
	case "ai-agents":
		b.Rubric[0].Description = "Novedad agéntica, autonomía real y calidad de orquestación"
		b.Bounties = []domain.Bounty{{ID: "best-agent", Sponsor: "Sponsor de infraestructura de agentes", Prize: "Por definir", Requirements: []string{"flujo autónomo funcionando", "acciones del agente observables"}}}
		b.HardRules = append(b.HardRules, domain.HardRule{ID: "agent-observability", Description: "Las decisiones y llamadas de herramientas del agente son trazables", CheckType: "custom"})
	case "saas":
		b.Rubric[2].Description = "Valor de negocio, caso de uso repetible y disposición a pagar"
		b.Bounties = []domain.Bounty{{ID: "best-product", Sponsor: "Sponsor SaaS / plataforma", Prize: "Por definir", Requirements: []string{"flujo de producto usable", "cliente objetivo claro"}}}
		b.HardRules = append(b.HardRules, domain.HardRule{ID: "complete-user-workflow", Description: "Un usuario real puede completar el flujo principal sin fricción", CheckType: "custom"})
	case "web3":
		b.Rubric[1].Description = "Integración correcta on-chain / contratos y buenas prácticas de seguridad"
		b.Bounties = []domain.Bounty{{ID: "best-onchain", Sponsor: "Sponsor de protocolo", Prize: "Por definir", Requirements: []string{"interacción on-chain real", "evidencia verificable en contrato/código"}}}
		b.HardRules = append(b.HardRules, domain.HardRule{ID: "verifiable-onchain", Description: "La propuesta principal es verificable on-chain o criptográficamente", CheckType: "custom"})
	default:
		b.Bounties = []domain.Bounty{{ID: "grand-prize", Sponsor: "Hackathon", Prize: "Por definir", Requirements: []string{"demo funcional", "entrega sólida"}}}
	}
	return b
}

func DefaultPitchSegments(presets ...string) []domain.PitchSegment {
	preset := "mixed"
	if len(presets) > 0 && presets[0] != "" {
		preset = presets[0]
	}
	hookCue, demoCue, archCue, impactCue := "Dato contundente del problema", "Modo Demo determinista en vivo", "Diagrama claro de arquitectura", "Impacto real y próximos pasos"
	switch preset {
	case "ai-agents":
		hookCue, demoCue, archCue, impactCue = "Cuello de botella manual que resuelve el agente", "El agente completa una misión visible en vivo", "Grafo de agentes, tools, guardrails y observabilidad", "Horas ahorradas y flujos desbloqueados"
	case "saas":
		hookCue, demoCue, archCue, impactCue = "Dolor costoso con contraste antes vs. después", "Usuario completa el flujo principal en vivo", "Arquitectura, modelo de datos e integraciones", "Valor recurrente y expansión"
	case "web3":
		hookCue, demoCue, archCue, impactCue = "Falla de confianza o custodia en el status quo", "Acción verificable on-chain liquidada en vivo", "Contratos, flujo de wallet, indexador y seguridad", "Componibilidad y efecto de red"
	}
	return []domain.PitchSegment{
		{ID: "hook", Label: "Gancho / Problema", Seconds: 20, Script: "Nombra el dolor concreto con un dato real y quién lo sufre.", VisualCue: hookCue},
		{ID: "demo", Label: "Demo en vivo (Magic Moment)", Seconds: 90, Script: "Muestra el Magic Moment determinista de principio a fin sin rodeos.", VisualCue: demoCue},
		{ID: "architecture", Label: "Arquitectura + Sponsors", Seconds: 45, Script: "Explica por qué es técnicamente sólido y cómo encajan los sponsors.", VisualCue: archCue},
		{ID: "impact", Label: "Impacto / Cierre", Seconds: 25, Script: "Cierra con impacto medible, tracción potencial y siguiente hito.", VisualCue: impactCue},
	}
}

func DefaultTasks(mode string) domain.TasksFile {
	phases := []struct {
		id, title, phase string
		priority         int
	}{
		{"t-recon", "Decodificar reglas, rúbrica, mercado, jueces y bounties", "recon", 1},
		{"t-ideas", "Generar, puntuar y someter a Grill Me las ideas", "ideate", 1},
		{"t-blueprint", "Congelar corte vertical, contratos y Modo Demo (?demo=1)", "blueprint", 1},
		{"t-slice", "Construir el corte vertical de principio a fin", "build", 1},
		{"t-polish", "Pulir interfaz y asegurar flujo demo determinista", "polish", 2},
		{"t-video", "Grabar y validar duración del video demo", "package", 1},
		{"t-judge", "Ejecutar simulacro de jurado y pasar Preflight", "judge", 1},
	}
	out := domain.TasksFile{}
	for _, p := range phases {
		out.Tasks = append(out.Tasks, domain.Task{ID: p.id, Title: p.title, Phase: p.phase, Status: "todo", Priority: p.priority})
	}
	if mode == "team" {
		out.Tasks = append(out.Tasks, domain.Task{ID: "t-ownership", Title: "Asignar rutas de ownership a cada integrante", Phase: "blueprint", Status: "todo", Priority: 2})
	}
	return out
}
