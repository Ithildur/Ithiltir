package mtproto

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"dash/internal/http/httperr"
	"dash/internal/http/request"
	alertstore "dash/internal/store/alert"

	"gorm.io/gorm"
)

type channelInput struct {
	ChannelID int64 `json:"channel_id"`
}

func (h *handler) readChannelConfig(w http.ResponseWriter, r *http.Request) (int64, alertstore.MTProtoConfig, bool) {
	var in channelInput
	if !request.DecodeJSONOrWriteError(w, r, &in) {
		return 0, alertstore.MTProtoConfig{}, false
	}
	if in.ChannelID <= 0 {
		httperr.Write(w, http.StatusBadRequest, "invalid_fields", "channel_id is required")
		return 0, alertstore.MTProtoConfig{}, false
	}

	cfg, err := h.alert.MTProtoConfig(r.Context(), in.ChannelID)
	switch {
	case err == nil:
		return in.ChannelID, cfg, true
	case errors.Is(err, gorm.ErrRecordNotFound):
		httperr.Write(w, http.StatusNotFound, "not_found", "channel not found")
	case errors.Is(err, alertstore.ErrInvalidMTProtoChannel):
		httperr.Write(w, http.StatusBadRequest, "invalid_fields", "invalid mtproto channel")
	default:
		httperr.Write(w, http.StatusServiceUnavailable, "db_error", "failed to fetch channel")
	}
	return 0, alertstore.MTProtoConfig{}, false
}

func writeSessionUpdateError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		httperr.Write(w, http.StatusNotFound, "not_found", "channel not found")
	case errors.Is(err, alertstore.ErrInvalidMTProtoChannel):
		httperr.Write(w, http.StatusBadRequest, "invalid_fields", "invalid mtproto channel")
	case errors.Is(err, alertstore.ErrChannelVersionStale):
		httperr.Write(w, http.StatusConflict, "channel_changed", "channel changed; restart login")
	default:
		httperr.Write(w, http.StatusServiceUnavailable, "db_error", "failed to save session")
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
