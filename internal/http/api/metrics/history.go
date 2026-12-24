package metrics

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"dash/internal/config"
	"dash/internal/infra"
	metricspkg "dash/internal/metrics"
	"dash/internal/store/frontcache"
	"dash/internal/store/metricdata"
	nodestore "dash/internal/store/node"
	"github.com/Ithildur/EiluneKit/http/routes"
)

type handler struct {
	metric         *metricdata.Store
	front          *frontcache.Store
	node           *nodestore.Store
	optionalBearer routes.Middleware
}

func newHandler(metric *metricdata.Store, front *frontcache.Store, node *nodestore.Store, optionalBearer routes.Middleware) *handler {
	return &handler{metric: metric, front: front, node: node, optionalBearer: optionalBearer}
}

type rangeSpec struct {
	Duration   time.Duration
	Step       time.Duration
	Resolution metricdata.HistoryResolution
}

type historyView struct {
	ServerID    int64          `json:"server_id"`
	Metric      string         `json:"metric"`
	Range       string         `json:"range"`
	Aggregation string         `json:"agg"`
	StepSec     int            `json:"step_sec"`
	Points      []historyPoint `json:"points"`
}

type historyPoint struct {
	TS    string   `json:"ts"`
	Value *float64 `json:"value"`
}

type historyRequest struct {
	ServerID    int64                         `query:"server_id,required" min:"1"`
	Metric      string                        `query:"metric,required"`
	Range       string                        `query:"range,required"`
	Aggregation metricdata.HistoryAggregation `query:"agg"`
	Device      string                        `query:"device"`
}

func (h *handler) historyRoute(r *routes.Blueprint) {
	r.Get(
		"/history",
		"Fetch metrics history",
		h.historyHandler,
		routes.Tags("metrics"),
		routes.Auth(routes.AuthOptional),
		routes.Use(h.optionalBearer),
	)
}

func (h *handler) historyHandler(ctx context.Context, in historyRequest) (historyView, error) {
	spec, ok := in.normalize()
	if !ok {
		return historyView{}, routes.Error(http.StatusBadRequest, "invalid_request", "invalid request")
	}
	allowed, err := h.canReadHistory(ctx, in.ServerID)
	if err != nil {
		if errors.Is(err, metricdata.ErrServerNotFound) {
			return historyView{}, routes.Error(http.StatusNotFound, "not_found", "resource not found")
		}
		return historyView{}, routes.Error(http.StatusServiceUnavailable, "service_unavailable", "service unavailable")
	}
	if !allowed {
		return historyView{}, routes.Error(http.StatusForbidden, "forbidden", "forbidden")
	}

	now := time.Now().UTC()
	since := now.Add(-spec.Duration)
	points, err := infra.WithPGReadTimeout(ctx, func(dbCtx context.Context) ([]metricdata.HistoryPoint, error) {
		return h.metric.FetchHistory(dbCtx, metricdata.HistoryQuery{
			ServerID:    in.ServerID,
			Metric:      in.Metric,
			Aggregation: in.Aggregation,
			Device:      in.Device,
			Step:        spec.Step,
			Since:       since,
			Until:       now,
			Resolution:  spec.Resolution,
		})
	})
	if err != nil {
		return historyView{}, routes.Error(http.StatusServiceUnavailable, "service_unavailable", "service unavailable")
	}

	out := historyView{
		ServerID:    in.ServerID,
		Metric:      in.Metric,
		Range:       in.Range,
		Aggregation: string(in.Aggregation),
		StepSec:     int(spec.Step.Seconds()),
		Points:      make([]historyPoint, 0, len(points)),
	}
	for _, p := range points {
		out.Points = append(out.Points, historyPoint{
			TS:    metricspkg.FormatTimestamp(p.TS),
			Value: p.Value,
		})
	}
	return out, nil
}

func (h *handler) canReadHistory(ctx context.Context, serverID int64) (bool, error) {
	if routes.Authenticated(ctx) {
		exists, err := infra.WithPGReadTimeout(ctx, func(c context.Context) (bool, error) {
			return h.node.NodeExists(c, serverID)
		})
		if err != nil {
			return false, err
		}
		if !exists {
			return false, metricdata.ErrServerNotFound
		}
		return true, nil
	}
	mode, err := infra.WithPGReadTimeout(ctx, h.metric.GetHistoryGuestAccessMode)
	if err != nil {
		return false, err
	}
	if mode != metricdata.HistoryGuestAccessByNode {
		return false, nil
	}
	return h.isGuestVisible(ctx, serverID)
}

func (h *handler) isGuestVisible(ctx context.Context, serverID int64) (bool, error) {
	return h.front.EnsureGuestVisible(ctx, serverID, frontcache.GuestVisibilityOptions{
		CacheTimeout: config.RedisFetchTimeout,
		BuildTimeout: config.PGReadTimeout,
	})
}

func (in *historyRequest) normalize() (rangeSpec, bool) {
	in.Metric = strings.TrimSpace(in.Metric)
	in.Device = strings.TrimSpace(in.Device)
	in.Range = strings.TrimSpace(in.Range)
	if !metricdata.HasHistory(in.Metric) || (metricdata.HistoryNeedsDevice(in.Metric) && in.Device == "") {
		return rangeSpec{}, false
	}

	in.Aggregation = metricdata.HistoryAggregation(strings.TrimSpace(string(in.Aggregation)))
	switch in.Aggregation {
	case "":
		in.Aggregation = metricdata.HistoryAggregationAvg
	case metricdata.HistoryAggregationAvg, metricdata.HistoryAggregationMax, metricdata.HistoryAggregationMin, metricdata.HistoryAggregationLast:
	default:
		return rangeSpec{}, false
	}
	spec, ok := rangeSpecs[in.Range]
	return spec, ok
}

var rangeSpecs = map[string]rangeSpec{
	"30m": {Duration: 30 * time.Minute, Step: 3 * time.Second},
	"1h":  {Duration: time.Hour, Step: 6 * time.Second},
	"12h": {Duration: 12 * time.Hour, Step: 60 * time.Second},
	"24h": {Duration: 24 * time.Hour, Step: 120 * time.Second},
	"1w":  {Duration: 7 * 24 * time.Hour, Step: 15 * time.Minute, Resolution: metricdata.HistoryResolution15m},
	"15d": {Duration: 15 * 24 * time.Hour, Step: 30 * time.Minute, Resolution: metricdata.HistoryResolution15m},
	"30d": {Duration: 30 * 24 * time.Hour, Step: time.Hour, Resolution: metricdata.HistoryResolution1h},
}
