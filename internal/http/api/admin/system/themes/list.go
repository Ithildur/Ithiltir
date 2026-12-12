package themes

import (
	"log/slog"
	"net/http"
	"slices"

	"dash/internal/http/httperr"
	themefs "dash/internal/theme"
	"github.com/Ithildur/EiluneKit/http/response"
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

func (h *handler) listHandler(w http.ResponseWriter, r *http.Request) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	state, err := h.loadActiveThemeState(r.Context())
	if err != nil {
		httperr.Write(w, http.StatusServiceUnavailable, "db_error", "failed to load active theme")
		return
	}
	switch state.State {
	case themefs.ActiveMissing:
		httperr.WriteWarningHeader(w, "theme_active_missing")
	case themefs.ActiveBroken:
		httperr.WriteWarningHeader(w, "theme_active_broken")
		h.logger.Warn(r.Context(),
			"active theme package is broken",
			state.Err,
			slog.String("theme_id", state.ConfiguredID),
		)
	}

	custom, warnings, err := h.themes.ListCustomWithWarnings()
	if err != nil {
		httperr.Write(
			w,
			http.StatusInternalServerError,
			"theme_storage_unavailable",
			"failed to list themes",
		)
		return
	}
	for _, warning := range warnings {
		h.logger.Warn(r.Context(),
			"theme package warning",
			warning.Err,
			slog.String("theme_id", warning.ID),
		)
	}

	builtin, err := themefs.ListBuiltin()
	if err != nil {
		httperr.Write(w, http.StatusInternalServerError, "theme_unavailable", "failed to load builtin themes")
		return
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

	response.WriteJSON(w, http.StatusOK, items)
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
