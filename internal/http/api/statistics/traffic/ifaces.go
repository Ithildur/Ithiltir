package traffic

import (
	"context"
	"net/http"

	"dash/internal/infra"
	trafficstore "dash/internal/store/traffic"
	"github.com/Ithildur/EiluneKit/http/routes"
)

type ifaceView struct {
	Name string `json:"name"`
}

type ifacesRequest struct {
	ServerID int64 `query:"server_id,required" min:"1"`
}

func (h *handler) ifacesRoute(r *routes.Blueprint) {
	r.Get(
		"/ifaces",
		"List traffic interfaces",
		h.ifacesHandler,
		routes.Auth(routes.AuthOptional),
		routes.Use(h.optionalBearer),
	)
}

func (h *handler) ifacesHandler(ctx context.Context, in ifacesRequest) ([]ifaceView, error) {
	serverID := in.ServerID
	allowed, err := h.canReadTraffic(ctx, serverID)
	if err != nil {
		return nil, trafficAccessError(err)
	}
	if !allowed {
		return nil, routes.Error(http.StatusForbidden, "forbidden", "forbidden")
	}

	items, err := infra.WithPGReadTimeout(ctx, func(c context.Context) ([]trafficstore.TrafficIface, error) {
		return h.traffic.ListTrafficIfaces(c, serverID)
	})
	if err != nil {
		return nil, routes.Error(http.StatusServiceUnavailable, "db_error", "failed to fetch traffic interfaces")
	}
	out := make([]ifaceView, 0, len(items))
	for _, item := range items {
		out = append(out, ifaceView{Name: item.Name})
	}
	return out, nil
}
