import { useEffect, useState } from 'react';
import {
  Blueprint as BlueprintIcon,
  CheckCircle,
  Crown,
  FloppyDisk,
  Lightbulb,
  Lightning,
  Lock,
  LockOpen,
  Notebook,
  PlugsConnected,
  Plus,
  Sparkle,
  Trash,
} from '@phosphor-icons/react';
import { api, cx, lines, unlines } from '../api';
import { BenchSection } from '../components/HudPanel';
import type { Blueprint, Contract, Idea, WarRoomPayload } from '../types';

const blankIdea: Partial<Idea> = {
  title: '',
  one_liner: '',
  magic_moment: '',
  feasibility: 7,
  demo_impact: 8,
  risk_score: 3,
  target_bounties: [],
  risks: [],
  rubric_scores: {},
};

export function BlueprintView({ payload }: { payload: WarRoomPayload }) {
  const ideas = payload.state.ideas.ideas ?? [];
  const rubric = payload.state.brief.rubric ?? [];
  const [ideaForm, setIdeaForm] = useState<Partial<Idea>>(blankIdea);
  const [bp, setBp] = useState<Blueprint>(payload.state.blueprint);
  const [decision, setDecision] = useState({ author: 'HUMANO', decision: '', rationale: '' });
  const [busy, setBusy] = useState(false);

  useEffect(() => setBp(payload.state.blueprint), [payload.state.blueprint]);
  const selected = ideas.find((x) => x.selected);
  const contracts = bp.contracts ?? [];
  const decisions = bp.decisions ?? [];

  async function submitIdea() {
    if (!ideaForm.title) return;
    setBusy(true);
    try {
      await api.saveIdea(ideaForm);
      setIdeaForm(blankIdea);
    } finally {
      setBusy(false);
    }
  }

  async function saveBlueprint() {
    setBusy(true);
    try {
      await api.saveBlueprint(bp);
    } finally {
      setBusy(false);
    }
  }

  function patchContract(index: number, patch: Partial<Contract>) {
    setBp({ ...bp, contracts: contracts.map((c, i) => (i === index ? { ...c, ...patch } : c)) });
  }

  return (
    <div className="space-y-6">
      <BenchSection
        headingAs="h1"
        title="Ideas y elección ganadora"
        subtitle="Compara opciones con puntaje real según tu rúbrica y elige el Magic Moment más contundente."
        meta={`${ideas.length} ideas`}
        icon={<Lightbulb size={20} weight="duotone" />}
      >
        <div className="grid gap-6 lg:grid-cols-[1fr_360px]">
          <div className="min-w-0 space-y-3">
            {[...ideas]
              .sort((a, b) => b.weighted_total - a.weighted_total)
              .map((idea) => (
                <article
                  key={idea.id}
                  className={cx(
                    'rounded-[12px] border p-4 transition-colors',
                    idea.selected ? 'border-accent bg-accent-soft/70' : 'border-groove-soft bg-track',
                  )}
                >
                  <div className="flex flex-wrap items-start justify-between gap-3">
                    <div className="min-w-0 flex-1">
                      <div className="flex flex-wrap items-center gap-2">
                        <span
                          className={cx(
                            'font-mono-tech inline-flex h-8 items-center rounded-[8px] px-2.5 text-base font-bold',
                            idea.selected ? 'bg-accent-text text-white' : 'bg-white text-ink border border-groove',
                          )}
                        >
                          {idea.weighted_total.toFixed(1)}
                        </span>
                        <h2 className="font-display text-base font-bold text-ink">{idea.title}</h2>
                        {idea.selected && (
                          <span className="ki-pill ki-pill-accent">
                            <Crown size={13} weight="duotone" aria-hidden="true" />
                            Elegida
                          </span>
                        )}
                      </div>
                      <p className="font-body mt-1.5 text-sm text-muted">{idea.one_liner}</p>
                      {idea.magic_moment && (
                        <div className="mt-2.5 flex items-start gap-2 rounded-[8px] bg-white/80 px-3 py-2 text-xs text-ink-soft">
                          <Sparkle size={15} weight="duotone" className="mt-0.5 shrink-0 text-accent-text" aria-hidden="true" />
                          <span>
                            <strong>Magic Moment:</strong> {idea.magic_moment}
                          </span>
                        </div>
                      )}
                    </div>

                    <div className="flex shrink-0 flex-wrap items-center gap-1.5">
                      <button className="ki-btn" onClick={() => setIdeaForm(idea)}>
                        Editar
                      </button>
                      <button className="ki-btn ki-btn-primary" onClick={() => void api.selectIdea(idea.id)}>
                        Elegir
                      </button>
                      <button
                        className="ki-btn ki-btn-danger"
                        onClick={() => void api.deleteIdea(idea.id)}
                        aria-label={`Eliminar idea ${idea.title}`}
                      >
                        <Trash size={14} weight="duotone" aria-hidden="true" />
                      </button>
                    </div>
                  </div>
                </article>
              ))}

            {ideas.length === 0 && (
              <div className="rounded-[12px] border border-dashed border-groove p-10 text-center">
                <Lightbulb size={34} weight="duotone" className="mx-auto text-muted" aria-hidden="true" />
                <p className="mt-2 text-sm text-muted">
                  Aún no hay ideas. Agrega una a la derecha o pídele a tu agente que proponga 5–8 con `hackafarm-ideate`.
                </p>
              </div>
            )}

            {selected && (
              <div className="rounded-[12px] border border-accent/40 bg-accent-soft p-4">
                <div className="flex items-center gap-2 text-xs font-bold text-accent-text">
                  <Crown size={16} weight="duotone" aria-hidden="true" />
                  Idea elegida lista para Grill Me y Blueprint
                </div>
                <p className="mt-1 text-sm font-medium text-ink">
                  {selected.title} — {selected.magic_moment}
                </p>
              </div>
            )}
          </div>

          <div className="rounded-[12px] border border-groove bg-track p-4">
            <div className="mb-3 flex items-center gap-2 text-sm font-bold text-ink">
              <Lightning size={16} weight="duotone" className="text-accent-text" aria-hidden="true" />
              {ideaForm.id ? 'Editar idea' : 'Nueva idea (puntaje automático)'}
            </div>
            <div className="space-y-3">
              <label className="block">
                <span className="ki-label">Título</span>
                <input
                  className="ki-input"
                  placeholder="Nombre claro de la idea"
                  value={ideaForm.title ?? ''}
                  onChange={(e) => setIdeaForm({ ...ideaForm, title: e.target.value })}
                />
              </label>
              <label className="block">
                <span className="ki-label">Resumen en una frase</span>
                <input
                  className="ki-input"
                  placeholder="Qué problema resuelve"
                  value={ideaForm.one_liner ?? ''}
                  onChange={(e) => setIdeaForm({ ...ideaForm, one_liner: e.target.value })}
                />
              </label>
              <label className="block">
                <span className="ki-label">Magic Moment (≤15s en vivo)</span>
                <textarea
                  className="ki-textarea min-h-[72px]"
                  placeholder="La escena exacta que hace que el jurado preste atención"
                  value={ideaForm.magic_moment ?? ''}
                  onChange={(e) => setIdeaForm({ ...ideaForm, magic_moment: e.target.value })}
                />
              </label>
              <div className="grid grid-cols-3 gap-2">
                <label>
                  <span className="ki-label">Factib.</span>
                  <input
                    className="ki-input mono"
                    type="number"
                    min="0"
                    max="10"
                    value={ideaForm.feasibility ?? 0}
                    onChange={(e) => setIdeaForm({ ...ideaForm, feasibility: Number(e.target.value) })}
                  />
                </label>
                <label>
                  <span className="ki-label">Demo</span>
                  <input
                    className="ki-input mono"
                    type="number"
                    min="0"
                    max="10"
                    value={ideaForm.demo_impact ?? 0}
                    onChange={(e) => setIdeaForm({ ...ideaForm, demo_impact: Number(e.target.value) })}
                  />
                </label>
                <label>
                  <span className="ki-label">Riesgo</span>
                  <input
                    className="ki-input mono"
                    type="number"
                    min="0"
                    max="10"
                    value={ideaForm.risk_score ?? 0}
                    onChange={(e) => setIdeaForm({ ...ideaForm, risk_score: Number(e.target.value) })}
                  />
                </label>
              </div>
              {rubric.length > 0 && (
                <div className="border-t border-groove pt-3">
                  <div className="ki-label">Puntaje por criterio de rúbrica (60%)</div>
                  <div className="grid grid-cols-2 gap-2">
                    {rubric.map((r) => (
                      <label key={r.id}>
                        <span className="block truncate text-[0.72rem] text-muted">
                          {r.name} ({r.weight}%)
                        </span>
                        <input
                          className="ki-input mono mt-0.5"
                          type="number"
                          min="0"
                          max="10"
                          step="0.5"
                          value={ideaForm.rubric_scores?.[r.id] ?? 0}
                          onChange={(e) =>
                            setIdeaForm({
                              ...ideaForm,
                              rubric_scores: {
                                ...(ideaForm.rubric_scores ?? {}),
                                [r.id]: Number(e.target.value),
                              },
                            })
                          }
                        />
                      </label>
                    ))}
                  </div>
                </div>
              )}
              <button
                className="ki-btn ki-btn-primary w-full"
                disabled={busy || !ideaForm.title}
                onClick={submitIdea}
              >
                <Lightning size={15} weight="duotone" aria-hidden="true" />
                {ideaForm.id ? 'Guardar y recalcular' : 'Agregar y puntuar'}
              </button>
            </div>
          </div>
        </div>
      </BenchSection>

      {/* Plan Congelado + Contratos & Decisiones */}
      <div className="grid gap-6 lg:grid-cols-2">
        <BenchSection
          title="Plan congelado (Blueprint)"
          subtitle="Define el corte vertical mínimo y lo que queda explícitamente fuera para llegar a tiempo."
          meta={bp.frozen ? 'Alcance congelado' : 'Editable'}
          icon={<BlueprintIcon size={20} weight="duotone" />}
          actions={
            <div className="flex gap-2">
              <button
                className={cx('ki-btn', bp.frozen ? 'ki-btn-danger' : 'ki-btn-primary')}
                onClick={() => void api.freezeBlueprint(!bp.frozen)}
              >
                {bp.frozen ? (
                  <LockOpen size={15} weight="duotone" aria-hidden="true" />
                ) : (
                  <Lock size={15} weight="duotone" aria-hidden="true" />
                )}
                {bp.frozen ? 'Descongelar' : 'Congelar'}
              </button>
              <button className="ki-btn ki-btn-dark" onClick={saveBlueprint} disabled={busy}>
                <FloppyDisk size={15} weight="duotone" aria-hidden="true" />
                Guardar
              </button>
            </div>
          }
        >
          <div className="space-y-3.5">
            <div className="grid gap-3 sm:grid-cols-2">
              <label>
                <span className="ki-label">Nombre del proyecto</span>
                <input
                  className="ki-input font-semibold"
                  value={bp.title}
                  onChange={(e) => setBp({ ...bp, title: e.target.value })}
                />
              </label>
              <label>
                <span className="ki-label">Stack tecnológico</span>
                <input
                  className="ki-input mono"
                  value={(bp.stack ?? []).join(', ')}
                  onChange={(e) =>
                    setBp({
                      ...bp,
                      stack: e.target.value
                        .split(',')
                        .map((x) => x.trim())
                        .filter(Boolean),
                    })
                  }
                />
              </label>
            </div>
            <label className="block">
              <span className="ki-label">Resumen (one-liner)</span>
              <input
                className="ki-input"
                value={bp.one_liner}
                onChange={(e) => setBp({ ...bp, one_liner: e.target.value })}
              />
            </label>
            <label className="block">
              <span className="ki-label">Magic Moment</span>
              <textarea
                className="ki-textarea"
                value={bp.magic_moment}
                onChange={(e) => setBp({ ...bp, magic_moment: e.target.value })}
              />
            </label>
            <div className="grid gap-3 sm:grid-cols-2">
              <label>
                <span className="ki-label">Sí entra en la demo (uno por línea)</span>
                <textarea
                  className="ki-textarea min-h-28"
                  value={unlines(bp.vertical_slice ?? [])}
                  onChange={(e) => setBp({ ...bp, vertical_slice: lines(e.target.value) })}
                />
              </label>
              <label>
                <span className="ki-label text-fail">Fuera de alcance (descartado)</span>
                <textarea
                  className="ki-textarea min-h-28"
                  value={unlines(bp.out_of_scope ?? [])}
                  onChange={(e) => setBp({ ...bp, out_of_scope: lines(e.target.value) })}
                />
              </label>
            </div>
            <label className="block">
              <span className="ki-label">Plan de Modo Demo (?demo=1)</span>
              <textarea
                className="ki-textarea"
                value={bp.demo_mode_spec}
                onChange={(e) => setBp({ ...bp, demo_mode_spec: e.target.value })}
                placeholder="Datos precargados, fallback sin internet, 3 clics exactos de la demo"
              />
            </label>
          </div>
        </BenchSection>

        <div className="min-w-0 space-y-6">
          <BenchSection
            title="Contratos de API"
            subtitle="Acuerda endpoints antes de dividir trabajo para evitar conflictos al final."
            meta={`${contracts.length}`}
            icon={<PlugsConnected size={20} weight="duotone" />}
            actions={
              <button
                className="ki-btn"
                onClick={() =>
                  setBp({
                    ...bp,
                    contracts: [
                      ...contracts,
                      {
                        name: 'infer',
                        method: 'POST',
                        path: '/api/infer',
                        request: '{}',
                        response: '{}',
                        owner: '',
                        frozen: bp.frozen,
                      },
                    ],
                  })
                }
              >
                <Plus size={14} weight="bold" aria-hidden="true" />
                Nuevo contrato
              </button>
            }
          >
            <div className="space-y-3">
              {contracts.map((contract, i) => (
                <div key={`${contract.name}-${i}`} className="space-y-2 rounded-[10px] border border-groove-soft bg-track p-3.5">
                  <div className="grid grid-cols-1 gap-2 sm:grid-cols-[1fr_88px_1fr_auto]">
                    <input
                      aria-label={`Nombre del contrato ${i + 1}`}
                      className="ki-input font-semibold"
                      value={contract.name}
                      onChange={(e) => patchContract(i, { name: e.target.value })}
                    />
                    <select
                      aria-label={`Método HTTP del contrato ${i + 1}`}
                      className="ki-select mono"
                      value={contract.method}
                      onChange={(e) => patchContract(i, { method: e.target.value })}
                    >
                      {['GET', 'POST', 'PUT', 'PATCH', 'DELETE'].map((m) => (
                        <option key={m}>{m}</option>
                      ))}
                    </select>
                    <input
                      aria-label={`Ruta del contrato ${i + 1}`}
                      className="ki-input mono"
                      value={contract.path}
                      onChange={(e) => patchContract(i, { path: e.target.value })}
                    />
                    <button
                      className="ki-btn ki-btn-danger"
                      onClick={() => setBp({ ...bp, contracts: contracts.filter((_, x) => x !== i) })}
                      aria-label={`Eliminar contrato ${contract.name || i + 1}`}
                    >
                      <Trash size={14} weight="duotone" aria-hidden="true" />
                    </button>
                  </div>
                  <div className="grid gap-2 sm:grid-cols-3">
                    <input
                      aria-label={`Request JSON del contrato ${i + 1}`}
                      className="ki-input mono"
                      value={contract.request}
                      onChange={(e) => patchContract(i, { request: e.target.value })}
                      placeholder="request JSON"
                    />
                    <input
                      aria-label={`Response JSON del contrato ${i + 1}`}
                      className="ki-input mono"
                      value={contract.response}
                      onChange={(e) => patchContract(i, { response: e.target.value })}
                      placeholder="response JSON"
                    />
                    <input
                      aria-label={`Responsable del contrato ${i + 1}`}
                      className="ki-input"
                      value={contract.owner}
                      onChange={(e) => patchContract(i, { owner: e.target.value })}
                      placeholder="responsable"
                    />
                  </div>
                </div>
              ))}
              {contracts.length === 0 && (
                <p className="py-4 text-sm text-muted">Sin contratos todavía. Agrega los endpoints clave de tu app.</p>
              )}
            </div>
          </BenchSection>

          <BenchSection
            title="Decisiones tomadas"
            subtitle="Registro rápido de lo que acordaste con tu equipo o durante Grill Me."
            meta={`${decisions.length}`}
            icon={<Notebook size={20} weight="duotone" />}
          >
            <div className="mb-4 grid gap-2 rounded-[10px] border border-groove-soft bg-track p-3.5">
              <div className="grid grid-cols-1 gap-2 sm:grid-cols-[110px_1fr]">
                <input
                  aria-label="Autor de la decisión"
                  className="ki-input mono"
                  value={decision.author}
                  onChange={(e) => setDecision({ ...decision, author: e.target.value })}
                />
                <input
                  aria-label="Decisión tomada"
                  className="ki-input"
                  placeholder="Qué decidimos"
                  value={decision.decision}
                  onChange={(e) => setDecision({ ...decision, decision: e.target.value })}
                />
              </div>
              <div className="grid grid-cols-1 gap-2 sm:grid-cols-[1fr_auto]">
                <input
                  aria-label="Justificación de la decisión"
                  className="ki-input"
                  placeholder="Por qué lo decidimos"
                  value={decision.rationale}
                  onChange={(e) => setDecision({ ...decision, rationale: e.target.value })}
                />
                <button
                  className="ki-btn ki-btn-dark"
                  disabled={!decision.decision}
                  onClick={async () => {
                    await api.addDecision(decision);
                    setDecision({ ...decision, decision: '', rationale: '' });
                  }}
                >
                  Guardar
                </button>
              </div>
            </div>
            <div className="max-h-60 space-y-2 overflow-y-auto scroll-thin">
              {[...decisions].reverse().map((d, i) => (
                <div key={`${d.timestamp}-${i}`} className="flex items-start gap-2.5 rounded-[9px] border border-groove-soft bg-track p-3">
                  <CheckCircle size={17} weight="duotone" className="mt-0.5 shrink-0 text-pass" aria-hidden="true" />
                  <div className="min-w-0">
                    <div className="text-sm font-semibold text-ink">{d.decision}</div>
                    {d.rationale && <div className="font-body text-xs text-muted">{d.rationale}</div>}
                    <div className="font-mono-tech mt-1 text-[0.68rem] text-muted">
                      {new Date(d.timestamp).toLocaleTimeString('es')} · {d.author}
                    </div>
                  </div>
                </div>
              ))}
            </div>
          </BenchSection>
        </div>
      </div>
    </div>
  );
}
