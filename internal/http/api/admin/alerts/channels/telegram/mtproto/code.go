package mtproto

import (
	"context"
	"net/http"

	"dash/internal/notify"
	"dash/internal/store/mtlogin"
	"github.com/Ithildur/EiluneKit/http/routes"

	"github.com/google/uuid"
)

type codeView struct {
	LoginID string `json:"login_id"`
	Timeout int    `json:"timeout,omitzero"`
}

func codeRoute(r *routes.Blueprint, h *handler) {
	r.Post(
		"/code",
		"Send MTProto login code",
		h.codeHandler,
	)
}

func (h *handler) codeHandler(ctx context.Context, in channelInput) (codeView, error) {
	cfg, err := h.channelConfig(ctx, in.ChannelID)
	if err != nil {
		return codeView{}, err
	}

	auth, timeout, err := notify.StartLogin(ctx, cfg.APIID, cfg.APIHash, cfg.Phone)
	if err != nil {
		return codeView{}, routes.Error(http.StatusServiceUnavailable, "notify_error", "failed to send code")
	}
	state := mtlogin.State{
		ChannelID:       in.ChannelID,
		ChannelRevision: cfg.Revision,
		Auth:            auth,
	}

	loginID := uuid.NewString()
	if err := h.login.Save(ctx, loginID, state); err != nil {
		return codeView{}, routes.Error(http.StatusServiceUnavailable, "login_state_error", "login state unavailable")
	}

	return codeView{
		LoginID: loginID,
		Timeout: timeout,
	}, nil
}
