package themes

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"dash/internal/config"
	"dash/internal/http/httperr"
	themefs "dash/internal/theme"
	"github.com/Ithildur/EiluneKit/http/response"
	"github.com/Ithildur/EiluneKit/http/routes"
)

const maxThemeArchiveBytes int64 = themefs.ArchiveMaxBytes
const maxThemeMultipartBytes int64 = maxThemeArchiveBytes + 1<<20

func uploadRoute(r *routes.Blueprint, h *handler) {
	r.Post(
		"/upload",
		"Upload theme package",
		h.uploadHandler,
	)
}

func (h *handler) uploadHandler(w http.ResponseWriter, r *http.Request) {
	deadline := time.Now().Add(config.ThemeUploadTimeout)
	controller := http.NewResponseController(w)
	if err := controller.SetReadDeadline(deadline); err != nil && !errors.Is(err, http.ErrNotSupported) {
		h.logger.Warn(r.Context(), "set theme upload read deadline failed", err)
		httperr.Write(w, http.StatusInternalServerError, "theme_storage_unavailable", "failed to initialize theme upload")
		return
	}
	if err := controller.SetWriteDeadline(deadline); err != nil && !errors.Is(err, http.ErrNotSupported) {
		h.logger.Warn(r.Context(), "set theme upload write deadline failed", err)
		httperr.Write(w, http.StatusInternalServerError, "theme_storage_unavailable", "failed to initialize theme upload")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxThemeMultipartBytes)
	if err := r.ParseMultipartForm(maxThemeArchiveBytes); err != nil {
		writeInvalidPackage(w, fmt.Errorf("theme package must be a zip file up to %d MiB", maxThemeArchiveBytes>>20))
		return
	}
	defer r.MultipartForm.RemoveAll()

	file, _, err := r.FormFile("file")
	if err != nil {
		writeInvalidPackage(w, errors.New("file is required"))
		return
	}
	defer file.Close()

	raw, err := io.ReadAll(io.LimitReader(file, maxThemeArchiveBytes+1))
	if err != nil {
		writeInvalidPackage(w, errors.New("failed to read uploaded file"))
		return
	}
	if int64(len(raw)) > maxThemeArchiveBytes {
		writeInvalidPackage(w, fmt.Errorf("theme package must be a zip file up to %d MiB", maxThemeArchiveBytes>>20))
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	pkg, err := h.themes.InstallZip(raw)
	if err != nil {
		if errors.Is(err, themefs.ErrInvalidPackage) {
			writeInvalidPackage(w, err)
			return
		}
		h.logger.Warn(r.Context(), "failed to install theme package", err)
		httperr.Write(w, http.StatusInternalServerError, "theme_storage_unavailable", "failed to install theme")
		return
	}
	if pkg.CleanupWarning != nil {
		h.logger.Warn(r.Context(),
			"theme installed but previous backup cleanup failed",
			pkg.CleanupWarning,
			slog.String("theme_id", pkg.Manifest.ID),
		)
	}

	active := false
	deletable := true
	if state, err := h.loadActiveThemeState(r.Context()); err == nil {
		selected := pkg.Manifest.ID == state.ConfiguredID
		active = selected && state.State == themefs.ActiveReady
		deletable = !selected
	} else {
		h.logger.Warn(r.Context(),
			"failed to resolve active theme after upload",
			err,
			slog.String("theme_id", pkg.Manifest.ID),
		)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	response.WriteJSON(w, http.StatusCreated, packageView{
		Manifest:   pkg.Manifest,
		Active:     active,
		Deletable:  deletable,
		HasPreview: pkg.HasPreview,
		CreatedAt:  &now,
		UpdatedAt:  &now,
	})
}
