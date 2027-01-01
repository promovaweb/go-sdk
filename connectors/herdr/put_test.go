package herdrcore

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/herdr/internal/rpctest"
)

// TestPutSingleCallAndEightMiB verifies terminal.put including exact 8 MiB raw
// payload (over 11 MiB base64 JSON) with default client options.
func TestPutSingleCallAndEightMiB(t *testing.T) {
	t.Parallel()

	srv := rpctest.NewMemoryServer(t, rpctest.AllowUnexpected())
	srv.HandleResult("hello", map[string]any{
		"generation": 1,
		"version":    "0.1.23",
		"core":       map[string]any{"id": "c1", "name": "box"},
		"framed":     false,
		"methods":    []string{"hello", "terminal.put"},
		"features":   []string{},
	})
	var receivedLen int
	srv.Handle("terminal.put", func(_ context.Context, params json.RawMessage) (any, error) {
		var req struct {
			Name string `json:"name"`
			Data string `json:"data"`
		}
		_ = json.Unmarshal(params, &req)
		raw, err := base64.StdEncoding.DecodeString(req.Data)
		if err != nil {
			return nil, err
		}
		receivedLen = len(raw)
		return map[string]any{"path": "/tmp/t1/" + req.Name, "bytes": len(raw)}, nil
	})

	c, err := NewClient(WithDialFunc(func(context.Context) (net.Conn, error) {
		return srv.ClientConn(), nil
	}))
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	t.Cleanup(func() { _ = c.Close() })

	// Exact 8 MiB raw payload must succeed with default 16 MiB message cap.
	payload := bytes.Repeat([]byte("A"), MaxPutBytes)
	res, err := c.Terminals.Put(context.Background(), "t1", "exact8m.bin", payload)
	if err != nil {
		t.Fatalf("Put(8 MiB) error = %v", err)
	}
	if res.Bytes != MaxPutBytes || receivedLen != MaxPutBytes {
		t.Fatalf("Put(8 MiB) bytes=%d received=%d, want %d", res.Bytes, receivedLen, MaxPutBytes)
	}

	// Rejects > 8 MiB locally without sending.
	if _, bigErr := c.Terminals.Put(context.Background(), "t1", "big.bin", make([]byte, MaxPutBytes+1)); !errors.Is(bigErr, ErrInvalidParams) {
		t.Fatalf("Put(>8MiB) error = %v, want ErrInvalidParams", bigErr)
	}
	if _, emptyErr := c.Terminals.Put(context.Background(), "", "a.png", []byte("x")); !errors.Is(emptyErr, ErrInvalidParams) {
		t.Fatalf("Put('') error = %v, want ErrInvalidParams", emptyErr)
	}
	if _, nameErr := c.Terminals.Put(context.Background(), "t1", "", []byte("x")); !errors.Is(nameErr, ErrInvalidParams) {
		t.Fatalf("Put(empty name) error = %v, want ErrInvalidParams", nameErr)
	}
}

// TestUploadSessionFramed verifies OpenUpload, WriteChunk, Finish, Abort,
// Close, transfer ID verification, unknown-outcome abort on put_begin, and
// server-side discard when the framed connection drops.
func TestUploadSessionFramed(t *testing.T) {
	t.Parallel()

	t.Run("full_framed_upload", func(t *testing.T) {
		t.Parallel()
		srv := newFakeFramedUploadServer(t)
		c, err := NewClient(WithDialFunc(srv.dial))
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		t.Cleanup(func() { _ = c.Close() })

		up, err := c.Terminals.OpenUpload(context.Background(), "t1", "doc.bin", 10, &UploadOptions{
			TransferID: "0123456789abcdef",
		})
		if err != nil {
			t.Fatalf("OpenUpload() error = %v", err)
		}
		if up.TransferID() != "0123456789abcdef" || up.Offset() != 0 {
			t.Fatalf("Upload state = (%q, %d)", up.TransferID(), up.Offset())
		}
		if _, chunkErr := up.WriteChunk(context.Background(), []byte("hello")); chunkErr != nil {
			t.Fatalf("WriteChunk(1) error = %v", chunkErr)
		}
		if _, chunkErr := up.WriteChunk(context.Background(), []byte("world")); chunkErr != nil {
			t.Fatalf("WriteChunk(2) error = %v", chunkErr)
		}
		res, err := up.Finish(context.Background())
		if err != nil || res.Bytes != 10 || res.Path != "/tmp/t1/doc.bin" {
			t.Fatalf("Finish() = %+v, %v", res, err)
		}
		srv.mu.Lock()
		got := string(srv.finishedFiles["0123456789abcdef"])
		srv.mu.Unlock()
		if got != "helloworld" {
			t.Fatalf("server file = %q, want helloworld", got)
		}
	})

	t.Run("drop_closes_and_discards_transfer", func(t *testing.T) {
		t.Parallel()
		srv := newFakeFramedUploadServer(t)
		c, err := NewClient(WithDialFunc(srv.dial))
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		t.Cleanup(func() { _ = c.Close() })

		up, err := c.Terminals.OpenUpload(context.Background(), "t1", "half.bin", 10, nil)
		if err != nil {
			t.Fatalf("OpenUpload() error = %v", err)
		}
		if _, chunkErr := up.WriteChunk(context.Background(), []byte("half")); chunkErr != nil {
			t.Fatalf("WriteChunk() error = %v", chunkErr)
		}
		_ = up.Close()

		// Wait briefly for server goroutine to observe EOF and discard transfer.
		deadline := time.Now().Add(time.Second)
		for time.Now().Before(deadline) {
			srv.mu.Lock()
			disc := srv.discardedCount
			srv.mu.Unlock()
			if disc == 1 {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("server did not discard unfinished upload when framed connection closed")
	})

	t.Run("put_begin_mismatched_transfer_and_unknown_outcome_aborts", func(t *testing.T) {
		t.Parallel()
		srv := newFakeFramedUploadServer(t)
		srv.overrideBeginResult = func(_ string) (any, *fakeRPCError) {
			return map[string]any{"transfer": "ffffffffffffffff"}, nil
		}
		c, err := NewClient(WithDialFunc(srv.dial))
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		t.Cleanup(func() { _ = c.Close() })

		_, err = c.Terminals.OpenUpload(context.Background(), "t1", "bad.bin", 5, &UploadOptions{
			TransferID: "0123456789abcdef",
		})
		if !errors.Is(err, ErrUnknownOutcome) || !errors.Is(err, ErrInvalidResponse) {
			t.Fatalf("OpenUpload(mismatched transfer) error = %v, want ErrUnknownOutcome + ErrInvalidResponse", err)
		}
		srv.mu.Lock()
		aborts := srv.abortCount
		srv.mu.Unlock()
		if aborts != 1 {
			t.Fatalf("put_abort count after put_begin UnknownOutcome = %d, want 1", aborts)
		}
	})

	t.Run("abort_and_finish_respect_ctx_when_writechunk_stalled", func(t *testing.T) {
		t.Parallel()
		srv := newFakeFramedUploadServer(t)
		srv.stallOnMethod = "terminal.put_chunk"
		c, err := NewClient(WithDialFunc(srv.dial))
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		t.Cleanup(func() { _ = c.Close() })

		up, err := c.Terminals.OpenUpload(context.Background(), "t1", "stalled.bin", 10, nil)
		if err != nil {
			t.Fatalf("OpenUpload() error = %v", err)
		}
		writeDone := make(chan error, 1)
		go func() {
			_, wErr := up.WriteChunk(context.Background(), []byte("abc"))
			writeDone <- wErr
		}()
		time.Sleep(40 * time.Millisecond)

		// Finish with short deadline must not block indefinitely.
		finCtx, finCancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
		defer finCancel()
		if _, finErr := up.Finish(finCtx); !errors.Is(finErr, context.DeadlineExceeded) {
			t.Fatalf("Finish(stalled) error = %v, want DeadlineExceeded", finErr)
		}

		// Abort with short deadline must return promptly AND close the framed
		// connection so both the server discards the upload and WriteChunk unblocks.
		abortCtx, abortCancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
		defer abortCancel()
		start := time.Now()
		abortErr := up.Abort(abortCtx)
		elapsed := time.Since(start)
		if !errors.Is(abortErr, context.DeadlineExceeded) {
			t.Fatalf("Abort(stalled) error = %v, want DeadlineExceeded", abortErr)
		}
		if elapsed > time.Second {
			t.Fatalf("Abort(80ms) took %v, expected prompt return", elapsed)
		}
		select {
		case wErr := <-writeDone:
			if wErr == nil {
				t.Fatal("stalled WriteChunk unexpectedly succeeded after Abort")
			}
		case <-time.After(time.Second):
			t.Fatal("stalled WriteChunk did not unblock after Abort closed connection")
		}
	})

	t.Run("concurrent_writechunk_and_bounds_validation", func(t *testing.T) {
		t.Parallel()
		srv := newFakeFramedUploadServer(t)
		c, err := NewClient(WithDialFunc(srv.dial))
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		t.Cleanup(func() { _ = c.Close() })

		up, err := c.Terminals.OpenUpload(context.Background(), "t1", "conc.bin", 6, nil)
		if err != nil {
			t.Fatalf("OpenUpload() error = %v", err)
		}

		var wg sync.WaitGroup
		errs := make(chan error, 2)
		for range 2 {
			wg.Go(func() {
				_, wErr := up.WriteChunk(context.Background(), []byte("abc"))
				errs <- wErr
			})
		}
		wg.Wait()
		close(errs)
		for wErr := range errs {
			if wErr != nil {
				t.Fatalf("concurrent WriteChunk() error = %v", wErr)
			}
		}
		if up.Offset() != 6 {
			t.Fatalf("Offset() after two 3-byte chunks = %d, want 6", up.Offset())
		}
		// Chunk past totalBytes must be rejected locally.
		if _, overErr := up.WriteChunk(context.Background(), []byte("x")); !errors.Is(overErr, ErrInvalidParams) {
			t.Fatalf("WriteChunk past totalBytes error = %v, want ErrInvalidParams", overErr)
		}
		if _, finErr := up.Finish(context.Background()); finErr != nil {
			t.Fatalf("Finish() error = %v", finErr)
		}

		// Finish with missing bytes must abort and return ErrInvalidParams.
		up2, err := c.Terminals.OpenUpload(context.Background(), "t1", "short.bin", 10, nil)
		if err != nil {
			t.Fatalf("OpenUpload(2) error = %v", err)
		}
		if _, wErr := up2.WriteChunk(context.Background(), []byte("1234")); wErr != nil {
			t.Fatalf("WriteChunk(2) error = %v", wErr)
		}
		if _, finErr := up2.Finish(context.Background()); !errors.Is(finErr, ErrInvalidParams) {
			t.Fatalf("Finish(incomplete) error = %v, want ErrInvalidParams", finErr)
		}
		srv.mu.Lock()
		aborts := srv.abortCount
		srv.mu.Unlock()
		if aborts < 1 {
			t.Fatalf("abortCount after incomplete Finish = %d, want >= 1", aborts)
		}
	})
}

// TestPutReaderFramedAndNoExtraRead verifies PutReader uses a framed Upload
// session, does NOT read past declared Size on a blocking stream, and aborts
// cleanly on error or cancellation.
func TestPutReaderFramedAndNoExtraRead(t *testing.T) {
	t.Parallel()

	t.Run("reads_exact_size_without_blocking_extra_byte", func(t *testing.T) {
		t.Parallel()
		srv := newFakeFramedUploadServer(t)
		c, err := NewClient(WithDialFunc(srv.dial))
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		t.Cleanup(func() { _ = c.Close() })

		// Pipe-like reader that blocks forever if Read is called after 10 bytes.
		blockCh := make(chan struct{})
		t.Cleanup(func() { close(blockCh) })
		src := &blockingAfterNReader{
			data:  []byte("0123456789"),
			block: blockCh,
		}
		size := uint64(10)
		res, err := c.Terminals.PutReader(context.Background(), "t1", "stream.bin", src, &PutReaderOptions{
			Size:      &size,
			ChunkSize: 4,
		})
		if err != nil {
			t.Fatalf("PutReader(exact Size) error = %v", err)
		}
		if res.Bytes != 10 {
			t.Fatalf("PutReader() bytes = %d, want 10", res.Bytes)
		}
	})

	t.Run("aborts_on_chunk_error_and_cancel", func(t *testing.T) {
		t.Parallel()
		srv := newFakeFramedUploadServer(t)
		srv.failChunkErr = &fakeRPCError{Code: -32000, Message: "disk full", Data: map[string]string{"kind": "internal"}}
		c, err := NewClient(WithDialFunc(srv.dial))
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		t.Cleanup(func() { _ = c.Close() })

		_, err = c.Terminals.PutReader(context.Background(), "t1", "fail.bin", bytes.NewReader([]byte("abcdef")), &PutReaderOptions{ChunkSize: 2})
		if !errors.Is(err, ErrInternal) {
			t.Fatalf("PutReader(chunk error) = %v, want ErrInternal", err)
		}
		srv.mu.Lock()
		aborts := srv.abortCount
		srv.mu.Unlock()
		if aborts != 1 {
			t.Fatalf("abortCount = %d, want 1", aborts)
		}
	})

	t.Run("aborts_on_context_cancel", func(t *testing.T) {
		t.Parallel()
		srv := newFakeFramedUploadServer(t)
		ctx, cancel := context.WithCancel(context.Background())
		srv.onChunk = cancel
		c, err := NewClient(WithDialFunc(srv.dial))
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		t.Cleanup(func() { _ = c.Close() })

		_, err = c.Terminals.PutReader(ctx, "t1", "cancel.bin", bytes.NewReader([]byte("abcdef")), &PutReaderOptions{ChunkSize: 2})
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("PutReader(cancel) = %v, want context.Canceled", err)
		}
		// Either explicit put_abort ran or closing the framed connection discarded
		// the unfinished transfer; either way no active transfer remains on core.
		deadline := time.Now().Add(time.Second)
		for time.Now().Before(deadline) {
			srv.mu.Lock()
			cleaned := srv.abortCount + srv.discardedCount
			remaining := len(srv.activeTransfers)
			srv.mu.Unlock()
			if cleaned >= 1 && remaining == 0 {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("unfinished transfer was neither aborted nor discarded on context cancel")
	})
}

// blockingAfterNReader delivers data and then blocks until block is closed,
// proving PutReader never reads a single byte beyond a declared Size.
type blockingAfterNReader struct {
	// data holds the finite prefix to deliver.
	data []byte
	// pos tracks bytes already delivered.
	pos int
	// block blocks any Read past len(data) until closed.
	block <-chan struct{}
}

// Read serves remaining data bytes or blocks until b.block closes.
func (b *blockingAfterNReader) Read(p []byte) (int, error) {
	if b.pos < len(b.data) {
		n := copy(p, b.data[b.pos:])
		b.pos += n
		return n, nil
	}
	<-b.block
	return 0, io.EOF
}
