import { useEffect, useState } from 'react';
import {
  Check,
  CheckSquareOffset,
  Copy,
  Plus,
  Prohibit,
  ShareNetwork,
  Trash,
  UserPlus,
  UsersThree,
} from '@phosphor-icons/react';
import { api, cx, lines, unlines } from '../api';
import { BenchSection } from '../components/HudPanel';
import { PHASE_LABELS } from '../components/TapeDeck';
import type { Member, Phase, Task, TaskStatus, WarRoomPayload } from '../types';

const phases = ['all', 'recon', 'ideate', 'blueprint', 'build', 'polish', 'package', 'judge'];
const cycleOrder: TaskStatus[] = ['todo', 'in_progress', 'done'];

const statusLabels: Record<TaskStatus, string> = {
  todo: 'pendiente',
  in_progress: 'en curso',
  blocked: 'bloqueada',
  done: 'lista',
};

const statusPill: Record<TaskStatus, string> = {
  todo: '',
  in_progress: 'ki-pill-accent',
  blocked: 'ki-pill-fail',
  done: 'ki-pill-pass',
};

export function OpsBoardView({ payload }: { payload: WarRoomPayload }) {
  const tasks = payload.state.tasks.tasks ?? [];
  const [phase, setPhase] = useState('all');
  const [newTask, setNewTask] = useState<{ title: string; owner: string; priority: number; phase: Phase }>({
    title: '',
    owner: '',
    priority: 2,
    phase: payload.state.config.current_phase,
  });
  const [members, setMembers] = useState<Member[]>(payload.state.config.members ?? []);
  const [copied, setCopied] = useState('');

  useEffect(() => setMembers(payload.state.config.members ?? []), [payload.state.config.members]);

  const filtered = tasks.filter((t) => phase === 'all' || t.phase === phase);
  const lanUrls = payload.server.lan_urls ?? [];

  async function createTask() {
    if (!newTask.title.trim()) return;
    await api.createTask({ ...newTask, status: 'todo' });
    setNewTask({ ...newTask, title: '' });
  }

  async function cycle(task: Task) {
    const next =
      task.status === 'blocked'
        ? 'todo'
        : cycleOrder[(cycleOrder.indexOf(task.status) + 1) % cycleOrder.length];
    await api.patchTask(task.id, { status: next });
  }

  function patchMember(index: number, patch: Partial<Member>) {
    setMembers(members.map((m, i) => (i === index ? { ...m, ...patch } : m)));
  }

  async function saveMembers() {
    await api.updateConfig({ members });
  }

  function copy(text: string) {
    navigator.clipboard?.writeText(text);
    setCopied(text);
    window.setTimeout(() => setCopied(''), 1400);
  }

  return (
    <div className="grid gap-6 lg:grid-cols-[1.45fr_1fr]">
      <div className="min-w-0">
        <BenchSection
          headingAs="h1"
          title="Tareas y avance"
          subtitle="Haz clic en la casilla para pasar una tarea de pendiente a en curso y lista."
          meta={`${filtered.length} tareas`}
          icon={<CheckSquareOffset size={20} weight="duotone" />}
        >
          <div className="ki-switch-rail mb-5 flex-wrap" role="group" aria-label="Filtrar tareas por fase">
            {phases.map((p) => (
              <button
                key={p}
                onClick={() => setPhase(p)}
                aria-pressed={phase === p}
                className={cx('ki-switch', phase === p && 'active')}
              >
                {p === 'all' ? 'Todas' : PHASE_LABELS[p] ?? p}
              </button>
            ))}
          </div>

          <div className="mb-5 grid gap-2.5 rounded-[12px] border border-groove bg-track p-3.5 sm:grid-cols-[1fr_110px_84px_116px_auto]">
            <input
              aria-label="Título de nueva tarea"
              className="ki-input"
              placeholder="¿Qué hay que hacer ahora?"
              value={newTask.title}
              onChange={(e) => setNewTask({ ...newTask, title: e.target.value })}
              onKeyDown={(e) => {
                if (e.key === 'Enter') void createTask();
              }}
            />
            <input
              aria-label="Responsable de la tarea"
              className="ki-input"
              placeholder="Quién"
              value={newTask.owner}
              onChange={(e) => setNewTask({ ...newTask, owner: e.target.value })}
            />
            <select
              aria-label="Prioridad de la tarea"
              className="ki-select mono"
              value={newTask.priority}
              onChange={(e) => setNewTask({ ...newTask, priority: Number(e.target.value) })}
            >
              <option value={1}>P0</option>
              <option value={2}>P1</option>
              <option value={3}>P2</option>
            </select>
            <select
              aria-label="Fase de la tarea"
              className="ki-select"
              value={newTask.phase}
              onChange={(e) => setNewTask({ ...newTask, phase: e.target.value as Phase })}
            >
              {phases.slice(1).map((p) => (
                <option key={p} value={p}>
                  {PHASE_LABELS[p] ?? p}
                </option>
              ))}
            </select>
            <button className="ki-btn ki-btn-primary" onClick={createTask}>
              <Plus size={15} weight="bold" aria-hidden="true" />
              Sumar
            </button>
          </div>

          <div className="space-y-2.5">
            {filtered.map((task) => {
              const done = task.status === 'done';
              return (
                <article
                  key={task.id}
                  className={cx(
                    'flex flex-wrap items-center justify-between gap-3 rounded-[11px] border p-3 transition-colors',
                    task.status === 'blocked'
                      ? 'border-fail-border bg-fail-soft/50'
                      : done
                        ? 'border-groove-soft bg-track/70'
                        : 'border-groove-soft bg-track',
                  )}
                >
                  <div className="flex min-w-0 flex-1 items-start gap-2">
                    <button
                      role="checkbox"
                      aria-checked={done}
                      aria-label={`Alternar estado de ${task.title}`}
                      onClick={() => void cycle(task)}
                      className="grid h-9 w-9 shrink-0 place-items-center rounded-[8px] hover:bg-white"
                    >
                      <span
                        aria-hidden="true"
                        className={cx(
                          'grid h-5 w-5 place-items-center rounded-[6px] border',
                          done
                            ? 'border-pass bg-pass text-white'
                            : task.status === 'in_progress'
                              ? 'border-accent bg-accent-soft text-accent-text'
                              : 'border-groove-strong bg-white text-transparent',
                        )}
                      >
                        <Check size={12} weight="bold" aria-hidden="true" />
                      </span>
                    </button>
                    <div className="min-w-0 pt-1">
                      <div
                        className={cx(
                          'text-sm font-semibold',
                          done ? 'text-muted line-through' : 'text-ink',
                        )}
                      >
                        {task.title}
                      </div>
                      <div className="mt-1.5 flex flex-wrap items-center gap-1.5">
                        <button
                          onClick={() => void cycle(task)}
                          className={cx('ki-pill cursor-pointer', statusPill[task.status])}
                        >
                          {statusLabels[task.status]}
                        </button>
                        <span className={cx('ki-pill', task.priority === 1 && 'ki-pill-fail')}>
                          {task.priority === 1 ? 'Urgente (P0)' : task.priority === 2 ? 'Alta (P1)' : 'Normal (P2)'}
                        </span>
                        <span className="ki-pill">{PHASE_LABELS[task.phase] ?? task.phase}</span>
                        {task.owner && <span className="ki-pill">{task.owner}</span>}
                      </div>
                    </div>
                  </div>
                  <div className="flex items-center gap-1.5">
                    {task.status !== 'blocked' ? (
                      <button
                        className="ki-btn"
                        onClick={() => void api.patchTask(task.id, { status: 'blocked' })}
                      >
                        <Prohibit size={14} weight="duotone" aria-hidden="true" />
                        Bloquear
                      </button>
                    ) : (
                      <button
                        className="ki-btn"
                        onClick={() => void api.patchTask(task.id, { status: 'todo' })}
                      >
                        Desbloquear
                      </button>
                    )}
                    <button
                      className="ki-btn ki-btn-danger"
                      onClick={() => void api.deleteTask(task.id)}
                      aria-label={`Eliminar tarea ${task.title}`}
                    >
                      <Trash size={14} weight="duotone" aria-hidden="true" />
                    </button>
                  </div>
                </article>
              );
            })}
            {filtered.length === 0 && (
              <div className="rounded-[12px] border border-dashed border-groove py-10 text-center">
                <CheckSquareOffset size={32} weight="duotone" className="mx-auto text-muted" aria-hidden="true" />
                <p className="mt-2 text-sm text-muted">No hay tareas en esta fase.</p>
              </div>
            )}
          </div>
        </BenchSection>
      </div>

      <aside className="min-w-0 space-y-6">
        <div className="hf-card grid grid-cols-4 divide-x divide-groove-soft p-2">
          {(['todo', 'in_progress', 'blocked', 'done'] as TaskStatus[]).map((k) => (
            <div key={k} className="py-3 text-center">
              <div className="text-[0.7rem] font-medium text-muted">{statusLabels[k]}</div>
              <div
                className={cx(
                  'font-mono-tech mt-1 text-2xl font-bold',
                  k === 'blocked' ? 'text-fail' : k === 'done' ? 'text-pass' : 'text-ink',
                )}
              >
                {payload.status.tasks?.[k] ?? 0}
              </div>
            </div>
          ))}
        </div>

        {lanUrls.length > 0 && (
          <BenchSection
            title="Compartir en red local (LAN)"
            subtitle="Pasa este enlace a tus compañeros para que vean la consola en vivo."
            icon={<ShareNetwork size={20} weight="duotone" />}
          >
            <div className="space-y-2">
              {lanUrls.map((url) => (
                <button
                  key={url}
                  onClick={() => copy(url)}
                  className="ki-btn font-mono-tech flex w-full justify-between"
                >
                  <span>{url}</span>
                  <Copy size={15} weight="duotone" aria-hidden="true" />
                </button>
              ))}
              {copied && <div className="text-xs font-medium text-pass">Enlace copiado: {copied}</div>}
            </div>
          </BenchSection>
        )}

        <BenchSection
          title="Tu equipo y rutas"
          subtitle="Asigna carpetas a cada persona o agente para evitar que se pisen archivos."
          icon={<UsersThree size={20} weight="duotone" />}
          actions={
            <button
              className="ki-btn"
              onClick={() =>
                setMembers([
                  ...members,
                  { id: `m${members.length + 1}`, name: '', role: '', agent: 'HUMANO', owned_paths: [] },
                ])
              }
            >
              <UserPlus size={15} weight="duotone" aria-hidden="true" />
              Sumar
            </button>
          }
        >
          <div className="space-y-3">
            {members.map((member, i) => (
              <div key={member.id || i} className="space-y-2 rounded-[10px] border border-groove-soft bg-track p-3.5">
                <div className="grid grid-cols-1 gap-2 sm:grid-cols-[72px_1fr_104px_auto]">
                  <input
                    aria-label={`ID del integrante ${i + 1}`}
                    className="ki-input mono"
                    value={member.id}
                    onChange={(e) => patchMember(i, { id: e.target.value })}
                    placeholder="id"
                  />
                  <input
                    aria-label={`Nombre del integrante ${i + 1}`}
                    className="ki-input font-semibold"
                    value={member.name}
                    onChange={(e) => patchMember(i, { name: e.target.value })}
                    placeholder="Nombre"
                  />
                  <select
                    aria-label={`Tipo de agente del integrante ${i + 1}`}
                    className="ki-select mono"
                    value={member.agent || 'HUMANO'}
                    onChange={(e) => patchMember(i, { agent: e.target.value })}
                  >
                    {['HUMANO', 'DEVIN', 'CLAUDE', 'CODEX'].map((x) => (
                      <option key={x}>{x}</option>
                    ))}
                  </select>
                  <button
                    className="ki-btn ki-btn-danger"
                    onClick={() => setMembers(members.filter((_, x) => x !== i))}
                    aria-label={`Eliminar integrante ${member.name || member.id}`}
                  >
                    <Trash size={14} weight="duotone" aria-hidden="true" />
                  </button>
                </div>
                <input
                  aria-label={`Rol del integrante ${i + 1}`}
                  className="ki-input"
                  value={member.role}
                  onChange={(e) => patchMember(i, { role: e.target.value })}
                  placeholder="Rol (frontend, backend, IA, pitch)"
                />
                <textarea
                  aria-label={`Rutas asignadas al integrante ${i + 1}`}
                  className="ki-textarea mono min-h-[64px]"
                  value={unlines(member.owned_paths ?? [])}
                  onChange={(e) => patchMember(i, { owned_paths: lines(e.target.value) })}
                  placeholder="Rutas asignadas (una por línea, ej. web/)"
                />
              </div>
            ))}
            {members.length === 0 && (
              <div className="rounded-[10px] border border-dashed border-groove p-5 text-center text-sm text-muted">
                Modo individual. Si sumas equipo, agrégalos aquí para proteger sus archivos.
              </div>
            )}
          </div>
          <button className="ki-btn ki-btn-dark mt-4 w-full" onClick={saveMembers}>
            Guardar equipo
          </button>
        </BenchSection>
      </aside>
    </div>
  );
}
