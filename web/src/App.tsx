import React from 'react';
import { BrowserRouter, Navigate, Route, Routes, useLocation } from 'react-router';
import DashboardPage from '@pages/DashboardPage';
import LoginPage from '@pages/LoginPage';
import FullScreenLoader from '@components/ui/FullScreenLoader';
import { useI18n, type TranslationKey } from '@i18n';
import { useAuthStore } from '@stores/authStore';
import { useThemeStore } from '@stores/themeStore';
import { refreshStatisticsAccess, useStatisticsAccessStore } from '@stores/statisticsAccessStore';
import { DashVersionRuntime } from '@runtime/DashVersionRuntime';
import { TrafficRebuildRuntime } from '@runtime/TrafficRebuildRuntime';
import { isCanceledRequestError } from '@utils/errors';

const ThemeStudioPage = React.lazy(() => import('@pages/ThemeStudioPage'));
const AdminConsolePage = React.lazy(() => import('@pages/AdminConsolePage'));
const StatisticsPage = React.lazy(() => import('@pages/statistics/Page'));
const TrafficPage = React.lazy(() => import('@pages/traffic/Page'));
const PVEPage = React.lazy(() => import('@pages/pve/Page'));

type LoginRedirectState = {
  from?: string;
  denied?: {
    code: 403;
    reason: 'statistics' | 'pve';
  };
};

const PageBoundary: React.FC<React.PropsWithChildren> = ({ children }) => {
  const ready = useThemeStore((state) => state.themeCSS !== null);
  if (!ready) return <FullScreenLoader />;
  return <React.Suspense fallback={<FullScreenLoader />}>{children}</React.Suspense>;
};

const SkipToMain: React.FC = () => {
  const { t } = useI18n();

  return (
    <a
      href="#main-content"
      className="ui-focus-ring fixed left-4 top-4 z-100 -translate-y-[calc(100%+2rem)] rounded-lg border border-(--theme-border-default) bg-(--theme-bg-default) px-4 py-2 text-sm font-semibold text-(--theme-fg-default) shadow-lg focus:translate-y-0"
    >
      {t('common_skip_to_main')}
    </a>
  );
};

const RequireAuth: React.FC<{
  children: React.ReactElement;
  redirectState?: Omit<LoginRedirectState, 'from'>;
}> = ({ children, redirectState }) => {
  const status = useAuthStore((state) => state.status);
  const isAuthenticated = useAuthStore(
    (state) => state.status === 'authenticated' && Boolean(state.accessToken),
  );
  const location = useLocation();

  if (status === 'unknown' || status === 'bootstrapping') {
    return <FullScreenLoader />;
  }
  if (!isAuthenticated) {
    const nextState = redirectState
      ? {
          ...redirectState,
          from: `${location.pathname}${location.search}${location.hash}`,
        }
      : undefined;
    return <Navigate to="/login" replace state={nextState} />;
  }
  return children;
};

const RequireStatisticsAccess: React.FC<{
  kind: 'history' | 'traffic' | 'pve';
  children: React.ReactElement;
}> = ({ kind, children }) => {
  const { t } = useI18n();
  const status = useAuthStore((state) => state.status);
  const isAuthenticated = useAuthStore(
    (state) => state.status === 'authenticated' && Boolean(state.accessToken),
  );
  const location = useLocation();
  const access = useStatisticsAccessStore((state) => state.load.access);
  const accessStatus = useStatisticsAccessStore((state) => state.load.status);
  const accessError = useStatisticsAccessStore((state) => state.load.error);

  React.useEffect(() => {
    if (isAuthenticated) return;
    if (status === 'unknown' || status === 'bootstrapping') return;
    const controller = new AbortController();
    void refreshStatisticsAccess({ signal: controller.signal }).catch((error) => {
      if (isCanceledRequestError(error)) return;
    });
    return () => {
      controller.abort();
    };
  }, [isAuthenticated, status]);

  if (status === 'unknown' || status === 'bootstrapping') {
    return <FullScreenLoader />;
  }
  if (isAuthenticated) return children;
  if (accessError !== null) {
    const messageKey: TranslationKey =
      kind === 'pve' ? 'pve_error' : kind === 'history' ? 'stats_error' : 'traffic_error';
    return (
      <div className="min-h-screen bg-(--theme-page-bg) text-(--theme-fg-default) dark:bg-(--theme-bg-default)">
        <main
          id="main-content"
          tabIndex={-1}
          className="mx-auto max-w-410 px-4 py-12 sm:px-6 lg:px-8"
        >
          <div className="rounded-lg border border-(--theme-border-subtle) bg-(--theme-bg-default) p-6 text-sm text-(--theme-fg-danger) dark:border-(--theme-border-default)">
            {t(messageKey)}
          </div>
        </main>
      </div>
    );
  }
  if (accessStatus !== 'ready' || !access) return <FullScreenLoader />;

  const allowed =
    kind === 'pve'
      ? access.pve_guest_visible === true
      : kind === 'history'
        ? access.history_guest_access_mode === 'by_node'
        : access.traffic_guest_access_mode === 'by_node';
  if (!allowed) {
    return (
      <Navigate
        to="/login"
        replace
        state={{
          denied: { code: 403, reason: kind === 'pve' ? 'pve' : 'statistics' },
          from: `${location.pathname}${location.search}${location.hash}`,
        }}
      />
    );
  }
  return children;
};

const App: React.FC = () => (
  <BrowserRouter>
    <SkipToMain />
    <DashVersionRuntime />
    <TrafficRebuildRuntime />
    <Routes>
      <Route
        path="/login"
        element={
          <PageBoundary>
            <LoginPage />
          </PageBoundary>
        }
      />
      <Route path="/" element={<DashboardPage />} />
      <Route
        path="/theme-studio"
        element={
          <PageBoundary>
            <ThemeStudioPage />
          </PageBoundary>
        }
      />
      <Route
        path="/pve/:serverId"
        element={
          <RequireStatisticsAccess kind="pve">
            <PageBoundary>
              <PVEPage />
            </PageBoundary>
          </RequireStatisticsAccess>
        }
      />
      <Route
        path="/statistics/:serverId"
        element={
          <RequireStatisticsAccess kind="history">
            <PageBoundary>
              <StatisticsPage />
            </PageBoundary>
          </RequireStatisticsAccess>
        }
      />
      <Route
        path="/traffic/:serverId"
        element={
          <RequireStatisticsAccess kind="traffic">
            <PageBoundary>
              <TrafficPage />
            </PageBoundary>
          </RequireStatisticsAccess>
        }
      />
      <Route
        path="/admin"
        element={
          <RequireAuth>
            <PageBoundary>
              <AdminConsolePage />
            </PageBoundary>
          </RequireAuth>
        }
      />
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  </BrowserRouter>
);

export default App;
