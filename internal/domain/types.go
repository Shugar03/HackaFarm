package domain

import "time"

type Config struct {
	SchemaVersion   string      `json:"schema_version"`
	ProjectName     string      `json:"project_name"`
	HackathonName   string      `json:"hackathon_name"`
	Mode            string      `json:"mode"`
	Preset          string      `json:"preset"`
	CurrentPhase    string      `json:"current_phase"`
	StartedAt       time.Time   `json:"started_at"`
	Deadline        time.Time   `json:"deadline"`
	DurationHours   float64     `json:"duration_hours"`
	FeatureFreezeAt time.Time   `json:"feature_freeze_at"`
	EarlySubmitAt   time.Time   `json:"early_submit_at"`
	Members         []Member    `json:"members"`
	TimeBlocks      []TimeBlock `json:"time_blocks"`
	DeployURL       string      `json:"deploy_url"`
	DemoModePath    string      `json:"demo_mode_path"`
	RepoURL         string      `json:"repo_url"`
	VideoPath       string      `json:"video_path"`
}

type Member struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	Role       string   `json:"role"`
	Agent      string   `json:"agent"`
	OwnedPaths []string `json:"owned_paths"`
}

type TimeBlock struct {
	Phase            string  `json:"phase"`
	Label            string  `json:"label"`
	StartOffsetHours float64 `json:"start_offset_hours"`
	EndOffsetHours   float64 `json:"end_offset_hours"`
	Milestone        string  `json:"milestone"`
}

type Competitor struct {
	Name     string `json:"name"`
	Weakness string `json:"weakness"`
	URL      string `json:"url"`
}

type WinningAngle struct {
	Title      string `json:"title"`
	WhyNow     string `json:"why_now"`
	Saturation string `json:"saturation"`
	Source     string `json:"source"`
}

type MarketIntel struct {
	PastWinners    []string       `json:"past_winners"`
	Competitors    []Competitor   `json:"competitors"`
	WinningAngles  []WinningAngle `json:"winning_angles"`
	PainProofStats []string       `json:"pain_proof_stats"`
	Sources        []string       `json:"sources"`
}

type Brief struct {
	Theme           string       `json:"theme"`
	Track           string       `json:"track"`
	MaxVideoSeconds int          `json:"max_video_seconds"`
	SubmissionURL   string       `json:"submission_url"`
	HardRules       []HardRule   `json:"hard_rules"`
	Rubric          []RubricItem `json:"rubric"`
	Bounties        []Bounty     `json:"bounties"`
	Judges          []Judge      `json:"judges"`
	MarketIntel     MarketIntel  `json:"market_intel"`
	Notes           string       `json:"notes"`
}

type HardRule struct {
	ID          string `json:"id"`
	Description string `json:"description"`
	CheckType   string `json:"check_type"`
	Value       string `json:"value"`
	Satisfied   bool   `json:"satisfied"`
}

type RubricItem struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Weight      float64 `json:"weight"`
	Description string  `json:"description"`
	Evidence    string  `json:"evidence"`
	Score       float64 `json:"score"`
}

type Bounty struct {
	ID           string   `json:"id"`
	Sponsor      string   `json:"sponsor"`
	Prize        string   `json:"prize"`
	Requirements []string `json:"requirements"`
	Targeted     bool     `json:"targeted"`
	CodeEvidence string   `json:"code_evidence"`
	InReadme     bool     `json:"in_readme"`
	InVideo      bool     `json:"in_video"`
}

type Judge struct {
	Name       string `json:"name"`
	Role       string `json:"role"`
	Org        string `json:"org"`
	CaresAbout string `json:"cares_about"`
}

type IdeasFile struct {
	Ideas []Idea `json:"ideas"`
}

type Idea struct {
	ID             string             `json:"id"`
	Title          string             `json:"title"`
	OneLiner       string             `json:"one_liner"`
	MagicMoment    string             `json:"magic_moment"`
	TargetBounties []string           `json:"target_bounties"`
	RubricScores   map[string]float64 `json:"rubric_scores"`
	Feasibility    float64            `json:"feasibility"`
	DemoImpact     float64            `json:"demo_impact"`
	RiskScore      float64            `json:"risk_score"`
	WeightedTotal  float64            `json:"weighted_total"`
	Risks          []string           `json:"risks"`
	Selected       bool               `json:"selected"`
}

type Blueprint struct {
	Frozen         bool       `json:"frozen"`
	SelectedIdeaID string     `json:"selected_idea_id"`
	Title          string     `json:"title"`
	OneLiner       string     `json:"one_liner"`
	MagicMoment    string     `json:"magic_moment"`
	VerticalSlice  []string   `json:"vertical_slice"`
	OutOfScope     []string   `json:"out_of_scope"`
	Stack          []string   `json:"stack"`
	DemoModeSpec   string     `json:"demo_mode_spec"`
	Contracts      []Contract `json:"contracts"`
	Decisions      []Decision `json:"decisions"`
}

type Contract struct {
	Name     string `json:"name"`
	Method   string `json:"method"`
	Path     string `json:"path"`
	Request  string `json:"request"`
	Response string `json:"response"`
	Owner    string `json:"owner"`
	Frozen   bool   `json:"frozen"`
}

type Decision struct {
	Timestamp time.Time `json:"timestamp"`
	Author    string    `json:"author"`
	Decision  string    `json:"decision"`
	Rationale string    `json:"rationale"`
}

type TasksFile struct {
	Tasks []Task `json:"tasks"`
}

type Task struct {
	ID         string    `json:"id"`
	Title      string    `json:"title"`
	Phase      string    `json:"phase"`
	Status     string    `json:"status"`
	Owner      string    `json:"owner"`
	Priority   int       `json:"priority"`
	OwnedPaths []string  `json:"owned_paths"`
	Notes      string    `json:"notes"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type Submission struct {
	Tagline         string         `json:"tagline"`
	Inspiration     string         `json:"inspiration"`
	WhatItDoes      string         `json:"what_it_does"`
	HowWeBuiltIt    string         `json:"how_we_built_it"`
	Challenges      string         `json:"challenges"`
	Accomplishments string         `json:"accomplishments"`
	WhatWeLearned   string         `json:"what_we_learned"`
	WhatsNext       string         `json:"whats_next"`
	PitchSegments   []PitchSegment `json:"pitch_segments"`
	QA              []QA           `json:"qa"`
	JudgeReports    []JudgeReport  `json:"judge_reports"`
}

type PitchSegment struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	Seconds   int    `json:"seconds"`
	Script    string `json:"script"`
	VisualCue string `json:"visual_cue"`
}

type QA struct {
	ID       string `json:"id"`
	Persona  string `json:"persona"`
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

type JudgeReport struct {
	EvaluatedAt    time.Time       `json:"evaluated_at"`
	EstimatedTotal float64         `json:"estimated_total"`
	Personas       []PersonaReport `json:"personas"`
	Summary        string          `json:"summary"`
}

type PersonaReport struct {
	Persona   string             `json:"persona"`
	Scores    map[string]float64 `json:"scores"`
	Strengths []string           `json:"strengths"`
	Gaps      []string           `json:"gaps"`
	FixFirst  string             `json:"fix_first"`
}

type PostMortem struct {
	HackathonName string    `json:"hackathon_name"`
	ProjectName   string    `json:"project_name"`
	Mode          string    `json:"mode"`
	Preset        string    `json:"preset"`
	RecordedAt    time.Time `json:"recorded_at"`
	Placement     string    `json:"placement"`
	FinalScore    float64   `json:"final_score"`
	Worked        []string  `json:"worked"`
	Broke         []string  `json:"broke"`
	JudgeFeedback []string  `json:"judge_feedback"`
	NextTimeRules []string  `json:"next_time_rules"`
}

type State struct {
	Config     Config     `json:"config"`
	Brief      Brief      `json:"brief"`
	Ideas      IdeasFile  `json:"ideas"`
	Blueprint  Blueprint  `json:"blueprint"`
	Tasks      TasksFile  `json:"tasks"`
	Submission Submission `json:"submission"`
}

var Phases = []string{"recon", "ideate", "blueprint", "build", "polish", "package", "judge"}

func ValidPhase(p string) bool {
	for _, x := range Phases {
		if x == p {
			return true
		}
	}
	return false
}
func NextPhase(p string) string {
	for i, x := range Phases {
		if x == p && i+1 < len(Phases) {
			return Phases[i+1]
		}
	}
	return p
}
