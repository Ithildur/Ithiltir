package groups

import (
	"context"
	"net/http"

	"dash/internal/infra"
	nodestore "dash/internal/store/node"
	"github.com/Ithildur/EiluneKit/http/routes"
)

func listRoute(r *routes.Blueprint, h *handler) {
	r.Get(
		"/",
		"List groups",
		h.listHandler,
	)
	r.Get(
		"",
		"List groups",
		h.listHandler,
	)
}

func (h *handler) listHandler(ctx context.Context, _ struct{}) ([]nodestore.GroupItem, error) {
	groups, err := infra.WithPGReadTimeout(ctx, h.store.GroupsWithCounts)
	if err != nil {
		return nil, routes.Error(http.StatusServiceUnavailable, "db_error", "failed to fetch groups")
	}

	if groups == nil {
		groups = make([]nodestore.GroupItem, 0)
	}

	return groups, nil
}
