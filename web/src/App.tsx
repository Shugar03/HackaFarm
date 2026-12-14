import { useEffect, useState } from 'react';
import { WarningCircle, X } from '@phosphor-icons/react';
import { onApiError, useWarRoomState } from './api';
import { RakeMark } from './components/RakeMark';
import type { ViewKey } from './components/Sidebar';
import { TopBar } from './components/TopBar';
import { CommandView } from './views/CommandView';
import { ReconView } from './views/ReconView';
import { BlueprintView } from './views/BlueprintView';
import { OpsBoardView } from './views/OpsBoardView';
import { PreflightView } from './views/PreflightView';
import { PitchView } from './views/PitchView';
import { ExportView } from './views/ExportView';

export function App() {
  const [view, setView] = useState<ViewKey>('command');
  const [mutationError, setMutationError] = useState('');
  const { payload, error, connected } = useWarRoomState();

  useEffect(() => {
    return onApiError((msg) => setMutationError(msg));
  }, []);

  if (error && !payload) {
    return (
      <main className="flex min-h-[100dvh] items-center justify-center bg-aluminum p-6">
        <div className="hf-card w-full max-w-md p-7">
          <div className="mb-3 inline-flex items-center gap-2 rounded-full bg-fail-soft px-3 py-1 text-xs font-semibold text-fail">
            <WarningCircle size={15} weight="duotone" aria-hidden="true" />
            Error de conexión
          </div>
          <h1 className="font-display text-xl font-bold text-ink">No se pudo conectar con HackaFarm</h1>
          <p className="font-body mt-2 text-sm text-muted">{error}</p>
        </div>
      </main>
    );
  }

  if (!payload) {
    return (
      <main className="flex min-h-[100dvh] items-center justify-center bg-aluminum p-6">
        <div className="flex flex-col items-center text-center">
          <RakeMark size={44} />
          <h1 className="font-display mt-3 text-xl font-bold tracking-tight text-ink">
            Preparando tu espacio HackaFarm…
          </h1>
          <p className="mt-1 text-sm text-muted">Sincronizando tu estado local y tus agentes</p>
        </div>
      </main>
    );
  }

  return (
    <div className="min-h-[100dvh] bg-aluminum text-ink">
      <a href="#main-content" className="skip-link">
        Saltar al contenido principal
      </a>
      <TopBar payload={payload} connected={connected} activeView={view} onSelectView={setView} />
      {mutationError && (
        <div className="mx-auto max-w-[1440px] px-4 pt-4 lg:px-7">
          <div
            role="alert"
            className="flex items-center justify-between gap-4 rounded-[12px] border border-fail-border bg-fail-soft px-4 py-3 text-sm text-fail"
          >
            <span className="inline-flex items-center gap-2 font-medium">
              <WarningCircle size={18} weight="duotone" aria-hidden="true" />
              No se pudo guardar el cambio: {mutationError}
            </span>
            <button
              className="ki-btn ki-btn-danger"
              onClick={() => setMutationError('')}
              aria-label="Cerrar alerta de error"
            >
              <X size={14} weight="bold" aria-hidden="true" />
              Cerrar
            </button>
          </div>
        </div>
      )}
      <main id="main-content" className="mx-auto max-w-[1440px] px-4 py-6 lg:px-7 lg:py-7">
        {view === 'command' && <CommandView payload={payload} onNavigate={setView} />}
        {view === 'recon' && <ReconView payload={payload} />}
        {view === 'blueprint' && <BlueprintView payload={payload} />}
        {view === 'ops' && <OpsBoardView payload={payload} />}
        {view === 'preflight' && <PreflightView payload={payload} />}
        {view === 'pitch' && <PitchView payload={payload} />}
        {view === 'export' && <ExportView payload={payload} />}
      </main>
    </div>
  );
}
