package mtproto

import (
	"context"

	"dash/internal/notify"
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

func (h *handler) pingHandler(ctx context.Context, in channelInput) (pingView, error) {
	cfg, err := h.channelConfig(ctx, in.ChannelID)
	if err != nil {
		return pingView{}, err
	}

	if cfg.Session == "" {
		return pingView{
			Valid:  false,
			Reason: "not_logged_in",
		}, nil
	}

	if err := notify.PingSession(ctx, cfg.APIID, cfg.APIHash, cfg.Session); err != nil {
		return pingView{
			Valid:  false,
			Reason: "invalid_session",
		}, nil
	}

	return pingView{
		Valid: true,
	}, nil
}
