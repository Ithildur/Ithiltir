package themes

import (
	"context"
	"net/http"
	"time"

	"dash/internal/config"
	"dash/internal/http/httperr"
	themefs "dash/internal/theme"
)

type packageView struct {
	themefs.Manifest
	Deprecated bool    `json:"deprecated"`
	BuiltIn    bool    `json:"built_in"`
	Active     bool    `json:"active"`
	Deletable  bool    `json:"deletable"`
	Missing    bool    `json:"missing"`
	Broken     bool    `json:"broken"`
	HasPreview bool    `json:"has_preview"`
	CreatedAt  *string `json:"created_at"`
	UpdatedAt  *string `json:"updated_at"`
}

func (h *handler) loadActiveThemeState(ctx context.Context) (themefs.Active, error) {
	dbCtx, cancel := context.WithTimeout(ctx, config.PGReadTimeout)
	defer cancel()
	return themefs.ResolveActive(dbCtx, h.store, h.themes)
}

func (h *handler) saveActiveThemeID(ctx context.Context, id string) error {
	dbCtx, cancel := context.WithTimeout(ctx, config.PGWriteTimeout)
	defer cancel()
	return themefs.SaveActiveID(dbCtx, h.store, id)
}

func writeInvalidPackage(w http.ResponseWriter, err error) {
	httperr.Write(w, http.StatusBadRequest, "invalid_theme_package", err.Error())
}

func unavailableView(id string) packageView {
	manifest := themefs.Manifest{
		FormatVersion: themefs.PackageFormat,
		ID:            id,
		Name:          id,
		Layout:        themefs.DefaultLayout(),
	}
	return packageView{Manifest: manifest}
}

func formatTimePtr(value *time.Time) *string {
	if value == nil || value.IsZero() {
		return nil
	}
	return new(value.UTC().Format(time.RFC3339))
}
