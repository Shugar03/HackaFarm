import type { ReactNode } from 'react';
import { cx } from '../api';

interface BenchSectionProps {
  title: string;
  subtitle?: string;
  meta?: string;
  icon?: ReactNode;
  actions?: ReactNode;
  children: ReactNode;
  className?: string;
  headingAs?: 'h1' | 'h2';
}

export function BenchSection({
  title,
  subtitle,
  meta,
  icon,
  actions,
  children,
  className,
  headingAs = 'h2',
}: BenchSectionProps) {
  const Heading = headingAs;
  return (
    <section className={cx('hf-card p-5 lg:p-6', className)}>
      <header className="mb-5 flex flex-wrap items-start justify-between gap-3 border-b border-groove-soft pb-4">
        <div className="flex min-w-0 items-start gap-3">
          {icon && (
            <span
              aria-hidden="true"
              className="mt-0.5 grid h-9 w-9 shrink-0 place-items-center rounded-[10px] bg-accent-soft text-accent-text"
            >
              {icon}
            </span>
          )}
          <div className="min-w-0">
            <div className="flex flex-wrap items-center gap-2.5">
              <Heading className="font-display text-[1.08rem] font-bold tracking-[-0.015em] text-ink">
                {title}
              </Heading>
              {meta && <span className="ki-pill">{meta}</span>}
            </div>
            {subtitle && <p className="font-body mt-1 text-xs leading-relaxed text-muted">{subtitle}</p>}
          </div>
        </div>
        {actions && <div className="flex shrink-0 flex-wrap items-center gap-2">{actions}</div>}
      </header>
      <div>{children}</div>
    </section>
  );
}
