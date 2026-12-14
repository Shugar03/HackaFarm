import { useEffect, useState } from 'react';
import { cx } from '../api';

function formatRemaining(ms: number) {
  const negative = ms < 0;
  const total = Math.floor(Math.abs(ms) / 1000);
  const h = Math.floor(total / 3600);
  const m = Math.floor((total % 3600) / 60);
  const s = total % 60;
  return `${negative ? '-' : ''}${String(h).padStart(2, '0')}:${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
}

export function MissionCountdown({ deadline, isOverdue }: { deadline: string; isOverdue: boolean }) {
  const [now, setNow] = useState(() => Date.now());

  useEffect(() => {
    const timer = window.setInterval(() => setNow(Date.now()), 1000);
    return () => window.clearInterval(timer);
  }, []);

  const remainingMs = new Date(deadline).getTime() - now;

  return (
    <div
      aria-live="off"
      className={cx(
        'font-mono-tech mt-2 text-[clamp(3.2rem,7vw,6.4rem)] font-bold leading-[0.94] tracking-[-0.05em]',
        isOverdue ? 'text-fail' : 'text-ink',
      )}
    >
      {formatRemaining(remainingMs)}
    </div>
  );
}
