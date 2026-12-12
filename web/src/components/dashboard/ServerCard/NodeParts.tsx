import React from 'react';
import type { LucideIcon } from 'lucide-react';
import AlertTriangle from 'lucide-react/dist/esm/icons/alert-triangle';
import BarChart3 from 'lucide-react/dist/esm/icons/bar-chart-3';
import Network from 'lucide-react/dist/esm/icons/network';
import ChevronRight from 'lucide-react/dist/esm/icons/chevron-right';
import { Link, useNavigate } from 'react-router';
import { useI18n } from '@i18n';
import Button from '@components/ui/Button';
import { isPVESystem, PlatformLogo, SystemLogo } from '@components/system/SystemLogo';
import type { ServerViewModel } from '@pages/dashboard/viewModel';
import type { NodeLayout } from '@app-types/admin';

export interface NodeProps {
  view: ServerViewModel;
  layout: NodeLayout;
  canOpenHistory: boolean;
  canOpenTraffic: boolean;
  canOpenPVE: boolean;
  preview: boolean;
  onPageChange: (id: string | null) => void;
}

const stopPropagation = (event: React.SyntheticEvent) => event.stopPropagation();

export function NodeIdentity({
  view,
  canOpenPVE,
  preview,
  children,
}: Pick<NodeProps, 'view' | 'canOpenPVE' | 'preview'> & { children?: React.ReactNode }) {
  const { t } = useI18n();
  const isAlive = view.isAlive;
  return (
    <div className="grid grid-cols-[minmax(0,1fr)_auto] items-start gap-4">
      <div className="flex min-w-0 items-center gap-3">
        {canOpenPVE && isPVESystem(view.system) ? (
          <Link
            to={`/pve/${view.id}`}
            className="ui-focus-ring flex shrink-0 items-center justify-center rounded-md p-2 hover:bg-(--theme-bg-muted)"
            title={t('pve_open')}
            aria-label={t('pve_open')}
            onClick={stopPropagation}
          >
            <SystemLogo system={view.system} size={24} />
          </Link>
        ) : (
          <div
            className="p-2 flex shrink-0 items-center justify-center"
            title={`${view.system.platform || view.system.os || ''}`.trim()}
          >
            {preview ? (
              <PlatformLogo platform="linux" size={24} />
            ) : (
              <SystemLogo system={view.system} size={24} />
            )}
          </div>
        )}
        <div className="min-w-0 flex-1 overflow-hidden">
          <h3
            className="truncate font-bold leading-tight text-(--theme-fg-default) dark:text-(--theme-fg-strong)"
            title={view.hostname}
          >
            {view.hostname}
          </h3>
          <div className="mt-1 flex min-w-0 items-center gap-2 text-xs text-(--theme-fg-muted) dark:text-(--theme-fg-neutral)">
            <span
              className={`size-1.5 shrink-0 rounded-full ${isAlive ? 'bg-(--theme-fg-success-muted)' : 'bg-(--theme-fg-danger-muted)'}`}
            />
            <span className="shrink-0">{isAlive ? t('online') : t('offline')}</span>
            {isAlive && (
              <>
                <span className="h-3 w-px shrink-0 bg-(--theme-border-default) dark:bg-(--theme-canvas-muted)/70" />
                <span className="truncate font-mono text-[11px] text-(--theme-fg-muted) dark:text-(--theme-fg-neutral)">
                  {view.uptime}
                </span>
              </>
            )}
          </div>
        </div>
      </div>

      {isAlive && (
        <div className="flex shrink-0 justify-self-end gap-2">
          {view.raid.showAlert && (
            <div className="flex items-center gap-1 bg-(--theme-bg-danger-subtle) dark:bg-(--theme-bg-danger-muted) text-(--theme-fg-danger) px-2 py-1 rounded text-[10px] font-bold animate-pulse">
              <AlertTriangle size={12} />
              <span>{t('raid_short')}</span>
            </div>
          )}
          {children}
        </div>
      )}
    </div>
  );
}

export function NodeActions({
  view,
  canOpenHistory,
  canOpenTraffic,
  compact,
}: Pick<NodeProps, 'view' | 'canOpenHistory' | 'canOpenTraffic'> & { compact?: boolean }) {
  const { t } = useI18n();
  const navigate = useNavigate();

  function action(enabled: boolean, path: string, Icon: LucideIcon, label: string, title = label) {
    const hint = enabled ? title : t('stats_login_required');
    return (
      <Button
        variant={compact ? 'icon' : 'plain'}
        size="none"
        disabled={!enabled}
        title={hint}
        aria-label={hint}
        onClick={(event) => {
          event.stopPropagation();
          navigate(path);
        }}
        className={compact ? '' : 'node-action'}
        icon={compact ? Icon : undefined}
      >
        {!compact && (
          <>
            <span className="inline-flex min-w-0 items-center gap-1.5">
              <span className="node-action-icon rounded p-1">
                <Icon size={10} />
              </span>
              <span className="node-action-label truncate">{label}</span>
            </span>
            <ChevronRight size={12} className="shrink-0" />
          </>
        )}
      </Button>
    );
  }

  return (
    <div className={compact ? 'flex gap-1' : 'grid grid-cols-2 gap-2'}>
      {action(canOpenHistory, `/statistics/${view.id}`, BarChart3, t('dashboard_statistics'))}
      {action(
        canOpenTraffic,
        `/traffic/${view.id}`,
        Network,
        t('traffic_short'),
        t('traffic_title'),
      )}
    </div>
  );
}
