import { useState } from 'react';
import { getColorByPercent } from '@pages/dashboard/viewModel';
import type { NodeProps } from './NodeParts';
import { useI18n } from '@i18n';

// Keep a bounded series only while this metric is mounted. Polling can repeat a sample.
function Trend({ percent, observedAt }: { percent: number; observedAt: string }) {
  const [series, setSeries] = useState(() => ({ observedAt, points: [percent] }));
  if (series.observedAt !== observedAt)
    setSeries({ observedAt, points: [...series.points.slice(-23), percent] });
  const points = series.points
    .map((n, index) => `${98 - (series.points.length - 1 - index) * 4},${22 - n / 5}`)
    .join(' ');
  return (
    <svg
      aria-hidden="true"
      viewBox="0 0 100 24"
      preserveAspectRatio="none"
      className="h-6 w-full text-(--theme-fg-accent)"
    >
      <polyline
        points={points}
        stroke="currentColor"
        fill="none"
        vectorEffect="non-scaling-stroke"
        strokeWidth="1.5"
      />
      <circle cx="98" cy={22 - percent / 5} r="1.5" fill="currentColor" />
    </svg>
  );
}
export function NodeUsage({ view, layout }: Pick<NodeProps, 'view' | 'layout'>) {
  const { t } = useI18n();
  const props = { mode: layout.metrics, observedAt: view.observedAt };
  return (
    <div className={layout.view === 'grid' ? 'grid grid-cols-2 gap-5' : 'flex flex-col gap-2'}>
      <Usage {...props} value={view.cpu.usagePercent} label={t('cpu')} />
      <Usage {...props} value={view.memory.usedPercent} label={t('memory')} />
    </div>
  );
}

function Usage({
  observedAt,
  value,
  mode,
  label,
}: {
  observedAt: string;
  value: number;
  mode: NodeProps['layout']['metrics'];
  label: string;
}) {
  const percent = Math.max(0, Math.min(100, value));
  const color = getColorByPercent(percent);
  if (mode === 'ring')
    return (
      <div className="flex items-center justify-between gap-3 text-xs">
        <span className="text-(--theme-fg-muted)">{label}</span>
        <span className="flex items-center gap-1.5 font-mono font-semibold">
          <svg
            aria-hidden="true"
            viewBox="0 0 24 24"
            className="size-5 -rotate-90 fill-none"
            strokeWidth="3"
          >
            <circle cx="12" cy="12" r="10" stroke="var(--theme-bg-muted)" />
            <circle
              cx="12"
              cy="12"
              r="10"
              pathLength="100"
              stroke="currentColor"
              strokeDasharray={percent + ' 100'}
              className={color}
            />
          </svg>
          {Math.round(percent)}%
        </span>
      </div>
    );
  return (
    <div className="flex min-w-0 flex-1 flex-col gap-1.5">
      <div className="flex items-center justify-between gap-2 text-xs">
        <span className="text-(--theme-fg-muted)">{label}</span>
        <span className="font-mono font-semibold tabular-nums">{Math.round(percent)}%</span>
      </div>
      {mode === 'trend' && <Trend percent={percent} observedAt={observedAt} />}
      {mode === 'bar' && (
        <div className="h-1.5 rounded-full bg-(--theme-bg-muted) overflow-hidden">
          <div
            className={`h-full rounded-full bg-current ${color}`}
            style={{ width: percent + '%' }}
          />
        </div>
      )}
    </div>
  );
}
