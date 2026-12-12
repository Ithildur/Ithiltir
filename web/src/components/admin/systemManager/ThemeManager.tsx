import React from 'react';
import Search from 'lucide-react/dist/esm/icons/search';
import Upload from 'lucide-react/dist/esm/icons/upload';
import Button from '@components/ui/Button';
import Card from '@components/ui/Card';
import SearchInput from '@components/ui/SearchInput';
import { useI18n } from '@i18n';
import { useThemeStore } from '@stores/themeStore';
import type { ConfirmAction } from '@hooks/useConfirmDialog';
import { useThemePackages } from '@components/admin/systemManager/hooks/useThemePackages';
import { ThemeRow } from './ThemeRow';
import { safeTheme } from '@lib/themePackageRuntime';
import { matchesThemeSearch } from './themeManagerModel';

const ThemeOverridesDialog = React.lazy(() => import('./ThemeOverridesDialog'));

const ThemeManager: React.FC<{ confirmAction: ConfirmAction }> = ({ confirmAction }) => {
  const { t } = useI18n();
  const inputRef = React.useRef<HTMLInputElement | null>(null);
  const [search, setSearch] = React.useState('');
  const [editingCSS, setEditingCSS] = React.useState(false);
  const currentId = useThemeStore((state) => state.themeManifest.id);
  const {
    options,
    loading,
    loadFailed,
    isBusy,
    uploading,
    applyingId,
    uploadTheme,
    applyTheme,
    deleteTheme,
    refresh,
  } = useThemePackages(confirmAction);
  const keyword = search.trim().toLowerCase();
  const filtered = React.useMemo(
    () => options.filter((item) => matchesThemeSearch(item, keyword)),
    [options, keyword],
  );

  const onFileChange = (event: React.ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0];
    if (!file) return;
    event.target.value = '';
    void uploadTheme(file);
  };
  return (
    <div className="space-y-4 md:space-y-6">
      {safeTheme && (
        <p role="status" className="text-sm text-(--theme-fg-muted)">
          {t('theme_safe')}{' '}
          <a
            className="text-(--theme-fg-accent) underline"
            href="/admin?tab=system&system_tab=themes"
          >
            {t('theme_exit_safe')}
          </a>
        </p>
      )}
      {editingCSS && (
        <React.Suspense fallback={<p role="status">{t('loading')}</p>}>
          <ThemeOverridesDialog onClose={() => setEditingCSS(false)} />
        </React.Suspense>
      )}
      <input
        ref={inputRef}
        type="file"
        accept=".zip,application/zip"
        className="hidden"
        onChange={onFileChange}
      />

      <div className="flex flex-wrap items-center justify-between gap-3">
        <SearchInput
          icon={Search}
          placeholder={t('admin_theme_search_placeholder')}
          aria-label={t('admin_theme_search_placeholder')}
          value={search}
          onChange={(event) => setSearch(event.target.value)}
          wrapperClassName="min-w-52 flex-1 max-w-md"
        />

        <div className="flex flex-wrap items-center gap-2">
          <a
            className="ui-button ui-button-secondary px-3 py-1.25"
            href="/theme-studio"
            target="_blank"
            rel="noreferrer"
          >
            {t('theme_studio')}
          </a>
          <Button variant="secondary" disabled={isBusy} onClick={() => setEditingCSS(true)}>
            {t('theme_custom')}
          </Button>
          <Button
            icon={Upload}
            className="flex-1 whitespace-nowrap"
            onClick={() => inputRef.current?.click()}
            disabled={isBusy}
          >
            {uploading ? t('admin_theme_uploading') : t('admin_theme_upload')}
          </Button>
        </div>
      </div>

      <Card className="@container overflow-hidden" aria-busy={loading || isBusy}>
        <div className="overflow-x-auto">
          <table
            aria-label={t('admin_system_tab_themes')}
            className="ui-table w-full text-left text-sm @max-4xl:block"
          >
            <thead className="@max-4xl:sr-only">
              <tr>
                <th className="px-4 py-3">{t('admin_theme_col_preview')}</th>
                <th className="px-4 py-3">{t('admin_theme_col_skin')}</th>
                <th className="px-4 py-3">{t('admin_theme_col_meta')}</th>
                <th className="px-4 py-3">{t('admin_theme_col_updated')}</th>
                <th className="px-4 py-3">{t('admin_theme_col_capabilities')}</th>
                <th className="px-4 py-3 text-right">{t('common_actions')}</th>
              </tr>
            </thead>

            <tbody className="@max-4xl:block divide-y divide-(--theme-border-muted) dark:divide-(--theme-canvas-muted)">
              {filtered.map((item) => (
                <ThemeRow
                  key={item.id}
                  item={item}
                  current={safeTheme || item.id === currentId}
                  busy={isBusy}
                  applying={applyingId === item.id}
                  onApply={() => void applyTheme(item)}
                  onDelete={() => void deleteTheme(item)}
                />
              ))}
              {(filtered.length === 0 || loadFailed) && (
                <tr className="@max-4xl:block">
                  <td
                    colSpan={6}
                    className="px-4 py-12 text-center text-(--theme-fg-muted) @max-4xl:block"
                  >
                    {loading ? (
                      <span role="status">{t('admin_theme_loading')}</span>
                    ) : loadFailed ? (
                      <Button
                        variant="secondary"
                        className="mx-auto"
                        onClick={() => void refresh()}
                      >
                        {t('admin_theme_retry')}
                      </Button>
                    ) : (
                      t('admin_theme_empty')
                    )}
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      </Card>
    </div>
  );
};

export default ThemeManager;
