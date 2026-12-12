import { useState } from 'react';
import { nodeDetails, nodeViews, type NodeLayout } from '@app-types/admin';

export type NodePreferences = Partial<Pick<NodeLayout, 'view' | 'details'>>;
const key = 'dashboard.nodeLayout';

function readPreferences(): NodePreferences {
  try {
    const saved = JSON.parse(localStorage.getItem(key) ?? '{}');
    return {
      view: nodeViews.find((mode) => mode === saved?.view),
      details: nodeDetails.find((mode) => mode === saved?.details),
    };
  } catch {
    return {};
  }
}

export function useNodePreferences() {
  const [preferences, setPreferences] = useState(readPreferences);
  function changePreferences(next: NodePreferences) {
    setPreferences(next);
    try {
      if (!next.view && !next.details) localStorage.removeItem(key);
      else localStorage.setItem(key, JSON.stringify(next));
    } catch {
      // The current tab can still change views when storage is unavailable.
    }
  }
  return { preferences, changePreferences };
}

export function resolveNodeLayout(theme: NodeLayout, preferences: NodePreferences): NodeLayout {
  const view = preferences.view ?? theme.view;
  const details =
    view !== 'grid' && preferences.details === 'flip'
      ? theme.details
      : (preferences.details ?? theme.details);
  return { ...theme, view, details: view !== 'grid' && details === 'flip' ? 'expand' : details };
}
