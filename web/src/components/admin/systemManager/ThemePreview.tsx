import React from 'react';
import { Modal, ModalHeader } from '@components/ui/Modal';
import { useI18n } from '@i18n';
import type { ThemeOption } from './themeManagerModel';

const defaultPalette = {
  accent: '#0969da',
  soft: '#ddf4ff',
  panel: '#f6f8fa',
  line: 'rgba(9, 105, 218, 0.16)',
};

const neutralPalette = {
  accent: 'var(--theme-fg-muted)',
  soft: 'var(--theme-bg-inset)',
  panel: 'var(--theme-bg-default)',
  line: 'var(--theme-border-default)',
};

const FallbackThemePreview: React.FC<{ item: ThemeOption }> = ({ item }) => {
  const palette = item.id === 'default' ? defaultPalette : neutralPalette;
  const topbar = item.layout.admin.navigation === 'topbar';
  const strip = item.layout.dashboard.summary === 'strip';
  const compact = item.layout.dashboard.density === 'compact';
  const columns = (strip ? 3 : 2) + Number(compact);

  return (
    <div
      className="h-18 w-30 shrink-0 @max-4xl:h-16 @max-4xl:w-24 overflow-hidden rounded-lg border"
      style={{
        backgroundColor: palette.panel,
        borderColor: 'rgba(15, 23, 42, 0.08)',
      }}
    >
      <div
        className="flex h-4 items-center px-2"
        style={{ backgroundColor: palette.soft, borderBottom: `1px solid ${palette.line}` }}
      >
        <div className="flex gap-1">
          <span className="size-1.5 rounded-full" style={{ backgroundColor: palette.line }} />
          <span className="size-1.5 rounded-full" style={{ backgroundColor: palette.line }} />
          <span className="size-1.5 rounded-full" style={{ backgroundColor: palette.line }} />
        </div>
      </div>

      <div className="flex h-[calc(100%-1rem)] gap-2 p-2">
        {!topbar && (
          <div className="w-3 rounded-[5px]" style={{ backgroundColor: palette.accent }} />
        )}

        <div className="flex min-w-0 flex-1 flex-col gap-1.5">
          {topbar && (
            <div className="h-2 rounded-[5px]" style={{ backgroundColor: palette.accent }} />
          )}

          <div
            className="grid flex-1"
            style={{ gridTemplateColumns: `repeat(${columns},1fr)`, gap: columns === 2 ? 6 : 4 }}
          >
            {Array.from({ length: columns }, (_, index) => (
              <div
                key={index}
                className="rounded-[5px] bg-white/75"
                style={{
                  backgroundColor: strip && index === 0 ? palette.soft : undefined,
                  outline: `1px solid ${palette.line}`,
                  outlineOffset: '-1px',
                }}
              >
                <div
                  className={strip ? 'mx-1 mt-1 h-1 rounded-full' : 'h-1 rounded-t-[5px]'}
                  style={{
                    backgroundColor:
                      strip || index === 0 ? palette.accent : 'rgba(15, 23, 42, 0.08)',
                    opacity: strip ? 0.82 - index * 0.12 : 1,
                  }}
                />
              </div>
            ))}
          </div>
        </div>
      </div>
    </div>
  );
};

const ThemePreviewAttempt: React.FC<{ item: ThemeOption; src: string }> = ({ item, src }) => {
  const { t } = useI18n();
  const title = t('theme_preview_open', { name: item.name });
  const titleID = React.useId();
  const [open, setOpen] = React.useState(false);
  const close = () => setOpen(false);
  const [failed, setFailed] = React.useState(false);

  if (failed) {
    return <FallbackThemePreview item={item} />;
  }

  return (
    <>
      <button
        type="button"
        aria-label={title}
        aria-haspopup="dialog"
        onClick={() => setOpen(true)}
        className="ui-focus-ring block aspect-2/1 w-30 shrink-0 @max-4xl:w-24 cursor-zoom-in overflow-hidden rounded-lg border border-(--theme-border-default) hover:border-(--theme-fg-accent)"
      >
        <img
          src={src}
          alt=""
          loading="lazy"
          onError={() => setFailed(true)}
          className="size-full object-cover object-top"
        />
      </button>
      <Modal isOpen={open} onClose={close} ariaLabelledby={titleID} maxWidth="max-w-6xl">
        <ModalHeader id={titleID} title={title} onClose={close} />
        <img src={src} alt={item.name} className="min-h-0 w-full object-contain" />
      </Modal>
    </>
  );
};

const ThemePreview: React.FC<{ item: ThemeOption }> = ({ item }) => {
  if (!item.has_preview) return <FallbackThemePreview item={item} />;
  const version = item.updated_at ? `?v=${encodeURIComponent(item.updated_at)}` : '';
  const src = `/theme/preview/${encodeURIComponent(item.id)}.png${version}`;
  return <ThemePreviewAttempt key={src} item={item} src={src} />;
};

export default ThemePreview;
