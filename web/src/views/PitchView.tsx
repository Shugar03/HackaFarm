import { useEffect, useMemo, useRef, useState } from 'react';
import {
  ArrowCounterClockwise,
  ArrowsOut,
  ChatCircleText,
  Eye,
  EyeSlash,
  FloppyDisk,
  Gavel,
  MicrophoneStage,
  Pause,
  Play,
  Plus,
  Scroll,
  Trash,
} from '@phosphor-icons/react';
import { api, cx } from '../api';
import { BenchSection } from '../components/HudPanel';
import type { PitchSegment, QA, Submission, WarRoomPayload } from '../types';

function fmt(sec: number) {
  const sign = sec < 0 ? '-' : '';
  const abs = Math.max(0, Math.floor(Math.abs(sec)));
  return `${sign}${String(Math.floor(abs / 60)).padStart(2, '0')}:${String(abs % 60).padStart(2, '0')}`;
}

function personaKey(persona: string) {
  const x = persona.toLowerCase();
  if (x.includes('vc') || x.includes('business') || x.includes('negocio')) return 'vc';
  if (x.includes('devrel') || x.includes('sponsor')) return 'devrel';
  return 'technical';
}

const personaEs: Record<string, string> = {
  all: 'Todos',
  technical: 'Técnico',
  vc: 'Negocio / VC',
  devrel: 'Sponsor / DevRel',
};

export function PitchView({ payload }: { payload: WarRoomPayload }) {
  const [submission, setSubmission] = useState<Submission>(payload.state.submission);
  const [playing, setPlaying] = useState(false);
  const [elapsed, setElapsed] = useState(0);
  const [revealed, setRevealed] = useState<Record<string, boolean>>({});
  const [filter, setFilter] = useState('all');
  const [qaForm, setQaForm] = useState<QA>({ id: '', persona: 'technical', question: '', answer: '' });
  const [saved, setSaved] = useState(false);
  const frame = useRef<HTMLDivElement>(null);

  useEffect(() => setSubmission(payload.state.submission), [payload.state.submission]);
  useEffect(() => {
    if (!playing) return;
    const timer = window.setInterval(() => setElapsed((x) => x + 1), 1000);
    return () => window.clearInterval(timer);
  }, [playing]);

  const segments = submission.pitch_segments ?? [];
  const qaList = submission.qa ?? [];
  const judgeReports = submission.judge_reports ?? [];
  const total = segments.reduce((sum, s) => sum + s.seconds, 0);

  const currentInfo = useMemo(() => {
    let cursor = 0;
    for (const segment of segments) {
      if (elapsed < cursor + segment.seconds) {
        return { segment, start: cursor, remaining: cursor + segment.seconds - elapsed };
      }
      cursor += segment.seconds;
    }
    const last = segments[segments.length - 1];
    return { segment: last, start: Math.max(0, total - (last?.seconds ?? 0)), remaining: 0 };
  }, [elapsed, segments, total]);

  const current = currentInfo.segment;

  function patchSegment(index: number, patch: Partial<PitchSegment>) {
    setSubmission({
      ...submission,
      pitch_segments: segments.map((s, i) => (i === index ? { ...s, ...patch } : s)),
    });
  }

  async function save() {
    await api.saveSubmission(submission);
    setSaved(true);
    window.setTimeout(() => setSaved(false), 1500);
  }

  async function addQA() {
    if (!qaForm.question.trim()) return;
    const item = { ...qaForm, id: qaForm.id || `qa-${Date.now()}` };
    const next = { ...submission, qa: [...qaList, item] };
    setSubmission(next);
    await api.saveSubmission(next);
    setQaForm({ id: '', persona: qaForm.persona, question: '', answer: '' });
  }

  const filteredQA = qaList.filter((qa) => filter === 'all' || personaKey(qa.persona) === filter);

  return (
    <div className="space-y-6">
      <div className="grid gap-6 lg:grid-cols-[1.4fr_1fr]">
        <div ref={frame} className="min-w-0">
          <BenchSection
            headingAs="h1"
            title="Teleprompter para tu pitch"
            subtitle="Ensaya con cronómetro real por bloque para clavar el tiempo exacto frente al jurado."
            meta={`${fmt(elapsed)} / ${fmt(total)}`}
            icon={<MicrophoneStage size={20} weight="duotone" />}
            actions={
              <div className="flex flex-wrap gap-2">
                <button className="ki-btn ki-btn-primary" onClick={() => setPlaying(!playing)}>
                  {playing ? (
                    <Pause size={15} weight="bold" aria-hidden="true" />
                  ) : (
                    <Play size={15} weight="bold" aria-hidden="true" />
                  )}
                  {playing ? 'Pausar' : 'Iniciar'}
                </button>
                <button
                  className="ki-btn"
                  onClick={() => {
                    setPlaying(false);
                    setElapsed(0);
                  }}
                >
                  <ArrowCounterClockwise size={15} weight="bold" aria-hidden="true" />
                  Reiniciar
                </button>
                <button className="ki-btn" onClick={() => void frame.current?.requestFullscreen?.()}>
                  <ArrowsOut size={15} weight="bold" aria-hidden="true" />
                  Pantalla completa
                </button>
              </div>
            }
          >
            <div className="rounded-[12px] bg-stage p-6 text-deck">
              <div className="flex items-center justify-between gap-3 font-mono-tech text-xs text-stage-muted">
                <span className="font-semibold text-accent">{current?.label ?? 'Sin segmento'}</span>
                <span>
                  Bloque {current ? segments.indexOf(current) + 1 : 0}/{segments.length}
                </span>
              </div>

              <div className="font-mono-tech mt-4 text-6xl font-bold tracking-tight text-accent">
                {fmt(currentInfo.remaining)}
              </div>

              <p className="font-display mt-5 min-h-24 text-2xl font-semibold leading-snug text-deck">
                {current?.script || 'Escribe el guion de cada bloque en el editor de la derecha.'}
              </p>

              {current?.visual_cue && (
                <div className="mt-5 rounded-[8px] border border-stage-track bg-white/5 px-3.5 py-2.5 text-sm text-deck/90">
                  <span className="font-mono-tech block text-[0.68rem] text-stage-muted">
                    Qué mostrar en pantalla
                  </span>
                  {current.visual_cue}
                </div>
              )}

              <div className="mt-6 h-2 w-full overflow-hidden rounded-full bg-stage-track">
                <div
                  className="h-full rounded-full bg-accent transition-all"
                  style={{ width: `${total ? Math.min(100, (elapsed / total) * 100) : 0}%` }}
                />
              </div>
            </div>

            <div className="mt-4 grid gap-2 sm:grid-cols-2 lg:grid-cols-4">
              {segments.map((s, i) => (
                <button
                  key={s.id || i}
                  onClick={() =>
                    setElapsed(segments.slice(0, i).reduce((sum, x) => sum + x.seconds, 0))
                  }
                  aria-pressed={s === current}
                  className={cx(
                    'flex min-h-[40px] items-center justify-between rounded-[9px] border px-3 py-2 text-left font-mono-tech text-xs transition-colors',
                    s === current
                      ? 'border-accent bg-accent-soft font-bold text-accent-text'
                      : 'border-groove bg-track text-muted hover:border-groove-strong hover:text-ink',
                  )}
                >
                  <span className="truncate">{s.label}</span>
                  <span>{s.seconds}s</span>
                </button>
              ))}
            </div>
          </BenchSection>
        </div>

        <div className="min-w-0">
          <BenchSection
            title="Editor de guion"
            subtitle="Ajusta duración, texto y qué mostrar en cada escena."
            meta={saved ? 'Guardado' : `${total}s`}
            icon={<Scroll size={20} weight="duotone" />}
            actions={
              <button className="ki-btn ki-btn-dark" onClick={save}>
                <FloppyDisk size={15} weight="duotone" aria-hidden="true" />
                Guardar
              </button>
            }
          >
            <div className="scroll-thin max-h-[470px] space-y-3 overflow-y-auto pr-1">
              {segments.map((segment, i) => (
                <div key={segment.id || i} className="space-y-2 rounded-[10px] border border-groove-soft bg-track p-3.5">
                  <div className="grid grid-cols-1 gap-2 sm:grid-cols-[1fr_76px_auto]">
                    <input
                      aria-label={`Nombre del bloque ${i + 1}`}
                      className="ki-input font-semibold"
                      value={segment.label}
                      onChange={(e) => patchSegment(i, { label: e.target.value })}
                    />
                    <input
                      aria-label={`Duración en segundos del bloque ${i + 1}`}
                      className="ki-input mono"
                      type="number"
                      value={segment.seconds}
                      onChange={(e) => patchSegment(i, { seconds: Number(e.target.value) })}
                    />
                    <button
                      className="ki-btn ki-btn-danger"
                      onClick={() =>
                        setSubmission({
                          ...submission,
                          pitch_segments: segments.filter((_, x) => x !== i),
                        })
                      }
                      aria-label={`Eliminar bloque ${segment.label || i + 1}`}
                    >
                      <Trash size={14} weight="duotone" aria-hidden="true" />
                    </button>
                  </div>
                  <textarea
                    aria-label={`Texto hablado del bloque ${i + 1}`}
                    className="ki-textarea min-h-[68px]"
                    value={segment.script}
                    onChange={(e) => patchSegment(i, { script: e.target.value })}
                    placeholder="Texto hablado"
                  />
                  <input
                    aria-label={`Indicación visual del bloque ${i + 1}`}
                    className="ki-input"
                    value={segment.visual_cue}
                    onChange={(e) => patchSegment(i, { visual_cue: e.target.value })}
                    placeholder="Qué se ve en pantalla"
                  />
                </div>
              ))}
            </div>
            <button
              className="ki-btn mt-4"
              onClick={() =>
                setSubmission({
                  ...submission,
                  pitch_segments: [
                    ...segments,
                    { id: `seg-${Date.now()}`, label: 'Nuevo bloque', seconds: 20, script: '', visual_cue: '' },
                  ],
                })
              }
            >
              <Plus size={14} weight="bold" aria-hidden="true" />
              Agregar bloque
            </button>
          </BenchSection>
        </div>
      </div>

      <div className="grid gap-6 lg:grid-cols-2">
        <BenchSection
          title="Preguntas difíciles (Q&A)"
          subtitle="Toca una tarjeta para revelar la respuesta corta de 20 segundos."
          meta={`${filteredQA.length} tarjetas`}
          icon={<ChatCircleText size={20} weight="duotone" />}
        >
          <div className="ki-switch-rail mb-4 flex-wrap" role="group" aria-label="Filtrar Q&A por perfil de juez">
            {['all', 'technical', 'vc', 'devrel'].map((x) => (
              <button
                key={x}
                aria-pressed={filter === x}
                className={cx('ki-switch', filter === x && 'active')}
                onClick={() => setFilter(x)}
              >
                {personaEs[x]}
              </button>
            ))}
          </div>

          <div className="mb-4 grid gap-2 rounded-[10px] border border-groove-soft bg-track p-3.5">
            <div className="grid grid-cols-1 gap-2 sm:grid-cols-[140px_1fr]">
              <select
                aria-label="Perfil de juez para la pregunta"
                className="ki-select"
                value={qaForm.persona}
                onChange={(e) => setQaForm({ ...qaForm, persona: e.target.value })}
              >
                <option value="technical">Técnico</option>
                <option value="vc">Negocio / VC</option>
                <option value="devrel">Sponsor / DevRel</option>
              </select>
              <input
                aria-label="Pregunta difícil del jurado"
                className="ki-input"
                placeholder="Pregunta difícil que podría hacer el jurado"
                value={qaForm.question}
                onChange={(e) => setQaForm({ ...qaForm, question: e.target.value })}
              />
            </div>
            <div className="grid grid-cols-1 gap-2 sm:grid-cols-[1fr_auto]">
              <input
                aria-label="Respuesta sugerida de 20 segundos"
                className="ki-input"
                placeholder="Respuesta clara y directa"
                value={qaForm.answer}
                onChange={(e) => setQaForm({ ...qaForm, answer: e.target.value })}
              />
              <button className="ki-btn ki-btn-primary" onClick={addQA}>
                <Plus size={14} weight="bold" aria-hidden="true" />
                Sumar
              </button>
            </div>
          </div>

          <div className="space-y-2.5">
            {filteredQA.map((qa) => {
              const show = Boolean(revealed[qa.id]);
              const pk = personaKey(qa.persona);
              return (
                <button
                  key={qa.id}
                  aria-expanded={show}
                  className="w-full rounded-[10px] border border-groove-soft bg-track p-3.5 text-left transition-colors hover:border-groove-strong"
                  onClick={() => setRevealed({ ...revealed, [qa.id]: !show })}
                >
                  <div className="flex items-center justify-between gap-2">
                    <span className="ki-pill">{personaEs[pk] ?? qa.persona}</span>
                    <span className="text-muted" aria-hidden="true">
                      {show ? <EyeSlash size={16} weight="duotone" /> : <Eye size={16} weight="duotone" />}
                    </span>
                  </div>
                  <div className="mt-2 text-sm font-semibold text-ink">{qa.question}</div>
                  {show && (
                    <div className="font-body mt-2.5 rounded-[8px] border-l-2 border-pass bg-pass-soft/70 px-3 py-2 text-sm text-ink-soft">
                      {qa.answer}
                    </div>
                  )}
                </button>
              );
            })}
            {filteredQA.length === 0 && (
              <p className="py-6 text-center text-sm text-muted">
                Sin preguntas todavía. Invoca `hackafarm-judge` para generar 15 preguntas hostiles.
              </p>
            )}
          </div>
        </BenchSection>

        <BenchSection
          title="Simulacros de jurado"
          subtitle="Evaluaciones adversariales de 3 perfiles (Técnico, VC y Sponsor) antes de subir tu entrega."
          meta={`${judgeReports.length} rondas`}
          icon={<Gavel size={20} weight="duotone" />}
        >
          <div className="space-y-4">
            {[...judgeReports].reverse().map((report, i) => (
              <article
                key={`${report.evaluated_at}-${i}`}
                className="rounded-[11px] border border-groove-soft bg-track p-4"
              >
                <div className="flex items-baseline justify-between gap-3">
                  <span className="font-mono-tech text-3xl font-bold text-ink">
                    {report.estimated_total.toFixed(1)}
                  </span>
                  <span className="font-mono-tech text-xs text-muted">
                    {new Date(report.evaluated_at).toLocaleString('es')}
                  </span>
                </div>
                <p className="font-body mt-2 text-sm text-ink-soft">{report.summary}</p>
                <div className="mt-3 space-y-2 border-t border-groove-soft pt-3">
                  {(report.personas ?? []).map((p) => (
                    <div key={p.persona} className="rounded-[8px] bg-white p-2.5">
                      <div className="font-mono-tech text-xs font-bold text-ink">{p.persona}</div>
                      <div className="mt-0.5 text-xs text-fail">Corregir primero: {p.fix_first}</div>
                    </div>
                  ))}
                </div>
              </article>
            ))}
            {judgeReports.length === 0 && (
              <div className="rounded-[11px] border border-dashed border-groove py-10 text-center">
                <Gavel size={32} weight="duotone" className="mx-auto text-muted" aria-hidden="true" />
                <p className="mt-2 text-sm text-muted">
                  Aún no corriste un simulacro. Pídele a tu agente que ejecute `hackafarm-judge`.
                </p>
              </div>
            )}
          </div>
        </BenchSection>
      </div>
    </div>
  );
}
