import React from 'react';
import ThemeCanvas, { editorClass } from '@components/ThemeCanvas';
import Button from '@components/ui/Button';
import Checkbox from '@components/ui/Checkbox';
import { Modal, ModalBody, ModalFooter, ModalHeader } from '@components/ui/Modal';
import { useI18n } from '@i18n';
import { useApiErrorHandler } from '@hooks/useApiErrorHandler';
import { fetchThemeOverrides, saveThemeOverrides, type ThemeOverrides } from '@lib/adminApi';
import { safeTheme } from '@lib/themePackageRuntime';
import { refreshTheme, useThemeStore } from '@stores/themeStore';
import { pushTopBanner } from '@runtime/topBannerRuntime';

const recoveryURL = '/admin?tab=system&system_tab=themes&safe-theme=1';

const ThemeOverridesDialog: React.FC<{ onClose: () => void }> = ({ onClose }) => {
  const { t } = useI18n();
  const apiError = useApiErrorHandler();
  const activeCSS = useThemeStore((state) => state.themeCSS);
  const [draft, setDraft] = React.useState<ThemeOverrides | null>(null);
  const [failed, setFailed] = React.useState(false);
  const [saving, setSaving] = React.useState(false);

  React.useEffect(() => {
    const controller = new AbortController();
    void fetchThemeOverrides(controller.signal)
      .then(setDraft)
      .catch(() => {
        if (!controller.signal.aborted) setFailed(true);
      });
    return () => controller.abort();
  }, []);

  const save = async () => {
    if (!draft || saving) return;
    setSaving(true);
    try {
      await saveThemeOverrides(draft);
    } catch (error) {
      apiError(error, t('theme_css_error'));
      setSaving(false);
      return;
    }
    onClose();
    try {
      if (!safeTheme) await refreshTheme();
      pushTopBanner(t('theme_saved'), { tone: 'info' });
    } catch {
      pushTopBanner(t('admin_theme_refresh_failed'), { tone: 'warning' });
    }
  };

  return (
    <Modal
      isOpen
      onClose={() => {
        if (!saving) onClose();
      }}
      ariaLabelledby="theme-css-title"
      maxWidth="max-w-6xl"
    >
      <ModalHeader
        id="theme-css-title"
        title={t('theme_custom')}
        onClose={saving ? undefined : onClose}
      />
      <ModalBody>
        {draft ? (
          <div className="grid gap-4 lg:grid-cols-2">
            <div className="flex min-w-0 flex-col gap-3">
              <Checkbox
                checked={draft.enabled}
                disabled={saving}
                onChange={(event) => setDraft({ ...draft, enabled: event.target.checked })}
              >
                {t('theme_css_enable')}
              </Checkbox>
              <textarea
                className={editorClass}
                disabled={saving}
                aria-label={t('theme_custom')}
                spellCheck={false}
                value={draft.css}
                placeholder=".ui-card { border-radius: 0; }"
                onChange={(event) => setDraft({ ...draft, css: event.target.value })}
              />
              <p className="text-sm/6 text-(--theme-fg-muted)">
                {t('theme_css_warning')}{' '}
                <a
                  className="ui-focus-ring text-(--theme-fg-accent) underline"
                  href={recoveryURL}
                  target="_blank"
                  rel="noreferrer"
                >
                  {t('theme_recovery')}
                </a>
              </p>
            </div>
            <ThemeCanvas css={(activeCSS ?? '') + '\n' + draft.css} />
          </div>
        ) : (
          <p role="status">{failed ? t('theme_css_read_failed') : t('loading')}</p>
        )}
      </ModalBody>
      <ModalFooter>
        <Button variant="secondary" disabled={saving} onClick={onClose}>
          {t('common_cancel')}
        </Button>
        <Button disabled={!draft || saving || (draft.enabled && !draft.css.trim())} onClick={save}>
          {saving ? t('loading') : t('common_save_changes')}
        </Button>
      </ModalFooter>
    </Modal>
  );
};
export default ThemeOverridesDialog;
