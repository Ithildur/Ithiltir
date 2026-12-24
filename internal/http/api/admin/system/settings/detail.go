package settings

import (
	"context"
	"net/http"

	"github.com/Ithildur/EiluneKit/http/routes"
)

func detailRoute(r *routes.Blueprint, h *handler) {
	r.Get(
		"/",
		"Get system settings",
		h.detailHandler,
	)
	r.Get(
		"",
		"Get system settings",
		h.detailHandler,
	)
}

func (h *handler) detailHandler(ctx context.Context, _ struct{}) (settingsView, error) {
	out, err := loadSettings(ctx, h.metric, h.system)
	if err != nil {
		return settingsView{}, routes.Error(http.StatusServiceUnavailable, "db_error", "failed to fetch settings")
	}
	return out, nil
}
