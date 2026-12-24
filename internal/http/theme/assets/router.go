package assets

import (
	"errors"
	"net/http"
	"os"

	"dash/internal/theme"
	"github.com/Ithildur/EiluneKit/http/routes"
)

type handler struct{ themes *theme.Store }

func Router(themes *theme.Store) *routes.Blueprint {
	r := routes.NewBlueprint()
	h := &handler{themes: themes}
	assetRoute(r, h, http.MethodGet)
	assetRoute(r, h, http.MethodHead)
	return r
}

func assetRoute(r *routes.Blueprint, h *handler, method string) {
	r.Add(routes.Route{
		Method:  method,
		Path:    "/{key}",
		Summary: "Read immutable theme image",
		Handler: http.HandlerFunc(h.assetHandler),
	})
}

func (h *handler) assetHandler(w http.ResponseWriter, r *http.Request) {
	raw, mediaType, err := h.themes.Asset(r.PathValue("key"))
	if errors.Is(err, os.ErrNotExist) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "theme image unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	w.Header().Set("Content-Type", mediaType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write(raw)
}
