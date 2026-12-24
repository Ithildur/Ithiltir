package groups

import (
	"context"
	"net/http"

	"dash/internal/infra"
	"dash/internal/model"
	"github.com/Ithildur/EiluneKit/http/routes"
)

type createInput struct {
	Name   string  `json:"name"`
	Remark *string `json:"remark"`
}

func createRoute(r *routes.Blueprint, h *handler) {
	r.Post(
		"/",
		"Create group",
		h.createHandler,
	)
	r.Post(
		"",
		"Create group",
		h.createHandler,
	)
}

func (h *handler) createHandler(ctx context.Context, in createInput) (struct{}, error) {
	name, err := groupName(in.Name)
	if err != nil {
		return struct{}{}, routes.Error(http.StatusBadRequest, "invalid_name", err.Error())
	}

	remark := ""
	if in.Remark != nil {
		remark, err = groupRemark(*in.Remark)
		if err != nil {
			return struct{}{}, routes.Error(http.StatusBadRequest, "invalid_remark", err.Error())
		}
	}

	if _, err := infra.WithPGWriteTimeout(ctx, func(c context.Context) (model.Group, error) {
		return h.store.CreateGroup(c, name, remark)
	}); err != nil {
		return struct{}{}, routes.Error(http.StatusServiceUnavailable, "db_error", "failed to create group")
	}

	return struct{}{}, nil
}
