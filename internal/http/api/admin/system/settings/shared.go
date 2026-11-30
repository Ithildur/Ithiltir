package settings

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"

	"dash/internal/config"
	"dash/internal/http/httperr"
	"dash/internal/http/request"
	"dash/internal/store/metricdata"
	systemstore "dash/internal/store/system"
)

type settingsView struct {
	PVEGuestVisible        bool                              `json:"pve_guest_visible"`
	PVEGuestNamesVisible   bool                              `json:"pve_guest_names_visible"`
	UptimeGuestVisible     bool                              `json:"uptime_guest_visible"`
	UptimeWarningSLA       float64                           `json:"uptime_warning_sla"`
	UptimeErrorSLA         float64                           `json:"uptime_error_sla"`
	HistoryGuestAccessMode metricdata.HistoryGuestAccessMode `json:"history_guest_access_mode"`
	DashUpdateChannel      systemstore.DashUpdateChannel     `json:"dash_update_channel"`
	DashUpdateMode         systemstore.DashUpdateMode        `json:"dash_update_mode"`
	LogoURL                string                            `json:"logo_url"`
	PageTitle              string                            `json:"page_title"`
	TopbarText             string                            `json:"topbar_text"`
}

type settingsInput struct {
	PVEGuestVisible        *bool                              `json:"pve_guest_visible"`
	PVEGuestNamesVisible   *bool                              `json:"pve_guest_names_visible"`
	UptimeGuestVisible     *bool                              `json:"uptime_guest_visible"`
	UptimeWarningSLA       *float64                           `json:"uptime_warning_sla"`
	UptimeErrorSLA         *float64                           `json:"uptime_error_sla"`
	HistoryGuestAccessMode *metricdata.HistoryGuestAccessMode `json:"history_guest_access_mode"`
	DashUpdateChannel      *systemstore.DashUpdateChannel     `json:"dash_update_channel"`
	DashUpdateMode         *systemstore.DashUpdateMode        `json:"dash_update_mode"`
	LogoURL                *string                            `json:"logo_url"`
	PageTitle              *string                            `json:"page_title"`
	TopbarText             *string                            `json:"topbar_text"`
}

func loadSettings(ctx context.Context, metric *metricdata.Store, system *systemstore.Store) (settingsView, error) {
	dbCtx, cancel := context.WithTimeout(ctx, config.PGReadTimeout)
	defer cancel()
	mode, err := metric.GetHistoryGuestAccessMode(dbCtx)
	if err != nil {
		return settingsView{}, err
	}
	settings, err := system.GetSettings(dbCtx)
	if err != nil {
		return settingsView{}, err
	}
	return settingsViewFrom(mode, settings), nil
}

func (h *handler) writeSettings(w http.ResponseWriter, r *http.Request, replace bool) {
	var in settingsInput
	if ok := request.DecodeJSONOrWriteError(w, r, &in); !ok {
		return
	}
	if !replace && in == (settingsInput{}) {
		httperr.Write(w, http.StatusBadRequest, "no_fields", "no fields to update")
		return
	}

	mode, patch, err := in.writePatch(replace)
	if err != nil {
		httperr.Write(w, http.StatusBadRequest, "invalid_fields", err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), config.PGWriteTimeout)
	defer cancel()
	if err := h.save(ctx, mode, patch); err != nil {
		if errors.Is(err, systemstore.ErrInvalidUptimeSLA) {
			httperr.Write(w, http.StatusBadRequest, "invalid_fields", err.Error())
			return
		}
		httperr.Write(w, http.StatusServiceUnavailable, "db_error", "failed to update settings")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (in settingsInput) writePatch(replace bool) (*metricdata.HistoryGuestAccessMode, systemstore.SettingsPatch, error) {
	var mode *metricdata.HistoryGuestAccessMode
	var patch systemstore.SettingsPatch
	if in.HistoryGuestAccessMode == nil {
		if replace {
			return nil, patch, errors.New("history_guest_access_mode is required")
		}
	} else {
		value, ok := metricdata.NormalizeHistoryGuestAccessMode(*in.HistoryGuestAccessMode)
		if !ok {
			return nil, patch, errors.New("invalid history_guest_access_mode")
		}
		mode = new(value)
	}
	if in.DashUpdateChannel == nil {
		if replace {
			return nil, patch, errors.New("dash_update_channel is required")
		}
	} else {
		value, ok := systemstore.ParseDashUpdateChannel(*in.DashUpdateChannel)
		if !ok {
			return nil, patch, errors.New("invalid dash_update_channel")
		}
		patch.DashUpdateChannel = new(value)
	}
	if in.DashUpdateMode == nil {
		if replace {
			return nil, patch, errors.New("dash_update_mode is required")
		}
	} else {
		value, ok := systemstore.ParseDashUpdateMode(*in.DashUpdateMode)
		if !ok {
			return nil, patch, errors.New("invalid dash_update_mode")
		}
		patch.DashUpdateMode = new(value)
	}
	if replace && (in.LogoURL == nil || in.PageTitle == nil || in.TopbarText == nil) {
		return nil, patch, errors.New("invalid site brand fields")
	}
	brand, err := in.siteBrandPatch()
	if err != nil {
		return nil, patch, errors.New("invalid site brand fields")
	}
	patch.SiteBrandPatch = brand
	patch.PVEGuestVisible = in.PVEGuestVisible
	patch.PVEGuestNamesVisible = in.PVEGuestNamesVisible
	patch.UptimeGuestVisible = in.UptimeGuestVisible
	patch.UptimeWarningSLA = in.UptimeWarningSLA
	patch.UptimeErrorSLA = in.UptimeErrorSLA
	return mode, patch, nil
}

func settingsViewFrom(
	mode metricdata.HistoryGuestAccessMode,
	settings systemstore.Settings,
) settingsView {
	return settingsView{
		PVEGuestVisible:        settings.PVEGuestVisible,
		PVEGuestNamesVisible:   settings.PVEGuestNamesVisible,
		UptimeGuestVisible:     settings.UptimeGuestVisible,
		UptimeWarningSLA:       settings.UptimeWarningSLA,
		UptimeErrorSLA:         settings.UptimeErrorSLA,
		HistoryGuestAccessMode: mode,
		DashUpdateChannel:      settings.DashUpdateChannel,
		DashUpdateMode:         settings.DashUpdateMode,
		LogoURL:                settings.LogoURL,
		PageTitle:              settings.PageTitle,
		TopbarText:             settings.TopbarText,
	}
}

func (in settingsInput) siteBrandPatch() (systemstore.SiteBrandPatch, error) {
	var patch systemstore.SiteBrandPatch
	if in.LogoURL != nil {
		value, err := normalizeLogoURL(*in.LogoURL)
		if err != nil {
			return systemstore.SiteBrandPatch{}, err
		}
		patch.LogoURL = new(value)
	}
	if in.PageTitle != nil {
		value, err := normalizePageTitle(*in.PageTitle)
		if err != nil {
			return systemstore.SiteBrandPatch{}, err
		}
		patch.PageTitle = new(value)
	}
	if in.TopbarText != nil {
		value, err := normalizeTopbarText(*in.TopbarText)
		if err != nil {
			return systemstore.SiteBrandPatch{}, err
		}
		patch.TopbarText = new(value)
	}
	return patch, nil
}

const (
	maxPageTitleRunes  = 120
	maxTopbarTextRunes = 64
	maxLogoURLBytes    = 768 * 1024
)

var errInvalidSiteBrand = errors.New("invalid site brand")

func normalizeLogoURL(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		value = systemstore.DefaultSiteLogoURL
	}
	if len(value) > maxLogoURLBytes || !validLogoURL(value) {
		return "", errInvalidSiteBrand
	}
	return value, nil
}

func normalizePageTitle(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		value = systemstore.DefaultSitePageTitle
	}
	if utf8.RuneCountInString(value) > maxPageTitleRunes {
		return "", errInvalidSiteBrand
	}
	return value, nil
}

func normalizeTopbarText(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		value = systemstore.DefaultSiteTopbarText
	}
	if utf8.RuneCountInString(value) > maxTopbarTextRunes {
		return "", errInvalidSiteBrand
	}
	return value, nil
}

func validLogoURL(value string) bool {
	if value == systemstore.DefaultSiteLogoURL {
		return true
	}
	if strings.HasPrefix(value, "/") {
		if strings.HasPrefix(value, "//") || strings.ContainsAny(value, "\\\r\n\t") {
			return false
		}
		parsed, err := url.ParseRequestURI(value)
		return err == nil && parsed.Host == "" && !parsed.IsAbs()
	}

	parsed, err := url.ParseRequestURI(value)
	if err == nil && parsed.Scheme == "https" {
		return parsed.Hostname() != "" && parsed.User == nil
	}

	media, payload, ok := strings.Cut(value, ",")
	if !ok {
		return false
	}
	switch strings.ToLower(media) {
	case "data:image/svg+xml;base64",
		"data:image/png;base64",
		"data:image/jpeg;base64",
		"data:image/gif;base64",
		"data:image/webp;base64",
		"data:image/ico;base64",
		"data:image/x-icon;base64",
		"data:image/vnd.microsoft.icon;base64":
		_, err := base64.StdEncoding.Strict().DecodeString(payload)
		return err == nil
	default:
		return false
	}
}
