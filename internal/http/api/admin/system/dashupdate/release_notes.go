package dashupdate

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/Ithildur/EiluneKit/http/routes"
)

type releaseNotesView struct {
	SourceURL string `json:"source_url"`
	HTML      string `json:"html"`
}

type releaseNotesRequest struct {
	Lang string `query:"lang"`
}

func releaseNotesRoute(r *routes.Blueprint, h *handler) {
	r.Get(
		"/release-notes",
		"Get Dash release notes document",
		h.releaseNotesHandler,
	)
}

func (h *handler) releaseNotesHandler(ctx context.Context, in releaseNotesRequest) (releaseNotesView, error) {
	sourceURL, ok := releaseNotesURL(in.Lang)
	if !ok {
		return releaseNotesView{}, routes.Error(http.StatusBadRequest, "invalid_fields", "invalid lang")
	}
	html, err := h.fetchReleaseNotes(ctx, sourceURL)
	if err != nil {
		return releaseNotesView{}, routes.Error(http.StatusBadGateway, "release_notes_fetch_failed", "failed to fetch release notes")
	}

	return releaseNotesView{
		SourceURL: sourceURL,
		HTML:      html,
	}, nil
}

func releaseNotesURL(lang string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "zh":
		return "https://www.ithiltir.dev/docs/ReleaseNotes", true
	case "en":
		return "https://www.ithiltir.dev/en/docs/ReleaseNotes", true
	default:
		return "", false
	}
}

func (h *handler) fetchReleaseNotes(ctx context.Context, sourceURL string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, sourceURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "text/html")
	req.Header.Set("User-Agent", "Ithiltir-Dash")

	resp, err := h.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return "", fmt.Errorf("release notes status: %s", resp.Status)
	}

	limited := io.LimitReader(resp.Body, releaseNotesMaxBytes+1)
	body, err := io.ReadAll(limited)
	if err != nil {
		return "", err
	}
	if len(body) > releaseNotesMaxBytes {
		return "", fmt.Errorf("release notes response too large")
	}
	return string(body), nil
}
