import type { ReactNode } from 'react';
import ArrowDown from 'lucide-react/dist/esm/icons/arrow-down';
import ArrowUp from 'lucide-react/dist/esm/icons/arrow-up';
import { useI18n } from '@i18n';
import type { NodeRegion } from '@app-types/admin';
import { formatBytes, type ServerViewModel } from '@pages/dashboard/viewModel';
import { NodeActions, NodeIdentity, type NodeProps } from './ServerCard/NodeParts';
import { NodeUsage } from './ServerCard/Usage';
import UptimeRow from './ServerCard/UptimeRow';
import { useNodeDetails } from './ServerCard/useNodeDetails';

type Props = Omit<NodeProps, 'view'> & { servers: ServerViewModel[]; compact: boolean };

const labels = {
  identity: 'theme_preview_server',
  metrics: 'node_usage',
  network: 'curr_speed',
  load: 'load',
  uptime: 'uptime',
  actions: 'common_actions',
} as const;

function NodeRow(props: NodeProps) {
  const { view, layout } = props;
  const { t } = useI18n();
  const { trigger, onSurfaceClick, details } = useNodeDetails(props);
  const table = layout.view === 'table';
  const regions: Record<NodeRegion, ReactNode> = {
    identity: (
      <>
        <NodeIdentity {...props}>{trigger}</NodeIdentity>
        {view.tags.length > 0 && (
          <div
            className="mt-1 truncate pl-13 text-xs text-(--theme-fg-muted)"
            title={view.tags.join(' · ')}
          >
            {view.tags.join(' · ')}
          </div>
        )}
      </>
    ),
    metrics: <NodeUsage {...props} />,
    network: (
      <div className="space-y-1 font-mono tabular-nums whitespace-nowrap">
        <div className="flex items-center gap-2">
          <ArrowDown size={14} aria-label={t('recv')} className="text-(--theme-fg-success-muted)" />
          {formatBytes(view.network.rateIn)}/s
        </div>
        <div className="flex items-center gap-2">
          <ArrowUp size={14} aria-label={t('sent')} className="text-(--theme-fg-warning-muted)" />
          {formatBytes(view.network.rateOut)}/s
        </div>
      </div>
    ),
    load: (
      <span className="font-mono tabular-nums">
        {[view.cpu.load1, view.cpu.load5, view.cpu.load15].map((n) => n.toFixed(2)).join(' / ')}
      </span>
    ),
    uptime: view.uptimeHistory ? (
      <UptimeRow serverID={view.id} history={view.uptimeHistory} />
    ) : null,
    actions: <NodeActions {...props} compact={table} />,
  };
  const Row = table ? 'tr' : 'div';
  const Cell = table ? 'td' : 'div';
  const row = (
    <Row
      onClick={onSurfaceClick}
      className={`node-row ${view.isAlive ? 'cursor-pointer hover:bg-(--theme-surface-row-hover)' : 'opacity-60'}`}
    >
      {layout.regions.map((region) => (
        <Cell key={region} data-region={region}>
          {['load', 'network', 'uptime'].includes(region) && (
            <span className="node-label">{t(labels[region])}</span>
          )}
          {regions[region] ?? '—'}
        </Cell>
      ))}
    </Row>
  );
  if (table)
    return (
      <>
        {row}
        {details && (
          <tr>
            <td colSpan={layout.regions.length} className="p-4">
              {details}
            </td>
          </tr>
        )}
      </>
    );
  return (
    <li className="dashboard-server overflow-hidden">
      {row}
      {details && <div className="p-4">{details}</div>}
    </li>
  );
}

export default function NodeRows({ servers, compact, ...props }: Props) {
  const { t } = useI18n();
  const { layout } = props;
  const regions = servers.some((view) => view.uptimeHistory)
    ? layout.regions
    : layout.regions.filter((region) => region !== 'uptime');
  const rowLayout = { ...layout, regions };
  const rows = servers.map((view) => (
    <NodeRow key={view.id} {...props} layout={rowLayout} view={view} />
  ));
  return (
    <div
      className="@container"
      data-slot="node-rows"
      data-density={compact ? 'compact' : 'comfortable'}
    >
      {layout.view === 'list' ? (
        <ul className="space-y-3">{rows}</ul>
      ) : (
        <div className="dashboard-server overflow-hidden">
          <table className="ui-table node-table w-full text-left">
            <thead>
              <tr>
                {regions.map((region) => (
                  <th scope="col" key={region} data-region={region}>
                    {t(labels[region])}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>{rows}</tbody>
          </table>
        </div>
      )}
    </div>
  );
}
