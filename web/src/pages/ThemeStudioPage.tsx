import React from 'react';
import Download from 'lucide-react/dist/esm/icons/download';
import FolderOpen from 'lucide-react/dist/esm/icons/folder-open';
import Button from '@components/ui/Button';
import ThemeCanvas, { editorClass } from '@components/ThemeCanvas';
import ThemeToggle from '@components/ui/ThemeToggle';
import { useI18n } from '@i18n';
import { parseThemeManifest } from '@lib/themePackageRuntime';
import manifest from '@theme/starter/theme.json?raw';
import tokens from '@theme/starter/tokens.css?raw';
import recipes from '@theme/starter/recipes.css?raw';
import operatorManifest from '../../../internal/theme/builtin/operator/theme.json';
import operatorTokens from '../../../internal/theme/builtin/operator/tokens.css?raw';
import operatorRecipes from '../../../internal/theme/builtin/operator/recipes.css?raw';

const starter = { 'tokens.css': tokens, 'recipes.css': recipes, 'theme.json': manifest };
type FileName = keyof typeof starter;
const names = Object.keys(starter) as FileName[];
type Draft = { files: typeof starter; images: File[] };
const operatorCopy = { ...operatorManifest, id: 'operator-custom', name: 'Operator Custom' };
const initialDrafts = {
  Frost: { files: starter, images: [] },
  Operator: {
    files: {
      'tokens.css': operatorTokens,
      'recipes.css': operatorRecipes,
      'theme.json': JSON.stringify(operatorCopy, null, 2) + '\n',
    },
    images: [],
  },
};
type Example = keyof typeof initialDrafts;

const ThemeStudioPage = () => {
  const { t } = useI18n();
  const input = React.useRef<HTMLInputElement>(null);
  const [example, setExample] = React.useState<Example>('Frost');
  const [drafts, setDrafts] = React.useState<Record<Example, Draft>>(initialDrafts);
  const { files, images } = drafts[example];
  const [selected, setSelected] = React.useState<FileName>('tokens.css');
  const [urls, setUrls] = React.useState(new Map<string, string>());
  const [readFailed, setReadFailed] = React.useState(false);

  React.useEffect(() => {
    const next = new Map(images.map((file) => [file.name, URL.createObjectURL(file)]));
    setUrls(next);
    return () => next.forEach((url) => URL.revokeObjectURL(url));
  }, [images]);

  const updateDraft = (changes: Partial<typeof starter>, assets?: File[]) => {
    setDrafts((current) => ({
      ...current,
      [example]: {
        files: { ...current[example].files, ...changes },
        images: assets ?? current[example].images,
      },
    }));
  };

  const handleOpen = async (event: React.ChangeEvent<HTMLInputElement>) => {
    const picked = Array.from(event.target.files ?? []);
    event.target.value = '';
    if (!picked.length) return;
    const next: Partial<typeof starter> = {};
    const assets: File[] = [];
    try {
      for (const file of picked) {
        if (Object.hasOwn(starter, file.name)) next[file.name as FileName] = await file.text();
        else if (/\.(png|jpe?g|webp)$/.test(file.name)) assets.push(file);
        else throw new Error('Unsupported file');
      }
      const fullTheme = next['theme.json'] !== undefined && next['tokens.css'] !== undefined;
      if (fullTheme && next['recipes.css'] === undefined) next['recipes.css'] = '';
      updateDraft(next, fullTheme || assets.length ? assets : undefined);
      setReadFailed(false);
    } catch {
      setReadFailed(true);
    }
  };

  const missing = new Set<string>();
  const css = (files['tokens.css'] + '\n' + files['recipes.css']).replace(
    /theme-asset\(\s*["']([^"']+)["']\s*\)/g,
    (_, name: string) => {
      const url = urls.get(name);
      if (url) return `url("${url}")`;
      missing.add(name);
      return 'none';
    },
  );
  const manifestText = files['theme.json'];
  const manifestPreview = React.useMemo(() => {
    try {
      return parseThemeManifest(JSON.parse(manifestText));
    } catch {
      return null;
    }
  }, [manifestText]);

  return (
    <main
      id="main-content"
      className="mx-auto max-w-7xl space-y-5 p-4 text-(--theme-fg-default) md:p-8"
    >
      <header className="flex flex-wrap items-center justify-between gap-3">
        <h1 className="text-xl font-semibold">Ithiltir · {t('theme_studio')}</h1>
        <div className="flex flex-wrap items-center gap-3">
          <label className="flex items-center gap-2 text-sm">
            {t('theme_example')}
            <select
              className="ui-input h-9 px-2"
              value={example}
              onChange={(event) => {
                setExample(event.target.value as Example);
                setReadFailed(false);
              }}
            >
              {Object.keys(initialDrafts).map((name) => (
                <option key={name}>{name}</option>
              ))}
            </select>
          </label>
          <input
            type="file"
            hidden
            multiple
            ref={input}
            onChange={handleOpen}
            accept=".json,.css,.jpg,.jpeg,.png,.webp"
          />
          <Button icon={FolderOpen} variant="secondary" onClick={() => input.current?.click()}>
            {t('theme_open_files')}
          </Button>
          <ThemeToggle />
        </div>
      </header>
      <div className="grid gap-6 lg:grid-cols-2">
        <section className="flex min-w-0 flex-col gap-3">
          <div className="flex flex-wrap gap-1">
            {names.map((name) => (
              <Button
                key={name}
                aria-pressed={name === selected}
                variant={name === selected ? 'secondary' : 'ghost'}
                onClick={() => setSelected(name)}
              >
                {name}
              </Button>
            ))}
          </div>
          <textarea
            key={example + selected}
            aria-label={selected}
            className={`${editorClass} lg:min-h-108`}
            spellCheck={false}
            value={files[selected]}
            onChange={(event) => updateDraft({ [selected]: event.target.value })}
          />
          {readFailed && (
            <p role="alert" className="text-sm text-(--theme-fg-danger)">
              {t('theme_preview_read_error')}
            </p>
          )}
          {missing.size > 0 && (
            <p role="alert" className="wrap-anywhere text-sm text-(--theme-fg-danger)">
              {t('theme_assets_missing', { names: [...missing].join(', ') })}
            </p>
          )}
          {!manifestPreview && (
            <p role="alert" className="text-sm text-(--theme-fg-danger)">
              {t('theme_preview_bad_manifest')}
            </p>
          )}
          <div className="flex flex-wrap items-center justify-between gap-3 text-sm">
            <span className="wrap-anywhere text-(--theme-fg-muted)">
              {images.map((file) => file.name).join(', ')}
            </span>
            <a
              className="ui-focus-ring inline-flex items-center gap-2 font-semibold text-(--theme-fg-accent) hover:underline"
              href={`data:text/plain;charset=utf-8,${encodeURIComponent(files[selected])}`}
              download={selected}
            >
              <Download size={16} aria-hidden="true" />
              {t('theme_download', { name: selected })}
            </a>
          </div>
        </section>
        <ThemeCanvas css={css} dashboard={manifestPreview?.layout.dashboard ?? null} />
      </div>
      <footer className="space-y-1 text-sm/6 text-(--theme-fg-muted)">
        <p>{t('theme_preview_assets')}</p>
        <p>{t('theme_local')}</p>
        <p>{t('theme_preview_notice')}</p>
      </footer>
    </main>
  );
};
export default ThemeStudioPage;
