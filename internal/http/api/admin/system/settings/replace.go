package settings

import (
	"net/http"

	"github.com/Ithildur/EiluneKit/http/middleware"
	"github.com/Ithildur/EiluneKit/http/routes"
)

func replaceRoute(r *routes.Blueprint, h *handler) {
	r.Put(
		"/",
		"Replace system settings",
		h.replaceHandler,
		routes.Use(middleware.RequireJSONBody),
	)
	r.Put(
		"",
		"Replace system settings",
		h.replaceHandler,
		routes.Use(middleware.RequireJSONBody),
	)
}

func (h *handler) replaceHandler(w http.ResponseWriter, r *http.Request) {
	h.writeSettings(w, r, true)
}
