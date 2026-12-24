package theme

import (
	"context"
	"log/slog"
	"net/http"

	"dash/internal/infra"
	themefs "dash/internal/theme"
	"github.com/Ithildur/EiluneKit/http/routes"
)

type runtimeResponse struct {
	Manifest  *themefs.Manifest `json:"manifest"`
	CSS       string            `json:"css"`
	CustomCSS string            `json:"custom_css,omitempty"`
}

func runtimeRoute(r *routes.Blueprint, h *handler, method string) {
	r.Handle(method, "/runtime.json", "Read active theme layout and styles", h.runtimeHandler,
		routes.Use(noStore),
		routes.EmptyResponse(http.StatusNoContent, "No theme overrides"))
}

func (h *handler) runtimeHandler(ctx context.Context, _ struct{}) (runtimeResponse, error) {
	active, err := h.active(ctx)
	if err != nil {
		h.logger.Warn("failed to load active theme", slog.Any("err", err))
		return runtimeResponse{}, routes.Error(http.StatusServiceUnavailable, "theme_unavailable", "theme unavailable")
	}
	overrides, err := h.themes.Overrides()
	if err != nil {
		h.logger.Warn("failed to read administrator CSS", slog.Any("err", err))
		return runtimeResponse{}, routes.Error(http.StatusServiceUnavailable, "theme_unavailable", "theme unavailable")
	}
	var out runtimeResponse
	if overrides.Enabled {
		out.CustomCSS = overrides.CSS
	}
	if !themefs.IsDefault(active.ResolvedID) {
		out.Manifest = &active.Manifest
		out.CSS = string(active.CSS)
	} else if out.CustomCSS == "" {
		routes.HTTP(ctx).SetStatus(http.StatusNoContent)
	}
	return out, nil
}

func noStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func activeCSSRoute(r *routes.Blueprint, h *handler, method string) {
	r.Add(routes.Route{
		Method:     method,
		Path:       "/active.css",
		Summary:    "Read active theme CSS",
		Handler:    http.HandlerFunc(h.activeCSSHandler),
		Middleware: []routes.Middleware{noStore},
	})
}

func (h *handler) activeCSSHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/css; charset=utf-8")

	active, err := h.active(r.Context())
	if err != nil {
		h.logger.Warn("failed to load active theme, fallback to frontend default", slog.Any("err", err))
	}

	_, _ = w.Write(active.CSS)
}

func activeManifestRoute(r *routes.Blueprint, h *handler, method string) {
	r.Handle(method, "/active.json", "Read active theme manifest", h.activeManifestHandler, routes.Use(noStore))
}

func (h *handler) activeManifestHandler(ctx context.Context, _ struct{}) (themefs.Manifest, error) {
	active, err := h.active(ctx)
	if err != nil {
		h.logger.Warn("failed to load active theme, fallback to frontend default", slog.Any("err", err))
	}
	if themefs.IsDefault(active.ResolvedID) {
		return themefs.Manifest{}, routes.Error(http.StatusNotFound, "not_found", "no active theme manifest")
	}

	return active.Manifest, nil
}

func (h *handler) active(ctx context.Context) (themefs.Active, error) {
	if id, ok := themefs.RuntimeActiveID(); ok {
		active, err := h.themes.LoadActive(id)
		if err != nil {
			return themefs.DefaultActive(), err
		}
		h.warnFallback(active)
		return active, nil
	}

	active, err := infra.WithPGReadTimeout(ctx, func(c context.Context) (themefs.Active, error) {
		return themefs.ResolveActive(c, h.activeStore, h.themes)
	})
	if err != nil {
		return themefs.DefaultActive(), err
	}

	themefs.SetRuntimeActiveID(active.ConfiguredID)
	h.warnFallback(active)
	return active, nil
}

func (h *handler) warnFallback(active themefs.Active) {
	switch active.State {
	case themefs.ActiveMissing:
		h.logger.Warn(
			"active theme package is missing, fallback to frontend default",
			slog.String("theme_id", active.ConfiguredID),
		)
	case themefs.ActiveBroken:
		h.logger.Warn(
			"active theme package is broken, fallback to frontend default",
			slog.String("theme_id", active.ConfiguredID),
			slog.Any("err", active.Err),
		)
	}
}
