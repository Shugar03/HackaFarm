import { useState } from 'react';
import {
  CheckCircle,
  MinusCircle,
  RocketLaunch,
  ShieldCheck,
  Warning,
  Wrench,
  XCircle,
} from '@phosphor-icons/react';
import { api, cx } from '../api';
import { BenchSection } from '../components/HudPanel';
import type { PreflightCheck, PreflightReport, WarRoomPayload } from '../types';

function StatusIcon({ status }: { status: PreflightCheck['status'] }) {
  if (status === 'pass') return <CheckCircle size={22} weight="duotone" className="shrink-0 text-pass" aria-hidden="true" />;
  if (status === 'warn') return <Warning size={22} weight="duotone" className="shrink-0 text-warn" aria-hidden="true" />;
  if (status === 'fail') return <XCircle size={22} weight="duotone" className="shrink-0 text-fail" aria-hidden="true" />;
  return <MinusCircle size={22} weight="duotone" className="shrink-0 text-muted" aria-hidden="true" />;
}

function pillClass(status: PreflightCheck['status']) {
  if (status === 'pass') return 'ki-pill-pass';
  if (status === 'warn') return 'ki-pill-warn';
  if (status === 'fail') return 'ki-pill-fail';
  return '';
}

const statusEs: Record<PreflightCheck['status'], string> = {
  pass: 'Listo',
  warn: 'Aviso',
  fail: 'Bloqueante',
  skip: 'Omitido',
};

export function PreflightView({ payload }: { payload: WarRoomPayload }) {
  const [member, setMember] = useState('');
  const [report, setReport] = useState<PreflightReport | null>(null);
  const [running, setRunning] = useState(false);
  const [error, setError] = useState('');

  async function run() {
    setRunning(true);
    setError('');
    try {
      setReport(await api.preflight(member));
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Error ejecutando preflight');
    } finally {
      setRunning(false);
    }
  }

  return (
    <div className="space-y-6">
      <BenchSection
        headingAs="h1"
        title="Revisión antes de entregar"
        subtitle="Chequeo automático de 9 puntos críticos para asegurarte de que nada te descalifique o rompa la demo."
        meta="9 chequeos automáticos"
        icon={<ShieldCheck size={20} weight="duotone" />}
      >
        <div className="flex flex-col gap-4 lg:flex-row lg:items-end">
          <label className="w-full max-w-xs">
            <span className="ki-label">Filtrar ownership por integrante (opcional)</span>
            <select
              className="ki-select"
              value={member}
              onChange={(e) => setMember(e.target.value)}
            >
              <option value="">Revisar todo el proyecto</option>
              {(payload.state.config.members ?? []).map((m) => (
                <option key={m.id} value={m.id}>
                  {m.id} — {m.name || m.role}
                </option>
              ))}
            </select>
          </label>

          <button className="ki-btn ki-btn-primary px-6" onClick={run} disabled={running}>
            <RocketLaunch size={16} weight="duotone" aria-hidden="true" />
            {running ? 'Revisando proyecto…' : 'Ejecutar revisión ahora'}
          </button>

          {report && (
            <div
              role="status"
              className={cx(
                'flex flex-1 items-center justify-between gap-4 rounded-[11px] border px-4 py-3',
                report.passed
                  ? 'border-pass-border bg-pass-soft'
                  : 'border-fail-border bg-fail-soft',
              )}
            >
              <div className="flex items-center gap-2.5">
                {report.passed ? (
                  <CheckCircle size={22} weight="duotone" className="text-pass" aria-hidden="true" />
                ) : (
                  <XCircle size={22} weight="duotone" className="text-fail" aria-hidden="true" />
                )}
                <span
                  className={cx(
                    'font-display text-lg font-bold tracking-tight',
                    report.passed ? 'text-pass' : 'text-fail',
                  )}
                >
                  {report.passed ? 'Todo listo para entregar' : 'Hay bloqueantes por resolver'}
                </span>
              </div>
              <span className="font-mono-tech text-xs font-semibold text-ink">
                {report.blockers} bloqueantes · {report.warnings} avisos
              </span>
            </div>
          )}
        </div>

        {error && (
          <div role="alert" className="mt-4 rounded-[10px] border border-fail-border bg-fail-soft px-4 py-3 text-sm text-fail">
            {error}
          </div>
        )}
        {!report && !error && (
          <div className="mt-5 rounded-[11px] border border-dashed border-groove bg-track p-6 text-center">
            <ShieldCheck size={34} weight="duotone" className="mx-auto text-accent-text" aria-hidden="true" />
            <p className="mt-2 text-sm text-muted">
              Pulsa <strong>Ejecutar revisión ahora</strong> para escanear secrets, licencia, deploy en vivo, Modo Demo, duración del video y evidencia de sponsors.
            </p>
          </div>
        )}
      </BenchSection>

      {report && (
        <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
          {report.checks.map((check) => (
            <article key={check.id} className="hf-card flex flex-col p-5">
              <div className="flex items-start justify-between gap-3">
                <div className="flex items-center gap-2.5">
                  <StatusIcon status={check.status} />
                  <h2 className="font-display text-sm font-bold text-ink">{check.name}</h2>
                </div>
                <span className={cx('ki-pill', pillClass(check.status))}>{statusEs[check.status]}</span>
              </div>

              <p className="font-body mt-3 text-sm text-ink-soft">{check.message}</p>

              {check.details && check.details.length > 0 && (
                <div className="scroll-thin mt-3 max-h-32 overflow-y-auto rounded-[8px] border border-groove-soft bg-track p-2.5">
                  {check.details.map((d, i) => (
                    <div key={i} className="font-mono-tech py-0.5 text-[0.72rem] text-ink-soft">
                      {d}
                    </div>
                  ))}
                </div>
              )}

              {check.remediation && (
                <div className="mt-auto pt-3">
                  <div className="flex items-start gap-2 rounded-[9px] border border-accent/25 bg-accent-soft px-3 py-2.5 text-xs text-ink-soft">
                    <Wrench size={15} weight="duotone" className="mt-0.5 shrink-0 text-accent-text" aria-hidden="true" />
                    <div>
                      <strong className="block font-semibold text-ink">Cómo resolverlo</strong>
                      {check.remediation}
                    </div>
                  </div>
                </div>
              )}
            </article>
          ))}
        </div>
      )}
    </div>
  );
}
