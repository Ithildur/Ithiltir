package traffic

import (
	"context"
	"errors"
	"net/http"

	"dash/internal/http/httperr"
	"dash/internal/infra"
	trafficstore "dash/internal/store/traffic"
	"github.com/Ithildur/EiluneKit/http/response"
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

func (h *handler) summaryHandler(w http.ResponseWriter, r *http.Request) {
	in, ok := h.readQuery(w, r, false)
	if !ok {
		return
	}

	serverName, err := infra.WithPGReadTimeout(r.Context(), func(c context.Context) (string, error) {
		return h.traffic.TrafficServerName(c, in.ServerID)
	})
	if err != nil {
		httperr.Write(w, http.StatusServiceUnavailable, "db_error", "failed to fetch traffic server")
		return
	}

	q, err := queryFromInput(in, h.location)
	if err != nil {
		httperr.TryWrite(w, httperr.ServiceUnavailable(err))
		return
	}
	q.P95Enabled, err = h.loadP95Enabled(r.Context(), in)
	if err != nil {
		httperr.TryWrite(w, httperr.ServiceUnavailable(err))
		return
	}
	summary, err := infra.WithPGReadTimeout(r.Context(), func(c context.Context) (trafficstore.TrafficSummary, error) {
		return h.traffic.TrafficSummary(c, q)
	})
	if err != nil && !errors.Is(err, trafficstore.ErrNoTrafficData) {
		httperr.Write(w, http.StatusServiceUnavailable, "db_error", "failed to fetch traffic summary")
		return
	}
	response.WriteJSON(w, http.StatusOK, summaryViewWithServerName(summary, q.DirectionMode, serverName))
}
