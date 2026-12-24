package day

import (
	"context"
	"errors"
	"net/http"
	"time"

	"dash/internal/infra"
	"dash/internal/store/metricdata"
	"dash/internal/store/system"
	"github.com/Ithildur/EiluneKit/http/routes"
)

type handler struct {
	metric *metricdata.Store
	system *system.Store
	loc    *time.Location
}

func Router(metric *metricdata.Store, system *system.Store, loc *time.Location) *routes.Blueprint {
	h := &handler{metric: metric, system: system, loc: loc}
	r := routes.NewBlueprint()
	dayRoute(r, h)
	return r
}

type dayRequest struct {
	ServerID int64  `query:"server_id,required" min:"1"`
	Date     string `query:"date,required"`
}

func dayRoute(r *routes.Blueprint, h *handler) {
	r.Get("/", "Fetch hourly uptime for one calendar day", h.dayHandler)
	r.Get("", "Fetch hourly uptime for one calendar day", h.dayHandler)
}

func (h *handler) dayHandler(ctx context.Context, in dayRequest) (metricdata.UptimeHours, error) {
	now := time.Now()
	id := in.ServerID
	date, dateErr := time.ParseInLocation(time.DateOnly+" 15", in.Date+" 12", h.loc)
	if dateErr == nil {
		date = metricdata.UptimeDayStart(date)
	}
	if dateErr != nil || date.Before(metricdata.UptimeStart(now, h.loc)) || date.After(now) {
		return metricdata.UptimeHours{}, routes.Error(http.StatusBadRequest, "invalid_request", "invalid request")
	}
	var denied bool
	out, err := infra.WithPGReadTimeout(ctx, func(dbCtx context.Context) (metricdata.UptimeHours, error) {
		authorized := routes.Authenticated(ctx)
		if !authorized {
			settings, err := h.system.GetSettings(dbCtx)
			if err != nil {
				return metricdata.UptimeHours{}, err
			}
			if !settings.UptimeGuestVisible {
				denied = true
				return metricdata.UptimeHours{}, nil
			}
		}
		return h.metric.FetchUptimeDay(dbCtx, id, date, now, authorized)
	})
	if denied {
		return metricdata.UptimeHours{}, routes.Error(http.StatusForbidden, "forbidden", "forbidden")
	}
	if errors.Is(err, metricdata.ErrServerNotFound) {
		return metricdata.UptimeHours{}, routes.Error(http.StatusNotFound, "not_found", "resource not found")
	}
	if err != nil {
		return metricdata.UptimeHours{}, routes.Error(http.StatusServiceUnavailable, "service_unavailable", "service unavailable")
	}
	return out, nil
}
