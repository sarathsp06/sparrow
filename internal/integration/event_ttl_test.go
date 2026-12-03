//go:build integration

package integration

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sarathsp06/sparrow/server"
)

// pushExpiring pushes an event with the given expiry fields (ttl_seconds,
// expires_at) and returns its id.
func pushExpiring(t *testing.T, c *restClient, ctx context.Context, consumer, eventName string, expiry map[string]any) string {
	t.Helper()
	body := map[string]any{"payload": expiry}
	for k, v := range expiry {
		body[k] = v
	}
	var out struct {
		EventID string `json:"event_id"`
	}
	resp, err := c.post(ctx, "/v1/consumers/"+consumer+"/events?event="+eventName, body, &out)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	return out.EventID
}

func settled(d templateDelivery) bool { return d.Status == "expired" || d.Status == "success" }

// expires_at is fixed at push: when the fan-out runs late (here, the queue
// starts after the deadline, as after an outage or a restart), the delivery
// expires. ttl_seconds keeps counting from fan-out.
func TestEventTTL_ExpiresAtHoldsThroughLateFanOut(t *testing.T) {
	ctx := context.Background()
	databaseURL, _ := setupTestDB(t, ctx)
	t.Setenv("DATABASE_URL", databaseURL)
	t.Setenv("SPARROW_ENCRYPTION_KEYS", "main=0000000000000000000000000000000000000000000000000000000000000000")
	t.Setenv("SPARROW_ENCRYPTION_PRIMARY_KEY_ID", "main")
	t.Setenv("SPARROW_METRICS_ENABLED", "false")
	t.Setenv("SPARROW_TLS_REVOCATION", "off")
	t.Setenv("SPARROW_ALLOW_PRIVATE_NETWORKS", "true") // the receiver is an httptest server on 127.0.0.1

	srv, err := server.New(ctx)
	require.NoError(t, err)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(func() {
		ts.Close()
		shutdownCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	})
	c := newRESTClient(t, &testEnv{baseURL: ts.URL})
	const consumer = "ttl-fanout"

	receiver, rec := startBodyRecorder(t)
	registerEventType(t, c, ctx, "alert.raised")
	registerWebhookPipeline(t, c, ctx, consumer, "alert.raised", receiver.URL, 0)

	// Pushed while no queue worker runs, so none fans out yet.
	deadline := pushExpiring(t, c, ctx, consumer, "alert.raised", map[string]any{"expires_at": time.Now().Add(2 * time.Second).Format(time.RFC3339Nano)})
	later := pushExpiring(t, c, ctx, consumer, "alert.raised", map[string]any{"expires_at": time.Now().Add(2 * time.Minute).Format(time.RFC3339Nano)})
	ttl := pushExpiring(t, c, ctx, consumer, "alert.raised", map[string]any{"ttl_seconds": 2})
	time.Sleep(3 * time.Second)
	require.NoError(t, srv.Start(ctx))

	assert.Equal(t, "expired", waitForDelivery(t, c, ctx, consumer, deadline, settled).Status, "the deadline passed before the fan-out")
	assert.Equal(t, "success", waitForDelivery(t, c, ctx, consumer, later, settled).Status)
	assert.Equal(t, "success", waitForDelivery(t, c, ctx, consumer, ttl, settled).Status, "ttl_seconds counts from fan-out")
	assert.Len(t, rec.all(), 2)
}

// respect_ttl on the retry routes releases deliveries a pause held with
// their expiry: one whose TTL passed during the pause expires instead of
// being sent. Without it (and with no body at all) a retry sends it, as
// before.
func TestEventTTL_RespectTTLOnRetries(t *testing.T) {
	env := setupEnv(t)
	c := newRESTClient(t, env)
	ctx := context.Background()
	const consumer = "ttl-pause"

	receiver, rec := startBodyRecorder(t)
	registerEventType(t, c, ctx, "alert.raised")
	webhookID := registerWebhookPipeline(t, c, ctx, consumer, "alert.raised", receiver.URL, 0)
	resp, err := c.post(ctx, "/v1/consumers/"+consumer+"/webhooks/"+webhookID+":pause", nil, nil)
	require.NoError(t, err)
	require.Equal(t, http.StatusNoContent, resp.StatusCode)

	short := map[string]any{"ttl_seconds": 2}
	plain := pushExpiring(t, c, ctx, consumer, "alert.raised", short)
	single := pushExpiring(t, c, ctx, consumer, "alert.raised", short)
	global := pushExpiring(t, c, ctx, consumer, "alert.raised", short)
	batched := pushExpiring(t, c, ctx, consumer, "alert.raised", short)
	long := pushExpiring(t, c, ctx, consumer, "alert.raised", map[string]any{"ttl_seconds": 120})
	held := map[string]string{}
	for _, id := range []string{plain, single, global, batched, long} {
		held[id] = waitForDelivery(t, c, ctx, consumer, id, func(d templateDelivery) bool { return d.Status == "paused" }).DeliveryID
	}
	time.Sleep(3 * time.Second) // the 2 s TTLs pass during the pause

	resp, err = c.post(ctx, "/v1/consumers/"+consumer+"/webhooks/"+webhookID+":resume", nil, nil)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)

	retry := func(path string, body any) {
		t.Helper()
		resp, err := c.post(ctx, path, body, nil)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, resp.StatusCode, path)
	}
	retry("/v1/consumers/"+consumer+"/deliveries/"+held[plain]+":retry", nil)
	assert.Equal(t, "success", waitForDelivery(t, c, ctx, consumer, plain, settled).Status, "a retry without a body ignores the TTL, as before")

	retry("/v1/consumers/"+consumer+"/deliveries/"+held[single]+":retry", map[string]any{"respect_ttl": true})
	assert.Equal(t, "expired", waitForDelivery(t, c, ctx, consumer, single, settled).Status)

	retry("/v1/deliveries/"+held[global]+":retry", map[string]any{"respect_ttl": true})
	assert.Equal(t, "expired", waitForDelivery(t, c, ctx, consumer, global, settled).Status)

	var list struct {
		RetryID string `json:"retry_id"`
	}
	q := url.Values{"status": {"paused"}, "webhook_id": {webhookID}, "prepare_retry": {"true"}}
	_, err = c.get(ctx, "/v1/consumers/"+consumer+"/deliveries?"+q.Encode(), &list)
	require.NoError(t, err)
	require.NotEmpty(t, list.RetryID)
	resp, err = c.post(ctx, "/v1/consumers/"+consumer+"/deliveries:retryBatch", map[string]any{"retry_id": list.RetryID, "respect_ttl": true}, nil)
	require.NoError(t, err)
	require.Equal(t, http.StatusAccepted, resp.StatusCode)
	assert.Equal(t, "expired", waitForDelivery(t, c, ctx, consumer, batched, settled).Status)
	assert.Equal(t, "success", waitForDelivery(t, c, ctx, consumer, long, settled).Status, "a delivery still within its TTL is sent")

	assert.Len(t, rec.all(), 2, "only the plain retry and the event within its TTL reached the receiver")
}
