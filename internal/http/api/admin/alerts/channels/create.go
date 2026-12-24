package channels

import (
	"context"
	"encoding/json"
	"net/http"

	"dash/internal/config"
	"dash/internal/notify"
	"github.com/Ithildur/EiluneKit/http/routes"

	"gorm.io/datatypes"
)

func createRoute(r *routes.Blueprint, h *handler) {
	r.Post(
		"/",
		"Create alert channel",
		h.createHandler,
	)
	r.Post(
		"",
		"Create alert channel",
		h.createHandler,
	)
}

func (h *handler) createHandler(ctx context.Context, in channelInput) (struct{}, error) {
	channel, err := in.normalize()
	if err != nil {
		return struct{}{}, err
	}
	cfg, err := notify.NormalizeConfig(channel.Type, json.RawMessage(channel.Config))
	if err != nil {
		return struct{}{}, routes.Error(http.StatusBadRequest, "invalid_fields", err.Error())
	}

	channel.Config = datatypes.JSON(cfg)
	dbCtx, cancel := context.WithTimeout(ctx, config.PGWriteTimeout)
	defer cancel()
	err = h.store.CreateChannel(dbCtx, &channel)
	cancel()
	if err != nil {
		return struct{}{}, routes.Error(http.StatusServiceUnavailable, "db_error", "failed to create channel")
	}

	return struct{}{}, nil
}
