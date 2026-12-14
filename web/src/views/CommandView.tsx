import { useEffect, useMemo, useState } from 'react';
import {
  ArrowRight,
  Check,
  CheckCircle,
  ClockCountdown,
  FloppyDisk,
  Globe,
  ListChecks,
  Medal,
  MicrophoneStage,
  PencilSimple,
  Scales,
  ShieldCheck,
  Sparkle,
  Target,
  Trophy,
  VideoCamera,
} from '@phosphor-icons/react';
import { api, cx } from '../api';
import { BenchSection } from '../components/HudPanel';
import { MissionCountdown } from '../components/MissionCountdown';
import { PHASE_LABELS, TapeDeck } from '../components/TapeDeck';
import type { ViewKey } from '../components/Sidebar';
import type { Task, WarRoomPayload } from '../types';

export function CommandView({
  payload,
  onNavigate,
}: {
  payload: WarRoomPayload;
  onNavigate: (view: ViewKey) => void;
}) {
  const { state, status } = payload;
  const cfg = state.config;
  const tasks = state.tasks.tasks ?? [];
  const rubric = state.brief.rubric ?? [];
  const [saving, setSaving] = useState(false);
  const [savedToast, setSavedToast] = useState(false);
  const [form, setForm] = useState({
    deploy_url: cfg.deploy_url,
    demo_mode_path: cfg.demo_mode_path,
    repo_url: cfg.repo_url,
    video_path: cfg.video_path,
  });

  useEffect(() => {
    setForm({
      deploy_url: cfg.deploy_url,
      demo_mode_path: cfg.demo_mode_path,
      repo_url: cfg.repo_url,
      video_path: cfg.video_path,
    });
  }, [cfg.deploy_url, cfg.demo_mode_path, cfg.repo_url, cfg.video_path]);

  const projected = useMemo(() => {
    const weight = rubric.reduce((sum, r) => sum + (Number(r.weight) || 0), 0) || 1;
    return rubric.reduce((sum, r) => sum + (Number(r.score) || 0) * (Number(r.weight) || 0), 0) / weight;
  }, [rubric]);

  const totalTasks = Object.values(status.tasks ?? {}).reduce((a, b) => a + b, 0);
  const doneTasks = status.tasks?.done ?? 0;

  async function saveTargets() {
    setSaving(true);
    try {
      await api.updateConfig(form);
      setSavedToast(true);
      window.setTimeout(() => setSavedToast(false), 1600);
    } finally {
      setSaving(false);
    }
  }

  async function toggleTask(task: Task) {
    await api.patchTask(task.id, { status: task.status === 'done' ? 'todo' : 'done' });
  }

  const kpis = [
    {
      label: 'Puntaje estimado',
      value: `${projected.toFixed(1)}`,
      suffix: '/ 10',
      icon: Trophy,
      tone: 'bg-accent-soft text-accent-text',
    },
    {
      label: 'Evidencia de rúbrica',
      value: `${status.rubric_coverage_percent.toFixed(0)}%`,
      suffix: 'cubierto',
      icon: Target,
      tone: 'bg-pass-soft text-pass',
    },
    {
      label: 'Tareas completadas',
      value: `${doneTasks}`,
      suffix: `de ${totalTasks}`,
      icon: CheckCircle,
      tone: 'bg-track text-ink',
    },
    {
      label: 'Premios de sponsors',
      value: `${status.targeted_bounties}`,
      suffix: 'en mira',
      icon: Medal,
      tone: 'bg-warn-soft text-warn',
    },
  ];

  return (
    <div className="space-y-6">
      <TapeDeck payload={payload} />

      {/* Hero Countdown + Next Recommended Move */}
      <div className="hf-card p-6 lg:p-7">
        <div className="grid gap-6 lg:grid-cols-[1.15fr_1fr] lg:items-center">
          <div>
            <div className="inline-flex items-center gap-2 text-xs font-medium text-muted">
              <ClockCountdown size={16} weight="duotone" className="text-accent-text" aria-hidden="true" />
              <span>Tiempo restante · Cierre {new Date(cfg.deadline).toLocaleString('es')}</span>
            </div>
            <MissionCountdown deadline={cfg.deadline} isOverdue={status.is_overdue} />
            <div className="mt-4 flex flex-wrap items-center gap-2">
              <span className="ki-pill">
                <span aria-hidden="true" className={cx('ki-led', status.is_feature_freeze ? 'ki-led-fail' : 'ki-led-off')} />
                Freeze: {new Date(cfg.feature_freeze_at).toLocaleTimeString('es', { hour: '2-digit', minute: '2-digit' })}
              </span>
              <span className="ki-pill">
                <span aria-hidden="true" className={cx('ki-led', status.is_early_submit_window ? 'ki-led-accent' : 'ki-led-off')} />
                Entrega temprana:{' '}
                {new Date(cfg.early_submit_at).toLocaleTimeString('es', { hour: '2-digit', minute: '2-digit' })}
              </span>
              <span className="ki-pill ki-pill-accent">
                Fase: {PHASE_LABELS[cfg.current_phase] ?? cfg.current_phase}
              </span>
            </div>
          </div>

          <div className="rounded-[12px] border border-groove bg-track p-5">
            <div className="inline-flex items-center gap-1.5 text-xs font-semibold text-accent-text">
              <Sparkle size={15} weight="duotone" aria-hidden="true" />
              Siguiente paso recomendado
            </div>
            <h1 className="font-display mt-2 text-xl font-bold leading-snug tracking-[-0.02em] text-ink lg:text-2xl">
              {status.next_action}
            </h1>
            <div className="mt-5 flex flex-wrap gap-2.5">
              <button className="ki-btn ki-btn-primary" onClick={() => void api.setPhase({ next: true })}>
                Avanzar de fase
                <ArrowRight size={15} weight="bold" aria-hidden="true" />
              </button>
              <button className="ki-btn" onClick={() => onNavigate('preflight')}>
                <ShieldCheck size={16} weight="duotone" aria-hidden="true" />
                Revisar checklist
              </button>
              <button className="ki-btn" onClick={() => onNavigate('pitch')}>
                <MicrophoneStage size={16} weight="duotone" aria-hidden="true" />
                Ensayar pitch
              </button>
            </div>
          </div>
        </div>
      </div>

      {/* 4 Friendly KPI Cards */}
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        {kpis.map((kpi) => {
          const Icon = kpi.icon;
          return (
            <div key={kpi.label} className="hf-card flex items-center gap-4 p-4">
              <span aria-hidden="true" className={cx('grid h-11 w-11 shrink-0 place-items-center rounded-[11px]', kpi.tone)}>
                <Icon size={22} weight="duotone" />
              </span>
              <div className="min-w-0">
                <div className="truncate text-xs font-medium text-muted">{kpi.label}</div>
                <div className="font-mono-tech mt-0.5 text-2xl font-bold text-ink">
                  {kpi.value} <span className="font-body text-xs font-medium text-muted">{kpi.suffix}</span>
                </div>
              </div>
            </div>
          );
        })}
      </div>

      {/* Main Two-Column Friendly Workspace */}
      <div className="grid gap-6 lg:grid-cols-[1.2fr_1fr]">
        <div className="min-w-0 space-y-6">
          <BenchSection
            title="Tus tareas rápidas"
            subtitle="Marca lo que ya terminaste para mantener el ritmo del equipo y los agentes."
            meta={`${doneTasks}/${totalTasks} listas`}
            icon={<ListChecks size={20} weight="duotone" />}
            actions={
              <button className="ki-btn" onClick={() => onNavigate('ops')}>
                Ver tablero completo
              </button>
            }
          >
            <div className="divide-y divide-groove-soft">
              {tasks.slice(0, 7).map((t) => {
                const done = t.status === 'done';
                return (
                  <div key={t.id} className="flex items-center justify-between gap-3 py-1">
                    <button
                      role="checkbox"
                      aria-checked={done}
                      onClick={() => void toggleTask(t)}
                      className="flex min-h-[42px] min-w-0 flex-1 items-center gap-3 rounded-[8px] px-1 text-left transition-colors hover:bg-track"
                    >
                      <span
                        aria-hidden="true"
                        className={cx(
                          'grid h-5 w-5 shrink-0 place-items-center rounded-[6px] border transition-colors',
                          done
                            ? 'border-pass bg-pass text-white'
                            : 'border-groove-strong bg-white text-transparent',
                        )}
                      >
                        <Check size={12} weight="bold" aria-hidden="true" />
                      </span>
                      <span
                        className={cx(
                          'truncate text-sm',
                          done ? 'text-muted line-through' : 'font-medium text-ink',
                        )}
                      >
                        {t.title}
                      </span>
                    </button>
                    <span className="ki-pill shrink-0">{PHASE_LABELS[t.phase] ?? t.phase}</span>
                  </div>
                );
              })}
              {tasks.length === 0 && (
                <div className="py-8 text-center">
                  <ListChecks size={30} weight="duotone" className="mx-auto text-muted" aria-hidden="true" />
                  <p className="mt-2 text-sm text-muted">
                    Todavía no hay tareas cargadas. Agrégalas en Tareas o deja que tu agente las cree.
                  </p>
                </div>
              )}
            </div>
          </BenchSection>

          <BenchSection
            title="Links clave de tu proyecto"
            subtitle="Estos links se validan automáticamente en el Checklist antes de entregar."
            meta={savedToast ? 'Guardado' : undefined}
            icon={<Globe size={20} weight="duotone" />}
            actions={
              <button className="ki-btn ki-btn-dark" onClick={saveTargets} disabled={saving}>
                <FloppyDisk size={15} weight="duotone" aria-hidden="true" />
                {saving ? 'Guardando…' : 'Guardar links'}
              </button>
            }
          >
            <div className="grid gap-3.5 sm:grid-cols-2">
              <label>
                <span className="ki-label">URL del deploy en vivo</span>
                <input
                  className="ki-input mono"
                  value={form.deploy_url}
                  onChange={(e) => setForm({ ...form, deploy_url: e.target.value })}
                  placeholder="https://tu-app.vercel.app"
                />
              </label>
              <label>
                <span className="ki-label">Ruta de Modo Demo</span>
                <input
                  className="ki-input mono"
                  value={form.demo_mode_path}
                  onChange={(e) => setForm({ ...form, demo_mode_path: e.target.value })}
                  placeholder="/?demo=1"
                />
              </label>
              <label>
                <span className="ki-label">Repositorio GitHub</span>
                <input
                  className="ki-input mono"
                  value={form.repo_url}
                  onChange={(e) => setForm({ ...form, repo_url: e.target.value })}
                  placeholder="https://github.com/org/repo"
                />
              </label>
              <label>
                <span className="ki-label inline-flex items-center gap-1.5">
                  <VideoCamera size={14} weight="duotone" aria-hidden="true" />
                  Archivo del video demo
                </span>
                <input
                  className="ki-input mono"
                  value={form.video_path}
                  onChange={(e) => setForm({ ...form, video_path: e.target.value })}
                  placeholder="demo.mp4"
                />
              </label>
            </div>
          </BenchSection>
        </div>

        <aside className="min-w-0">
          <BenchSection
            title="Cómo evalúa el jurado"
            subtitle="Cada criterio con evidencia concreta te acerca al primer puesto."
            meta={`${rubric.length} criterios`}
            icon={<Scales size={20} weight="duotone" />}
            actions={
              <button className="ki-btn" onClick={() => onNavigate('recon')}>
                <PencilSimple size={15} weight="duotone" aria-hidden="true" />
                Editar
              </button>
            }
          >
            <div className="space-y-3">
              {rubric.map((r, i) => (
                <div key={r.id || i} className="rounded-[10px] border border-groove-soft bg-track p-3.5">
                  <div className="flex items-center justify-between gap-3">
                    <div className="flex min-w-0 items-center gap-2">
                      <span aria-hidden="true" className={cx('ki-led', r.evidence ? 'ki-led-pass' : 'ki-led-warn')} />
                      <span className="truncate text-sm font-semibold text-ink">{r.name}</span>
                    </div>
                    <span className="font-mono-tech shrink-0 text-xs font-bold text-ink">
                      {r.weight}% · {r.score.toFixed(1)}/10
                    </span>
                  </div>
                  <div className="mt-2 h-1.5 w-full overflow-hidden rounded-full bg-well">
                    <div
                      className="h-full rounded-full bg-accent-text"
                      style={{ width: `${Math.min(100, Math.max(0, r.score * 10))}%` }}
                    />
                  </div>
                  <p className="font-body mt-2 text-xs text-muted">
                    {r.evidence || 'Sin evidencia cargada todavía — agrega una prueba en Recon.'}
                  </p>
                </div>
              ))}
            </div>
          </BenchSection>
        </aside>
      </div>
    </div>
  );
}
