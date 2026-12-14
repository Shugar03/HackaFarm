import { useEffect, useMemo, useState } from 'react';
import {
  Binoculars,
  CheckSquare,
  Compass,
  DownloadSimple,
  FloppyDisk,
  Gavel,
  Globe,
  Medal,
  NotePencil,
  Plus,
  Scales,
  Trash,
  TrendUp,
} from '@phosphor-icons/react';
import { api, cx, lines, unlines } from '../api';
import { BenchSection } from '../components/HudPanel';
import type { Brief, Competitor, MarketIntel, WarRoomPayload, WinningAngle } from '../types';

const emptyIntel: MarketIntel = {
  past_winners: [],
  competitors: [],
  winning_angles: [],
  pain_proof_stats: [],
  sources: [],
};

export function ReconView({ payload }: { payload: WarRoomPayload }) {
  const [brief, setBrief] = useState<Brief>(payload.state.brief);
  const [saving, setSaving] = useState(false);
  const [saved, setSaved] = useState(false);
  const [ingestUrl, setIngestUrl] = useState(payload.state.brief.submission_url || '');
  const [ingesting, setIngesting] = useState(false);
  const [ingestResult, setIngestResult] = useState('');
  useEffect(() => setBrief(payload.state.brief), [payload.state.brief]);

  async function runIngest() {
    if (!ingestUrl.trim()) return;
    setIngesting(true);
    setIngestResult('');
    try {
      const snap = await api.ingestReconUrl(ingestUrl.trim());
      const prizes = snap.detected_prizes?.length ? ` · Premios: ${snap.detected_prizes.slice(0, 3).join(', ')}` : '';
      setIngestResult(`Listo: importamos "${snap.title || snap.url}" en .hackafarm/recon-source.md${prizes}`);
    } finally {
      setIngesting(false);
    }
  }

  const rubric = brief.rubric ?? [];
  const bounties = brief.bounties ?? [];
  const rules = brief.hard_rules ?? [];
  const judges = brief.judges ?? [];
  const intel = brief.market_intel ?? emptyIntel;
  const angles = intel.winning_angles ?? [];
  const competitors = intel.competitors ?? [];

  function patchIntel(patch: Partial<MarketIntel>) {
    setBrief({ ...brief, market_intel: { ...emptyIntel, ...intel, ...patch } });
  }
  function patchAngle(index: number, patch: Partial<WinningAngle>) {
    patchIntel({ winning_angles: angles.map((a, i) => (i === index ? { ...a, ...patch } : a)) });
  }
  function patchCompetitor(index: number, patch: Partial<Competitor>) {
    patchIntel({ competitors: competitors.map((c, i) => (i === index ? { ...c, ...patch } : c)) });
  }

  const weightSum = rubric.reduce((sum, r) => sum + (Number(r.weight) || 0), 0);
  const projected = useMemo(() => {
    const denom = weightSum || 1;
    return rubric.reduce((sum, r) => sum + (Number(r.score) || 0) * (Number(r.weight) || 0), 0) / denom;
  }, [rubric, weightSum]);

  function patchRubric(index: number, patch: Partial<Brief['rubric'][number]>) {
    setBrief({ ...brief, rubric: rubric.map((r, i) => (i === index ? { ...r, ...patch } : r)) });
  }
  function patchBounty(index: number, patch: Partial<Brief['bounties'][number]>) {
    setBrief({ ...brief, bounties: bounties.map((b, i) => (i === index ? { ...b, ...patch } : b)) });
  }
  function patchJudge(index: number, patch: Partial<Brief['judges'][number]>) {
    setBrief({ ...brief, judges: judges.map((j, i) => (i === index ? { ...j, ...patch } : j)) });
  }

  async function save() {
    setSaving(true);
    try {
      await api.saveBrief(brief);
      setSaved(true);
      window.setTimeout(() => setSaved(false), 1600);
    } finally {
      setSaving(false);
    }
  }

  return (
    <div className="space-y-6">
      {/* URL Quick Import Card */}
      <BenchSection
        headingAs="h1"
        title="Recon: reglas, rúbrica y mercado"
        subtitle="Pega el link oficial de la hackathon para importar las bases al instante y mapear cómo puntuará el jurado."
        meta={saved ? 'Cambios guardados' : `Pesos: ${weightSum.toFixed(0)}% · Proyectado: ${projected.toFixed(1)}/10`}
        icon={<Compass size={20} weight="duotone" />}
        actions={
          <button className="ki-btn ki-btn-primary" onClick={save} disabled={saving}>
            <FloppyDisk size={16} weight="duotone" aria-hidden="true" />
            {saving ? 'Guardando…' : 'Guardar todo'}
          </button>
        }
      >
        <div className="mb-6 rounded-[12px] border border-groove bg-track p-4">
          <div className="grid gap-3 sm:grid-cols-[1fr_auto] sm:items-end">
            <label>
              <span className="ki-label inline-flex items-center gap-1.5">
                <Globe size={15} weight="duotone" className="text-accent-text" aria-hidden="true" />
                Importar bases desde URL (Devpost, DoraHacks, ETHGlobal…)
              </span>
              <input
                className="ki-input mono"
                value={ingestUrl}
                onChange={(e) => setIngestUrl(e.target.value)}
                placeholder="https://hackathon.devpost.com/"
              />
            </label>
            <button className="ki-btn ki-btn-dark" onClick={runIngest} disabled={ingesting || !ingestUrl.trim()}>
              <DownloadSimple size={16} weight="bold" aria-hidden="true" />
              {ingesting ? 'Importando…' : 'Importar bases'}
            </button>
          </div>
          {ingestResult && (
            <div role="status" className="mt-2.5 text-xs font-medium text-pass">
              {ingestResult}
            </div>
          )}
        </div>

        <div className="mb-6 grid gap-4 md:grid-cols-4">
          <div className="rounded-[10px] border border-groove-soft bg-track p-3.5">
            <div className="text-xs text-muted">Suma de pesos</div>
            <div
              className={cx(
                'font-mono-tech mt-1 text-2xl font-bold',
                Math.abs(weightSum - 100) < 0.5 ? 'text-pass' : 'text-accent-text',
              )}
            >
              {weightSum.toFixed(0)}%
            </div>
          </div>
          <div className="rounded-[10px] border border-groove-soft bg-track p-3.5">
            <div className="text-xs text-muted">Puntaje estimado</div>
            <div className="font-mono-tech mt-1 text-2xl font-bold text-ink">{projected.toFixed(1)}/10</div>
          </div>
          <label>
            <span className="ki-label">Temática del evento</span>
            <input
              className="ki-input"
              value={brief.theme}
              onChange={(e) => setBrief({ ...brief, theme: e.target.value })}
              placeholder="Ej. Agentes autónomos"
            />
          </label>
          <div className="grid grid-cols-[1fr_90px] gap-2">
            <label>
              <span className="ki-label">Track</span>
              <input
                className="ki-input"
                value={brief.track}
                onChange={(e) => setBrief({ ...brief, track: e.target.value })}
                placeholder="Principal"
              />
            </label>
            <label>
              <span className="ki-label">Video (s)</span>
              <input
                className="ki-input mono"
                type="number"
                value={brief.max_video_seconds}
                onChange={(e) => setBrief({ ...brief, max_video_seconds: Number(e.target.value) })}
              />
            </label>
          </div>
        </div>

        <div className="mb-3 flex items-center gap-2 text-sm font-bold text-ink">
          <Scales size={18} weight="duotone" className="text-accent-text" aria-hidden="true" />
          Criterios de evaluación del jurado
        </div>
        <div className="space-y-3">
          {rubric.map((r, i) => (
            <div key={r.id || i} className="grid gap-3 rounded-[11px] border border-groove-soft bg-track p-3.5 lg:grid-cols-[1.1fr_88px_88px_1.4fr_auto] lg:items-start">
              <div className="space-y-2">
                <input
                  aria-label={`Nombre del criterio ${i + 1}`}
                  className="ki-input font-semibold"
                  value={r.name}
                  onChange={(e) => patchRubric(i, { name: e.target.value })}
                />
                <input
                  aria-label={`Descripción del criterio ${r.name || i + 1}`}
                  className="ki-input text-xs"
                  value={r.description}
                  onChange={(e) => patchRubric(i, { description: e.target.value })}
                  placeholder="Qué buscan los jueces aquí"
                />
              </div>
              <input
                aria-label={`Peso porcentual de ${r.name || i + 1}`}
                className="ki-input mono"
                type="number"
                value={r.weight}
                onChange={(e) => patchRubric(i, { weight: Number(e.target.value) })}
                title="Peso %"
              />
              <input
                aria-label={`Nota estimada de ${r.name || i + 1}`}
                className="ki-input mono"
                type="number"
                min="0"
                max="10"
                step="0.5"
                value={r.score}
                onChange={(e) => patchRubric(i, { score: Number(e.target.value) })}
                title="Tu nota estimada (0-10)"
              />
              <textarea
                aria-label={`Evidencia de ${r.name || i + 1}`}
                className="ki-textarea min-h-[76px]"
                value={r.evidence}
                onChange={(e) => patchRubric(i, { evidence: e.target.value })}
                placeholder="Prueba concreta: URL, métrica, flujo demo…"
              />
              <button
                className="ki-btn ki-btn-danger"
                onClick={() => setBrief({ ...brief, rubric: rubric.filter((_, x) => x !== i) })}
                aria-label={`Eliminar criterio ${r.name || i + 1}`}
              >
                <Trash size={15} weight="duotone" aria-hidden="true" />
              </button>
            </div>
          ))}
        </div>
        <button
          className="ki-btn mt-4"
          onClick={() =>
            setBrief({
              ...brief,
              rubric: [
                ...rubric,
                { id: `criterion-${Date.now()}`, name: 'Nuevo criterio', weight: 0, description: '', evidence: '', score: 0 },
              ],
            })
          }
        >
          <Plus size={15} weight="bold" aria-hidden="true" />
          Agregar criterio
        </button>
      </BenchSection>

      {/* Bounties + Rules & Judges */}
      <div className="grid gap-6 lg:grid-cols-2">
        <BenchSection
          title="Premios de sponsors (Bounties)"
          subtitle="Combina 1 premio principal con 1–2 bounties que encajen de forma natural en tu producto."
          meta={`${bounties.filter((b) => b.targeted).length} en mira`}
          icon={<Medal size={20} weight="duotone" />}
          actions={
            <button
              className="ki-btn"
              onClick={() =>
                setBrief({
                  ...brief,
                  bounties: [
                    ...bounties,
                    {
                      id: `bounty-${Date.now()}`,
                      sponsor: 'Sponsor',
                      prize: '$2,500',
                      requirements: [],
                      targeted: true,
                      code_evidence: '',
                      in_readme: false,
                      in_video: false,
                    },
                  ],
                })
              }
            >
              <Plus size={15} weight="bold" aria-hidden="true" />
              Sumar sponsor
            </button>
          }
        >
          <div className="space-y-3">
            {bounties.map((b, i) => (
              <article key={b.id || i} className="rounded-[11px] border border-groove-soft bg-track p-4">
                <div className="flex flex-wrap items-center gap-2">
                  <input
                    aria-label={`Nombre del sponsor ${i + 1}`}
                    className="ki-input max-w-44 font-semibold"
                    value={b.sponsor}
                    onChange={(e) => patchBounty(i, { sponsor: e.target.value })}
                  />
                  <input
                    aria-label={`Premio de ${b.sponsor || i + 1}`}
                    className="ki-input mono max-w-28"
                    value={b.prize}
                    onChange={(e) => patchBounty(i, { prize: e.target.value })}
                  />
                  <label className={cx('ki-pill ki-pill-check cursor-pointer', b.targeted && 'ki-pill-accent')}>
                    <input
                      type="checkbox"
                      checked={b.targeted}
                      onChange={(e) => patchBounty(i, { targeted: e.target.checked })}
                    />
                    Objetivo
                  </label>
                  <button
                    className="ki-btn ki-btn-danger ml-auto"
                    onClick={() => setBrief({ ...brief, bounties: bounties.filter((_, x) => x !== i) })}
                    aria-label={`Eliminar bounty ${b.sponsor || i + 1}`}
                  >
                    <Trash size={14} weight="duotone" aria-hidden="true" />
                  </button>
                </div>

                <div className="mt-3 flex flex-wrap gap-2">
                  <label className={cx('ki-pill ki-pill-check cursor-pointer', b.code_evidence && 'ki-pill-pass')}>
                    <input
                      type="checkbox"
                      checked={Boolean(b.code_evidence)}
                      onChange={(e) =>
                        patchBounty(i, {
                          code_evidence: e.target.checked ? b.code_evidence || 'ruta de integración' : '',
                        })
                      }
                    />
                    En código
                  </label>
                  <label className={cx('ki-pill ki-pill-check cursor-pointer', b.in_readme && 'ki-pill-pass')}>
                    <input
                      type="checkbox"
                      checked={b.in_readme}
                      onChange={(e) => patchBounty(i, { in_readme: e.target.checked })}
                    />
                    En README
                  </label>
                  <label className={cx('ki-pill ki-pill-check cursor-pointer', b.in_video && 'ki-pill-pass')}>
                    <input
                      type="checkbox"
                      checked={b.in_video}
                      onChange={(e) => patchBounty(i, { in_video: e.target.checked })}
                    />
                    En video
                  </label>
                </div>

                <input
                  aria-label={`Evidencia de código para ${b.sponsor || i + 1}`}
                  className="ki-input mono mt-3"
                  value={b.code_evidence}
                  onChange={(e) => patchBounty(i, { code_evidence: e.target.value })}
                  placeholder="Dónde se usa en el código (archivo, SDK, commit)"
                />
              </article>
            ))}
            {bounties.length === 0 && (
              <div className="py-8 text-center">
                <Medal size={32} weight="duotone" className="mx-auto text-muted" aria-hidden="true" />
                <p className="mt-2 text-sm text-muted">
                  Aún no agregaste premios de sponsors. Suma 1 o 2 con buen retorno.
                </p>
              </div>
            )}
          </div>
        </BenchSection>

        <div className="min-w-0 space-y-6">
          <BenchSection
            title="Reglas obligatorias"
            subtitle="Evita descalificaciones tontas marcando cada requisito clave."
            meta={`${rules.filter((r) => r.satisfied).length}/${rules.length}`}
            icon={<CheckSquare size={20} weight="duotone" />}
          >
            <div className="space-y-2">
              {rules.map((rule, i) => (
                <label
                  key={rule.id || i}
                  className={cx(
                    'flex min-h-[46px] cursor-pointer items-center gap-3 rounded-[10px] border px-3.5 py-2.5 transition-colors',
                    rule.satisfied ? 'border-pass-border bg-pass-soft/60' : 'border-groove-soft bg-track',
                  )}
                >
                  <input
                    type="checkbox"
                    checked={rule.satisfied}
                    onChange={(e) =>
                      setBrief({
                        ...brief,
                        hard_rules: rules.map((r, x) => (x === i ? { ...r, satisfied: e.target.checked } : r)),
                      })
                    }
                  />
                  <span className="flex-1">
                    <span className="block text-sm font-semibold text-ink">{rule.description}</span>
                    <span className="font-mono-tech text-[0.7rem] text-muted">{rule.id}</span>
                  </span>
                </label>
              ))}
            </div>
          </BenchSection>

          <BenchSection
            title="Perfiles de jueces"
            subtitle="Saber qué valora cada juez hace que tu pitch conecte mucho más rápido."
            icon={<Gavel size={20} weight="duotone" />}
            actions={
              <button
                className="ki-btn"
                onClick={() =>
                  setBrief({
                    ...brief,
                    judges: [...judges, { name: 'Juez', role: 'ingeniero', org: '', cares_about: '' }],
                  })
                }
              >
                <Plus size={14} weight="bold" aria-hidden="true" />
                Agregar
              </button>
            }
          >
            <div className="space-y-3">
              {judges.map((judge, i) => (
                <div key={i} className="space-y-2 rounded-[10px] border border-groove-soft bg-track p-3">
                  <div className="grid grid-cols-1 gap-2 sm:grid-cols-[1fr_110px_auto]">
                    <input
                      aria-label={`Nombre del juez ${i + 1}`}
                      className="ki-input font-semibold"
                      value={judge.name}
                      onChange={(e) => patchJudge(i, { name: e.target.value })}
                      placeholder="Nombre"
                    />
                    <input
                      aria-label={`Rol del juez ${judge.name || i + 1}`}
                      className="ki-input mono"
                      value={judge.role}
                      onChange={(e) => patchJudge(i, { role: e.target.value })}
                      placeholder="vc / devrel"
                    />
                    <button
                      className="ki-btn ki-btn-danger"
                      onClick={() => setBrief({ ...brief, judges: judges.filter((_, x) => x !== i) })}
                      aria-label={`Eliminar juez ${judge.name || i + 1}`}
                    >
                      <Trash size={14} weight="duotone" aria-hidden="true" />
                    </button>
                  </div>
                  <input
                    aria-label={`Qué valora ${judge.name || i + 1}`}
                    className="ki-input"
                    value={judge.cares_about}
                    onChange={(e) => patchJudge(i, { cares_about: e.target.value })}
                    placeholder="Qué convence a este juez"
                  />
                </div>
              ))}
              {judges.length === 0 && (
                <p className="py-3 text-sm text-muted">
                  Sin perfiles todavía. Pídele a tu agente que investigue al jurado con `hackafarm-recon`.
                </p>
              )}
            </div>
          </BenchSection>
        </div>
      </div>

      {/* Market & Angle Intelligence */}
      <BenchSection
        title="Investigación de mercado y ángulos ganadores"
        subtitle="Competidores, ganadores de ediciones pasadas y ángulos poco saturados para destacarte."
        meta={`${angles.length} ángulos · ${competitors.length} competidores`}
        icon={<Binoculars size={20} weight="duotone" />}
        actions={
          <div className="flex flex-wrap gap-2">
            <button
              className="ki-btn"
              onClick={() =>
                patchIntel({
                  winning_angles: [
                    ...angles,
                    { title: 'Ángulo poco saturado', why_now: '', saturation: 'low', source: '' },
                  ],
                })
              }
            >
              <Plus size={14} weight="bold" aria-hidden="true" />
              Ángulo
            </button>
            <button
              className="ki-btn"
              onClick={() =>
                patchIntel({
                  competitors: [...competitors, { name: 'Competidor', weakness: '', url: '' }],
                })
              }
            >
              <Plus size={14} weight="bold" aria-hidden="true" />
              Competidor
            </button>
            <button className="ki-btn ki-btn-primary" onClick={save} disabled={saving}>
              <FloppyDisk size={15} weight="duotone" aria-hidden="true" />
              Guardar
            </button>
          </div>
        }
      >
        <div className="grid gap-6 lg:grid-cols-2">
          <div className="min-w-0 space-y-3">
            <div className="flex items-center gap-2 text-xs font-bold text-ink">
              <TrendUp size={16} weight="duotone" className="text-accent-text" aria-hidden="true" />
              Ángulos con menos competencia
            </div>
            {angles.map((angle, i) => (
              <div key={i} className="space-y-2 rounded-[10px] border border-groove-soft bg-track p-3.5">
                <div className="grid grid-cols-1 gap-2 sm:grid-cols-[1fr_118px_auto]">
                  <input
                    aria-label={`Titular del ángulo ${i + 1}`}
                    className="ki-input font-semibold"
                    value={angle.title}
                    onChange={(e) => patchAngle(i, { title: e.target.value })}
                    placeholder="Titular del ángulo"
                  />
                  <select
                    aria-label={`Nivel de saturación del ángulo ${i + 1}`}
                    className={cx(
                      'ki-select mono',
                      angle.saturation === 'low' && 'text-pass',
                      angle.saturation === 'high' && 'text-fail',
                    )}
                    value={angle.saturation || 'low'}
                    onChange={(e) => patchAngle(i, { saturation: e.target.value })}
                  >
                    <option value="low">sat. baja</option>
                    <option value="medium">sat. media</option>
                    <option value="high">sat. alta</option>
                  </select>
                  <button
                    className="ki-btn ki-btn-danger"
                    onClick={() => patchIntel({ winning_angles: angles.filter((_, x) => x !== i) })}
                    aria-label={`Eliminar ángulo ${angle.title || i + 1}`}
                  >
                    <Trash size={14} weight="duotone" aria-hidden="true" />
                  </button>
                </div>
                <input
                  aria-label={`Justificación del ángulo ${i + 1}`}
                  className="ki-input"
                  value={angle.why_now}
                  onChange={(e) => patchAngle(i, { why_now: e.target.value })}
                  placeholder="Por qué este ángulo convence a estos jueces"
                />
                <input
                  aria-label={`Fuente del ángulo ${i + 1}`}
                  className="ki-input mono"
                  value={angle.source}
                  onChange={(e) => patchAngle(i, { source: e.target.value })}
                  placeholder="URL fuente o evidencia"
                />
              </div>
            ))}
            {angles.length === 0 && (
              <p className="rounded-[10px] border border-dashed border-groove p-5 text-center text-sm text-muted">
                Pídele a tu agente que investigue el mercado con `hackafarm-recon` para llenar ángulos automáticamente.
              </p>
            )}
          </div>

          <div className="min-w-0 space-y-4">
            <div className="space-y-3">
              <div className="text-xs font-bold text-ink">Competidores y debilidades a superar</div>
              {competitors.map((comp, i) => (
                <div key={i} className="space-y-2 rounded-[10px] border border-groove-soft bg-track p-3.5">
                  <div className="grid grid-cols-1 gap-2 sm:grid-cols-[1fr_1fr_auto]">
                    <input
                      aria-label={`Nombre del competidor ${i + 1}`}
                      className="ki-input font-semibold"
                      value={comp.name}
                      onChange={(e) => patchCompetitor(i, { name: e.target.value })}
                      placeholder="Producto o herramienta"
                    />
                    <input
                      aria-label={`URL del competidor ${i + 1}`}
                      className="ki-input mono"
                      value={comp.url}
                      onChange={(e) => patchCompetitor(i, { url: e.target.value })}
                      placeholder="https://..."
                    />
                    <button
                      className="ki-btn ki-btn-danger"
                      onClick={() => patchIntel({ competitors: competitors.filter((_, x) => x !== i) })}
                      aria-label={`Eliminar competidor ${comp.name || i + 1}`}
                    >
                      <Trash size={14} weight="duotone" aria-hidden="true" />
                    </button>
                  </div>
                  <input
                    aria-label={`Debilidad del competidor ${i + 1}`}
                    className="ki-input"
                    value={comp.weakness}
                    onChange={(e) => patchCompetitor(i, { weakness: e.target.value })}
                    placeholder="Qué hace mal y cómo lo resolvemos mejor"
                  />
                </div>
              ))}
              {competitors.length === 0 && (
                <p className="text-sm text-muted">Sin competidores registrados todavía.</p>
              )}
            </div>

            <div className="grid gap-3 sm:grid-cols-2">
              <label className="block">
                <span className="ki-label">Ganadores pasados (uno por línea)</span>
                <textarea
                  className="ki-textarea min-h-[84px]"
                  value={unlines(intel.past_winners ?? [])}
                  onChange={(e) => patchIntel({ past_winners: lines(e.target.value) })}
                  placeholder="Ganador 2025: qué premiaron los jueces"
                />
              </label>
              <label className="block">
                <span className="ki-label">Datos citables para el pitch</span>
                <textarea
                  className="ki-textarea min-h-[84px]"
                  value={unlines(intel.pain_proof_stats ?? [])}
                  onChange={(e) => patchIntel({ pain_proof_stats: lines(e.target.value) })}
                  placeholder="Dato real + fuente"
                />
              </label>
            </div>

            <label className="block">
              <span className="ki-label inline-flex items-center gap-1.5">
                <NotePencil size={14} weight="duotone" aria-hidden="true" />
                Notas adicionales
              </span>
              <textarea
                className="ki-textarea min-h-[76px]"
                value={brief.notes}
                onChange={(e) => setBrief({ ...brief, notes: e.target.value })}
                placeholder="Observaciones útiles para tu equipo o agentes"
              />
            </label>
          </div>
        </div>
      </BenchSection>
    </div>
  );
}
