package nodeid

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"dash/internal/config"
	"dash/internal/http/request"
	"dash/internal/nodeupdate"
	nodestore "dash/internal/store/node"
	appversion "dash/internal/version"
	"github.com/Ithildur/EiluneKit/http/routes"

	"gorm.io/gorm"
)

const nodeUpgradeUnsupportedMessage = "node version must be >= " + appversion.NodeSelfUpdateMin + " to use automatic update delivery; update manually"

func upgradeRoute(r *routes.Blueprint, h *handler) {
	r.Post(
		"/upgrade",
		"Upgrade node agent",
		h.upgradeHandler,
	)
}

func (h *handler) upgradeHandler(ctx context.Context, in request.IDPath) (struct{}, error) {
	id := in.ID
	target := strings.TrimSpace(appversion.BundledNodeString())
	if target == "" || target == "unknown" {
		return struct{}{}, routes.Error(http.StatusConflict, "node_version_unavailable", "bundled node version is unavailable")
	}
	if err := appversion.ValidateNodeVersion(target); err != nil {
		return struct{}{}, routes.Error(http.StatusConflict, "invalid_node_version", "bundled node version is invalid")
	}

	platform, err := h.loadAgentPlatform(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return struct{}{}, routes.Error(http.StatusNotFound, "not_found", "node not found")
		}
		return struct{}{}, routes.Error(http.StatusServiceUnavailable, "db_error", "failed to fetch node")
	}
	if !canRequestAgentUpdate(platform.Version) {
		return struct{}{}, routes.Error(http.StatusConflict, "node_upgrade_unsupported", nodeUpgradeUnsupportedMessage)
	}
	asset, err := nodeupdate.BundledAsset(h.config, platform.OS, platform.Arch)
	if err != nil {
		return struct{}{}, assetError(err)
	}
	updateURL, err := h.legacyUpdateURL(asset.URL)
	if err != nil {
		return struct{}{}, routes.Error(http.StatusServiceUnavailable, "node_upgrade_grant_error", "failed to prepare node update download")
	}
	update := nodestore.AgentUpdateTarget{
		Version: target,
		URL:     updateURL,
		SHA256:  asset.SHA256,
		Size:    asset.Size,
	}

	h.store.RequestAgentUpdate(id, update)

	return struct{}{}, nil
}

func (h *handler) legacyUpdateURL(rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("parse update url: %w", err)
	}
	token, err := h.store.GrantDeployAccess(u.Path)
	if err != nil {
		return "", err
	}
	q := u.Query()
	q.Set(request.DeployGrantQuery, token)
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func (h *handler) loadAgentPlatform(ctx context.Context, id int64) (nodestore.AgentPlatform, error) {
	dbCtx, cancel := context.WithTimeout(ctx, config.PGReadTimeout)
	defer cancel()
	return h.store.AgentPlatform(dbCtx, id)
}

func canRequestAgentUpdate(current string) bool {
	ok, err := appversion.SupportsNodeSelfUpdate(current)
	return err == nil && ok
}

func assetError(err error) error {
	switch {
	case errors.Is(err, nodeupdate.ErrMissingPlatform):
		return routes.Error(http.StatusConflict, "node_platform_unknown", "node platform is unknown")
	case errors.Is(err, nodeupdate.ErrUnsupportedPlatform):
		return routes.Error(http.StatusConflict, "node_platform_unsupported", "node platform is unsupported")
	case errors.Is(err, nodeupdate.ErrAssetNotFound):
		return routes.Error(http.StatusConflict, "node_asset_missing", "node update asset is missing")
	default:
		return routes.Error(http.StatusServiceUnavailable, "node_asset_error", "failed to prepare node update asset")
	}
}
