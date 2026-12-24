package settings

import (
	"context"

	"github.com/Ithildur/EiluneKit/http/routes"
)

func replaceRoute(r *routes.Blueprint, h *handler) {
	r.Put(
		"/",
		"Replace system settings",
		h.replaceHandler,
	)
	r.Put(
		"",
		"Replace system settings",
		h.replaceHandler,
	)
}

func (h *handler) replaceHandler(ctx context.Context, in settingsInput) (struct{}, error) {
	return struct{}{}, h.writeSettings(ctx, in, true)
}
