package metricid

import (
	"context"
	"net/http"

	"dash/internal/config"
	"dash/internal/http/request"
	"dash/internal/metrics"
	"dash/internal/store/frontcache"
	"github.com/Ithildur/EiluneKit/http/routes"
)

type handler struct {
	front         *frontcache.Store
	staleAfterSec int
}

func Router(front *frontcache.Store, staleAfterSec int) *routes.Blueprint {
	r := routes.NewBlueprint()
	nodeRoute(r, &handler{front: front, staleAfterSec: staleAfterSec})
	return r
}

func nodeRoute(r *routes.Blueprint, h *handler) {
	r.Get("", "Get front node metrics", h.nodeHandler)
}

func (h *handler) nodeHandler(ctx context.Context, in request.IDPath) (*metrics.NodeView, error) {
	ctx, cancel := context.WithTimeout(ctx, config.PGReadTimeout)
	defer cancel()
	node, err := h.front.FetchFrontNode(ctx, in.ID, h.staleAfterSec, routes.Authenticated(ctx))
	if err != nil {
		return nil, routes.Error(http.StatusServiceUnavailable, "service_unavailable", "service unavailable")
	}
	if node == nil {
		return nil, routes.Error(http.StatusNotFound, "not_found", "resource not found")
	}
	return node, nil
}
