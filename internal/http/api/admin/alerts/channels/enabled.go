package channels

import (
	"context"
	"errors"
	"net/http"

	"dash/internal/config"
	"github.com/Ithildur/EiluneKit/http/routes"

	"gorm.io/gorm"
)

type enabledInput struct {
	ID      int64 `path:"id" min:"1"`
	Enabled *bool `json:"enabled"`
}

func enabledRoute(r *routes.Blueprint, h *handler) {
	r.Put(
		"/{id}/enabled",
		"Update alert channel enabled status",
		h.enabledHandler,
	)
}

func (h *handler) enabledHandler(ctx context.Context, in enabledInput) (struct{}, error) {
	if in.Enabled == nil {
		return struct{}{}, routes.Error(http.StatusBadRequest, "invalid_fields", "enabled is required")
	}

	dbCtx, cancel := context.WithTimeout(ctx, config.PGWriteTimeout)
	defer cancel()
	err := h.store.SetChannelEnabled(dbCtx, in.ID, *in.Enabled)
	cancel()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return struct{}{}, routes.Error(http.StatusNotFound, "not_found", "channel not found")
		}
		return struct{}{}, routes.Error(http.StatusServiceUnavailable, "db_error", "failed to update channel")
	}

	return struct{}{}, nil
}
