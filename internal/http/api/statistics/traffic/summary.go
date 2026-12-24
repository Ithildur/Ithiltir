package traffic

import (
	"context"
	"errors"
	"net/http"

	"dash/internal/infra"
	trafficstore "dash/internal/store/traffic"
	"github.com/Ithildur/EiluneKit/http/routes"
)

func (h *handler) summaryRoute(r *routes.Blueprint) {
	r.Get(
		"/summary",
		"Get traffic summary",
		h.summaryHandler,
		routes.Auth(routes.AuthOptional),
		routes.Use(h.optionalBearer),
	)
}

func (h *handler) summaryHandler(ctx context.Context, req trafficRequest) (summaryView, error) {
	in, err := h.readQuery(ctx, req, false)
	if err != nil {
		return summaryView{}, err
	}

	serverName, err := infra.WithPGReadTimeout(ctx, func(c context.Context) (string, error) {
		return h.traffic.TrafficServerName(c, in.ServerID)
	})
	if err != nil {
		return summaryView{}, routes.Error(http.StatusServiceUnavailable, "db_error", "failed to fetch traffic server")
	}

	q, err := queryFromInput(in, h.location)
	if err != nil {
		return summaryView{}, routes.Error(http.StatusServiceUnavailable, "service_unavailable", "service unavailable")
	}
	q.P95Enabled, err = h.loadP95Enabled(ctx, in)
	if err != nil {
		return summaryView{}, routes.Error(http.StatusServiceUnavailable, "service_unavailable", "service unavailable")
	}
	summary, err := infra.WithPGReadTimeout(ctx, func(c context.Context) (trafficstore.TrafficSummary, error) {
		return h.traffic.TrafficSummary(c, q)
	})
	if err != nil && !errors.Is(err, trafficstore.ErrNoTrafficData) {
		return summaryView{}, routes.Error(http.StatusServiceUnavailable, "db_error", "failed to fetch traffic summary")
	}
	return summaryViewWithServerName(summary, q.DirectionMode, serverName), nil
}
