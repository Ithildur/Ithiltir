package node

import (
	"context"

	"dash/internal/config"
	"dash/internal/http/request"
	"dash/internal/metrics"
	"dash/internal/nodeingest"
	"github.com/Ithildur/EiluneKit/http/routes"
)

func metricsRoute(r *routes.Blueprint, h *handler) {
	r.Post("/metrics", "Push node metrics", h.metricsHandler,
		h.ingestMiddleware(config.PGWriteTimeout), routes.Tags("node"))
}

func (h *handler) metricsHandler(ctx context.Context, report metrics.NodeReport) (nodeingest.Response, error) {
	node := request.NodeFromContext(ctx)
	result, err := h.ingest.Metrics(ctx, node.Server.Secret, node.Server, report, node.ReceivedAt, node.IP)
	if err != nil {
		return nodeingest.Response{}, ingestError(ctx, err)
	}
	return result, nil
}
