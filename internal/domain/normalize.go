package domain

func nonNil[T any](v []T) []T {
	if v == nil {
		return []T{}
	}
	return v
}

func (c *Config) Normalize() {
	c.Members = nonNil(c.Members)
	c.TimeBlocks = nonNil(c.TimeBlocks)
	for i := range c.Members {
		c.Members[i].OwnedPaths = nonNil(c.Members[i].OwnedPaths)
	}
}

func (m *MarketIntel) Normalize() {
	m.PastWinners = nonNil(m.PastWinners)
	m.Competitors = nonNil(m.Competitors)
	m.WinningAngles = nonNil(m.WinningAngles)
	m.PainProofStats = nonNil(m.PainProofStats)
	m.Sources = nonNil(m.Sources)
}

func (b *Brief) Normalize() {
	b.HardRules = nonNil(b.HardRules)
	b.Rubric = nonNil(b.Rubric)
	b.Bounties = nonNil(b.Bounties)
	b.Judges = nonNil(b.Judges)
	for i := range b.Bounties {
		b.Bounties[i].Requirements = nonNil(b.Bounties[i].Requirements)
	}
	b.MarketIntel.Normalize()
}

func (f *IdeasFile) Normalize() {
	f.Ideas = nonNil(f.Ideas)
	for i := range f.Ideas {
		f.Ideas[i].TargetBounties = nonNil(f.Ideas[i].TargetBounties)
		f.Ideas[i].Risks = nonNil(f.Ideas[i].Risks)
		if f.Ideas[i].RubricScores == nil {
			f.Ideas[i].RubricScores = map[string]float64{}
		}
	}
}

func (b *Blueprint) Normalize() {
	b.VerticalSlice = nonNil(b.VerticalSlice)
	b.OutOfScope = nonNil(b.OutOfScope)
	b.Stack = nonNil(b.Stack)
	b.Contracts = nonNil(b.Contracts)
	b.Decisions = nonNil(b.Decisions)
}

func (f *TasksFile) Normalize() {
	f.Tasks = nonNil(f.Tasks)
	for i := range f.Tasks {
		f.Tasks[i].OwnedPaths = nonNil(f.Tasks[i].OwnedPaths)
	}
}

func (s *Submission) Normalize() {
	s.PitchSegments = nonNil(s.PitchSegments)
	s.QA = nonNil(s.QA)
	s.JudgeReports = nonNil(s.JudgeReports)
	for i := range s.JudgeReports {
		s.JudgeReports[i].Personas = nonNil(s.JudgeReports[i].Personas)
		for j := range s.JudgeReports[i].Personas {
			if s.JudgeReports[i].Personas[j].Scores == nil {
				s.JudgeReports[i].Personas[j].Scores = map[string]float64{}
			}
			s.JudgeReports[i].Personas[j].Strengths = nonNil(s.JudgeReports[i].Personas[j].Strengths)
			s.JudgeReports[i].Personas[j].Gaps = nonNil(s.JudgeReports[i].Personas[j].Gaps)
		}
	}
}

func (p *PostMortem) Normalize() {
	p.Worked = nonNil(p.Worked)
	p.Broke = nonNil(p.Broke)
	p.JudgeFeedback = nonNil(p.JudgeFeedback)
	p.NextTimeRules = nonNil(p.NextTimeRules)
}

func (s *State) Normalize() {
	s.Config.Normalize()
	s.Brief.Normalize()
	s.Ideas.Normalize()
	s.Blueprint.Normalize()
	s.Tasks.Normalize()
	s.Submission.Normalize()
}
