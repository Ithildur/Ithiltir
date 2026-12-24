package nodes

import (
	"context"
	"errors"
	"net/http"

	"dash/internal/config"
	"github.com/Ithildur/EiluneKit/http/routes"

	"gorm.io/gorm"
)

type trafficP95Input struct {
	IDs     []int64 `json:"ids"`
	Enabled *bool   `json:"enabled"`
}

func trafficP95Route(r *routes.Blueprint, h *handler) {
	r.Patch(
		"/traffic-p95",
		"Update node traffic P95",
		h.trafficP95Handler,
	)
}

func (h *handler) trafficP95Handler(ctx context.Context, in trafficP95Input) (struct{}, error) {
	if in.Enabled == nil {
		return struct{}{}, routes.Error(http.StatusBadRequest, "invalid_fields", "enabled is required")
	}

	ids, err := normalizeIDList(in.IDs)
	if err != nil {
		return struct{}{}, routes.Error(http.StatusBadRequest, "invalid_ids", err.Error())
	}

	dbCtx, cancel := context.WithTimeout(ctx, config.PGWriteTimeout)
	defer cancel()
	err = h.store.SetTrafficP95(dbCtx, ids, *in.Enabled)
	cancel()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return struct{}{}, routes.Error(http.StatusNotFound, "not_found", "node not found")
		}
		return struct{}{}, routes.Error(http.StatusServiceUnavailable, "db_error", "failed to update traffic P95")
	}

	return struct{}{}, nil
}
