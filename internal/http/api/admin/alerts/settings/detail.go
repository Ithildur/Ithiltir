package settings

import (
	"context"
	"net/http"
	"time"

	"dash/internal/infra"
	alertstore "dash/internal/store/alert"
	"github.com/Ithildur/EiluneKit/http/routes"
)

type settingsView struct {
	Enabled    bool    `json:"enabled"`
	ChannelIDs []int64 `json:"channel_ids"`
	CreatedAt  string  `json:"created_at"`
	UpdatedAt  string  `json:"updated_at"`
}

func detailRoute(r *routes.Blueprint, h *handler) {
	r.Get(
		"/",
		"Get alert settings",
		h.detailHandler,
	)
	r.Get(
		"",
		"Get alert settings",
		h.detailHandler,
	)
}

func (h *handler) detailHandler(ctx context.Context, _ struct{}) (settingsView, error) {
	item, err := infra.WithPGReadTimeout(ctx, h.store.GetSettings)
	if err != nil {
		return settingsView{}, routes.Error(http.StatusServiceUnavailable, "db_error", "failed to fetch settings")
	}

	ids, err := alertstore.DecodeChannelIDs(item.ChannelIDs)
	if err != nil {
		return settingsView{}, routes.Error(http.StatusServiceUnavailable, "db_error", "failed to parse settings")
	}

	return settingsView{
		Enabled:    item.Enabled,
		ChannelIDs: ids,
		CreatedAt:  item.CreatedAt.Format(time.RFC3339),
		UpdatedAt:  item.UpdatedAt.Format(time.RFC3339),
	}, nil
}
