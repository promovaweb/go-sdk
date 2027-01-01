package herdrcore

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"
)

const (
	// MaxPutBytes is the maximum raw file size accepted by terminal.put and
	// terminal.put_begin (8 MiB, as defined by the herdr-core OpenRPC contract).
	MaxPutBytes = 8 << 20

	// MaxPutChunkBytes is the maximum raw byte size per terminal.put_chunk
	// piece (1 MiB, as defined by the herdr-core OpenRPC contract).
	MaxPutChunkBytes = 1 << 20

	// DefaultPutChunkBytes is the default chunk size used by
	// [TerminalsService.PutReader] (512 KiB).
	DefaultPutChunkBytes = 512 << 10

	// putAbortTimeout bounds the cleanup Abort call after a failed transfer.
	putAbortTimeout = 5 * time.Second
)

// PutResult is returned by [TerminalsService.Put], [Upload.Finish], and
// [TerminalsService.PutReader].
type PutResult struct {
	// Path is where the file landed as seen by the terminal's machine.
	Path string `json:"path"`
	// Bytes is the total number of raw bytes written.
	Bytes uint64 `json:"bytes"`
}

// PutBeginResult is the wire result of `terminal.put_begin`.
type PutBeginResult struct {
	// Transfer is the transfer identifier accepted by the core.
	Transfer string `json:"transfer"`
}

// PutPieceResult is returned by [Upload.WriteChunk] (`terminal.put_chunk`).
type PutPieceResult struct {
	// Bytes is the cumulative number of raw bytes received so far.
	Bytes uint64 `json:"bytes"`
}

// UploadOptions configures [TerminalsService.OpenUpload].
type UploadOptions struct {
	// TransferID optionally specifies the 16..64 hex-digit transfer identifier.
	// When empty, a random 32-hex-digit identifier is generated automatically.
	TransferID string
}

// PutReaderOptions configures [TerminalsService.PutReader].
type PutReaderOptions struct {
	// Size is the exact total byte length of the reader, when known ahead of
	// time. PutReader reads exactly Size bytes and never reads beyond Size, so
	// it can safely consume from live network streams that do not close on EOF.
	// When nil, PutReader reads up to [MaxPutBytes] into memory first to
	// determine the exact length required by terminal.put_begin.
	Size *uint64
	// ChunkSize overrides the raw bytes per terminal.put_chunk call (default
	// [DefaultPutChunkBytes], maximum [MaxPutChunkBytes]).
	ChunkSize int
	// TransferID optionally specifies the 16..64 hex-digit transfer identifier.
	// When empty, a random 32-hex-digit identifier is generated automatically.
	TransferID string
}

// putRequest is the wire payload for `terminal.put`.
type putRequest struct {
	// Terminal is the target live terminal address or name.
	Terminal string `json:"terminal"`
	// Name is the file name preserved on the terminal's machine.
	Name string `json:"name"`
	// Data is the base64-encoded file payload (at most 8 MiB raw).
	Data string `json:"data"`
}

// putBeginRequest is the wire payload for `terminal.put_begin`.
type putBeginRequest struct {
	// Terminal is the target live terminal address or name.
	Terminal string `json:"terminal"`
	// Name is the file name preserved on the terminal's machine.
	Name string `json:"name"`
	// Transfer is the 16..64 hex-digit transfer identifier.
	Transfer string `json:"transfer"`
	// Bytes is the total raw byte size of the upload (at most 8 MiB).
	Bytes uint64 `json:"bytes"`
}

// putChunkRequest is the wire payload for `terminal.put_chunk`.
type putChunkRequest struct {
	// Transfer is the active transfer identifier.
	Transfer string `json:"transfer"`
	// Offset is the exact byte offset received so far.
	Offset uint64 `json:"offset"`
	// Data is the base64-encoded chunk bytes (at most 1 MiB raw).
	Data string `json:"data"`
}

// putTransferRequest is the wire payload for `terminal.put_finish` and
// `terminal.put_abort`.
type putTransferRequest struct {
	// Transfer is the active transfer identifier.
	Transfer string `json:"transfer"`
}

// validateTransferID checks that id is 16 to 64 hexadecimal digits as required
// by the herdr-core OpenRPC schema.
func validateTransferID(id string) error {
	if len(id) < 16 || len(id) > 64 {
		return fmt.Errorf("%w: transfer id must be 16 to 64 hex digits", ErrInvalidParams)
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') && (c < 'A' || c > 'F') {
			return fmt.Errorf("%w: transfer id must contain only hex digits", ErrInvalidParams)
		}
	}
	return nil
}

// generateTransferID creates a cryptographically random 32-hex-digit transfer ID
// read from r (defaulting to crypto/rand.Reader when r is nil).
func generateTransferID(r io.Reader) (string, error) {
	if r == nil {
		r = rand.Reader
	}
	var buf [16]byte
	if _, err := io.ReadFull(r, buf[:]); err != nil {
		return "", fmt.Errorf("herdrcore: generate transfer id: %w", err)
	}
	return hex.EncodeToString(buf[:]), nil
}

// Put writes a complete file beside a live terminal in a single plain RPC call
// (`terminal.put`). For ordinary files up to [MaxPutBytes] (8 MiB raw), Put is
// sufficient; use [TerminalsService.OpenUpload] or [TerminalsService.PutReader]
// when streaming large files in chunks over a dedicated framed connection.
// Data is never logged or included in errors. This call is mutating and is
// never retried automatically.
func (s *TerminalsService) Put(ctx context.Context, terminal, name string, data []byte) (PutResult, error) {
	if terminal == "" {
		return PutResult{}, fmt.Errorf("%w: terminal must not be empty", ErrInvalidParams)
	}
	if name == "" {
		return PutResult{}, fmt.Errorf("%w: file name must not be empty", ErrInvalidParams)
	}
	if len(data) > MaxPutBytes {
		return PutResult{}, fmt.Errorf("%w: file size %d exceeds maximum %d bytes", ErrInvalidParams, len(data), MaxPutBytes)
	}
	req := putRequest{
		Terminal: terminal,
		Name:     name,
		Data:     base64.StdEncoding.EncodeToString(data),
	}
	var out PutResult
	if err := s.client.callWithOptions(ctx, "terminal.put", req, &out, callOptions{
		mutating: true,
		validateResponse: func(_ json.RawMessage) error {
			if out.Path == "" {
				return errors.New("missing path in terminal.put result")
			}
			return nil
		},
	}); err != nil {
		return PutResult{}, err
	}
	return out, nil
}

// Upload represents an active chunked file upload (`terminal.put_begin`,
// `terminal.put_chunk`, `terminal.put_finish`, `terminal.put_abort`) bound to
// a single dedicated binary-framed connection.
//
// Because herdr-core discards an in-progress upload automatically when its
// framed connection closes, all operations on Upload share the same connection,
// and calling [Upload.Close] or [Client.Close] cleanly terminates the session
// without ever blocking.
type Upload struct {
	// fc is the dedicated framed connection for this upload session.
	fc *framedConn
	// transfer is the validated 16..64 hex-digit transfer identifier.
	transfer string
	// totalBytes is the declared total raw byte length.
	totalBytes uint64

	// opSem serializes WriteChunk, Finish, and Abort while respecting ctx.Done().
	opSem chan struct{}
	// mu guards offset and done for lock-free inspection and Close.
	mu sync.Mutex
	// offset is the cumulative raw bytes acknowledged by the core.
	offset uint64
	// done reports whether Finish, Abort, or Close has already ended the session.
	done bool
}

// OpenUpload opens a dedicated binary-framed connection and starts a chunked
// upload beside a live terminal (`terminal.put_begin`).
//
// If `terminal.put_begin` returns an unexpected transfer identifier or fails
// with [ErrUnknownOutcome], OpenUpload attempts to abort the transfer and
// closes the framed connection so the core discards any partial upload.
// Call [Upload.Finish], [Upload.Abort], or [Upload.Close] to release resources.
func (s *TerminalsService) OpenUpload(ctx context.Context, terminal, name string, totalBytes uint64, opts *UploadOptions) (*Upload, error) {
	if ctx == nil {
		return nil, fmt.Errorf("%w: context must not be nil", ErrInvalidParams)
	}
	if terminal == "" {
		return nil, fmt.Errorf("%w: terminal must not be empty", ErrInvalidParams)
	}
	if name == "" {
		return nil, fmt.Errorf("%w: file name must not be empty", ErrInvalidParams)
	}
	if totalBytes > MaxPutBytes {
		return nil, fmt.Errorf("%w: total size %d exceeds maximum %d bytes", ErrInvalidParams, totalBytes, MaxPutBytes)
	}

	var transferID string
	if opts != nil {
		transferID = opts.TransferID
	}
	if transferID == "" {
		var err error
		transferID, err = generateTransferID(s.client.cfg.randReader)
		if err != nil {
			return nil, err
		}
	} else if err := validateTransferID(transferID); err != nil {
		return nil, err
	}

	fc, err := openFramedConn(ctx, s.client)
	if err != nil {
		return nil, err
	}

	req := putBeginRequest{
		Terminal: terminal,
		Name:     name,
		Transfer: transferID,
		Bytes:    totalBytes,
	}
	var out PutBeginResult
	if err := fc.call(ctx, "terminal.put_begin", req, &out, callOptions{
		mutating: true,
		validateResponse: func(_ json.RawMessage) error {
			if out.Transfer == "" {
				return errors.New("missing transfer in terminal.put_begin result")
			}
			if out.Transfer != transferID {
				return fmt.Errorf("terminal.put_begin returned transfer %q, expected %q", out.Transfer, transferID)
			}
			return nil
		},
	}); err != nil {
		if errors.Is(err, ErrUnknownOutcome) {
			abortCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), putAbortTimeout)
			_ = fc.call(abortCtx, "terminal.put_abort", putTransferRequest{Transfer: transferID}, &json.RawMessage{}, callOptions{mutating: true})
			cancel()
		}
		_ = fc.Close()
		return nil, err
	}

	opSem := make(chan struct{}, 1)
	opSem <- struct{}{}
	return &Upload{
		fc:         fc,
		transfer:   transferID,
		totalBytes: totalBytes,
		opSem:      opSem,
	}, nil
}

// acquireOp waits for exclusive access to this Upload session while honoring
// ctx.Done(), Client.Close, and Upload.Close.
func (u *Upload) acquireOp(ctx context.Context) error {
	select {
	case <-u.opSem:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-u.fc.client.closeCtx.Done():
		return ErrClosed
	case <-u.fc.closeCh:
		return ErrClosed
	}
}

// releaseOp returns the exclusive operation token.
func (u *Upload) releaseOp() {
	u.opSem <- struct{}{}
}

// TransferID returns the transfer identifier for this upload session.
func (u *Upload) TransferID() string {
	return u.transfer
}

// Offset returns the cumulative raw bytes acknowledged by the core so far.
func (u *Upload) Offset() uint64 {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.offset
}

// WriteChunk uploads the next piece of the file at the current offset on this
// upload's framed connection (`terminal.put_chunk`). Concurrent calls to
// WriteChunk are serialized so each chunk sees the updated offset. Rejects
// chunks larger than [MaxPutChunkBytes] or that would exceed totalBytes.
// Data is never logged or included in errors. This call is mutating and is
// never retried automatically.
func (u *Upload) WriteChunk(ctx context.Context, data []byte) (PutPieceResult, error) {
	if ctx == nil {
		return PutPieceResult{}, fmt.Errorf("%w: context must not be nil", ErrInvalidParams)
	}
	if len(data) > MaxPutChunkBytes {
		return PutPieceResult{}, fmt.Errorf("%w: chunk size %d exceeds maximum %d bytes", ErrInvalidParams, len(data), MaxPutChunkBytes)
	}
	if err := u.acquireOp(ctx); err != nil {
		if errors.Is(err, ErrClosed) {
			return PutPieceResult{}, ErrClosed
		}
		return PutPieceResult{}, fmt.Errorf("herdrcore: terminal.put_chunk: %w", err)
	}
	defer u.releaseOp()

	u.mu.Lock()
	if u.done {
		u.mu.Unlock()
		return PutPieceResult{}, ErrClosed
	}
	offset := u.offset
	u.mu.Unlock()

	chunkLen := uint64(len(data))
	if chunkLen > u.totalBytes-offset {
		return PutPieceResult{}, fmt.Errorf("%w: chunk of %d bytes at offset %d exceeds declared total %d bytes", ErrInvalidParams, chunkLen, offset, u.totalBytes)
	}

	req := putChunkRequest{
		Transfer: u.transfer,
		Offset:   offset,
		Data:     base64.StdEncoding.EncodeToString(data),
	}
	var out PutPieceResult
	if err := u.fc.call(ctx, "terminal.put_chunk", req, &out, callOptions{
		mutating: true,
		validateResponse: func(raw json.RawMessage) error {
			return requireJSONKey(raw, "bytes")
		},
	}); err != nil {
		return PutPieceResult{}, err
	}
	expected := offset + chunkLen
	if out.Bytes != expected {
		return out, fmt.Errorf("%w: terminal.put_chunk reported %d bytes, expected %d", ErrInvalidResponse, out.Bytes, expected)
	}

	u.mu.Lock()
	u.offset = out.Bytes
	u.mu.Unlock()
	return out, nil
}

// Finish finalizes the upload so the file lands atomically beside the terminal
// (`terminal.put_finish`) and closes the dedicated framed connection.
//
// If fewer than totalBytes have been uploaded, Finish aborts the upload,
// closes the connection, and returns [ErrInvalidParams]. Waits for any
// in-flight WriteChunk respecting ctx. This call is mutating and is never
// retried automatically.
func (u *Upload) Finish(ctx context.Context) (PutResult, error) {
	if ctx == nil {
		return PutResult{}, fmt.Errorf("%w: context must not be nil", ErrInvalidParams)
	}
	if err := u.acquireOp(ctx); err != nil {
		if errors.Is(err, ErrClosed) {
			return PutResult{}, ErrClosed
		}
		return PutResult{}, fmt.Errorf("herdrcore: terminal.put_finish: %w", err)
	}
	defer u.releaseOp()

	u.mu.Lock()
	if u.done {
		u.mu.Unlock()
		return PutResult{}, ErrClosed
	}
	offset := u.offset
	u.done = true
	u.mu.Unlock()

	defer func() { _ = u.fc.Close() }()

	if offset != u.totalBytes {
		abortCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), putAbortTimeout)
		_ = u.fc.call(abortCtx, "terminal.put_abort", putTransferRequest{Transfer: u.transfer}, &json.RawMessage{}, callOptions{mutating: true})
		cancel()
		return PutResult{}, fmt.Errorf("%w: upload incomplete (%d of %d bytes sent); transfer aborted", ErrInvalidParams, offset, u.totalBytes)
	}

	var out PutResult
	if err := u.fc.call(ctx, "terminal.put_finish", putTransferRequest{Transfer: u.transfer}, &out, callOptions{
		mutating: true,
		validateResponse: func(_ json.RawMessage) error {
			if out.Path == "" {
				return errors.New("missing path in terminal.put_finish result")
			}
			return nil
		},
	}); err != nil {
		return PutResult{}, err
	}
	if out.Bytes != u.totalBytes {
		return out, fmt.Errorf("%w: terminal.put_finish reported %d bytes, expected %d", ErrInvalidResponse, out.Bytes, u.totalBytes)
	}
	return out, nil
}

// Abort cancels the upload on the core (`terminal.put_abort`) and closes the
// dedicated framed connection.
//
// Abort always marks the session closed and closes the framed connection before
// returning, even if ctx expires while another operation holds the connection
// (causing herdr-core to discard the unfinished transfer immediately).
func (u *Upload) Abort(ctx context.Context) error {
	if ctx == nil {
		return fmt.Errorf("%w: context must not be nil", ErrInvalidParams)
	}
	u.mu.Lock()
	if u.done {
		u.mu.Unlock()
		_ = u.fc.Close()
		return nil
	}
	u.done = true
	u.mu.Unlock()

	defer func() { _ = u.fc.Close() }()

	if err := u.acquireOp(ctx); err != nil {
		if errors.Is(err, ErrClosed) {
			return nil
		}
		return fmt.Errorf("herdrcore: terminal.put_abort: %w", err)
	}
	defer u.releaseOp()

	var out json.RawMessage
	return u.fc.call(ctx, "terminal.put_abort", putTransferRequest{Transfer: u.transfer}, &out, callOptions{
		mutating: true,
		validateResponse: func(raw json.RawMessage) error {
			trimmed := bytes.TrimSpace(raw)
			if len(trimmed) == 0 || trimmed[0] != '{' {
				return errors.New("terminal.put_abort result must be a JSON object")
			}
			return nil
		},
	})
}

// Close closes the dedicated framed connection immediately without blocking,
// even if the peer has stopped reading. Per the herdr-core protocol, closing
// the connection automatically discards any unfinished upload on the core.
func (u *Upload) Close() error {
	u.mu.Lock()
	u.done = true
	u.mu.Unlock()
	return u.fc.Close()
}

// PutReader uploads the contents of r beside a live terminal using a dedicated
// framed [Upload] session (`OpenUpload`, `WriteChunk`, `Finish`).
//
// When opts.Size is provided, PutReader reads exactly *opts.Size bytes and
// never reads beyond *opts.Size, so it works safely on streaming readers that
// do not close on EOF. On any read error, RPC error, or context cancellation,
// PutReader aborts and closes the upload session so no partial transfer remains.
func (s *TerminalsService) PutReader(ctx context.Context, terminal, name string, r io.Reader, opts *PutReaderOptions) (PutResult, error) {
	if ctx == nil {
		return PutResult{}, fmt.Errorf("%w: context must not be nil", ErrInvalidParams)
	}
	if terminal == "" {
		return PutResult{}, fmt.Errorf("%w: terminal must not be empty", ErrInvalidParams)
	}
	if name == "" {
		return PutResult{}, fmt.Errorf("%w: file name must not be empty", ErrInvalidParams)
	}
	if r == nil {
		return PutResult{}, fmt.Errorf("%w: reader must not be nil", ErrInvalidParams)
	}

	chunkSize := DefaultPutChunkBytes
	var transferID string
	var declaredSize *uint64
	if opts != nil {
		if opts.ChunkSize < 0 || opts.ChunkSize > MaxPutChunkBytes {
			return PutResult{}, fmt.Errorf("%w: chunk size %d must be between 1 and %d", ErrInvalidParams, opts.ChunkSize, MaxPutChunkBytes)
		}
		if opts.ChunkSize > 0 {
			chunkSize = opts.ChunkSize
		}
		transferID = opts.TransferID
		declaredSize = opts.Size
	}

	var (
		totalBytes uint64
		src        = r
	)
	if declaredSize != nil {
		if *declaredSize > MaxPutBytes {
			return PutResult{}, fmt.Errorf("%w: total size %d exceeds maximum %d bytes", ErrInvalidParams, *declaredSize, MaxPutBytes)
		}
		totalBytes = *declaredSize
	} else {
		limited := io.LimitReader(r, MaxPutBytes+1)
		buf, err := io.ReadAll(limited)
		if err != nil {
			return PutResult{}, fmt.Errorf("herdrcore: read upload source: %w", err)
		}
		if len(buf) > MaxPutBytes {
			return PutResult{}, fmt.Errorf("%w: upload source exceeds maximum %d bytes", ErrInvalidParams, MaxPutBytes)
		}
		totalBytes = uint64(len(buf))
		src = bytes.NewReader(buf)
	}

	upload, err := s.OpenUpload(ctx, terminal, name, totalBytes, &UploadOptions{TransferID: transferID})
	if err != nil {
		return PutResult{}, err
	}

	abortUpload := func() {
		abortCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), putAbortTimeout)
		defer cancel()
		_ = upload.Abort(abortCtx)
		_ = upload.Close()
	}

	buf := make([]byte, chunkSize)
	var offset uint64
	for offset < totalBytes {
		if ctxErr := ctx.Err(); ctxErr != nil {
			abortUpload()
			return PutResult{}, fmt.Errorf("herdrcore: terminal.put_chunk: %w", ctxErr)
		}
		remaining := totalBytes - offset
		toRead := len(buf)
		if remaining < uint64(toRead) {
			toRead = int(remaining) //nolint:gosec // remaining < len(buf) <= MaxPutChunkBytes (1 MiB)
		}
		n, readErr := io.ReadFull(src, buf[:toRead])
		if readErr != nil && !errors.Is(readErr, io.ErrUnexpectedEOF) && !errors.Is(readErr, io.EOF) {
			abortUpload()
			return PutResult{}, fmt.Errorf("herdrcore: read upload chunk: %w", readErr)
		}
		if n <= 0 {
			abortUpload()
			return PutResult{}, fmt.Errorf("%w: upload source ended at %d bytes, expected %d", ErrInvalidParams, offset, totalBytes)
		}
		if _, chunkErr := upload.WriteChunk(ctx, buf[:n]); chunkErr != nil {
			abortUpload()
			return PutResult{}, chunkErr
		}
		offset += uint64(n) //nolint:gosec // n > 0 verified above
		if errors.Is(readErr, io.ErrUnexpectedEOF) && offset < totalBytes {
			abortUpload()
			return PutResult{}, fmt.Errorf("%w: upload source ended early at %d bytes, expected %d", ErrInvalidParams, offset, totalBytes)
		}
	}

	res, err := upload.Finish(ctx)
	if err != nil {
		_ = upload.Close()
		return PutResult{}, err
	}
	return res, nil
}
