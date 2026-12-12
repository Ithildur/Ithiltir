/// <reference types="vite/client" />

import type { ThemeMode } from '@app-types/theme';

declare global {
  const __DASH_BUILD_VERSION__: string;

  interface Window {
    __initialThemeMode?: ThemeMode;
  }
}
