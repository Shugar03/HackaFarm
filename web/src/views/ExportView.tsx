import { useEffect, useMemo, useState } from 'react';
import {
  Check,
  ClipboardText,
  Code,
  Export,
  FilmSlate,
  FloppyDisk,
  GraduationCap,
  Package,
  PencilSimpleLine,
} from '@phosphor-icons/react';
import { api, cx, lines, unlines } from '../api';
import { BenchSection } from '../components/HudPanel';
import type { PostMortem, Submission, WarRoomPayload } from '../types';

type FormatKey = 'readme' | 'devpost' | 'dorahacks' | 'hyperframes' | 'all';
type PmListKey = 'worked' | 'broke' | 'judge_feedback' | 'next_time_rules';

const formats: Array<{ key: FormatKey; label: string }> = [
  { key: 'readme', label: 'README' },
  { key: 'devpost', label: 'Devpost' },
  { key: 'dorahacks', label: 'DoraHacks' },
  { key: 'hyperframes', label: 'HyperFrames' },
  { key: 'all', label: 'Todo' },
];

const narrativeFields: Array<[keyof Submission, string]> = [
  ['tagline', 'Tagline (subtítulo de impacto)'],
  ['inspiration', 'Inspiración y problema'],
  ['what_it_does', 'Qué hace el producto'],
  ['how_we_built_it', 'Cómo lo construimos'],
  ['challenges', 'Desafíos técnicos'],
  ['accomplishments', 'Logros clave'],
  ['what_we_learned', 'Qué aprendimos'],
  ['whats_next', 'Próximos pasos'],
];

const emptyPM: PostMortem = {
  hackathon_name: '',
  project_name: '',
  mode: '',
  preset: '',
  recorded_at: '',
  placement: '',
  final_score: 0,
  worked: [],
  broke: [],
  judge_feedback: [],
  next_time_rules: [],
};

const emptyDraft: Record<PmListKey, string> = {
  worked: '',
  broke: '',
  judge_feedback: '',
  next_time_rules: '',
};

export function ExportView({ payload }: { payload: WarRoomPayload }) {
  const [submission, setSubmission] = useState<Submission>(payload.state.submission);
  const [format, setFormat] = useState<FormatKey>('readme');
  const [files, setFiles] = useState<Record<string, string>>({});
  const [written, setWritten] = useState<string[]>([]);
  const [scaffoldMsg, setScaffoldMsg] = useState('');
  const [copied, setCopied] = useState(false);
  const [savedNarrative, setSavedNarrative] = useState(false);
  const [pm, setPm] = useState<PostMortem>(emptyPM);
  const [listDraft, setListDraft] = useState<Record<PmListKey, string>>(emptyDraft);
  const [pmStatus, setPmStatus] = useState('');

  useEffect(() => setSubmission(payload.state.submission), [payload.state.submission]);
  useEffect(() => {
    api
      .getPostMortem()
      .then((x) => {
        const normalized: PostMortem = {
          ...emptyPM,
          ...x,
          worked: x.worked ?? [],
          broke: x.broke ?? [],
          judge_feedback: x.judge_feedback ?? [],
          next_time_rules: x.next_time_rules ?? [],
        };
        setPm(normalized);
        setListDraft({
          worked: unlines(normalized.worked),
          broke: unlines(normalized.broke),
          judge_feedback: unlines(normalized.judge_feedback),
          next_time_rules: unlines(normalized.next_time_rules),
        });
      })
      .catch(() => undefined);
  }, []);

  const preview = useMemo(
    () =>
      Object.entries(files)
        .map(([name, body]) => `===== ${name} =====\n${body}`)
        .join('\n\n'),
    [files],
  );

  async function saveNarrative() {
    await api.saveSubmission(submission);
    setSavedNarrative(true);
    window.setTimeout(() => setSavedNarrative(false), 1500);
  }

  async function generate(write = false) {
    const res = await api.exportSubmission(format, write);
    setFiles(res.files ?? {});
    setWritten(res.written ?? []);
  }

  async function runHyperFramesScaffold() {
    const res = await api.scaffoldHyperFrames();
    setScaffoldMsg(`Proyecto HyperFrames creado (${res.written.length} archivos en .hackafarm/exports/hyperframes-video)`);
  }

  async function previewDemoKit() {
    const kit = await api.getDemoKit('ts');
    setFiles({ [kit.filename]: kit.code });
    setWritten([]);
  }

  async function copyPreview() {
    if (!preview) return;
    await navigator.clipboard.writeText(preview);
    setCopied(true);
    window.setTimeout(() => setCopied(false), 1400);
  }

  async function savePostMortem() {
    const next: PostMortem = {
      ...pm,
      worked: lines(listDraft.worked),
      broke: lines(listDraft.broke),
      judge_feedback: lines(listDraft.judge_feedback),
      next_time_rules: lines(listDraft.next_time_rules),
    };
    const saved = await api.savePostMortem(next);
    setPm({ ...emptyPM, ...saved });
    setPmStatus('Guardado en .hackafarm/postmortem.json');
    window.setTimeout(() => setPmStatus(''), 2000);
  }

  return (
    <div className="space-y-6">
      <div className="grid gap-6 lg:grid-cols-[1fr_1.2fr]">
        <div className="min-w-0">
          <BenchSection
            headingAs="h1"
            title="Historia de tu proyecto"
            subtitle="Completa estos bloques una sola vez y genera automáticamente README, Devpost y DoraHacks."
            meta={savedNarrative ? 'Guardado' : undefined}
            icon={<PencilSimpleLine size={20} weight="duotone" />}
            actions={
              <button className="ki-btn ki-btn-dark" onClick={saveNarrative}>
                <FloppyDisk size={15} weight="duotone" aria-hidden="true" />
                Guardar textos
              </button>
            }
          >
            <div className="scroll-thin grid max-h-[620px] gap-3.5 overflow-y-auto pr-1">
              {narrativeFields.map(([key, label]) => (
                <label key={key} className="block">
                  <span className="ki-label">{label}</span>
                  {key === 'tagline' ? (
                    <input
                      className="ki-input font-semibold"
                      value={String(submission[key] ?? '')}
                      onChange={(e) => setSubmission({ ...submission, [key]: e.target.value })}
                    />
                  ) : (
                    <textarea
                      className="ki-textarea min-h-[82px]"
                      value={String(submission[key] ?? '')}
                      onChange={(e) => setSubmission({ ...submission, [key]: e.target.value })}
                    />
                  )}
                </label>
              ))}
            </div>
          </BenchSection>
        </div>

        <div className="min-w-0">
          <BenchSection
            title="Generador de entrega y video"
            subtitle="Exporta tu entrega lista para subir o crea tu proyecto de video HyperFrames y tu Demo Kit."
            meta={written.length > 0 ? `${written.length} archivos` : 'Listo'}
            icon={<Package size={20} weight="duotone" />}
            actions={
              <button className="ki-btn ki-btn-primary" onClick={() => void generate(false)}>
                <Export size={15} weight="duotone" aria-hidden="true" />
                Previsualizar
              </button>
            }
          >
            <div className="ki-switch-rail mb-4 flex-wrap" role="group" aria-label="Formato de exportación">
              {formats.map((f) => (
                <button
                  key={f.key}
                  aria-pressed={format === f.key}
                  className={cx('ki-switch', format === f.key && 'active')}
                  onClick={() => setFormat(f.key)}
                >
                  {f.label}
                </button>
              ))}
            </div>

            <div className="mb-4 flex flex-wrap items-center gap-2">
              <button className="ki-btn" onClick={copyPreview} disabled={!preview}>
                {copied ? (
                  <Check size={15} weight="bold" aria-hidden="true" />
                ) : (
                  <ClipboardText size={15} weight="duotone" aria-hidden="true" />
                )}
                {copied ? 'Copiado' : 'Copiar'}
              </button>
              <button className="ki-btn ki-btn-dark" onClick={() => void generate(true)}>
                <FloppyDisk size={15} weight="duotone" aria-hidden="true" />
                Guardar en exports/
              </button>
              <button className="ki-btn" onClick={() => void runHyperFramesScaffold()}>
                <FilmSlate size={15} weight="duotone" aria-hidden="true" />
                Video HyperFrames
              </button>
              <button className="ki-btn" onClick={() => void previewDemoKit()}>
                <Code size={15} weight="duotone" aria-hidden="true" />
                Demo Kit (?demo=1)
              </button>
            </div>

            {scaffoldMsg && (
              <div role="status" className="mb-3 rounded-[9px] border border-pass-border bg-pass-soft px-3.5 py-2 text-xs font-medium text-pass">
                {scaffoldMsg}
              </div>
            )}

            <pre className="scroll-thin max-h-[500px] overflow-auto rounded-[11px] border border-groove-soft bg-track p-4 font-mono-tech text-xs leading-relaxed text-ink">
              {preview || 'Elige un formato arriba y pulsa Previsualizar para ver tu entrega lista.'}
            </pre>
          </BenchSection>
        </div>
      </div>

      <BenchSection
        title="Aprendizajes post-hackathon"
        subtitle="Guarda qué funcionó y qué mejorar para que cada próxima hackathon sea más fácil de ganar."
        meta={pmStatus || `${payload.state.config.hackathon_name}`}
        icon={<GraduationCap size={20} weight="duotone" />}
        actions={
          <button className="ki-btn ki-btn-primary" onClick={savePostMortem}>
            <FloppyDisk size={15} weight="duotone" aria-hidden="true" />
            Guardar aprendizajes
          </button>
        }
      >
        <div className="grid gap-5 lg:grid-cols-[260px_1fr]">
          <div className="space-y-3">
            <label className="block">
              <span className="ki-label">Resultado / puesto</span>
              <input
                className="ki-input"
                value={pm.placement}
                onChange={(e) => setPm({ ...pm, placement: e.target.value })}
                placeholder="1er puesto / finalista / bounty"
              />
            </label>
            <label className="block">
              <span className="ki-label">Puntaje final</span>
              <input
                className="ki-input mono"
                type="number"
                step="0.1"
                value={pm.final_score}
                onChange={(e) => setPm({ ...pm, final_score: Number(e.target.value) })}
              />
            </label>
          </div>

          <div className="grid gap-3 sm:grid-cols-2">
            {(
              [
                ['worked', 'Qué funcionó bien'],
                ['broke', 'Qué se rompió o falló'],
                ['judge_feedback', 'Feedback del jurado'],
                ['next_time_rules', 'Reglas para la próxima hackathon'],
              ] as Array<[PmListKey, string]>
            ).map(([key, label]) => (
              <label key={key} className="block">
                <span className="ki-label">{label} (uno por línea)</span>
                <textarea
                  className="ki-textarea min-h-[90px]"
                  value={listDraft[key]}
                  onChange={(e) => setListDraft({ ...listDraft, [key]: e.target.value })}
                />
              </label>
            ))}
          </div>
        </div>
      </BenchSection>
    </div>
  );
}
