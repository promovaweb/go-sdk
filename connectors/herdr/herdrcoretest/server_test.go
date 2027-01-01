package herdrcoretest_test

import (
	"context"
	"errors"
	"testing"
	"time"

	herdrcore "github.com/promovaweb/go-sdk/connectors/herdr"
	"github.com/promovaweb/go-sdk/connectors/herdr/herdrcoretest"
)

// TestServerLifecycle verifies that herdrcoretest.Server simulates all 18
// methods in memory without touching real sockets or processes.
func TestServerLifecycle(t *testing.T) {
	t.Parallel()

	seedName := "seeded"
	srv := herdrcoretest.NewServer(t,
		herdrcoretest.WithVersion("0.1.23-custom"),
		herdrcoretest.WithGeneration(herdrcore.ProtocolGeneration),
		herdrcoretest.WithTemplates(herdrcore.TemplateInfo{
			Name:        "reviewer",
			Description: "Read-only code reviewer",
			Command:     "claude",
		}),
		herdrcoretest.WithTerminals(herdrcore.Terminal{
			Address:   "t99",
			Name:      &seedName,
			State:     herdrcore.TerminalStateLive,
			Screen:    herdrcore.ScreenExact,
			CreatedMS: 1000,
			Labels:    map[string]string{"role": "seed"},
			Status:    &herdrcore.Status{State: herdrcore.StatusIdle},
		}),
	)
	client, err := srv.Client(t)
	if err != nil {
		t.Fatalf("srv.Client() error = %v", err)
	}

	ctx := context.Background()

	if _, discoverErr := client.Discover(ctx); discoverErr != nil {
		t.Fatalf("Discover() error = %v", discoverErr)
	}

	status, err := client.Server.Status(ctx)
	if err != nil || status.Version != "0.1.23-custom" {
		t.Fatalf("Server.Status() = %+v, %v", status, err)
	}

	templates, err := client.Templates.List(ctx)
	if err != nil || len(templates.Templates) != 1 {
		t.Fatalf("Templates.List() = %+v, %v", templates, err)
	}

	name := "worker"
	waitTrue := true
	runRes, err := client.Terminals.Run(ctx, &herdrcore.RunOptions{
		Name:   &name,
		Argv:   []string{"sh"},
		Labels: map[string]string{"role": "test"},
		Wait:   &waitTrue,
	})
	if err != nil || runRes.Wait == nil {
		t.Fatalf("Terminals.Run() = %+v, %v", runRes, err)
	}

	// Duplicate live name returns ErrNameTaken.
	if _, dupErr := client.Terminals.Run(ctx, &herdrcore.RunOptions{Name: &name}); !errors.Is(dupErr, herdrcore.ErrNameTaken) {
		t.Fatalf("duplicate Run() error = %v, want ErrNameTaken", dupErr)
	}

	allTrue := true
	listRes, err := client.Terminals.List(ctx, &herdrcore.ListOptions{
		All:    &allTrue,
		Labels: map[string]string{"role": "test"},
	})
	if err != nil || len(listRes.Terminals) != 1 {
		t.Fatalf("Terminals.List() = %+v, %v", listRes, err)
	}

	gotByName, err := client.Terminals.Get(ctx, "worker", nil)
	if err != nil || gotByName.Address != runRes.Address {
		t.Fatalf("Terminals.Get(by name) = %+v, %v", gotByName, err)
	}

	if _, keepErr := client.Terminals.Keep(ctx, runRes.Address, true); keepErr != nil {
		t.Fatalf("Keep() error = %v", keepErr)
	}
	if _, labelErr := client.Terminals.Label(ctx, runRes.Address, map[string]string{"k": "v", "role": ""}); labelErr != nil {
		t.Fatalf("Label() error = %v", labelErr)
	}

	srv.SetScreen(runRes.Address, "ready\n")
	lines := uint64(10)
	readRes, err := client.Terminals.Read(ctx, runRes.Address, &herdrcore.ReadOptions{Lines: &lines})
	if err != nil || readRes.Text != "ready\n" || readRes.How != herdrcore.ReadHowHistory {
		t.Fatalf("Terminals.Read() = %+v, %v", readRes, err)
	}

	if _, sendErr := client.Terminals.Send(ctx, runRes.Address, "echo hi", &herdrcore.SendOptions{Wait: &waitTrue}); sendErr != nil {
		t.Fatalf("Terminals.Send() error = %v", sendErr)
	}
	if got := srv.SentTexts(runRes.Address); len(got) != 1 || got[0] != "echo hi" {
		t.Fatalf("SentTexts() = %v, want [echo hi]", got)
	}
	if got := srv.SentTexts("nonexistent"); got != nil {
		t.Fatalf("SentTexts(nonexistent) = %v, want nil", got)
	}

	outStr := "ready"
	addr := runRes.Address
	waitRes, err := client.Terminals.Wait(ctx, &herdrcore.WaitOptions{Terminal: &addr, Output: &outStr})
	if err != nil || waitRes.Reason != herdrcore.WaitReasonOutput {
		t.Fatalf("Terminals.Wait(output) = %+v, %v", waitRes, err)
	}
	childrenAll := herdrcore.ChildrenAll
	if _, waitChildErr := client.Terminals.Wait(ctx, &herdrcore.WaitOptions{Children: &childrenAll}); waitChildErr != nil {
		t.Fatalf("Terminals.Wait(children) error = %v", waitChildErr)
	}
	if _, waitNoTargetErr := client.Terminals.Wait(ctx, nil); !errors.Is(waitNoTargetErr, herdrcore.ErrNeedsTarget) {
		t.Fatalf("Terminals.Wait(nil) error = %v, want ErrNeedsTarget", waitNoTargetErr)
	}

	if _, keysErr := client.Terminals.Keys(ctx, runRes.Address, []string{"enter"}, nil); keysErr != nil {
		t.Fatalf("Terminals.Keys() error = %v", keysErr)
	}
	if _, intErr := client.Terminals.Interrupt(ctx, "t99", nil); intErr != nil {
		t.Fatalf("Terminals.Interrupt() error = %v", intErr)
	}

	if _, rmLiveErr := client.Terminals.Remove(ctx, runRes.Address, nil); !errors.Is(rmLiveErr, herdrcore.ErrLive) {
		t.Fatalf("Remove live error = %v, want ErrLive", rmLiveErr)
	}

	if _, killErr := client.Terminals.Kill(ctx, runRes.Address, nil); killErr != nil {
		t.Fatalf("Kill() error = %v", killErr)
	}

	rmRes, err := client.Terminals.Remove(ctx, runRes.Address, nil)
	if err != nil || rmRes.Removed != runRes.Address {
		t.Fatalf("Remove() = %+v, %v", rmRes, err)
	}

	if _, restartErr := client.Server.Restart(ctx, nil); restartErr != nil {
		t.Fatalf("Server.Restart() error = %v", restartErr)
	}
	if _, stopErr := client.Server.Stop(ctx); stopErr != nil {
		t.Fatalf("Server.Stop() error = %v", stopErr)
	}
	if len(srv.Calls()) == 0 {
		t.Fatalf("Calls() should not be empty")
	}
}

// TestServerFaultInjection verifies SetError, HoldMethod, DropOn, and WithMethods.
func TestServerFaultInjection(t *testing.T) {
	t.Parallel()

	srv := herdrcoretest.NewServer(t,
		herdrcoretest.WithMethods("hello", "server.status", "terminal.get"),
	)
	client, err := srv.Client(t)
	if err != nil {
		t.Fatalf("srv.Client() error = %v", err)
	}

	ctx := context.Background()
	srv.SetError("terminal.get", herdrcore.KindInvalidParams, "bad arg")
	if _, getErr := client.Terminals.Get(ctx, "t1", nil); !errors.Is(getErr, herdrcore.ErrInvalidParams) {
		t.Fatalf("injected ErrInvalidParams = %v", getErr)
	}
	srv.SetError("terminal.get", herdrcore.KindInternal, "boom")
	if _, getErr := client.Terminals.Get(ctx, "t1", nil); !errors.Is(getErr, herdrcore.ErrInternal) {
		t.Fatalf("injected ErrInternal = %v", getErr)
	}
	srv.SetError("terminal.get", "", "")
	if _, getErr := client.Terminals.Get(ctx, "t1", nil); !errors.Is(getErr, herdrcore.ErrNotFound) {
		t.Fatalf("cleared error = %v, want ErrNotFound", getErr)
	}

	release := srv.HoldMethod("server.status")
	done := make(chan error, 1)
	go func() {
		_, stErr := client.Server.Status(ctx)
		done <- stErr
	}()
	release()
	select {
	case stErr := <-done:
		if stErr != nil {
			t.Fatalf("held Server.Status() error = %v", stErr)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for released Server.Status()")
	}

	srv.DropOn("server.status")
	if _, dropErr := client.Server.Status(ctx); !errors.Is(dropErr, herdrcore.ErrConnectionLost) {
		t.Fatalf("DropOn error = %v, want ErrConnectionLost", dropErr)
	}
}

// TestServerFilesDocumentsMachinesAndPut verifies the fake core's in-memory
// file.*, doc.* (including version conflict), machine.*, machine.exec, and
// terminal.put handlers.
func TestServerFilesDocumentsMachinesAndPut(t *testing.T) {
	t.Parallel()

	srv := herdrcoretest.NewServer(t,
		herdrcoretest.WithFiles(map[string][]byte{
			"/app/notes.txt": []byte("alpha\nbeta\n"),
		}),
		herdrcoretest.WithMachines(herdrcore.MachineView{
			Name:    "seed",
			Target:  "seed.example",
			ID:      "m-seed",
			Host:    "seed",
			Version: "0.1.23",
			State:   herdrcore.MachineConnected,
		}),
	)
	client, err := srv.Client(t)
	if err != nil {
		t.Fatalf("srv.Client() error = %v", err)
	}
	ctx := context.Background()

	// Files: Read, Edit, Write, and FileBytes inspection.
	readRes, err := client.Files.Read(ctx, "/app/notes.txt", nil)
	if err != nil || readRes.Lines != 2 {
		t.Fatalf("Files.Read() = %+v, %v", readRes, err)
	}
	if _, editErr := client.Files.Edit(ctx, "/app/notes.txt", []herdrcore.FileEdit{{Old: "beta", New: "gamma"}}, nil); editErr != nil {
		t.Fatalf("Files.Edit() error = %v", editErr)
	}
	if got, ok := srv.FileBytes("/app/notes.txt"); !ok || string(got) != "alpha\ngamma\n" {
		t.Fatalf("FileBytes() = %q, %v", string(got), ok)
	}
	if _, writeErr := client.Files.Write(ctx, "/app/bin.dat", []byte{0xff, 0x00}, nil); writeErr != nil {
		t.Fatalf("Files.Write() error = %v", writeErr)
	}
	if _, binReadErr := client.Files.Read(ctx, "/app/bin.dat", nil); !errors.Is(binReadErr, herdrcore.ErrNotText) {
		t.Fatalf("Files.Read(binary) error = %v, want ErrNotText", binReadErr)
	}

	// Documents: Get, Set, optimistic version conflict.
	doc0, err := client.Documents.Get(ctx, "state", nil)
	if err != nil || doc0.Version != 0 || doc0.Exists() {
		t.Fatalf("Documents.Get(0) = %+v, %v", doc0, err)
	}
	set1, err := client.Documents.Set(ctx, "state", map[string]string{"ok": "yes"}, 0, nil)
	if err != nil || set1.Version != 1 {
		t.Fatalf("Documents.Set(0->1) = %+v, %v", set1, err)
	}
	if _, conflictErr := client.Documents.Set(ctx, "state", map[string]string{"ok": "stale"}, 0, nil); !errors.Is(conflictErr, herdrcore.ErrConflict) {
		t.Fatalf("Documents.Set(stale) error = %v, want ErrConflict", conflictErr)
	}

	// Machines: Add, List, Connect, Rename, Remove, and Exec.
	target := "deploy@vps.staycloud.example"
	alias := "vps"
	if _, addErr := client.Machines.Add(ctx, &herdrcore.MachineAddOptions{Target: &target, Name: &alias}); addErr != nil {
		t.Fatalf("Machines.Add() error = %v", addErr)
	}
	listRes, err := client.Machines.List(ctx)
	if err != nil || len(listRes.Machines) != 2 {
		t.Fatalf("Machines.List() = %+v, %v", listRes, err)
	}
	if _, connErr := client.Machines.Connect(ctx, "vps"); connErr != nil {
		t.Fatalf("Machines.Connect() error = %v", connErr)
	}
	if _, renErr := client.Machines.Rename(ctx, "vps", "prod"); renErr != nil {
		t.Fatalf("Machines.Rename() error = %v", renErr)
	}
	if _, rmErr := client.Machines.Remove(ctx, "prod"); rmErr != nil {
		t.Fatalf("Machines.Remove() error = %v", rmErr)
	}

	srv.SetExecHandler(func(argv []string, input []byte) (herdrcore.ExecResult, error) {
		code := int32(0)
		return herdrcore.ExecResult{Code: &code, Stdout: input, Stderr: []byte{}, MS: 5}, nil
	})
	execRes, err := client.Machines.Exec(ctx, []string{"cat"}, &herdrcore.ExecOptions{Input: []byte("ping")})
	if err != nil || string(execRes.Stdout) != "ping" {
		t.Fatalf("Machines.Exec() = %+v, %v", execRes, err)
	}

	// terminal.put on a live terminal.
	runRes, err := client.Terminals.Run(ctx, &herdrcore.RunOptions{Argv: []string{"sh"}})
	if err != nil {
		t.Fatalf("Terminals.Run() error = %v", err)
	}
	putRes, err := client.Terminals.Put(ctx, runRes.Address, "img.png", []byte("PNG"))
	if err != nil || putRes.Bytes != 3 {
		t.Fatalf("Terminals.Put() = %+v, %v", putRes, err)
	}
	if got := srv.PutFiles(runRes.Address); string(got["img.png"]) != "PNG" {
		t.Fatalf("PutFiles() = %v", got)
	}

	// terminal.put_* on plain herdrcoretest server returns ErrNeedsFramed.
	if _, upErr := client.Terminals.OpenUpload(ctx, runRes.Address, "big.bin", 4, nil); !errors.Is(upErr, herdrcore.ErrNeedsFramed) {
		t.Fatalf("OpenUpload() on plain herdrcoretest = %v, want ErrNeedsFramed", upErr)
	}

	// Default exec handler (when nil) returns zero exit code.
	srv.SetExecHandler(nil)
	defExec, err := client.Machines.Exec(ctx, []string{"true"}, nil)
	if err != nil || defExec.Code == nil || *defExec.Code != 0 {
		t.Fatalf("Machines.Exec(default) = %+v, %v", defExec, err)
	}

	// Terminal Send with IfIdle (mismatch on newly started terminal), Force, and Keys.
	if _, sendErr := client.Terminals.Send(ctx, runRes.Address, "hello", &herdrcore.SendOptions{
		If: new(herdrcore.IfIdle),
	}); !errors.Is(sendErr, herdrcore.ErrStatusMismatch) {
		t.Fatalf("Terminals.Send(IfIdle) error = %v, want ErrStatusMismatch", sendErr)
	}
	if _, sendErr := client.Terminals.Send(ctx, runRes.Address, "forced", &herdrcore.SendOptions{
		Force: new(true),
	}); sendErr != nil {
		t.Fatalf("Terminals.Send(Force) error = %v", sendErr)
	}
	if _, keysErr := client.Terminals.Keys(ctx, runRes.Address, []string{"enter"}, nil); keysErr != nil {
		t.Fatalf("Terminals.Keys() error = %v", keysErr)
	}

	// Additional error branches on files, documents, and machines.
	if _, fErr := client.Files.Read(ctx, "/app/missing.txt", nil); !errors.Is(fErr, herdrcore.ErrNotFound) {
		t.Fatalf("Files.Read(missing) = %v, want ErrNotFound", fErr)
	}
	if _, fErr := client.Files.Edit(ctx, "/app/notes.txt", []herdrcore.FileEdit{{Old: "nope", New: "x"}}, nil); !errors.Is(fErr, herdrcore.ErrEditFailed) {
		t.Fatalf("Files.Edit(not found) = %v, want ErrEditFailed", fErr)
	}
	if _, dErr := client.Documents.Set(ctx, "state", nil, set1.Version, nil); dErr != nil {
		t.Fatalf("Documents.Set(delete) error = %v", dErr)
	}
	if _, mErr := client.Machines.Connect(ctx, "unknown-box"); !errors.Is(mErr, herdrcore.ErrMachineUnknown) {
		t.Fatalf("Machines.Connect(unknown) = %v, want ErrMachineUnknown", mErr)
	}
	if _, mErr := client.Machines.Rename(ctx, "unknown-box", "x"); !errors.Is(mErr, herdrcore.ErrMachineUnknown) {
		t.Fatalf("Machines.Rename(unknown) = %v, want ErrMachineUnknown", mErr)
	}
	if _, mErr := client.Machines.Remove(ctx, "unknown-box"); !errors.Is(mErr, herdrcore.ErrMachineUnknown) {
		t.Fatalf("Machines.Remove(unknown) = %v, want ErrMachineUnknown", mErr)
	}
}

// TestServerExhaustiveBranches covers remaining fake-server edge cases for
// files, documents, machines, terminals, hello errors, and invalid options.
func TestServerExhaustiveBranches(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	srv := herdrcoretest.NewServer(t,
		herdrcoretest.WithTemplates(herdrcore.TemplateInfo{Name: "dev", Command: "sh"}),
		herdrcoretest.WithFiles(map[string][]byte{
			"/app/lines.txt": []byte("l1\nl2\nl3\n"),
			"/app/bin.raw":   {0xff, 0x00, 0xfe},
		}),
		herdrcoretest.WithMachines(
			herdrcore.MachineView{Name: "m1", Target: "m1", State: herdrcore.MachineConnected},
			herdrcore.MachineView{Name: "m2", Target: "m2", State: herdrcore.MachineConnected},
		),
	)

	// Invalid client option surfaces error from srv.Client.
	if _, cErr := srv.Client(t, herdrcore.WithTimeout(-time.Second)); cErr == nil {
		t.Fatal("srv.Client(invalid option) should fail")
	}
	if _, ok := srv.FileBytes("/does-not-exist"); ok {
		t.Fatal("FileBytes(missing) should return false")
	}
	if got := srv.PutFiles("missing"); got != nil {
		t.Fatalf("PutFiles(missing) = %v, want nil", got)
	}

	c, err := srv.Client(t)
	if err != nil {
		t.Fatalf("srv.Client() error = %v", err)
	}

	// File.Read with Offset/Limit and Offset past EOF.
	r1, err := c.Files.Read(ctx, "/app/lines.txt", &herdrcore.FileReadOptions{
		Offset: new(uint64(2)),
		Limit:  new(uint64(1)),
	})
	if err != nil || r1.Text != "l2\n" || r1.First != 2 || r1.Last != 2 {
		t.Fatalf("Files.Read(2,1) = %+v, %v", r1, err)
	}
	r2, err := c.Files.Read(ctx, "/app/lines.txt", &herdrcore.FileReadOptions{Offset: new(uint64(99))})
	if err != nil || r2.Text != "" || r2.Last != 0 {
		t.Fatalf("Files.Read(99) = %+v, %v", r2, err)
	}

	// File.Edit on missing and binary files.
	if _, eErr := c.Files.Edit(ctx, "/app/nope.txt", []herdrcore.FileEdit{{Old: "a", New: "b"}}, nil); !errors.Is(eErr, herdrcore.ErrNotFound) {
		t.Fatalf("Files.Edit(missing) = %v, want ErrNotFound", eErr)
	}
	if _, eErr := c.Files.Edit(ctx, "/app/bin.raw", []herdrcore.FileEdit{{Old: "a", New: "b"}}, nil); !errors.Is(eErr, herdrcore.ErrNotText) {
		t.Fatalf("Files.Edit(binary) = %v, want ErrNotText", eErr)
	}

	// Documents.Set then Documents.Get returns stored value.
	if _, dErr := c.Documents.Set(ctx, "cfg", map[string]int{"n": 7}, 0, nil); dErr != nil {
		t.Fatalf("Documents.Set() error = %v", dErr)
	}
	if gotDoc, dErr := c.Documents.Get(ctx, "cfg", nil); dErr != nil || !gotDoc.Exists() || gotDoc.Version != 1 {
		t.Fatalf("Documents.Get(cfg) = %+v, %v", gotDoc, dErr)
	}

	// Machines.Add with Via, duplicate name, and Rename conflict.
	if added, mErr := c.Machines.Add(ctx, &herdrcore.MachineAddOptions{Via: new("custom-cmd"), Name: new("via1")}); mErr != nil || !added.Via {
		t.Fatalf("Machines.Add(via) = %+v, %v", added, mErr)
	}
	if _, mErr := c.Machines.Add(ctx, &herdrcore.MachineAddOptions{Target: new("m1"), Name: new("m1")}); !errors.Is(mErr, herdrcore.ErrNameTaken) {
		t.Fatalf("Machines.Add(dup) = %v, want ErrNameTaken", mErr)
	}
	if _, mErr := c.Machines.Rename(ctx, "m1", "m2"); !errors.Is(mErr, herdrcore.ErrNameTaken) {
		t.Fatalf("Machines.Rename(taken) = %v, want ErrNameTaken", mErr)
	}

	// Terminal.Run with Line, Template, duplicate Name, and Put on missing/finished.
	if _, rErr := c.Terminals.Run(ctx, &herdrcore.RunOptions{Line: new("echo hi"), Name: new("dup")}); rErr != nil {
		t.Fatalf("Terminals.Run(line) error = %v", rErr)
	}
	if _, rErr := c.Terminals.Run(ctx, &herdrcore.RunOptions{}); rErr != nil {
		t.Fatalf("Terminals.Run(default shell) error = %v", rErr)
	}
	if _, rErr := c.Terminals.Run(ctx, &herdrcore.RunOptions{Name: new("dup")}); !errors.Is(rErr, herdrcore.ErrNameTaken) {
		t.Fatalf("Terminals.Run(dup name) = %v, want ErrNameTaken", rErr)
	}
	if _, pErr := c.Terminals.Put(ctx, "no-such-term", "a.txt", []byte("x")); !errors.Is(pErr, herdrcore.ErrNotFound) {
		t.Fatalf("Terminals.Put(missing) = %v, want ErrNotFound", pErr)
	}
	if _, kErr := c.Terminals.Kill(ctx, "dup", nil); kErr != nil {
		t.Fatalf("Terminals.Kill(dup) error = %v", kErr)
	}
	if _, pErr := c.Terminals.Put(ctx, "dup", "a.txt", []byte("x")); !errors.Is(pErr, herdrcore.ErrFinished) {
		t.Fatalf("Terminals.Put(finished) = %v, want ErrFinished", pErr)
	}

	// Injected errors on hello and new methods.
	srvErr := herdrcoretest.NewServer(t)
	srvErr.SetError("hello", herdrcore.KindUnavailable, "down")
	cErr, err := srvErr.Client(t)
	if err != nil {
		t.Fatalf("srvErr.Client() error = %v", err)
	}
	if hErr := cErr.Connect(ctx); !errors.Is(hErr, herdrcore.ErrUnavailable) {
		t.Fatalf("Connect(hello err) = %v, want ErrUnavailable", hErr)
	}

	// Wrong generation in hello request.
	srvGen := herdrcoretest.NewServer(t, herdrcoretest.WithGeneration(2))
	cGen, err := srvGen.Client(t, herdrcore.WithAutoHello(false))
	if err != nil {
		t.Fatalf("srvGen.Client() error = %v", err)
	}
	if _, hErr := cGen.Hello(ctx, &herdrcore.HelloOptions{Generation: new(uint32(1))}); !errors.Is(hErr, herdrcore.ErrUnsupportedGeneration) {
		t.Fatalf("Hello(wrong gen) = %v, want ErrUnsupportedGeneration", hErr)
	}

	// Custom exec handler returning an error surfaces as RPC error.
	srv.SetExecHandler(func([]string, []byte) (herdrcore.ExecResult, error) {
		return herdrcore.ExecResult{}, errors.New("exec boom")
	})
	if _, eErr := c.Machines.Exec(ctx, []string{"false"}, nil); eErr == nil {
		t.Fatal("Machines.Exec(handler err) should fail")
	}
	srv.SetExecHandler(nil)
}

// TestServerEventsSubscribe verifies fake events.subscribe snapshot filtering
// and EmitEvent notifications.
func TestServerEventsSubscribe(t *testing.T) {
	t.Parallel()

	srv := herdrcoretest.NewServer(t, herdrcoretest.WithTerminals(herdrcore.Terminal{
		Address:   "t1",
		Labels:    map[string]string{"role": "worker"},
		Argv:      []string{"sh"},
		Cwd:       "/work",
		State:     herdrcore.TerminalStateLive,
		CreatedMS: 1000,
		Screen:    herdrcore.ScreenExact,
		Cols:      80,
		Rows:      24,
	}))
	client, err := srv.Client(t)
	if err != nil {
		t.Fatalf("srv.Client() error = %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var events []herdrcore.Event
	for ev, subErr := range client.Events.Subscribe(ctx, herdrcore.SubscribeParams{
		Labels: map[string]string{"role": "worker"},
	}) {
		if subErr != nil {
			t.Fatalf("Events.Subscribe() error = %v", subErr)
		}
		events = append(events, ev)
		if len(events) == 1 {
			srv.EmitEvent(herdrcore.EventTypeTitle, "t1", map[string]any{"title": "updated"})
		} else {
			break
		}
	}
	if len(events) != 2 || events[0].Kind != herdrcore.EventKindSnapshot || len(events[0].Snapshot.Terminals) != 1 {
		t.Fatalf("events[0] = %+v, want snapshot with 1 terminal", events)
	}
	if events[1].Type != herdrcore.EventTypeTitle || events[1].Title == nil || events[1].Title.Title != "updated" {
		t.Fatalf("events[1] = %+v, want title updated", events[1])
	}
}
