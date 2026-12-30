//go:build integration

package integration

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/sarathsp06/sparrow/server"
)

// pushWithTTL pushes an event with ttl_seconds and returns its id.
func pushWithTTL(t *testing.T, c *restClient, ctx context.Context, consumer, eventName string, ttl int) string {
	t.Helper()
	var out struct {
		EventID string `json:"event_id"`
	}
	resp, err := c.post(ctx, "/v1/consumers/"+consumer+"/events?event="+eventName,
		map[string]any{"payload": map[string]any{"n": 1}, "ttl_seconds": ttl}, &out)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	return out.EventID
}

// An event that waits for its fan-out (here: pushed before the queue starts)
// keeps the deadline set at the push; the late fan-out does not restart it.
func TestEventTTL_LateFanOutKeepsDeadline(t *testing.T) {
	ctx := context.Background()
	databaseURL, _ := setupTestDB(t, ctx)
	t.Setenv("DATABASE_URL", databaseURL)
	t.Setenv("SPARROW_ENCRYPTION_KEYS", "main=0000000000000000000000000000000000000000000000000000000000000000")
	t.Setenv("SPARROW_ENCRYPTION_PRIMARY_KEY_ID", "main")
	t.Setenv("SPARROW_METRICS_ENABLED", "false")
	t.Setenv("SPARROW_TLS_REVOCATION", "off")
	t.Setenv("SPARROW_ALLOW_PRIVATE_NETWORKS", "true")

	srv, err := server.New(ctx)
	require.NoError(t, err)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(func() {
		ts.Close()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	})
	c := &restClient{t: t, baseURL: ts.URL, http: http.DefaultClient}

	receiver, rec := startBodyRecorder(t)
	registerEventType(t, c, ctx, "alert.raised")
	registerWebhookPipeline(t, c, ctx, "ttl-late", "alert.raised", receiver.URL, 0)
	eventID := pushWithTTL(t, c, ctx, "ttl-late", "alert.raised", 2)

	time.Sleep(3 * time.Second) // the TTL runs out before anything fans out
	require.NoError(t, srv.Start(ctx))

	waitForDelivery(t, c, ctx, "ttl-late", eventID, func(d templateDelivery) bool { return d.Status == "expired" })
	require.Empty(t, rec.all(), "nothing is sent after the event's deadline")
}

// Releasing a delivery held by a pause keeps its event's deadline; retrying a
// failed delivery past it still sends it, as a deliberate resend.
func TestEventTTL_ReleasingHeldDeliveryKeepsDeadline(t *testing.T) {
	env := setupEnv(t)
	c := newRESTClient(t, env)
	ctx := context.Background()
	registerEventType(t, c, ctx, "alert.raised")

	// Held by a pause, released after the deadline: expires, never sent.
	receiver, rec := startBodyRecorder(t)
	webhookID := registerWebhookPipeline(t, c, ctx, "ttl-held", "alert.raised", receiver.URL, 0)
	resp, err := c.post(ctx, "/v1/consumers/ttl-held/webhooks/"+webhookID+":pause", nil, nil)
	require.NoError(t, err)
	require.Equal(t, http.StatusNoContent, resp.StatusCode)
	held := pushWithTTL(t, c, ctx, "ttl-held", "alert.raised", 2)
	waitForDelivery(t, c, ctx, "ttl-held", held, func(d templateDelivery) bool { return d.Status == "paused" })
	time.Sleep(3 * time.Second)
	resp, err = c.post(ctx, "/v1/consumers/ttl-held/webhooks/"+webhookID+":resume", nil, nil)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	resp, err = c.post(ctx, "/v1/consumers/ttl-held/deliveries:retry", map[string]any{"webhook_id": webhookID}, nil)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	waitForDelivery(t, c, ctx, "ttl-held", held, func(d templateDelivery) bool { return d.Status == "expired" })
	require.Empty(t, rec.all(), "a released delivery past its deadline is not sent")

	// Failed, retried after the deadline: sent.
	var calls atomic.Int32
	flaky := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(flaky.Close)
	flakyID := registerWebhookPipeline(t, c, ctx, "ttl-failed", "alert.raised", flaky.URL, 0)
	failed := pushWithTTL(t, c, ctx, "ttl-failed", "alert.raised", 2)
	waitForDelivery(t, c, ctx, "ttl-failed", failed, func(d templateDelivery) bool { return d.Status == "failed" })
	time.Sleep(3 * time.Second)
	resp, err = c.post(ctx, "/v1/consumers/ttl-failed/deliveries:retry", map[string]any{"webhook_id": flakyID}, nil)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	waitForDelivery(t, c, ctx, "ttl-failed", failed, func(d templateDelivery) bool { return d.Status == "success" })
}
