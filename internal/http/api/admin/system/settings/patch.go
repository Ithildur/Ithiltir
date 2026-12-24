package settings

import (
	"context"

	"github.com/Ithildur/EiluneKit/http/routes"
)

func patchRoute(r *routes.Blueprint, h *handler) {
	r.Patch(
		"/",
		"Patch system settings",
		h.patchHandler,
	)
	r.Patch(
		"",
		"Patch system settings",
		h.patchHandler,
	)
}

func (h *handler) patchHandler(ctx context.Context, in settingsInput) (struct{}, error) {
	return struct{}{}, h.writeSettings(ctx, in, false)
}
