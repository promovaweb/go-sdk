package herdrcoretest_test

import (
	"errors"
	"testing"

	herdrcore "github.com/promovaweb/go-sdk/connectors/herdr"
	"github.com/promovaweb/go-sdk/connectors/herdr/herdrcoretest"
)

// TestServerNotFoundAndFinishedErrors verifies fake server error responses for
// missing, finished, blocked, and mismatched terminals.
func TestServerNotFoundAndFinishedErrors(t *testing.T) {
	t.Parallel()

	srv := herdrcoretest.NewServer(t,
		herdrcoretest.WithTerminals(
			herdrcore.Terminal{
				Address:   "t-live",
				State:     herdrcore.TerminalStateLive,
				Screen:    herdrcore.ScreenExact,
				CreatedMS: 1000,
			},
			herdrcore.Terminal{
				Address:   "t-done",
				State:     herdrcore.TerminalStateFinished,
				Screen:    herdrcore.ScreenExact,
				CreatedMS: 1000,
			},
			herdrcore.Terminal{
				Address:   "t-blocked",
				State:     herdrcore.TerminalStateLive,
				Screen:    herdrcore.ScreenExact,
				CreatedMS: 1000,
				Status:    &herdrcore.Status{State: herdrcore.StatusBlocked},
			},
		),
	)
	srv.SetScreen("t-live", "ready prompt")

	client, clientErr := srv.Client(t)
	if clientErr != nil {
		t.Fatalf("srv.Client() error = %v", clientErr)
	}
	ctx := t.Context()

	// Missing terminal returns ErrNotFound across all terminal endpoints.
	if _, err := client.Terminals.Kill(ctx, "missing", nil); !errors.Is(err, herdrcore.ErrNotFound) {
		t.Fatalf("Kill(missing) = %v, want ErrNotFound", err)
	}
	if _, err := client.Terminals.Remove(ctx, "missing", nil); !errors.Is(err, herdrcore.ErrNotFound) {
		t.Fatalf("Remove(missing) = %v, want ErrNotFound", err)
	}
	if _, err := client.Terminals.Keep(ctx, "missing", true); !errors.Is(err, herdrcore.ErrNotFound) {
		t.Fatalf("Keep(missing) = %v, want ErrNotFound", err)
	}
	if _, err := client.Terminals.Label(ctx, "missing", map[string]string{"a": "b"}); !errors.Is(err, herdrcore.ErrNotFound) {
		t.Fatalf("Label(missing) = %v, want ErrNotFound", err)
	}
	if _, err := client.Terminals.Read(ctx, "missing", nil); !errors.Is(err, herdrcore.ErrNotFound) {
		t.Fatalf("Read(missing) = %v, want ErrNotFound", err)
	}
	if _, err := client.Terminals.Send(ctx, "missing", "hi", nil); !errors.Is(err, herdrcore.ErrNotFound) {
		t.Fatalf("Send(missing) = %v, want ErrNotFound", err)
	}
	if _, err := client.Terminals.Keys(ctx, "missing", []string{"enter"}, nil); !errors.Is(err, herdrcore.ErrNotFound) {
		t.Fatalf("Keys(missing) = %v, want ErrNotFound", err)
	}
	if _, err := client.Terminals.Interrupt(ctx, "missing", nil); !errors.Is(err, herdrcore.ErrNotFound) {
		t.Fatalf("Interrupt(missing) = %v, want ErrNotFound", err)
	}
	missing := "missing"
	if _, err := client.Terminals.Wait(ctx, &herdrcore.WaitOptions{Terminal: &missing}); !errors.Is(err, herdrcore.ErrNotFound) {
		t.Fatalf("Wait(missing) = %v, want ErrNotFound", err)
	}
	if _, err := client.Terminals.Wait(ctx, &herdrcore.WaitOptions{}); !errors.Is(err, herdrcore.ErrNeedsTarget) {
		t.Fatalf("Wait(empty) = %v, want ErrNeedsTarget", err)
	}

	// Operations on a finished terminal return ErrFinished.
	if _, err := client.Terminals.Send(ctx, "t-done", "hi", nil); !errors.Is(err, herdrcore.ErrFinished) {
		t.Fatalf("Send(finished) = %v, want ErrFinished", err)
	}
	if _, err := client.Terminals.Keys(ctx, "t-done", []string{"enter"}, nil); !errors.Is(err, herdrcore.ErrFinished) {
		t.Fatalf("Keys(finished) = %v, want ErrFinished", err)
	}
	if _, err := client.Terminals.Interrupt(ctx, "t-done", nil); !errors.Is(err, herdrcore.ErrFinished) {
		t.Fatalf("Interrupt(finished) = %v, want ErrFinished", err)
	}

	// Blocked terminal rejects Send without Force and accepts with Force + Wait.
	if _, err := client.Terminals.Send(ctx, "t-blocked", "hi", nil); !errors.Is(err, herdrcore.ErrBlocked) {
		t.Fatalf("Send(blocked) = %v, want ErrBlocked", err)
	}
	idle := herdrcore.IfIdle
	force := true
	if _, err := client.Terminals.Send(ctx, "t-blocked", "hi", &herdrcore.SendOptions{Force: &force, If: &idle}); !errors.Is(err, herdrcore.ErrStatusMismatch) {
		t.Fatalf("Send(status mismatch) = %v, want ErrStatusMismatch", err)
	}
	waitTrue := true
	sendRes, err := client.Terminals.Send(ctx, "t-blocked", "override", &herdrcore.SendOptions{Force: &force, Wait: &waitTrue})
	if err != nil || sendRes.Wait == nil || sendRes.Status == nil {
		t.Fatalf("Send(force+wait) = %+v, %v", sendRes, err)
	}
	keysRes, err := client.Terminals.Keys(ctx, "t-blocked", []string{"enter"}, nil)
	if err != nil || keysRes.Status == nil {
		t.Fatalf("Keys(with status) = %+v, %v", keysRes, err)
	}

	// Label on a terminal with nil Labels initializes the map and deletes empty values.
	labeled, err := client.Terminals.Label(ctx, "t-live", map[string]string{"env": "test"})
	if err != nil || labeled.Labels["env"] != "test" {
		t.Fatalf("Label(set) = %+v, %v", labeled, err)
	}
	unlabeled, err := client.Terminals.Label(ctx, "t-live", map[string]string{"env": ""})
	if err != nil || len(unlabeled.Labels) != 0 {
		t.Fatalf("Label(delete) = %+v, %v", unlabeled, err)
	}

	// Wait matching output substring returns WaitReasonOutput.
	liveAddr := "t-live"
	needle := "ready"
	waitRes, err := client.Terminals.Wait(ctx, &herdrcore.WaitOptions{Terminal: &liveAddr, Output: &needle})
	if err != nil || waitRes.Reason != herdrcore.WaitReasonOutput {
		t.Fatalf("Wait(output) = %+v, %v, want output", waitRes, err)
	}

	// Interrupt on non-reporting terminal uses ctrl+c / unknown.
	intRes, err := client.Terminals.Interrupt(ctx, "t-live", nil)
	if err != nil || intRes.Key != "ctrl+c" || intRes.Outcome != herdrcore.InterruptUnknown {
		t.Fatalf("Interrupt(non-reporting) = %+v, %v", intRes, err)
	}
}

// TestServerInjectedErrorsAndSubscribeFilters verifies SetError across
// endpoints and events.subscribe snapshot filtering.
func TestServerInjectedErrorsAndSubscribeFilters(t *testing.T) {
	t.Parallel()

	parent := "t-parent"
	srv := herdrcoretest.NewServer(t,
		herdrcoretest.WithTerminals(
			herdrcore.Terminal{
				Address:   "t-parent",
				State:     herdrcore.TerminalStateLive,
				Screen:    herdrcore.ScreenExact,
				CreatedMS: 1000,
				Labels:    map[string]string{"role": "parent"},
			},
			herdrcore.Terminal{
				Address:   "t-child",
				Parent:    &parent,
				State:     herdrcore.TerminalStateLive,
				Screen:    herdrcore.ScreenExact,
				CreatedMS: 1000,
				Labels:    map[string]string{"role": "child"},
			},
		),
	)
	client, clientErr := srv.Client(t)
	if clientErr != nil {
		t.Fatalf("srv.Client() error = %v", clientErr)
	}
	ctx := t.Context()

	// Verify injected errors across endpoints before opening a separate subscribe connection.
	methods := []struct {
		method string
		call   func() error
	}{
		{"rpc.discover", func() error { _, e := client.Discover(ctx); return e }},
		{"server.status", func() error { _, e := client.Server.Status(ctx); return e }},
		{"server.stop", func() error { _, e := client.Server.Stop(ctx); return e }},
		{"server.restart", func() error { _, e := client.Server.Restart(ctx, nil); return e }},
		{"templates.list", func() error { _, e := client.Templates.List(ctx); return e }},
		{"terminal.run", func() error { _, e := client.Terminals.Run(ctx, nil); return e }},
		{"terminal.list", func() error { _, e := client.Terminals.List(ctx, nil); return e }},
		{"terminal.kill", func() error { _, e := client.Terminals.Kill(ctx, "t-parent", nil); return e }},
		{"terminal.rm", func() error { _, e := client.Terminals.Remove(ctx, "t-parent", nil); return e }},
		{"terminal.keep", func() error { _, e := client.Terminals.Keep(ctx, "t-parent", true); return e }},
		{"terminal.label", func() error { _, e := client.Terminals.Label(ctx, "t-parent", map[string]string{"k": "v"}); return e }},
		{"terminal.read", func() error { _, e := client.Terminals.Read(ctx, "t-parent", nil); return e }},
		{"terminal.send", func() error { _, e := client.Terminals.Send(ctx, "t-parent", "hi", nil); return e }},
		{"terminal.wait", func() error { _, e := client.Terminals.Wait(ctx, &herdrcore.WaitOptions{Terminal: &parent}); return e }},
		{"terminal.keys", func() error { _, e := client.Terminals.Keys(ctx, "t-parent", []string{"enter"}, nil); return e }},
		{"terminal.interrupt", func() error { _, e := client.Terminals.Interrupt(ctx, "t-parent", nil); return e }},
	}
	for _, tc := range methods {
		srv.SetError(tc.method, herdrcore.KindUnavailable, "injected "+tc.method)
		if err := tc.call(); !errors.Is(err, herdrcore.ErrUnavailable) {
			t.Fatalf("%s injected error = %v, want ErrUnavailable", tc.method, err)
		}
		srv.SetError(tc.method, "", "")
	}

	// Subscribe with Terminal, ChildrenOf, and Labels filters on a dedicated server
	// (each herdrcoretest.Server serves one in-memory connection).
	srvFilter := herdrcoretest.NewServer(t,
		herdrcoretest.WithTerminals(
			herdrcore.Terminal{
				Address:   "t-parent",
				State:     herdrcore.TerminalStateLive,
				Screen:    herdrcore.ScreenExact,
				CreatedMS: 1000,
				Labels:    map[string]string{"role": "parent"},
			},
			herdrcore.Terminal{
				Address:   "t-child",
				Parent:    &parent,
				State:     herdrcore.TerminalStateLive,
				Screen:    herdrcore.ScreenExact,
				CreatedMS: 1000,
				Labels:    map[string]string{"role": "child"},
			},
		),
	)
	clientFilter, filterClientErr := srvFilter.Client(t)
	if filterClientErr != nil {
		t.Fatalf("srvFilter.Client() error = %v", filterClientErr)
	}
	childAddr := "t-child"
	for ev, err := range clientFilter.Events.Subscribe(ctx, herdrcore.SubscribeParams{
		Terminal:   &childAddr,
		ChildrenOf: &parent,
		Labels:     map[string]string{"role": "child"},
	}) {
		if err != nil {
			t.Fatalf("Subscribe(filtered) error = %v", err)
		}
		if ev.Kind == herdrcore.EventKindSnapshot {
			if len(ev.Snapshot.Terminals) != 1 || ev.Snapshot.Terminals[0].Address != "t-child" {
				t.Fatalf("filtered snapshot = %+v, want only t-child", ev.Snapshot.Terminals)
			}
			break
		}
	}

	srvSub := herdrcoretest.NewServer(t)
	clientSub, subClientErr := srvSub.Client(t)
	if subClientErr != nil {
		t.Fatalf("srvSub.Client() error = %v", subClientErr)
	}
	srvSub.SetError("events.subscribe", herdrcore.KindUnavailable, "injected events.subscribe")
	var subErr error
	for _, e := range clientSub.Events.Subscribe(ctx, herdrcore.SubscribeParams{}) {
		subErr = e
		break
	}
	if !errors.Is(subErr, herdrcore.ErrUnavailable) {
		t.Fatalf("events.subscribe injected error = %v, want ErrUnavailable", subErr)
	}
}
