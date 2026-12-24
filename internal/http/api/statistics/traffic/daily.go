package traffic

import (
	"context"
	"errors"
	"net/http"

	"dash/internal/infra"
	trafficstore "dash/internal/store/traffic"
	"github.com/Ithildur/EiluneKit/http/routes"
)

type dailyView struct {
	Items []dailyItemView `json:"items"`
}

type dailyItemView struct {
	ServerID      int64                      `json:"server_id"`
	Iface         string                     `json:"iface"`
	UsageMode     trafficstore.UsageMode     `json:"usage_mode"`
	DirectionMode trafficstore.DirectionMode `json:"direction_mode"`
	Start         string                     `json:"start"`
	End           string                     `json:"end"`
	Stats         statView                   `json:"stats"`
}

func (h *handler) dailyRoute(r *routes.Blueprint) {
	r.Get(
		"/daily",
		"List daily traffic summaries",
		h.dailyHandler,
		routes.Auth(routes.AuthOptional),
		routes.Use(h.optionalBearer),
	)
}

func (h *handler) dailyHandler(ctx context.Context, req trafficRequest) (dailyView, error) {
	in, err := h.readQuery(ctx, req, true)
	if err != nil {
		return dailyView{}, err
	}

	q, err := queryFromInput(in, h.location)
	if err != nil {
		return dailyView{}, routes.Error(http.StatusServiceUnavailable, "service_unavailable", "service unavailable")
	}
	q.P95Enabled, err = h.loadP95Enabled(ctx, in)
	if err != nil {
		return dailyView{}, routes.Error(http.StatusServiceUnavailable, "service_unavailable", "service unavailable")
	}
	items, err := infra.WithPGReadTimeout(ctx, func(c context.Context) ([]trafficstore.TrafficDaily, error) {
		return h.traffic.TrafficDaily(c, q)
	})
	if errors.Is(err, trafficstore.ErrTrafficDailyUnsupported) {
		return dailyView{}, routes.Error(http.StatusConflict, "traffic_daily_requires_billing", "daily traffic requires billing mode")
	}
	if err != nil && !errors.Is(err, trafficstore.ErrNoTrafficData) {
		return dailyView{}, routes.Error(http.StatusServiceUnavailable, "db_error", "failed to fetch daily traffic")
	}

	out := dailyView{Items: make([]dailyItemView, 0, len(items))}
	for _, item := range items {
		out.Items = append(out.Items, dailyItemViewFrom(item, q.DirectionMode))
	}
	return out, nil
}

func dailyItemViewFrom(item trafficstore.TrafficDaily, direction trafficstore.DirectionMode) dailyItemView {
	return dailyItemView{
		ServerID:      item.ServerID,
		Iface:         item.Iface,
		UsageMode:     item.UsageMode,
		DirectionMode: direction,
		Start:         formatTime(item.Start),
		End:           formatTime(item.End),
		Stats:         statViewFrom(item.Stat),
	}
}
