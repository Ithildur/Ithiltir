package themecss

import (
	"net/http"
	"strings"

	"dash/internal/http/httperr"
	"dash/internal/http/request"
	"dash/internal/theme"
	"github.com/Ithildur/EiluneKit/http/middleware"
	"github.com/Ithildur/EiluneKit/http/response"
	"github.com/Ithildur/EiluneKit/http/routes"
)

type handler struct{ themes *theme.Store }

func Router(themes *theme.Store) *routes.Blueprint {
	r := routes.NewBlueprint(routes.DefaultTags("admin", "system"))
	h := &handler{themes: themes}
	readRoute(r, h)
	saveRoute(r, h)
	return r
}

func readRoute(r *routes.Blueprint, h *handler) {
	r.Get("", "Read administrator CSS overrides", h.readHandler)
}

func (h *handler) readHandler(w http.ResponseWriter, r *http.Request) {
	overrides, err := h.themes.Overrides()
	if err != nil {
		httperr.Write(w, http.StatusInternalServerError, "theme_storage_unavailable", "failed to read administrator CSS")
		return
	}
	response.WriteJSON(w, http.StatusOK, overrides)
}

type saveRequest struct {
	Enabled *bool   `json:"enabled"`
	CSS     *string `json:"css"`
}

func saveRoute(r *routes.Blueprint, h *handler) {
	r.Put("", "Save administrator CSS overrides", h.saveHandler, routes.Use(middleware.RequireJSONBody))
}

func (h *handler) saveHandler(w http.ResponseWriter, r *http.Request) {
	var in saveRequest
	if !request.DecodeJSONOrWriteError(w, r, &in) {
		return
	}
	if in.Enabled == nil || in.CSS == nil || len(*in.CSS) > 128<<10 || (*in.Enabled && strings.TrimSpace(*in.CSS) == "") {
		httperr.Write(w, http.StatusBadRequest, "invalid_fields", "enabled and css are required, CSS must be at most 128 KiB and non-empty when enabled")
		return
	}
	if err := h.themes.SaveOverrides(theme.Overrides{Enabled: *in.Enabled, CSS: *in.CSS}); err != nil {
		httperr.Write(w, http.StatusInternalServerError, "theme_storage_unavailable", "failed to save administrator CSS")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
