import { create } from 'zustand';
import type { ThemeManifest } from '@app-types/admin';
import type { ThemeMode } from '@app-types/theme';
import { apiControlTimeoutMs } from '@lib/api';
import { defaultThemeManifest, fetchActiveTheme } from '@lib/themePackageRuntime';
import { createSeqGate, runLatestLoad } from '@utils/seqGate';

interface ThemeState {
  themeMode: ThemeMode;
  themeManifest: ThemeManifest;
  // null while starting up, empty when using the built-in default.
  themeCSS: string | null;
  customCSS: string;
  setThemeMode: (mode: ThemeMode) => void;
}

export const useThemeStore = create<ThemeState>()((set) => ({
  themeMode: window.__initialThemeMode ?? 'system',
  themeManifest: defaultThemeManifest,
  themeCSS: null,
  customCSS: '',
  setThemeMode: (themeMode) => {
    document.cookie = `theme=${themeMode}; Max-Age=31536000; Path=/; SameSite=Lax`;
    set({ themeMode });
  },
}));

const themeGate = createSeqGate();

export const refreshTheme = (timeoutMs = apiControlTimeoutMs) =>
  runLatestLoad(
    themeGate,
    () => fetchActiveTheme(timeoutMs),
    (theme) => useThemeStore.setState(theme),
  );
