package rules

import (
	"context"
	"net/http"

	"dash/internal/alertspec"
	"dash/internal/config"
	"github.com/Ithildur/EiluneKit/http/routes"
)

type createInput struct {
	Name            string   `json:"name"`
	Enabled         *bool    `json:"enabled"`
	Metric          string   `json:"metric"`
	Operator        string   `json:"operator"`
	Threshold       *float64 `json:"threshold"`
	DurationSec     *int32   `json:"duration_sec"`
	CooldownMin     *int32   `json:"cooldown_min"`
	ThresholdMode   *string  `json:"threshold_mode"`
	ThresholdOffset *float64 `json:"threshold_offset"`
}

func createRoute(r *routes.Blueprint, h *handler) {
	r.Post(
		"/",
		"Create alert rule",
		h.createHandler,
	)
	r.Post(
		"",
		"Create alert rule",
		h.createHandler,
	)
}

func (h *handler) createHandler(ctx context.Context, in createInput) (struct{}, error) {
	rule, err := ruleFromInput(in)
	if err != nil {
		return struct{}{}, routes.Error(http.StatusBadRequest, "invalid_fields", err.Error())
	}

	dbCtx, cancel := context.WithTimeout(ctx, config.PGWriteTimeout)
	defer cancel()
	err = h.store.CreateRule(dbCtx, rule)
	cancel()
	if err != nil {
		if alertspec.IsValidationError(err) {
			return struct{}{}, routes.Error(http.StatusBadRequest, "invalid_fields", err.Error())
		}
		return struct{}{}, routes.Error(http.StatusServiceUnavailable, "db_error", "failed to create rule")
	}

	return struct{}{}, nil
}
