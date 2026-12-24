package metrics

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"dash/internal/config"
	"dash/internal/infra"
	metricspkg "dash/internal/metrics"
	"dash/internal/store/metricdata"
	"github.com/Ithildur/EiluneKit/http/routes"
)

type onlineInput struct {
	ServerID int64                  `query:"server_id,required" min:"1"`
	Range    metricdata.OnlineRange `query:"range,required"`
}

type onlineView struct {
	ServerID int64         `json:"server_id"`
	Range    string        `json:"range"`
	StepSec  int           `json:"step_sec"`
	Points   []onlinePoint `json:"points"`
}

type onlinePoint struct {
	TS     string  `json:"ts"`
	Status int     `json:"status"`
	Rate   float64 `json:"rate"`
}

func deprecationHeader(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Deprecation", "@1797292800") // 2026-12-15 UTC (RFC 9745)
		next.ServeHTTP(w, r)
	})
}

func (h *handler) onlineRoute(r *routes.Blueprint) {
	r.Get(
		"/online",
		"Deprecated: fetch sample-based online status",
		h.onlineHandler,
		routes.Tags("metrics"),
		routes.Auth(routes.AuthOptional),
		routes.Use(h.optionalBearer, deprecationHeader),
	)
}

func (h *handler) onlineHandler(ctx context.Context, in onlineInput) (onlineView, error) {
	in.Range = metricdata.OnlineRange(strings.TrimSpace(string(in.Range)))
	if in.Range == "7days" {
		in.Range = metricdata.OnlineRange7d
	}
	if in.Range != metricdata.OnlineRange24h && in.Range != metricdata.OnlineRange7d {
		return onlineView{}, routes.Error(http.StatusBadRequest, "invalid_request", "invalid request")
	}

	if !routes.Authenticated(ctx) {
		ok, err := h.isGuestVisible(ctx, in.ServerID)
		if err != nil {
			infra.WithModule("metrics").Warn(ctx, "guest visibility check failed", err)
			return onlineView{}, routes.Error(http.StatusServiceUnavailable, "service_unavailable", "service unavailable")
		}
		if !ok {
			return onlineView{}, routes.Error(http.StatusForbidden, "forbidden", "forbidden")
		}
	}

	dbCtx, cancel := context.WithTimeout(ctx, config.PGReadTimeout)
	defer cancel()
	points, step, err := h.metric.FetchOnlinePoints(dbCtx, in.ServerID, in.Range)
	cancel()
	if err != nil {
		if errors.Is(err, metricdata.ErrServerNotFound) {
			return onlineView{}, routes.Error(http.StatusNotFound, "not_found", "resource not found")
		}
		return onlineView{}, routes.Error(http.StatusServiceUnavailable, "service_unavailable", "service unavailable")
	}

	out := onlineView{
		ServerID: in.ServerID,
		Range:    string(in.Range),
		StepSec:  int(step.Seconds()),
		Points:   make([]onlinePoint, 0, len(points)),
	}
	for _, p := range points {
		out.Points = append(out.Points, onlinePoint{
			TS:     metricspkg.FormatTimestamp(p.TS),
			Status: p.Status,
			Rate:   p.Rate,
		})
	}
	return out, nil
}
