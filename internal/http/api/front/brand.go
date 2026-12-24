package front

import (
	"context"
	"net/http"

	"dash/internal/infra"
	"dash/internal/store/system"
	"github.com/Ithildur/EiluneKit/http/routes"
)

func (h *handler) brandRoute(r *routes.Blueprint) {
	r.Get(
		"/brand",
		"Get front brand settings",
		h.brandHandler,
		routes.Tags("front"),
	)
}

func (h *handler) brandHandler(ctx context.Context, _ struct{}) (system.SiteBrand, error) {
	brand, err := infra.WithPGReadTimeout(ctx, h.system.GetSiteBrand)
	if err != nil {
		return system.SiteBrand{}, routes.Error(http.StatusServiceUnavailable, "service_unavailable", "service unavailable")
	}
	return brand, nil
}
