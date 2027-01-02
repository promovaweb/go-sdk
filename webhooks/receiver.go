package webhooks

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"
)

// DefaultMaxBodyBytes is the default maximum allowed inbound webhook payload size (1 MiB).
const DefaultMaxBodyBytes int64 = 1 << 20

// ReceiverConfig configures an inbound webhook HTTP handler.
type ReceiverConfig struct {
	// Secret is the primary HMAC-SHA256 signing secret.
	Secret string

	// Secrets is an optional list of valid secrets used for zero-downtime
	// secret rotation. If Secret is also set, both are checked.
	Secrets []string

	// Tolerance is the maximum allowed clock skew / age for webhook timestamps.
	// Defaults to DefaultTolerance (5 minutes). Set a negative value to disable
	// timestamp replay protection.
	Tolerance time.Duration

	// MaxBodyBytes limits the maximum request body size in bytes.
	// Defaults to DefaultMaxBodyBytes (1 MiB).
	MaxBodyBytes int64

	// Deduper optionally deduplicates incoming webhook IDs. When a duplicate ID
	// is detected, the handler responds with 200 OK without invoking fn.
	Deduper Deduper

	// DedupeTTL is the retention period passed to Deduper.Seen.
	// Defaults to DefaultDedupeTTL (24 hours).
	DedupeTTL time.Duration

	// IDHeader overrides HeaderID.
	IDHeader string

	// TimestampHeader overrides HeaderTimestamp.
	TimestampHeader string

	// SignatureHeader overrides HeaderSignature.
	SignatureHeader string

	// TypeHeader overrides HeaderEventType.
	TypeHeader string
}

// NewHandler returns an http.Handler that validates incoming webhook requests
// (HTTP POST, body size limit, HMAC-SHA256 signature, replay timestamp window,
// and optional deduplication) before invoking fn.
func NewHandler(cfg ReceiverConfig, fn func(context.Context, Event) error) http.Handler {
	secrets := collectSecrets(cfg.Secret, cfg.Secrets)

	tolerance := cfg.Tolerance
	if tolerance == 0 {
		tolerance = DefaultTolerance
	}

	maxBodyBytes := cfg.MaxBodyBytes
	if maxBodyBytes <= 0 {
		maxBodyBytes = DefaultMaxBodyBytes
	}

	dedupeTTL := cfg.DedupeTTL
	if dedupeTTL <= 0 {
		dedupeTTL = DefaultDedupeTTL
	}

	idHeader := headerOrDefault(cfg.IDHeader, HeaderID)
	tsHeader := headerOrDefault(cfg.TimestampHeader, HeaderTimestamp)
	sigHeader := headerOrDefault(cfg.SignatureHeader, HeaderSignature)
	typeHeader := headerOrDefault(cfg.TypeHeader, HeaderEventType)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
			return
		}

		id := r.Header.Get(idHeader)
		tsRaw := r.Header.Get(tsHeader)
		sig := r.Header.Get(sigHeader)
		if id == "" || tsRaw == "" || sig == "" {
			http.Error(w, ErrMissingHeaders.Error(), http.StatusBadRequest)
			return
		}

		unixSec, err := strconv.ParseInt(tsRaw, 10, 64)
		if err != nil {
			http.Error(w, ErrMissingHeaders.Error(), http.StatusBadRequest)
			return
		}
		ts := time.Unix(unixSec, 0).UTC()

		limited := http.MaxBytesReader(w, r.Body, maxBodyBytes)
		body, err := io.ReadAll(limited)
		if err != nil {
			var maxBytesErr *http.MaxBytesError
			if errors.As(err, &maxBytesErr) {
				http.Error(w, ErrBodyTooLarge.Error(), http.StatusRequestEntityTooLarge)
				return
			}
			http.Error(w, "webhooks: failed to read request body", http.StatusBadRequest)
			return
		}

		if err := VerifyAny(secrets, id, ts, body, sig, tolerance); err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		if cfg.Deduper != nil {
			seen, err := cfg.Deduper.Seen(r.Context(), id, dedupeTTL)
			if err != nil {
				http.Error(w, "webhooks: deduplication error", http.StatusInternalServerError)
				return
			}
			if seen {
				w.WriteHeader(http.StatusOK)
				return
			}
		}

		if fn != nil {
			ev := Event{
				ID:        id,
				Type:      r.Header.Get(typeHeader),
				Timestamp: ts,
				Payload:   json.RawMessage(body),
				Headers:   r.Header.Clone(),
			}
			if err := fn(r.Context(), ev); err != nil {
				http.Error(w, "webhooks: handler failed", http.StatusInternalServerError)
				return
			}
		}

		w.WriteHeader(http.StatusOK)
	})
}

func collectSecrets(primary string, extra []string) []string {
	out := make([]string, 0, len(extra)+1)
	if primary != "" {
		out = append(out, primary)
	}
	for _, s := range extra {
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

func headerOrDefault(v, def string) string {
	if v != "" {
		return v
	}
	return def
}
