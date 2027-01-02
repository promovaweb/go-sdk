package webhooks

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"time"
)

const (
	// HeaderID is the default HTTP header carrying the webhook event ID.
	HeaderID = "X-Webhook-Id"

	// HeaderTimestamp is the default HTTP header carrying the Unix timestamp (seconds).
	HeaderTimestamp = "X-Webhook-Timestamp"

	// HeaderSignature is the default HTTP header carrying the HMAC-SHA256 signature.
	HeaderSignature = "X-Webhook-Signature"

	// HeaderEventType is the default HTTP header carrying the webhook event type.
	HeaderEventType = "X-Webhook-Type"

	// DefaultTolerance is the default replay-protection window for timestamp verification.
	DefaultTolerance = 5 * time.Minute

	signaturePrefix = "v1="
)

// nowFunc is overridden in tests when deterministic time is needed.
var nowFunc = time.Now

// Sign computes the versioned HMAC-SHA256 signature ("v1=<hex>") for a webhook
// event using the canonical message "<id>.<unix_timestamp>.<payload>".
func Sign(secret, id string, ts time.Time, payload []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(id))
	mac.Write([]byte("."))
	mac.Write([]byte(strconv.FormatInt(ts.Unix(), 10)))
	mac.Write([]byte("."))
	mac.Write(payload)
	return signaturePrefix + hex.EncodeToString(mac.Sum(nil))
}

// Verify checks that ts is within tolerance of the current time (when tolerance > 0)
// and validates sig against secret using constant-time comparison (hmac.Equal).
func Verify(secret, id string, ts time.Time, payload []byte, sig string, tolerance time.Duration) error {
	if secret == "" {
		return ErrEmptySecret
	}
	if err := checkTimestamp(ts, tolerance); err != nil {
		return err
	}
	expected := Sign(secret, id, ts, payload)
	if !hmac.Equal([]byte(expected), []byte(sig)) {
		return ErrInvalidSignature
	}
	return nil
}

// VerifyAny validates a webhook signature against multiple candidate secrets,
// enabling zero-downtime secret rotation. It returns nil on the first matching
// secret, ErrTimestampExpired if ts is outside tolerance, ErrEmptySecret if no
// non-empty secret is provided, or ErrInvalidSignature if none match.
func VerifyAny(secrets []string, id string, ts time.Time, payload []byte, sig string, tolerance time.Duration) error {
	if err := checkTimestamp(ts, tolerance); err != nil {
		return err
	}

	hasSecret := false
	for _, secret := range secrets {
		if secret == "" {
			continue
		}
		hasSecret = true
		expected := Sign(secret, id, ts, payload)
		if hmac.Equal([]byte(expected), []byte(sig)) {
			return nil
		}
	}

	if !hasSecret {
		return ErrEmptySecret
	}
	return ErrInvalidSignature
}

func checkTimestamp(ts time.Time, tolerance time.Duration) error {
	if tolerance <= 0 {
		return nil
	}
	if ts.IsZero() {
		return ErrTimestampExpired
	}
	diff := nowFunc().Sub(ts)
	if diff < 0 {
		diff = -diff
	}
	if diff > tolerance {
		return ErrTimestampExpired
	}
	return nil
}
