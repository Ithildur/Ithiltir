package version

import (
	"context"

	appversion "dash/internal/version"
	"github.com/Ithildur/EiluneKit/http/routes"
)

type view struct {
	Version     string `json:"version"`
	NodeVersion string `json:"node_version"`
}

func detailRoute(r *routes.Blueprint) {
	r.Get(
		"/",
		"Get bundled versions",
		detailHandler,
		routes.Tags("version"),
	)
	r.Get(
		"",
		"Get bundled versions",
		detailHandler,
		routes.Tags("version"),
	)
}

func detailHandler(context.Context, struct{}) (view, error) {
	return view{
		Version:     appversion.CurrentString(),
		NodeVersion: appversion.BundledNodeString(),
	}, nil
}
