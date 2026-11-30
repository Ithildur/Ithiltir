package channels

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"dash/internal/config"
	"dash/internal/http/httperr"
	"dash/internal/http/request"
	"dash/internal/infra"
	"dash/internal/model"
	"dash/internal/notify"
	alertstore "dash/internal/store/alert"
	"github.com/Ithildur/EiluneKit/http/middleware"
	"github.com/Ithildur/EiluneKit/http/routes"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

func replaceRoute(r *routes.Blueprint, h *handler) {
	r.Put(
		"/{id}",
		"Replace alert channel",
		h.replaceHandler,
		routes.Use(middleware.RequireJSONBody),
	)
}

func (h *handler) replaceHandler(w http.ResponseWriter, r *http.Request, rawID string) {
	id, err := request.ParseIDInt64(rawID)
	if err != nil {
		httperr.Write(w, http.StatusBadRequest, "invalid_id", "invalid id")
		return
	}

	channel, ok := readChannelInput(w, r)
	if !ok {
		return
	}

	existing, err := infra.WithPGReadTimeout(r.Context(), func(c context.Context) (*model.NotifyChannel, error) {
		return h.store.GetChannel(c, id)
	})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			httperr.Write(w, http.StatusNotFound, "not_found", "channel not found")
			return
		}
		httperr.Write(w, http.StatusServiceUnavailable, "db_error", "failed to fetch channel")
		return
	}

	cfg, err := notify.NormalizeConfigForUpdate(
		channel.Type, json.RawMessage(channel.Config), existing.Type, json.RawMessage(existing.Config),
	)
	if err != nil {
		if errors.Is(err, notify.ErrStoredConfig) {
			httperr.Write(w, http.StatusServiceUnavailable, "db_error", "stored channel config is invalid")
			return
		}
		httperr.Write(w, http.StatusBadRequest, "invalid_fields", err.Error())
		return
	}

	channel.Config = datatypes.JSON(cfg)
	dbCtx, cancel := context.WithTimeout(r.Context(), config.PGWriteTimeout)
	defer cancel()
	err = h.store.ReplaceChannel(dbCtx, id, existing.Revision, channel)
	cancel()
	if err != nil {
		if errors.Is(err, alertstore.ErrChannelVersionStale) {
			httperr.Write(w, http.StatusConflict, "channel_changed", "channel changed; retry with the latest configuration")
			return
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			httperr.Write(w, http.StatusNotFound, "not_found", "channel not found")
			return
		}
		httperr.Write(w, http.StatusServiceUnavailable, "db_error", "failed to update channel")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
