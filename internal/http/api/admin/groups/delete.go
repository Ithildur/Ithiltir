package groups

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
		"Delete group",
		h.deleteHandler,
	)
}

func (h *handler) deleteHandler(ctx context.Context, in request.IDPath) (struct{}, error) {
	id := in.ID
	if id == 1 {
		return struct{}{}, routes.Error(http.StatusConflict, "default_group_not_deletable", "默认分组无法删除")
	}

	dbCtx, cancel := context.WithTimeout(ctx, config.PGWriteTimeout)
	defer cancel()
	err := h.store.DeleteGroup(dbCtx, id)
	cancel()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return struct{}{}, routes.Error(http.StatusNotFound, "not_found", "group not found")
		}
		return struct{}{}, routes.Error(http.StatusServiceUnavailable, "db_error", "failed to delete group")
	}

	return struct{}{}, nil
}
