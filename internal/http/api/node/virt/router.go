package virt

import (
	"context"
	"errors"
	"net/http"

	"dash/internal/http/request"
	"dash/internal/nodeingest"
	"dash/internal/virt"
	"github.com/Ithildur/EiluneKit/http/middleware"
	"github.com/Ithildur/EiluneKit/http/routes"
)

type handler struct {
	ingest *nodeingest.Receiver
}

func Router(ingest *nodeingest.Receiver, requireNode routes.Middleware) *routes.Blueprint {
	h := &handler{ingest: ingest}
	r := routes.NewBlueprint(routes.DefaultMiddleware(middleware.LimitBody(virt.MaxBytes), requireNode))
	virtRoute(r, h)
	return r
}

func virtRoute(r *routes.Blueprint, h *handler) {
	r.Post("", "Push VM snapshot", h.virtHandler, routes.MapBindingError(bindingError))
}

func bindingError(_ *http.Request, f routes.BindingError) error {
	switch f.Kind {
	case routes.BodyTooLarge:
		return routes.Error(http.StatusRequestEntityTooLarge, "body_too_large", "VM snapshot exceeds limit")
	case routes.InvalidJSON:
		return routes.Error(http.StatusBadRequest, "invalid_virt", "invalid VM snapshot")
	default:
		return nil
	}
}

func (h *handler) virtHandler(ctx context.Context, snapshot virt.Snapshot) (struct{}, error) {
	node := request.NodeFromContext(ctx)
	err := h.ingest.Virt(ctx, node.Server.ID, node.Server.Secret, snapshot, node.ReceivedAt)
	if err == nil {
		return struct{}{}, nil
	}
	if failure, ok := errors.AsType[*nodeingest.Error](err); ok {
		switch failure.Code {
		case "unauthorized":
			return struct{}{}, routes.Error(http.StatusUnauthorized, "unauthorized", "unauthorized")
		case "invalid_virt":
			return struct{}{}, routes.Error(http.StatusBadRequest, "invalid_virt", "invalid VM snapshot")
		}
	}
	return struct{}{}, routes.Error(http.StatusServiceUnavailable, "virt_unavailable", "VM snapshot storage unavailable")
}
