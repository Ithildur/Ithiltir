package settings

import (
	"net/http"

	"github.com/Ithildur/EiluneKit/http/middleware"
	"github.com/Ithildur/EiluneKit/http/routes"
)

func patchRoute(r *routes.Blueprint, h *handler) {
	r.Patch(
		"/",
		"Patch system settings",
		h.patchHandler,
		routes.Use(middleware.RequireJSONBody),
	)
	r.Patch(
		"",
		"Patch system settings",
		h.patchHandler,
		routes.Use(middleware.RequireJSONBody),
	)
}

func (h *handler) patchHandler(w http.ResponseWriter, r *http.Request) {
	h.writeSettings(w, r, false)
}
