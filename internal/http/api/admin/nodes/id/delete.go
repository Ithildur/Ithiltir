package nodeid

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"dash/internal/config"
	"dash/internal/http/request"
	"dash/internal/infra"
	nodestore "dash/internal/store/node"
	"github.com/Ithildur/EiluneKit/http/routes"

	"gorm.io/gorm"
)

func deleteRoute(r *routes.Blueprint, h *handler) {
	r.Delete(
		"/",
		"Delete node",
		h.deleteHandler,
	)
	r.Delete(
		"",
		"Delete node",
		h.deleteHandler,
	)
}

func (h *handler) deleteHandler(ctx context.Context, in request.IDPath) (struct{}, error) {
	id := in.ID
	dbCtx, cancel := context.WithTimeout(ctx, config.PGWriteTimeout)
	defer cancel()
	err := h.store.DeleteNode(dbCtx, id)
	cancel()
	if err != nil {
		if errors.Is(err, nodestore.ErrFrontCacheUpdate) {
			infra.WithModule("admin.nodes").Error(ctx, "front cache sync failed after delete", err,
				slog.Int64("node_id", id),
			)
			return struct{}{}, routes.Error(http.StatusServiceUnavailable, "redis_cache_error", "sync failed")
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return struct{}{}, routes.Error(http.StatusNotFound, "not_found", "node not found")
		}
		return struct{}{}, routes.Error(http.StatusServiceUnavailable, "db_error", "failed to delete node")
	}

	return struct{}{}, nil
}
