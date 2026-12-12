import React from 'react';
import PanelsTopLeft from 'lucide-react/dist/esm/icons/panels-top-left';
import { Modal, ModalHeader, ModalBody } from '@components/ui/Modal';
import { NodePreferencesForm, type PreferenceProps } from './NodePreferencesForm';
import UserRound from 'lucide-react/dist/esm/icons/user-round';
import LogOut from 'lucide-react/dist/esm/icons/log-out';
import Search from 'lucide-react/dist/esm/icons/search';
import UserCog from 'lucide-react/dist/esm/icons/user-cog';
import X from 'lucide-react/dist/esm/icons/x';
import { Link } from 'react-router';
import BrandLogo from '@components/BrandLogo';
import MobilePreferencesMenu from '@components/MobilePreferencesMenu';
import { useI18n } from '@i18n';
import Button from '@components/ui/Button';
import SearchInput from '@components/ui/SearchInput';
import ThemeToggle from '@components/ui/ThemeToggle';
import { logout, useAuthStore } from '@stores/authStore';
import { useSiteBrandStore } from '@stores/siteBrandStore';

interface Props {
  layoutPreferences?: PreferenceProps;
  searchTerm: string;
  setSearchTerm: (searchTerm: string) => void;
}

const Header: React.FC<Props> = ({ searchTerm, setSearchTerm, layoutPreferences }) => {
  const { lang, setLang, t } = useI18n();
  const isAuthenticated = useAuthStore(
    (state) => state.status === 'authenticated' && Boolean(state.accessToken),
  );
  const brand = useSiteBrandStore((state) => state.brand);
  const [dialog, setDialog] = React.useState<'search' | 'layout' | null>(null);
  const closeDialog = () => setDialog(null);
  const desktopSearchInputRef = React.useRef<HTMLInputElement>(null);
  const searchProps = {
    value: searchTerm,
    onChange: (event: React.ChangeEvent<HTMLInputElement>) => setSearchTerm(event.target.value),
    placeholder: t('search_placeholder'),
    'aria-label': t('search_placeholder'),
    icon: Search,
  };

  React.useEffect(() => {
    if (dialog !== 'search') return;
    const desktop = window.matchMedia('(min-width: 768px)');
    const closeAtDesktop = () => {
      if (!desktop.matches) return;
      setDialog(null);
      window.requestAnimationFrame(() => desktopSearchInputRef.current?.focus());
    };
    desktop.addEventListener('change', closeAtDesktop);
    closeAtDesktop();
    return () => desktop.removeEventListener('change', closeAtDesktop);
  }, [dialog]);

  return (
    <header className="dashboard-header sticky top-0 z-40 backdrop-blur-md bg-(--theme-surface-control) dark:bg-(--theme-bg-inset)/90 border-b border-(--theme-border-subtle) dark:border-(--theme-border-default)">
      <div className="dashboard-toolbar mx-auto flex h-16 items-center justify-between px-4 sm:px-6 lg:px-8">
        <div className="flex min-w-0 items-center gap-2">
          <div className="size-8 shrink-0 rounded-lg flex items-center justify-center">
            {layoutPreferences ? <BrandLogo /> : <PanelsTopLeft size={24} />}
          </div>
          <span className="max-w-[52vw] truncate text-xl font-semibold text-(--theme-fg-default) sm:block md:max-w-md">
            {brand.topbar_text}
          </span>
        </div>

        {layoutPreferences ? (
          <div className="dashboard-tools flex items-center gap-3">
            <div className="hidden md:flex">
              <SearchInput
                ref={desktopSearchInputRef}
                {...searchProps}
                className="py-1.5 w-64"
                wrapperClassName="w-64"
              />
            </div>
            <Button
              type="button"
              onClick={() => setDialog('search')}
              variant="icon"
              className="md:hidden"
              aria-label={t('search_placeholder')}
              data-search-trigger="true"
              icon={Search}
            />

            <MobilePreferencesMenu>
              <NodePreferencesForm {...layoutPreferences} />
            </MobilePreferencesMenu>

            <div className="hidden md:flex items-center gap-3">
              <Button
                variant="icon"
                icon={PanelsTopLeft}
                aria-label={t('node_layout')}
                title={t('node_layout')}
                onClick={() => setDialog('layout')}
              />
              <Modal
                isOpen={dialog === 'layout'}
                onClose={closeDialog}
                maxWidth="max-w-sm"
                ariaLabel={t('node_layout')}
              >
                <ModalHeader title={t('node_layout')} onClose={closeDialog} />
                <ModalBody>
                  <NodePreferencesForm {...layoutPreferences} />
                </ModalBody>
              </Modal>
              <button
                onClick={() => setLang((l) => (l === 'zh' ? 'en' : 'zh'))}
                className="p-2 rounded-full hover:bg-(--theme-bg-muted) dark:hover:bg-(--theme-bg-default)/30 text-(--theme-fg-default) dark:text-(--theme-fg-control-hover) transition-colors font-mono text-xs font-bold border border-transparent hover:border-(--theme-border-subtle) dark:hover:border-(--theme-border-default)/60"
              >
                {lang.toUpperCase()}
              </button>
              <ThemeToggle size="sm" variant="soft" />
            </div>

            {isAuthenticated ? (
              <div className="flex items-center gap-2">
                <div className="relative group">
                  <Link
                    to="/admin"
                    className="btn-icon"
                    aria-label={t('admin_console')}
                    title={t('admin_console')}
                  >
                    <UserCog size={18} />
                  </Link>
                  <div className="hidden md:block absolute left-1/2 -translate-x-1/2 top-full mt-0 opacity-0 invisible group-hover:opacity-100 group-hover:visible group-focus-within:opacity-100 group-focus-within:visible transition-all duration-200 motion-reduce:transition-none transform origin-top z-50 pt-1.5">
                    <div className="bg-(--theme-bg-default) dark:bg-(--theme-canvas-subtle) rounded-full shadow-xl border border-(--theme-border-subtle) dark:border-(--theme-border-default) p-1 overflow-hidden">
                      <button
                        type="button"
                        onClick={(e) => {
                          e.stopPropagation();
                          logout();
                        }}
                        className="flex items-center justify-center size-8 text-(--theme-bg-danger-emphasis) hover:bg-(--theme-bg-danger-muted) dark:hover:bg-(--theme-bg-danger-muted) rounded-full transition-colors"
                        title={t('admin_logout')}
                        aria-label={t('admin_logout')}
                      >
                        <LogOut size={16} />
                      </button>
                    </div>
                  </div>
                </div>
                <Button
                  type="button"
                  onClick={logout}
                  variant="iconDanger"
                  className="md:hidden"
                  aria-label={t('admin_logout')}
                  title={t('admin_logout')}
                  icon={LogOut}
                />
              </div>
            ) : (
              <Link
                to="/login"
                className="btn-icon"
                aria-label={t('login_sign_in')}
                title={t('login_sign_in')}
              >
                <UserRound size={18} aria-hidden="true" />
              </Link>
            )}
          </div>
        ) : (
          <SearchInput {...searchProps} wrapperClassName="w-2/5" />
        )}
      </div>
      <Modal
        isOpen={dialog === 'search'}
        onClose={closeDialog}
        ariaLabel={searchProps.placeholder}
        zIndex={60}
        maxWidth="max-w-[min(20rem,calc(100vw-3rem))]"
        className="overflow-visible rounded-full border border-(--theme-border-default) bg-(--theme-bg-default) shadow-xl dark:bg-(--theme-canvas-subtle)"
      >
        <SearchInput
          {...searchProps}
          className="py-1.5"
          wrapperClassName="w-full"
          rightElement={
            <button
              type="button"
              className="grid size-7 place-items-center rounded-full text-(--theme-fg-muted) transition-colors hover:bg-(--theme-bg-muted) hover:text-(--theme-fg-default) focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-(--theme-focus-ring)"
              aria-label={t('common_close')}
              title={t('common_close')}
              onClick={closeDialog}
            >
              <X size={16} aria-hidden="true" />
            </button>
          }
        />
      </Modal>
    </header>
  );
};

export default Header;
