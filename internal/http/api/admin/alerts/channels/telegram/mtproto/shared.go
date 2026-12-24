package mtproto

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	alertstore "dash/internal/store/alert"
	"github.com/Ithildur/EiluneKit/http/routes"

	"gorm.io/gorm"
)

type channelInput struct {
	ChannelID int64 `json:"channel_id"`
}

func (h *handler) channelConfig(ctx context.Context, id int64) (alertstore.MTProtoConfig, error) {
	if id <= 0 {
		return alertstore.MTProtoConfig{}, routes.Error(http.StatusBadRequest, "invalid_fields", "channel_id is required")
	}
	cfg, err := h.alert.MTProtoConfig(ctx, id)
	switch {
	case err == nil:
		return cfg, nil
	case errors.Is(err, gorm.ErrRecordNotFound):
		return alertstore.MTProtoConfig{}, routes.Error(http.StatusNotFound, "not_found", "channel not found")
	case errors.Is(err, alertstore.ErrInvalidMTProtoChannel):
		return alertstore.MTProtoConfig{}, routes.Error(http.StatusBadRequest, "invalid_fields", "invalid mtproto channel")
	default:
		return alertstore.MTProtoConfig{}, routes.Error(http.StatusServiceUnavailable, "db_error", "failed to fetch channel")
	}
}

func sessionUpdateError(err error) error {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return routes.Error(http.StatusNotFound, "not_found", "channel not found")
	case errors.Is(err, alertstore.ErrInvalidMTProtoChannel):
		return routes.Error(http.StatusBadRequest, "invalid_fields", "invalid mtproto channel")
	case errors.Is(err, alertstore.ErrChannelVersionStale):
		return routes.Error(http.StatusConflict, "channel_changed", "channel changed; restart login")
	default:
		return routes.Error(http.StatusServiceUnavailable, "db_error", "failed to save session")
	}
}

func (h *handler) clearLoginState(ctx context.Context, loginID string) {
	if err := h.login.Delete(ctx, loginID); err != nil {
		h.logger.Warn(ctx,
			"failed to clear completed MTProto login state",
			err,
			slog.String("login_id", loginID),
		)
	}
}
