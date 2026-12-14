export type Phase = 'recon' | 'ideate' | 'blueprint' | 'build' | 'polish' | 'package' | 'judge';
export type TaskStatus = 'todo' | 'in_progress' | 'blocked' | 'done';

export interface Member {
  id: string;
  name: string;
  role: string;
  agent: string;
  owned_paths: string[];
}

export interface TimeBlock {
  phase: Phase;
  label: string;
  start_offset_hours: number;
  end_offset_hours: number;
  milestone: string;
}

export interface Config {
  schema_version: string;
  project_name: string;
  hackathon_name: string;
  mode: 'solo' | 'team';
  preset: 'mixed' | 'ai-agents' | 'saas' | 'web3';
  current_phase: Phase;
  started_at: string;
  deadline: string;
  duration_hours: number;
  feature_freeze_at: string;
  early_submit_at: string;
  members: Member[];
  time_blocks: TimeBlock[];
  deploy_url: string;
  demo_mode_path: string;
  repo_url: string;
  video_path: string;
}

export interface HardRule {
  id: string;
  description: string;
  check_type: string;
  value: string;
  satisfied: boolean;
}

export interface RubricItem {
  id: string;
  name: string;
  weight: number;
  description: string;
  evidence: string;
  score: number;
}

export interface Bounty {
  id: string;
  sponsor: string;
  prize: string;
  requirements: string[];
  targeted: boolean;
  code_evidence: string;
  in_readme: boolean;
  in_video: boolean;
}

export interface Judge {
  name: string;
  role: string;
  org: string;
  cares_about: string;
}

export interface Competitor {
  name: string;
  weakness: string;
  url: string;
}

export interface WinningAngle {
  title: string;
  why_now: string;
  saturation: 'low' | 'medium' | 'high' | string;
  source: string;
}

export interface MarketIntel {
  past_winners: string[];
  competitors: Competitor[];
  winning_angles: WinningAngle[];
  pain_proof_stats: string[];
  sources: string[];
}

export interface Brief {
  theme: string;
  track: string;
  max_video_seconds: number;
  submission_url: string;
  hard_rules: HardRule[];
  rubric: RubricItem[];
  bounties: Bounty[];
  judges: Judge[];
  market_intel: MarketIntel;
  notes: string;
}

export interface Idea {
  id: string;
  title: string;
  one_liner: string;
  magic_moment: string;
  target_bounties: string[];
  rubric_scores: Record<string, number>;
  feasibility: number;
  demo_impact: number;
  risk_score: number;
  weighted_total: number;
  risks: string[];
  selected: boolean;
}

export interface Contract {
  name: string;
  method: string;
  path: string;
  request: string;
  response: string;
  owner: string;
  frozen: boolean;
}

export interface Decision {
  timestamp: string;
  author: string;
  decision: string;
  rationale: string;
}

export interface Blueprint {
  frozen: boolean;
  selected_idea_id: string;
  title: string;
  one_liner: string;
  magic_moment: string;
  vertical_slice: string[];
  out_of_scope: string[];
  stack: string[];
  demo_mode_spec: string;
  contracts: Contract[];
  decisions: Decision[];
}

export interface Task {
  id: string;
  title: string;
  phase: Phase | string;
  status: TaskStatus;
  owner: string;
  priority: number;
  owned_paths: string[];
  notes: string;
  created_at: string;
  updated_at: string;
}

export interface PitchSegment {
  id: string;
  label: string;
  seconds: number;
  script: string;
  visual_cue: string;
}

export interface QA {
  id: string;
  persona: string;
  question: string;
  answer: string;
}

export interface PersonaReport {
  persona: string;
  scores: Record<string, number>;
  strengths: string[];
  gaps: string[];
  fix_first: string;
}

export interface JudgeReport {
  evaluated_at: string;
  estimated_total: number;
  personas: PersonaReport[];
  summary: string;
}

export interface Submission {
  tagline: string;
  inspiration: string;
  what_it_does: string;
  how_we_built_it: string;
  challenges: string;
  accomplishments: string;
  what_we_learned: string;
  whats_next: string;
  pitch_segments: PitchSegment[];
  qa: QA[];
  judge_reports: JudgeReport[];
}

export interface PostMortem {
  hackathon_name: string;
  project_name: string;
  mode: string;
  preset: string;
  recorded_at: string;
  placement: string;
  final_score: number;
  worked: string[];
  broke: string[];
  judge_feedback: string[];
  next_time_rules: string[];
}

export interface State {
  config: Config;
  brief: Brief;
  ideas: { ideas: Idea[] };
  blueprint: Blueprint;
  tasks: { tasks: Task[] };
  submission: Submission;
}

export interface Status {
  remaining_seconds: number;
  remaining_human: string;
  active_block?: TimeBlock;
  progress_percent: number;
  is_feature_freeze: boolean;
  is_early_submit_window: boolean;
  is_overdue: boolean;
  tasks: Record<TaskStatus, number>;
  rubric_coverage_percent: number;
  targeted_bounties: number;
  next_action: string;
}

export interface PreflightCheck {
  id: string;
  name: string;
  status: 'pass' | 'warn' | 'fail' | 'skip';
  severity: 'blocker' | 'warning';
  message: string;
  details?: string[];
  remediation?: string;
}

export interface PreflightReport {
  passed: boolean;
  blockers: number;
  warnings: number;
  checks: PreflightCheck[];
}

export interface ServerInfo {
  host: string;
  port: number;
  lan_urls: string[];
  connected_clients: number;
  version: string;
}

export interface WarRoomPayload {
  event: string;
  timestamp: string;
  state: State;
  status: Status;
  server: ServerInfo;
}
