import React from 'react';
import ArrowDown from 'lucide-react/dist/esm/icons/arrow-down';
import ArrowUp from 'lucide-react/dist/esm/icons/arrow-up';
import AlertTriangle from 'lucide-react/dist/esm/icons/alert-triangle';
import CircleCheck from 'lucide-react/dist/esm/icons/circle-check';
import Cpu from 'lucide-react/dist/esm/icons/cpu';
import Filter from 'lucide-react/dist/esm/icons/filter';
import Network from 'lucide-react/dist/esm/icons/network';
import Server from 'lucide-react/dist/esm/icons/server';
import ArrowLeft from 'lucide-react/dist/esm/icons/arrow-left';
import { NodeDetails } from '@components/dashboard/ServerCard/ServerCardBack';
import { NodeActions, NodeIdentity } from '@components/dashboard/ServerCard/NodeParts';
import Button from '@components/ui/Button';
import Shield from 'lucide-react/dist/esm/icons/shield';
import { useI18n } from '@i18n';
import { type ServerViewModel, formatBytes } from '@pages/dashboard/viewModel';
import type { GroupView } from '@app-types/frontMetrics';

import { DraggableFloatingButton } from '@components/ui/DraggableFloatingButton';
import Card from '@components/ui/Card';
import GroupFilter from '@components/dashboard/GroupFilter';
import Header from '@components/dashboard/Header';
import ServerCard from '@components/dashboard/ServerCard';

import type { ThemeDashboardSpec } from '@app-types/admin';
import type { PreferenceProps } from '@components/dashboard/NodePreferencesForm';
import { resolveNodeLayout } from './useNodePreferences';
const NodeRows = React.lazy(() => import('@components/dashboard/NodeRows'));

interface Props {
  theme: ThemeDashboardSpec;
  pageID: string | null;
  onPageChange: (id: string | null) => void;
  serverViews: ServerViewModel[];
  groups: GroupView[];
  layoutPreferences?: PreferenceProps;
  isLoading?: boolean;
  canOpenHistory: boolean;
  canOpenTraffic: boolean;
  canOpenPVE: boolean;
}
export default function DashboardLayout({
  theme,
  pageID,
  onPageChange,
  layoutPreferences,
  serverViews,
  groups,
  isLoading,
  canOpenHistory,
  canOpenTraffic,
  canOpenPVE,
}: Props) {
  const { t } = useI18n();
  const [searchTerm, setSearchTerm] = React.useState('');
  const [selectedGroupIds, setSelectedGroupIds] = React.useState<number[]>([]);
  const layout = layoutPreferences
    ? resolveNodeLayout(theme.nodes, layoutPreferences.preferences)
    : theme.nodes;
  const access = {
    onPageChange,
    canOpenHistory,
    canOpenTraffic,
    canOpenPVE,
    preview: !layoutPreferences,
  };
  const showSummary = theme.summary !== 'hidden' && theme.regions.includes('summary');
  const separateFilter = theme.regions.includes('group-filter') || !showSummary;
  React.useEffect(() => {
    const validIds = new Set(groups.map((group) => group.id));
    setSelectedGroupIds((current) => {
      const next = current.filter((id) => validIds.has(id));
      return next.length === current.length ? current : next;
    });
  }, [groups]);

  const groupById = React.useMemo(
    () => new Map(groups.map((group) => [group.id, group])),
    [groups],
  );
  const summary = React.useMemo(() => {
    const filteredServers: typeof serverViews = [];
    let healthyNodes = 0;
    let cpuTotal = 0;
    let anomalies = 0;
    let throughputIn = 0;
    let throughputOut = 0;
    let allowedNodes: Set<string> | null = null;

    if (selectedGroupIds.length > 0) {
      const nextAllowed = new Set<string>();

      selectedGroupIds.forEach((gid) => {
        const group = groupById.get(gid);
        if (group) {
          group.node_ids.forEach((nid) => nextAllowed.add(String(nid)));
        }
      });

      allowedNodes = nextAllowed;
    }

    const tokens = searchTerm.trim().toLowerCase().split(/\s+/).filter(Boolean);

    serverViews.forEach((view) => {
      if (allowedNodes && !allowedNodes.has(view.id)) return;
      if (tokens.length > 0 && !tokens.every((token) => view.searchText.includes(token))) return;

      filteredServers.push(view);
      if (view.isAlive) healthyNodes += 1;
      cpuTotal += view.cpu.usagePercent;
      if (!view.isAlive) anomalies += 1;
      if (view.raid.showAlert) anomalies += 1;
      if (view.cpu.usagePercent > 85 || view.disk.usedPercent > 85) anomalies += 1;
      throughputIn += view.network.rateIn;
      throughputOut += view.network.rateOut;
    });

    const totalNodes = filteredServers.length;

    return {
      anomalies,
      avgCpu: totalNodes === 0 ? 0 : Math.round(cpuTotal / totalNodes),
      filteredServers,
      healthyNodes,
      throughputIn,
      throughputOut,
      totalNodes,
    };
  }, [groupById, serverViews, searchTerm, selectedGroupIds]);

  const {
    anomalies,
    avgCpu,
    filteredServers,
    healthyNodes,
    throughputIn,
    throughputOut,
    totalNodes,
  } = summary;

  const compact = theme.density === 'compact';

  const summaryStrip = theme.summary === 'strip';
  const summaryCardClass = `dashboard-summary ${compact ? 'dashboard-summary-compact p-3.5' : 'p-4'}`;
  const summaryGridClass = `grid grid-cols-2 @min-[45rem]/content:grid-cols-4 @min-[76rem]/content:grid-cols-5 ${compact ? 'gap-3' : 'gap-4'}`;
  const serverGridClass = compact
    ? 'grid grid-cols-1 gap-4 @min-[45rem]/content:grid-cols-2 @min-[60rem]/content:grid-cols-3 @min-[76rem]/content:grid-cols-4'
    : 'grid grid-cols-1 gap-6 @min-[45rem]/content:grid-cols-2 @min-[60rem]/content:grid-cols-3 @min-[76rem]/content:grid-cols-4';
  const summaryValueClass = compact
    ? 'text-xl font-bold font-mono'
    : 'text-2xl font-bold font-mono';
  const summaryThroughputClass = compact
    ? 'grid gap-0.5 text-sm font-semibold font-mono leading-tight'
    : 'grid gap-1 text-sm font-semibold font-mono leading-tight';
  const summaryIconClass = compact ? 'rounded-2xl p-2.5' : 'rounded-full p-3';
  const totalNodesLabel =
    selectedGroupIds.length === 0
      ? t('total_nodes')
      : selectedGroupIds.length === 1
        ? (groupById.get(selectedGroupIds[0])?.name ?? t('total_nodes'))
        : t('admin_nodes_filter');
  const throughputRows = (
    <span className={summaryThroughputClass}>
      <span className="inline-flex items-center gap-1.5" title={t('recv')} aria-label={t('recv')}>
        <ArrowDown size={12} className="text-(--theme-fg-success-muted)" aria-hidden="true" />
        {formatBytes(throughputIn)}/s
      </span>
      <span className="inline-flex items-center gap-1.5" title={t('sent')} aria-label={t('sent')}>
        <ArrowUp size={12} className="text-(--theme-fg-warning-muted)" aria-hidden="true" />
        {formatBytes(throughputOut)}/s
      </span>
    </span>
  );

  const desktopGroupFilter =
    !separateFilter && groups.length > 0 ? (
      <GroupFilter
        groups={groups}
        selectedIds={selectedGroupIds}
        onChange={setSelectedGroupIds}
        align="right"
        customTrigger={
          <button
            aria-label={t('admin_nodes_filter')}
            className={`relative rounded-xl p-2 text-sm font-medium transition-colors ${
              selectedGroupIds.length > 0
                ? 'bg-(--theme-bg-accent-muted) text-(--theme-fg-accent)'
                : 'text-(--theme-fg-muted) hover:bg-(--theme-bg-muted) hover:text-(--theme-fg-default) dark:border-(--theme-border-default)'
            }`}
          >
            <span className="inline-flex items-center gap-2">
              <Filter size={16} />
            </span>
            {selectedGroupIds.length > 0 && (
              <span className="absolute -right-1.5 -top-1.5 inline-flex min-h-5 min-w-5 items-center justify-center rounded-full bg-(--theme-bg-danger-emphasis) px-1 text-[10px] font-bold text-(--theme-fg-on-emphasis)">
                {selectedGroupIds.length}
              </span>
            )}
          </button>
        }
      />
    ) : null;

  const summaryItems = [
    {
      key: 'total',
      icon: Server,
      label: totalNodesLabel,
      value: totalNodes,
      iconClass: 'bg-(--theme-bg-accent-muted) text-(--theme-fg-accent)',
    },
    {
      key: 'healthy',
      icon: CircleCheck,
      label: t('healthy'),
      value: healthyNodes,
      iconClass: 'bg-(--theme-bg-success-emphasis)/10 text-(--theme-fg-success)',
    },
    {
      key: 'anomalies',
      icon: AlertTriangle,
      label: t('anomalies'),
      value: anomalies,
      iconClass: 'bg-(--theme-bg-danger-emphasis)/10 text-(--theme-bg-danger-emphasis)',
    },
    {
      key: 'cpu',
      icon: Cpu,
      label: t('avg_cpu'),
      value: `${avgCpu}%`,
      iconClass: 'bg-(--theme-bg-muted) text-(--theme-fg-default)',
    },
    {
      key: 'throughput',
      className: desktopGroupFilter
        ? 'col-span-2 @min-[45rem]/content:col-span-3 @min-[76rem]/content:col-span-1'
        : 'col-span-full @min-[76rem]/content:col-span-1',
      icon: Network,
      label: t('dashboard_network_throughput'),
      value: throughputRows,
      iconClass: 'bg-(--theme-bg-muted) text-(--theme-fg-default)',
    },
  ];

  const summarySection =
    showSummary &&
    (summaryStrip ? (
      <Card data-slot="summary" variant="summaryStrip">
        <div
          className={`grid grid-cols-2 gap-px bg-(--theme-border-divider) dark:bg-(--theme-border-default) @min-[45rem]/content:grid-cols-4 ${
            desktopGroupFilter
              ? '@min-[76rem]/content:grid-cols-[repeat(5,minmax(0,1fr))_auto]'
              : '@min-[76rem]/content:grid-cols-5'
          }`}
        >
          {summaryItems.map((item) => (
            <div
              key={item.key}
              className={`flex items-center gap-2 bg-(--dashboard-summary-bg) p-3 @min-[76rem]/content:gap-3 @min-[76rem]/content:px-4 @min-[76rem]/content:py-3.5 ${item.className ?? ''}`}
            >
              <div
                className={`rounded-xl p-2 max-[360px]:hidden @min-[76rem]/content:p-2.5 ${item.iconClass}`}
              >
                <item.icon size={18} />
              </div>
              <div className="min-w-0">
                <p className="truncate text-[11px] font-semibold uppercase text-(--theme-fg-subtle) @min-[76rem]/content:tracking-[0.14em]">
                  {item.label}
                </p>
                <p className="mt-1 text-xl font-semibold tracking-tight text-(--theme-fg-default)">
                  {item.value}
                </p>
              </div>
            </div>
          ))}

          {desktopGroupFilter && (
            <div className="hidden items-center justify-end bg-(--dashboard-summary-bg) px-4 md:flex">
              {desktopGroupFilter}
            </div>
          )}
        </div>
      </Card>
    ) : (
      <div data-slot="summary" className={summaryGridClass}>
        {summaryItems.map((item) => (
          <div
            key={item.key}
            className={`${summaryCardClass} relative flex items-center justify-between ${item.key === 'throughput' ? '@max-[76rem]/content:col-(--dashboard-throughput-column)' : ''}`}
          >
            <div className={`flex items-center ${compact ? 'gap-3' : 'gap-4'}`}>
              <div className={`${summaryIconClass} ${item.iconClass}`}>
                <item.icon size={compact ? 20 : 24} />
              </div>
              <div>
                <p className="text-xs font-medium uppercase text-(--theme-fg-muted)">
                  {item.label}
                </p>
                {item.key === 'throughput' ? (
                  <div className="mt-1">{item.value}</div>
                ) : (
                  <p className={summaryValueClass}>{item.value}</p>
                )}
              </div>
            </div>
            {item.key === 'total' && desktopGroupFilter && (
              <div className="hidden md:block">{desktopGroupFilter}</div>
            )}
          </div>
        ))}
      </div>
    ));
  const filterSection = groups.length > 0 && (
    <div data-slot="group-filter" className="flex justify-end">
      <GroupFilter
        groups={groups}
        selectedIds={selectedGroupIds}
        onChange={setSelectedGroupIds}
        align="right"
      />
    </div>
  );
  const loading = (
    <div role="status" className="py-6 text-center text-sm text-(--theme-fg-muted)">
      {t('dashboard_loading_metrics')}
    </div>
  );
  if (pageID) {
    const selected = serverViews.find((view) => view.id === pageID);
    return (
      <div data-page="dashboard" className="min-h-screen px-4 py-6">
        <main id="main-content" className="mx-auto max-w-xl space-y-4">
          <Button icon={ArrowLeft} variant="secondary" onClick={() => onPageChange(null)}>
            {t('back')}
          </Button>
          {selected ? (
            <Card className="space-y-5 p-5">
              <NodeIdentity view={selected} {...access} />
              {selected.isAlive && (
                <div className="node-details">
                  <NodeDetails view={selected} />
                </div>
              )}
              {layout.regions.includes('actions') && <NodeActions view={selected} {...access} />}
            </Card>
          ) : isLoading ? (
            loading
          ) : (
            <p>{t('no_servers')}</p>
          )}
        </main>
      </div>
    );
  }
  const nodeSection =
    filteredServers.length === 0 ? (
      isLoading ? (
        loading
      ) : (
        <div className="col-span-full py-20 text-center text-(--theme-fg-subtle)">
          <Shield size={48} className="mx-auto mb-4 opacity-50" />
          <p>{t('no_servers')}</p>
        </div>
      )
    ) : layout.view === 'grid' ? (
      <div data-slot="server-grid" className={serverGridClass}>
        {filteredServers.map((view) => (
          <ServerCard
            key={view.id + ':' + layout.details}
            view={view}
            layout={layout}
            {...access}
          />
        ))}
      </div>
    ) : (
      <React.Suspense fallback={loading}>
        <NodeRows
          key={layout.view + layout.details}
          servers={filteredServers}
          compact={compact}
          layout={layout}
          {...access}
        />
      </React.Suspense>
    );
  const sections = { summary: summarySection, nodes: nodeSection, 'group-filter': filterSection };
  return (
    <div
      data-page="dashboard"
      data-navigation={theme.navigation}
      data-width={theme.width}
      className="min-h-screen text-(--theme-fg-default) dark:text-(--theme-fg-strong) font-sans"
    >
      <Header
        searchTerm={searchTerm}
        setSearchTerm={setSearchTerm}
        layoutPreferences={layoutPreferences}
      />
      <main
        id="main-content"
        tabIndex={-1}
        className={`dashboard-content @container/content mx-auto flex w-full min-w-0 flex-col px-4 sm:px-6 lg:px-8 ${compact ? 'gap-2 py-5 lg:py-6' : 'gap-4 py-8'}`}
      >
        {separateFilter && !theme.regions.includes('group-filter') && filterSection}
        {!layoutPreferences && !separateFilter && <div className="md:hidden">{filterSection}</div>}
        {theme.regions.map((region) => (
          <React.Fragment key={region}>{sections[region]}</React.Fragment>
        ))}
      </main>
      {layoutPreferences && !separateFilter && groups.length > 0 && (
        <div className="md:hidden">
          <DraggableFloatingButton storageKey="dashboard_filter_fab_pos">
            <GroupFilter
              groups={groups}
              selectedIds={selectedGroupIds}
              onChange={setSelectedGroupIds}
              align="right"
              direction="up"
              variant="fab"
              customTrigger={
                <div className="flex size-12 items-center justify-center rounded-full bg-(--theme-bg-accent-emphasis) text-(--theme-fg-on-emphasis) shadow-lg transition-colors hover:bg-(--theme-fg-accent)">
                  <Filter size={20} />
                  {selectedGroupIds.length > 0 && (
                    <span className="absolute -right-1 -top-1 flex size-5 items-center justify-center rounded-full bg-(--theme-bg-danger-emphasis) text-[10px] font-bold text-(--theme-fg-on-emphasis)">
                      {selectedGroupIds.length}
                    </span>
                  )}
                </div>
              }
            />
          </DraggableFloatingButton>
        </div>
      )}
    </div>
  );
}
