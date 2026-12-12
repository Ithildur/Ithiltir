import React from 'react';
import { createPortal } from 'react-dom';
import { useI18n } from '@i18n';
import type { ThemeDashboardSpec } from '@app-types/admin';
import Badge from '@components/ui/Badge';
import Button from '@components/ui/Button';
import Card from '@components/ui/Card';
import Input from '@components/ui/Input';

// Only static markup enters srcDoc. Draft CSS is inserted as a text node in the isolated document.
const previewDocument = `<!doctype html><html><head>
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'; img-src blob: data:">
</head><body></body></html>`;

const appStyles = () =>
  Array.from(document.styleSheets)
    .filter(
      ({ ownerNode }) =>
        !(
          ownerNode instanceof Element &&
          ['active-theme-css', 'admin-theme-css'].includes(ownerNode.id)
        ),
    )
    .flatMap((sheet) => Array.from(sheet.cssRules, (rule) => rule.cssText))
    .join('\n');

const sampleLine =
  '0,46 15,39 30,40 45,30 60,36 75,21 90,25 105,39 120,32 135,35 150,23 165,27 180,13 195,18 210,25 225,23 240,37 255,34 270,42 285,39 300,31';

const PreviewChart = () => {
  const { t } = useI18n();
  const states = ['theme_preview_online', 'loading', 'no_data', 'theme_preview_offline'] as const;
  const [state, setState] = React.useState<(typeof states)[number]>(states[0]);

  return (
    <div className="dashboard-summary space-y-2 p-3" data-slot="summary">
      <div className="flex items-center justify-between gap-2">
        <h3 className="font-semibold">{t('admin_alerts_metric_cpu_usage_ratio')}</h3>
        <select
          aria-label={t('theme_preview_nodes')}
          className="ui-input px-2 py-1"
          value={state}
          onChange={(event) => setState(event.target.value as typeof state)}
        >
          {states.map((key) => (
            <option key={key} value={key}>
              {t(key)}
            </option>
          ))}
        </select>
      </div>
      {state === 'theme_preview_online' ? (
        <svg
          className="h-16 w-full"
          viewBox="0 0 300 60"
          preserveAspectRatio="none"
          aria-hidden="true"
        >
          <path d="M0 10 H300 M0 30 H300 M0 50 H300" stroke="var(--theme-chart-grid)" />
          <polygon points={`0,60 ${sampleLine} 300,60`} fill="var(--theme-chart-fill)" />
          <polyline
            points={sampleLine}
            stroke="var(--theme-fg-accent)"
            strokeWidth="2"
            vectorEffect="non-scaling-stroke"
            fill="none"
          />
        </svg>
      ) : (
        <div
          role="status"
          className={`grid h-16 place-items-center ${state === 'theme_preview_offline' ? 'text-(--theme-fg-danger)' : 'text-(--theme-fg-muted)'}`}
        >
          {t(state)}
        </div>
      )}
    </div>
  );
};

const DashboardPreview = React.lazy(() => import('@pages/dashboard/DashboardPreview'));

const ThemeCanvas: React.FC<{ css: string; dashboard?: ThemeDashboardSpec | null }> = ({
  css,
  dashboard,
}) => {
  const [showDashboard, setShowDashboard] = React.useState(false);
  const [wide, setWide] = React.useState(false);
  const { t, lang } = useI18n();
  const [frame, setFrame] = React.useState<Document | null>(null);
  const [dark, setDark] = React.useState(() => document.documentElement.classList.contains('dark'));
  const [base] = React.useState(appStyles);
  const draft = React.useDeferredValue(css);
  React.useLayoutEffect(() => {
    if (!frame) return;
    frame.documentElement.lang = lang;
    frame.documentElement.classList.toggle('dark', dark);
    frame.documentElement.style.colorScheme = dark ? 'dark' : 'light';
  }, [dark, frame, lang]);

  return (
    <section className={`flex min-w-0 flex-col gap-3 ${wide ? 'col-span-full' : ''}`}>
      <div className="flex flex-wrap items-center justify-between gap-2">
        {dashboard === undefined ? (
          <h2 className="text-sm font-semibold">{t('theme_preview')}</h2>
        ) : (
          <div className="flex gap-1">
            <Button
              variant={showDashboard ? 'ghost' : 'secondary'}
              aria-pressed={!showDashboard}
              onClick={() => {
                setShowDashboard(false);
                setWide(false);
              }}
            >
              {t('theme_components')}
            </Button>
            <Button
              variant={showDashboard ? 'secondary' : 'ghost'}
              aria-pressed={showDashboard}
              onClick={() => setShowDashboard(true)}
            >
              {t('theme_dashboard')}
            </Button>
            {showDashboard && (
              <Button
                className="hidden lg:inline-flex"
                variant={wide ? 'secondary' : 'ghost'}
                aria-pressed={wide}
                onClick={() => setWide(!wide)}
              >
                {t('theme_full_width')}
              </Button>
            )}
          </div>
        )}
        <div className="flex gap-1">
          {(['light', 'dark'] as const).map((mode) => (
            <Button
              key={mode}
              variant={dark === (mode === 'dark') ? 'secondary' : 'ghost'}
              aria-pressed={dark === (mode === 'dark')}
              onClick={() => setDark(mode === 'dark')}
            >
              {t(mode === 'dark' ? 'theme_dark' : 'theme_light')}
            </Button>
          ))}
        </div>
      </div>
      <iframe
        title={t('theme_preview')}
        className={`w-full flex-1 rounded-lg border border-(--theme-border-default) ${wide ? 'min-h-176' : 'min-h-132'}`}
        sandbox="allow-same-origin"
        srcDoc={previewDocument}
        onLoad={(event) => setFrame(event.currentTarget.contentDocument)}
      />
      {frame?.body &&
        createPortal(
          <>
            <style>{base}</style>
            <style>{draft}</style>
            {showDashboard ? (
              dashboard ? (
                <React.Suspense fallback={null}>
                  <DashboardPreview theme={dashboard} />
                </React.Suspense>
              ) : (
                <p role="alert" className="p-4">
                  {t('theme_preview_bad_manifest')}
                </p>
              )
            ) : (
              <div data-page="dashboard" className="min-h-screen space-y-4 p-4 text-sm">
                <Card variant="panel" className="space-y-4 p-4">
                  <h3 className="font-semibold">{t('theme_preview_nodes')}</h3>
                  <Input
                    aria-label={t('theme_preview_server')}
                    placeholder={t('theme_preview_server')}
                    defaultValue="edge-01"
                  />
                  <div className="flex flex-wrap gap-2">
                    <Button>{t('common_save')}</Button>
                    <Button variant="secondary">{t('common_cancel')}</Button>
                    <Button variant="danger">{t('common_delete')}</Button>
                    <Button disabled>{t('theme_preview_loading')}</Button>
                  </div>
                </Card>
                <PreviewChart />
                <Card className="overflow-hidden">
                  <table className="ui-table w-full text-left">
                    <thead>
                      <tr>
                        <th className="p-3">{t('theme_preview_server')}</th>
                        <th className="p-3">{t('theme_preview_nodes')}</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-(--theme-border-subtle)">
                      <tr>
                        <td className="p-3 font-mono">edge-01</td>
                        <td className="p-3">
                          <Badge color="emerald">{t('theme_preview_online')}</Badge>
                        </td>
                      </tr>
                      <tr>
                        <td className="p-3 font-mono">edge-02</td>
                        <td className="p-3">
                          <Badge color="rose">{t('theme_preview_offline')}</Badge>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                </Card>
              </div>
            )}
          </>,
          frame.body,
        )}
    </section>
  );
};
export default ThemeCanvas;

export const editorClass =
  'ui-focus-ring min-h-56 w-full flex-1 resize-y rounded-lg border border-(--theme-border-default) bg-(--theme-bg-default) p-4 font-mono text-sm/6 text-(--theme-fg-default)';
