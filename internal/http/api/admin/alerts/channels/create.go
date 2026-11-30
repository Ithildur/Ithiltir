package channels

import (
	"context"
	"encoding/json"
	"net/http"

	"dash/internal/config"
	"dash/internal/http/httperr"
	"dash/internal/notify"
	"github.com/Ithildur/EiluneKit/http/middleware"
	"github.com/Ithildur/EiluneKit/http/routes"

	"gorm.io/datatypes"
)

func createRoute(r *routes.Blueprint, h *handler) {
	r.Post(
		"/",
		"Create alert channel",
		h.createHandler,
		routes.Use(middleware.RequireJSONBody),
	)
	r.Post(
		"",
		"Create alert channel",
		h.createHandler,
		routes.Use(middleware.RequireJSONBody),
	)
}

func (h *handler) createHandler(w http.ResponseWriter, r *http.Request) {
	channel, ok := readChannelInput(w, r)
	if !ok {
		return
	}
	cfg, err := notify.NormalizeConfig(channel.Type, json.RawMessage(channel.Config))
	if err != nil {
		httperr.Write(w, http.StatusBadRequest, "invalid_fields", err.Error())
		return
	}

	channel.Config = datatypes.JSON(cfg)
	dbCtx, cancel := context.WithTimeout(r.Context(), config.PGWriteTimeout)
	defer cancel()
	err = h.store.CreateChannel(dbCtx, &channel)
	cancel()
	if err != nil {
		httperr.Write(w, http.StatusServiceUnavailable, "db_error", "failed to create channel")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
