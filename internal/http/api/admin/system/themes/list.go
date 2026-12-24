package themes

import (
	"context"
	"log/slog"
	"net/http"
	"slices"

	themefs "dash/internal/theme"
	"github.com/Ithildur/EiluneKit/http/routes"
)

func listRoute(r *routes.Blueprint, h *handler) {
	r.Get(
		"/",
		"List installed theme packages",
		h.listHandler,
	)
	r.Get(
		"",
		"List installed theme packages",
		h.listHandler,
	)
}

func (h *handler) listHandler(ctx context.Context, _ struct{}) ([]packageView, error) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	state, err := h.loadActiveThemeState(ctx)
	if err != nil {
		return nil, routes.Error(http.StatusServiceUnavailable, "db_error", "failed to load active theme")
	}
	const warningHeader = "X-Dash-Warning"
	switch state.State {
	case themefs.ActiveMissing:
		routes.HTTP(ctx).Header().Set(warningHeader, "theme_active_missing")
	case themefs.ActiveBroken:
		routes.HTTP(ctx).Header().Set(warningHeader, "theme_active_broken")
		h.logger.Warn(ctx,
			"active theme package is broken",
			state.Err,
			slog.String("theme_id", state.ConfiguredID),
		)
	}

	custom, warnings, err := h.themes.ListCustomWithWarnings()
	if err != nil {
		return nil, routes.Error(
			http.StatusInternalServerError,
			"theme_storage_unavailable",
			"failed to list themes",
		)
	}
	for _, warning := range warnings {
		h.logger.Warn(ctx,
			"theme package warning",
			warning.Err,
			slog.String("theme_id", warning.ID),
		)
	}

	builtin, err := themefs.ListBuiltin()
	if err != nil {
		return nil, routes.Error(http.StatusInternalServerError, "theme_unavailable", "failed to load builtin themes")
	}

	items := make([]packageView, 0, len(custom)+len(builtin)+1)
	for _, item := range builtin {
		items = append(items, packageView{
			Manifest:   item.Manifest,
			BuiltIn:    true,
			Active:     item.Manifest.ID == state.ResolvedID,
			HasPreview: item.HasPreview,
		})
	}
	for _, item := range custom {
		active := item.Manifest.ID == state.ResolvedID
		items = append(items, packageView{
			Manifest:   item.Manifest,
			Active:     active,
			Deletable:  !active,
			UpdatedAt:  formatTimePtr(item.UpdatedAt),
			HasPreview: item.HasPreview,
		})
	}
	items = markActiveIssue(items, state)

	return items, nil
}

func markActiveIssue(items []packageView, state themefs.Active) []packageView {
	if state.State != themefs.ActiveMissing && state.State != themefs.ActiveBroken {
		return items
	}
	i := slices.IndexFunc(items, func(item packageView) bool { return item.ID == state.ConfiguredID })
	if i < 0 {
		i = len(items)
		items = append(items, unavailableView(state.ConfiguredID))
	}
	items[i].Active = false
	items[i].Deletable = false
	items[i].Missing = state.State == themefs.ActiveMissing
	items[i].Broken = state.State == themefs.ActiveBroken
	return items
}
