package herdrcore

import (
	"context"
	"errors"
	"net"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/herdr/internal/rpctest"
)

// newMachinesTestEnv creates an in-memory rpctest server and MachinesService.
func newMachinesTestEnv(t *testing.T) (*rpctest.Server, *MachinesService) {
	t.Helper()
	srv := rpctest.NewMemoryServer(t, rpctest.AllowUnexpected())
	srv.HandleResult("hello", map[string]any{
		"generation": 1,
		"version":    "0.1.23",
		"core":       map[string]any{"id": "c1", "name": "box"},
		"framed":     false,
		"methods":    []string{"hello", "machine.add", "machine.list", "machine.connect", "machine.rename", "machine.rm"},
		"features":   []string{},
	})
	c, err := NewClient(WithDialFunc(func(context.Context) (net.Conn, error) {
		return srv.ClientConn(), nil
	}))
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return srv, c.Machines
}

// TestMachinesCRUD verifies machine.add, list, connect, rename, rm, validation,
// error kinds, and unknown outcome on drop.
func TestMachinesCRUD(t *testing.T) {
	t.Parallel()

	srv, machines := newMachinesTestEnv(t)
	ctx := context.Background()

	// machine.add
	srv.HandleResult("machine.add", map[string]any{
		"name":    "vps",
		"target":  "deploy@vps.staycloud.example",
		"id":      "remote-1",
		"host":    "vps-host",
		"version": "0.1.23",
	})
	target := "deploy@vps.staycloud.example"
	name := "vps"
	added, err := machines.Add(ctx, &MachineAddOptions{Target: &target, Name: &name})
	if err != nil || added.Name != "vps" || added.ID != "remote-1" {
		t.Fatalf("Add() = %+v, %v", added, err)
	}

	// Validation: missing target/via, via without name.
	if _, addNilErr := machines.Add(ctx, nil); !errors.Is(addNilErr, ErrInvalidParams) {
		t.Fatalf("Add(nil) error = %v, want ErrInvalidParams", addNilErr)
	}
	via := "wsl.exe -d Ubuntu -e sh -c"
	if _, addViaErr := machines.Add(ctx, &MachineAddOptions{Via: &via}); !errors.Is(addViaErr, ErrInvalidParams) {
		t.Fatalf("Add(via without name) error = %v, want ErrInvalidParams", addViaErr)
	}

	// machine.list
	srv.HandleResult("machine.list", map[string]any{
		"machines": []any{
			map[string]any{
				"name":    "vps",
				"target":  target,
				"id":      "remote-1",
				"host":    "vps-host",
				"version": "0.1.23",
				"state":   "connected",
			},
		},
	})
	listRes, err := machines.List(ctx)
	if err != nil || len(listRes.Machines) != 1 || listRes.Machines[0].State != MachineConnected {
		t.Fatalf("List() = %+v, %v", listRes, err)
	}

	// machine.connect
	srv.HandleResult("machine.connect", map[string]any{
		"name":    "vps",
		"target":  target,
		"id":      "remote-1",
		"host":    "vps-host",
		"version": "0.1.23",
		"state":   "connected",
	})
	view, err := machines.Connect(ctx, "vps")
	if err != nil || view.State != MachineConnected {
		t.Fatalf("Connect() = %+v, %v", view, err)
	}
	if _, connEmptyErr := machines.Connect(ctx, ""); !errors.Is(connEmptyErr, ErrInvalidParams) {
		t.Fatalf("Connect('') error = %v, want ErrInvalidParams", connEmptyErr)
	}

	// machine.rename
	srv.HandleResult("machine.rename", map[string]any{
		"name":    "prod",
		"target":  target,
		"id":      "remote-1",
		"host":    "vps-host",
		"version": "0.1.23",
	})
	renamed, err := machines.Rename(ctx, "vps", "prod")
	if err != nil || renamed.Name != "prod" {
		t.Fatalf("Rename() = %+v, %v", renamed, err)
	}
	if _, renErr := machines.Rename(ctx, "", "prod"); !errors.Is(renErr, ErrInvalidParams) {
		t.Fatalf("Rename('', prod) error = %v, want ErrInvalidParams", renErr)
	}
	if _, renErr := machines.Rename(ctx, "vps", ""); !errors.Is(renErr, ErrInvalidParams) {
		t.Fatalf("Rename(vps, '') error = %v, want ErrInvalidParams", renErr)
	}

	// machine.rm
	srv.HandleResult("machine.rm", map[string]any{"removed": "prod"})
	rmRes, err := machines.Remove(ctx, "prod")
	if err != nil || rmRes.Removed != "prod" {
		t.Fatalf("Remove() = %+v, %v", rmRes, err)
	}
	if _, err := machines.Remove(ctx, ""); !errors.Is(err, ErrInvalidParams) {
		t.Fatalf("Remove('') error = %v, want ErrInvalidParams", err)
	}

	// Error kinds: ErrMachineUnknown, ErrHCMissing, ErrUnreachable.
	srv.HandleError("machine.connect", -32000, "unknown machine", map[string]string{"kind": "machine_unknown"})
	if _, err := machines.Connect(ctx, "missing"); !errors.Is(err, ErrMachineUnknown) {
		t.Fatalf("Connect(missing) error = %v, want ErrMachineUnknown", err)
	}

	// Drop mid-add returns ErrUnknownOutcome.
	srv.DropOnMethod("machine.add", nil)
	if _, err := machines.Add(ctx, &MachineAddOptions{Target: &target}); !errors.Is(err, ErrUnknownOutcome) {
		t.Fatalf("Add(drop) error = %v, want ErrUnknownOutcome", err)
	}
}
