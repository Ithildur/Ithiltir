package rules

import (
	"context"
	"errors"
	"net/http"

	"dash/internal/alertspec"
	"dash/internal/config"
	"github.com/Ithildur/EiluneKit/http/routes"

	"gorm.io/gorm"
)

type updateInput struct {
	ID              int64    `path:"id" min:"1"`
	Name            *string  `json:"name"`
	Enabled         *bool    `json:"enabled"`
	Metric          *string  `json:"metric"`
	Operator        *string  `json:"operator"`
	Threshold       *float64 `json:"threshold"`
	DurationSec     *int32   `json:"duration_sec"`
	CooldownMin     *int32   `json:"cooldown_min"`
	ThresholdMode   *string  `json:"threshold_mode"`
	ThresholdOffset *float64 `json:"threshold_offset"`
}

func updateRoute(r *routes.Blueprint, h *handler) {
	r.Patch(
		"/{id}",
		"Update alert rule",
		h.updateHandler,
	)
}

func (h *handler) updateHandler(ctx context.Context, in updateInput) (struct{}, error) {
	patch, hasUpdates, err := patchFromInput(in)
	if err != nil {
		return struct{}{}, routes.Error(http.StatusBadRequest, "invalid_fields", err.Error())
	}
	if !hasUpdates {
		return struct{}{}, routes.Error(http.StatusBadRequest, "no_fields", "no fields to update")
	}

	dbCtx, cancel := context.WithTimeout(ctx, config.PGWriteTimeout)
	defer cancel()
	err = h.store.PatchRule(dbCtx, in.ID, patch)
	cancel()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return struct{}{}, routes.Error(http.StatusNotFound, "not_found", "rule not found")
		}
		if alertspec.IsValidationError(err) {
			return struct{}{}, routes.Error(http.StatusBadRequest, "invalid_fields", err.Error())
		}
		return struct{}{}, routes.Error(http.StatusServiceUnavailable, "db_error", "failed to update rule")
	}

	return struct{}{}, nil
}
