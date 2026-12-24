package uptime

import (
	"context"
	"net/http"
	"time"

	"dash/internal/infra"
	"dash/internal/store/metricdata"
	"github.com/Ithildur/EiluneKit/http/routes"
)

type dailyView struct {
	Enabled     bool                    `json:"enabled"`
	Timezone    string                  `json:"timezone"`
	GeneratedAt time.Time               `json:"generated_at"`
	WarningSLA  float64                 `json:"warning_sla"`
	ErrorSLA    float64                 `json:"error_sla"`
	Nodes       []metricdata.NodeUptime `json:"nodes"`
}

func dailyRoute(r *routes.Blueprint, h *handler) {
	r.Get("/", "Fetch 45 days of node uptime", h.dailyHandler)
	r.Get("", "Fetch 45 days of node uptime", h.dailyHandler)
}

func (h *handler) dailyHandler(ctx context.Context, _ struct{}) (dailyView, error) {
	out, err := infra.WithPGReadTimeout(ctx, func(dbCtx context.Context) (dailyView, error) {
		settings, err := h.system.GetSettings(dbCtx)
		view := dailyView{Nodes: make([]metricdata.NodeUptime, 0), Timezone: h.loc.String(), GeneratedAt: time.Now()}
		if err != nil {
			return view, err
		}
		authorized := routes.Authenticated(ctx)
		view.Enabled = authorized || settings.UptimeGuestVisible
		view.WarningSLA, view.ErrorSLA = settings.UptimeWarningSLA, settings.UptimeErrorSLA
		if view.Enabled {
			view.Nodes, err = h.metric.FetchUptime(dbCtx, view.GeneratedAt, h.loc, authorized)
		}
		return view, err
	})
	if err != nil {
		return dailyView{}, routes.Error(http.StatusServiceUnavailable, "service_unavailable", "service unavailable")
	}
	return out, nil
}
