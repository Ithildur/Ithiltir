import React from 'react';
import { useLocation, useNavigate, useSearchParams } from 'react-router';
import { useI18n } from '@i18n';
import { useFrontMetricsPolling } from '@pages/dashboard/useFrontMetricsPolling';
import { useUptimePolling } from '@pages/dashboard/useUptimePolling';
import { useNodePreferences } from '@pages/dashboard/useNodePreferences';
import { buildServerViewModel } from '@pages/dashboard/viewModel';
import type { GroupView } from '@app-types/frontMetrics';
import FullScreenLoader from '@components/ui/FullScreenLoader';
import DashboardLayout from './dashboard/DashboardLayout';
import { useAuthStore } from '@stores/authStore';
import { ensureStatisticsAccess, useStatisticsAccessStore } from '@stores/statisticsAccessStore';
import { useThemeStore } from '@stores/themeStore';
import { fetchFrontGroups } from '@lib/frontApi';
import { useApiErrorHandler } from '@hooks/useApiErrorHandler';
import { isCanceledRequestError } from '@utils/errors';

const DashboardPage: React.FC = () => {
  const { nodes, sentAtMs, isLoading } = useFrontMetricsPolling();
  const uptime = useUptimePolling();
  const [params, setParams] = useSearchParams();
  const location = useLocation();
  const navigate = useNavigate();
  function showPage(id: string | null) {
    if (!id && location.state?.fromDashboard) {
      void navigate(-1);
      return;
    }
    const next = new URLSearchParams(params);
    if (id) next.set('node', id);
    else next.delete('node');
    setParams(next, { replace: !id, state: { fromDashboard: !!id } });
  }
  const preferences = useNodePreferences();
  const [groups, setGroups] = React.useState<GroupView[]>([]);

  const statisticsAccess = useStatisticsAccessStore((state) => state.load.access);
  const { t } = useI18n();
  const apiError = useApiErrorHandler();
  const authStatus = useAuthStore((state) => state.status);
  const isAuthenticated = useAuthStore(
    (state) => state.status === 'authenticated' && Boolean(state.accessToken),
  );
  const theme = useThemeStore((state) =>
    state.themeCSS === null ? null : state.themeManifest.layout.dashboard,
  );

  React.useEffect(() => {
    if (authStatus === 'unknown' || authStatus === 'bootstrapping') return;
    const controller = new AbortController();
    let cancelled = false;

    fetchFrontGroups({ signal: controller.signal })
      .then((nextGroups) => {
        if (!cancelled) {
          setGroups(nextGroups);
        }
      })
      .catch((error) => {
        if (isCanceledRequestError(error) || cancelled) return;
        apiError(error, t('dashboard_groups_fetch_failed'));
      });

    return () => {
      cancelled = true;
      controller.abort();
    };
  }, [apiError, authStatus, t]);

  React.useEffect(() => {
    if (authStatus === 'unknown' || authStatus === 'bootstrapping') return;
    if (isAuthenticated) return;
    const controller = new AbortController();
    void ensureStatisticsAccess({ signal: controller.signal }).catch((error) => {
      if (isCanceledRequestError(error)) return;
      apiError(error, t('dashboard_statistics_access_fetch_failed'));
    });
    return () => {
      controller.abort();
    };
  }, [apiError, authStatus, isAuthenticated, t]);

  const serverViews = React.useMemo(
    () =>
      nodes.map((node) => ({
        ...buildServerViewModel(node, sentAtMs),
        uptimeHistory: uptime?.[node.node.id],
      })),
    [nodes, sentAtMs, uptime],
  );

  const canOpenHistory =
    isAuthenticated || statisticsAccess?.history_guest_access_mode === 'by_node';
  const canOpenTraffic =
    isAuthenticated || statisticsAccess?.traffic_guest_access_mode === 'by_node';
  // Start polling while the skin loads, but only paint the resolved layout.
  if (!theme) return <FullScreenLoader />;

  return (
    <DashboardLayout
      theme={theme}
      pageID={params.get('node')}
      onPageChange={showPage}
      layoutPreferences={{ ...preferences, defaults: theme.nodes }}
      serverViews={serverViews}
      groups={groups}
      isLoading={isLoading}
      canOpenHistory={canOpenHistory}
      canOpenTraffic={canOpenTraffic}
      canOpenPVE={isAuthenticated || statisticsAccess?.pve_guest_visible === true}
    />
  );
};
export default DashboardPage;
