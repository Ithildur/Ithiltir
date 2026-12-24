package node

import (
	"context"

	"dash/internal/nodeingest"
	"github.com/Ithildur/EiluneKit/http/routes"
)

func identityRoute(r *routes.Blueprint, h *handler) {
	r.Post("/identity", "Get node server identity", h.identityHandler,
		h.ingestMiddleware(0), routes.Tags("node"))
}

func (h *handler) identityHandler(ctx context.Context, _ struct{}) (nodeingest.Identity, error) {
	identity, err := h.ingest.Identity(ctx)
	if err != nil {
		return nodeingest.Identity{}, ingestError(ctx, err)
	}
	return identity, nil
}
