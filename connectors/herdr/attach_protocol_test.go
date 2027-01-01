package herdrcore

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

// TestAttachProtocolEdgePaths verifies binary framing, flow control,
// handshake validation, and disconnect behavior for attach sessions.
func TestAttachProtocolEdgePaths(t *testing.T) {
	t.Parallel()

	t.Run("read_bounded_plain_line_fragments_and_defaults", func(t *testing.T) {
		t.Parallel()
		// Small bufio.Reader (16 bytes) forces bufio.ErrBufferFull fragment loop (attach.go:1347-1352).
		longValid := `{"ok":"` + strings.Repeat("x", 40) + `"}` + "\n"
		br := bufio.NewReaderSize(strings.NewReader(longValid), 16)
		got, err := readBoundedPlainLine(br, 128)
		if err != nil || string(got) != strings.TrimSuffix(longValid, "\n") {
			t.Fatalf("readBoundedPlainLine(fragmented) = (%q, %v)", string(got), err)
		}

		// Oversized fragmented line hits ErrMessageTooLarge inside ErrBufferFull loop (attach.go:1348).
		brTooLong := bufio.NewReaderSize(strings.NewReader(strings.Repeat("a", 64)+"\n"), 16)
		if _, lErr := readBoundedPlainLine(brTooLong, 20); !errors.Is(lErr, ErrMessageTooLarge) {
			t.Fatalf("readBoundedPlainLine(fragmented > max) = %v, want ErrMessageTooLarge", lErr)
		}

		// maxBytes <= 0 falls back to DefaultMaxMessageBytes (attach.go:1342).
		brDef := bufio.NewReader(strings.NewReader("{\"a\":1}\n"))
		gotDef, err := readBoundedPlainLine(brDef, 0)
		if err != nil || string(gotDef) != `{"a":1}` {
			t.Fatalf("readBoundedPlainLine(maxBytes=0) = (%q, %v)", string(gotDef), err)
		}
	})

	t.Run("attach_handshake_errors_and_missing_address", func(t *testing.T) {
		t.Parallel()
		// Dial fails after Client.Close -> ErrClosed (attach.go:296).
		var cDialClose *Client
		cDialClose, _ = NewClient(WithDialFunc(func(_ context.Context) (net.Conn, error) {
			_ = cDialClose.Close()
			return nil, ErrCoreNotRunning
		}))
		if _, err := cDialClose.Terminals.Attach(context.Background(), AttachParams{Terminal: "t1", Cols: 80, Rows: 24}); !errors.Is(err, ErrClosed) {
			t.Fatalf("Attach(dial err + close) = %v, want ErrClosed", err)
		}

		// Dial fails after ctx cancels -> context.Canceled (attach.go:299).
		dialCtx, dialCancel := context.WithCancel(context.Background())
		cDialCancel, _ := NewClient(WithDialFunc(func(_ context.Context) (net.Conn, error) {
			dialCancel()
			return nil, ErrCoreNotRunning
		}))
		defer func() { _ = cDialCancel.Close() }()
		if _, err := cDialCancel.Terminals.Attach(dialCtx, AttachParams{Terminal: "t1", Cols: 80, Rows: 24}); !errors.Is(err, context.Canceled) {
			t.Fatalf("Attach(dial err + cancel) = %v, want context.Canceled", err)
		}

		// Dial fails after client timeout expires -> DeadlineExceeded (attach.go:302).
		cDialTO, _ := NewClient(
			WithTimeout(15*time.Millisecond),
			WithDialFunc(func(ctx context.Context) (net.Conn, error) {
				<-ctx.Done()
				return nil, ctx.Err()
			}),
		)
		defer func() { _ = cDialTO.Close() }()
		if _, err := cDialTO.Terminals.Attach(context.Background(), AttachParams{Terminal: "t1", Cols: 80, Rows: 24}); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("Attach(dial timeout) = %v, want DeadlineExceeded", err)
		}

		// Missing terminal.address in attach reply -> ErrInvalidResponse (attach.go:384)
		// and maxMessageBytes > MaxAttachFrameBytes capped (attach.go:374).
		cNoAddr, _ := NewClient(WithDialFunc(func(_ context.Context) (net.Conn, error) {
			cConn, sConn := net.Pipe()
			go func() {
				defer func() { _ = sConn.Close() }()
				br := bufio.NewReader(sConn)
				_, _ = br.ReadBytes('\n')
				_, _ = io.WriteString(sConn, `{"jsonrpc":"2.0","id":1,"result":{"generation":1,"version":"0.1.23","core":{"id":"c","name":"c"},"methods":["hello","terminal.attach"],"features":[],"framed":true}}`+"\n")
				_, _, _, rErr := readBinaryFrame(br, MaxAttachFrameBytes)
				if rErr != nil {
					return
				}
				reply := []byte(`{"jsonrpc":"2.0","id":2,"result":{"channel":1,"terminal":{}}}`)
				_ = writeBinaryFrame(sConn, 0, FrameData, reply)
			}()
			return cConn, nil
		}))
		cNoAddr.cfg.maxMessageBytes = MaxAttachFrameBytes + 1024
		defer func() { _ = cNoAddr.Close() }()
		if _, err := cNoAddr.Terminals.Attach(context.Background(), AttachParams{Terminal: "t1", Cols: 80, Rows: 24}); !errors.Is(err, ErrInvalidResponse) {
			t.Fatalf("Attach(missing terminal.address) = %v, want ErrInvalidResponse", err)
		}

		// Client.Close during hello -> ErrClosed (attach.go:339).
		helloHit := make(chan struct{})
		var cHelloClose *Client
		cHelloClose, _ = NewClient(WithDialFunc(func(_ context.Context) (net.Conn, error) {
			cConn, sConn := net.Pipe()
			go func() {
				defer func() { _ = sConn.Close() }()
				buf := make([]byte, 512)
				_, _ = sConn.Read(buf)
				close(helloHit)
				_, _ = io.Copy(io.Discard, sConn)
			}()
			return cConn, nil
		}))
		go func() {
			<-helloHit
			_ = cHelloClose.Close()
		}()
		if _, err := cHelloClose.Terminals.Attach(context.Background(), AttachParams{Terminal: "t1", Cols: 80, Rows: 24}); !errors.Is(err, ErrClosed) {
			t.Fatalf("Attach(close during hello) = %v, want ErrClosed", err)
		}

		// ctx cancel during hello -> context.Canceled (attach.go:342).
		helloHit2 := make(chan struct{})
		cHelloCancel, _ := NewClient(WithDialFunc(func(_ context.Context) (net.Conn, error) {
			cConn, sConn := net.Pipe()
			go func() {
				defer func() { _ = sConn.Close() }()
				buf := make([]byte, 512)
				_, _ = sConn.Read(buf)
				close(helloHit2)
				_, _ = io.Copy(io.Discard, sConn)
			}()
			return cConn, nil
		}))
		defer func() { _ = cHelloCancel.Close() }()
		hCtx, hCancel := context.WithCancel(context.Background())
		go func() {
			<-helloHit2
			hCancel()
		}()
		if _, err := cHelloCancel.Terminals.Attach(hCtx, AttachParams{Terminal: "t1", Cols: 80, Rows: 24}); !errors.Is(err, context.Canceled) {
			t.Fatalf("Attach(cancel during hello) = %v, want context.Canceled", err)
		}

		// Client.Close during terminal.attach RPC -> ErrClosed (attach.go:391).
		attHit := make(chan struct{})
		var cAttClose *Client
		cAttClose, _ = NewClient(WithDialFunc(func(_ context.Context) (net.Conn, error) {
			cConn, sConn := net.Pipe()
			go func() {
				defer func() { _ = sConn.Close() }()
				br := bufio.NewReader(sConn)
				_, _ = br.ReadBytes('\n')
				_, _ = io.WriteString(sConn, `{"jsonrpc":"2.0","id":1,"result":{"generation":1,"version":"0.1.23","core":{"id":"c","name":"c"},"methods":["hello","terminal.attach"],"features":[],"framed":true}}`+"\n")
				_, _, _, _ = readBinaryFrame(br, MaxAttachFrameBytes)
				close(attHit)
				_, _ = io.Copy(io.Discard, sConn)
			}()
			return cConn, nil
		}))
		go func() {
			<-attHit
			_ = cAttClose.Close()
		}()
		if _, err := cAttClose.Terminals.Attach(context.Background(), AttachParams{Terminal: "t1", Cols: 80, Rows: 24}); !errors.Is(err, ErrClosed) {
			t.Fatalf("Attach(close during attach RPC) = %v, want ErrClosed", err)
		}

		// ctx cancel during terminal.attach RPC -> context.Canceled (attach.go:394).
		attHit2 := make(chan struct{})
		cAttCancel, _ := NewClient(WithDialFunc(func(_ context.Context) (net.Conn, error) {
			cConn, sConn := net.Pipe()
			go func() {
				defer func() { _ = sConn.Close() }()
				br := bufio.NewReader(sConn)
				_, _ = br.ReadBytes('\n')
				_, _ = io.WriteString(sConn, `{"jsonrpc":"2.0","id":1,"result":{"generation":1,"version":"0.1.23","core":{"id":"c","name":"c"},"methods":["hello","terminal.attach"],"features":[],"framed":true}}`+"\n")
				_, _, _, _ = readBinaryFrame(br, MaxAttachFrameBytes)
				close(attHit2)
				_, _ = io.Copy(io.Discard, sConn)
			}()
			return cConn, nil
		}))
		defer func() { _ = cAttCancel.Close() }()
		aCtx, aCancel := context.WithCancel(context.Background())
		go func() {
			<-attHit2
			aCancel()
		}()
		if _, err := cAttCancel.Terminals.Attach(aCtx, AttachParams{Terminal: "t1", Cols: 80, Rows: 24}); !errors.Is(err, context.Canceled) {
			t.Fatalf("Attach(cancel during attach RPC) = %v, want context.Canceled", err)
		}
	})

	t.Run("attach_session_methods_and_dial_raw_edges", func(t *testing.T) {
		t.Parallel()
		// Read returns io.EOF when recvCh is closed with nil termErr (attach.go:591).
		closedRecv := make(chan AttachFrame)
		close(closedRecv)
		sEOF := &AttachSession{recvCh: closedRecv}
		if n, err := sEOF.Read(make([]byte, 8)); n != 0 || !errors.Is(err, io.EOF) {
			t.Fatalf("Read(closed recvCh) = (%d, %v), want (0, io.EOF)", n, err)
		}
		// Frames returns cleanly without error on normal io.EOF (attach.go:655).
		for _, fErr := range sEOF.Frames(context.Background()) {
			t.Fatalf("Frames(clean EOF) yielded unexpected %v", fErr)
		}
		// Frames stops early when consumer breaks (!yield, attach.go:661).
		twoCh := make(chan AttachFrame, 2)
		twoCh <- AttachFrame{Kind: FrameData, Data: []byte("a")}
		twoCh <- AttachFrame{Kind: FrameData, Data: []byte("b")}
		close(twoCh)
		sBreak := &AttachSession{recvCh: twoCh, closing: make(chan struct{}), done: make(chan struct{})}
		count := 0
		for _, fErr := range sBreak.Frames(context.Background()) {
			if fErr != nil {
				t.Fatalf("Frames(early break) err = %v", fErr)
			}
			count++
			break
		}
		if count != 1 {
			t.Fatalf("Frames(early break) count = %d, want 1", count)
		}

		// WriteAutomaticInput on observe-only session -> ErrInvalidParams (attach.go:708)
		// and with canceled ctx -> context.Canceled (attach.go:719).
		sObs := &AttachSession{automaticInput: true, observe: true}
		if err := sObs.WriteAutomaticInput(context.Background(), []byte("x")); !errors.Is(err, ErrInvalidParams) {
			t.Fatalf("WriteAutomaticInput(observe) = %v, want ErrInvalidParams", err)
		}
		canceled, cancel := context.WithCancel(context.Background())
		cancel()
		sAuto := &AttachSession{automaticInput: true, cfg: attachConfig{maxFrameBytes: 64}}
		if err := sAuto.WriteAutomaticInput(canceled, []byte("x")); !errors.Is(err, context.Canceled) {
			t.Fatalf("WriteAutomaticInput(canceled) = %v, want context.Canceled", err)
		}

		// accountCredit returns early when closing is closed (attach.go:902).
		closedClosing := make(chan struct{})
		close(closedClosing)
		sClosing := &AttachSession{
			cfg:     attachConfig{autoCredit: true, maxFrameBytes: 64},
			closing: closedClosing,
			done:    make(chan struct{}),
		}
		sClosing.accountCredit(10)

		// sendFrame payload > maxFrameBytes (attach.go:935) and canceled ctx (attach.go:941).
		if err := sClosing.sendFrame(context.Background(), FrameFocus, make([]byte, 128)); !errors.Is(err, ErrMessageTooLarge) {
			t.Fatalf("sendFrame(>max) = %v, want ErrMessageTooLarge", err)
		}
		sOpen := &AttachSession{
			cfg:       attachConfig{maxFrameBytes: 64},
			writeCh:   make(chan attachWriteReq),
			closing:   make(chan struct{}),
			done:      make(chan struct{}),
			writeDone: make(chan struct{}),
		}
		if err := sOpen.sendFrame(canceled, FrameFocus, []byte{1}); !errors.Is(err, context.Canceled) {
			t.Fatalf("sendFrame(canceled) = %v, want context.Canceled", err)
		}

		// callFramedRPCValidated marshal error (attach.go:1409).
		c, _ := NewClient()
		defer func() { _ = c.Close() }()
		if _, err := callFramedRPCValidated[json.RawMessage](io.Discard, bufio.NewReader(strings.NewReader("")), 64, 1, "m", make(chan int), c, nil); err == nil {
			t.Fatal("callFramedRPCValidated(chan) should fail")
		}

		// dialRawStream canceled ctx (attach.go:1487), modeUnixSocket invalid session (attach.go:1501-1505),
		// and modeHCConnect with non-default session (attach.go:1510-1520).
		if _, err := c.dialRawStream(canceled); !errors.Is(err, context.Canceled) {
			t.Fatalf("dialRawStream(canceled) = %v, want context.Canceled", err)
		}
		cUnixBad, _ := NewClient()
		defer func() { _ = cUnixBad.Close() }()
		cUnixBad.cfg.socketPath = ""
		cUnixBad.cfg.session = "../bad"
		if _, err := cUnixBad.dialRawStream(context.Background()); !errors.Is(err, ErrInvalidParams) {
			t.Fatalf("dialRawStream(bad session) = %v, want ErrInvalidParams", err)
		}
		if runtime.GOOS != "windows" {
			exe, err := os.Executable()
			if err != nil {
				t.Fatalf("os.Executable: %v", err)
			}
			cHCRaw, _ := NewClient(WithHCConnect(exe), WithSession("custom"), WithAutoStart(true))
			defer func() { _ = cHCRaw.Close() }()
			raw, err := cHCRaw.dialRawStream(context.Background())
			if err != nil {
				t.Fatalf("dialRawStream(modeHCConnect) error = %v", err)
			}
			_ = raw.Close()
		}
	})
}
