package traffic

import (
	"context"
	"errors"
	"net/http"

	trafficstore "dash/internal/store/traffic"
	"github.com/Ithildur/EiluneKit/http/routes"
)

func (h *handler) settingsRoute(r *routes.Blueprint) {
	r.Get(
		"/settings",
		"Get traffic settings",
		h.settingsHandler,
		routes.Auth(routes.AuthOptional),
		routes.Use(h.optionalBearer),
	)
	r.Patch(
		"/settings",
		"Patch traffic settings",
		h.patchSettingsHandler,
		routes.Auth(routes.AuthRequired),
		routes.Use(h.bearer),
	)
}

func (h *handler) settingsHandler(ctx context.Context, _ struct{}) (trafficSettingsView, error) {
	settings, err := loadSettings(ctx, h.traffic, h.location)
	if err != nil {
		return trafficSettingsView{}, routes.Error(http.StatusServiceUnavailable, "db_error", "failed to fetch traffic settings")
	}
	return settingsViewFrom(settings), nil
}

func (h *handler) patchSettingsHandler(ctx context.Context, in trafficSettingsInput) (struct{}, error) {
	if !in.hasFields() {
		return struct{}{}, routes.Error(http.StatusBadRequest, "no_fields", "no fields to update")
	}
	if in.hasCycleFields() {
		return struct{}{}, routes.Error(
			http.StatusBadRequest,
			"billing_cycle_is_per_node",
			"billing cycles must be configured per node",
		)
	}

	err := patchSettings(ctx, h.traffic, in.patch())
	if errors.Is(err, trafficstore.ErrInvalidSettingsPatch) {
		return struct{}{}, routes.Error(http.StatusBadRequest, "invalid_fields", "invalid traffic settings")
	}
	if err != nil {
		return struct{}{}, routes.Error(http.StatusServiceUnavailable, "db_error", "failed to update traffic settings")
	}
	return struct{}{}, nil
}
