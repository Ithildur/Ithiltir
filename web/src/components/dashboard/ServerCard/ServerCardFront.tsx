import React from 'react';
import Cpu from 'lucide-react/dist/esm/icons/cpu';
import MemoryStick from 'lucide-react/dist/esm/icons/memory-stick';
import TrendingUp from 'lucide-react/dist/esm/icons/trending-up';
import { useI18n } from '@i18n';
import { Tooltip } from '@components/ui/Tooltip';
import { formatBytes } from '@pages/dashboard/viewModel';
import type { NodeRegion } from '@app-types/admin';
import MiniGauge from '@components/dashboard/MiniGauge';
import { NetworkRowFull } from '@components/dashboard/NetworkRow';
import UptimeRow from './UptimeRow';
import { NodeActions, NodeIdentity, type NodeProps } from './NodeParts';
import { NodeUsage } from './Usage';

const tagStyle =
  'max-w-64 truncate rounded-md border border-(--theme-border-subtle) bg-(--theme-bg-muted) px-1.5 py-0.5 text-[10px]/3 font-medium text-(--theme-fg-muted) dark:border-(--theme-border-default) dark:bg-(--theme-canvas-muted) dark:text-(--theme-fg-neutral)';

const NodeTags = React.memo(
  function NodeTags({ tags }: { tags: string[] }) {
    const row = React.useRef<HTMLDivElement>(null);
    const sizes = React.useRef<HTMLSpanElement>(null);
    const [count, setCount] = React.useState(tags.length);

    React.useLayoutEffect(() => {
      if (tags.length === 1) {
        setCount(1);
        return;
      }
      const container = row.current!;
      const measure = sizes.current!;
      const pairs = measure.querySelectorAll<HTMLElement>(':scope > span');
      const calculate = () => {
        const width = container.clientWidth;
        if (!width) return;
        // Each measured pair gives the tag and the remaining-count badge after it.
        let visible = 0;
        for (const pair of pairs) {
          if (pair.offsetLeft + pair.scrollWidth > width) break;
          visible++;
        }
        setCount(Math.max(1, visible));
      };
      calculate();
      const observer = new ResizeObserver(calculate);
      observer.observe(container);
      observer.observe(measure);
      return () => observer.disconnect();
    }, [tags]);

    return (
      <Tooltip content={tags.join('\n')} className="min-w-0">
        <div
          ref={row}
          className="relative flex h-5 items-center gap-1 overflow-hidden whitespace-nowrap"
        >
          {tags.slice(0, count).map((tag, index) => (
            <span
              key={index}
              className={`${tagStyle} ${index === count - 1 ? 'min-w-0' : 'shrink-0'}`}
            >
              {tag}
            </span>
          ))}
          {count < tags.length && (
            <span
              className={`${tagStyle} shrink-0 text-(--theme-fg-subtle) dark:text-(--theme-fg-control-muted)`}
            >
              +{tags.length - count}
            </span>
          )}
          {tags.length > 1 && (
            <span
              ref={sizes}
              aria-hidden="true"
              className="invisible absolute left-0 flex w-max gap-1"
            >
              {tags.map((tag, i) => (
                <span key={i} className="relative flex">
                  <span className={tagStyle}>{tag}</span>
                  {i + 1 < tags.length && (
                    <span className={`${tagStyle} absolute left-full ml-1`}>
                      +{tags.length - i - 1}
                    </span>
                  )}
                </span>
              ))}
            </span>
          )}
        </div>
      </Tooltip>
    );
  },
  (prev, next) =>
    prev.tags.length === next.tags.length && prev.tags.every((tag, i) => tag === next.tags[i]),
);

const ServerCardFront = (props: NodeProps & { children: React.ReactNode }) => {
  const { view, layout } = props;
  const { t } = useI18n();
  const isAlive = view.isAlive;
  const cardStyle = isAlive
    ? 'hover:border-(--theme-border-interactive-hover) dark:hover:border-(--theme-fg-accent)/40'
    : 'opacity-60 cursor-not-allowed';

  const cpuTooltip = view.cpu.hasDetails
    ? view.cpu.modelName || t('dashboard_unknown_cpu_model')
    : t('dashboard_cpu_info_unavailable');

  const toMB = (b: number) => (b / 1024 / 1024).toFixed(0);
  const memTooltip = `${t('mem_used')}: ${toMB(view.memory.used)} MB
${t('mem_buff')}: ${toMB(view.memory.buffers + view.memory.cached)} MB
${t('mem_avail')}: ${toMB(view.memory.available)} MB
${t('mem_total')}: ${toMB(view.memory.total)} MB`;
  const regions: Record<NodeRegion, React.ReactNode> = {
    identity: (
      <>
        <NodeIdentity {...props}>{props.children}</NodeIdentity>
        <div className="h-6 min-w-0 overflow-hidden py-0.5" aria-hidden={view.tags.length === 0}>
          {view.tags.length > 0 && <NodeTags tags={view.tags} />}
        </div>
      </>
    ),
    metrics:
      layout.metrics !== 'ring' ? (
        <NodeUsage {...props} />
      ) : (
        <div className="flex justify-around items-center py-0 gap-6">
          <Tooltip content={cpuTooltip} className="cursor-help">
            <MiniGauge
              value={view.cpu.usagePercent}
              label={t('cpu')}
              icon={Cpu}
              detail={
                view.cpu.coresLogical ? (
                  <span className="text-xs text-(--theme-fg-default) dark:text-(--theme-fg-default) font-mono">
                    {view.cpu.coresLogical} Threads
                  </span>
                ) : undefined
              }
            />
          </Tooltip>
          <div className="h-10 w-px bg-(--theme-border-default) dark:bg-(--theme-canvas-muted)/70" />
          <Tooltip content={memTooltip} className="cursor-help">
            <MiniGauge
              value={view.memory.usedPercent}
              label={t('memory')}
              icon={MemoryStick}
              detail={
                <span className="text-xs text-(--theme-fg-default) dark:text-(--theme-fg-default) font-mono">
                  {(view.memory.used / 1024 / 1024 / 1024).toFixed(1)} G /{' '}
                  {(view.memory.total / 1024 / 1024 / 1024).toFixed(1)} G
                </span>
              }
            />
          </Tooltip>
        </div>
      ),

    network: (
      <>
        <NetworkRowFull
          label={t('curr_speed')}
          up={`${formatBytes(view.network.rateOut)}/s`}
          down={`${formatBytes(view.network.rateIn)}/s`}
        />
        <NetworkRowFull
          label={t('total_trans')}
          up={formatBytes(view.network.totalOut)}
          down={formatBytes(view.network.totalIn)}
          isTotal
        />
      </>
    ),
    load: (
      <div className="flex justify-between items-center bg-(--theme-bg-default) dark:bg-(--theme-bg-default) px-3 py-1.5 rounded-lg border border-(--theme-border-muted) dark:border-(--theme-border-default)">
        <div className="flex items-center gap-2">
          <span className="p-1 rounded bg-(--theme-bg-interactive-muted) dark:bg-(--theme-canvas-muted)/70 text-(--theme-fg-interactive)">
            <TrendingUp size={10} />
          </span>
          <span className="text-xs text-(--theme-fg-muted) dark:text-(--theme-fg-neutral) font-medium">
            {t('load')}
          </span>
        </div>
        <span className="text-xs font-mono text-(--theme-fg-default) dark:text-(--theme-fg-default)">
          {view.cpu.load1.toFixed(2)} / {view.cpu.load5.toFixed(2)} / {view.cpu.load15.toFixed(2)}
        </span>
      </div>
    ),
    uptime: view.uptimeHistory && <UptimeRow serverID={view.id} history={view.uptimeHistory} />,
    actions: <NodeActions {...props} />,
  };
  return (
    <div
      className={`dashboard-server flex flex-col transition-colors motion-reduce:transition-none overflow-hidden p-4 ${layout.details === 'flip' ? 'absolute inset-0 backface-hidden cursor-pointer justify-between gap-1.25 pb-2' : 'gap-3'} ${cardStyle}`}
    >
      {layout.regions.map((region) => (
        <React.Fragment key={region}>{regions[region]}</React.Fragment>
      ))}
    </div>
  );
};
export default ServerCardFront;
