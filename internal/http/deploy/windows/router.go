package windows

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
		Path:    "/install.ps1",
		Summary: "Download Windows install script",
		Handler: script,
	})
	r.Add(routes.Route{
		Method:  http.MethodHead,
		Path:    "/install.ps1",
		Summary: "Read Windows install script headers",
		Handler: script,
	})
}
