package traffic

import (
	"context"
	"net/http"
	"time"

	"dash/internal/http/httperr"
	"dash/internal/infra"
	trafficstore "dash/internal/store/traffic"
	"github.com/Ithildur/EiluneKit/http/response"
	"github.com/Ithildur/EiluneKit/http/routes"
)

type monthlyView struct {
	IncludesCurrent bool          `json:"includes_current"`
	Items           []summaryView `json:"items"`
}

func (h *handler) monthlyRoute(r *routes.Blueprint) {
	r.Get(
		"/monthly",
		"List monthly traffic summaries",
		h.monthlyHandler,
		routes.Auth(routes.AuthOptional),
		routes.Use(h.optionalBearer),
	)
}

func (h *handler) monthlyHandler(w http.ResponseWriter, r *http.Request) {
	in, ok := h.readQuery(w, r, true)
	if !ok {
		return
	}

	cycleLoc, err := trafficstore.SettingsLocation(in.Settings, h.location)
	if err != nil {
		httperr.TryWrite(w, httperr.ServiceUnavailable(err))
		return
	}
	q := trafficstore.TrafficMonthlyQuery{
		ServerID:          in.ServerID,
		Iface:             in.Iface,
		UsageMode:         in.Settings.UsageMode,
		CycleMode:         in.Settings.CycleMode,
		BillingStartDay:   in.Settings.BillingStartDay,
		BillingAnchorDate: in.Settings.BillingAnchorDate,
		DirectionMode:     in.Settings.DirectionMode,
		Location:          cycleLoc,
		Ref:               time.Now(),
		Months:            in.Months,
		Period:            in.Period,
	}
	q.P95Enabled, err = h.loadP95Enabled(r.Context(), in)
	if err != nil {
		httperr.TryWrite(w, httperr.ServiceUnavailable(err))
		return
	}
	items, err := infra.WithPGReadTimeout(r.Context(), func(c context.Context) ([]trafficstore.TrafficSummary, error) {
		return h.traffic.TrafficMonthly(c, q)
	})
	if err != nil {
		httperr.Write(w, http.StatusServiceUnavailable, "db_error", "failed to fetch monthly traffic")
		return
	}

	out := monthlyView{
		IncludesCurrent: in.Period == trafficstore.TrafficPeriodCurrent,
		Items:           make([]summaryView, 0, len(items)),
	}
	for _, item := range items {
		out.Items = append(out.Items, summaryViewFrom(item, q.DirectionMode))
	}
	response.WriteJSON(w, http.StatusOK, out)
}
