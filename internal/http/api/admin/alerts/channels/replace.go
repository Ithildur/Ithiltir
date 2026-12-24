package channels

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"dash/internal/config"
	"dash/internal/infra"
	"dash/internal/model"
	"dash/internal/notify"
	alertstore "dash/internal/store/alert"
	"github.com/Ithildur/EiluneKit/http/routes"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type replaceRequest struct {
	ID      int64        `path:"id" min:"1"`
	Channel channelInput `json:",embed"`
}

func replaceRoute(r *routes.Blueprint, h *handler) {
	r.Put(
		"/{id}",
		"Replace alert channel",
		h.replaceHandler,
	)
}

func (h *handler) replaceHandler(ctx context.Context, in replaceRequest) (struct{}, error) {
	id := in.ID
	channel, err := in.Channel.normalize()
	if err != nil {
		return struct{}{}, err
	}

	existing, err := infra.WithPGReadTimeout(ctx, func(c context.Context) (*model.NotifyChannel, error) {
		return h.store.GetChannel(c, id)
	})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return struct{}{}, routes.Error(http.StatusNotFound, "not_found", "channel not found")
		}
		return struct{}{}, routes.Error(http.StatusServiceUnavailable, "db_error", "failed to fetch channel")
	}

	cfg, err := notify.NormalizeConfigForUpdate(
		channel.Type, json.RawMessage(channel.Config), existing.Type, json.RawMessage(existing.Config),
	)
	if err != nil {
		if errors.Is(err, notify.ErrStoredConfig) {
			return struct{}{}, routes.Error(http.StatusServiceUnavailable, "db_error", "stored channel config is invalid")
		}
		return struct{}{}, routes.Error(http.StatusBadRequest, "invalid_fields", err.Error())
	}

	channel.Config = datatypes.JSON(cfg)
	dbCtx, cancel := context.WithTimeout(ctx, config.PGWriteTimeout)
	defer cancel()
	err = h.store.ReplaceChannel(dbCtx, id, existing.Revision, channel)
	cancel()
	if err != nil {
		if errors.Is(err, alertstore.ErrChannelVersionStale) {
			return struct{}{}, routes.Error(http.StatusConflict, "channel_changed", "channel changed; retry with the latest configuration")
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return struct{}{}, routes.Error(http.StatusNotFound, "not_found", "channel not found")
		}
		return struct{}{}, routes.Error(http.StatusServiceUnavailable, "db_error", "failed to update channel")
	}

	return struct{}{}, nil
}
