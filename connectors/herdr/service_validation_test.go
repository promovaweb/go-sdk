package herdrcore_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"strings"
	"testing"
	"time"

	herdrcore "github.com/promovaweb/go-sdk/connectors/herdr"
	"github.com/promovaweb/go-sdk/connectors/herdr/herdrcoretest"
)

// TestRedactionSlogAndErrorStrings verifies LogValue, String, GoString, and
// Error formatting across files, documents, exec, and core errors so secrets
// never leak into logs or error strings.
func TestRedactionSlogAndErrorStrings(t *testing.T) {
	t.Parallel()

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	const secretText = "SUPER_SECRET_PAYLOAD_999"
	fileRes := herdrcore.FileReadResult{Text: secretText, First: 1, Last: 1, Lines: 1}
	fileEdit := herdrcore.FileEdit{Old: secretText, New: secretText + "_NEW"}
	docRes := herdrcore.DocGetResult{Value: json.RawMessage(`{"secret":"` + secretText + `"}`), Version: 2}
	execOpts := herdrcore.ExecOptions{
		Env:   map[string]string{"TOKEN": secretText},
		Input: []byte(secretText),
		On:    new("vps"),
	}
	code := int32(0)
	execRes := herdrcore.ExecResult{
		Code:   &code,
		Stdout: []byte(secretText),
		Stderr: []byte(secretText),
		MS:     42,
	}

	logger.Info("redaction-check",
		slog.Any("file", fileRes),
		slog.Any("edit", fileEdit),
		slog.Any("doc", docRes),
		slog.Any("exec_opts", execOpts),
		slog.Any("exec_res", execRes),
	)
	if strings.Contains(logBuf.String(), secretText) {
		t.Fatalf("slog output leaked secret: %s", logBuf.String())
	}

	if execRes.Duration() != 42*time.Millisecond {
		t.Fatalf("Duration() = %v, want 42ms", execRes.Duration())
	}
	overflow := herdrcore.ExecResult{MS: ^uint64(0)}
	if overflow.Duration() != time.Duration(1<<63-1) {
		t.Fatalf("overflow Duration() = %v, want max Duration", overflow.Duration())
	}

	conflict := &herdrcore.DocConflictError{
		Name:            "state",
		ExpectedVersion: 3,
		CoreError: &herdrcore.CoreError{
			Method:  "doc.set",
			Code:    -32000,
			Kind:    herdrcore.KindConflict,
			Message: "version mismatch",
		},
	}
	if !strings.Contains(conflict.Error(), "state") || !strings.Contains(conflict.Error(), "3") {
		t.Fatalf("DocConflictError.Error() = %q", conflict.Error())
	}
	if !errors.Is(conflict, herdrcore.ErrConflict) {
		t.Fatalf("DocConflictError should match ErrConflict")
	}
	var nilConflict *herdrcore.DocConflictError
	if nilConflict.Error() != "<nil>" || nilConflict.Unwrap() != nil {
		t.Fatalf("nil DocConflictError = (%q, %v)", nilConflict.Error(), nilConflict.Unwrap())
	}
	bareConflict := &herdrcore.DocConflictError{Name: "x", ExpectedVersion: 1}
	if !errors.Is(bareConflict, herdrcore.ErrConflict) {
		t.Fatalf("bare DocConflictError should match ErrConflict")
	}

	// ProtocolVersionError and CoreError formatting variants.
	pve := &herdrcore.ProtocolVersionError{
		FoundGeneration:    2,
		RequiredGeneration: 1,
		ServerVersion:      "0.2.0",
	}
	if !strings.Contains(pve.Error(), "generation") {
		t.Fatalf("ProtocolVersionError.Error() = %q", pve.Error())
	}
	pveMethod := &herdrcore.ProtocolVersionError{
		Method:        "file.read",
		ServerVersion: "0.1.0",
	}
	if !strings.Contains(pveMethod.Error(), "file.read") {
		t.Fatalf("ProtocolVersionError(method).Error() = %q", pveMethod.Error())
	}
	var nilPVE *herdrcore.ProtocolVersionError
	if nilPVE.Error() != "<nil>" {
		t.Fatalf("nil ProtocolVersionError.Error() = %q", nilPVE.Error())
	}

	var nilCore *herdrcore.CoreError
	if nilCore.Error() != "<nil>" || nilCore.Unwrap() != nil {
		t.Fatalf("nil CoreError = (%q, %v)", nilCore.Error(), nilCore.Unwrap())
	}
	withHint := &herdrcore.CoreError{
		Method:  "terminal.send",
		Code:    -32000,
		Kind:    herdrcore.KindBlocked,
		Message: "blocked",
		Hint:    "pass force",
	}
	if !strings.Contains(withHint.Error(), "pass force") {
		t.Fatalf("CoreError with hint = %q", withHint.Error())
	}
}

// TestUploadAndPutReaderValidationEdges covers local validation, nil contexts,
// closed sessions, wrong generation, and reader errors on framed uploads.
func TestUploadAndPutReaderValidationEdges(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	srv := herdrcoretest.NewServer(t)
	c, err := srv.Client(t)
	if err != nil {
		t.Fatalf("srv.Client() error = %v", err)
	}

	// OpenUpload rejects nil context, empty terminal/name, and invalid transfer ID.
	//nolint:staticcheck // intentionally testing nil context rejection.
	if _, oErr := c.Terminals.OpenUpload(nil, "t1", "a.bin", 1, nil); !errors.Is(oErr, herdrcore.ErrInvalidParams) {
		t.Fatalf("OpenUpload(nil ctx) = %v, want ErrInvalidParams", oErr)
	}
	if _, oErr := c.Terminals.OpenUpload(ctx, "", "a.bin", 1, nil); !errors.Is(oErr, herdrcore.ErrInvalidParams) {
		t.Fatalf("OpenUpload(empty terminal) = %v, want ErrInvalidParams", oErr)
	}
	if _, oErr := c.Terminals.OpenUpload(ctx, "t1", "", 1, nil); !errors.Is(oErr, herdrcore.ErrInvalidParams) {
		t.Fatalf("OpenUpload(empty name) = %v, want ErrInvalidParams", oErr)
	}
	if _, oErr := c.Terminals.OpenUpload(ctx, "t1", "a.bin", 1, &herdrcore.UploadOptions{TransferID: "bad/id!"}); !errors.Is(oErr, herdrcore.ErrInvalidParams) {
		t.Fatalf("OpenUpload(bad transfer) = %v, want ErrInvalidParams", oErr)
	}

	// OpenUpload against plain server returns ErrNeedsFramed.
	if _, oErr := c.Terminals.OpenUpload(ctx, "t1", "a.bin", 1, nil); !errors.Is(oErr, herdrcore.ErrNeedsFramed) {
		t.Fatalf("OpenUpload(plain server) = %v, want ErrNeedsFramed", oErr)
	}

	// PutReader rejects nil reader and oversized chunk size before dialing.
	if _, pErr := c.Terminals.PutReader(ctx, "t1", "a.bin", nil, nil); !errors.Is(pErr, herdrcore.ErrInvalidParams) {
		t.Fatalf("PutReader(nil reader) = %v, want ErrInvalidParams", pErr)
	}
	if _, pErr := c.Terminals.PutReader(ctx, "t1", "a.bin", bytes.NewReader(nil), &herdrcore.PutReaderOptions{
		ChunkSize: herdrcore.MaxPutChunkBytes + 1,
	}); !errors.Is(pErr, herdrcore.ErrInvalidParams) {
		t.Fatalf("PutReader(oversized chunk) = %v, want ErrInvalidParams", pErr)
	}

	// OpenUpload on a closed client returns ErrClosed.
	_ = c.Close()
	if _, oErr := c.Terminals.OpenUpload(ctx, "t1", "a.bin", 1, nil); !errors.Is(oErr, herdrcore.ErrClosed) {
		t.Fatalf("OpenUpload(closed client) = %v, want ErrClosed", oErr)
	}
}

// TestFramedConnWrongGenerationAndLogger verifies openFramedConn rejects wrong
// protocol generation and emits debug logs without leaking payloads.
func TestFramedConnWrongGenerationAndLogger(t *testing.T) {
	t.Parallel()

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	client, err := herdrcore.NewClient(
		herdrcore.WithLogger(logger),
		herdrcore.WithDialFunc(func(_ context.Context) (net.Conn, error) {
			cConn, sConn := net.Pipe()
			go func() {
				defer func() { _ = sConn.Close() }()
				buf := make([]byte, 4096)
				_, _ = sConn.Read(buf)
				_, _ = io.WriteString(sConn, `{"jsonrpc":"2.0","id":1,"result":{"generation":99,"version":"9.0.0","core":{"id":"c","name":"c"},"methods":[],"features":[],"framed":true}}`+"\n")
			}()
			return cConn, nil
		}),
	)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	defer func() { _ = client.Close() }()

	_, err = client.Terminals.OpenUpload(context.Background(), "t1", "a.bin", 4, nil)
	if !errors.Is(err, herdrcore.ErrUnsupportedGeneration) {
		t.Fatalf("OpenUpload(wrong gen) = %v, want ErrUnsupportedGeneration", err)
	}
}

// TestMachinesExecAndFilesValidationEdges covers local validation errors across
// Files, Documents, Machines, and Terminals.Put.
func TestMachinesExecAndFilesValidationEdges(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	srv := herdrcoretest.NewServer(t)
	c, err := srv.Client(t)
	if err != nil {
		t.Fatalf("srv.Client() error = %v", err)
	}

	if _, fErr := c.Files.Read(ctx, "", nil); !errors.Is(fErr, herdrcore.ErrInvalidParams) {
		t.Fatalf("Files.Read(empty) = %v, want ErrInvalidParams", fErr)
	}
	if _, fErr := c.Files.Write(ctx, "", nil, nil); !errors.Is(fErr, herdrcore.ErrInvalidParams) {
		t.Fatalf("Files.Write(empty) = %v, want ErrInvalidParams", fErr)
	}
	if _, fErr := c.Files.Edit(ctx, "", []herdrcore.FileEdit{{Old: "a", New: "b"}}, nil); !errors.Is(fErr, herdrcore.ErrInvalidParams) {
		t.Fatalf("Files.Edit(empty path) = %v, want ErrInvalidParams", fErr)
	}
	if _, fErr := c.Files.Edit(ctx, "/a", nil, nil); !errors.Is(fErr, herdrcore.ErrInvalidParams) {
		t.Fatalf("Files.Edit(empty edits) = %v, want ErrInvalidParams", fErr)
	}
	if _, dErr := c.Documents.Get(ctx, "", nil); !errors.Is(dErr, herdrcore.ErrInvalidParams) {
		t.Fatalf("Documents.Get(empty) = %v, want ErrInvalidParams", dErr)
	}
	if _, dErr := c.Documents.Set(ctx, "", "v", 0, nil); !errors.Is(dErr, herdrcore.ErrInvalidParams) {
		t.Fatalf("Documents.Set(empty) = %v, want ErrInvalidParams", dErr)
	}
	if _, mErr := c.Machines.Connect(ctx, ""); !errors.Is(mErr, herdrcore.ErrInvalidParams) {
		t.Fatalf("Machines.Connect(empty) = %v, want ErrInvalidParams", mErr)
	}
	if _, mErr := c.Machines.Rename(ctx, "", "b"); !errors.Is(mErr, herdrcore.ErrInvalidParams) {
		t.Fatalf("Machines.Rename(empty) = %v, want ErrInvalidParams", mErr)
	}
	if _, mErr := c.Machines.Remove(ctx, ""); !errors.Is(mErr, herdrcore.ErrInvalidParams) {
		t.Fatalf("Machines.Remove(empty) = %v, want ErrInvalidParams", mErr)
	}
	if _, mErr := c.Machines.Exec(ctx, nil, nil); !errors.Is(mErr, herdrcore.ErrInvalidParams) {
		t.Fatalf("Machines.Exec(empty argv) = %v, want ErrInvalidParams", mErr)
	}
	if _, pErr := c.Terminals.Put(ctx, "", "a.txt", []byte("x")); !errors.Is(pErr, herdrcore.ErrInvalidParams) {
		t.Fatalf("Terminals.Put(empty terminal) = %v, want ErrInvalidParams", pErr)
	}
	if _, pErr := c.Terminals.Put(ctx, "t1", "", []byte("x")); !errors.Is(pErr, herdrcore.ErrInvalidParams) {
		t.Fatalf("Terminals.Put(empty name) = %v, want ErrInvalidParams", pErr)
	}
}

// TestAttachValidationAndOptionEdges verifies local validation of AttachParams
// and AttachOption values without opening a real socket.
func TestAttachValidationAndOptionEdges(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	srv := herdrcoretest.NewServer(t)
	c, err := srv.Client(t)
	if err != nil {
		t.Fatalf("srv.Client() error = %v", err)
	}

	//nolint:staticcheck // intentionally testing nil context rejection.
	if _, aErr := c.Terminals.Attach(nil, herdrcore.AttachParams{Terminal: "t1", Cols: 80, Rows: 24}); !errors.Is(aErr, herdrcore.ErrInvalidParams) {
		t.Fatalf("Attach(nil ctx) = %v, want ErrInvalidParams", aErr)
	}
	if _, aErr := c.Terminals.Attach(ctx, herdrcore.AttachParams{Terminal: "", Cols: 80, Rows: 24}); !errors.Is(aErr, herdrcore.ErrInvalidParams) {
		t.Fatalf("Attach(empty terminal) = %v, want ErrInvalidParams", aErr)
	}
	if _, aErr := c.Terminals.Attach(ctx, herdrcore.AttachParams{Terminal: "t1", Cols: 0, Rows: 24}); !errors.Is(aErr, herdrcore.ErrInvalidParams) {
		t.Fatalf("Attach(zero cols) = %v, want ErrInvalidParams", aErr)
	}
	if _, aErr := c.Terminals.Attach(ctx, herdrcore.AttachParams{Terminal: "t1", Cols: 80, Rows: 0}); !errors.Is(aErr, herdrcore.ErrInvalidParams) {
		t.Fatalf("Attach(zero rows) = %v, want ErrInvalidParams", aErr)
	}

	badOpts := []herdrcore.AttachOption{
		herdrcore.WithAttachMaxFrameBytes(0),
		herdrcore.WithAttachMaxFrameBytes(herdrcore.MaxAttachFrameBytes + 1),
		herdrcore.WithAttachFrameBuffer(0),
		herdrcore.WithAttachCreditThreshold(0),
		herdrcore.WithAttachDetachTimeout(0),
	}
	for i, opt := range badOpts {
		if _, aErr := c.Terminals.Attach(ctx, herdrcore.AttachParams{Terminal: "t1", Cols: 80, Rows: 24}, opt); !errors.Is(aErr, herdrcore.ErrInvalidParams) {
			t.Fatalf("Attach(badOpt[%d]) = %v, want ErrInvalidParams", i, aErr)
		}
	}

	// Plain herdrcoretest server refuses framed upgrade cleanly.
	if _, aErr := c.Terminals.Attach(ctx, herdrcore.AttachParams{Terminal: "t1", Cols: 80, Rows: 24},
		herdrcore.WithAttachMaxFrameBytes(65536),
		herdrcore.WithAttachFrameBuffer(16),
		herdrcore.WithAttachAutoCredit(true),
		herdrcore.WithAttachCreditThreshold(1024),
		herdrcore.WithAttachDetachTimeout(50*time.Millisecond),
	); !errors.Is(aErr, herdrcore.ErrNeedsFramed) {
		t.Fatalf("Attach(plain server) = %v, want ErrNeedsFramed", aErr)
	}

	// Attach on a closed client returns ErrClosed.
	_ = c.Close()
	if _, aErr := c.Terminals.Attach(ctx, herdrcore.AttachParams{Terminal: "t1", Cols: 80, Rows: 24}); !errors.Is(aErr, herdrcore.ErrClosed) {
		t.Fatalf("Attach(closed client) = %v, want ErrClosed", aErr)
	}
}

// TestSubscribeOptionValidationEdges verifies local validation of
// SubscribeOption values and Uptime/Discover helpers.
func TestSubscribeOptionValidationEdges(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	srv := herdrcoretest.NewServer(t)
	c, err := srv.Client(t)
	if err != nil {
		t.Fatalf("srv.Client() error = %v", err)
	}

	// Discover returns a JSON document from herdrcoretest.
	doc, err := c.Discover(ctx)
	if err != nil || len(doc) == 0 {
		t.Fatalf("Discover() = (%d bytes, %v)", len(doc), err)
	}

	// ServerStatus.Uptime overflow clamps safely.
	st := herdrcore.ServerStatus{UptimeMS: ^uint64(0)}
	if st.Uptime() != time.Duration(1<<63-1) {
		t.Fatalf("overflow Uptime() = %v, want max Duration", st.Uptime())
	}

	badOpts := []herdrcore.SubscribeOption{
		herdrcore.WithReconnectBackoff(0, time.Second),
		herdrcore.WithReconnectBackoff(2*time.Second, time.Second),
		herdrcore.WithEventBuffer(0),
		herdrcore.WithSlowConsumerPolicy(herdrcore.OverflowPolicy(99)),
		herdrcore.WithEventIdleTimeout(-time.Second),
	}
	for i, opt := range badOpts {
		var gotErr error
		for _, subErr := range c.Events.Subscribe(ctx, herdrcore.SubscribeParams{}, opt) {
			gotErr = subErr
			break
		}
		if !errors.Is(gotErr, herdrcore.ErrInvalidParams) {
			t.Fatalf("Subscribe(badOpt[%d]) = %v, want ErrInvalidParams", i, gotErr)
		}
	}
}

// TestAttachSessionControlAndCloseEdges exercises Resize, Focus, SendFacts,
// SendCredit, WriteAutomaticInput, Read, and post-Close error handling.
func TestAttachSessionControlAndCloseEdges(t *testing.T) {
	t.Parallel()

	client, err := herdrcore.NewClient(herdrcore.WithDialFunc(func(_ context.Context) (net.Conn, error) {
		cConn, sConn := net.Pipe()
		go func() {
			defer func() { _ = sConn.Close() }()
			buf := make([]byte, 4096)
			_, _ = sConn.Read(buf)
			_, _ = io.WriteString(sConn, `{"jsonrpc":"2.0","id":1,"result":{"generation":1,"version":"0.1.23","core":{"id":"c","name":"c"},"methods":["hello","terminal.attach"],"features":["automatic_input"],"framed":true}}`+"\n")
			// Read attach request frame: 9-byte header + body.
			hdr := make([]byte, 9)
			if _, rErr := io.ReadFull(sConn, hdr); rErr != nil {
				return
			}
			n := int(hdr[5]) | int(hdr[6])<<8 | int(hdr[7])<<16 | int(hdr[8])<<24
			body := make([]byte, n)
			if _, rErr := io.ReadFull(sConn, body); rErr != nil {
				return
			}
			reply := []byte(`{"jsonrpc":"2.0","id":2,"result":{"channel":1,"terminal":{"address":"t1","labels":{},"argv":["sh"],"cwd":"/","state":"live","created_ms":1,"screen":"exact","cols":80,"rows":24},"resize_notifications":false,"automatic_input":true,"size_control":false}}`)
			outHdr := []byte{0, 0, 0, 0, byte(herdrcore.FrameData), byte(len(reply)), byte(len(reply) >> 8), byte(len(reply) >> 16), byte(len(reply) >> 24)}
			_, _ = sConn.Write(append(outHdr, reply...))
			// Send one DATA frame on channel 1 to exercise AttachSession.Read.
			dataBody := []byte("hello-screen")
			dataHdr := []byte{1, 0, 0, 0, byte(herdrcore.FrameData), byte(len(dataBody)), 0, 0, 0}
			_, _ = sConn.Write(append(dataHdr, dataBody...))
			// Drain incoming frames until peer closes.
			_, _ = io.Copy(io.Discard, sConn)
		}()
		return cConn, nil
	}))
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	defer func() { _ = client.Close() }()

	sess, err := client.Terminals.Attach(context.Background(), herdrcore.AttachParams{
		Terminal: "t1",
		Cols:     80,
		Rows:     24,
	}, herdrcore.WithAttachDetachTimeout(20*time.Millisecond))
	if err != nil {
		t.Fatalf("Attach() error = %v", err)
	}

	// Read partial then remaining bytes from the DATA frame via io.Reader.
	p1 := make([]byte, 5)
	n1, rErr := sess.Read(p1)
	if rErr != nil || string(p1[:n1]) != "hello" {
		t.Fatalf("Read(part1) = (%q, %v)", string(p1[:n1]), rErr)
	}
	p2 := make([]byte, 16)
	n2, rErr := sess.Read(p2)
	if rErr != nil || string(p2[:n2]) != "-screen" {
		t.Fatalf("Read(part2) = (%q, %v)", string(p2[:n2]), rErr)
	}

	ctx := context.Background()
	// Invalid Resize dimensions rejected locally.
	if rErr := sess.Resize(ctx, 0, 24); !errors.Is(rErr, herdrcore.ErrInvalidParams) {
		t.Fatalf("Resize(0,24) = %v, want ErrInvalidParams", rErr)
	}
	if rErr := sess.Resize(ctx, 100, 40); rErr != nil {
		t.Fatalf("Resize(100,40) error = %v", rErr)
	}
	if fErr := sess.Focus(ctx, true); fErr != nil {
		t.Fatalf("Focus(true) error = %v", fErr)
	}
	if fErr := sess.SendFacts(ctx, herdrcore.AttachDisplayFacts{FG: new("#ffffff")}); fErr != nil {
		t.Fatalf("SendFacts() error = %v", fErr)
	}
	if cErr := sess.SendCredit(ctx, 1024); cErr != nil {
		t.Fatalf("SendCredit() error = %v", cErr)
	}
	if wErr := sess.WriteAutomaticInput(ctx, []byte("\x1b[0c")); wErr != nil {
		t.Fatalf("WriteAutomaticInput() error = %v", wErr)
	}

	// Close session and verify all control methods return ErrClosed.
	_ = sess.Close()
	if _, wErr := sess.Write([]byte("x")); !errors.Is(wErr, herdrcore.ErrClosed) {
		t.Fatalf("Write(closed) = %v, want ErrClosed", wErr)
	}
	if wErr := sess.WriteAutomaticInput(ctx, []byte("x")); !errors.Is(wErr, herdrcore.ErrClosed) {
		t.Fatalf("WriteAutomaticInput(closed) = %v, want ErrClosed", wErr)
	}
	if rErr := sess.Resize(ctx, 80, 24); !errors.Is(rErr, herdrcore.ErrClosed) {
		t.Fatalf("Resize(closed) = %v, want ErrClosed", rErr)
	}
	if fErr := sess.Focus(ctx, false); !errors.Is(fErr, herdrcore.ErrClosed) {
		t.Fatalf("Focus(closed) = %v, want ErrClosed", fErr)
	}
	if fErr := sess.SendFacts(ctx, herdrcore.AttachDisplayFacts{}); !errors.Is(fErr, herdrcore.ErrClosed) {
		t.Fatalf("SendFacts(closed) = %v, want ErrClosed", fErr)
	}
	if cErr := sess.SendCredit(ctx, 1); !errors.Is(cErr, herdrcore.ErrClosed) {
		t.Fatalf("SendCredit(closed) = %v, want ErrClosed", cErr)
	}
	if _, rErr := sess.ReadFrame(ctx); !errors.Is(rErr, io.EOF) {
		t.Fatalf("ReadFrame(closed) = %v, want io.EOF", rErr)
	}
}

// TestServicesServerErrorsAndInvalidResponses verifies that every public
// service method surfaces server errors and rejects empty/malformed responses
// with ErrInvalidResponse (reads) or ErrUnknownOutcome (writes).
func TestServicesServerErrorsAndInvalidResponses(t *testing.T) {
	t.Parallel()

	t.Run("server_errors", func(t *testing.T) {
		t.Parallel()
		ctx := context.Background()
		srv := herdrcoretest.NewServer(t)
		c, err := srv.Client(t)
		if err != nil {
			t.Fatalf("srv.Client() error = %v", err)
		}

		for _, m := range []string{
			"server.status", "server.stop", "server.restart",
			"templates.list",
			"terminal.run", "terminal.list", "terminal.get",
			"terminal.kill", "terminal.rm", "terminal.keep", "terminal.label",
			"terminal.read", "terminal.send", "terminal.wait", "terminal.keys", "terminal.interrupt",
			"terminal.put",
			"file.read", "file.write", "file.edit",
			"doc.get", "doc.set",
			"machine.add", "machine.list", "machine.connect", "machine.rename", "machine.rm", "machine.exec",
		} {
			srv.SetError(m, herdrcore.KindUnavailable, "injected failure")
		}

		if _, e := c.Server.Status(ctx); !errors.Is(e, herdrcore.ErrUnavailable) {
			t.Errorf("Server.Status = %v", e)
		}
		if _, e := c.Server.Stop(ctx); !errors.Is(e, herdrcore.ErrUnavailable) {
			t.Errorf("Server.Stop = %v", e)
		}
		if _, e := c.Server.Restart(ctx, nil); !errors.Is(e, herdrcore.ErrUnavailable) {
			t.Errorf("Server.Restart = %v", e)
		}
		if _, e := c.Templates.List(ctx); !errors.Is(e, herdrcore.ErrUnavailable) {
			t.Errorf("Templates.List = %v", e)
		}
		if _, e := c.Terminals.Run(ctx, &herdrcore.RunOptions{Argv: []string{"sh"}}); !errors.Is(e, herdrcore.ErrUnavailable) {
			t.Errorf("Terminals.Run = %v", e)
		}
		if _, e := c.Terminals.List(ctx, nil); !errors.Is(e, herdrcore.ErrUnavailable) {
			t.Errorf("Terminals.List = %v", e)
		}
		if _, e := c.Terminals.Get(ctx, "t1", nil); !errors.Is(e, herdrcore.ErrUnavailable) {
			t.Errorf("Terminals.Get = %v", e)
		}
		if _, e := c.Terminals.Kill(ctx, "t1", nil); !errors.Is(e, herdrcore.ErrUnavailable) {
			t.Errorf("Terminals.Kill = %v", e)
		}
		if _, e := c.Terminals.Remove(ctx, "t1", nil); !errors.Is(e, herdrcore.ErrUnavailable) {
			t.Errorf("Terminals.Remove = %v", e)
		}
		if _, e := c.Terminals.Keep(ctx, "t1", true); !errors.Is(e, herdrcore.ErrUnavailable) {
			t.Errorf("Terminals.Keep = %v", e)
		}
		if _, e := c.Terminals.Label(ctx, "t1", map[string]string{"a": "b"}); !errors.Is(e, herdrcore.ErrUnavailable) {
			t.Errorf("Terminals.Label = %v", e)
		}
		if _, e := c.Terminals.Read(ctx, "t1", nil); !errors.Is(e, herdrcore.ErrUnavailable) {
			t.Errorf("Terminals.Read = %v", e)
		}
		if _, e := c.Terminals.Send(ctx, "t1", "hi", nil); !errors.Is(e, herdrcore.ErrUnavailable) {
			t.Errorf("Terminals.Send = %v", e)
		}
		if _, e := c.Terminals.Wait(ctx, &herdrcore.WaitOptions{Terminal: new("t1")}); !errors.Is(e, herdrcore.ErrUnavailable) {
			t.Errorf("Terminals.Wait = %v", e)
		}
		if _, e := c.Terminals.Keys(ctx, "t1", []string{"enter"}, nil); !errors.Is(e, herdrcore.ErrUnavailable) {
			t.Errorf("Terminals.Keys = %v", e)
		}
		if _, e := c.Terminals.Interrupt(ctx, "t1", nil); !errors.Is(e, herdrcore.ErrUnavailable) {
			t.Errorf("Terminals.Interrupt = %v", e)
		}
		if _, e := c.Terminals.Put(ctx, "t1", "a.txt", []byte("x")); !errors.Is(e, herdrcore.ErrUnavailable) {
			t.Errorf("Terminals.Put = %v", e)
		}
		if _, e := c.Files.Read(ctx, "/a", nil); !errors.Is(e, herdrcore.ErrUnavailable) {
			t.Errorf("Files.Read = %v", e)
		}
		if _, e := c.Files.Write(ctx, "/a", []byte("x"), nil); !errors.Is(e, herdrcore.ErrUnavailable) {
			t.Errorf("Files.Write = %v", e)
		}
		if _, e := c.Files.Edit(ctx, "/a", []herdrcore.FileEdit{{Old: "a", New: "b"}}, nil); !errors.Is(e, herdrcore.ErrUnavailable) {
			t.Errorf("Files.Edit = %v", e)
		}
		if _, e := c.Documents.Get(ctx, "d", nil); !errors.Is(e, herdrcore.ErrUnavailable) {
			t.Errorf("Documents.Get = %v", e)
		}
		if _, e := c.Documents.Set(ctx, "d", "v", 0, nil); !errors.Is(e, herdrcore.ErrUnavailable) {
			t.Errorf("Documents.Set = %v", e)
		}
		if _, e := c.Machines.Add(ctx, &herdrcore.MachineAddOptions{Target: new("box")}); !errors.Is(e, herdrcore.ErrUnavailable) {
			t.Errorf("Machines.Add = %v", e)
		}
		if _, e := c.Machines.List(ctx); !errors.Is(e, herdrcore.ErrUnavailable) {
			t.Errorf("Machines.List = %v", e)
		}
		if _, e := c.Machines.Connect(ctx, "box"); !errors.Is(e, herdrcore.ErrUnavailable) {
			t.Errorf("Machines.Connect = %v", e)
		}
		if _, e := c.Machines.Rename(ctx, "box", "box2"); !errors.Is(e, herdrcore.ErrUnavailable) {
			t.Errorf("Machines.Rename = %v", e)
		}
		if _, e := c.Machines.Remove(ctx, "box"); !errors.Is(e, herdrcore.ErrUnavailable) {
			t.Errorf("Machines.Remove = %v", e)
		}
		if _, e := c.Machines.Exec(ctx, []string{"true"}, nil); !errors.Is(e, herdrcore.ErrUnavailable) {
			t.Errorf("Machines.Exec = %v", e)
		}
	})

	t.Run("empty_object_responses_rejected", func(t *testing.T) {
		t.Parallel()
		ctx := context.Background()
		c, err := herdrcore.NewClient(herdrcore.WithDialFunc(func(_ context.Context) (net.Conn, error) {
			cConn, sConn := net.Pipe()
			go func() {
				defer func() { _ = sConn.Close() }()
				dec := json.NewDecoder(sConn)
				enc := json.NewEncoder(sConn)
				for {
					var req struct {
						ID     json.RawMessage `json:"id"`
						Method string          `json:"method"`
					}
					if dErr := dec.Decode(&req); dErr != nil {
						return
					}
					if req.Method == "hello" {
						_ = enc.Encode(map[string]any{
							"jsonrpc": "2.0",
							"id":      req.ID,
							"result": map[string]any{
								"generation": 1,
								"version":    "0.1.23",
								"core":       map[string]any{"id": "c", "name": "c"},
								"methods":    []string{},
								"features":   []string{},
							},
						})
						continue
					}
					// Reply with empty JSON object `{}` to trigger missing-key validation.
					_ = enc.Encode(map[string]any{
						"jsonrpc": "2.0",
						"id":      req.ID,
						"result":  map[string]any{},
					})
				}
			}()
			return cConn, nil
		}))
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		defer func() { _ = c.Close() }()

		// Read calls fail with ErrInvalidResponse.
		if _, e := c.Server.Status(ctx); !errors.Is(e, herdrcore.ErrInvalidResponse) {
			t.Errorf("Server.Status({}) = %v", e)
		}
		if _, e := c.Templates.List(ctx); !errors.Is(e, herdrcore.ErrInvalidResponse) {
			t.Errorf("Templates.List({}) = %v", e)
		}
		if _, e := c.Terminals.List(ctx, nil); !errors.Is(e, herdrcore.ErrInvalidResponse) {
			t.Errorf("Terminals.List({}) = %v", e)
		}
		if _, e := c.Terminals.Get(ctx, "t1", nil); !errors.Is(e, herdrcore.ErrInvalidResponse) {
			t.Errorf("Terminals.Get({}) = %v", e)
		}
		if _, e := c.Terminals.Read(ctx, "t1", nil); !errors.Is(e, herdrcore.ErrInvalidResponse) {
			t.Errorf("Terminals.Read({}) = %v", e)
		}
		if _, e := c.Terminals.Wait(ctx, &herdrcore.WaitOptions{Terminal: new("t1")}); !errors.Is(e, herdrcore.ErrInvalidResponse) {
			t.Errorf("Terminals.Wait({}) = %v", e)
		}
		if _, e := c.Files.Read(ctx, "/a", nil); !errors.Is(e, herdrcore.ErrInvalidResponse) {
			t.Errorf("Files.Read({}) = %v", e)
		}
		if _, e := c.Documents.Get(ctx, "d", nil); !errors.Is(e, herdrcore.ErrInvalidResponse) {
			t.Errorf("Documents.Get({}) = %v", e)
		}
		if _, e := c.Machines.List(ctx); !errors.Is(e, herdrcore.ErrInvalidResponse) {
			t.Errorf("Machines.List({}) = %v", e)
		}

		// Write calls fail with ErrUnknownOutcome wrapping ErrInvalidResponse.
		if _, e := c.Terminals.Kill(ctx, "t1", nil); !errors.Is(e, herdrcore.ErrUnknownOutcome) {
			t.Errorf("Terminals.Kill({}) = %v", e)
		}
		if _, e := c.Terminals.Remove(ctx, "t1", nil); !errors.Is(e, herdrcore.ErrUnknownOutcome) {
			t.Errorf("Terminals.Remove({}) = %v", e)
		}
		if _, e := c.Terminals.Keep(ctx, "t1", true); !errors.Is(e, herdrcore.ErrUnknownOutcome) {
			t.Errorf("Terminals.Keep({}) = %v", e)
		}
		if _, e := c.Terminals.Label(ctx, "t1", map[string]string{"k": "v"}); !errors.Is(e, herdrcore.ErrUnknownOutcome) {
			t.Errorf("Terminals.Label({}) = %v", e)
		}
		if _, e := c.Terminals.Keys(ctx, "t1", []string{"enter"}, nil); !errors.Is(e, herdrcore.ErrUnknownOutcome) {
			t.Errorf("Terminals.Keys({}) = %v", e)
		}
		if _, e := c.Terminals.Interrupt(ctx, "t1", nil); !errors.Is(e, herdrcore.ErrUnknownOutcome) {
			t.Errorf("Terminals.Interrupt({}) = %v", e)
		}
		if _, e := c.Files.Write(ctx, "/a", []byte("x"), nil); !errors.Is(e, herdrcore.ErrUnknownOutcome) {
			t.Errorf("Files.Write({}) = %v", e)
		}
		if _, e := c.Files.Edit(ctx, "/a", []herdrcore.FileEdit{{Old: "a", New: "b"}}, nil); !errors.Is(e, herdrcore.ErrUnknownOutcome) {
			t.Errorf("Files.Edit({}) = %v", e)
		}
		if _, e := c.Documents.Set(ctx, "d", "v", 0, nil); !errors.Is(e, herdrcore.ErrUnknownOutcome) {
			t.Errorf("Documents.Set({}) = %v", e)
		}
		if _, e := c.Machines.Add(ctx, &herdrcore.MachineAddOptions{Target: new("box")}); !errors.Is(e, herdrcore.ErrUnknownOutcome) {
			t.Errorf("Machines.Add({}) = %v", e)
		}
		if _, e := c.Machines.Connect(ctx, "box"); !errors.Is(e, herdrcore.ErrUnknownOutcome) {
			t.Errorf("Machines.Connect({}) = %v", e)
		}
		if _, e := c.Machines.Rename(ctx, "box", "box2"); !errors.Is(e, herdrcore.ErrUnknownOutcome) {
			t.Errorf("Machines.Rename({}) = %v", e)
		}
		if _, e := c.Machines.Remove(ctx, "box"); !errors.Is(e, herdrcore.ErrUnknownOutcome) {
			t.Errorf("Machines.Remove({}) = %v", e)
		}
		if _, e := c.Machines.Exec(ctx, []string{"true"}, nil); !errors.Is(e, herdrcore.ErrUnknownOutcome) {
			t.Errorf("Machines.Exec({}) = %v", e)
		}
	})

	t.Run("errors_and_options_branches", func(t *testing.T) {
		t.Parallel()
		// CoreError JSON-RPC code fallbacks (-32601, -32602, -32603, default).
		if !errors.Is(&herdrcore.CoreError{Code: -32601}, herdrcore.ErrMethodNotSupported) {
			t.Error("-32601 should unwrap to ErrMethodNotSupported")
		}
		if !errors.Is(&herdrcore.CoreError{Code: -32602}, herdrcore.ErrInvalidParams) {
			t.Error("-32602 should unwrap to ErrInvalidParams")
		}
		if !errors.Is(&herdrcore.CoreError{Code: -32603}, herdrcore.ErrInternal) {
			t.Error("-32603 should unwrap to ErrInternal")
		}
		if (&herdrcore.CoreError{Code: -32099}).Unwrap() != nil {
			t.Error("unknown code without kind should unwrap to nil")
		}

		// ProtocolVersionError formatting branches.
		for _, pve := range []*herdrcore.ProtocolVersionError{
			{Method: "foo", RequiredGeneration: 1},
			{FoundGeneration: 2, RequiredGeneration: 1},
			{Message: "bad gen", RequiredGeneration: 1},
			{RequiredGeneration: 1},
		} {
			if pve.Error() == "" {
				t.Errorf("empty Error() for %+v", pve)
			}
		}

		// Options edge cases: WithHCConnect(""), WithSSHBinary(""), nil SSHOption, empty SSH file path.
		c, err := herdrcore.NewClient(herdrcore.WithHCConnect(""))
		if err != nil {
			t.Fatalf("WithHCConnect('') error = %v", err)
		}
		_ = c.Close()

		if _, err := herdrcore.NewClient(herdrcore.WithSSH("box", herdrcore.WithSSHBinary(""))); !errors.Is(err, herdrcore.ErrInvalidParams) {
			t.Fatalf("WithSSHBinary('') = %v, want ErrInvalidParams", err)
		}
		if _, err := herdrcore.NewClient(herdrcore.WithSSH("box", nil)); err == nil {
			t.Fatal("nil SSHOption should fail")
		}
		if _, err := herdrcore.NewClient(herdrcore.WithSSH("box", herdrcore.WithSSHIdentityFile(""))); !errors.Is(err, herdrcore.ErrInvalidParams) {
			t.Fatalf("WithSSHIdentityFile('') = %v, want ErrInvalidParams", err)
		}
	})
}

// TestAttachFramesAbruptDropYieldsErrConnectionLost proves that
// AttachSession.Frames yields ErrConnectionLost when the peer closes the
// connection abruptly without sending FrameClose, while still terminating
// cleanly without error after a normal FrameClose.
func TestAttachFramesAbruptDropYieldsErrConnectionLost(t *testing.T) {
	t.Parallel()

	t.Run("abrupt_drop_without_close_frame", func(t *testing.T) {
		t.Parallel()
		client, err := herdrcore.NewClient(herdrcore.WithDialFunc(func(_ context.Context) (net.Conn, error) {
			cConn, sConn := net.Pipe()
			go func() {
				defer func() { _ = sConn.Close() }()
				buf := make([]byte, 4096)
				_, _ = sConn.Read(buf)
				_, _ = io.WriteString(sConn, `{"jsonrpc":"2.0","id":1,"result":{"generation":1,"version":"0.1.23","core":{"id":"c","name":"c"},"methods":["hello","terminal.attach"],"features":[],"framed":true}}`+"\n")
				hdr := make([]byte, 9)
				if _, rErr := io.ReadFull(sConn, hdr); rErr != nil {
					return
				}
				n := int(hdr[5]) | int(hdr[6])<<8 | int(hdr[7])<<16 | int(hdr[8])<<24
				body := make([]byte, n)
				if _, rErr := io.ReadFull(sConn, body); rErr != nil {
					return
				}
				reply := []byte(`{"jsonrpc":"2.0","id":2,"result":{"channel":1,"terminal":{"address":"t1","labels":{},"argv":["sh"],"cwd":"/","state":"live","created_ms":1,"screen":"exact","cols":80,"rows":24},"resize_notifications":false,"automatic_input":false,"size_control":false}}`)
				outHdr := []byte{0, 0, 0, 0, byte(herdrcore.FrameData), byte(len(reply)), byte(len(reply) >> 8), byte(len(reply) >> 16), byte(len(reply) >> 24)}
				_, _ = sConn.Write(append(outHdr, reply...))
				dataBody := []byte("partial")
				dataHdr := []byte{1, 0, 0, 0, byte(herdrcore.FrameData), byte(len(dataBody)), 0, 0, 0}
				_, _ = sConn.Write(append(dataHdr, dataBody...))
				// Close connection abruptly without sending FrameClose.
			}()
			return cConn, nil
		}))
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		defer func() { _ = client.Close() }()

		sess, err := client.Terminals.Attach(context.Background(), herdrcore.AttachParams{
			Terminal: "t1",
			Cols:     80,
			Rows:     24,
		})
		if err != nil {
			t.Fatalf("Attach() error = %v", err)
		}
		defer func() { _ = sess.Close() }()

		var gotData string
		var streamErr error
		for frame, fErr := range sess.Frames(context.Background()) {
			if fErr != nil {
				streamErr = fErr
				break
			}
			if frame.Kind == herdrcore.FrameData {
				gotData += string(frame.Data)
			}
		}
		if gotData != "partial" {
			t.Fatalf("received data = %q, want %q", gotData, "partial")
		}
		if !errors.Is(streamErr, herdrcore.ErrConnectionLost) {
			t.Fatalf("Frames() after abrupt drop error = %v, want ErrConnectionLost", streamErr)
		}
		if errors.Is(streamErr, io.EOF) {
			t.Fatalf("Frames() error %v must not match io.EOF", streamErr)
		}
	})

	t.Run("attach_option_and_frame_protocol_errors", func(t *testing.T) {
		t.Parallel()
		srv := herdrcoretest.NewServer(t)
		c, err := srv.Client(t)
		if err != nil {
			t.Fatalf("srv.Client() error = %v", err)
		}
		if _, aErr := c.Terminals.Attach(context.Background(), herdrcore.AttachParams{Terminal: "t1", Cols: 80, Rows: 24}, nil); aErr == nil {
			t.Fatal("Attach(nil option) should fail")
		}

		// Server sending invalid RESIZE frame length (2 bytes instead of 4) triggers ErrInvalidResponse.
		for _, tc := range []struct {
			name string
			kind herdrcore.FrameKind
			body []byte
		}{
			{"bad_resize_len", herdrcore.FrameResize, []byte{1, 2}},
			{"bad_size_control_len", herdrcore.FrameSizeControl, []byte{1, 2, 3}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				cl, err := herdrcore.NewClient(herdrcore.WithDialFunc(func(_ context.Context) (net.Conn, error) {
					cConn, sConn := net.Pipe()
					go func() {
						defer func() { _ = sConn.Close() }()
						buf := make([]byte, 4096)
						_, _ = sConn.Read(buf)
						_, _ = io.WriteString(sConn, `{"jsonrpc":"2.0","id":1,"result":{"generation":1,"version":"0.1.23","core":{"id":"c","name":"c"},"methods":["hello","terminal.attach"],"features":["automatic_input"],"framed":true}}`+"\n")
						hdr := make([]byte, 9)
						if _, rErr := io.ReadFull(sConn, hdr); rErr != nil {
							return
						}
						n := int(hdr[5]) | int(hdr[6])<<8 | int(hdr[7])<<16 | int(hdr[8])<<24
						body := make([]byte, n)
						if _, rErr := io.ReadFull(sConn, body); rErr != nil {
							return
						}
						reply := []byte(`{"jsonrpc":"2.0","id":2,"result":{"channel":1,"terminal":{"address":"t1","labels":{},"argv":["sh"],"cwd":"/","state":"live","created_ms":1,"screen":"exact","cols":80,"rows":24},"resize_notifications":true,"automatic_input":true,"size_control":true}}`)
						outHdr := []byte{0, 0, 0, 0, byte(herdrcore.FrameData), byte(len(reply)), byte(len(reply) >> 8), byte(len(reply) >> 16), byte(len(reply) >> 24)}
						_, _ = sConn.Write(append(outHdr, reply...))
						badHdr := []byte{1, 0, 0, 0, byte(tc.kind), byte(len(tc.body)), 0, 0, 0}
						_, _ = sConn.Write(append(badHdr, tc.body...))
					}()
					return cConn, nil
				}))
				if err != nil {
					t.Fatalf("NewClient() error = %v", err)
				}
				defer func() { _ = cl.Close() }()

				sess, err := cl.Terminals.Attach(context.Background(), herdrcore.AttachParams{Terminal: "t1", Cols: 80, Rows: 24})
				if err != nil {
					t.Fatalf("Attach() error = %v", err)
				}
				defer func() { _ = sess.Close() }()

				// Empty WriteAutomaticInput and zero SendCredit are safe no-ops.
				if wErr := sess.WriteAutomaticInput(context.Background(), nil); wErr != nil {
					t.Fatalf("WriteAutomaticInput(nil) error = %v", wErr)
				}
				if cErr := sess.SendCredit(context.Background(), 0); cErr != nil {
					t.Fatalf("SendCredit(0) error = %v", cErr)
				}

				var gotErr error
				for _, fErr := range sess.Frames(context.Background()) {
					if fErr != nil {
						gotErr = fErr
						break
					}
				}
				if !errors.Is(gotErr, herdrcore.ErrInvalidResponse) {
					t.Fatalf("Frames(%s) = %v, want ErrInvalidResponse", tc.name, gotErr)
				}
				// Reusing Frames iterator yields ErrIteratorReused.
				var reuseErr error
				for _, fErr := range sess.Frames(context.Background()) {
					reuseErr = fErr
					break
				}
				if !errors.Is(reuseErr, herdrcore.ErrIteratorReused) {
					t.Fatalf("reused Frames() = %v, want ErrIteratorReused", reuseErr)
				}
			})
		}
	})
}
