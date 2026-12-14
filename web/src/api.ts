import { useEffect, useState } from 'react';
import type { Blueprint, Brief, Config, Decision, Idea, PostMortem, PreflightReport, Submission, Task, WarRoomPayload } from './types';


export function normalizePayload(payload: WarRoomPayload): WarRoomPayload {
  const state = payload.state;
  state.config.members ??= [];
  state.config.time_blocks ??= [];
  state.brief.hard_rules ??= [];
  state.brief.rubric ??= [];
  state.brief.bounties ??= [];
  state.brief.judges ??= [];
  state.brief.market_intel ??= { past_winners: [], competitors: [], winning_angles: [], pain_proof_stats: [], sources: [] };
  state.brief.market_intel.past_winners ??= [];
  state.brief.market_intel.competitors ??= [];
  state.brief.market_intel.winning_angles ??= [];
  state.brief.market_intel.pain_proof_stats ??= [];
  state.brief.market_intel.sources ??= [];
  state.ideas.ideas ??= [];
  state.blueprint.vertical_slice ??= [];
  state.blueprint.out_of_scope ??= [];
  state.blueprint.stack ??= [];
  state.blueprint.contracts ??= [];
  state.blueprint.decisions ??= [];
  state.tasks.tasks ??= [];
  state.submission.pitch_segments ??= [];
  state.submission.qa ??= [];
  state.submission.judge_reports ??= [];
  for (const bounty of state.brief.bounties) bounty.requirements ??= [];
  for (const report of state.submission.judge_reports) {
    report.personas ??= [];
    for (const persona of report.personas) {
      persona.scores ??= {};
      persona.strengths ??= [];
      persona.gaps ??= [];
    }
  }
  for (const idea of state.ideas.ideas) {
    idea.target_bounties ??= [];
    idea.rubric_scores ??= {};
    idea.risks ??= [];
  }
  for (const member of state.config.members) member.owned_paths ??= [];
  for (const task of state.tasks.tasks) task.owned_paths ??= [];
  payload.server.lan_urls ??= [];
  return payload;
}

type ErrorListener = (message: string) => void;
const errorListeners = new Set<ErrorListener>();

export function onApiError(listener: ErrorListener) {
  errorListeners.add(listener);
  return () => { errorListeners.delete(listener); };
}

function reportApiError(message: string) {
  for (const fn of errorListeners) fn(message);
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  try {
    const res = await fetch(path, {
      ...init,
      headers: init?.body ? { 'Content-Type': 'application/json', ...(init?.headers ?? {}) } : init?.headers,
    });
    const text = await res.text();
    const data = text ? JSON.parse(text) : null;
    if (!res.ok) {
      const msg = data?.error ?? `${res.status} ${res.statusText}`;
      if (init?.method && init.method !== 'GET') reportApiError(msg);
      throw new Error(msg);
    }
    return data as T;
  } catch (err) {
    const msg = err instanceof Error ? err.message : 'Error de red';
    if (init?.method && init.method !== 'GET') reportApiError(msg);
    throw err;
  }
}

export function useWarRoomState() {
  const [payload, setPayload] = useState<WarRoomPayload | null>(null);
  const [error, setError] = useState<string>('');
  const [connected, setConnected] = useState(false);

  useEffect(() => {
    let cancelled = false;
    request<WarRoomPayload>('/api/state')
      .then((data) => { if (!cancelled) setPayload(normalizePayload(data)); })
      .catch((err) => { if (!cancelled) setError(err.message); });
    const source = new EventSource('/api/events');
    source.addEventListener('state', (event) => {
      try {
        setPayload(normalizePayload(JSON.parse((event as MessageEvent).data)));
        setConnected(true);
        setError('');
      } catch (err) {
        setError(err instanceof Error ? err.message : 'invalid event payload');
      }
    });
    source.onerror = () => setConnected(false);
    source.onopen = () => setConnected(true);
    return () => { cancelled = true; source.close(); };
  }, []);

  return { payload, error, connected };
}

export const api = {
  state: () => request<WarRoomPayload>('/api/state'),
  updateConfig: (patch: Partial<Config>) => request<Config>('/api/config', { method: 'PUT', body: JSON.stringify(patch) }),
  setPhase: (body: { phase?: string; next?: boolean }) => request<Config>('/api/phase', { method: 'POST', body: JSON.stringify(body) }),
  saveBrief: (brief: Brief) => request<Brief>('/api/brief', { method: 'PUT', body: JSON.stringify(brief) }),
  ingestReconUrl: (url: string) => request<{ url: string; title: string; detected_prizes: string[]; video_hints: string[]; saved_markdown: string }>('/api/recon/ingest', { method: 'POST', body: JSON.stringify({ url }) }),
  saveIdea: (idea: Partial<Idea>) => request<Idea>('/api/ideas', { method: 'POST', body: JSON.stringify(idea) }),
  deleteIdea: (id: string) => request<{ deleted: string }>(`/api/ideas/${encodeURIComponent(id)}`, { method: 'DELETE' }),
  selectIdea: (id: string) => request<{ selected: string }>(`/api/ideas/${encodeURIComponent(id)}/select`, { method: 'POST', body: '{}' }),
  saveBlueprint: (blueprint: Blueprint) => request<Blueprint>('/api/blueprint', { method: 'PUT', body: JSON.stringify(blueprint) }),
  freezeBlueprint: (frozen: boolean) => request<Blueprint>('/api/blueprint/freeze', { method: 'POST', body: JSON.stringify({ frozen }) }),
  addDecision: (decision: Partial<Decision>) => request<Decision>('/api/blueprint/decisions', { method: 'POST', body: JSON.stringify(decision) }),
  createTask: (task: Partial<Task>) => request<Task>('/api/tasks', { method: 'POST', body: JSON.stringify(task) }),
  patchTask: (id: string, patch: Partial<Task>) => request<Task>(`/api/tasks/${encodeURIComponent(id)}`, { method: 'PATCH', body: JSON.stringify(patch) }),
  deleteTask: (id: string) => request<{ deleted: string }>(`/api/tasks/${encodeURIComponent(id)}`, { method: 'DELETE' }),
  saveSubmission: (submission: Submission) => request<Submission>('/api/submission', { method: 'PUT', body: JSON.stringify(submission) }),
  preflight: (member?: string) => request<PreflightReport>('/api/preflight', { method: 'POST', body: JSON.stringify({ member: member ?? '' }) }),
  exportSubmission: (format: string, write = false) => request<{ files: Record<string, string>; written: string[] }>('/api/export', { method: 'POST', body: JSON.stringify({ format, write }) }),
  scaffoldHyperFrames: () => request<{ dir: string; written: string[] }>('/api/export/hyperframes-scaffold', { method: 'POST', body: '{}' }),
  getDemoKit: (lang: 'ts' | 'js' = 'ts') => request<{ filename: string; code: string }>(`/api/demo-kit?lang=${lang}`),
  getPostMortem: () => request<PostMortem>('/api/postmortem'),
  savePostMortem: (postmortem: PostMortem) => request<PostMortem>('/api/postmortem', { method: 'PUT', body: JSON.stringify(postmortem) }),
};

export function cx(...parts: Array<string | false | null | undefined>) {
  return parts.filter(Boolean).join(' ');
}

export function lines(value: string): string[] {
  return value.split('\n').map((x) => x.trim()).filter(Boolean);
}

export function unlines(value: string[] | undefined | null): string {
  return (value ?? []).join('\n');
}
