package herdrcore_test

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"testing"
	"time"

	herdrcore "github.com/promovaweb/go-sdk/connectors/herdr"
	"github.com/promovaweb/go-sdk/connectors/herdr/herdrcoretest"
	"github.com/promovaweb/go-sdk/connectors/herdr/internal/rpctest"
)

// TestAllEighteenMethods exercises every method in batch H1 including absent
// vs zero fields, time.Duration serialization, status preconditions (if),
// blocked-terminal force override, no_notify, outlive_parent, and die_with_parent.
func TestAllEighteenMethods(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	srv := herdrcoretest.NewServer(t,
		herdrcoretest.WithTemplates(herdrcore.TemplateInfo{
			Name:        "reviewer",
			Description: "Code reviewer",
			Command:     "claude",
		}),
	)
	client, err := srv.Client(t)
	if err != nil {
		t.Fatalf("srv.Client() error = %v", err)
	}

	// 1. hello
	helloRes, err := client.Hello(ctx, &herdrcore.HelloOptions{
		Features: []string{"automatic_input"},
	})
	if err != nil || helloRes.Generation != herdrcore.ProtocolGeneration {
		t.Fatalf("Hello() = %+v, %v", helloRes, err)
	}

	// 2. rpc.discover
	doc, err := client.Discover(ctx)
	if err != nil || !json.Valid(doc) {
		t.Fatalf("Discover() = %s, %v", string(doc), err)
	}

	// 3. server.status
	st, err := client.Server.Status(ctx)
	if err != nil || st.PID == 0 {
		t.Fatalf("Server.Status() = %+v, %v", st, err)
	}

	// 4. templates.list
	tpls, err := client.Templates.List(ctx)
	if err != nil || len(tpls.Templates) != 1 {
		t.Fatalf("Templates.List() = %+v, %v", tpls, err)
	}

	// 5. terminal.run
	name := "dev"
	noNotify := true
	outlive := true
	dieWith := false
	waitTrue := true
	timeout := 5 * time.Second
	runRes, err := client.Terminals.Run(ctx, &herdrcore.RunOptions{
		Argv:          []string{"sh"},
		Name:          &name,
		Labels:        map[string]string{"team": "core"},
		NoNotify:      &noNotify,
		OutliveParent: &outlive,
		DieWithParent: &dieWith,
		Wait:          &waitTrue,
		Timeout:       &timeout,
	})
	if err != nil || runRes.Address == "" || runRes.Wait == nil {
		t.Fatalf("Terminals.Run() = %+v, %v", runRes, err)
	}
	if runRes.Notify {
		t.Fatalf("expected Notify=false when NoNotify=true")
	}
	if runRes.DieWithParent {
		t.Fatalf("expected DieWithParent=false when OutliveParent=true")
	}
	if runRes.CreatedAt().IsZero() {
		t.Fatalf("CreatedAt() should be non-zero")
	}

	// 6. terminal.list
	allTrue := true
	listRes, err := client.Terminals.List(ctx, &herdrcore.ListOptions{
		All:    &allTrue,
		Labels: map[string]string{"team": "core"},
	})
	if err != nil || len(listRes.Terminals) != 1 {
		t.Fatalf("Terminals.List() = %+v, %v", listRes, err)
	}

	// 7. terminal.get
	gotTerm, err := client.Terminals.Get(ctx, runRes.Address, nil)
	if err != nil || gotTerm.Address != runRes.Address {
		t.Fatalf("Terminals.Get() = %+v, %v", gotTerm, err)
	}

	// 8. terminal.keep
	keptTerm, err := client.Terminals.Keep(ctx, runRes.Address, true)
	if err != nil || !keptTerm.Keep {
		t.Fatalf("Terminals.Keep() = %+v, %v", keptTerm, err)
	}

	// 9. terminal.label
	labeled, err := client.Terminals.Label(ctx, runRes.Address, map[string]string{"env": "test", "team": ""})
	if err != nil || labeled.Labels["env"] != "test" || labeled.Labels["team"] != "" {
		t.Fatalf("Terminals.Label() = %+v, %v", labeled.Labels, err)
	}

	// 10. terminal.read (absent vs explicit 0 vs >0)
	srv.SetScreen(runRes.Address, "hello world\n")
	zeroLines := uint64(0)
	readScreen, err := client.Terminals.Read(ctx, runRes.Address, &herdrcore.ReadOptions{Lines: &zeroLines})
	if err != nil || readScreen.How != herdrcore.ReadHowScreen {
		t.Fatalf("Terminals.Read(lines=0) = %+v, %v", readScreen, err)
	}
	histLines := uint64(50)
	readHist, err := client.Terminals.Read(ctx, runRes.Address, &herdrcore.ReadOptions{Lines: &histLines})
	if err != nil || readHist.How != herdrcore.ReadHowHistory {
		t.Fatalf("Terminals.Read(lines=50) = %+v, %v", readHist, err)
	}

	// 11. terminal.send (with wait & timeout)
	sendRes, err := client.Terminals.Send(ctx, runRes.Address, "echo ok", &herdrcore.SendOptions{
		Wait:    &waitTrue,
		Timeout: &timeout,
	})
	if err != nil || sendRes.Turn == 0 || sendRes.Wait == nil {
		t.Fatalf("Terminals.Send() = %+v, %v", sendRes, err)
	}

	// 12. terminal.wait
	addr := runRes.Address
	waitRes, err := client.Terminals.Wait(ctx, &herdrcore.WaitOptions{
		Terminal: &addr,
		Timeout:  &timeout,
	})
	if err != nil || !waitRes.Ended {
		t.Fatalf("Terminals.Wait() = %+v, %v", waitRes, err)
	}

	// 13. terminal.keys
	keysRes, err := client.Terminals.Keys(ctx, runRes.Address, []string{"ctrl+c", "enter"}, nil)
	if err != nil || keysRes.Turn == 0 {
		t.Fatalf("Terminals.Keys() = %+v, %v", keysRes, err)
	}

	// 14. terminal.interrupt
	intTimeout := 2 * time.Second
	intRes, err := client.Terminals.Interrupt(ctx, runRes.Address, &herdrcore.InterruptOptions{
		Timeout: &intTimeout,
	})
	if err != nil || intRes.Key == "" {
		t.Fatalf("Terminals.Interrupt() = %+v, %v", intRes, err)
	}

	// 15. terminal.kill
	killed, err := client.Terminals.Kill(ctx, runRes.Address, nil)
	if err != nil || killed.State != herdrcore.TerminalStateFinished {
		t.Fatalf("Terminals.Kill() = %+v, %v", killed, err)
	}
	if _, ok := killed.FinishedAt(); !ok {
		t.Fatalf("FinishedAt() = false for finished terminal")
	}

	// 16. terminal.rm
	rmRes, err := client.Terminals.Remove(ctx, runRes.Address, nil)
	if err != nil || rmRes.Removed != runRes.Address {
		t.Fatalf("Terminals.Remove() = %+v, %v", rmRes, err)
	}

	// 17. server.restart
	restartRes, err := client.Server.Restart(ctx, &herdrcore.RestartOptions{
		Environment: map[string]string{"PATH": "/usr/bin"},
	})
	if err != nil || !restartRes.Stopped {
		t.Fatalf("Server.Restart() = %+v, %v", restartRes, err)
	}

	// 18. server.stop
	stopRes, err := client.Server.Stop(ctx)
	if err != nil || !stopRes.Stopped {
		t.Fatalf("Server.Stop() = %+v, %v", stopRes, err)
	}
}

// TestSendPreconditionsAndForce verifies `if` (ErrStatusMismatch) and `force`
// (ErrBlocked without force, allowed with force).
func TestSendPreconditionsAndForce(t *testing.T) {
	t.Parallel()

	srv := herdrcoretest.NewServer(t, herdrcoretest.WithTerminals(
		herdrcore.Terminal{
			Address:   "t1",
			State:     herdrcore.TerminalStateLive,
			Screen:    herdrcore.ScreenExact,
			CreatedMS: 1000,
			Status:    &herdrcore.Status{State: herdrcore.StatusBlocked},
		},
	))
	client, err := srv.Client(t)
	if err != nil {
		t.Fatalf("srv.Client() error = %v", err)
	}
	ctx := context.Background()

	// Blocked without force returns ErrBlocked.
	if _, err := client.Terminals.Send(ctx, "t1", "y", nil); !errors.Is(err, herdrcore.ErrBlocked) {
		t.Fatalf("Send blocked without force error = %v, want ErrBlocked", err)
	}

	// Force with mismatched `if` returns ErrStatusMismatch.
	forceTrue := true
	ifIdle := herdrcore.IfIdle
	if _, err := client.Terminals.Send(ctx, "t1", "y", &herdrcore.SendOptions{
		Force: &forceTrue,
		If:    &ifIdle,
	}); !errors.Is(err, herdrcore.ErrStatusMismatch) {
		t.Fatalf("Send with mismatched if error = %v, want ErrStatusMismatch", err)
	}

	// Force without `if` delivers the dialog answer.
	if _, err := client.Terminals.Send(ctx, "t1", "y", &herdrcore.SendOptions{
		Force: &forceTrue,
	}); err != nil {
		t.Fatalf("Send with force error = %v", err)
	}
}

// TestAbsentVsZeroWireSerialization verifies that nil optional fields are
// omitted on the wire while explicit zero values are transmitted, and that
// negative durations are rejected locally.
func TestAbsentVsZeroWireSerialization(t *testing.T) {
	t.Parallel()

	var captured []map[string]any
	srv := rpctest.NewMemoryServer(t)
	srv.HandleResult("hello", herdrcore.HelloResult{
		Generation: herdrcore.ProtocolGeneration,
		Version:    "0.1.23",
		Core:       herdrcore.CoreInfo{ID: "c1", Name: "h1"},
		Methods:    []string{"hello", "terminal.read", "terminal.wait"},
		Features:   []string{},
	})
	srv.Handle("terminal.read", func(_ context.Context, params json.RawMessage) (any, error) {
		var m map[string]any
		_ = json.Unmarshal(params, &m)
		captured = append(captured, m)
		return herdrcore.ReadResult{Text: "", Complete: true, How: herdrcore.ReadHowScreen}, nil
	})
	srv.Handle("terminal.wait", func(_ context.Context, params json.RawMessage) (any, error) {
		var m map[string]any
		_ = json.Unmarshal(params, &m)
		captured = append(captured, m)
		return herdrcore.WaitResult{Terminal: "t1", Ended: true, Reason: herdrcore.WaitReasonTimeout, Children: []herdrcore.WaitResult{}}, nil
	})

	client, err := herdrcore.NewClient(herdrcore.WithDialFunc(func(_ context.Context) (net.Conn, error) {
		return srv.ClientConn(), nil
	}))
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	defer func() { _ = client.Close() }()

	ctx := context.Background()

	// Read with nil Lines omits "lines".
	if _, err := client.Terminals.Read(ctx, "t1", nil); err != nil {
		t.Fatalf("Read(nil) error = %v", err)
	}
	// Read with explicit 0 sends "lines": 0.
	zero := uint64(0)
	if _, err := client.Terminals.Read(ctx, "t1", &herdrcore.ReadOptions{Lines: &zero}); err != nil {
		t.Fatalf("Read(0) error = %v", err)
	}
	// Wait with explicit 0s sends "timeout": 0.
	zeroDur := time.Duration(0)
	term := "t1"
	if _, err := client.Terminals.Wait(ctx, &herdrcore.WaitOptions{Terminal: &term, Timeout: &zeroDur}); err != nil {
		t.Fatalf("Wait(0s) error = %v", err)
	}

	if _, has := captured[0]["lines"]; has {
		t.Fatalf("Read(nil) sent lines key: %v", captured[0])
	}
	if v, has := captured[1]["lines"]; !has || v != float64(0) {
		t.Fatalf("Read(0) lines = %v (present=%v), want 0", v, has)
	}
	if v, has := captured[2]["timeout"]; !has || v != float64(0) {
		t.Fatalf("Wait(0s) timeout = %v (present=%v), want 0", v, has)
	}

	// Negative duration rejected locally with ErrInvalidParams.
	neg := -1 * time.Second
	if _, err := client.Terminals.Wait(ctx, &herdrcore.WaitOptions{Terminal: &term, Timeout: &neg}); !errors.Is(err, herdrcore.ErrInvalidParams) {
		t.Fatalf("Wait(-1s) error = %v, want ErrInvalidParams", err)
	}
}

// TestTerminalInputValidationAndHelpers verifies client-side validation of
// empty required parameters and helper methods on Terminal.
func TestTerminalInputValidationAndHelpers(t *testing.T) {
	t.Parallel()

	srv := herdrcoretest.NewServer(t)
	client, err := srv.Client(t)
	if err != nil {
		t.Fatalf("srv.Client() error = %v", err)
	}
	ctx := context.Background()

	if _, getErr := client.Terminals.Get(ctx, "", nil); !errors.Is(getErr, herdrcore.ErrInvalidParams) {
		t.Fatalf("Get('') error = %v, want ErrInvalidParams", getErr)
	}
	if _, killErr := client.Terminals.Kill(ctx, "", nil); !errors.Is(killErr, herdrcore.ErrInvalidParams) {
		t.Fatalf("Kill('') error = %v, want ErrInvalidParams", killErr)
	}
	if _, rmErr := client.Terminals.Remove(ctx, "", nil); !errors.Is(rmErr, herdrcore.ErrInvalidParams) {
		t.Fatalf("Remove('') error = %v, want ErrInvalidParams", rmErr)
	}
	if _, keepErr := client.Terminals.Keep(ctx, "", true); !errors.Is(keepErr, herdrcore.ErrInvalidParams) {
		t.Fatalf("Keep('') error = %v, want ErrInvalidParams", keepErr)
	}
	if _, labelErr := client.Terminals.Label(ctx, "", map[string]string{"a": "b"}); !errors.Is(labelErr, herdrcore.ErrInvalidParams) {
		t.Fatalf("Label('') error = %v, want ErrInvalidParams", labelErr)
	}
	if _, labelNilErr := client.Terminals.Label(ctx, "t1", nil); !errors.Is(labelNilErr, herdrcore.ErrInvalidParams) {
		t.Fatalf("Label(nil) error = %v, want ErrInvalidParams", labelNilErr)
	}
	if _, readErr := client.Terminals.Read(ctx, "", nil); !errors.Is(readErr, herdrcore.ErrInvalidParams) {
		t.Fatalf("Read('') error = %v, want ErrInvalidParams", readErr)
	}
	if _, sendErr := client.Terminals.Send(ctx, "", "hi", nil); !errors.Is(sendErr, herdrcore.ErrInvalidParams) {
		t.Fatalf("Send('') error = %v, want ErrInvalidParams", sendErr)
	}
	if _, keysErr := client.Terminals.Keys(ctx, "", []string{"enter"}, nil); !errors.Is(keysErr, herdrcore.ErrInvalidParams) {
		t.Fatalf("Keys('') error = %v, want ErrInvalidParams", keysErr)
	}
	if _, keysEmptyErr := client.Terminals.Keys(ctx, "t1", nil, nil); !errors.Is(keysEmptyErr, herdrcore.ErrInvalidParams) {
		t.Fatalf("Keys(empty) error = %v, want ErrInvalidParams", keysEmptyErr)
	}
	if _, intErr := client.Terminals.Interrupt(ctx, "", nil); !errors.Is(intErr, herdrcore.ErrInvalidParams) {
		t.Fatalf("Interrupt('') error = %v, want ErrInvalidParams", intErr)
	}

	gap := uint64(250)
	term := herdrcore.Terminal{CreatedMS: 1000, PasteGapMS: &gap}
	if _, ok := term.FinishedAt(); ok {
		t.Fatal("FinishedAt() should be false when FinishedMS is nil")
	}
	if d, ok := term.PasteGap(); !ok || d != 250*time.Millisecond {
		t.Fatalf("PasteGap() = %v, %v; want 250ms, true", d, ok)
	}
	if _, ok := (herdrcore.Terminal{}).PasteGap(); ok {
		t.Fatal("PasteGap() should be false when nil")
	}
}
