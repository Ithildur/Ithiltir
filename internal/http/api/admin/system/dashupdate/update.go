package dashupdate

import (
	"context"
	"errors"
	"net/http"
	"time"

	updater "dash/internal/dashupdate"
	"github.com/Ithildur/EiluneKit/http/response"
	"github.com/Ithildur/EiluneKit/http/routes"
)

const (
	updateCheckLimit = 12 * time.Second
	updateStartLimit = 15 * time.Second
	updateRunLimit   = 30 * time.Second
)

func statusRoute(r *routes.Blueprint, h *handler) {
	r.Get("/status", "Get Dash update status", h.statusHandler)
}

func (h *handler) statusHandler(ctx context.Context, _ struct{}) (updater.State, error) {
	return h.runner.Status(ctx), nil
}

type checkRequest struct {
	Channel updater.Channel `query:"channel"`
}

func checkRoute(r *routes.Blueprint, h *handler) {
	r.Get("/check", "Check Dash update version", h.checkHandler)
}

func (h *handler) checkHandler(ctx context.Context, in checkRequest) (updater.Check, error) {
	channel := updater.ChannelRelease
	if raw := in.Channel; raw != "" {
		normalized, ok := updater.ParseChannel(raw)
		if !ok {
			return updater.Check{}, routes.Error(http.StatusBadRequest, "invalid_fields", "invalid channel")
		}
		channel = normalized
	}

	ctx, cancel := context.WithTimeout(ctx, updateCheckLimit)
	defer cancel()
	out, err := h.runner.Check(ctx, channel)
	if err != nil {
		if errors.Is(err, updater.ErrUnavailable) && ctx.Err() == nil {
			return updater.Check{}, routes.Error(http.StatusServiceUnavailable, "dash_update_unavailable", err.Error())
		}
		return updater.Check{}, routes.Error(http.StatusBadGateway, "dash_update_check_failed", "failed to check dash update")
	}

	return out, nil
}

type updateRunInput struct {
	Action                  updater.Action  `json:"action"`
	Channel                 updater.Channel `json:"channel"`
	Lang                    string          `json:"lang"`
	TargetVersion           string          `json:"target_version"`
	ExpectedCurrentVersion  string          `json:"expected_current_version"`
	ExpectedInstallRevision string          `json:"expected_install_revision"`
}

func runRoute(r *routes.Blueprint, h *handler) {
	r.Post("/run", "Run Dash update", h.runHandler,
		routes.Use(runDeadline),
		routes.SuccessStatus(http.StatusAccepted),
		routes.JSONResponse(http.StatusConflict, "Running job state or dash_update_current error", routes.SchemaOf[map[string]any]("")),
	)
}

func runDeadline(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := http.NewResponseController(w).SetWriteDeadline(time.Now().Add(updateRunLimit)); err != nil && !errors.Is(err, http.ErrNotSupported) {
			response.WriteJSONError(w, http.StatusServiceUnavailable, "dash_update_unavailable", "failed to establish dash update response deadline")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (h *handler) runHandler(ctx context.Context, in updateRunInput) (updater.State, error) {
	input := updater.RunInput{
		Action:                  in.Action,
		Channel:                 in.Channel,
		Lang:                    in.Lang,
		TargetVersion:           in.TargetVersion,
		ExpectedCurrentVersion:  in.ExpectedCurrentVersion,
		ExpectedInstallRevision: in.ExpectedInstallRevision,
	}
	prepareCtx, cancelPrepare := context.WithTimeout(ctx, updateCheckLimit)
	plan, err := h.runner.Prepare(prepareCtx, input)
	cancelPrepare()
	if err != nil {
		return updater.State{}, runError(err)
	}

	startCtx, cancelStart := context.WithTimeout(ctx, updateStartLimit)
	status, err := h.runner.StartPrepared(startCtx, plan)
	cancelStart()
	if errors.Is(err, updater.ErrRunning) {
		routes.HTTP(ctx).SetStatus(http.StatusConflict)
		return status, nil
	}
	if err != nil {
		return updater.State{}, runError(err)
	}
	return status, nil
}

func runError(err error) error {
	switch {
	case errors.Is(err, updater.ErrAlreadyCurrent):
		return routes.Error(http.StatusConflict, "dash_update_current", err.Error())
	case errors.Is(err, updater.ErrUnavailable):
		return routes.Error(http.StatusServiceUnavailable, "dash_update_unavailable", err.Error())
	case errors.Is(err, updater.ErrInvalidRequest):
		return routes.Error(http.StatusBadRequest, "invalid_fields", err.Error())
	default:
		return routes.Error(http.StatusServiceUnavailable, "dash_update_failed", "failed to start dash update")
	}
}
