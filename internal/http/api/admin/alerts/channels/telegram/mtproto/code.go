package mtproto

import (
	"net/http"

	"dash/internal/http/httperr"
	"dash/internal/notify"
	"dash/internal/store/mtlogin"
	"github.com/Ithildur/EiluneKit/http/response"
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

func (h *handler) codeHandler(w http.ResponseWriter, r *http.Request) {
	channelID, cfg, ok := h.readChannelConfig(w, r)
	if !ok {
		return
	}

	auth, timeout, err := notify.StartLogin(r.Context(), cfg.APIID, cfg.APIHash, cfg.Phone)
	if err != nil {
		httperr.Write(w, http.StatusServiceUnavailable, "notify_error", "failed to send code")
		return
	}
	state := mtlogin.State{
		ChannelID:       channelID,
		ChannelRevision: cfg.Revision,
		Auth:            auth,
	}

	loginID := uuid.NewString()
	if err := h.login.Save(r.Context(), loginID, state); err != nil {
		httperr.Write(w, http.StatusServiceUnavailable, "login_state_error", "login state unavailable")
		return
	}

	response.WriteJSON(w, http.StatusOK, codeView{
		LoginID: loginID,
		Timeout: timeout,
	})
}
