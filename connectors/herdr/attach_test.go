package herdrcore_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	herdrcore "github.com/promovaweb/go-sdk/connectors/herdr"
)

// attachTestWireFrame represents one raw binary frame read or written by the
// fake attach server.
type attachTestWireFrame struct {
	// Channel is the binary frame channel ID.
	Channel uint32
	// Kind is the binary frame kind.
	Kind herdrcore.FrameKind
	// Payload holds the raw frame payload bytes.
	Payload []byte
}

// attachTestWriteFrame writes [channel u32 LE][kind u8][len u32 LE][payload].
func attachTestWriteFrame(w io.Writer, channel uint32, kind herdrcore.FrameKind, payload []byte) error {
	var hdr [9]byte
	binary.LittleEndian.PutUint32(hdr[0:4], channel)
	hdr[4] = byte(kind)
	binary.LittleEndian.PutUint32(hdr[5:9], uint32(len(payload)))
	if _, err := w.Write(hdr[:]); err != nil {
		return err
	}
	if len(payload) > 0 {
		if _, err := w.Write(payload); err != nil {
			return err
		}
	}
	return nil
}

// attachTestReadFrame reads one raw binary frame from r.
func attachTestReadFrame(r io.Reader) (attachTestWireFrame, error) {
	var hdr [9]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return attachTestWireFrame{}, err
	}
	ch := binary.LittleEndian.Uint32(hdr[0:4])
	kind := herdrcore.FrameKind(hdr[4])
	n := binary.LittleEndian.Uint32(hdr[5:9])
	var payload []byte
	if n > 0 {
		payload = make([]byte, n)
		if _, err := io.ReadFull(r, payload); err != nil {
			return attachTestWireFrame{}, err
		}
	}
	return attachTestWireFrame{Channel: ch, Kind: kind, Payload: payload}, nil
}

// attachTestHandshake handles plain `hello` (framed: true) and framed
// `terminal.attach` on channel 0, returning the buffered reader.
func attachTestHandshake(conn net.Conn, helloFeatures []string, attachResp map[string]any) (*bufio.Reader, error) {
	br := bufio.NewReader(conn)
	line, err := br.ReadBytes('\n')
	if err != nil {
		return nil, err
	}
	var helloReq struct {
		ID     json.RawMessage `json:"id"`
		Method string          `json:"method"`
		Params struct {
			Framed bool `json:"framed"`
		} `json:"params"`
	}
	if uErr := json.Unmarshal(line, &helloReq); uErr != nil {
		return nil, uErr
	}
	if helloReq.Method != "hello" || !helloReq.Params.Framed {
		return nil, errors.New("expected framed hello")
	}
	resp, _ := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      helloReq.ID,
		"result": herdrcore.HelloResult{
			Generation: herdrcore.ProtocolGeneration,
			Version:    "0.1.23-test",
			Core:       herdrcore.CoreInfo{ID: "att-core", Name: "att"},
			Framed:     true,
			Methods:    []string{"hello", "server.status", "terminal.attach"},
			Features:   helloFeatures,
		},
	})
	resp = append(resp, '\n')
	if _, wErr := conn.Write(resp); wErr != nil {
		return nil, wErr
	}

	// Read framed terminal.attach RPC on channel 0.
	frame, err := attachTestReadFrame(br)
	if err != nil {
		return nil, err
	}
	if frame.Channel != 0 || frame.Kind != herdrcore.FrameData {
		return nil, errors.New("expected channel 0 DATA for terminal.attach")
	}
	var rpcReq struct {
		ID     json.RawMessage `json:"id"`
		Method string          `json:"method"`
		Params map[string]any  `json:"params"`
	}
	if uErr := json.Unmarshal(frame.Payload, &rpcReq); uErr != nil {
		return nil, uErr
	}
	if rpcReq.Method != "terminal.attach" {
		return nil, errors.New("expected terminal.attach")
	}
	rpcResp, _ := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      rpcReq.ID,
		"result":  attachResp,
	})
	if wErr := attachTestWriteFrame(conn, 0, herdrcore.FrameData, rpcResp); wErr != nil {
		return nil, wErr
	}
	return br, nil
}

// attachTestSampleTerminal builds a minimal live Terminal fixture for attach tests.
func attachTestSampleTerminal() herdrcore.Terminal {
	return herdrcore.Terminal{
		Address:   "t7",
		Labels:    map[string]string{},
		Argv:      []string{"sh"},
		Cwd:       "/work",
		State:     herdrcore.TerminalStateLive,
		CreatedMS: 1000,
		Screen:    herdrcore.ScreenExact,
		Cols:      80,
		Rows:      24,
	}
}

// TestAttachFramedIOControlAndDetach verifies the exact wire format for DATA,
// AUTOMATIC_INPUT, RESIZE, FOCUS, FACTS, CREDIT, SIZE_CONTROL, and clean
// Detach without terminating the terminal.
func TestAttachFramedIOControlAndDetach(t *testing.T) {
	t.Parallel()

	var mu sync.Mutex
	var received []attachTestWireFrame
	detachedCh := make(chan struct{})

	client := newEventsTestClient(t, func(conn net.Conn, _ int) {
		br, err := attachTestHandshake(conn,
			[]string{"automatic_input", "size_control"},
			map[string]any{
				"channel":              7,
				"terminal":             attachTestSampleTerminal(),
				"resize_notifications": false,
				"automatic_input":      true,
				"size_control":         true,
			},
		)
		if err != nil {
			return
		}

		// Send ordered SIZE_CONTROL (cols=100, rows=30, leads=true) then DATA paint.
		var scPayload [5]byte
		binary.LittleEndian.PutUint16(scPayload[0:2], 100)
		binary.LittleEndian.PutUint16(scPayload[2:4], 30)
		scPayload[4] = 1
		_ = attachTestWriteFrame(conn, 7, herdrcore.FrameSizeControl, scPayload[:])
		_ = attachTestWriteFrame(conn, 7, herdrcore.FrameData, []byte("hello world"))

		// Read client control and input frames until client sends CLOSE (detach).
		for {
			f, err := attachTestReadFrame(br)
			if err != nil {
				return
			}
			mu.Lock()
			received = append(received, f)
			mu.Unlock()
			if f.Kind == herdrcore.FrameClose {
				// Reply with empty CLOSE to confirm clean detach.
				_ = attachTestWriteFrame(conn, 7, herdrcore.FrameClose, nil)
				close(detachedCh)
				return
			}
		}
	})

	sizeControl := true
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	sess, err := client.Terminals.Attach(ctx, herdrcore.AttachParams{
		Terminal:    "t7",
		Cols:        80,
		Rows:        24,
		SizeControl: &sizeControl,
	}, herdrcore.WithAttachCreditThreshold(5))
	if err != nil {
		t.Fatalf("Attach() error = %v", err)
	}

	if sess.Channel() != 7 || !sess.AutomaticInput() || !sess.SizeControl() {
		t.Fatalf("AttachSession capabilities = ch:%d auto:%v sc:%v", sess.Channel(), sess.AutomaticInput(), sess.SizeControl())
	}

	// Read ordered SIZE_CONTROL then DATA.
	f1, err := sess.ReadFrame(ctx)
	if err != nil {
		t.Fatalf("ReadFrame(1) error = %v", err)
	}
	if f1.Kind != herdrcore.FrameSizeControl || f1.Cols != 100 || f1.Rows != 30 || !f1.Leads {
		t.Fatalf("frame 1 = %+v, want SIZE_CONTROL 100x30 leads=true", f1)
	}

	f2, err := sess.ReadFrame(ctx)
	if err != nil {
		t.Fatalf("ReadFrame(2) error = %v", err)
	}
	if f2.Kind != herdrcore.FrameData || string(f2.Data) != "hello world" {
		t.Fatalf("frame 2 = %+v, want DATA 'hello world'", f2)
	}

	// Send input, automatic input, resize, focus, and display facts.
	if n, err := sess.Write([]byte("ls\n")); err != nil || n != 3 {
		t.Fatalf("Write() = (%d, %v), want (3, nil)", n, err)
	}
	if err := sess.WriteAutomaticInput(ctx, []byte("\x1b[?2048;1$y")); err != nil {
		t.Fatalf("WriteAutomaticInput() error = %v", err)
	}
	if err := sess.Resize(ctx, 120, 40); err != nil {
		t.Fatalf("Resize() error = %v", err)
	}
	if err := sess.Focus(ctx, true); err != nil {
		t.Fatalf("Focus() error = %v", err)
	}
	fg := "#ffffff"
	if err := sess.SendFacts(ctx, herdrcore.AttachDisplayFacts{
		FG:   &fg,
		Size: &herdrcore.InitialSize{Cols: 120, Rows: 40},
	}); err != nil {
		t.Fatalf("SendFacts() error = %v", err)
	}

	// Detach cleanly without killing the terminal.
	if err := sess.Detach(ctx); err != nil {
		t.Fatalf("Detach() error = %v", err)
	}
	<-detachedCh

	mu.Lock()
	defer mu.Unlock()
	var sawCredit, sawData, sawAuto, sawResize, sawFocus, sawFacts, sawClose bool
	for _, f := range received {
		if f.Channel != 7 {
			t.Fatalf("unexpected channel %d, want 7", f.Channel)
		}
		switch f.Kind {
		case herdrcore.FrameCredit:
			if len(f.Payload) == 4 && binary.LittleEndian.Uint32(f.Payload) == 11 {
				sawCredit = true
			}
		case herdrcore.FrameData:
			if string(f.Payload) == "ls\n" {
				sawData = true
			}
		case herdrcore.FrameAutomaticInput:
			if string(f.Payload) == "\x1b[?2048;1$y" {
				sawAuto = true
			}
		case herdrcore.FrameResize:
			if len(f.Payload) == 4 && binary.LittleEndian.Uint16(f.Payload[0:2]) == 120 && binary.LittleEndian.Uint16(f.Payload[2:4]) == 40 {
				sawResize = true
			}
		case herdrcore.FrameFocus:
			if len(f.Payload) == 1 && f.Payload[0] == 1 {
				sawFocus = true
			}
		case herdrcore.FrameFacts:
			if bytes.Contains(f.Payload, []byte(`"#ffffff"`)) {
				sawFacts = true
			}
		case herdrcore.FrameClose:
			if len(f.Payload) == 0 {
				sawClose = true
			}
		}
	}
	if !sawCredit || !sawData || !sawAuto || !sawResize || !sawFocus || !sawFacts || !sawClose {
		t.Fatalf("missing expected frames: credit=%v data=%v auto=%v resize=%v focus=%v facts=%v close=%v",
			sawCredit, sawData, sawAuto, sawResize, sawFocus, sawFacts, sawClose)
	}
}

// TestAttachProcessExitAndCloseReason verifies that when the terminal process
// ends, Read returns io.EOF and CloseReason exposes reason and exit code.
func TestAttachProcessExitAndCloseReason(t *testing.T) {
	t.Parallel()

	client := newEventsTestClient(t, func(conn net.Conn, _ int) {
		if _, err := attachTestHandshake(conn, nil, map[string]any{
			"channel":              3,
			"terminal":             attachTestSampleTerminal(),
			"resize_notifications": false,
			"automatic_input":      false,
		}); err != nil {
			return
		}
		_ = attachTestWriteFrame(conn, 3, herdrcore.FrameData, []byte("done\n"))
		_ = attachTestWriteFrame(conn, 3, herdrcore.FrameClose, []byte(`{"reason":"exited","exit_code":0,"signal":null}`))
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	sess, err := client.Terminals.Attach(ctx, herdrcore.AttachParams{
		Terminal: "t7",
		Cols:     80,
		Rows:     24,
	})
	if err != nil {
		t.Fatalf("Attach() error = %v", err)
	}
	defer func() { _ = sess.Close() }()

	out, err := io.ReadAll(sess)
	if err != nil {
		t.Fatalf("io.ReadAll(sess) error = %v", err)
	}
	if string(out) != "done\n" {
		t.Fatalf("output = %q, want %q", string(out), "done\n")
	}

	<-sess.Done()
	reason, ok := sess.CloseReason()
	if !ok {
		t.Fatalf("CloseReason() ok = false, want true")
	}
	if reason.Reason != herdrcore.ReasonExited || reason.ExitCode == nil || *reason.ExitCode != 0 {
		t.Fatalf("CloseReason() = %+v, want exited with exit_code 0", reason)
	}
}

// TestAttachFrameLimitAndDrop verifies that frames exceeding
// WithAttachMaxFrameBytes fail with ErrMessageTooLarge and mid-stream drops
// return ErrConnectionLost.
func TestAttachFrameLimitAndDrop(t *testing.T) {
	t.Parallel()

	t.Run("oversized_frame_rejected", func(t *testing.T) {
		t.Parallel()
		client := newEventsTestClient(t, func(conn net.Conn, _ int) {
			if _, err := attachTestHandshake(conn, nil, map[string]any{
				"channel":              2,
				"terminal":             attachTestSampleTerminal(),
				"resize_notifications": false,
				"automatic_input":      false,
			}); err != nil {
				return
			}
			// Advertise a 1024-byte payload when client limit is 64 bytes.
			var hdr [9]byte
			binary.LittleEndian.PutUint32(hdr[0:4], 2)
			hdr[4] = byte(herdrcore.FrameData)
			binary.LittleEndian.PutUint32(hdr[5:9], 1024)
			_, _ = conn.Write(hdr[:])
		})

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		sess, err := client.Terminals.Attach(ctx, herdrcore.AttachParams{
			Terminal: "t7",
			Cols:     80,
			Rows:     24,
		}, herdrcore.WithAttachMaxFrameBytes(64))
		if err != nil {
			t.Fatalf("Attach() error = %v", err)
		}
		defer func() { _ = sess.Close() }()

		buf := make([]byte, 32)
		_, err = sess.Read(buf)
		if !errors.Is(err, herdrcore.ErrMessageTooLarge) {
			t.Fatalf("Read() error = %v, want ErrMessageTooLarge", err)
		}
	})

	t.Run("mid_stream_drop_returns_connection_lost", func(t *testing.T) {
		t.Parallel()
		client := newEventsTestClient(t, func(conn net.Conn, _ int) {
			if _, err := attachTestHandshake(conn, nil, map[string]any{
				"channel":              2,
				"terminal":             attachTestSampleTerminal(),
				"resize_notifications": false,
				"automatic_input":      false,
			}); err != nil {
				return
			}
			// Drop connection without sending CLOSE.
		})

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		sess, err := client.Terminals.Attach(ctx, herdrcore.AttachParams{
			Terminal: "t7",
			Cols:     80,
			Rows:     24,
		})
		if err != nil {
			t.Fatalf("Attach() error = %v", err)
		}
		defer func() { _ = sess.Close() }()

		buf := make([]byte, 32)
		_, err = sess.Read(buf)
		if !errors.Is(err, herdrcore.ErrConnectionLost) {
			t.Fatalf("Read() after drop error = %v, want ErrConnectionLost", err)
		}
	})
}

// TestAttachObserveAndAutomaticInputFallback verifies that observe-only
// sessions reject Write/Resize, and WriteAutomaticInput falls back to DATA
// (kind 0) when automatic_input was not negotiated.
func TestAttachObserveAndAutomaticInputFallback(t *testing.T) {
	t.Parallel()

	t.Run("observe_rejects_mutations", func(t *testing.T) {
		t.Parallel()
		client := newEventsTestClient(t, func(conn net.Conn, _ int) {
			br, err := attachTestHandshake(conn, nil, map[string]any{
				"channel":              4,
				"terminal":             attachTestSampleTerminal(),
				"resize_notifications": true,
				"automatic_input":      false,
			})
			if err != nil {
				return
			}
			for {
				f, err := attachTestReadFrame(br)
				if err != nil {
					return
				}
				if f.Kind == herdrcore.FrameClose {
					_ = attachTestWriteFrame(conn, 4, herdrcore.FrameClose, nil)
					return
				}
			}
		})

		obs := true
		ctx := context.Background()
		sess, err := client.Terminals.Attach(ctx, herdrcore.AttachParams{
			Terminal: "t7",
			Cols:     80,
			Rows:     24,
			Observe:  &obs,
		})
		if err != nil {
			t.Fatalf("Attach(observe) error = %v", err)
		}
		defer func() { _ = sess.Close() }()

		if _, err := sess.Write([]byte("x")); !errors.Is(err, herdrcore.ErrInvalidParams) {
			t.Fatalf("observe Write() error = %v, want ErrInvalidParams", err)
		}
		if err := sess.Resize(ctx, 100, 30); !errors.Is(err, herdrcore.ErrInvalidParams) {
			t.Fatalf("observe Resize() error = %v, want ErrInvalidParams", err)
		}
	})

	t.Run("automatic_input_falls_back_to_data", func(t *testing.T) {
		t.Parallel()
		gotKind := make(chan herdrcore.FrameKind, 1)
		client := newEventsTestClient(t, func(conn net.Conn, _ int) {
			br, err := attachTestHandshake(conn, nil, map[string]any{
				"channel":              5,
				"terminal":             attachTestSampleTerminal(),
				"resize_notifications": false,
				"automatic_input":      false,
			})
			if err != nil {
				return
			}
			for {
				f, err := attachTestReadFrame(br)
				if err != nil {
					return
				}
				if f.Kind == herdrcore.FrameClose {
					_ = attachTestWriteFrame(conn, 5, herdrcore.FrameClose, nil)
					return
				}
				select {
				case gotKind <- f.Kind:
				default:
				}
			}
		})

		ctx := context.Background()
		sess, err := client.Terminals.Attach(ctx, herdrcore.AttachParams{
			Terminal: "t7",
			Cols:     80,
			Rows:     24,
		})
		if err != nil {
			t.Fatalf("Attach() error = %v", err)
		}
		defer func() { _ = sess.Close() }()

		if sess.AutomaticInput() {
			t.Fatalf("AutomaticInput() = true, want false")
		}
		if err := sess.WriteAutomaticInput(ctx, []byte("reply")); err != nil {
			t.Fatalf("WriteAutomaticInput() error = %v", err)
		}
		if k := <-gotKind; k != herdrcore.FrameData {
			t.Fatalf("wire frame kind = %d, want FrameData (0)", k)
		}
	})
}

// TestAttachDoesNotBlockOrdinaryRPCAndNeverLogsContent verifies that an active
// attach stream never blocks ordinary RPC calls on the same Client, and that
// terminal input/output never leaks into logs or error strings.
func TestAttachDoesNotBlockOrdinaryRPCAndNeverLogsContent(t *testing.T) {
	t.Parallel()

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	client := newEventsTestClient(t, func(conn net.Conn, _ int) {
		br := bufio.NewReader(conn)
		line, err := br.ReadBytes('\n')
		if err != nil {
			return
		}
		var helloReq struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
			Params struct {
				Framed bool `json:"framed"`
			} `json:"params"`
		}
		if err := json.Unmarshal(line, &helloReq); err != nil {
			return
		}
		if helloReq.Params.Framed {
			resp, _ := json.Marshal(map[string]any{
				"jsonrpc": "2.0",
				"id":      helloReq.ID,
				"result": herdrcore.HelloResult{
					Generation: herdrcore.ProtocolGeneration,
					Version:    "0.1.23-test",
					Core:       herdrcore.CoreInfo{ID: "c", Name: "c"},
					Framed:     true,
					Methods:    []string{"hello", "server.status", "terminal.attach"},
					Features:   []string{},
				},
			})
			_, _ = conn.Write(append(resp, '\n'))
			f, err := attachTestReadFrame(br)
			if err != nil {
				return
			}
			var rpcReq struct {
				ID json.RawMessage `json:"id"`
			}
			_ = json.Unmarshal(f.Payload, &rpcReq)
			rpcResp, _ := json.Marshal(map[string]any{
				"jsonrpc": "2.0",
				"id":      rpcReq.ID,
				"result": map[string]any{
					"channel":              9,
					"terminal":             attachTestSampleTerminal(),
					"resize_notifications": false,
					"automatic_input":      false,
				},
			})
			_ = attachTestWriteFrame(conn, 0, herdrcore.FrameData, rpcResp)
			_ = attachTestWriteFrame(conn, 9, herdrcore.FrameData, []byte("SECRET_SCREEN_OUTPUT"))
			for {
				cf, err := attachTestReadFrame(br)
				if err != nil {
					return
				}
				if cf.Kind == herdrcore.FrameClose {
					_ = attachTestWriteFrame(conn, 9, herdrcore.FrameClose, nil)
					return
				}
			}
		}

		// Plain connection for ordinary RPCs.
		resp, _ := json.Marshal(map[string]any{
			"jsonrpc": "2.0",
			"id":      helloReq.ID,
			"result": herdrcore.HelloResult{
				Generation: herdrcore.ProtocolGeneration,
				Version:    "0.1.23-test",
				Core:       herdrcore.CoreInfo{ID: "c", Name: "c"},
				Methods:    []string{"hello", "server.status"},
				Features:   []string{},
			},
		})
		_, _ = conn.Write(append(resp, '\n'))
		for {
			l, err := br.ReadBytes('\n')
			if err != nil {
				return
			}
			var req struct {
				ID json.RawMessage `json:"id"`
			}
			_ = json.Unmarshal(l, &req)
			stResp, _ := json.Marshal(map[string]any{
				"jsonrpc": "2.0",
				"id":      req.ID,
				"result": herdrcore.ServerStatus{
					Core:     herdrcore.CoreInfo{ID: "c", Name: "c"},
					Version:  "0.1.23-test",
					PID:      77,
					UptimeMS: 500,
					Holders:  []herdrcore.HolderInfo{},
				},
			})
			_, _ = conn.Write(append(stResp, '\n'))
		}
	}, herdrcore.WithLogger(logger))

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	sess, err := client.Terminals.Attach(ctx, herdrcore.AttachParams{
		Terminal: "t7",
		Cols:     80,
		Rows:     24,
	})
	if err != nil {
		t.Fatalf("Attach() error = %v", err)
	}
	defer func() { _ = sess.Close() }()

	if _, wErr := sess.Write([]byte("SUPER_SECRET_INPUT_TOKEN")); wErr != nil {
		t.Fatalf("Write() error = %v", wErr)
	}

	// Ordinary RPC must succeed concurrently while attach is live.
	st, err := client.Server.Status(ctx)
	if err != nil {
		t.Fatalf("Server.Status() while attached error = %v", err)
	}
	if st.PID != 77 {
		t.Fatalf("Server.Status().PID = %d, want 77", st.PID)
	}

	if err := sess.Detach(ctx); err != nil {
		t.Fatalf("Detach() error = %v", err)
	}

	logs := logBuf.String()
	if strings.Contains(logs, "SUPER_SECRET_INPUT_TOKEN") || strings.Contains(logs, "SECRET_SCREEN_OUTPUT") {
		t.Fatalf("attach content leaked into logs: %s", logs)
	}
}

// TestAttachFramesIteratorManualCreditAndOptions verifies Frames(ctx),
// iterator reuse protection, RESIZE frames from the core, manual SendCredit,
// WithAttachAutoCredit(false), WithAttachFrameBuffer, Terminal(),
// ResizeNotifications(), and invalid option/parameter validation.
func TestAttachFramesIteratorManualCreditAndOptions(t *testing.T) {
	t.Parallel()

	gotCredit := make(chan uint32, 1)
	creditAcked := make(chan struct{})
	client := newEventsTestClient(t, func(conn net.Conn, _ int) {
		br, err := attachTestHandshake(conn, []string{"resize_notifications"}, map[string]any{
			"channel":              11,
			"terminal":             attachTestSampleTerminal(),
			"resize_notifications": true,
			"automatic_input":      false,
		})
		if err != nil {
			return
		}
		var rPayload [4]byte
		binary.LittleEndian.PutUint16(rPayload[0:2], 90)
		binary.LittleEndian.PutUint16(rPayload[2:4], 25)
		_ = attachTestWriteFrame(conn, 11, herdrcore.FrameResize, rPayload[:])
		_ = attachTestWriteFrame(conn, 11, herdrcore.FrameData, []byte("abcde"))

		for {
			f, rErr := attachTestReadFrame(br)
			if rErr != nil {
				return
			}
			if f.Kind == herdrcore.FrameCredit && len(f.Payload) == 4 {
				select {
				case gotCredit <- binary.LittleEndian.Uint32(f.Payload):
				default:
				}
				<-creditAcked
				_ = attachTestWriteFrame(conn, 11, herdrcore.FrameClose, []byte(`{"reason":"exited","exit_code":0}`))
				return
			}
			if f.Kind == herdrcore.FrameClose {
				return
			}
		}
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Invalid attach params/options are rejected before dialing.
	if _, err := client.Terminals.Attach(ctx, herdrcore.AttachParams{Terminal: "", Cols: 80, Rows: 24}); !errors.Is(err, herdrcore.ErrInvalidParams) {
		t.Fatalf("Attach(empty terminal) error = %v, want ErrInvalidParams", err)
	}
	if _, err := client.Terminals.Attach(ctx, herdrcore.AttachParams{Terminal: "t7", Cols: 0, Rows: 24}); !errors.Is(err, herdrcore.ErrInvalidParams) {
		t.Fatalf("Attach(cols=0) error = %v, want ErrInvalidParams", err)
	}
	if _, err := client.Terminals.Attach(ctx, herdrcore.AttachParams{Terminal: "t7", Cols: 80, Rows: 24}, herdrcore.WithAttachFrameBuffer(0)); !errors.Is(err, herdrcore.ErrInvalidParams) {
		t.Fatalf("Attach(buffer=0) error = %v, want ErrInvalidParams", err)
	}

	rn := true
	sess, err := client.Terminals.Attach(ctx, herdrcore.AttachParams{
		Terminal:            "t7",
		Cols:                80,
		Rows:                24,
		ResizeNotifications: &rn,
	},
		herdrcore.WithAttachFrameBuffer(16),
		herdrcore.WithAttachAutoCredit(false),
	)
	if err != nil {
		t.Fatalf("Attach() error = %v", err)
	}
	defer func() { _ = sess.Close() }()

	if sess.Terminal().Address != "t7" || !sess.ResizeNotifications() {
		t.Fatalf("Terminal=%q ResizeNotifications=%v", sess.Terminal().Address, sess.ResizeNotifications())
	}

	frames := sess.Frames(ctx)
	var kinds []herdrcore.FrameKind
	for f, fErr := range frames {
		if fErr != nil {
			t.Fatalf("Frames() error = %v", fErr)
		}
		kinds = append(kinds, f.Kind)
		if f.Kind == herdrcore.FrameData {
			if cErr := sess.SendCredit(ctx, uint32(len(f.Data))); cErr != nil {
				t.Fatalf("SendCredit() error = %v", cErr)
			}
			close(creditAcked)
		}
	}
	if len(kinds) != 3 || kinds[0] != herdrcore.FrameResize || kinds[1] != herdrcore.FrameData || kinds[2] != herdrcore.FrameClose {
		t.Fatalf("frame kinds = %v, want [RESIZE DATA CLOSE]", kinds)
	}

	// Second range over Frames iterator yields ErrIteratorReused.
	var reuseErr error
	for _, fErr := range frames {
		reuseErr = fErr
		break
	}
	if !errors.Is(reuseErr, herdrcore.ErrIteratorReused) {
		t.Fatalf("reused Frames() error = %v, want ErrIteratorReused", reuseErr)
	}

	select {
	case n := <-gotCredit:
		if n != 5 {
			t.Fatalf("manual credit = %d, want 5", n)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("server did not receive manual CREDIT frame")
	}
}

// TestHelperAttachProcess acts as a fake `hc connect` child process speaking
// plain hello followed by binary framed terminal.attach over stdin/stdout when
// GO_WANT_HERDR_ATTACH_HELPER=1.
func TestHelperAttachProcess(t *testing.T) {
	if os.Getenv("GO_WANT_HERDR_ATTACH_HELPER") != "1" {
		return
	}
	br := bufio.NewReader(os.Stdin)
	line, err := br.ReadBytes('\n')
	if err != nil {
		os.Exit(1)
	}
	var helloReq struct {
		ID json.RawMessage `json:"id"`
	}
	_ = json.Unmarshal(line, &helloReq)
	resp, _ := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      helloReq.ID,
		"result": herdrcore.HelloResult{
			Generation: herdrcore.ProtocolGeneration,
			Version:    "0.1.23-subproc",
			Core:       herdrcore.CoreInfo{ID: "att-sub", Name: "att-sub"},
			Framed:     true,
			Methods:    []string{"hello", "terminal.attach"},
			Features:   []string{},
		},
	})
	_, _ = os.Stdout.Write(append(resp, '\n'))

	frame, err := attachTestReadFrame(br)
	if err != nil {
		os.Exit(1)
	}
	var rpcReq struct {
		ID json.RawMessage `json:"id"`
	}
	_ = json.Unmarshal(frame.Payload, &rpcReq)
	rpcResp, _ := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      rpcReq.ID,
		"result": map[string]any{
			"channel":              1,
			"terminal":             attachTestSampleTerminal(),
			"resize_notifications": false,
			"automatic_input":      false,
		},
	})
	_ = attachTestWriteFrame(os.Stdout, 0, herdrcore.FrameData, rpcResp)
	_ = attachTestWriteFrame(os.Stdout, 1, herdrcore.FrameData, []byte("from-subproc"))
	_ = attachTestWriteFrame(os.Stdout, 1, herdrcore.FrameClose, []byte(`{"reason":"exited","exit_code":0}`))
	os.Exit(0)
}

// TestAttachUnixSocketAndSubprocess verifies terminal.attach over a temporary
// Unix domain socket (plus missing-socket error) and over a fake subprocess
// stdin/stdout stream.
func TestAttachUnixSocketAndSubprocess(t *testing.T) {
	t.Run("subprocess_stream", func(t *testing.T) {
		t.Parallel()
		exe, err := os.Executable()
		if err != nil {
			t.Fatalf("os.Executable() error = %v", err)
		}
		client, err := herdrcore.NewClient(
			herdrcore.WithCommand(exe, "-test.run=^TestHelperAttachProcess$"),
			herdrcore.WithEnv([]string{"GO_WANT_HERDR_ATTACH_HELPER=1"}),
		)
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		defer func() { _ = client.Close() }()

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		sess, err := client.Terminals.Attach(ctx, herdrcore.AttachParams{
			Terminal: "t7",
			Cols:     80,
			Rows:     24,
		})
		if err != nil {
			t.Fatalf("Attach(subprocess) error = %v", err)
		}
		defer func() { _ = sess.Close() }()

		out, err := io.ReadAll(sess)
		if err != nil {
			t.Fatalf("io.ReadAll() error = %v", err)
		}
		if string(out) != "from-subproc" {
			t.Fatalf("output = %q, want %q", string(out), "from-subproc")
		}
	})

	t.Run("unix_socket_stream", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("Unix socket test skipped on Windows")
		}
		clearHerdrEnv(t)

		// Missing socket returns ErrCoreNotRunning.
		missing := filepath.Join(shortSocketDir(t), "no-att.sock")
		assertNotRealSocket(t, missing)
		missingClient, err := herdrcore.NewClient(
			herdrcore.WithSocketPath(missing),
			herdrcore.WithVerifySocketOwner(false),
		)
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		defer func() { _ = missingClient.Close() }()
		if _, attErr := missingClient.Terminals.Attach(context.Background(), herdrcore.AttachParams{
			Terminal: "t7",
			Cols:     80,
			Rows:     24,
		}); !errors.Is(attErr, herdrcore.ErrCoreNotRunning) {
			t.Fatalf("Attach(missing socket) error = %v, want ErrCoreNotRunning", attErr)
		}

		// Real temporary Unix socket succeeds.
		sockPath := filepath.Join(shortSocketDir(t), "a.sock")
		assertNotRealSocket(t, sockPath)

		ln, err := (&net.ListenConfig{}).Listen(context.Background(), "unix", sockPath)
		if err != nil {
			t.Fatalf("net.Listen(unix) error = %v", err)
		}
		defer func() { _ = ln.Close() }()

		var wg sync.WaitGroup
		wg.Go(func() {
			conn, aErr := ln.Accept()
			if aErr != nil {
				return
			}
			defer func() { _ = conn.Close() }()
			if _, hErr := attachTestHandshake(conn, nil, map[string]any{
				"channel":              1,
				"terminal":             attachTestSampleTerminal(),
				"resize_notifications": false,
				"automatic_input":      false,
			}); hErr != nil {
				return
			}
			_ = attachTestWriteFrame(conn, 1, herdrcore.FrameData, []byte("from-unix"))
			_ = attachTestWriteFrame(conn, 1, herdrcore.FrameClose, []byte(`{"reason":"exited","exit_code":0}`))
		})

		client, err := herdrcore.NewClient(
			herdrcore.WithSocketPath(sockPath),
			herdrcore.WithVerifySocketOwner(false),
		)
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		defer func() { _ = client.Close() }()

		sess, err := client.Terminals.Attach(context.Background(), herdrcore.AttachParams{
			Terminal: "t7",
			Cols:     80,
			Rows:     24,
		})
		if err != nil {
			t.Fatalf("Attach(unix) error = %v", err)
		}
		defer func() { _ = sess.Close() }()

		out, err := io.ReadAll(sess)
		if err != nil {
			t.Fatalf("io.ReadAll() error = %v", err)
		}
		if string(out) != "from-unix" {
			t.Fatalf("output = %q, want %q", string(out), "from-unix")
		}
		wg.Wait()
	})
}

// TestAttachCloseNeverHangs verifies the three deadlock scenarios from H2af:
//  1. Full incoming frame queue with no reader (readLoop blocked in deliverFrame).
//  2. Core stopped reading while Write is blocked in writeLoop.
//  3. Client.Close with an active attach whose peer stopped reading.
//  4. Concurrent second Detach honors its own ctx deadline.
//  5. Post-close Write/Resize/Focus/SendFacts/SendCredit and canceled ctx on
//     blocked writes return promptly without hanging.
func TestAttachCloseNeverHangs(t *testing.T) {
	t.Parallel()

	t.Run("full_queue_no_reader", func(t *testing.T) {
		t.Parallel()
		stopSrv := make(chan struct{})
		defer close(stopSrv)

		client := newEventsTestClient(t, func(conn net.Conn, _ int) {
			br, err := attachTestHandshake(conn, nil, map[string]any{
				"channel":              1,
				"terminal":             attachTestSampleTerminal(),
				"resize_notifications": false,
				"automatic_input":      false,
			})
			if err != nil {
				return
			}
			go func() {
				for {
					if _, rErr := attachTestReadFrame(br); rErr != nil {
						return
					}
				}
			}()
			for {
				select {
				case <-stopSrv:
					return
				default:
				}
				if wErr := attachTestWriteFrame(conn, 1, herdrcore.FrameData, []byte("x")); wErr != nil {
					return
				}
			}
		})

		sess, err := client.Terminals.Attach(context.Background(), herdrcore.AttachParams{
			Terminal: "t7",
			Cols:     80,
			Rows:     24,
		}, herdrcore.WithAttachFrameBuffer(2), herdrcore.WithAttachDetachTimeout(150*time.Millisecond))
		if err != nil {
			t.Fatalf("Attach() error = %v", err)
		}

		done := make(chan struct{})
		go func() {
			_ = sess.Close()
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatalf("Close() hung when incoming frame queue was full")
		}
	})

	t.Run("core_stopped_reading_write_stuck", func(t *testing.T) {
		t.Parallel()
		unblockSrv := make(chan struct{})
		defer close(unblockSrv)

		client := newEventsTestClient(t, func(conn net.Conn, _ int) {
			if _, err := attachTestHandshake(conn, nil, map[string]any{
				"channel":              1,
				"terminal":             attachTestSampleTerminal(),
				"resize_notifications": false,
				"automatic_input":      false,
			}); err != nil {
				return
			}
			// Never read again until test finishes.
			<-unblockSrv
		})

		sess, err := client.Terminals.Attach(context.Background(), herdrcore.AttachParams{
			Terminal: "t7",
			Cols:     80,
			Rows:     24,
		}, herdrcore.WithAttachDetachTimeout(100*time.Millisecond))
		if err != nil {
			t.Fatalf("Attach() error = %v", err)
		}

		writeDone := make(chan error, 1)
		go func() {
			_, wErr := sess.Write([]byte("blocked-by-peer"))
			writeDone <- wErr
		}()

		// Also verify Resize with a short ctx cancels even while write is blocked.
		shortCtx, cancelShort := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancelShort()
		if rErr := sess.Resize(shortCtx, 100, 30); !errors.Is(rErr, context.DeadlineExceeded) {
			t.Fatalf("Resize() while peer stuck error = %v, want context.DeadlineExceeded", rErr)
		}

		// Close must finish within detachTimeout even though peer never reads.
		closeDone := make(chan struct{})
		go func() {
			_ = sess.Close()
			close(closeDone)
		}()
		select {
		case <-closeDone:
		case <-time.After(2 * time.Second):
			t.Fatalf("Close() hung when core stopped reading")
		}

		select {
		case wErr := <-writeDone:
			_ = wErr
		case <-time.After(2 * time.Second):
			t.Fatalf("blocked Write() did not unblock after Close()")
		}

		// Subsequent operations after Close must fail promptly without hanging.
		if _, wErr := sess.Write([]byte("after")); !errors.Is(wErr, herdrcore.ErrClosed) {
			t.Fatalf("Write() after Close error = %v, want ErrClosed", wErr)
		}
		if rErr := sess.Resize(context.Background(), 80, 24); !errors.Is(rErr, herdrcore.ErrClosed) {
			t.Fatalf("Resize() after Close error = %v, want ErrClosed", rErr)
		}
		if fErr := sess.Focus(context.Background(), true); !errors.Is(fErr, herdrcore.ErrClosed) {
			t.Fatalf("Focus() after Close error = %v, want ErrClosed", fErr)
		}
		if faErr := sess.SendFacts(context.Background(), herdrcore.AttachDisplayFacts{}); !errors.Is(faErr, herdrcore.ErrClosed) {
			t.Fatalf("SendFacts() after Close error = %v, want ErrClosed", faErr)
		}
		if cErr := sess.SendCredit(context.Background(), 10); !errors.Is(cErr, herdrcore.ErrClosed) {
			t.Fatalf("SendCredit() after Close error = %v, want ErrClosed", cErr)
		}
	})

	t.Run("client_close_with_stuck_attach", func(t *testing.T) {
		t.Parallel()
		unblockSrv := make(chan struct{})
		defer close(unblockSrv)

		client := newEventsTestClient(t, func(conn net.Conn, _ int) {
			if _, err := attachTestHandshake(conn, nil, map[string]any{
				"channel":              1,
				"terminal":             attachTestSampleTerminal(),
				"resize_notifications": false,
				"automatic_input":      false,
			}); err != nil {
				return
			}
			<-unblockSrv
		})

		if _, err := client.Terminals.Attach(context.Background(), herdrcore.AttachParams{
			Terminal: "t7",
			Cols:     80,
			Rows:     24,
		}, herdrcore.WithAttachDetachTimeout(100*time.Millisecond)); err != nil {
			t.Fatalf("Attach() error = %v", err)
		}

		done := make(chan struct{})
		go func() {
			_ = client.Close()
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatalf("Client.Close() hung with stuck attach session")
		}
	})

	t.Run("concurrent_detach_honors_own_deadline", func(t *testing.T) {
		t.Parallel()
		unblockSrv := make(chan struct{})
		defer close(unblockSrv)

		client := newEventsTestClient(t, func(conn net.Conn, _ int) {
			if _, err := attachTestHandshake(conn, nil, map[string]any{
				"channel":              1,
				"terminal":             attachTestSampleTerminal(),
				"resize_notifications": false,
				"automatic_input":      false,
			}); err != nil {
				return
			}
			<-unblockSrv
		})

		sess, err := client.Terminals.Attach(context.Background(), herdrcore.AttachParams{
			Terminal: "t7",
			Cols:     80,
			Rows:     24,
		})
		if err != nil {
			t.Fatalf("Attach() error = %v", err)
		}

		// First Detach waits up to 2s for a stuck peer; second Detach has 50ms deadline.
		firstCtx, cancelFirst := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancelFirst()
		firstDone := make(chan struct{})
		go func() {
			_ = sess.Detach(firstCtx)
			close(firstDone)
		}()

		secondCtx, cancelSecond := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancelSecond()
		dErr := sess.Detach(secondCtx)
		if dErr != nil && !errors.Is(dErr, context.DeadlineExceeded) {
			t.Fatalf("second Detach() error = %v, want nil or context.DeadlineExceeded", dErr)
		}
		cancelFirst()
		<-firstDone
	})
}

// TestAttachInvalidHandshakeResponses verifies that null, empty {}, or missing
// required fields in hello or terminal.attach return ErrInvalidResponse.
func TestAttachInvalidHandshakeResponses(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name       string
		helloBody  string
		attachBody string
	}{
		{"hello_null", `{"jsonrpc":"2.0","id":1,"result":null}`, ""},
		{"hello_empty_obj", `{"jsonrpc":"2.0","id":1,"result":{}}`, ""},
		{
			"attach_null",
			`{"jsonrpc":"2.0","id":1,"result":{"generation":1,"version":"0.1.23","core":{"id":"c","name":"c"},"framed":true,"methods":["hello","terminal.attach"],"features":[]}}`,
			`{"jsonrpc":"2.0","id":2,"result":null}`,
		},
		{
			"attach_missing_channel",
			`{"jsonrpc":"2.0","id":1,"result":{"generation":1,"version":"0.1.23","core":{"id":"c","name":"c"},"framed":true,"methods":["hello","terminal.attach"],"features":[]}}`,
			`{"jsonrpc":"2.0","id":2,"result":{"terminal":{"address":"t7"}}}`,
		},
		{
			"attach_missing_terminal",
			`{"jsonrpc":"2.0","id":1,"result":{"generation":1,"version":"0.1.23","core":{"id":"c","name":"c"},"framed":true,"methods":["hello","terminal.attach"],"features":[]}}`,
			`{"jsonrpc":"2.0","id":2,"result":{"channel":1}}`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			client := newEventsTestClient(t, func(conn net.Conn, _ int) {
				br := bufio.NewReader(conn)
				if _, err := br.ReadBytes('\n'); err != nil {
					return
				}
				_, _ = conn.Write([]byte(tc.helloBody + "\n"))
				if tc.attachBody == "" {
					return
				}
				if _, err := attachTestReadFrame(br); err != nil {
					return
				}
				_ = attachTestWriteFrame(conn, 0, herdrcore.FrameData, []byte(tc.attachBody))
			})

			_, err := client.Terminals.Attach(context.Background(), herdrcore.AttachParams{
				Terminal: "t7",
				Cols:     80,
				Rows:     24,
			})
			if !errors.Is(err, herdrcore.ErrInvalidResponse) {
				t.Fatalf("Attach(%s) error = %v, want ErrInvalidResponse", tc.name, err)
			}
		})
	}
}

// TestAttachOpenHandshakeTimeout verifies that WithTimeout bounds the entire
// Attach opening handshake (mute hello and mute terminal.attach) when ctx has
// no deadline, and that once open the live session does not inherit that
// opening deadline.
func TestAttachOpenHandshakeTimeout(t *testing.T) {
	t.Parallel()

	t.Run("mute_hello", func(t *testing.T) {
		t.Parallel()
		unblock := make(chan struct{})
		defer close(unblock)

		client := newEventsTestClient(t, func(conn net.Conn, _ int) {
			br := bufio.NewReader(conn)
			_, _ = br.ReadBytes('\n')
			<-unblock
		}, herdrcore.WithTimeout(80*time.Millisecond))

		_, err := client.Terminals.Attach(context.Background(), herdrcore.AttachParams{
			Terminal: "t7",
			Cols:     80,
			Rows:     24,
		})
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("Attach(mute hello) error = %v, want context.DeadlineExceeded", err)
		}
	})

	t.Run("mute_attach_reply", func(t *testing.T) {
		t.Parallel()
		unblock := make(chan struct{})
		defer close(unblock)

		client := newEventsTestClient(t, func(conn net.Conn, _ int) {
			br := bufio.NewReader(conn)
			line, err := br.ReadBytes('\n')
			if err != nil {
				return
			}
			var hReq struct {
				ID json.RawMessage `json:"id"`
			}
			_ = json.Unmarshal(line, &hReq)
			resp, _ := json.Marshal(map[string]any{
				"jsonrpc": "2.0",
				"id":      hReq.ID,
				"result": herdrcore.HelloResult{
					Generation: herdrcore.ProtocolGeneration,
					Version:    "0.1.23-test",
					Core:       herdrcore.CoreInfo{ID: "c", Name: "c"},
					Framed:     true,
					Methods:    []string{"hello", "terminal.attach"},
					Features:   []string{},
				},
			})
			_, _ = conn.Write(append(resp, '\n'))
			_, _ = attachTestReadFrame(br)
			<-unblock
		}, herdrcore.WithTimeout(80*time.Millisecond))

		_, err := client.Terminals.Attach(context.Background(), herdrcore.AttachParams{
			Terminal: "t7",
			Cols:     80,
			Rows:     24,
		})
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("Attach(mute attach reply) error = %v, want context.DeadlineExceeded", err)
		}
	})

	t.Run("live_session_outlives_open_timeout", func(t *testing.T) {
		t.Parallel()
		client := newEventsTestClient(t, func(conn net.Conn, _ int) {
			if _, err := attachTestHandshake(conn, nil, map[string]any{
				"channel":              1,
				"terminal":             attachTestSampleTerminal(),
				"resize_notifications": false,
				"automatic_input":      false,
			}); err != nil {
				return
			}
			timer := time.NewTimer(100 * time.Millisecond)
			defer timer.Stop()
			<-timer.C
			_ = attachTestWriteFrame(conn, 1, herdrcore.FrameData, []byte("still-alive"))
			_ = attachTestWriteFrame(conn, 1, herdrcore.FrameClose, []byte(`{"reason":"exited","exit_code":0}`))
		}, herdrcore.WithTimeout(50*time.Millisecond))

		sess, err := client.Terminals.Attach(context.Background(), herdrcore.AttachParams{
			Terminal: "t7",
			Cols:     80,
			Rows:     24,
		})
		if err != nil {
			t.Fatalf("Attach() error = %v", err)
		}
		defer func() { _ = sess.Close() }()

		out, err := io.ReadAll(sess)
		if err != nil {
			t.Fatalf("io.ReadAll() after open timeout elapsed error = %v", err)
		}
		if string(out) != "still-alive" {
			t.Fatalf("output = %q, want %q", string(out), "still-alive")
		}
	})
}
