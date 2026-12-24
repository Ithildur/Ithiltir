package traffic

import (
	"context"
	"errors"
	"net/http"

	"dash/internal/http/request"
	"dash/internal/infra"
	nodestore "dash/internal/store/node"
	trafficjob "dash/internal/traffic"
	"github.com/Ithildur/EiluneKit/http/routes"
)

type handler struct {
	node   *nodestore.Store
	runner *trafficjob.RebuildRunner
}

// Router returns admin/nodes/{id}/traffic routes.
func Router(node *nodestore.Store, runner *trafficjob.RebuildRunner) *routes.Blueprint {
	h := &handler{
		node:   node,
		runner: runner,
	}
	r := routes.NewBlueprint(routes.DefaultTags("admin", "nodes"))
	rebuildRoute(r, h)
	return r
}

func rebuildRoute(r *routes.Blueprint, h *handler) {
	r.Post(
		"/rebuild",
		"Rebuild node traffic",
		h.rebuildHandler,
		routes.SuccessStatus(http.StatusAccepted),
	)
}

func (h *handler) rebuildHandler(ctx context.Context, in request.IDPath) (trafficjob.RebuildState, error) {
	id := in.ID
	exists, err := infra.WithPGReadTimeout(ctx, func(c context.Context) (bool, error) {
		return h.node.NodeExists(c, id)
	})
	if err != nil {
		return trafficjob.RebuildState{}, routes.Error(http.StatusServiceUnavailable, "db_error", "failed to fetch node")
	}
	if !exists {
		return trafficjob.RebuildState{}, routes.Error(http.StatusNotFound, "not_found", "node not found")
	}

	view, err := h.runner.Start(id)
	if errors.Is(err, trafficjob.ErrRebuildRunning) {
		return trafficjob.RebuildState{}, routes.Error(http.StatusConflict, "traffic_rebuild_running", "traffic rebuild is already running")
	}
	if errors.Is(err, trafficjob.ErrRebuildRequiresBilling) {
		return trafficjob.RebuildState{}, routes.Error(http.StatusConflict, "traffic_rebuild_requires_billing", "traffic rebuild requires billing mode")
	}
	if err != nil {
		return trafficjob.RebuildState{}, routes.Error(http.StatusServiceUnavailable, "traffic_rebuild_unavailable", "traffic rebuild is unavailable")
	}
	return view, nil
}
