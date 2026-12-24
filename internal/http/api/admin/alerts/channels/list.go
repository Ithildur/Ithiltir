package channels

import (
	"context"
	"net/http"

	"dash/internal/infra"
	"github.com/Ithildur/EiluneKit/http/routes"
)

func listRoute(r *routes.Blueprint, h *handler) {
	r.Get(
		"/",
		"List alert channels",
		h.listHandler,
	)
	r.Get(
		"",
		"List alert channels",
		h.listHandler,
	)
}

func (h *handler) listHandler(ctx context.Context, _ struct{}) ([]channelView, error) {
	items, err := infra.WithPGReadTimeout(ctx, h.store.ListChannelDeliveries)
	if err != nil {
		return nil, routes.Error(http.StatusServiceUnavailable, "db_error", "failed to fetch channels")
	}

	out := make([]channelView, 0, len(items))
	for _, item := range items {
		out = append(out, viewFromDelivery(item))
	}

	return out, nil
}
