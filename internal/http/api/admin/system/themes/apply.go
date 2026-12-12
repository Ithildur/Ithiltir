package themes

import (
	"net/http"

	"dash/internal/http/httperr"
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

func (h *handler) applyHandler(w http.ResponseWriter, r *http.Request, rawID string) {
	id, err := themefs.NormalizeID(rawID)
	if err != nil {
		httperr.Write(w, http.StatusBadRequest, "invalid_theme_id", err.Error())
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	active, err := h.themes.LoadActive(id)
	if err != nil {
		httperr.Write(w, http.StatusServiceUnavailable, "theme_unavailable", "failed to validate theme")
		return
	}
	if active.State != themefs.ActiveReady {
		httperr.Write(w, http.StatusNotFound, "not_found", "theme not found")
		return
	}

	if err := h.saveActiveThemeID(r.Context(), id); err != nil {
		httperr.Write(w, http.StatusServiceUnavailable, "db_error", "failed to apply theme")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
