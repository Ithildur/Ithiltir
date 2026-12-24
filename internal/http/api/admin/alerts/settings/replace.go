package settings

import (
	"context"
	"errors"
	"net/http"

	"dash/internal/config"
	alertstore "dash/internal/store/alert"
	"github.com/Ithildur/EiluneKit/http/routes"
)

type replaceInput struct {
	Enabled    *bool    `json:"enabled"`
	ChannelIDs *[]int64 `json:"channel_ids"`
}

func replaceRoute(r *routes.Blueprint, h *handler) {
	r.Put(
		"/",
		"Replace alert settings",
		h.replaceHandler,
	)
	r.Put(
		"",
		"Replace alert settings",
		h.replaceHandler,
	)
}

func (h *handler) replaceHandler(ctx context.Context, in replaceInput) (struct{}, error) {
	if in.Enabled == nil || in.ChannelIDs == nil {
		return struct{}{}, routes.Error(http.StatusBadRequest, "invalid_fields", "enabled and channel_ids are required")
	}

	ids, err := normalizeIDs(*in.ChannelIDs)
	if err != nil {
		return struct{}{}, routes.Error(http.StatusBadRequest, "invalid_fields", err.Error())
	}

	if err := saveSettings(ctx, h.store, *in.Enabled, ids); err != nil {
		if errors.Is(err, alertstore.ErrUnknownChannel) {
			return struct{}{}, routes.Error(http.StatusBadRequest, "invalid_fields", "channel_ids contains unknown channel")
		}
		return struct{}{}, routes.Error(http.StatusServiceUnavailable, "db_error", "failed to update settings")
	}

	return struct{}{}, nil
}

func saveSettings(ctx context.Context, st *alertstore.Store, enabled bool, ids []int64) error {
	dbCtx, cancel := context.WithTimeout(ctx, config.PGWriteTimeout)
	defer cancel()
	return st.ReplaceSettings(dbCtx, enabled, ids)
}

func normalizeIDs(ids []int64) ([]int64, error) {
	if len(ids) > 100 {
		return nil, errors.New("channel_ids must contain at most 100 values")
	}
	out := make([]int64, 0, len(ids))
	seen := make(map[int64]struct{}, len(ids))
	for _, id := range ids {
		if id <= 0 {
			return nil, errors.New("channel_ids cannot contain non-positive values")
		}
		if _, ok := seen[id]; ok {
			return nil, errors.New("channel_ids cannot contain duplicate values")
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out, nil
}
