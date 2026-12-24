package channels

import (
	"context"
	"errors"
	"net/http"

	"dash/internal/config"
	"dash/internal/http/request"
	"github.com/Ithildur/EiluneKit/http/routes"

	"gorm.io/gorm"
)

func deleteRoute(r *routes.Blueprint, h *handler) {
	r.Delete(
		"/{id}",
		"Delete alert channel",
		h.deleteHandler,
	)
}

func (h *handler) deleteHandler(ctx context.Context, in request.IDPath) (struct{}, error) {
	dbCtx, cancel := context.WithTimeout(ctx, config.PGWriteTimeout)
	defer cancel()
	err := h.store.DeleteChannel(dbCtx, in.ID)
	cancel()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return struct{}{}, routes.Error(http.StatusNotFound, "not_found", "channel not found")
		}
		return struct{}{}, routes.Error(http.StatusServiceUnavailable, "db_error", "failed to delete channel")
	}

	return struct{}{}, nil
}
