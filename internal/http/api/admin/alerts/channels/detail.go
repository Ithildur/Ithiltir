package channels

import (
	"context"
	"errors"
	"net/http"

	"dash/internal/config"
	"dash/internal/http/request"
	"dash/internal/model"
	alertstore "dash/internal/store/alert"
	"github.com/Ithildur/EiluneKit/http/routes"

	"gorm.io/gorm"
)

func detailRoute(r *routes.Blueprint, h *handler) {
	r.Get(
		"/{id}",
		"Get alert channel",
		h.detailHandler,
	)
}

func (h *handler) detailHandler(ctx context.Context, in request.IDPath) (channelView, error) {
	item, err := loadChannelDelivery(ctx, h.store, in.ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return channelView{}, routes.Error(http.StatusNotFound, "not_found", "channel not found")
		}
		return channelView{}, routes.Error(http.StatusServiceUnavailable, "db_error", "failed to fetch channel")
	}

	return viewFromDelivery(item), nil
}

func loadChannelDelivery(ctx context.Context, st *alertstore.Store, id int64) (alertstore.ChannelDelivery, error) {
	dbCtx, cancel := context.WithTimeout(ctx, config.PGReadTimeout)
	defer cancel()
	return st.GetChannelDelivery(dbCtx, id)
}

func loadChannel(ctx context.Context, st *alertstore.Store, id int64) (*model.NotifyChannel, error) {
	dbCtx, cancel := context.WithTimeout(ctx, config.PGReadTimeout)
	defer cancel()
	return st.GetChannel(dbCtx, id)
}
