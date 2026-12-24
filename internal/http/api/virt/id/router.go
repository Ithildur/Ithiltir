package virtid

import (
	"context"
	"errors"
	"net/http"

	"dash/internal/config"
	"dash/internal/http/api/virt/id/vms"
	"dash/internal/http/request"
	"dash/internal/infra"
	"dash/internal/nodesession"
	"dash/internal/store"
	"dash/internal/store/frontcache"
	nodestore "dash/internal/store/node"
	"github.com/Ithildur/EiluneKit/http/routes"
	"gorm.io/gorm"
)

type handler struct{ store *store.Stores }

func Router(st *store.Stores, sessions *nodesession.Hub) *routes.Blueprint {
	h := &handler{store: st}
	r := routes.NewBlueprint()
	virtRoute(r, h)
	r.Include("/vms", vms.Router(st.Node, sessions))
	return r
}

func virtRoute(r *routes.Blueprint, h *handler) {
	r.Get("", "Get visible node VM snapshot", h.virtHandler)
}

func (h *handler) virtHandler(ctx context.Context, in request.IDPath) (nodestore.VirtView, error) {
	id := in.ID
	admin := routes.Authenticated(ctx)
	showNames := true
	if !admin {
		settings, err := infra.WithPGReadTimeout(ctx, h.store.System.GetSettings)
		if err != nil {
			return nodestore.VirtView{}, routes.Error(503, "virt_unavailable", "VM access settings unavailable")
		}
		if !settings.PVEGuestVisible {
			return nodestore.VirtView{}, routes.Error(403, "forbidden", "VM guest access denied")
		}
		visible, err := h.store.Front.EnsureGuestVisible(ctx, id, frontcache.GuestVisibilityOptions{
			CacheTimeout: config.RedisFetchTimeout,
			BuildTimeout: config.PGReadTimeout,
		})
		if err != nil {
			return nodestore.VirtView{}, routes.Error(503, "virt_unavailable", "VM access unavailable")
		}
		if !visible {
			return nodestore.VirtView{}, routes.Error(404, "not_found", "node not found")
		}
		showNames = settings.PVEGuestNamesVisible
	}
	view, err := h.store.Node.Virt(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nodestore.VirtView{}, routes.Error(http.StatusNotFound, "not_found", "node not found")
	}
	if err != nil {
		return nodestore.VirtView{}, routes.Error(http.StatusServiceUnavailable, "virt_unavailable", "VM snapshot unavailable")
	}
	if !admin && view.Snapshot != nil {
		// Raw collector errors can contain VM names and addresses.
		view.Snapshot.Error = ""
		for i := range view.Snapshot.VMs {
			vm := &view.Snapshot.VMs[i]
			vm.IPs, vm.IPsCollectedAt, vm.IPsTTLSeconds = nil, nil, 0
			if !showNames {
				vm.Name = ""
			}
		}
	}
	return view, nil
}
