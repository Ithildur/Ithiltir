import React from 'react';
import { translate } from '@i18n';
import { useI18nStore } from '@stores/i18nStore';
import { pushTopBanner } from '@runtime/topBannerRuntime';
import { refreshTheme, useThemeStore } from '@stores/themeStore';
import { isStaleLoadError } from '@utils/seqGate';

// Limit how long a slow theme can hold up the first dashboard render.
export const initializeTheme = async () => {
  try {
    await refreshTheme(3000);
  } catch (error) {
    if (isStaleLoadError(error)) return;
    useThemeStore.setState({ themeCSS: '' });
    pushTopBanner(translate(useI18nStore.getState().lang, 'theme_runtime_load_failed'), {
      tone: 'warning',
      durationMs: 4000,
    });
  }
};

export const ThemeRuntime: React.FC = () => {
  const mode = useThemeStore((state) => state.themeMode);
  const css = useThemeStore((state) => state.themeCSS);

  const customCSS = useThemeStore((state) => state.customCSS);

  React.useLayoutEffect(() => {
    const root = document.documentElement;
    const media = window.matchMedia('(prefers-color-scheme: dark)');
    const update = () => {
      const dark = mode === 'dark' || (mode === 'system' && media.matches);
      root.classList.toggle('dark', dark);
      root.style.colorScheme = dark ? 'dark' : 'light';
      const color = getComputedStyle(root).getPropertyValue('--theme-page-bg');
      document.querySelector('meta[name="theme-color"]')?.setAttribute('content', color.trim());
    };
    update();
    if (mode !== 'system') return;
    media.addEventListener('change', update);
    return () => media.removeEventListener('change', update);
  }, [mode, css, customCSS]);

  return (
    <>
      <style id="active-theme-css">{css}</style>
      {customCSS && <style id="admin-theme-css">{customCSS}</style>}
    </>
  );
};
