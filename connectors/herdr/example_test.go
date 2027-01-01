package herdrcore_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"time"

	herdrcore "github.com/promovaweb/go-sdk/connectors/herdr"
)

// ExampleNewClient_socket demonstrates configuring a Client for a local Unix
// socket without starting a stopped core.
func ExampleNewClient_socket() {
	client, err := herdrcore.NewClient(
		herdrcore.WithSession("default"),
		herdrcore.WithTimeout(15*time.Second),
	)
	if err != nil {
		panic(err)
	}
	defer func() { _ = client.Close() }()
	fmt.Println("configured")
	// Output: configured
}

// ExampleNewClient_ssh demonstrates configuring a Client to connect to a
// remote herdr-core over SSH (`ssh host hc connect`) with separate arguments.
func ExampleNewClient_ssh() {
	client, err := herdrcore.NewClient(
		herdrcore.WithSSH("deploy@vps.staycloud.example",
			herdrcore.WithSSHPort(2222),
			herdrcore.WithSSHSession("prod"),
		),
	)
	if err != nil {
		panic(err)
	}
	defer func() { _ = client.Close() }()
	fmt.Println("ssh configured")
	// Output: ssh configured
}

// ExampleClient_Connect_errorHandling demonstrates checking ErrCoreNotRunning,
// ErrUnknownOutcome, and CoreError sentinels.
func ExampleClient_Connect_errorHandling() {
	client, err := herdrcore.NewClient(
		herdrcore.WithDialFunc(func(_ context.Context) (net.Conn, error) {
			return nil, herdrcore.ErrCoreNotRunning
		}),
	)
	if err != nil {
		panic(err)
	}
	defer func() { _ = client.Close() }()

	err = client.Connect(context.Background())
	fmt.Println(errors.Is(err, herdrcore.ErrCoreNotRunning))
	// Output: true
}

// ExampleFilesService demonstrates reading, writing, and editing files through
// Client.Files.
func ExampleFilesService() {
	client, err := herdrcore.NewClientFromEnv()
	if err != nil {
		return
	}
	defer func() { _ = client.Close() }()

	ctx := context.Background()
	if _, wErr := client.Files.Write(ctx, "/srv/app/config.toml", []byte("debug = false\n"), nil); wErr != nil {
		return
	}
	if _, eErr := client.Files.Edit(ctx, "/srv/app/config.toml", []herdrcore.FileEdit{
		{Old: "debug = false", New: "debug = true"},
	}, nil); eErr != nil {
		return
	}
	res, err := client.Files.Read(ctx, "/srv/app/config.toml", &herdrcore.FileReadOptions{
		Offset: new(uint64(1)),
		Limit:  new(uint64(50)),
	})
	if err != nil {
		return
	}
	fmt.Println(res.First, res.Last, res.Lines)
}

// ExampleDocumentsService demonstrates reading and updating a versioned JSON
// document with optimistic concurrency control.
func ExampleDocumentsService() {
	client, err := herdrcore.NewClientFromEnv()
	if err != nil {
		return
	}
	defer func() { _ = client.Close() }()

	ctx := context.Background()
	doc, err := client.Documents.Get(ctx, "deploy-state", nil)
	if err != nil {
		return
	}
	res, err := client.Documents.Set(ctx, "deploy-state", map[string]string{"phase": "ok"}, doc.Version, nil)
	if err != nil {
		var conflict *herdrcore.DocConflictError
		if errors.As(err, &conflict) {
			fmt.Println("conflict on version", conflict.ExpectedVersion)
		}
		return
	}
	fmt.Println(res.Version)
}

// ExampleTerminalsService_Put demonstrates uploading a single file alongside a
// terminal and streaming a larger file with PutReader over a framed session.
func ExampleTerminalsService_Put() {
	client, err := herdrcore.NewClientFromEnv()
	if err != nil {
		return
	}
	defer func() { _ = client.Close() }()

	ctx := context.Background()
	if res, err := client.Terminals.Put(ctx, "t1", "notes.txt", []byte("hello\n")); err == nil {
		fmt.Println(res.Path, res.Bytes)
	}

	body := bytes.NewReader([]byte("streamed payload"))
	if res, err := client.Terminals.PutReader(ctx, "t1", "payload.bin", body, &herdrcore.PutReaderOptions{
		Size: new(uint64(body.Len())),
	}); err == nil {
		fmt.Println(res.Path, res.Bytes)
	}
}

// ExampleTerminalsService_OpenUpload demonstrates manual chunked upload over a
// dedicated framed connection.
func ExampleTerminalsService_OpenUpload() {
	client, err := herdrcore.NewClientFromEnv()
	if err != nil {
		return
	}
	defer func() { _ = client.Close() }()

	ctx := context.Background()
	payload := []byte("chunked bytes")
	up, err := client.Terminals.OpenUpload(ctx, "t1", "archive.bin", uint64(len(payload)), nil)
	if err != nil {
		return
	}
	defer func() { _ = up.Close() }()

	if _, err := up.WriteChunk(ctx, payload); err != nil {
		_ = up.Abort(context.Background())
		return
	}
	if res, err := up.Finish(ctx); err == nil {
		fmt.Println(res.Path, res.Bytes)
	}
}

// ExampleMachinesService demonstrates direct execution with separate argv and
// managing remote machines.
func ExampleMachinesService() {
	client, err := herdrcore.NewClientFromEnv()
	if err != nil {
		return
	}
	defer func() { _ = client.Close() }()

	ctx := context.Background()
	timeout := 30 * time.Second
	execRes, err := client.Machines.Exec(ctx, []string{"uname", "-a"}, &herdrcore.ExecOptions{
		Timeout: &timeout,
	})
	if err == nil {
		fmt.Println(execRes.Code, len(execRes.Stdout))
	}

	if _, err := client.Machines.Add(ctx, &herdrcore.MachineAddOptions{
		Target: new("deploy@vps.staycloud.example"),
		Name:   new("vps-prod"),
	}); err != nil {
		return
	}
	_, _ = client.Machines.List(ctx)
	_, _ = client.Machines.Connect(ctx, "vps-prod")
	_, _ = client.Machines.Rename(ctx, "vps-prod", "vps-sp")
	_, _ = client.Machines.Remove(ctx, "vps-sp")
}

// ExampleEventsService_Subscribe demonstrates consuming live herdr-core events.
func ExampleEventsService_Subscribe() {
	client, err := herdrcore.NewClientFromEnv()
	if err != nil {
		return
	}
	defer func() { _ = client.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	for ev, err := range client.Events.Subscribe(ctx, herdrcore.SubscribeParams{}) {
		if err != nil {
			return
		}
		fmt.Println(ev.Kind, ev.Seq, ev.Type)
	}
}
