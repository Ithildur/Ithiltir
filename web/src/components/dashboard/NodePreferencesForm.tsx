import { useI18n } from '@i18n';
import {
  nodeDetails,
  nodeViews,
  type NodeLayout,
  type NodeDetailMode,
  type NodeViewMode,
} from '@app-types/admin';
import type { NodePreferences } from '@pages/dashboard/useNodePreferences';

export interface PreferenceProps {
  defaults: NodeLayout;
  preferences: NodePreferences;
  changePreferences: (preferences: NodePreferences) => void;
}

export function NodePreferencesForm({ defaults, preferences, changePreferences }: PreferenceProps) {
  const { t } = useI18n();
  const view = preferences.view ?? defaults.view;
  const details = defaults.details === 'flip' && view !== 'grid' ? 'expand' : defaults.details;
  return (
    <div className="grid gap-3 p-2 text-sm">
      <label className="grid gap-1">
        {t('node_view')}
        <select
          className="ui-input w-full p-2"
          value={preferences.view ?? ''}
          onChange={(event) => {
            const next = event.target.value as NodeViewMode | '';
            const clearFlip = preferences.details === 'flip' && (next || defaults.view) !== 'grid';
            changePreferences({
              view: next || undefined,
              details: clearFlip ? undefined : preferences.details,
            });
          }}
        >
          <option value="">
            {t('node_theme_default', { mode: t(`node_view_${defaults.view}`) })}
          </option>
          {nodeViews.map((mode) => (
            <option key={mode} value={mode}>
              {t(`node_view_${mode}`)}
            </option>
          ))}
        </select>
      </label>
      <label className="grid gap-1">
        {t('node_detail_mode')}
        <select
          className="ui-input w-full p-2"
          value={
            preferences.details === 'flip' && view !== 'grid' ? '' : (preferences.details ?? '')
          }
          onChange={(event) =>
            changePreferences({
              ...preferences,
              details: (event.target.value as NodeDetailMode | '') || undefined,
            })
          }
        >
          <option value="">{t('node_theme_default', { mode: t(`node_detail_${details}`) })}</option>
          {nodeDetails
            .filter((mode) => mode !== 'flip' || view === 'grid')
            .map((mode) => (
              <option key={mode} value={mode}>
                {t(`node_detail_${mode}`)}
              </option>
            ))}
        </select>
      </label>
    </div>
  );
}
