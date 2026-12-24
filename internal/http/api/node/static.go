package node

import (
	"context"
	"net/http"

	"dash/internal/http/request"
	"dash/internal/metrics"
	"github.com/Ithildur/EiluneKit/http/routes"
)

func staticRoute(r *routes.Blueprint, h *handler) {
	r.Post("/static", "Push node static metrics", h.staticHandler,
		h.ingestMiddleware(0), routes.Tags("node"), routes.SuccessStatus(http.StatusOK))
}

func (h *handler) staticHandler(ctx context.Context, snapshot metrics.StaticMetrics) (struct{}, error) {
	node := request.NodeFromContext(ctx)
	if err := h.ingest.Static(ctx, node.Server.Secret, node.Server.ID, snapshot, node.IP); err != nil {
		return struct{}{}, ingestError(ctx, err)
	}
	return struct{}{}, nil
}
