package themes

import (
	"context"
	"net/http"

	themefs "dash/internal/theme"
	"github.com/Ithildur/EiluneKit/http/routes"
)

func applyRoute(r *routes.Blueprint, h *handler) {
	r.Post(
		"/{id}/apply",
		"Apply active theme package",
		h.applyHandler,
	)
}

func (h *handler) applyHandler(ctx context.Context, in themeRequest) (struct{}, error) {
	id, err := themefs.NormalizeID(in.ID)
	if err != nil {
		return struct{}{}, routes.Error(http.StatusBadRequest, "invalid_theme_id", err.Error())
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	active, err := h.themes.LoadActive(id)
	if err != nil {
		return struct{}{}, routes.Error(http.StatusServiceUnavailable, "theme_unavailable", "failed to validate theme")
	}
	if active.State != themefs.ActiveReady {
		return struct{}{}, routes.Error(http.StatusNotFound, "not_found", "theme not found")
	}

	if err := h.saveActiveThemeID(ctx, id); err != nil {
		return struct{}{}, routes.Error(http.StatusServiceUnavailable, "db_error", "failed to apply theme")
	}

	return struct{}{}, nil
}
