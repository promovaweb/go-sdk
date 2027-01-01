package orkesio

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

// ServerService provides server status and administrative control operations.
type ServerService struct {
	// client is the parent HTTP client.
	client *Client
}

// ServerBuild holds the running Orkesio API build metadata returned by GET /status.
type ServerBuild struct {
	// Version is the running API version string.
	Version string `json:"version,omitempty"`
	// Revision is the Git commit revision of the build.
	Revision string `json:"revision,omitempty"`
	// Date is the build date string.
	Date string `json:"date,omitempty"`
}

// ServerInstanceCounts holds the number of inboxes in each connection state.
type ServerInstanceCounts struct {
	// Total is the total number of inboxes on the server.
	Total int64 `json:"total,omitempty"`
	// Connected is the count of inboxes connected to WhatsApp.
	Connected int64 `json:"connected,omitempty"`
	// Reconnecting is the count of inboxes automatically reconnecting.
	Reconnecting int64 `json:"reconnecting,omitempty"`
	// Connecting is the count of inboxes awaiting QR or pairing code scan.
	Connecting int64 `json:"connecting,omitempty"`
	// QueuedReconnect is the count of inboxes queued to reconnect.
	QueuedReconnect int64 `json:"queued_reconnect,omitempty"`
	// Disconnected is the count of disconnected inboxes.
	Disconnected int64 `json:"disconnected,omitempty"`
	// Hibernated is the count of server-paused inboxes.
	Hibernated int64 `json:"hibernated,omitempty"`
	// Other is the count of inboxes in any other state.
	Other int64 `json:"other,omitempty"`
	// ObservedAt is the UTC timestamp when the counts were observed.
	ObservedAt string `json:"observed_at,omitempty"`
}

// ServerCheckedInstance describes the single inbox checked during a health probe.
type ServerCheckedInstance struct {
	// ID is the checked inbox identifier.
	ID string `json:"id,omitempty"`
	// IsHealthy reports whether the inbox session is ready.
	IsHealthy bool `json:"is_healthy,omitempty"`
	// ConnectionStatus is the inbox connection status string.
	ConnectionStatus string `json:"connection_status,omitempty"`
	// Message provides human-readable diagnostic detail.
	Message string `json:"message,omitempty"`
}

// ServerStatusDetail holds the detailed server health block returned by GET /status.
type ServerStatusDetail struct {
	// ServerStatus is the server process state (for example, "running").
	ServerStatus string `json:"server_status,omitempty"`
	// TotalInstances is the count of connected inboxes.
	TotalInstances int64 `json:"total_instances,omitempty"`
	// LastCheck is the UTC timestamp of the last health check.
	LastCheck string `json:"last_check,omitempty"`
	// DC is the datacenter identifier where the server runs.
	DC string `json:"dc,omitempty"`
	// Node is the host/node identifier where the server runs.
	Node string `json:"node,omitempty"`
	// DatabaseStatus reports database degradation when present.
	DatabaseStatus string `json:"database_status,omitempty"`
	// DatabaseError provides database error details when present.
	DatabaseError string `json:"database_error,omitempty"`
	// CheckedInstance describes the probed inbox when present.
	CheckedInstance *ServerCheckedInstance `json:"checked_instance,omitempty"`
	// ReconnectingInstances is the count of inboxes currently reconnecting.
	ReconnectingInstances int64 `json:"reconnecting_instances,omitempty"`
	// ReconnectingInstancesOldest is the timestamp of the oldest reconnecting inbox.
	ReconnectingInstancesOldest *string `json:"reconnecting_instances_oldest,omitempty"`
}

// ServerAPIUsage holds v1 vs v2 API usage counters returned by GET /status.
type ServerAPIUsage struct {
	// Since is the UTC timestamp when counters started accumulating.
	Since string `json:"since,omitempty"`
	// InstancesV1 is the count of instances using the legacy v1 API.
	InstancesV1 int `json:"instances_v1,omitempty"`
	// InstancesV2 is the count of instances using the Orkesio v2 API.
	InstancesV2 int `json:"instances_v2,omitempty"`
	// WebhooksV1 is the count of legacy v1 webhook deliveries.
	WebhooksV1 int64 `json:"webhooks_v1,omitempty"`
	// WebhooksV2 is the count of Orkesio v2 webhook deliveries.
	WebhooksV2 int64 `json:"webhooks_v2,omitempty"`
}

// ServerStatus represents the response of GET /status.
type ServerStatus struct {
	// Info is the human-readable health check summary string.
	Info string `json:"info,omitempty"`
	// Build holds the running API build metadata.
	Build *ServerBuild `json:"build,omitempty"`
	// InstanceCounts holds inbox counts broken down by connection state.
	InstanceCounts *ServerInstanceCounts `json:"instance_counts,omitempty"`
	// Status holds detailed server and database health metadata.
	Status *ServerStatusDetail `json:"status,omitempty"`
	// APIUsage holds API version usage counters.
	APIUsage *ServerAPIUsage `json:"api_usage,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [ServerStatus] fields and preserves unknown JSON keys in Extra.
func (s *ServerStatus) UnmarshalJSON(data []byte) error {
	type alias ServerStatus
	return unmarshalWithExtra(data, (*alias)(s), &s.Extra)
}

// MarshalJSON encodes known [ServerStatus] fields merged with unknown fields preserved in Extra.
func (s ServerStatus) MarshalJSON() ([]byte, error) {
	type alias ServerStatus
	return marshalWithExtra(alias(s), s.Extra)
}

// AdminRestartResult represents the response of POST /admin/restart.
type AdminRestartResult struct {
	// Success reports whether the restart was scheduled.
	Success bool `json:"success,omitempty"`
	// Message is a human-readable confirmation.
	Message string `json:"message,omitempty"`
	// Reason echoes the optional restart reason.
	Reason string `json:"reason,omitempty"`
	// DelayMS is the delay in milliseconds before restart.
	DelayMS int `json:"delay_ms,omitempty"`
	// Timestamp is the server timestamp string.
	Timestamp string `json:"timestamp,omitempty"`
}

// AdminTokenRotation represents the response of POST /admin/token/rotate.
type AdminTokenRotation struct {
	// Success reports whether the admin token was rotated.
	Success bool `json:"success,omitempty"`
	// Message is a human-readable confirmation.
	Message string `json:"message,omitempty"`
	// AdminToken holds the newly issued administrator token.
	AdminToken Secret `json:"admin_token,omitzero"`
	// LicenseSyncTriggered reports whether license sync was triggered.
	LicenseSyncTriggered bool `json:"license_sync_triggered,omitempty"`
	// LicenseSynced reports whether license sync completed.
	LicenseSynced bool `json:"license_synced,omitempty"`
	// Timestamp is the server timestamp string.
	Timestamp string `json:"timestamp,omitempty"`
}

// Status returns the public server health and build status (GET /status).
// No authentication headers are sent.
func (s *ServerService) Status(ctx context.Context) (ServerStatus, *Response, error) {
	var out ServerStatus
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"status"},
		auth:         authNone,
	}, &out)
	return out, resp, err
}

// Restart restarts the Orkesio server application (POST /admin/restart).
// Requires admintoken. Pending in-memory webhook retries are dropped on
// restart. This operation is never retried automatically.
func (s *ServerService) Restart(ctx context.Context, reason string) (AdminRestartResult, *Response, error) {
	q := url.Values{}
	if reason != "" {
		q.Set("reason", reason)
	}
	var out AdminRestartResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"admin", "restart"},
		query:        q,
		auth:         authAdmin,
	}, &out)
	return out, resp, err
}

// RotateAdminToken rotates the server administrator token
// (POST /admin/token/rotate). Requires admintoken. The previous admintoken is
// invalidated immediately. This operation is never retried automatically.
func (s *ServerService) RotateAdminToken(ctx context.Context) (AdminTokenRotation, *Response, error) {
	var out AdminTokenRotation
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"admin", "token", "rotate"},
		auth:         authAdmin,
	}, &out)
	return out, resp, err
}
