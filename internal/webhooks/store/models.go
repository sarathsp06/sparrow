package store

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

// WebhookHealth represents the health status of a webhook
type WebhookHealth string

const (
	HealthHealthy   WebhookHealth = "healthy"   // Recent deliveries successful
	HealthDegraded  WebhookHealth = "degraded"  // Some failures but not critical
	HealthUnhealthy WebhookHealth = "unhealthy" // High failure rate or consecutive failures
	HealthUnknown   WebhookHealth = "unknown"   // No recent delivery attempts
)

// CatchAllEventName is the special event_name value used in event_subscriptions
// to indicate a catch-all subscription that receives every event in the consumer.
const CatchAllEventName = "*"

// NoExpiryTime is the sentinel value used for ExpiresAt when TTL=0 (no expiry).
// Deliveries with this expiry are never considered expired by the worker.
// Also used for manual retries (see WebhookDelivery.RetryExpiry).
var NoExpiryTime = time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC)

// SignatureType controls which signing scheme is used for webhook deliveries.
type SignatureType string

const (
	SignatureTypeHMAC    SignatureType = "hmac"    // HMAC-SHA256 only (v1, prefix)
	SignatureTypeEd25519 SignatureType = "ed25519" // Ed25519 only (v1a, prefix)
)

// WebhookRegistration represents a registered webhook
type WebhookRegistration struct {
	ID       uuid.UUID `json:"id" db:"id"`
	TenantID uuid.UUID `json:"tenant_id" db:"tenant_id"`
	Consumer string    `json:"consumer" db:"consumer"`
	// Events removed in favor of EventSubscription
	URL         string        `json:"url" db:"url"`
	Headers     JSONStringMap `json:"headers" db:"headers"`
	Timeout     int           `json:"timeout" db:"timeout"`
	Active      bool          `json:"active" db:"active"`
	Description string        `json:"description" db:"description"`
	Health      WebhookHealth `json:"health" db:"health"`
	// HTTP Configuration
	MaxRetries          int `json:"max_retries" db:"max_retries"`
	RetryBackoffSeconds int `json:"retry_backoff_seconds" db:"retry_backoff_seconds"`
	// CaptureResponseBody controls stored response body size: false = up to 1 KB, true = up to 1 MB.
	CaptureResponseBody   bool          `json:"capture_response_body" db:"capture_response_body"`
	FollowRedirects       bool          `json:"follow_redirects" db:"follow_redirects"`
	VerifySSL             bool          `json:"verify_ssl" db:"verify_ssl"`
	RequestTimeoutSeconds int           `json:"request_timeout_seconds" db:"request_timeout_seconds"`
	ExpectedStatusCodes   pq.Int64Array `json:"expected_status_codes" db:"expected_status_codes"`
	WebhookSecret         []byte        `json:"webhook_secret" db:"webhook_secret"` // Envelope-encrypted HMAC signing key
	UserAgent             string        `json:"user_agent" db:"user_agent"`
	ContentType           string        `json:"content_type" db:"content_type"`
	SecretHeaders         []byte        `json:"secret_headers" db:"secret_headers"`           // AES-256-GCM encrypted JSON of map[string]string
	RateLimitRPS          *float64      `json:"rate_limit_rps,omitempty" db:"rate_limit_rps"` // Optional requests-per-second limit (leaky bucket)
	Ed25519PrivateKey     []byte        `json:"-" db:"ed25519_private_key"`                   // Envelope-encrypted Ed25519 private key for asymmetric signing
	SignatureType         SignatureType `json:"signature_type" db:"signature_type"`           // Signing scheme: "hmac" (default) or "ed25519"
	// RequiresTransform means the receiver only accepts a transformed payload:
	// every subscription must have an enabled transform_template.
	RequiresTransform bool `json:"requires_transform" db:"requires_transform"`
	// AutoDisabledAt and AutoDisabledReason are set when Sparrow paused the
	// webhook itself because its receiver kept failing (see
	// HealthRepository.AutoDisableWebhook); resuming clears them.
	AutoDisabledAt     *time.Time `json:"auto_disabled_at,omitempty" db:"auto_disabled_at"`
	AutoDisabledReason *string    `json:"auto_disabled_reason,omitempty" db:"auto_disabled_reason"`
	CreatedAt          time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at" db:"updated_at"`
}

// MaxDeliveryAttempts returns the total delivery attempts for this webhook:
// the configured retry count plus the initial attempt. max_retries 0 means
// no retries, so a single attempt; the default of 3 retries is applied when
// the webhook is created, not here.
func (w *WebhookRegistration) MaxDeliveryAttempts() int {
	return w.MaxRetries + 1
}

// EventRecord represents an event that was pushed
type EventRecord struct {
	ID          uuid.UUID     `json:"id" db:"id"`
	TenantID    uuid.UUID     `json:"tenant_id" db:"tenant_id"`
	Consumer    string        `json:"consumer" db:"consumer"`
	Event       string        `json:"event" db:"event"`
	Payload     JSONMap       `json:"payload" db:"payload"`
	TTL         int64         `json:"ttl" db:"ttl"`
	Metadata    JSONStringMap `json:"metadata" db:"metadata"`
	Labels      JSONStringMap `json:"labels" db:"labels"`
	SchemaValid bool          `json:"schema_valid" db:"schema_valid"`
	// EventVersion is the event type version the occurrence was accepted
	// under. Occurrences stored before versioning read back as 1.
	EventVersion   int        `json:"event_version" db:"event_version"`
	IdempotencyKey *string    `json:"idempotency_key,omitempty" db:"idempotency_key"`
	CreatedAt      time.Time  `json:"created_at" db:"created_at"`
	ExpiresAt      time.Time  `json:"expires_at" db:"expires_at"`
	ScheduledAt    *time.Time `json:"scheduled_at,omitempty" db:"scheduled_at"`
}

// RepushExpiry is the TTL and deadline of a re-pushed copy of e. Given
// ttlSeconds, the copy gets that TTL counted from the re-push (0 means no
// deadline), and expiresAt is zero so StoreEvent derives it. Otherwise the
// copy keeps e's deadline, and ok is false once that has passed: an event is
// not sent after its deadline, re-pushed or not.
func (e *EventRecord) RepushExpiry(ttlSeconds *int64, now time.Time) (ttl int64, expiresAt time.Time, ok bool) {
	if ttlSeconds != nil {
		return max(*ttlSeconds, 0), time.Time{}, true
	}
	return e.TTL, e.ExpiresAt, !now.After(e.ExpiresAt)
}

// WebhookDelivery represents a webhook delivery attempt
type WebhookDelivery struct {
	ID              uuid.UUID             `json:"id" db:"id"`
	WebhookID       uuid.UUID             `json:"webhook_id" db:"webhook_id"`
	EventID         uuid.UUID             `json:"event_id" db:"event_id"`
	SubscriptionID  *uuid.UUID            `json:"subscription_id,omitempty" db:"subscription_id"`
	Status          WebhookDeliveryStatus `json:"status" db:"status"`
	AttemptCount    int                   `json:"attempt_count" db:"attempt_count"`
	MaxAttempts     int                   `json:"max_attempts" db:"max_attempts"`
	CreatedAt       time.Time             `json:"created_at" db:"created_at"`
	LastAttemptedAt *time.Time            `json:"last_attempted_at" db:"last_attempted_at"`
	NextRetryAt     *time.Time            `json:"next_retry_at" db:"next_retry_at"`
	ExpiresAt       time.Time             `json:"expires_at" db:"expires_at"`
	ResponseCode    int                   `json:"response_code" db:"response_code"`
	ResponseBody    string                `json:"response_body" db:"response_body"`
	ErrorMessage    string                `json:"error_message" db:"error_message"`
	RequestBody     string                `json:"request_body" db:"request_body"`
	ErrorCategory   string                `json:"error_category" db:"error_category"`
	// TemplateError is the last payload transform error, empty when the
	// transform rendered (or the subscription has none).
	TemplateError string `json:"template_error" db:"template_error"`
	// Consumer of the delivery's webhook. Filled by the delivery listings
	// only.
	Consumer string `json:"consumer,omitempty" db:"consumer"`
	// EventName is the event type of the delivery's event. Filled by the
	// delivery listings only.
	EventName string `json:"event_name,omitempty" db:"event_name"`
	// WebhookDescription and WebhookURL identify the delivery's webhook for
	// display. Filled by the delivery listings only.
	WebhookDescription string `json:"webhook_description,omitempty" db:"webhook_description"`
	WebhookURL         string `json:"webhook_url,omitempty" db:"webhook_url"`
}

// RetryExpiry is the deadline a manual retry queues d with. A delivery held
// by a pause was never sent on purpose, so releasing it keeps its event's
// deadline (the worker expires it if that has passed). Any other retry is a
// deliberate resend and never expires.
func (d *WebhookDelivery) RetryExpiry() time.Time {
	if d.Status == StatusPaused {
		return d.ExpiresAt
	}
	return NoExpiryTime
}

// WebhookDeliveryStatus represents the status of a webhook delivery
type WebhookDeliveryStatus string

const (
	StatusPending  WebhookDeliveryStatus = "pending"
	StatusSending  WebhookDeliveryStatus = "sending"
	StatusSuccess  WebhookDeliveryStatus = "success"
	StatusFailed   WebhookDeliveryStatus = "failed"
	StatusRetrying WebhookDeliveryStatus = "retrying"
	StatusExpired  WebhookDeliveryStatus = "expired"
	// StatusPaused is a delivery created while its subscription was paused.
	// It is never attempted until retried, and does not affect health.
	StatusPaused WebhookDeliveryStatus = "paused"
)

// WebhookHealthEvent represents a single delivery event for time-series tracking
type WebhookHealthEvent struct {
	ID            uuid.UUID `json:"id" db:"id"`
	WebhookID     uuid.UUID `json:"webhook_id" db:"webhook_id"`
	DeliveryID    uuid.UUID `json:"delivery_id" db:"delivery_id"`
	Success       bool      `json:"success" db:"success"`
	ResponseTime  int       `json:"response_time" db:"response_time"` // milliseconds
	ResponseCode  int       `json:"response_code" db:"response_code"`
	ErrorMessage  string    `json:"error_message" db:"error_message"`
	ErrorCategory string    `json:"error_category" db:"error_category"` // success, client_error, server_error, timeout, dns_error, tls_error, connection_refused, network_error, unknown
	Timestamp     time.Time `json:"timestamp" db:"timestamp"`
}

// EventReportWithStats represents an event with delivery statistics
type EventReportWithStats struct {
	EventRecord
	WebhookCount         int32 `json:"webhook_count" db:"webhook_count"`
	SuccessfulDeliveries int32 `json:"successful_deliveries" db:"successful_deliveries"`
	FailedDeliveries     int32 `json:"failed_deliveries" db:"failed_deliveries"`
	PendingDeliveries    int32 `json:"pending_deliveries" db:"pending_deliveries"`
}

// PageCursor marks where a newest-first list stopped: the created_at and id
// of the last row returned. The next page holds the rows strictly older in
// (created_at, id) order, so rows added meanwhile never shift it.
type PageCursor struct {
	CreatedAt time.Time
	ID        uuid.UUID
}

// cursorArgs binds an optional cursor as two always-set parameters: no
// cursor is "older than the end of time", so the keyset condition needs no
// IS NULL guard and stays usable as an index range in cached plans.
func cursorArgs(c *PageCursor) (time.Time, uuid.UUID) {
	if c == nil {
		return time.Date(9999, 12, 31, 0, 0, 0, 0, time.UTC), uuid.Max
	}
	return c.CreatedAt, c.ID
}

// EventReportFilter defines filter criteria for listing event reports.
type EventReportFilter struct {
	Consumer      string
	EventName     *string
	SchemaValid   *bool
	Labels        map[string]string // JSONB containment filter
	CreatedAfter  *time.Time
	CreatedBefore *time.Time
	// After continues a list after this row (keyset paging; event_records
	// grows without bound, so there is no offset).
	After         *PageCursor
	Limit         int
	PrepareRepush bool // When true, snapshot matching IDs into a batch job and return repush_id
}

// DeliveryFilter defines filter criteria for listing deliveries.
type DeliveryFilter struct {
	Consumer       string
	WebhookID      *uuid.UUID
	EventID        *uuid.UUID
	Status         *string
	ErrorCategory  *string
	SubscriptionID *uuid.UUID
	// EventName matches the event type of the delivery's event. Unlike
	// SubscriptionID it also finds deliveries whose subscription was
	// replaced or deleted since.
	EventName     *string
	CreatedAfter  *time.Time
	CreatedBefore *time.Time
	// After continues a list after this row (keyset paging;
	// webhook_deliveries grows without bound, so there is no offset).
	After        *PageCursor
	Limit        int
	PrepareRetry bool // When true, snapshot matching IDs into a batch job and return retry_id
}

// WebhookHealthSummary represents aggregated health metrics for a webhook
type WebhookHealthSummary struct {
	ID                     uuid.UUID `json:"id" db:"id"`
	WebhookID              uuid.UUID `json:"webhook_id" db:"webhook_id"`
	WindowStart            time.Time `json:"window_start" db:"window_start"`
	WindowEnd              time.Time `json:"window_end" db:"window_end"`
	TotalDeliveries        int       `json:"total_deliveries" db:"total_deliveries"`
	SuccessfulDeliveries   int       `json:"successful_deliveries" db:"successful_deliveries"`
	FailedDeliveries       int       `json:"failed_deliveries" db:"failed_deliveries"`
	SuccessRate            float64   `json:"success_rate" db:"success_rate"`                         // 0.0 to 1.0
	AvgResponseTime        int       `json:"avg_response_time" db:"avg_response_time"`               // milliseconds
	MinResponseTime        int       `json:"min_response_time" db:"min_response_time"`               // milliseconds
	MaxResponseTime        int       `json:"max_response_time" db:"max_response_time"`               // milliseconds
	P95ResponseTime        int       `json:"p95_response_time" db:"p95_response_time"`               // milliseconds
	ClientErrors           int       `json:"client_errors" db:"client_errors"`                       // 4xx error count
	ServerErrors           int       `json:"server_errors" db:"server_errors"`                       // 5xx error count
	TimeoutErrors          int       `json:"timeout_errors" db:"timeout_errors"`                     // timeout error count
	NetworkErrors          int       `json:"network_errors" db:"network_errors"`                     // network/dns/tls/connection error count
	UnexpectedStatusErrors int       `json:"unexpected_status_errors" db:"unexpected_status_errors"` // 2xx/3xx not in expected_status_codes
	CreatedAt              time.Time `json:"created_at" db:"created_at"`
	UpdatedAt              time.Time `json:"updated_at" db:"updated_at"`
}

// WebhookHealthMetrics represents current health state and recent metrics
type WebhookHealthMetrics struct {
	ID                  uuid.UUID  `json:"id" db:"id"`
	WebhookID           uuid.UUID  `json:"webhook_id" db:"webhook_id"`
	ConsecutiveFailures int        `json:"consecutive_failures" db:"consecutive_failures"`
	LastSuccessAt       *time.Time `json:"last_success_at" db:"last_success_at"`
	LastFailureAt       *time.Time `json:"last_failure_at" db:"last_failure_at"`
	LastEventAt         *time.Time `json:"last_event_at" db:"last_event_at"`
	CreatedAt           time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at" db:"updated_at"`
}

// EventRegistration represents a registered event type.
// The natural key is (TenantID, Name) — there is no surrogate UUID.
type EventRegistration struct {
	TenantID      uuid.UUID     `json:"tenant_id" db:"tenant_id"`
	Name          string        `json:"name" db:"name"`
	Description   string        `json:"description" db:"description"`
	Schema        JSONMap       `json:"schema" db:"schema"`                 // JSON schema for validation
	SamplePayload JSONMap       `json:"sample_payload" db:"sample_payload"` // Auto-generated sample payload
	Metadata      JSONStringMap `json:"metadata" db:"metadata"`
	Active        bool          `json:"active" db:"active"`
	// Version is the current schema version. It starts at 1 and increases
	// only when the schema changes; see EventRegistrationVersion.
	Version   int       `json:"version" db:"version"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// EventRegistrationVersion is one version of an event type definition. Every
// version ever created is kept, including the current one, so the history of
// a contract can always be read back.
type EventRegistrationVersion struct {
	TenantID      uuid.UUID `json:"tenant_id" db:"tenant_id"`
	Name          string    `json:"name" db:"name"`
	Version       int       `json:"version" db:"version"`
	Description   string    `json:"description" db:"description"`
	Schema        JSONMap   `json:"schema" db:"schema"`
	SamplePayload JSONMap   `json:"sample_payload" db:"sample_payload"`
	// SchemaDefinedAt is set when a schema was added to a version that had
	// none. Filling in a first schema defines the contract rather than
	// changing it, so it updates the version in place.
	SchemaDefinedAt *time.Time `json:"schema_defined_at,omitempty" db:"schema_defined_at"`
	CreatedAt       time.Time  `json:"created_at" db:"created_at"`
}

// WebhookUpdateFields represents fields that can be updated for a webhook
type WebhookUpdateFields struct {
	Events        []string          `json:"events"`
	URL           string            `json:"url"`
	Headers       map[string]string `json:"headers"`
	Timeout       int               `json:"timeout"`
	Active        bool              `json:"active"`
	Description   string            `json:"description"`
	SecretHeaders []byte            `json:"secret_headers"` // Pre-encrypted ciphertext
}

// EventSubscription represents a subscription to an event for a webhook
type EventSubscription struct {
	ID                uuid.UUID     `json:"id" db:"id"`
	TenantID          uuid.UUID     `json:"tenant_id" db:"tenant_id"`
	WebhookID         uuid.UUID     `json:"webhook_id" db:"webhook_id"`
	EventName         string        `json:"event_name" db:"event_name"`
	Consumer          string        `json:"consumer" db:"consumer"`
	Headers           JSONStringMap `json:"headers" db:"headers"`
	Method            string        `json:"method" db:"method"`
	TransformEnabled  bool          `json:"transform_enabled" db:"transform_enabled"`
	TransformTemplate string        `json:"transform_template" db:"transform_template"`
	Timeout           int           `json:"timeout" db:"timeout"`
	LabelFilters      JSONStringMap `json:"label_filters" db:"label_filters"`
	// OnTransformError is what happens when TransformTemplate fails to
	// render: OnTransformErrorFail or OnTransformErrorFallback.
	OnTransformError string `json:"on_transform_error" db:"on_transform_error"`
	// TemplateMissingKey is how TransformTemplate reads a key the payload
	// does not have: TemplateMissingKeyError or TemplateMissingKeyZero.
	TemplateMissingKey string `json:"template_missing_key" db:"template_missing_key"`
	// PausedAt is set while the subscription is paused. Fan-out then creates
	// its deliveries with StatusPaused and queues nothing.
	PausedAt     *time.Time `json:"paused_at,omitempty" db:"paused_at"`
	PausedReason string     `json:"paused_reason,omitempty" db:"paused_reason"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at" db:"updated_at"`
}

// Values of EventSubscription.OnTransformError.
const (
	// OnTransformErrorFail fails the delivery with error category
	// template_error: no automatic retries, retryable by hand.
	OnTransformErrorFail = "fail"
	// OnTransformErrorFallback sends the default envelope payload instead.
	OnTransformErrorFallback = "fallback"
)

// Values of EventSubscription.TemplateMissingKey.
const (
	// TemplateMissingKeyError makes reading a missing key fail the render.
	TemplateMissingKeyError = "error"
	// TemplateMissingKeyZero renders a missing key as "<no value>".
	TemplateMissingKeyZero = "zero"
)

// StrictTemplate reports whether the subscription's template renders with
// missing keys as errors.
func (s *EventSubscription) StrictTemplate() bool {
	return s.TemplateMissingKey != TemplateMissingKeyZero
}

// HasTransform reports whether deliveries are rendered through an enabled,
// non-empty transform template.
func (s *EventSubscription) HasTransform() bool {
	return s.TransformEnabled && strings.TrimSpace(s.TransformTemplate) != ""
}

// Paused reports whether the subscription is paused.
func (s *EventSubscription) Paused() bool {
	return s.PausedAt != nil
}

// ApplyTemplateDefaults fills unset template settings with their defaults.
func (s *EventSubscription) ApplyTemplateDefaults() {
	if s.OnTransformError == "" {
		s.OnTransformError = OnTransformErrorFail
	}
	if s.TemplateMissingKey == "" {
		s.TemplateMissingKey = TemplateMissingKeyError
	}
}

// FallbackOnTransformError reports whether a failed transform should send
// the default envelope instead of failing the delivery.
func (s *EventSubscription) FallbackOnTransformError() bool {
	return s.OnTransformError == OnTransformErrorFallback
}

// SubscriptionTemplateVersion is one saved transform template of a
// subscription. The newest row is the current template.
type SubscriptionTemplateVersion struct {
	ID             uuid.UUID `json:"id" db:"id"`
	TenantID       uuid.UUID `json:"tenant_id" db:"tenant_id"`
	SubscriptionID uuid.UUID `json:"subscription_id" db:"subscription_id"`
	Template       string    `json:"template" db:"template"`
	Source         string    `json:"source" db:"source"` // "manual" or "ai_draft"
	Notes          string    `json:"notes" db:"notes"`
	SavedBy        string    `json:"saved_by" db:"saved_by"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
}

// TemplateVersionsKept is how many versions are retained per subscription.
const TemplateVersionsKept = 20

// ConsumerStats represents statistics for a consumer. The delivery counts
// are delivery attempts (a retried delivery counts once per attempt) from
// the health evaluator's running totals; PendingDeliveries is live.
type ConsumerStats struct {
	TotalWebhooks        int     `db:"total_webhooks"`
	ActiveWebhooks       int     `db:"active_webhooks"`
	TotalDeliveries      int     `db:"total_deliveries"`
	SuccessfulDeliveries int     `db:"successful_deliveries"`
	FailedDeliveries     int     `db:"failed_deliveries"`
	PendingDeliveries    int     `db:"pending_deliveries"`
	SuccessRate          float64 `db:"success_rate"`
}

// SubscriptionWithWebhook represents a subscription joined with its webhook configuration
type SubscriptionWithWebhook struct {
	Subscription *EventSubscription
	Webhook      *WebhookRegistration
}

// BatchJobStatus represents the lifecycle state of a batch job.
type BatchJobStatus string

const (
	BatchStatusPending    BatchJobStatus = "pending"
	BatchStatusProcessing BatchJobStatus = "processing"
	BatchStatusCompleted  BatchJobStatus = "completed"
	BatchStatusFailed     BatchJobStatus = "failed"
	BatchStatusCancelled  BatchJobStatus = "cancelled"
)

// BatchJobType represents the type of batch operation.
type BatchJobType string

const (
	BatchTypeEventRepush   BatchJobType = "event_repush"
	BatchTypeDeliveryRetry BatchJobType = "delivery_retry"
)

// BatchJobData is the JSONB payload stored in batch_jobs.data.
// It contains the snapshotted item IDs and the filter that produced them.
type BatchJobData struct {
	ItemIDs []string       `json:"item_ids"`
	Filter  map[string]any `json:"filter,omitempty"`
}

// BatchJob represents a row in the batch_jobs table.
type BatchJob struct {
	ID         uuid.UUID       `json:"id" db:"id"`
	TenantID   uuid.UUID       `json:"tenant_id" db:"tenant_id"`
	Consumer   string          `json:"consumer" db:"consumer"`
	JobType    BatchJobType    `json:"job_type" db:"job_type"`
	Status     BatchJobStatus  `json:"status" db:"status"`
	Data       json.RawMessage `json:"data" db:"data"`
	Total      int             `json:"total" db:"total"`
	Processed  int             `json:"processed" db:"processed"`
	Failed     int             `json:"failed" db:"failed"`
	TTLSeconds int             `json:"ttl_seconds" db:"ttl_seconds"`
	CreatedAt  time.Time       `json:"created_at" db:"created_at"`
	ExpiresAt  time.Time       `json:"expires_at" db:"expires_at"`
	UpdatedAt  time.Time       `json:"updated_at" db:"updated_at"`
}

// GetData unmarshals the JSONB data field into a BatchJobData struct.
func (b *BatchJob) GetData() (*BatchJobData, error) {
	var data BatchJobData
	if err := json.Unmarshal(b.Data, &data); err != nil {
		return nil, err
	}
	return &data, nil
}

// MaxBatchSize is the maximum number of items allowed in a single batch.
const MaxBatchSize = 10000

// DefaultBatchTTLSeconds is the default TTL for batch jobs (15 minutes).
const DefaultBatchTTLSeconds = 900

// JSONMap is a map[string]any persisted as JSON. It works for both JSONB
// columns and JSON-encoded TEXT columns (e.g. event_registrations.schema).
// Implementing sql.Scanner/driver.Valuer makes NULL columns scan to a nil map
// (a plain map[string]any errors on NULL) and encodes the map back to JSON on
// write. Scan tolerates raw bytes, a JSON string, or an already-decoded map
// (the pgx stdlib driver decodes jsonb into a Go map).
type JSONMap map[string]any

// Scan implements sql.Scanner.
func (m *JSONMap) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		*m = nil
	case []byte:
		if len(v) == 0 {
			*m = nil
			return nil
		}
		return json.Unmarshal(v, m)
	case string:
		if v == "" {
			*m = nil
			return nil
		}
		return json.Unmarshal([]byte(v), m)
	case map[string]any:
		*m = v
	default:
		return fmt.Errorf("store: cannot scan %T into JSONMap", src)
	}
	return nil
}

// Value implements driver.Valuer.
func (m JSONMap) Value() (driver.Value, error) {
	if m == nil {
		return nil, nil
	}
	return json.Marshal(m)
}

// JSONStringMap is a map[string]string persisted as JSON, with the same
// NULL-safe scanning semantics as JSONMap.
type JSONStringMap map[string]string

// Scan implements sql.Scanner.
func (m *JSONStringMap) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		*m = nil
	case []byte:
		if len(v) == 0 {
			*m = nil
			return nil
		}
		return json.Unmarshal(v, m)
	case string:
		if v == "" {
			*m = nil
			return nil
		}
		return json.Unmarshal([]byte(v), m)
	case map[string]any:
		out := make(map[string]string, len(v))
		for k, val := range v {
			s, ok := val.(string)
			if !ok {
				return fmt.Errorf("store: cannot scan JSON value %T for key %q into JSONStringMap", val, k)
			}
			out[k] = s
		}
		*m = out
	default:
		return fmt.Errorf("store: cannot scan %T into JSONStringMap", src)
	}
	return nil
}

// Value implements driver.Valuer.
func (m JSONStringMap) Value() (driver.Value, error) {
	if m == nil {
		return nil, nil
	}
	return json.Marshal(m)
}
