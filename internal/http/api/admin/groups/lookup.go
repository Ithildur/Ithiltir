package groups

import (
	"context"
	"net/http"

	"dash/internal/infra"
	"github.com/Ithildur/EiluneKit/http/routes"
)

func lookupRoute(r *routes.Blueprint, h *handler) {
	r.Get(
		"/map",
		"Get group lookup",
		h.lookupHandler,
	)
}

func (h *handler) lookupHandler(ctx context.Context, _ struct{}) (map[int64]string, error) {
	groupLookup, err := infra.WithPGReadTimeout(ctx, h.store.GroupLookup)
	if err != nil {
		return nil, routes.Error(http.StatusServiceUnavailable, "db_error", "failed to fetch group map")
	}

	if groupLookup == nil {
		groupLookup = make(map[int64]string)
	}

	return groupLookup, nil
}
