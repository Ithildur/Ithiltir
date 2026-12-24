package node

import (
	"bytes"
	"encoding/json/v2"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"dash/internal/config"
	"dash/internal/metrics"
	"dash/internal/model"
	"dash/internal/nodeingest"
	"dash/internal/store"
	"dash/internal/virt"
	"github.com/Ithildur/EiluneKit/http/routes"
)

func TestFailedAuthLimitCountsOnlyEntryFailures(t *testing.T) {
	st := store.New(nil, nil, time.UTC, nil)
	syncSecret := func(secret string) {
		t.Helper()
		if err := st.Node.SyncServerCache(t.Context(), model.Server{ID: 1, Secret: secret}); err != nil {
			t.Fatal(err)
		}
	}
	syncSecret("valid")
	ingest := nodeingest.New(st.Node, st.Metric, st.Front, st.Alert, nil, 0)
	root := routes.NewBlueprint()
	root.Include("/api/node", Router(ingest, nil))
	router, err := routes.NewHandler(root.Routes(), routes.HandlerOptions{})
	if err != nil {
		t.Fatal(err)
	}
	post := func(path, addr, secret string, body io.Reader, want int) {
		t.Helper()
		r := httptest.NewRequest(http.MethodPost, "/api/node/"+path, body)
		r.RemoteAddr = addr
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-Node-Secret", secret)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s from %s: %d %s, want %d", path, addr, w.Code, w.Body, want)
		}
	}

	const addr = "192.0.2.1:1234"
	// A secret rotated while decoding must fail the write without consuming a slot.
	now := time.Now().UTC()
	snapshot := virt.Snapshot{
		Schema: 1, Provider: "pve", Host: "pve", CollectedAt: now,
		LastSuccessAt: &now, TTLSeconds: 90, Status: "ok", VMs: []virt.VM{},
	}
	raw, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	post("virt", addr, "valid", &rotatingReport{bytes.NewReader(raw), func() { syncSecret("rotated") }}, http.StatusUnauthorized)

	for range config.NodeRateLimitRequests {
		post("metrics", addr, "wrong", strings.NewReader("{"), http.StatusUnauthorized)
	}
	post("static", addr, "rotated", strings.NewReader("{"), http.StatusBadRequest)
	post("virt", addr, "wrong", nil, http.StatusTooManyRequests)
	post("identity", "192.0.3.1:1234", "wrong", nil, http.StatusUnauthorized)

	// Even with an exhausted entry quota the write must be rejected with 401.
	report := metrics.NodeReport{Version: "1.0.0", Hostname: "node", Timestamp: now}
	report.Metrics.System = metrics.SystemMetrics{Uptime: "1s", UptimeSeconds: 1}
	body, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	post("metrics", addr, "rotated", &rotatingReport{bytes.NewReader(body), func() { syncSecret("new") }}, http.StatusUnauthorized)
}

type rotatingReport struct {
	io.Reader
	rotate func()
}

func (r *rotatingReport) Read(p []byte) (int, error) {
	if r.rotate != nil {
		r.rotate()
		r.rotate = nil
	}
	return r.Reader.Read(p)
}
