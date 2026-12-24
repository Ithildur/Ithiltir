package themes

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"

	"dash/internal/infra"
	themefs "dash/internal/theme"
	"github.com/Ithildur/EiluneKit/http/routes"
)

func deleteRoute(r *routes.Blueprint, h *handler) {
	r.Delete(
		"/{id}",
		"Delete theme package",
		h.deleteHandler,
	)
}

func (h *handler) deleteHandler(ctx context.Context, in themeRequest) (struct{}, error) {
	id, err := themefs.NormalizeID(in.ID)
	if err != nil {
		return struct{}{}, routes.Error(http.StatusBadRequest, "invalid_theme_id", err.Error())
	}
	if themefs.IsReservedID(id) {
		return struct{}{}, routes.Error(http.StatusConflict, "builtin_theme_not_deletable", "builtin theme cannot be deleted")
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	exists, err := h.themes.CustomExists(id)
	if err != nil {
		return struct{}{}, routes.Error(http.StatusInternalServerError, "theme_storage_unavailable", "failed to inspect theme storage")
	}
	if !exists {
		return struct{}{}, routes.Error(http.StatusNotFound, "not_found", "theme not found")
	}

	activeID, err := infra.WithPGReadTimeout(ctx, func(dbCtx context.Context) (string, error) {
		return themefs.ReadActiveID(dbCtx, h.store)
	})
	if err != nil {
		return struct{}{}, routes.Error(http.StatusServiceUnavailable, "db_error", "failed to load active theme")
	}
	if activeID == id {
		return struct{}{}, routes.Error(http.StatusConflict, "active_theme_not_deletable", "active theme cannot be deleted")
	}

	if err := h.themes.RemoveCustom(id); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return struct{}{}, routes.Error(http.StatusNotFound, "not_found", "theme not found")
		}
		h.logger.Warn(ctx, "failed to remove theme files", err, slog.String("theme_id", id))
		return struct{}{}, routes.Error(http.StatusInternalServerError, "theme_storage_unavailable", "failed to delete theme files")
	}

	return struct{}{}, nil
}
