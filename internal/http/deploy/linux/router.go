package linux

import (
	"net/http"

	"github.com/Ithildur/EiluneKit/http/routes"
)

func Router(script http.Handler) *routes.Blueprint {
	r := routes.NewBlueprint()
	installRoute(r, script)
	return r
}

func installRoute(r *routes.Blueprint, script http.Handler) {
	r.Add(routes.Route{
		Method:  http.MethodGet,
		Path:    "/install.sh",
		Summary: "Download Linux install script",
		Handler: script,
	})
	r.Add(routes.Route{
		Method:  http.MethodHead,
		Path:    "/install.sh",
		Summary: "Read Linux install script headers",
		Handler: script,
	})
}
