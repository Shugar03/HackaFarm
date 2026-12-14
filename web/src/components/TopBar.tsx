import { useState } from 'react';
import {
  Check,
  CheckSquareOffset,
  Compass,
  Copy,
  House,
  Lightbulb,
  MicrophoneStage,
  Package,
  ShieldCheck,
  UsersThree,
  User,
  WifiHigh,
  WifiSlash,
} from '@phosphor-icons/react';
import type { WarRoomPayload } from '../types';
import { cx } from '../api';
import { RakeMark } from './RakeMark';
import type { ViewKey } from './Sidebar';

const NAV_ITEMS: Array<{ key: ViewKey; label: string; icon: typeof House }> = [
  { key: 'command', label: 'Inicio', icon: House },
  { key: 'recon', label: 'Recon', icon: Compass },
  { key: 'blueprint', label: 'Ideas y Plan', icon: Lightbulb },
  { key: 'ops', label: 'Tareas', icon: CheckSquareOffset },
  { key: 'preflight', label: 'Checklist', icon: ShieldCheck },
  { key: 'pitch', label: 'Pitch', icon: MicrophoneStage },
  { key: 'export', label: 'Entrega', icon: Package },
];

export function TopBar({
  payload,
  connected,
  activeView,
  onSelectView,
}: {
  payload: WarRoomPayload;
  connected: boolean;
  activeView: ViewKey;
  onSelectView: (key: ViewKey) => void;
}) {
  const [copied, setCopied] = useState(false);
  const cfg = payload.state.config;
  const status = payload.status;
  const lanUrls = payload.server.lan_urls ?? [];

  async function copyLan() {
    if (!lanUrls.length) return;
    await navigator.clipboard.writeText(lanUrls.join('\n'));
    setCopied(true);
    window.setTimeout(() => setCopied(false), 1500);
  }

  return (
    <header className="sticky top-0 z-40 border-b border-groove bg-bezel/95 backdrop-blur-sm">
      <div className="mx-auto flex min-h-[68px] max-w-[1440px] flex-wrap items-center justify-between gap-3 px-4 py-2.5 lg:flex-nowrap lg:px-7">
        <div className="flex min-w-0 items-center gap-3">
          <RakeMark size={34} />
          <div className="min-w-0">
            <div className="font-display truncate text-[1.06rem] font-bold tracking-[-0.02em] text-ink">
              {cfg.project_name}
            </div>
            <div className="flex items-center gap-1.5 truncate text-xs text-muted">
              <span>{cfg.hackathon_name}</span>
              <span aria-hidden="true">·</span>
              <span className="inline-flex items-center gap-1">
                {cfg.mode === 'team' ? (
                  <UsersThree size={13} weight="duotone" aria-hidden="true" />
                ) : (
                  <User size={13} weight="duotone" aria-hidden="true" />
                )}
                {cfg.mode === 'team' ? 'Equipo' : 'Solo'}
              </span>
            </div>
          </div>
        </div>

        <nav
          aria-label="Navegación principal de HackaFarm"
          className="ki-switch-rail order-3 w-full overflow-x-auto scroll-thin lg:order-2 lg:w-auto"
        >
          {NAV_ITEMS.map((item) => {
            const Icon = item.icon;
            const active = activeView === item.key;
            return (
              <button
                key={item.key}
                onClick={() => onSelectView(item.key)}
                aria-current={active ? 'page' : undefined}
                className={cx('ki-switch', active && 'active')}
              >
                <Icon size={16} weight={active ? 'duotone' : 'regular'} aria-hidden="true" />
                <span>{item.label}</span>
              </button>
            );
          })}
        </nav>

        <div className="order-2 flex shrink-0 items-center gap-2 lg:order-3">
          {(status.is_overdue || status.is_feature_freeze || status.is_early_submit_window) && (
            <span
              className={cx(
                'ki-pill',
                status.is_overdue || status.is_feature_freeze ? 'ki-pill-fail' : 'ki-pill-accent',
              )}
            >
              <span
                aria-hidden="true"
                className={cx(
                  'ki-led',
                  status.is_overdue || status.is_feature_freeze ? 'ki-led-fail' : 'ki-led-accent',
                )}
              />
              {status.is_overdue ? 'Vencido' : status.is_feature_freeze ? 'Congelado' : 'Entrega temprana'}
            </span>
          )}

          <span
            className={cx('ki-pill', connected ? 'ki-pill-pass' : 'ki-pill-fail')}
            title="Sincronización en vivo con .hackafarm/ y tus agentes MCP"
          >
            {connected ? (
              <WifiHigh size={14} weight="bold" aria-hidden="true" />
            ) : (
              <WifiSlash size={14} weight="bold" aria-hidden="true" />
            )}
            {connected ? `Conectado (${payload.server.connected_clients})` : 'Sin conexión'}
          </span>

          {lanUrls.length > 0 && (
            <button
              onClick={copyLan}
              className="ki-pill ki-pill-accent cursor-pointer"
              title={lanUrls.join(', ')}
              aria-label="Copiar enlace LAN para tu equipo"
            >
              {copied ? (
                <Check size={13} weight="bold" aria-hidden="true" />
              ) : (
                <Copy size={13} weight="bold" aria-hidden="true" />
              )}
              {copied ? 'Copiado' : 'Compartir LAN'}
            </button>
          )}
        </div>
      </div>
    </header>
  );
}
