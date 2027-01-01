package herdrcore

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
)

// MaxDocumentBytes is the maximum serialized JSON size accepted by doc.set
// (1 MiB, as defined by the herdr-core OpenRPC contract).
const MaxDocumentBytes = 1 << 20

// DocumentsService exposes opaque versioned JSON document operations (`doc.*`).
type DocumentsService struct {
	// client is the owning SDK client.
	client *Client
}

// DocConflictError is returned by [DocumentsService.Set] when the document's
// current version on the core does not match ExpectedVersion.
type DocConflictError struct {
	// Name is the document name that conflicted.
	Name string
	// ExpectedVersion is the optimistic concurrency version passed by the caller.
	ExpectedVersion uint64
	// CoreError is the underlying structured error returned by herdr-core.
	CoreError *CoreError
}

// Error returns a concise description of the version conflict without leaking
// document contents.
func (e *DocConflictError) Error() string {
	if e == nil {
		return "<nil>"
	}
	return fmt.Sprintf("herdrcore: doc.set %q: version conflict (expected version %d)", e.Name, e.ExpectedVersion)
}

// Unwrap exposes both [ErrConflict] and the underlying [*CoreError].
func (e *DocConflictError) Unwrap() []error {
	if e == nil {
		return nil
	}
	if e.CoreError != nil {
		return []error{ErrConflict, e.CoreError}
	}
	return []error{ErrConflict}
}

// DocGetOptions configures [DocumentsService.Get] (`doc.get`).
type DocGetOptions struct {
	// On selects a named peer machine instead of the local core.
	On *string
}

// docGetRequest is the wire payload for `doc.get`.
type docGetRequest struct {
	// Name is the document identifier (following terminal name rules).
	Name string `json:"name"`
	// On selects a peer machine.
	On *string `json:"on,omitempty"`
}

// DocGetResult is returned by [DocumentsService.Get] (`doc.get`).
type DocGetResult struct {
	// Value holds the raw opaque JSON document value (or JSON null when absent/deleted).
	Value json.RawMessage `json:"value"`
	// Version is the monotonically increasing version (0 when never written;
	// deletions retain their version).
	Version uint64 `json:"version"`
}

// Exists reports whether Value is present and not JSON null.
func (r DocGetResult) Exists() bool {
	trimmed := bytes.TrimSpace(r.Value)
	return len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("null"))
}

// Decode unmarshals Value into dst. Returns [ErrNotFound] when the document
// has no value (null or absent).
func (r DocGetResult) Decode(dst any) error {
	if !r.Exists() {
		return fmt.Errorf("%w: document value is null", ErrNotFound)
	}
	return json.Unmarshal(r.Value, dst)
}

// LogValue redacts Value so document contents never appear in slog output.
func (r DocGetResult) LogValue() slog.Value {
	return slog.GroupValue(
		slog.Uint64("version", r.Version),
		slog.Int("value_bytes", len(r.Value)),
	)
}

// String redacts Value so document contents never appear in formatted output.
func (r DocGetResult) String() string {
	return fmt.Sprintf("DocGetResult{version:%d, value_bytes:%d}", r.Version, len(r.Value))
}

// GoString redacts Value so %#v never exposes document contents.
func (r DocGetResult) GoString() string {
	return fmt.Sprintf("herdrcore.DocGetResult{Version:%d, Value:<redacted %d bytes>}", r.Version, len(r.Value))
}

// DocSetOptions configures [DocumentsService.Set] (`doc.set`).
type DocSetOptions struct {
	// On selects a named peer machine instead of the local core.
	On *string
}

// docSetRequest is the wire payload for `doc.set`.
type docSetRequest struct {
	// Name is the document identifier.
	Name string `json:"name"`
	// On selects a peer machine.
	On *string `json:"on,omitempty"`
	// Value is the serialized JSON payload (null deletes the value).
	Value json.RawMessage `json:"value"`
	// Version is the expected current version from doc.get (0 for a new name).
	Version uint64 `json:"version"`
}

// DocSetResult is returned by [DocumentsService.Set] (`doc.set`).
type DocSetResult struct {
	// Version is the new document version assigned by the core.
	Version uint64 `json:"version"`
}

// Get reads an opaque JSON document and its version (`doc.get`).
func (s *DocumentsService) Get(ctx context.Context, name string, opts *DocGetOptions) (DocGetResult, error) {
	if name == "" {
		return DocGetResult{}, fmt.Errorf("%w: document name must not be empty", ErrInvalidParams)
	}
	req := docGetRequest{Name: name}
	if opts != nil {
		req.On = opts.On
	}
	var out DocGetResult
	if err := s.client.callWithOptions(ctx, "doc.get", req, &out, callOptions{
		validateResponse: func(raw json.RawMessage) error {
			return requireJSONKey(raw, "version")
		},
	}); err != nil {
		return DocGetResult{}, err
	}
	return out, nil
}

// Set writes an opaque JSON document (at most [MaxDocumentBytes], 1 MiB
// serialized) if its current version matches version (`doc.set`). Passing nil
// for value deletes the document value while retaining its version.
//
// On version mismatch, Set returns [*DocConflictError] (matching [ErrConflict]).
// Document contents are never logged or included in errors. This call is
// mutating and is never retried automatically.
func (s *DocumentsService) Set(ctx context.Context, name string, value any, version uint64, opts *DocSetOptions) (DocSetResult, error) {
	if name == "" {
		return DocSetResult{}, fmt.Errorf("%w: document name must not be empty", ErrInvalidParams)
	}
	var encoded json.RawMessage
	if value == nil {
		encoded = json.RawMessage("null")
	} else {
		raw, err := json.Marshal(value)
		if err != nil {
			return DocSetResult{}, fmt.Errorf("%w: encode document value: %w", ErrInvalidParams, err)
		}
		encoded = raw
	}
	if len(encoded) > MaxDocumentBytes {
		return DocSetResult{}, fmt.Errorf("%w: document size %d exceeds maximum %d bytes", ErrInvalidParams, len(encoded), MaxDocumentBytes)
	}

	req := docSetRequest{
		Name:    name,
		Value:   encoded,
		Version: version,
	}
	if opts != nil {
		req.On = opts.On
	}
	var out DocSetResult
	if err := s.client.callWithOptions(ctx, "doc.set", req, &out, callOptions{
		mutating: true,
		validateResponse: func(raw json.RawMessage) error {
			return requireJSONKey(raw, "version")
		},
	}); err != nil {
		var coreErr *CoreError
		if errors.Is(err, ErrConflict) && errors.As(err, &coreErr) {
			return DocSetResult{}, &DocConflictError{
				Name:            name,
				ExpectedVersion: version,
				CoreError:       coreErr,
			}
		}
		return DocSetResult{}, err
	}
	return out, nil
}
