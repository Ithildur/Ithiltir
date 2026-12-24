package frontmetrics

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"sort"
	"time"

	"dash/internal/config"
	"dash/internal/infra"
	"dash/internal/metrics"
	"dash/internal/store/frontcache"
	"github.com/Ithildur/EiluneKit/http/routes"
)

type listResponse struct {
	SentAt time.Time          `json:"sent_at"`
	Nodes  []metrics.NodeView `json:"nodes"`
}

type listRequest struct {
	Limit  int `query:"limit" min:"1"`
	Offset int `query:"offset" min:"0"`
}

func listRoute(r *routes.Blueprint, h *handler) {
	r.Get("", "List front metrics", h.listHandler)
}

func (h *handler) listHandler(ctx context.Context, req listRequest) (listResponse, error) {
	authorized := routes.Authenticated(ctx)

	var nodes []metrics.NodeView
	var err error
	if req.Limit > 0 {
		nodes, err = h.fetchPage(ctx, min(req.Limit, config.FrontMaxLimit), min(req.Offset, 100000), authorized)
	} else {
		// Even offset=0 requires a limit.
		if routes.HTTP(ctx).Request.URL.Query().Has("offset") {
			return listResponse{}, routes.Error(http.StatusBadRequest, "invalid_request", "invalid request")
		}
		nodes, err = h.fetchSnapshot(ctx, authorized)
		if err == nil {
			sortByOrder(nodes)
		}
	}
	if err != nil {
		return listResponse{}, routes.Error(http.StatusServiceUnavailable, "service_unavailable", "service unavailable")
	}

	if nodes == nil {
		nodes = make([]metrics.NodeView, 0)
	}
	return listResponse{SentAt: time.Now().UTC(), Nodes: nodes}, nil
}

func (h *handler) fetchSnapshot(ctx context.Context, authorized bool) ([]metrics.NodeView, error) {
	nodes, err := h.front.EnsureSnapshot(ctx, frontcache.FrontSnapshotOptions{
		CacheTimeout:  config.RedisFetchTimeout,
		BuildTimeout:  config.PGReadTimeout,
		StaleAfterSec: h.staleAfterSec,
	})

	if err != nil {
		logCacheWarn(ctx, "cache ensure", err)
		return nil, err
	}

	if authorized {
		return nodes, nil
	}

	ids, err := nodeIDs(nodes)
	if err != nil {
		return nil, err
	}
	allowed, err := h.front.EnsureGuestVisibleIDs(ctx, ids, frontcache.GuestVisibilityOptions{
		CacheTimeout: config.RedisFetchTimeout,
		BuildTimeout: config.PGReadTimeout,
	})
	if err != nil {
		logCacheWarn(ctx, "guest visibility cache ensure", err)
		return nil, err
	}
	return filterGuestNodes(nodes, ids, allowed), nil
}

func (h *handler) fetchPage(ctx context.Context, limit, offset int, authorized bool) ([]metrics.NodeView, error) {
	dbCtx, cancel := context.WithTimeout(ctx, config.PGReadTimeout)
	defer cancel()
	return h.front.FetchFrontNodes(dbCtx, h.staleAfterSec, limit, offset, authorized)
}

func nodeIDs(nodes []metrics.NodeView) ([]int64, error) {
	ids := make([]int64, 0, len(nodes))
	for _, node := range nodes {
		id, ok := metrics.ParseNodeID(node.Node.ID)
		if !ok {
			return nil, fmt.Errorf("invalid front node id %q", node.Node.ID)
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func filterGuestNodes(nodes []metrics.NodeView, ids []int64, allowed map[int64]struct{}) []metrics.NodeView {
	if len(nodes) == 0 || len(allowed) == 0 {
		return []metrics.NodeView{}
	}
	out := make([]metrics.NodeView, 0, len(nodes))
	for i, id := range ids {
		if _, ok := allowed[id]; ok {
			out = append(out, nodes[i])
		}
	}
	return out
}

func sortByOrder(nodes []metrics.NodeView) {
	sort.SliceStable(nodes, func(i, j int) bool {
		if nodes[i].Node.Order == nodes[j].Node.Order {
			if nodes[i].Node.Title == nodes[j].Node.Title {
				idI, okI := metrics.ParseNodeID(nodes[i].Node.ID)
				idJ, okJ := metrics.ParseNodeID(nodes[j].Node.ID)
				if okI && okJ {
					return idI < idJ
				}
				return nodes[i].Node.ID < nodes[j].Node.ID
			}
			return nodes[i].Node.Title < nodes[j].Node.Title
		}
		return nodes[i].Node.Order > nodes[j].Node.Order
	})
}

func logCacheWarn(ctx context.Context, action string, err error) {
	infra.WithModule("front").Warn(ctx, "cache issue", err, slog.String("action", action))
}
