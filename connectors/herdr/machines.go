package herdrcore

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

// MachinesService exposes peer machine management (`machine.*`) and direct
// non-terminal command execution (`machine.exec`).
type MachinesService struct {
	// client is the owning SDK client.
	client *Client
}

// Machine describes a registered peer machine returned by `machine.add` and
// `machine.rename`.
type Machine struct {
	// Name is the local alias for the peer machine (used in `machine/t7`).
	Name string `json:"name"`
	// Target is the SSH target or custom command used to reach the machine.
	Target string `json:"target"`
	// ID is the remote core's permanent random identifier.
	ID string `json:"id"`
	// Host is the remote core's hostname.
	Host string `json:"host"`
	// Version is the remote hc version when last seen.
	Version string `json:"version"`
	// Session is the remote hc session name, or nil for its default session.
	Session *string `json:"session,omitempty"`
	// Temporary marks a short-lived sandbox machine.
	Temporary bool `json:"temporary,omitempty"`
	// Via indicates Target is a custom command rather than an SSH target.
	Via bool `json:"via,omitempty"`
	// KeepsRunningAfterLogout reports the last observed systemd linger status.
	KeepsRunningAfterLogout *bool `json:"keeps_running_after_logout,omitempty"`
	// LogoutLingerUser is the remote account for `loginctl enable-linger`.
	LogoutLingerUser *string `json:"logout_linger_user,omitempty"`
}

// MachineAddOptions configures [MachinesService.Add] (`machine.add`).
type MachineAddOptions struct {
	// Target is the SSH destination (`vps`, `user@10.0.0.7`, `user@10.0.0.7:2222`,
	// or a Host from ~/.ssh/config). Mutually exclusive with Via.
	Target *string
	// Name is the local alias for the machine (defaults to Target's host;
	// required when Via is set).
	Name *string
	// Session selects the remote hc session (nil for default).
	Session *string
	// Temporary marks the machine as short-lived (for example a task sandbox).
	Temporary *bool
	// Via specifies a custom transport command instead of ssh (requires Name).
	Via *string
}

// machineAddRequest is the wire payload for `machine.add`.
type machineAddRequest struct {
	// Name is the optional local machine alias.
	Name *string `json:"name,omitempty"`
	// Session is the optional remote hc session.
	Session *string `json:"session,omitempty"`
	// Target is the optional SSH target.
	Target *string `json:"target,omitempty"`
	// Temporary marks a short-lived machine.
	Temporary *bool `json:"temporary,omitempty"`
	// Via is the optional custom command transport.
	Via *string `json:"via,omitempty"`
}

// MachineListResult is returned by [MachinesService.List] (`machine.list`).
type MachineListResult struct {
	// Machines lists all registered peer machines and their connection status.
	Machines []MachineView `json:"machines"`
}

// machineNameRequest is the wire payload for `machine.connect` and `machine.rm`.
type machineNameRequest struct {
	// Machine is the registered machine's local name.
	Machine string `json:"machine"`
}

// machineRenameRequest is the wire payload for `machine.rename`.
type machineRenameRequest struct {
	// Machine is the current local name.
	Machine string `json:"machine"`
	// NewName is the replacement local name.
	NewName string `json:"new_name"`
}

// Add registers a peer machine by dialing it over SSH (or a custom Via command)
// and verifying that hc responds there (`machine.add`). This call is mutating
// and is never retried automatically.
func (s *MachinesService) Add(ctx context.Context, opts *MachineAddOptions) (Machine, error) {
	if opts == nil || ((opts.Target == nil || *opts.Target == "") && (opts.Via == nil || *opts.Via == "")) {
		return Machine{}, fmt.Errorf("%w: either Target or Via must be set", ErrInvalidParams)
	}
	if opts.Via != nil && *opts.Via != "" && (opts.Name == nil || *opts.Name == "") {
		return Machine{}, fmt.Errorf("%w: Name is required when Via is set", ErrInvalidParams)
	}
	if opts.Session != nil && *opts.Session != "" {
		if err := validateSessionName(*opts.Session); err != nil {
			return Machine{}, err
		}
	}
	req := machineAddRequest{
		Name:      opts.Name,
		Session:   opts.Session,
		Target:    opts.Target,
		Temporary: opts.Temporary,
		Via:       opts.Via,
	}
	var out Machine
	if err := s.client.callWithOptions(ctx, "machine.add", req, &out, callOptions{
		mutating: true,
		validateResponse: func(_ json.RawMessage) error {
			if out.Name == "" || out.ID == "" {
				return errors.New("missing name or id in machine.add result")
			}
			return nil
		},
	}); err != nil {
		return Machine{}, err
	}
	return out, nil
}

// List returns all peer machines registered with the core (`machine.list`).
func (s *MachinesService) List(ctx context.Context) (MachineListResult, error) {
	var out MachineListResult
	if err := s.client.callWithOptions(ctx, "machine.list", struct{}{}, &out, callOptions{
		validateResponse: func(_ json.RawMessage) error {
			if out.Machines == nil {
				return errors.New("missing machines array in machine.list result")
			}
			return nil
		},
	}); err != nil {
		return MachineListResult{}, err
	}
	return out, nil
}

// Connect immediately dials a registered peer machine and reports its current
// connection state (`machine.connect`). This call is mutating and is never
// retried automatically.
func (s *MachinesService) Connect(ctx context.Context, machine string) (MachineView, error) {
	if machine == "" {
		return MachineView{}, fmt.Errorf("%w: machine name must not be empty", ErrInvalidParams)
	}
	var out MachineView
	if err := s.client.callWithOptions(ctx, "machine.connect", machineNameRequest{Machine: machine}, &out, callOptions{
		mutating: true,
		validateResponse: func(_ json.RawMessage) error {
			if out.Name == "" || out.State == "" {
				return errors.New("missing name or state in machine.connect result")
			}
			return nil
		},
	}); err != nil {
		return MachineView{}, err
	}
	return out, nil
}

// Rename changes the local alias of a registered peer machine (`machine.rename`).
// Addresses using the old name stop working. This call is mutating and is never
// retried automatically.
func (s *MachinesService) Rename(ctx context.Context, machine, newName string) (Machine, error) {
	if machine == "" {
		return Machine{}, fmt.Errorf("%w: machine name must not be empty", ErrInvalidParams)
	}
	if newName == "" {
		return Machine{}, fmt.Errorf("%w: new machine name must not be empty", ErrInvalidParams)
	}
	var out Machine
	if err := s.client.callWithOptions(ctx, "machine.rename", machineRenameRequest{
		Machine: machine,
		NewName: newName,
	}, &out, callOptions{
		mutating: true,
		validateResponse: func(_ json.RawMessage) error {
			if out.Name == "" || out.ID == "" {
				return errors.New("missing name or id in machine.rename result")
			}
			return nil
		},
	}); err != nil {
		return Machine{}, err
	}
	return out, nil
}

// Remove forgets a registered peer machine (`machine.rm`). Programs running on
// the remote machine keep running there. This call is mutating and is never
// retried automatically.
func (s *MachinesService) Remove(ctx context.Context, machine string) (RemoveResult, error) {
	if machine == "" {
		return RemoveResult{}, fmt.Errorf("%w: machine name must not be empty", ErrInvalidParams)
	}
	var out RemoveResult
	if err := s.client.callWithOptions(ctx, "machine.rm", machineNameRequest{Machine: machine}, &out, callOptions{
		mutating: true,
		validateResponse: func(_ json.RawMessage) error {
			if out.Removed == "" {
				return errors.New("missing removed name in machine.rm result")
			}
			return nil
		},
	}); err != nil {
		return RemoveResult{}, err
	}
	return out, nil
}
