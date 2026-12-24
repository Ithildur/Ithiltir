package capabilities

import (
	"context"

	"github.com/Ithildur/EiluneKit/http/routes"

	"dash/internal/http/request"
	"dash/internal/nodesession"
	nodestore "dash/internal/store/node"
)

type handler struct {
	node     *nodestore.Store
	sessions *nodesession.Hub
}

func Router(node *nodestore.Store, sessions *nodesession.Hub) *routes.Blueprint {
	h := &handler{node: node, sessions: sessions}
	r := routes.NewBlueprint()
	capabilitiesRoute(r, h)
	return r
}

func capabilitiesRoute(r *routes.Blueprint, h *handler) {
	r.Get("", "Get node VM query capabilities", h.capabilitiesHandler)
}

func (h *handler) capabilitiesHandler(ctx context.Context, in request.IDPath) (nodesession.Capabilities, error) {
	id := in.ID
	exists, err := h.node.NodeExists(ctx, id)
	if err != nil {
		return nodesession.Capabilities{}, routes.Error(503, "virt_unavailable", "VM query unavailable")
	}
	if !exists {
		return nodesession.Capabilities{}, routes.Error(404, "not_found", "node not found")
	}
	caps := h.sessions.Capabilities(ctx, id)
	return caps, nil
}
