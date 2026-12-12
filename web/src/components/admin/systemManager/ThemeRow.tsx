import React from 'react';
import Trash2 from 'lucide-react/dist/esm/icons/trash-2';
import Button from '@components/ui/Button';
import { defaultThemeManifest } from '@lib/themePackageRuntime';
import { useI18n } from '@i18n';
import ThemePreview from '@components/admin/systemManager/ThemePreview';
import {
  chipClass,
  formatTimestamp,
  statusBadgeClass,
  themeBadgeLabels,
  type ThemeOption,
} from '@components/admin/systemManager/themeManagerModel';

export const ThemeRow: React.FC<{
  item: ThemeOption;
  current: boolean;
  busy: boolean;
  applying: boolean;
  onApply: () => void;
  onDelete: () => void;
}> = ({ item, current, busy, applying, onApply, onDelete }) => {
  const { t } = useI18n();
  const badges = themeBadgeLabels(item, t);
  const { missing, broken } = item;
  const isDefault = item.id === defaultThemeManifest.id;
  const active = item.active && current && !applying;
  const unavailable = missing || broken;
  const version = unavailable ? '—' : item.version || '—';
  const author = unavailable ? '—' : item.author || '—';
  const unavailableLabel = broken ? t('admin_theme_broken_badge') : t('admin_theme_missing_badge');
  const unavailableDesc = broken ? t('admin_theme_broken_desc') : t('admin_theme_missing_desc');
  const description = isDefault
    ? t('admin_theme_default_desc')
    : item.description || t('admin_theme_no_description');
  const updated = isDefault
    ? '—'
    : t('admin_theme_meta_updated', { updated: formatTimestamp(item.updated_at) });
  const action = () => {
    if (unavailable) return unavailableLabel;
    if (applying) return t('admin_theme_applying');
    if (active) return t('admin_theme_applied');
    return item.active ? t('admin_theme_reload') : t('admin_theme_apply');
  };

  return (
    <tr
      className={`transition-colors motion-reduce:transition-none @max-4xl:grid @max-4xl:grid-cols-[auto_1fr] @max-4xl:gap-x-3 @max-4xl:gap-y-2 @max-4xl:p-4 @max-4xl:[&>td]:p-0 ${
        unavailable
          ? 'bg-(--theme-bg-warning-muted)/60 hover:bg-(--theme-bg-warning-muted)/80 dark:bg-(--theme-bg-warning-muted) dark:hover:bg-(--theme-bg-warning-muted)'
          : active
            ? 'bg-(--theme-bg-accent-muted)/30 hover:bg-(--theme-bg-accent-muted)/45'
            : 'hover:bg-(--theme-surface-row-hover) dark:hover:bg-(--theme-canvas-subtle)'
      }`}
    >
      <td className="px-4 py-3">
        <ThemePreview item={item} />
      </td>

      <td className="min-w-0 px-4 py-3 wrap-anywhere">
        <div>
          <div className="flex flex-wrap items-center gap-2">
            <span className="font-semibold text-(--theme-fg-default) dark:text-(--theme-fg-strong)">
              {item.name}
            </span>
            {active && (
              <span className={statusBadgeClass('accent')}>{t('admin_theme_active_badge')}</span>
            )}
            {item.built_in && (
              <span className={statusBadgeClass('neutral')}>{t('admin_theme_builtin_badge')}</span>
            )}
            {missing && (
              <span className={statusBadgeClass('warning')}>{t('admin_theme_missing_badge')}</span>
            )}
            {broken && (
              <span className={statusBadgeClass('warning')}>{t('admin_theme_broken_badge')}</span>
            )}
          </div>
          <div className="mt-1 text-[11px] font-mono text-(--theme-fg-muted)">{item.id}</div>
          <div className="mt-1 text-xs/5 text-(--theme-fg-muted) dark:text-(--theme-fg-neutral)">
            {unavailable ? unavailableDesc : description}
          </div>
        </div>
      </td>

      <td className="px-4 py-3 text-xs text-(--theme-fg-muted) wrap-anywhere @max-4xl:col-span-2 @max-4xl:flex @max-4xl:flex-wrap @max-4xl:gap-x-3">
        <div>
          {t('admin_theme_meta_version')}:{' '}
          <span className="text-(--theme-fg-default) dark:text-(--theme-fg-strong)">{version}</span>
        </div>
        <div className="@4xl:mt-1">
          {t('admin_theme_meta_author')}:{' '}
          <span className="text-(--theme-fg-default) dark:text-(--theme-fg-strong)">{author}</span>
        </div>
      </td>

      <td
        className={`px-4 py-3 text-xs text-(--theme-fg-muted) @max-4xl:col-span-2 ${isDefault ? '@max-4xl:hidden' : ''}`}
      >
        {missing ? t('admin_theme_meta_deleted') : broken ? t('admin_theme_meta_broken') : updated}
      </td>

      <td className="px-4 py-3 @max-4xl:col-span-2 @max-4xl:empty:hidden">
        {badges.length > 0 && (
          <div className="flex flex-wrap gap-2">
            {badges.map((badge) => (
              <span key={badge} className={chipClass}>
                {badge}
              </span>
            ))}
          </div>
        )}
      </td>

      <td className="px-4 py-3 text-right @max-4xl:col-span-2">
        <div className="flex items-center justify-end gap-2 @max-4xl:mt-1">
          <Button
            variant={active ? 'secondary' : 'primary'}
            className="h-9 min-w-24 rounded-lg @max-4xl:flex-1"
            onClick={onApply}
            disabled={active || busy || unavailable}
            aria-busy={applying}
          >
            {action()}
          </Button>
          {item.deletable && (
            <Button
              variant="danger"
              className="h-9 rounded-lg px-3"
              onClick={onDelete}
              disabled={busy}
              aria-label={t('common_delete')}
              title={t('common_delete')}
            >
              <Trash2 size={18} />
            </Button>
          )}
        </div>
      </td>
    </tr>
  );
};
