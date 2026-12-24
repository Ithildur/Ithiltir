package node

import (
	"context"
	"errors"
	"net/http"
	"net/netip"
	"time"

	"github.com/Ithildur/EiluneKit/http/middleware"
	"github.com/Ithildur/EiluneKit/http/response"
	"github.com/Ithildur/EiluneKit/http/routes"

	"dash/internal/config"
	"dash/internal/http/request"
	"dash/internal/infra"
	"dash/internal/nodeingest"
)

// Only failed entry checks consume the subnet budget. Writes recheck credentials independently.
func failedAuthHandler(trustedProxies []netip.Prefix) http.Handler {
	unauthorized := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		response.WriteJSONError(w, http.StatusUnauthorized, "unauthorized", "unauthorized")
	})
	return middleware.RateLimit(middleware.RateLimitOptions{
		Requests: config.NodeRateLimitRequests,
		Window:   config.NodeRateLimitWindow,
		KeyFunc: middleware.RateLimitKeyByIP(24, 40, middleware.RateLimitKeyOptions{
			TrustedProxies: append([]netip.Prefix(nil), trustedProxies...),
		}),
	})(unauthorized)
}

// A nonzero timeout includes authentication, body decoding and the write.
func (h *handler) requireNode(timeout time.Duration) routes.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			receivedAt := time.Now().UTC()
			ctx := r.Context()
			if timeout > 0 {
				var cancel context.CancelFunc
				ctx, cancel = context.WithDeadline(ctx, receivedAt.Add(timeout))
				defer cancel()
			}

			server, err := h.ingest.Authenticate(ctx, r.Header.Get(request.NodeSecretHeader))
			if err != nil {
				if failure, ok := errors.AsType[*nodeingest.Error](err); ok && failure.Code == "unauthorized" {
					h.failedAuth.ServeHTTP(w, r)
					return
				}
				response.WriteJSONError(w, http.StatusServiceUnavailable, "service_unavailable", "service unavailable")
				return
			}
			ip, _ := request.NodeIP(r)
			ctx = request.WithNode(ctx, &request.NodeReceipt{Server: server, ReceivedAt: receivedAt, IP: ip})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func ingestError(ctx context.Context, err error) error {
	if failure, ok := errors.AsType[*nodeingest.Error](err); ok {
		switch failure.Code {
		case "unauthorized":
			return routes.Error(http.StatusUnauthorized, "unauthorized", "unauthorized")
		case "invalid_metrics":
			return routes.Error(http.StatusUnprocessableEntity, "invalid_metrics", "invalid metrics")
		case "invalid_static_payload":
			return routes.Error(http.StatusUnprocessableEntity, "invalid_static_payload", "invalid static payload")
		case "service_unavailable":
			return routes.Error(http.StatusServiceUnavailable, "service_unavailable", "service unavailable")
		}
	}
	infra.WithModule("node").Error(ctx, "unexpected error", err)
	return routes.Error(http.StatusInternalServerError, "internal_error", "internal error")
}
