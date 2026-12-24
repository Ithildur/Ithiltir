package node

import (
	"net/http"
	"net/netip"
	"time"

	"dash/internal/config"
	nodevirt "dash/internal/http/api/node/virt"
	"dash/internal/nodeingest"
	"github.com/Ithildur/EiluneKit/http/middleware"
	"github.com/Ithildur/EiluneKit/http/routes"
)

type handler struct {
	ingest     *nodeingest.Receiver
	failedAuth http.Handler
}

// Router returns node routes.
func Router(ingest *nodeingest.Receiver, trustedProxies []netip.Prefix) *routes.Blueprint {
	h := &handler{ingest: ingest, failedAuth: failedAuthHandler(trustedProxies)}
	r := routes.NewBlueprint(routes.DefaultMiddleware(middleware.RequireJSONBody))
	metricsRoute(r, h)
	staticRoute(r, h)
	identityRoute(r, h)
	r.Include("/virt", nodevirt.Router(ingest, h.requireNode(config.PGWriteTimeout)))
	return r
}

func (h *handler) ingestMiddleware(timeout time.Duration) routes.RouteOption {
	return routes.Use(middleware.LimitBody(config.NodeMaxMetricsBodySize), h.requireNode(timeout))
}
