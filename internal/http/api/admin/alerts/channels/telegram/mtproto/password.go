package mtproto

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"dash/internal/notify"
	"dash/internal/store/mtlogin"
	"github.com/Ithildur/EiluneKit/http/routes"

	"github.com/gotd/td/telegram/auth"
)

type passwordInput struct {
	LoginID  string `json:"login_id"`
	Password string `json:"password"`
}

func passwordRoute(r *routes.Blueprint, h *handler) {
	r.Post(
		"/password",
		"Submit MTProto password",
		h.passwordHandler,
	)
}

func (h *handler) passwordHandler(ctx context.Context, in passwordInput) (struct{}, error) {
	in.LoginID = strings.TrimSpace(in.LoginID)
	if in.LoginID == "" || in.Password == "" {
		return struct{}{}, routes.Error(http.StatusBadRequest, "invalid_fields", "login_id and password are required")
	}

	state, err := h.login.Get(ctx, in.LoginID)
	if err != nil {
		if errors.Is(err, mtlogin.ErrNotFound) {
			return struct{}{}, routes.Error(http.StatusNotFound, "not_found", "login_id not found")
		}
		return struct{}{}, routes.Error(http.StatusServiceUnavailable, "login_state_error", "login state unavailable")
	}

	sessionText, err := notify.SubmitPassword(ctx, state.Auth, in.Password)
	if err != nil {
		if errors.Is(err, auth.ErrPasswordInvalid) {
			return struct{}{}, routes.Error(http.StatusBadRequest, "invalid_fields", "password is invalid")
		}
		return struct{}{}, routes.Error(http.StatusServiceUnavailable, "notify_error", "failed to verify password")
	}

	if err := h.alert.UpdateMTProtoSession(ctx, state.ChannelID, state.ChannelRevision, sessionText); err != nil {
		return struct{}{}, sessionUpdateError(err)
	}
	h.clearLoginState(ctx, in.LoginID)
	return struct{}{}, nil
}
