import React from 'react';
import SlidersHorizontal from 'lucide-react/dist/esm/icons/sliders-horizontal';
import X from 'lucide-react/dist/esm/icons/x';
import { useI18n } from '@i18n';
import Button from '@components/ui/Button';
import ThemeToggle from '@components/ui/ThemeToggle';

const MobilePreferencesMenu = ({ children }: React.PropsWithChildren) => {
  const { lang, setLang, t } = useI18n();
  const [isPreferencesOpen, setIsPreferencesOpen] = React.useState(false);
  const preferencesRef = React.useRef<HTMLDivElement>(null);

  React.useEffect(() => {
    if (!isPreferencesOpen) return;
    const closeOnOutside = (event: MouseEvent) => {
      if (preferencesRef.current && !preferencesRef.current.contains(event.target as Node)) {
        setIsPreferencesOpen(false);
      }
    };
    document.addEventListener('mousedown', closeOnOutside);
    return () => document.removeEventListener('mousedown', closeOnOutside);
  }, [isPreferencesOpen]);

  return (
    <div
      className={children ? 'group md:hidden' : 'relative group md:hidden'}
      ref={preferencesRef}
      onKeyDown={(event) => {
        if (isPreferencesOpen && event.key === 'Escape') {
          setIsPreferencesOpen(false);
          preferencesRef.current?.querySelector('button')?.focus();
        }
      }}
    >
      <Button
        type="button"
        onClick={() => setIsPreferencesOpen((prev) => !prev)}
        variant="icon"
        aria-label={t(children ? 'settings' : 'theme')}
        aria-expanded={isPreferencesOpen}
        aria-haspopup="dialog"
        icon={SlidersHorizontal}
      />
      {isPreferencesOpen && (
        <div
          className="menu-pop menu-pop-top-right menu-pop-anim"
          role="dialog"
          aria-label={t('settings')}
        >
          <div className="menu-head">
            <span className="text-sm font-bold text-(--theme-fg-default)">{t('settings')}</span>
            <button
              type="button"
              onClick={() => setIsPreferencesOpen(false)}
              className="icon-ghost"
              aria-label={t('common_close')}
              title={t('common_close')}
            >
              <X size={16} strokeWidth={2.5} />
            </button>
          </div>
          <div className="p-2">
            <button
              type="button"
              onClick={() => setLang((current) => (current === 'zh' ? 'en' : 'zh'))}
              className="menu-item menu-item-hover"
            >
              {t('admin_change_lang')}: {lang === 'zh' ? t('language_zh') : t('language_en')}
            </button>
            <ThemeToggle
              size="md"
              variant="plain"
              showLabel
              labelMode="action"
              actionLabel={t('admin_change_theme')}
              className="menu-item menu-item-hover justify-start"
            />
            {children}
          </div>
        </div>
      )}
    </div>
  );
};

export default MobilePreferencesMenu;
