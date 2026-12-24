package mtproto

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"dash/internal/notify"
	"dash/internal/store/mtlogin"
	"github.com/Ithildur/EiluneKit/http/routes"
	"github.com/gotd/td/tg"
)

type verifyInput struct {
	LoginID string `json:"login_id"`
	Code    string `json:"code"`
}

type verifyView struct {
	PasswordRequired bool `json:"password_required"`
}

func verifyRoute(r *routes.Blueprint, h *handler) {
	r.Post("/verify", "Verify MTProto code", h.verifyHandler,
		routes.EmptyResponse(http.StatusNoContent, "Login completed"))
}

func (h *handler) verifyHandler(ctx context.Context, in verifyInput) (verifyView, error) {
	in.LoginID = strings.TrimSpace(in.LoginID)
	in.Code = strings.TrimSpace(in.Code)
	if in.LoginID == "" || in.Code == "" {
		return verifyView{}, routes.Error(http.StatusBadRequest, "invalid_fields", "login_id and code are required")
	}

	state, err := h.login.Get(ctx, in.LoginID)
	if err != nil {
		if errors.Is(err, mtlogin.ErrNotFound) {
			return verifyView{}, routes.Error(http.StatusNotFound, "not_found", "login_id not found")
		}
		return verifyView{}, routes.Error(http.StatusServiceUnavailable, "login_state_error", "login state unavailable")
	}

	sessionText, passwordRequired, err := notify.VerifyCode(ctx, state.Auth, in.Code)
	if err != nil {
		if tg.IsPhoneCodeInvalid(err) {
			return verifyView{}, routes.Error(http.StatusBadRequest, "invalid_code", "verification code is invalid")
		}
		if tg.IsPhoneCodeExpired(err) {
			h.clearLoginState(ctx, in.LoginID)
			return verifyView{}, routes.Error(http.StatusBadRequest, "code_expired", "verification code expired")
		}
		return verifyView{}, routes.Error(http.StatusServiceUnavailable, "notify_error", "failed to verify code")
	}

	if passwordRequired {
		state.Auth.Session = sessionText
		if err := h.login.Save(ctx, in.LoginID, state); err != nil {
			return verifyView{}, routes.Error(http.StatusServiceUnavailable, "login_state_error", "login state unavailable")
		}
		return verifyView{PasswordRequired: true}, nil
	}

	if err := h.alert.UpdateMTProtoSession(ctx, state.ChannelID, state.ChannelRevision, sessionText); err != nil {
		return verifyView{}, sessionUpdateError(err)
	}
	h.clearLoginState(ctx, in.LoginID)
	routes.HTTP(ctx).SetStatus(http.StatusNoContent)
	return verifyView{}, nil
}
