package webhooks

import (
	"encoding/json"
	"net/http"
	"time"
)

// Event represents an inbound or outbound webhook event.
type Event struct {
	// ID is the unique identifier for the webhook delivery or event.
	ID string `json:"id"`

	// Type is the optional event type name (for example, "invoice.paid").
	Type string `json:"type,omitempty"`

	// Timestamp is the time at which the event was signed or emitted.
	Timestamp time.Time `json:"timestamp"`

	// Payload holds the raw JSON payload bytes.
	Payload json.RawMessage `json:"payload"`

	// Headers contains the HTTP headers received with an inbound event.
	Headers http.Header `json:"-"`
}
