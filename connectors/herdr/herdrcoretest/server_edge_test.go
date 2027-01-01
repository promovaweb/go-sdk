package herdrcoretest

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	herdrcore "github.com/promovaweb/go-sdk/connectors/herdr"
)

// TestHandleNeedsFramedAndInvalidBase64 exercises every remaining branch of
// herdrcoretest.Server (injected errors, filters, empty lists, invalid base64,
// finished terminals, and optional run/wait fields).
func TestHandleNeedsFramedAndInvalidBase64(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	srv := NewServer(t, WithTerminals(
		herdrcore.Terminal{
			Address:   "t-fin",
			Argv:      []string{"sh"},
			Cwd:       "/work",
			State:     herdrcore.TerminalStateFinished,
			CreatedMS: 1000,
			Screen:    herdrcore.ScreenExact,
			Cols:      80,
			Rows:      24,
		},
	))
	c, err := srv.Client(t)
	if err != nil {
		t.Fatalf("srv.Client() error = %v", err)
	}

	// Templates.List when no templates configured returns empty slice.
	tpls, err := c.Templates.List(ctx)
	if err != nil || len(tpls.Templates) != 0 {
		t.Fatalf("Templates.List(empty) = (%+v, %v)", tpls, err)
	}

	// Server.Status counts finished terminals; Terminals.List(All=false) hides them.
	st, err := c.Server.Status(ctx)
	if err != nil || st.Finished != 1 {
		t.Fatalf("Server.Status() = (%+v, %v), want Finished=1", st, err)
	}
	listed, err := c.Terminals.List(ctx, &herdrcore.ListOptions{All: new(false)})
	if err != nil || len(listed.Terminals) != 0 {
		t.Fatalf("Terminals.List(All=false) = (%+v, %v), want 0 live", listed, err)
	}

	// Terminals.Wait on finished terminal returns WaitReasonExit.
	wRes, err := c.Terminals.Wait(ctx, &herdrcore.WaitOptions{Terminal: new("t-fin")})
	if err != nil || wRes.Reason != herdrcore.WaitReasonExit {
		t.Fatalf("Terminals.Wait(finished) = (%+v, %v), want exit", wRes, err)
	}

	// Terminals.Label on terminal with nil Labels map initializes it.
	srv.mu.Lock()
	srv.terminals["t-fin"].term.Labels = nil
	srv.mu.Unlock()
	if _, lErr := c.Terminals.Label(ctx, "t-fin", map[string]string{"k": "v"}); lErr != nil {
		t.Fatalf("Terminals.Label(nil map) error = %v", lErr)
	}

	// Terminals.Run with explicit Cwd and Size.
	runRes, err := c.Terminals.Run(ctx, &herdrcore.RunOptions{
		Argv: []string{"sh"},
		Cwd:  new("/custom"),
		Size: &herdrcore.InitialSize{Cols: 100, Rows: 40},
	})
	if err != nil || runRes.Address == "" {
		t.Fatalf("Terminals.Run(Cwd+Size) = (%+v, %v)", runRes, err)
	}

	// Events.Subscribe with ChildrenOf and Labels filters skips non-matching terminals.
	for ev, sErr := range c.Events.Subscribe(ctx, herdrcore.SubscribeParams{
		ChildrenOf: new("nonexistent-parent"),
	}) {
		if sErr != nil {
			t.Fatalf("Subscribe(ChildrenOf) error = %v", sErr)
		}
		if ev.Kind == herdrcore.EventKindSnapshot {
			if len(ev.Snapshot.Terminals) != 0 {
				t.Fatalf("expected 0 terminals for unmatched ChildrenOf, got %d", len(ev.Snapshot.Terminals))
			}
			break
		}
	}
	for ev, sErr := range c.Events.Subscribe(ctx, herdrcore.SubscribeParams{
		Labels: map[string]string{"missing": "label"},
	}) {
		if sErr != nil {
			t.Fatalf("Subscribe(Labels) error = %v", sErr)
		}
		if ev.Kind == herdrcore.EventKindSnapshot {
			if len(ev.Snapshot.Terminals) != 0 {
				t.Fatalf("expected 0 terminals for unmatched Labels, got %d", len(ev.Snapshot.Terminals))
			}
			break
		}
	}

	// Direct internal handler checks for invalid base64, empty doc value, and handleNeedsFramed.
	if _, hErr := srv.handleNeedsFramed(ctx, nil); hErr == nil {
		t.Fatal("handleNeedsFramed should return needs_framed RPC error")
	}
	if _, hErr := srv.handleTerminalPut(ctx, json.RawMessage(`{"terminal":"`+runRes.Address+`","name":"a","data":"!!!bad-b64!!!"}`)); hErr == nil {
		t.Fatal("handleTerminalPut(bad base64) should fail")
	}
	if _, hErr := srv.handleFileWrite(ctx, json.RawMessage(`{"path":"/x","data":"!!!not-base64!!!"}`)); hErr == nil {
		t.Fatal("handleFileWrite(bad base64) should fail")
	}
	if _, hErr := srv.handleMachineExec(ctx, json.RawMessage(`{"argv":["cat"],"input":"!!!not-base64!!!"}`)); hErr == nil {
		t.Fatal("handleMachineExec(bad base64) should fail")
	}
	if _, hErr := srv.handleDocSet(ctx, json.RawMessage(`{"name":"empty-val","version":0}`)); hErr != nil {
		t.Fatalf("handleDocSet(empty value) error = %v", hErr)
	}

	// Injected errors on all file/doc/machine/put handlers.
	for _, m := range []string{
		"terminal.put", "file.read", "file.write", "file.edit",
		"doc.get", "doc.set",
		"machine.add", "machine.list", "machine.connect", "machine.rename", "machine.rm", "machine.exec",
	} {
		srv.SetError(m, herdrcore.KindUnavailable, "injected")
	}
	if _, e := c.Terminals.Put(ctx, runRes.Address, "a", []byte("x")); !errors.Is(e, herdrcore.ErrUnavailable) {
		t.Errorf("Put err = %v", e)
	}
	if _, e := c.Files.Read(ctx, "/x", nil); !errors.Is(e, herdrcore.ErrUnavailable) {
		t.Errorf("Files.Read err = %v", e)
	}
	if _, e := c.Files.Write(ctx, "/x", []byte("x"), nil); !errors.Is(e, herdrcore.ErrUnavailable) {
		t.Errorf("Files.Write err = %v", e)
	}
	if _, e := c.Files.Edit(ctx, "/x", []herdrcore.FileEdit{{Old: "a", New: "b"}}, nil); !errors.Is(e, herdrcore.ErrUnavailable) {
		t.Errorf("Files.Edit err = %v", e)
	}
	if _, e := c.Documents.Get(ctx, "d", nil); !errors.Is(e, herdrcore.ErrUnavailable) {
		t.Errorf("Documents.Get err = %v", e)
	}
	if _, e := c.Documents.Set(ctx, "d", "v", 0, nil); !errors.Is(e, herdrcore.ErrUnavailable) {
		t.Errorf("Documents.Set err = %v", e)
	}
	if _, e := c.Machines.Add(ctx, &herdrcore.MachineAddOptions{Target: new("box")}); !errors.Is(e, herdrcore.ErrUnavailable) {
		t.Errorf("Machines.Add err = %v", e)
	}
	if _, e := c.Machines.List(ctx); !errors.Is(e, herdrcore.ErrUnavailable) {
		t.Errorf("Machines.List err = %v", e)
	}
	if _, e := c.Machines.Connect(ctx, "box"); !errors.Is(e, herdrcore.ErrUnavailable) {
		t.Errorf("Machines.Connect err = %v", e)
	}
	if _, e := c.Machines.Rename(ctx, "box", "box2"); !errors.Is(e, herdrcore.ErrUnavailable) {
		t.Errorf("Machines.Rename err = %v", e)
	}
	if _, e := c.Machines.Remove(ctx, "box"); !errors.Is(e, herdrcore.ErrUnavailable) {
		t.Errorf("Machines.Remove err = %v", e)
	}
	if _, e := c.Machines.Exec(ctx, []string{"true"}, nil); !errors.Is(e, herdrcore.ErrUnavailable) {
		t.Errorf("Machines.Exec err = %v", e)
	}
}
