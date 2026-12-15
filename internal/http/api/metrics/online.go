package metrics

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"dash/internal/config"
	"dash/internal/http/httperr"
	"dash/internal/infra"
	metricspkg "dash/internal/metrics"
	"dash/internal/store/metricdata"
	"github.com/Ithildur/EiluneKit/http/response"
	"github.com/Ithildur/EiluneKit/http/routes"
)

type onlineInput struct {
	ServerID int64
	Range    metricdata.OnlineRange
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

func (h *handler) onlineRoute(r *routes.Blueprint) {
	r.Get(
		"/online",
		"Deprecated: fetch sample-based online status",
		h.onlineHandler,
		routes.Tags("metrics"),
		routes.Auth(routes.AuthOptional),
		routes.Use(h.optionalBearer),
	)
}

func (h *handler) onlineHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Deprecation", "@1797292800") // 2026-12-15 UTC (RFC 9745)
	in, err := parseOnline(r)
	if err != nil {
		httperr.TryWrite(w, httperr.InvalidRequest(err))
		return
	}

	if !routes.Authenticated(r.Context()) {
		ok, err := h.isGuestVisible(r.Context(), in.ServerID)
		if err != nil {
			infra.WithModule("metrics").Warn(r.Context(), "guest visibility check failed", err)
			httperr.TryWrite(w, httperr.ServiceUnavailable(err))
			return
		}
		if !ok {
			httperr.TryWrite(w, httperr.Forbidden(nil))
			return
		}
	}

	dbCtx, cancel := context.WithTimeout(r.Context(), config.PGReadTimeout)
	defer cancel()
	points, step, err := h.metric.FetchOnlinePoints(dbCtx, in.ServerID, in.Range)
	cancel()
	if err != nil {
		if errors.Is(err, metricdata.ErrServerNotFound) {
			httperr.TryWrite(w, httperr.NotFound(err))
			return
		}
		httperr.TryWrite(w, httperr.ServiceUnavailable(err))
		return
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
	response.WriteJSON(w, http.StatusOK, out)
}

func parseOnline(r *http.Request) (onlineInput, error) {
	q := r.URL.Query()
	rawID := strings.TrimSpace(q.Get("server_id"))
	if rawID == "" {
		return onlineInput{}, errors.New("server_id is required")
	}
	id, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil || id <= 0 {
		return onlineInput{}, errors.New("invalid server_id")
	}
	rawRange := strings.TrimSpace(q.Get("range"))
	if rawRange == "" {
		return onlineInput{}, errors.New("range is required")
	}
	var rng metricdata.OnlineRange
	switch rawRange {
	case string(metricdata.OnlineRange24h):
		rng = metricdata.OnlineRange24h
	case string(metricdata.OnlineRange7d), "7days":
		rng = metricdata.OnlineRange7d
	default:
		return onlineInput{}, errors.New("invalid range")
	}
	return onlineInput{ServerID: id, Range: rng}, nil
}
