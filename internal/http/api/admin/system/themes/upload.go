package themes

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"dash/internal/config"
	themefs "dash/internal/theme"
	"github.com/Ithildur/EiluneKit/http/middleware"
	"github.com/Ithildur/EiluneKit/http/response"
	"github.com/Ithildur/EiluneKit/http/routes"
)

const maxThemeArchiveBytes int64 = themefs.ArchiveMaxBytes
const maxThemeMultipartBytes int64 = maxThemeArchiveBytes + 1<<20

func uploadRoute(r *routes.Blueprint, h *handler) {
	r.Post("/upload", "Upload theme package", h.uploadHandler,
		routes.Use(h.uploadDeadline, middleware.LimitBody(maxThemeMultipartBytes)),
		routes.SuccessStatus(http.StatusCreated))
}

func (h *handler) uploadDeadline(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		deadline := time.Now().Add(config.ThemeUploadTimeout)
		controller := http.NewResponseController(w)
		if err := controller.SetReadDeadline(deadline); err != nil && !errors.Is(err, http.ErrNotSupported) {
			h.logger.Warn(r.Context(), "set theme upload read deadline failed", err)
			response.WriteJSONError(w, http.StatusInternalServerError, "theme_storage_unavailable", "failed to initialize theme upload")
			return
		}
		if err := controller.SetWriteDeadline(deadline); err != nil && !errors.Is(err, http.ErrNotSupported) {
			h.logger.Warn(r.Context(), "set theme upload write deadline failed", err)
			response.WriteJSONError(w, http.StatusInternalServerError, "theme_storage_unavailable", "failed to initialize theme upload")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (h *handler) uploadHandler(ctx context.Context, _ struct{}) (packageView, error) {
	r := routes.HTTP(ctx).Request
	invalidArchive := func() error {
		return routes.Error(http.StatusBadRequest, "invalid_theme_package", fmt.Sprintf("theme package must be a zip file up to %d MiB", maxThemeArchiveBytes>>20))
	}
	if err := r.ParseMultipartForm(maxThemeArchiveBytes); err != nil {
		return packageView{}, invalidArchive()
	}
	defer r.MultipartForm.RemoveAll()

	file, _, err := r.FormFile("file")
	if err != nil {
		return packageView{}, routes.Error(http.StatusBadRequest, "invalid_theme_package", "file is required")
	}
	defer file.Close()

	raw, err := io.ReadAll(io.LimitReader(file, maxThemeArchiveBytes+1))
	if err != nil {
		return packageView{}, routes.Error(http.StatusBadRequest, "invalid_theme_package", "failed to read uploaded file")
	}
	if int64(len(raw)) > maxThemeArchiveBytes {
		return packageView{}, invalidArchive()
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	pkg, err := h.themes.InstallZip(raw)
	if err != nil {
		if errors.Is(err, themefs.ErrInvalidPackage) {
			return packageView{}, routes.Error(http.StatusBadRequest, "invalid_theme_package", err.Error())
		}
		h.logger.Warn(ctx, "failed to install theme package", err)
		return packageView{}, routes.Error(http.StatusInternalServerError, "theme_storage_unavailable", "failed to install theme")
	}
	if pkg.CleanupWarning != nil {
		h.logger.Warn(ctx,
			"theme installed but previous backup cleanup failed",
			pkg.CleanupWarning,
			slog.String("theme_id", pkg.Manifest.ID),
		)
	}

	active := false
	deletable := true
	if state, err := h.loadActiveThemeState(ctx); err == nil {
		selected := pkg.Manifest.ID == state.ConfiguredID
		active = selected && state.State == themefs.ActiveReady
		deletable = !selected
	} else {
		h.logger.Warn(ctx,
			"failed to resolve active theme after upload",
			err,
			slog.String("theme_id", pkg.Manifest.ID),
		)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	return packageView{
		Manifest:   pkg.Manifest,
		Active:     active,
		Deletable:  deletable,
		HasPreview: pkg.HasPreview,
		CreatedAt:  &now,
		UpdatedAt:  &now,
	}, nil
}
