import type { ThemePackage } from '@app-types/admin';
import type { I18nValue } from '@i18n';

export type ThemeOption = Omit<ThemePackage, 'deprecated' | 'created_at'>;

export const formatTimestamp = (value: string | null): string => {
  if (!value) return '—';
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return new Intl.DateTimeFormat(undefined, {
    dateStyle: 'medium',
    timeStyle: 'short',
  }).format(date);
};

export const matchesThemeSearch = (item: ThemeOption, keyword: string): boolean => {
  if (!keyword) return true;
  const { admin, dashboard } = item.layout;
  return [
    item.id,
    item.name,
    item.author,
    item.description,
    item.version,
    admin.navigation,
    admin.frame,
    dashboard.summary,
    dashboard.density,
    dashboard.nodes.view,
    dashboard.nodes.details,
  ]
    .filter(Boolean)
    .join(' ')
    .toLowerCase()
    .includes(keyword);
};

export const chipClass =
  'rounded-full border border-(--theme-border-subtle)/80 bg-(--theme-bg-muted) px-2.5 py-1 text-[10px] font-semibold uppercase tracking-[0.14em] text-(--theme-fg-muted) dark:border-(--theme-border-default) dark:bg-(--theme-bg-default)/5';

export const statusBadgeClass = (tone: 'neutral' | 'accent' | 'warning') => {
  if (tone === 'accent') {
    return 'rounded-full border border-(--theme-border-success-muted) bg-(--theme-bg-success-muted) px-2.5 py-1 text-[10px] font-semibold uppercase tracking-[0.14em] text-(--theme-fg-success-on-muted) dark:border-(--theme-border-success-muted)';
  }
  if (tone === 'warning') {
    return 'rounded-full border border-(--theme-border-warning-muted) bg-(--theme-bg-warning-muted) px-2.5 py-1 text-[10px] font-semibold uppercase tracking-[0.14em] text-(--theme-fg-warning-strong) dark:border-(--theme-border-warning-muted)';
  }
  return chipClass;
};

export const themeBadgeLabels = (item: ThemeOption, t: I18nValue['t']): string[] => {
  if (item.missing || item.broken) return [];
  const { admin, dashboard } = item.layout;
  return [
    admin.navigation === 'topbar'
      ? t('admin_theme_skin_shell_topbar')
      : t('admin_theme_skin_shell_sidebar'),
    admin.frame === 'flat' ? t('admin_theme_skin_frame_flat') : t('admin_theme_skin_frame_layered'),
    dashboard.summary === 'hidden' || !dashboard.regions.includes('summary')
      ? t('admin_theme_skin_summary_hidden')
      : dashboard.summary === 'strip'
        ? t('admin_theme_skin_summary_strip')
        : t('admin_theme_skin_summary_cards'),
    t(`node_view_${dashboard.nodes.view}`),
    t(`node_detail_${dashboard.nodes.details}`),
    dashboard.density === 'compact'
      ? t('admin_theme_skin_density_compact')
      : t('admin_theme_skin_density_comfortable'),
  ];
};
