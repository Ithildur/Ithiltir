import { nodeDetails, nodeViews, type ThemeManifest } from '@app-types/admin';

const themeIdPattern = /^[a-z0-9][a-z0-9_-]{0,63}$/;

const isObject = (value: unknown): value is Record<string, unknown> =>
  typeof value === 'object' && value !== null && !Array.isArray(value);

const invalidThemeManifest = (path: string, reason: string): Error =>
  new Error(`invalid theme manifest: ${path} ${reason}`);

type Fields = Record<string, unknown>;

function readText(source: Fields, key: string, optional = false) {
  const value = source[key];
  if (optional && value == null) return '';
  if (typeof value !== 'string') throw invalidThemeManifest(key, 'must be a string');
  const text = value.trim();
  if (!optional && !text) throw invalidThemeManifest(key, 'must not be empty');
  return text;
}

function choice<const T extends string>(
  source: Fields,
  key: string,
  choices: readonly T[],
  fallback: T,
): T {
  if (source[key] === undefined) return fallback;
  const text = readText(source, key);
  if (!choices.includes(text as T))
    throw invalidThemeManifest(key, `must be one of ${choices.join(', ')}`);
  return text as T;
}

const readRegions = <T extends string>(
  source: Fields,
  defaults: T[],
  required: T,
  choices: readonly T[] = defaults,
): T[] => {
  const regions = source.regions;
  if (regions == null) return defaults;
  if (
    !Array.isArray(regions) ||
    !regions.includes(required) ||
    !regions.every((region) => choices.includes(region)) ||
    new Set(regions).size !== regions.length
  )
    throw invalidThemeManifest('regions', 'invalid or duplicate region');
  return regions;
};

const readSection = (section: unknown, key: string, keys: string[]) => {
  if (!isObject(section)) throw invalidThemeManifest(key, 'must be an object');
  for (const field of Object.keys(section))
    if (!keys.includes(field)) throw invalidThemeManifest(key, 'unknown field ' + field);
  return section;
};

export const parseThemeManifest = (raw: unknown): ThemeManifest => {
  const input = readSection(raw, 'root', [
    'format_version',
    'id',
    'name',
    'version',
    'author',
    'description',
    'layout',
  ]);

  if (input.format_version !== 2) throw invalidThemeManifest('format_version', 'must be 2');
  const id = readText(input, 'id');
  if (!themeIdPattern.test(id)) {
    throw invalidThemeManifest('id', 'must match [a-z0-9][a-z0-9_-]{0,63}');
  }

  const layout = readSection(input.layout, 'layout', ['admin', 'dashboard']);
  const admin = readSection(layout.admin ?? {}, 'admin', ['navigation', 'frame']);
  const dashboard = readSection(layout.dashboard ?? {}, 'dashboard', [
    'summary',
    'density',
    'navigation',
    'width',
    'regions',
    'nodes',
  ]);
  const nodes = readSection(dashboard.nodes ?? {}, 'nodes', [
    'view',
    'metrics',
    'details',
    'regions',
  ]);
  const view = choice(nodes, 'view', nodeViews, 'grid');
  const details = choice(nodes, 'details', nodeDetails, view === 'grid' ? 'flip' : 'expand');
  if (details === 'flip' && view !== 'grid')
    throw invalidThemeManifest('details', 'flip requires grid');
  return {
    format_version: 2,
    id,
    name: readText(input, 'name'),
    version: readText(input, 'version'),
    author: readText(input, 'author', true),
    description: readText(input, 'description', true),
    layout: {
      admin: {
        navigation: choice(admin, 'navigation', ['sidebar', 'topbar'], 'sidebar'),
        frame: choice(admin, 'frame', ['layered', 'flat'], 'layered'),
      },
      dashboard: {
        summary: choice(dashboard, 'summary', ['cards', 'strip', 'hidden'], 'cards'),
        density: choice(dashboard, 'density', ['comfortable', 'compact'], 'comfortable'),
        navigation: choice(dashboard, 'navigation', ['topbar', 'floating', 'sidebar'], 'topbar'),
        width: choice(dashboard, 'width', ['contained', 'fluid'], 'contained'),
        regions: readRegions(dashboard, ['summary', 'nodes'], 'nodes', [
          'summary',
          'group-filter',
          'nodes',
        ]),
        nodes: {
          view,
          details,
          metrics: choice(
            nodes,
            'metrics',
            ['ring', 'bar', 'number', 'trend'],
            view === 'grid' ? 'ring' : 'bar',
          ),
          regions: readRegions(
            nodes,
            ['identity', 'metrics', 'network', 'load', 'uptime', 'actions'],
            'identity',
          ),
        },
      },
    },
  };
};

export const defaultThemeManifest = parseThemeManifest({
  format_version: 2,
  id: 'default',
  name: 'Default',
  version: '1.0.0',
  author: 'Ithiltir',
  layout: {},
});

export const safeTheme = new URLSearchParams(location.search).get('safe-theme') === '1';

const defaultTheme = { themeManifest: defaultThemeManifest, themeCSS: '', customCSS: '' };

export const fetchActiveTheme = async (timeoutMs: number) => {
  if (safeTheme || location.pathname === '/theme-studio') return defaultTheme;
  const response = await fetch('/theme/runtime.json', {
    signal: AbortSignal.timeout(timeoutMs),
  });
  if (response.status === 204) return defaultTheme;
  if (!response.ok) throw new Error(`failed to fetch active theme: ${response.status}`);

  const theme: unknown = await response.json();
  if (!isObject(theme) || typeof theme.css !== 'string') {
    throw new Error('invalid active theme stylesheet');
  }
  const customCSS = theme.custom_css ?? '';
  if (typeof customCSS !== 'string') throw new Error('invalid administrator CSS');
  if (theme.manifest === null && theme.css === '') return { ...defaultTheme, customCSS };
  if (!theme.css.trim()) throw new Error('empty active theme stylesheet');
  return { themeManifest: parseThemeManifest(theme.manifest), themeCSS: theme.css, customCSS };
};
