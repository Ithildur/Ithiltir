package groups

import (
	"context"
	"errors"
	"net/http"

	"dash/internal/config"
	"github.com/Ithildur/EiluneKit/http/routes"

	"gorm.io/gorm"
)

type updateInput struct {
	ID     int64   `path:"id" min:"1"`
	Name   *string `json:"name"`
	Remark *string `json:"remark"`
}

func updateRoute(r *routes.Blueprint, h *handler) {
	r.Patch(
		"/{id}",
		"Update group",
		h.updateHandler,
	)
}

func (h *handler) updateHandler(ctx context.Context, in updateInput) (struct{}, error) {
	updates, hasUpdates, validationErr := updatesFromInput(in)
	if validationErr != nil {
		return struct{}{}, routes.Error(http.StatusBadRequest, "invalid_fields", validationErr.Error())
	}
	if !hasUpdates {
		return struct{}{}, routes.Error(http.StatusBadRequest, "no_fields", "no fields to update")
	}

	dbCtx, cancel := context.WithTimeout(ctx, config.PGWriteTimeout)
	defer cancel()
	err := h.store.UpdateGroup(dbCtx, in.ID, updates)
	cancel()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return struct{}{}, routes.Error(http.StatusNotFound, "not_found", "group not found")
		}
		return struct{}{}, routes.Error(http.StatusServiceUnavailable, "db_error", "failed to update group")
	}

	return struct{}{}, nil
}

func updatesFromInput(in updateInput) (map[string]any, bool, error) {
	updates := make(map[string]any)
	if in.Name != nil {
		name, err := groupName(*in.Name)
		if err != nil {
			return nil, false, err
		}
		updates["name"] = name
	}
	if in.Remark != nil {
		remark, err := groupRemark(*in.Remark)
		if err != nil {
			return nil, false, err
		}
		updates["remark"] = remark
	}
	return updates, len(updates) > 0, nil
}
