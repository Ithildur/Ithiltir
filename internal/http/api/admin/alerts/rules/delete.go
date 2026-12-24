package rules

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
		"Delete alert rule",
		h.deleteHandler,
	)
}

func (h *handler) deleteHandler(ctx context.Context, in request.IDPath) (struct{}, error) {
	dbCtx, cancel := context.WithTimeout(ctx, config.PGWriteTimeout)
	defer cancel()
	err := h.store.DeleteRule(dbCtx, in.ID)
	cancel()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return struct{}{}, routes.Error(http.StatusNotFound, "not_found", "rule not found")
		}
		return struct{}{}, routes.Error(http.StatusServiceUnavailable, "db_error", "failed to delete rule")
	}

	return struct{}{}, nil
}
