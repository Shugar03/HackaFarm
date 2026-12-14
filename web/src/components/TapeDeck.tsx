import {
  Blueprint,
  CheckCircle,
  Compass,
  FlagCheckered,
  Gavel,
  Hammer,
  Lightbulb,
  Package,
  Sparkle,
} from '@phosphor-icons/react';
import { api, cx } from '../api';
import type { Phase, WarRoomPayload } from '../types';

export const PHASE_LABELS: Record<string, string> = {
  recon: 'Recon',
  ideate: 'Ideación',
  blueprint: 'Plan',
  build: 'Build',
  polish: 'Pulido',
  package: 'Entrega',
  judge: 'Jurado',
};

const PHASE_ICONS: Record<string, typeof Compass> = {
  recon: Compass,
  ideate: Lightbulb,
  blueprint: Blueprint,
  build: Hammer,
  polish: Sparkle,
  package: Package,
  judge: Gavel,
};

export function TapeDeck({ payload }: { payload: WarRoomPayload }) {
  const cfg = payload.state.config;
  const status = payload.status;
  const blocks = cfg.time_blocks ?? [];
  const duration = cfg.duration_hours || 24;
  const startMs = new Date(cfg.started_at).getTime();

  const freezePct = Math.max(
    5,
    Math.min(93, ((new Date(cfg.feature_freeze_at).getTime() - startMs) / 3_600_000 / duration) * 100),
  );
  const playheadPct = Math.max(0, Math.min(100, status.progress_percent));
  const currentIdx = blocks.findIndex((b) => b.phase === cfg.current_phase);

  async function jumpPhase(phase: Phase) {
    await api.setPhase({ phase });
  }

  return (
    <section
      aria-label="Ruta de fases de la hackathon"
      className="hf-card mb-6 p-4 lg:p-5"
    >
      <div className="mb-3 flex flex-wrap items-center justify-between gap-2 text-xs text-muted">
        <div className="flex items-center gap-2 font-medium text-ink">
          <FlagCheckered size={16} weight="duotone" className="text-accent-text" aria-hidden="true" />
          <span>Tu ruta de {duration.toFixed(0)} horas</span>
          <span className="ki-pill">Perfil {cfg.preset}</span>
        </div>
        <div className="flex items-center gap-2">
          <span>
            Estás en <strong className="text-ink">{PHASE_LABELS[cfg.current_phase] ?? cfg.current_phase}</strong>
          </span>
          <span aria-hidden="true">·</span>
          <span className="font-mono-tech font-semibold text-ink">{status.progress_percent.toFixed(0)}% del tiempo</span>
        </div>
      </div>

      {/* Friendly clickable phase steps */}
      <div className="grid grid-cols-2 gap-2 sm:grid-cols-4 lg:grid-cols-7">
        {blocks.map((block, index) => {
          const Icon = PHASE_ICONS[block.phase] ?? Compass;
          const active = cfg.current_phase === block.phase;
          const done = currentIdx >= 0 && index < currentIdx;

          return (
            <button
              key={block.phase}
              onClick={() => void jumpPhase(block.phase)}
              aria-pressed={active}
              title={block.milestone}
              className={cx(
                'flex min-h-[60px] flex-col justify-between rounded-[10px] border p-2.5 text-left transition-all',
                active
                  ? 'border-accent bg-accent-soft shadow-xs'
                  : done
                    ? 'border-pass-border bg-pass-soft/60 hover:border-pass'
                    : 'border-groove bg-track hover:border-groove-strong hover:bg-white',
              )}
            >
              <div className="flex items-center justify-between gap-1.5">
                <span
                  className={cx(
                    'inline-flex items-center gap-1.5 text-xs font-bold',
                    active ? 'text-accent-text' : done ? 'text-pass' : 'text-ink',
                  )}
                >
                  {done ? (
                    <CheckCircle size={15} weight="duotone" aria-hidden="true" />
                  ) : (
                    <Icon size={15} weight="duotone" aria-hidden="true" />
                  )}
                  <span className="truncate">{PHASE_LABELS[block.phase] ?? block.label}</span>
                </span>
              </div>
              <span className="font-mono-tech mt-1 text-[0.68rem] text-muted">
                {block.start_offset_hours.toFixed(0)}h–{block.end_offset_hours.toFixed(0)}h
              </span>
            </button>
          );
        })}
      </div>

      {/* Clean progress track with non-overlapping Freeze marker */}
      <div className="mt-4">
        <div className="relative h-2 w-full rounded-full bg-well">
          <div
            className="h-full rounded-full bg-accent transition-all"
            style={{ width: `${Math.max(2, playheadPct)}%` }}
          />
          <div
            aria-hidden="true"
            className="absolute -top-1 h-4 w-[2px] rounded-full bg-ink"
            style={{ left: `${freezePct}%` }}
            title="Límite de Feature Freeze"
          />
        </div>
        <div className="mt-1.5 flex items-center justify-between font-mono-tech text-[0.68rem] text-muted">
          <span>Inicio</span>
          <span>
            Freeze:{' '}
            <strong className="text-ink">
              {new Date(cfg.feature_freeze_at).toLocaleTimeString('es', { hour: '2-digit', minute: '2-digit' })}
            </strong>
          </span>
          <span>Cierre ({duration.toFixed(0)}h)</span>
        </div>
      </div>
    </section>
  );
}
