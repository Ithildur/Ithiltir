package themecss

import (
	"context"
	"net/http"
	"strings"

	"dash/internal/theme"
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

func (h *handler) readHandler(context.Context, struct{}) (theme.Overrides, error) {
	overrides, err := h.themes.Overrides()
	if err != nil {
		return theme.Overrides{}, routes.Error(http.StatusInternalServerError, "theme_storage_unavailable", "failed to read administrator CSS")
	}
	return overrides, nil
}

type saveRequest struct {
	Enabled *bool   `json:"enabled"`
	CSS     *string `json:"css"`
}

func saveRoute(r *routes.Blueprint, h *handler) {
	r.Put("", "Save administrator CSS overrides", h.saveHandler)
}

func (h *handler) saveHandler(_ context.Context, in saveRequest) (struct{}, error) {
	if in.Enabled == nil || in.CSS == nil || len(*in.CSS) > 128<<10 || (*in.Enabled && strings.TrimSpace(*in.CSS) == "") {
		return struct{}{}, routes.Error(http.StatusBadRequest, "invalid_fields", "enabled and css are required, CSS must be at most 128 KiB and non-empty when enabled")
	}
	if err := h.themes.SaveOverrides(theme.Overrides{Enabled: *in.Enabled, CSS: *in.CSS}); err != nil {
		return struct{}{}, routes.Error(http.StatusInternalServerError, "theme_storage_unavailable", "failed to save administrator CSS")
	}
	return struct{}{}, nil
}
