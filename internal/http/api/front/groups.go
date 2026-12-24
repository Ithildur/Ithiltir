package front

import (
	"context"
	"net/http"

	"dash/internal/config"
	nodestore "dash/internal/store/node"
	"github.com/Ithildur/EiluneKit/http/routes"
)

func (h *handler) groupsRoute(r *routes.Blueprint) {
	r.Get(
		"/groups",
		"List front group nodes",
		h.groupsHandler,
		routes.Tags("front"),
		routes.Auth(routes.AuthOptional),
		routes.Use(h.optionalBearer),
	)
}

func (h *handler) groupsHandler(ctx context.Context, _ struct{}) ([]nodestore.GroupNodes, error) {
	authorized := routes.Authenticated(ctx)
	groups, err := h.loadGroups(ctx, !authorized)
	if err != nil {
		return nil, routes.Error(http.StatusServiceUnavailable, "service_unavailable", "service unavailable")
	}

	if groups == nil {
		groups = make([]nodestore.GroupNodes, 0)
	}

	return groups, nil
}

func (h *handler) loadGroups(ctx context.Context, guestVisibleOnly bool) ([]nodestore.GroupNodes, error) {
	dbCtx, cancel := context.WithTimeout(ctx, config.PGReadTimeout)
	defer cancel()
	return h.node.GroupNodes(dbCtx, guestVisibleOnly)
}
