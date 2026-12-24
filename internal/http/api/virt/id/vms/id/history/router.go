package history

import (
	"cmp"
	"context"
	"encoding/json/v2"
	"errors"
	"net/http"

	"github.com/Ithildur/EiluneKit/http/routes"

	"dash/internal/nodesession"
	nodestore "dash/internal/store/node"
	"dash/internal/virt"
)

type handler struct {
	node     *nodestore.Store
	sessions *nodesession.Hub
}

func Router(node *nodestore.Store, sessions *nodesession.Hub) *routes.Blueprint {
	h := &handler{node: node, sessions: sessions}
	r := routes.NewBlueprint()
	historyRoute(r, h)
	return r
}

type historyRequest struct {
	ID            int64  `path:"id" min:"1"`
	VMID          int64  `path:"vmid" min:"1" max:"4294967295"`
	Timeframe     string `query:"timeframe"`
	Consolidation string `query:"consolidation"`
}

func historyRoute(r *routes.Blueprint, h *handler) {
	r.Get("", "Get VM history from PVE", h.historyHandler, routes.MapBindingError(historyBindingError))
}

func historyBindingError(_ *http.Request, f routes.BindingError) error {
	if f.Source == routes.SourcePath && f.Name == "id" {
		return routes.Error(http.StatusBadRequest, "invalid_id", "invalid node id")
	}
	return routes.Error(http.StatusBadRequest, "invalid_query", "invalid VM history query")
}

func (h *handler) historyHandler(ctx context.Context, in historyRequest) (virt.History, error) {
	id := in.ID
	q := virt.HistoryQuery{VMID: int(in.VMID), Timeframe: cmp.Or(in.Timeframe, "hour"), Consolidation: cmp.Or(in.Consolidation, "AVERAGE")}
	if q.Validate() != nil {
		return virt.History{}, routes.Error(400, "invalid_query", "invalid VM history query")
	}
	exists, err := h.node.NodeExists(ctx, id)
	if err != nil {
		return virt.History{}, routes.Error(503, "virt_unavailable", "VM query unavailable")
	}
	if !exists {
		return virt.History{}, routes.Error(404, "not_found", "node not found")
	}
	raw, err := h.sessions.History(ctx, id, q)
	if err != nil {
		code, httpStatus := "source_unavailable", http.StatusBadGateway
		switch {
		case errors.Is(err, nodesession.ErrOffline):
			code, httpStatus = "node_offline", 503
		case errors.Is(err, nodesession.ErrUnsupported):
			code, httpStatus = "unsupported", 501
		case errors.Is(err, nodesession.ErrVMNotFound):
			code, httpStatus = "vm_not_found", 404
		case errors.Is(err, nodesession.ErrBusy):
			code, httpStatus = "busy", 429
		case errors.Is(err, context.DeadlineExceeded):
			code, httpStatus = "deadline_exceeded", 504
		case errors.Is(err, context.Canceled):
			return virt.History{}, err
		}
		return virt.History{}, routes.Error(httpStatus, code, code)
	}
	var history virt.History
	if err := json.Unmarshal(raw, &history); err != nil || history.Source != "pve_rrd" || history.VMID != q.VMID || history.Timeframe != q.Timeframe || history.Consolidation != q.Consolidation || history.CollectedAt.IsZero() || history.Points == nil {
		return virt.History{}, routes.Error(502, "invalid_result", "invalid VM history result")
	}
	return history, nil
}
