package traffic

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"dash/internal/config"
	"dash/internal/infra"
	"dash/internal/store/frontcache"
	trafficstore "dash/internal/store/traffic"
	"github.com/Ithildur/EiluneKit/http/routes"
)

var errTrafficServerNotFound = errors.New("traffic server not found")

type trafficSettingsView struct {
	GuestAccessMode   trafficstore.GuestAccessMode  `json:"guest_access_mode"`
	UsageMode         trafficstore.UsageMode        `json:"usage_mode"`
	CycleMode         trafficstore.BillingCycleMode `json:"cycle_mode"`
	BillingStartDay   int                           `json:"billing_start_day"`
	BillingAnchorDate string                        `json:"billing_anchor_date"`
	BillingTimezone   string                        `json:"billing_timezone"`
	DirectionMode     trafficstore.DirectionMode    `json:"direction_mode"`
}

type trafficSettingsInput struct {
	GuestAccessMode   *trafficstore.GuestAccessMode  `json:"guest_access_mode"`
	UsageMode         *trafficstore.UsageMode        `json:"usage_mode"`
	CycleMode         *trafficstore.BillingCycleMode `json:"cycle_mode"`
	BillingStartDay   *int                           `json:"billing_start_day"`
	BillingAnchorDate *string                        `json:"billing_anchor_date"`
	BillingTimezone   *string                        `json:"billing_timezone"`
	DirectionMode     *trafficstore.DirectionMode    `json:"direction_mode"`
}

type trafficQueryInput struct {
	ServerID int64
	Iface    string
	Months   int
	Period   trafficstore.TrafficPeriod
	Settings trafficstore.Settings
}

type trafficRequest struct {
	ServerID int64  `query:"server_id,required" min:"1"`
	Iface    string `query:"iface,required"`
	Months   int    `query:"months" min:"1" max:"24" default:"6"`
	Period   string `query:"period"`
}

func (h *handler) readQuery(ctx context.Context, req trafficRequest, withPeriod bool) (trafficQueryInput, error) {
	defaults, err := loadSettings(ctx, h.traffic, h.location)
	if err != nil {
		return trafficQueryInput{}, routes.Error(http.StatusServiceUnavailable, "db_error", "failed to fetch traffic settings")
	}
	in, err := parseTrafficQuery(req, withPeriod)
	if err != nil {
		return trafficQueryInput{}, routes.Error(http.StatusBadRequest, "invalid_request", "invalid request")
	}
	allowed, err := h.canReadTraffic(ctx, in.ServerID)
	if err != nil {
		return trafficQueryInput{}, trafficAccessError(err)
	}
	if !allowed {
		return trafficQueryInput{}, routes.Error(http.StatusForbidden, "forbidden", "forbidden")
	}
	in.Settings, err = infra.WithPGReadTimeout(ctx, func(c context.Context) (trafficstore.Settings, error) {
		return h.traffic.EffectiveServerSettings(c, in.ServerID, defaults)
	})
	if err != nil {
		return trafficQueryInput{}, routes.Error(http.StatusServiceUnavailable, "db_error", "failed to fetch traffic settings")
	}
	return in, nil
}

func (h *handler) canReadTraffic(ctx context.Context, serverID int64) (bool, error) {
	if routes.Authenticated(ctx) {
		exists, err := infra.WithPGReadTimeout(ctx, func(c context.Context) (bool, error) {
			return h.node.NodeExists(c, serverID)
		})
		if err != nil {
			return false, err
		}
		if !exists {
			return false, errTrafficServerNotFound
		}
		return true, nil
	}
	settings, err := infra.WithPGReadTimeout(ctx, h.traffic.GetSettings)
	if err != nil {
		return false, err
	}
	if settings.GuestAccessMode != trafficstore.GuestAccessByNode {
		return false, nil
	}
	return h.isGuestVisible(ctx, serverID)
}

func trafficAccessError(err error) error {
	if errors.Is(err, errTrafficServerNotFound) {
		return routes.Error(http.StatusNotFound, "not_found", "resource not found")
	}
	return routes.Error(http.StatusServiceUnavailable, "service_unavailable", "service unavailable")
}

func (h *handler) isGuestVisible(ctx context.Context, serverID int64) (bool, error) {
	return h.front.EnsureGuestVisible(ctx, serverID, frontcache.GuestVisibilityOptions{
		CacheTimeout: config.RedisFetchTimeout,
		BuildTimeout: config.PGReadTimeout,
	})
}

func loadSettings(ctx context.Context, st *trafficstore.Store, loc *time.Location) (trafficstore.Settings, error) {
	dbCtx, cancel := context.WithTimeout(ctx, config.PGReadTimeout)
	defer cancel()
	settings, err := st.GetSettings(dbCtx)
	if err != nil {
		return trafficstore.Settings{}, err
	}
	return trafficstore.SettingsWithTimezone(settings, loc)
}

func (h *handler) loadP95Enabled(ctx context.Context, in trafficQueryInput) (bool, error) {
	if in.Settings.UsageMode != trafficstore.UsageBilling {
		return false, nil
	}
	return infra.WithPGReadTimeout(ctx, func(c context.Context) (bool, error) {
		return h.traffic.TrafficP95Enabled(c, in.ServerID)
	})
}

func patchSettings(ctx context.Context, st *trafficstore.Store, patch trafficstore.SettingsPatch) error {
	dbCtx, cancel := context.WithTimeout(ctx, config.PGWriteTimeout)
	defer cancel()
	_, err := st.PatchSettingsAt(dbCtx, patch, time.Now())
	return err
}

func settingsViewFrom(settings trafficstore.Settings) trafficSettingsView {
	return trafficSettingsView{
		GuestAccessMode:   settings.GuestAccessMode,
		UsageMode:         settings.UsageMode,
		CycleMode:         settings.CycleMode,
		BillingStartDay:   settings.BillingStartDay,
		BillingAnchorDate: settings.BillingAnchorDate,
		BillingTimezone:   settings.BillingTimezone,
		DirectionMode:     settings.DirectionMode,
	}
}

func (in trafficSettingsInput) hasFields() bool {
	return in.GuestAccessMode != nil ||
		in.UsageMode != nil ||
		in.CycleMode != nil ||
		in.BillingStartDay != nil ||
		in.BillingAnchorDate != nil ||
		in.BillingTimezone != nil ||
		in.DirectionMode != nil
}

func (in trafficSettingsInput) hasCycleFields() bool {
	return in.CycleMode != nil ||
		in.BillingStartDay != nil ||
		in.BillingAnchorDate != nil ||
		in.BillingTimezone != nil
}

func (in trafficSettingsInput) patch() trafficstore.SettingsPatch {
	return trafficstore.SettingsPatch{
		GuestAccessMode: in.GuestAccessMode,
		UsageMode:       in.UsageMode,
		DirectionMode:   in.DirectionMode,
	}
}

func parseTrafficQuery(q trafficRequest, withPeriod bool) (trafficQueryInput, error) {
	iface, err := parseIface(q.Iface)
	if err != nil {
		return trafficQueryInput{}, err
	}
	period := trafficstore.TrafficPeriodCurrent
	if withPeriod {
		period, err = parseTrafficPeriod(q.Period)
		if err != nil {
			return trafficQueryInput{}, err
		}
	}
	return trafficQueryInput{
		ServerID: q.ServerID,
		Iface:    iface,
		Months:   q.Months,
		Period:   period,
	}, nil
}

func parseIface(raw string) (string, error) {
	iface := strings.TrimSpace(raw)
	if iface == "" {
		return "", errors.New("iface is required")
	}
	if strings.EqualFold(iface, "all") {
		return "", errors.New("invalid iface")
	}
	if utf8.RuneCountInString(iface) > 64 {
		return "", errors.New("iface exceeds 64 characters")
	}
	for _, r := range iface {
		if unicode.IsControl(r) {
			return "", errors.New("iface contains control characters")
		}
	}
	return iface, nil
}

func parseTrafficPeriod(raw string) (trafficstore.TrafficPeriod, error) {
	switch strings.TrimSpace(raw) {
	case "", string(trafficstore.TrafficPeriodCurrent):
		return trafficstore.TrafficPeriodCurrent, nil
	case string(trafficstore.TrafficPeriodPrev):
		return trafficstore.TrafficPeriodPrev, nil
	default:
		return "", errors.New("invalid period")
	}
}

func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(time.RFC3339)
}

func queryFromInput(in trafficQueryInput, loc *time.Location) (trafficstore.TrafficQuery, error) {
	cycleLoc, err := trafficstore.SettingsLocation(in.Settings, loc)
	if err != nil {
		return trafficstore.TrafficQuery{}, err
	}
	return trafficstore.TrafficQuery{
		ServerID:          in.ServerID,
		Iface:             in.Iface,
		UsageMode:         in.Settings.UsageMode,
		CycleMode:         in.Settings.CycleMode,
		BillingStartDay:   in.Settings.BillingStartDay,
		BillingAnchorDate: in.Settings.BillingAnchorDate,
		DirectionMode:     in.Settings.DirectionMode,
		Location:          cycleLoc,
		Ref:               time.Now(),
		Period:            in.Period,
	}, nil
}
