/* global document, window */

(function () {
  function readMode() {
    const match = document.cookie.match(/(?:^|;\s*)theme=([^;]+)/);
    if (!match) return 'system';
    try {
      const mode = decodeURIComponent(match[1]);
      return mode === 'light' || mode === 'dark' ? mode : 'system';
    } catch {
      return 'system';
    }
  }

  // Match the first paint to the user's mode before the application CSS arrives.
  const mode = readMode();
  window.__initialThemeMode = mode;
  const dark =
    mode === 'dark' ||
    (mode === 'system' && window.matchMedia('(prefers-color-scheme: dark)').matches);
  if (dark) {
    document.documentElement.classList.add('dark');
    document.documentElement.style.colorScheme = 'dark';
    document.querySelector('meta[name="theme-color"]').content = '#0d1117';
  }
})();
