package theme

import (
	"log/slog"
	"net/http"

	"dash/internal/http/theme/assets"
	"dash/internal/infra"
	systemstore "dash/internal/store/system"
	themefs "dash/internal/theme"
	"github.com/Ithildur/EiluneKit/http/routes"
)

type handler struct {
	activeStore themefs.ActiveStore
	themes      *themefs.Store
	logger      *slog.Logger
}

// Router returns public theme routes.
func Router(st *systemstore.Store, themes *themefs.Store) *routes.Blueprint {
	h := &handler{
		activeStore: st,
		themes:      themes,
		logger:      infra.SlogWithModule("theme"),
	}

	r := routes.NewBlueprint(routes.DefaultTags("theme"))
	for _, method := range []string{http.MethodGet, http.MethodHead} {
		runtimeRoute(r, h, method)
		activeCSSRoute(r, h, method)
		activeManifestRoute(r, h, method)
		previewRoute(r, h, method)
	}
	r.Include("/assets", assets.Router(themes))
	return r
}
