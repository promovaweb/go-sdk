package herdrcore

import (
	"encoding/json"
	"errors"
	"fmt"
)

// ErrorKind is the stable machine-readable error kind returned by herdr-core
// in JSON-RPC error `data.kind`. It is an open string type so new error kinds
// introduced by future herdr-core versions are preserved without failing to
// decode.
type ErrorKind string

// Known error kinds declared by the herdr-core OpenRPC contract.
const (
	// KindAlreadyAdded indicates a machine was already added to the core.
	KindAlreadyAdded ErrorKind = "already_added"
	// KindBlocked indicates the target terminal is blocked on a prompt or dialog.
	KindBlocked ErrorKind = "blocked"
	// KindCancelled indicates the operation was cancelled before delivery.
	KindCancelled ErrorKind = "cancelled"
	// KindConfig indicates an invalid herdr-core configuration.
	KindConfig ErrorKind = "config"
	// KindConflict indicates a version or state conflict (for example doc.set).
	KindConflict ErrorKind = "conflict"
	// KindEditFailed indicates a file.edit replacement could not be applied.
	KindEditFailed ErrorKind = "edit_failed"
	// KindFinished indicates the target terminal has already finished.
	KindFinished ErrorKind = "finished"
	// KindHCMissing indicates hc is not installed on a remote machine.
	KindHCMissing ErrorKind = "hc_missing"
	// KindIncompatible indicates an incompatible peer or remote core.
	KindIncompatible ErrorKind = "incompatible"
	// KindInternal indicates an internal error inside herdr-core.
	KindInternal ErrorKind = "internal"
	// KindInvalidParams indicates invalid parameters were rejected by the core.
	KindInvalidParams ErrorKind = "invalid_params"
	// KindInvalidTemplate indicates a template file is invalid or unusable.
	KindInvalidTemplate ErrorKind = "invalid_template"
	// KindIO indicates a filesystem or I/O error reported by the core.
	KindIO ErrorKind = "io"
	// KindLive indicates an operation requires a finished terminal, not a live one.
	KindLive ErrorKind = "live"
	// KindMachineUnknown indicates the referenced machine name is unknown.
	KindMachineUnknown ErrorKind = "machine_unknown"
	// KindNameTaken indicates the requested terminal or machine name is already in use.
	KindNameTaken ErrorKind = "name_taken"
	// KindNeedsFramed indicates the method requires framed mode via hello.
	KindNeedsFramed ErrorKind = "needs_framed"
	// KindNeedsTarget indicates a target terminal must be specified.
	KindNeedsTarget ErrorKind = "needs_target"
	// KindNeedsUpdate indicates the remote core needs an update for the method.
	KindNeedsUpdate ErrorKind = "needs_update"
	// KindNotFound indicates the target terminal, template, or file does not exist.
	KindNotFound ErrorKind = "not_found"
	// KindNotText indicates a file is binary and cannot be read or edited as text.
	KindNotText ErrorKind = "not_text"
	// KindSpawnFailed indicates starting the requested process failed.
	KindSpawnFailed ErrorKind = "spawn_failed"
	// KindStatusMismatch indicates terminal.send's `if` precondition did not match.
	KindStatusMismatch ErrorKind = "status_mismatch"
	// KindUnavailable indicates the core, holder, or remote machine is unavailable.
	KindUnavailable ErrorKind = "unavailable"
	// KindUnreachable indicates a remote machine could not be reached.
	KindUnreachable ErrorKind = "unreachable"
	// KindUnsupportedGeneration indicates the protocol generation is unsupported.
	KindUnsupportedGeneration ErrorKind = "unsupported_generation"
)

// Domain error sentinels corresponding to every data.kind in the OpenRPC contract.
var (
	// ErrAlreadyAdded reports that a machine is already registered.
	ErrAlreadyAdded = errors.New("herdrcore: already added")
	// ErrBlocked reports that the terminal is blocked and refused input without force.
	ErrBlocked = errors.New("herdrcore: terminal is blocked")
	// ErrCancelled reports that the core cancelled the operation.
	ErrCancelled = errors.New("herdrcore: operation cancelled")
	// ErrConfig reports a herdr-core configuration error.
	ErrConfig = errors.New("herdrcore: configuration error")
	// ErrConflict reports a version or state conflict.
	ErrConflict = errors.New("herdrcore: conflict")
	// ErrEditFailed reports that a text edit failed to match uniquely.
	ErrEditFailed = errors.New("herdrcore: edit failed")
	// ErrFinished reports that the terminal has already finished.
	ErrFinished = errors.New("herdrcore: terminal is finished")
	// ErrHCMissing reports that hc is missing on the remote machine.
	ErrHCMissing = errors.New("herdrcore: hc binary missing on remote machine")
	// ErrIncompatible reports an incompatible peer or remote core.
	ErrIncompatible = errors.New("herdrcore: incompatible peer")
	// ErrInternal reports an internal herdr-core error.
	ErrInternal = errors.New("herdrcore: internal error")
	// ErrInvalidParams reports invalid method parameters.
	ErrInvalidParams = errors.New("herdrcore: invalid parameters")
	// ErrInvalidTemplate reports an invalid or unusable template.
	ErrInvalidTemplate = errors.New("herdrcore: invalid template")
	// ErrIO reports an I/O failure on the core.
	ErrIO = errors.New("herdrcore: I/O error")
	// ErrLive reports that the terminal is still live (for example on terminal.rm).
	ErrLive = errors.New("herdrcore: terminal is still live")
	// ErrMachineUnknown reports an unknown machine name.
	ErrMachineUnknown = errors.New("herdrcore: unknown machine")
	// ErrNameTaken reports that a terminal or machine name is already taken.
	ErrNameTaken = errors.New("herdrcore: name already taken")
	// ErrNeedsFramed reports that the method requires framed connection mode.
	ErrNeedsFramed = errors.New("herdrcore: method requires framed mode")
	// ErrNeedsTarget reports that a target terminal is required.
	ErrNeedsTarget = errors.New("herdrcore: target terminal required")
	// ErrNeedsUpdate reports that the target core needs an update.
	ErrNeedsUpdate = errors.New("herdrcore: core needs update")
	// ErrNotFound reports that the requested resource was not found.
	ErrNotFound = errors.New("herdrcore: not found")
	// ErrNotText reports that a file is not valid text.
	ErrNotText = errors.New("herdrcore: file is not text")
	// ErrSpawnFailed reports that spawning a program failed.
	ErrSpawnFailed = errors.New("herdrcore: spawn failed")
	// ErrStatusMismatch reports that the terminal status did not match the `if` condition.
	ErrStatusMismatch = errors.New("herdrcore: terminal status mismatch")
	// ErrUnavailable reports that the core or target is temporarily unavailable.
	ErrUnavailable = errors.New("herdrcore: unavailable")
	// ErrUnreachable reports that a remote machine is unreachable.
	ErrUnreachable = errors.New("herdrcore: machine unreachable")
	// ErrUnsupportedGeneration reports that the core protocol generation is unsupported.
	ErrUnsupportedGeneration = errors.New("herdrcore: unsupported protocol generation")
)

// Transport, lifecycle, and protocol sentinels.
var (
	// ErrCoreNotRunning reports that no herdr-core instance is listening on the
	// resolved socket. Connecting never starts the core without WithAutoStart.
	ErrCoreNotRunning = errors.New("herdrcore: herdr-core is not running")
	// ErrSocketPermission reports insufficient permissions to access the socket
	// or its parent directory.
	ErrSocketPermission = errors.New("herdrcore: socket permission denied")
	// ErrSocketPathTooLong reports that the Unix socket path exceeds the OS limit.
	ErrSocketPathTooLong = errors.New("herdrcore: unix socket path too long")
	// ErrUnsupportedPlatform reports that direct Unix socket dialing is not
	// supported on this operating system (such as Windows); use WithHCConnect
	// or WithSSH instead.
	ErrUnsupportedPlatform = errors.New("herdrcore: direct socket transport is not supported on this platform")
	// ErrConnectionLost reports that the transport closed while a call was in flight.
	ErrConnectionLost = errors.New("herdrcore: connection lost")
	// ErrUnknownOutcome reports that the connection dropped or timed out during
	// a state-changing call, so the operation may already have been executed on
	// the core. Callers must inspect state before retrying.
	ErrUnknownOutcome = errors.New("herdrcore: write outcome unknown")
	// ErrClosed reports that the client was already closed.
	ErrClosed = errors.New("herdrcore: client is closed")
	// ErrMessageTooLarge reports that a JSON-RPC message exceeded MaxMessageBytes.
	ErrMessageTooLarge = errors.New("herdrcore: message exceeds maximum size")
	// ErrInvalidResponse reports that the core returned a malformed, null, or
	// incomplete JSON-RPC result missing required identifying fields.
	ErrInvalidResponse = errors.New("herdrcore: invalid response from core")
	// ErrMethodNotSupported reports that the connected core does not support the
	// requested RPC method.
	ErrMethodNotSupported = errors.New("herdrcore: method not supported by core")
)

// kindSentinels maps each documented data.kind to its package sentinel.
var kindSentinels = map[ErrorKind]error{
	KindAlreadyAdded:          ErrAlreadyAdded,
	KindBlocked:               ErrBlocked,
	KindCancelled:             ErrCancelled,
	KindConfig:                ErrConfig,
	KindConflict:              ErrConflict,
	KindEditFailed:            ErrEditFailed,
	KindFinished:              ErrFinished,
	KindHCMissing:             ErrHCMissing,
	KindIncompatible:          ErrIncompatible,
	KindInternal:              ErrInternal,
	KindInvalidParams:         ErrInvalidParams,
	KindInvalidTemplate:       ErrInvalidTemplate,
	KindIO:                    ErrIO,
	KindLive:                  ErrLive,
	KindMachineUnknown:        ErrMachineUnknown,
	KindNameTaken:             ErrNameTaken,
	KindNeedsFramed:           ErrNeedsFramed,
	KindNeedsTarget:           ErrNeedsTarget,
	KindNeedsUpdate:           ErrNeedsUpdate,
	KindNotFound:              ErrNotFound,
	KindNotText:               ErrNotText,
	KindSpawnFailed:           ErrSpawnFailed,
	KindStatusMismatch:        ErrStatusMismatch,
	KindUnavailable:           ErrUnavailable,
	KindUnreachable:           ErrUnreachable,
	KindUnsupportedGeneration: ErrUnsupportedGeneration,
}

// CoreError is a structured JSON-RPC error returned by herdr-core.
//
// Known values of Kind unwrap to their corresponding Err* sentinel via
// [errors.Is]. Unknown future kinds are preserved verbatim in Kind.
type CoreError struct {
	// Method is the JSON-RPC method name that produced the error.
	Method string
	// Code is the JSON-RPC 2.0 error code (for example -32000 or -32602).
	Code int
	// Kind is the stable error kind from data.kind, if present.
	Kind ErrorKind
	// Message is the human-readable error message from the core.
	Message string
	// Hint is an optional recovery hint from data.hint, if present.
	Hint string
	// Data holds the raw JSON data object returned by the core.
	Data json.RawMessage
}

// Error returns a concise description of the core error without sensitive inputs.
func (e *CoreError) Error() string {
	if e == nil {
		return "<nil>"
	}
	prefix := "herdrcore"
	if e.Method != "" {
		prefix = "herdrcore: " + e.Method
	}
	if e.Kind != "" {
		if e.Hint != "" {
			return fmt.Sprintf("%s: %s (%s: %s)", prefix, e.Message, e.Kind, e.Hint)
		}
		return fmt.Sprintf("%s: %s (%s)", prefix, e.Message, e.Kind)
	}
	return fmt.Sprintf("%s: rpc error %d: %s", prefix, e.Code, e.Message)
}

// Unwrap returns the matching sentinel error for Kind (or JSON-RPC code), or
// nil if Kind is an unrecognized future kind.
func (e *CoreError) Unwrap() error {
	if e == nil {
		return nil
	}
	if sentinel, ok := kindSentinels[e.Kind]; ok {
		return sentinel
	}
	switch e.Code {
	case -32601:
		return ErrMethodNotSupported
	case -32602:
		return ErrInvalidParams
	case -32603:
		return ErrInternal
	default:
		return nil
	}
}

// ProtocolVersionError reports a protocol generation mismatch or an
// unsupported RPC method against the connected herdr-core instance.
type ProtocolVersionError struct {
	// FoundGeneration is the protocol generation reported by the core (0 if
	// the core rejected hello before returning a generation).
	FoundGeneration uint32
	// RequiredGeneration is the protocol generation required by this SDK.
	RequiredGeneration uint32
	// ServerVersion is the herdr-core version string, when known.
	ServerVersion string
	// Method is the unsupported RPC method name, when the failure is a missing
	// method rather than a generation mismatch.
	Method string
	// Message provides additional context from the core or SDK.
	Message string
}

// Error returns a human-readable summary including found and required versions.
func (e *ProtocolVersionError) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Method != "" {
		if e.ServerVersion != "" {
			return fmt.Sprintf("herdrcore: method %q is not supported by core version %s (protocol generation %d required)", e.Method, e.ServerVersion, e.RequiredGeneration)
		}
		return fmt.Sprintf("herdrcore: method %q is not supported by core (protocol generation %d required)", e.Method, e.RequiredGeneration)
	}
	if e.FoundGeneration > 0 {
		if e.ServerVersion != "" {
			return fmt.Sprintf("herdrcore: unsupported protocol generation %d (core %s); SDK requires generation %d", e.FoundGeneration, e.ServerVersion, e.RequiredGeneration)
		}
		return fmt.Sprintf("herdrcore: unsupported protocol generation %d; SDK requires generation %d", e.FoundGeneration, e.RequiredGeneration)
	}
	if e.Message != "" {
		return fmt.Sprintf("herdrcore: unsupported protocol generation (SDK requires generation %d): %s", e.RequiredGeneration, e.Message)
	}
	return fmt.Sprintf("herdrcore: unsupported protocol generation; SDK requires generation %d", e.RequiredGeneration)
}

// Unwrap returns [ErrMethodNotSupported] when Method is set, or
// [ErrUnsupportedGeneration] otherwise.
func (e *ProtocolVersionError) Unwrap() error {
	if e == nil {
		return nil
	}
	if e.Method != "" {
		return ErrMethodNotSupported
	}
	return ErrUnsupportedGeneration
}

// UnknownOutcomeError is returned when the transport drops or the call context
// expires after a state-changing request was dispatched, leaving its outcome
// on the core unknown.
type UnknownOutcomeError struct {
	// Method is the mutating JSON-RPC method whose outcome is unknown.
	Method string
	// Cause is the underlying transport or context error.
	Cause error
}

// Error describes the interrupted write and warns that the outcome is unknown.
func (e *UnknownOutcomeError) Error() string {
	if e == nil {
		return "<nil>"
	}
	return fmt.Sprintf("herdrcore: %s: write outcome unknown (operation may have been executed on core): %v", e.Method, e.Cause)
}

// Unwrap exposes both [ErrUnknownOutcome] and the underlying Cause to errors.Is
// and errors.As.
func (e *UnknownOutcomeError) Unwrap() []error {
	if e == nil {
		return nil
	}
	if e.Cause == nil {
		return []error{ErrUnknownOutcome}
	}
	return []error{ErrUnknownOutcome, e.Cause}
}
