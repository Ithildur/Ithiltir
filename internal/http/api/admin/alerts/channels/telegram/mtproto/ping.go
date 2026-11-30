package mtproto

import (
	"net/http"

	"dash/internal/notify"
	"github.com/Ithildur/EiluneKit/http/response"
	"github.com/Ithildur/EiluneKit/http/routes"
)

type pingView struct {
	Valid  bool   `json:"valid"`
	Reason string `json:"reason,omitempty"`
}

func pingRoute(r *routes.Blueprint, h *handler) {
	r.Post(
		"/ping",
		"Ping MTProto session",
		h.pingHandler,
	)
}

func (h *handler) pingHandler(w http.ResponseWriter, r *http.Request) {
	_, cfg, ok := h.readChannelConfig(w, r)
	if !ok {
		return
	}

	if cfg.Session == "" {
		response.WriteJSON(w, http.StatusOK, pingView{
			Valid:  false,
			Reason: "not_logged_in",
		})
		return
	}

	if err := notify.PingSession(r.Context(), cfg.APIID, cfg.APIHash, cfg.Session); err != nil {
		response.WriteJSON(w, http.StatusOK, pingView{
			Valid:  false,
			Reason: "invalid_session",
		})
		return
	}

	response.WriteJSON(w, http.StatusOK, pingView{
		Valid: true,
	})
}
