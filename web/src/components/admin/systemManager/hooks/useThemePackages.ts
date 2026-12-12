import React from 'react';
import type { ThemePackage } from '@app-types/admin';
import { useI18n } from '@i18n';
import { pushTopBanner } from '@runtime/topBannerRuntime';
import { useApiErrorHandler } from '@hooks/useApiErrorHandler';
import type { ConfirmAction } from '@hooks/useConfirmDialog';
import * as adminApi from '@lib/adminApi';
import { defaultThemeManifest, safeTheme } from '@lib/themePackageRuntime';
import { refreshTheme } from '@stores/themeStore';
import { isCanceledRequestError } from '@utils/errors';
import { createSeqGate, runLatestLoad } from '@utils/seqGate';
import type { ThemeOption } from '../themeManagerModel';

type ThemeMutation = { kind: 'apply'; id: string } | { kind: 'upload' | 'delete' };

const sortPackages = (items: ThemePackage[]): ThemePackage[] =>
  items.sort((a, b) => {
    const aUnavailable = a.missing || a.broken;
    const bUnavailable = b.missing || b.broken;

    if (a.active !== b.active) return a.active ? -1 : 1;
    if (aUnavailable !== bUnavailable) return aUnavailable ? 1 : -1;
    if (a.built_in !== b.built_in) return a.built_in ? -1 : 1;
    return a.name.localeCompare(b.name);
  });

const fetchThemePackages = async (params: { signal?: AbortSignal } = {}): Promise<ThemePackage[]> =>
  sortPackages(
    (await adminApi.fetchThemePackages(params)).filter(
      (item) => item.id !== defaultThemeManifest.id,
    ),
  );

export const useThemePackages = (confirmAction: ConfirmAction) => {
  const { t } = useI18n();
  const apiError = useApiErrorHandler();
  const [packages, setPackages] = React.useState<ThemePackage[] | null>(null);
  const [loading, setLoading] = React.useState(true);
  const [busy, setBusy] = React.useState<ThemeMutation | null>(null);
  const mutating = React.useRef(false);
  const loadGate = React.useMemo(() => createSeqGate(), []);

  async function mutate(next: ThemeMutation, action: () => Promise<void>) {
    if (mutating.current) return;
    mutating.current = true;
    setBusy(next);
    try {
      await action();
    } finally {
      mutating.current = false;
      setBusy(null);
    }
  }
  const fetchPackages = React.useCallback(
    async (params: { signal?: AbortSignal } = {}) => {
      try {
        await runLatestLoad(loadGate, () => fetchThemePackages(params), setPackages, setLoading);
      } catch (error) {
        if (!isCanceledRequestError(error)) apiError(error, { key: 'admin_theme_fetch_failed' });
      }
    },
    [apiError, loadGate],
  );

  async function finishMutation(successMessage: string, activeId?: string) {
    if (activeId && !safeTheme) {
      const [theme] = await Promise.allSettled([refreshTheme(), fetchPackages()]);
      if (theme.status === 'rejected' || theme.value.themeManifest.id !== activeId) {
        pushTopBanner(t('admin_theme_refresh_failed'), { tone: 'warning' });
        return;
      }
    } else {
      await fetchPackages();
    }
    pushTopBanner(successMessage, { tone: 'info' });
  }
  React.useEffect(() => {
    const controller = new AbortController();
    void fetchPackages({ signal: controller.signal });
    return () => controller.abort();
  }, [fetchPackages]);

  const uploadTheme = (file: File) =>
    mutate({ kind: 'upload' }, async () => {
      let uploaded: ThemePackage;
      try {
        uploaded = await adminApi.uploadThemePackage(file);
      } catch (error) {
        apiError(error, t('admin_theme_upload_failed'));
        return;
      }
      await finishMutation(
        t('admin_theme_upload_success', { name: uploaded.name }),
        uploaded.active ? uploaded.id : undefined,
      );
    });

  const applyTheme = (target: ThemeOption) =>
    mutate({ kind: 'apply', id: target.id }, async () => {
      try {
        if (!target.active) await adminApi.applyThemePackage(target.id);
      } catch (error) {
        apiError(error, t('admin_theme_apply_failed'));
        return;
      }
      await finishMutation(t('admin_theme_apply_success', { name: target.name }), target.id);
    });

  function deleteTheme(pkg: ThemeOption) {
    if (mutating.current) return;
    return confirmAction(
      {
        title: t('common_confirm'),
        message: t('admin_theme_delete_confirm', { name: pkg.name }),
        confirmLabel: t('common_delete'),
        cancelLabel: t('common_cancel'),
        tone: 'danger',
      },
      () =>
        mutate({ kind: 'delete' }, async () => {
          try {
            await adminApi.deleteThemePackage(pkg.id);
          } catch (error) {
            apiError(error, t('admin_theme_delete_failed'));
            return;
          }
          await finishMutation(t('admin_theme_delete_success', { name: pkg.name }));
        }),
    );
  }
  const options = React.useMemo<ThemeOption[]>(() => {
    if (!packages && loading) return [];
    return [
      {
        ...defaultThemeManifest,
        active:
          packages !== null && !packages.some((item) => item.active || item.missing || item.broken),
        built_in: true,
        missing: false,
        broken: false,
        deletable: false,
        has_preview: false,
        updated_at: null,
      },
      ...(packages ?? []),
    ];
  }, [packages, loading]);

  return {
    options,
    loading,
    loadFailed: !loading && packages === null,
    isBusy: busy !== null,
    uploading: busy?.kind === 'upload',
    applyingId: busy?.kind === 'apply' ? busy.id : null,
    uploadTheme,
    applyTheme,
    deleteTheme,
    refresh: fetchPackages,
  };
};
