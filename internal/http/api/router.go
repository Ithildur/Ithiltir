package api

import (
	"fmt"
	"net/http"
	"net/netip"

	kitauth "github.com/Ithildur/EiluneKit/auth"
	authhttp "github.com/Ithildur/EiluneKit/auth/http"
	authjwt "github.com/Ithildur/EiluneKit/auth/jwt"
	"github.com/Ithildur/EiluneKit/http/routes"

	"dash/internal/config"
	updater "dash/internal/dashupdate"
	adminapi "dash/internal/http/api/admin"
	authapi "dash/internal/http/api/auth"
	frontapi "dash/internal/http/api/front"
	metricsapi "dash/internal/http/api/metrics"
	nodeapi "dash/internal/http/api/node"
	statisticsapi "dash/internal/http/api/statistics"
	versionapi "dash/internal/http/api/version"
	virtapi "dash/internal/http/api/virt"
	"dash/internal/http/request"
	"dash/internal/nodeingest"
	"dash/internal/nodesession"
	"dash/internal/store"
	themefs "dash/internal/theme"
	trafficjob "dash/internal/traffic"
)

// Dependencies holds shared dependencies for HTTP handlers.
type Dependencies struct {
	Stores         *store.Stores
	Auth           *authjwt.Manager
	Theme          *themefs.Store
	TrafficRebuild *trafficjob.RebuildRunner
	DashUpdate     *updater.Runner
	NodeIngest     *nodeingest.Receiver
	NodeSessions   *nodesession.Hub
}

const passwordOnlyAuthUserID = "dash-admin"

// Router returns API routes for the parent to mount.
func Router(cfg *config.Config, deps Dependencies) (*routes.Blueprint, error) {
	trustedProxies := append([]netip.Prefix(nil), cfg.HTTP.TrustedProxyPrefixes...)
	authHandler, err := newAuthHandler(cfg.Auth.Password, deps.Auth, trustedProxies)
	if err != nil {
		return nil, err
	}
	bearer, err := authhttp.RequireBearer(deps.Auth)
	if err != nil {
		return nil, fmt.Errorf("api: build bearer middleware: %w", err)
	}
	optionalBearer, err := request.OptionalBearer(deps.Auth)
	if err != nil {
		return nil, fmt.Errorf("api: build optional bearer middleware: %w", err)
	}

	// Keep Kit's authentication error codes independent of Dash's binding errors.
	root := routes.NewBlueprint()
	root.Add(authHandler.Routes()...)
	r := routes.NewBlueprint(routes.DefaultBindingErrorMapper(bindingError))
	r.Include("/version", versionapi.Router())
	r.Include("/admin", adminapi.Router(deps.Stores, cfg, deps.Theme, deps.TrafficRebuild, deps.DashUpdate, deps.NodeSessions), routes.IncludeAuth(routes.AuthRequired), routes.IncludeMiddleware(bearer))
	// Node handlers authenticate X-Node-Secret independently of bearer sessions.
	r.Include("/node", nodeapi.Router(deps.NodeIngest, trustedProxies))
	r.Include("/front", frontapi.Router(deps.Stores, cfg.App.EffectiveNodeOfflineThreshold(), optionalBearer))
	r.Include("/metrics", metricsapi.Router(deps.Stores, cfg.App.EffectiveLocation(), optionalBearer))
	r.Include("/statistics", statisticsapi.Router(deps.Stores, cfg.App.EffectiveLocation(), bearer, optionalBearer))
	r.Include("/virt", virtapi.Router(deps.Stores, deps.NodeSessions), routes.IncludeAuth(routes.AuthOptional), routes.IncludeMiddleware(optionalBearer))
	root.Add(r.Routes()...)
	return root, nil
}

func bindingError(_ *http.Request, f routes.BindingError) error {
	switch {
	case f.Source == routes.SourcePath && f.Name == "id":
		return routes.Error(http.StatusBadRequest, "invalid_id", "invalid id")
	case f.Kind == routes.InvalidJSON || f.Source == routes.SourceQuery:
		return routes.Error(http.StatusBadRequest, "invalid_request", "invalid request")
	default:
		return nil
	}
}

func newAuthHandler(password string, auth authhttp.TokenManager, trustedProxies []netip.Prefix) (*authhttp.Handler, error) {
	if err := config.ValidateAdminPassword(password); err != nil {
		return nil, fmt.Errorf("api: invalid admin password: %w", err)
	}
	authenticator, err := kitauth.NewStaticPassword(passwordOnlyAuthUserID, password)
	if err != nil {
		return nil, fmt.Errorf("api: invalid admin password: %w", err)
	}

	return authapi.NewHandler(auth, authhttp.Options{
		LoginAuthenticator: authenticator,
		BasePath:           new("/auth"),
		RefreshCookiePath:  "/api/auth",
		CookieSameSite:     http.SameSiteStrictMode,
		TrustedProxies:     trustedProxies,
	})
}
