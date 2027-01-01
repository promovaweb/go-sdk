package herdrcore

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

// Open string enum types so future values added by newer herdr-core versions
// decode cleanly without breaking existing callers.

// TerminalState is the lifecycle state of a terminal ("live" or "finished").
type TerminalState string

const (
	// TerminalStateLive indicates the terminal program is running.
	TerminalStateLive TerminalState = "live"
	// TerminalStateFinished indicates the terminal program has ended.
	TerminalStateFinished TerminalState = "finished"
)

// TerminalReason describes why a terminal ended or is pending.
type TerminalReason string

const (
	// ReasonExited indicates the program exited normally.
	ReasonExited TerminalReason = "exited"
	// ReasonKilled indicates the terminal was explicitly killed.
	ReasonKilled TerminalReason = "killed"
	// ReasonServerStop indicates the core stopped.
	ReasonServerStop TerminalReason = "server_stop"
	// ReasonHostShutdown indicates the host OS ended the session.
	ReasonHostShutdown TerminalReason = "host_shutdown"
	// ReasonSignaled indicates a kept program died by signal without an exit code.
	ReasonSignaled TerminalReason = "signaled"
	// ReasonHolderLost indicates the terminal's holder process died.
	ReasonHolderLost TerminalReason = "holder_lost"
	// ReasonStoppedByRestart indicates nothing ran the terminal after a restart.
	ReasonStoppedByRestart TerminalReason = "stopped_by_restart"
	// ReasonSpawnPending indicates the initial spawn timed out while still starting.
	ReasonSpawnPending TerminalReason = "spawn_pending"
)

// ScreenQuality describes whether saved terminal history is exact or inexact.
type ScreenQuality string

const (
	// ScreenExact indicates complete screen and scrollback fidelity.
	ScreenExact ScreenQuality = "exact"
	// ScreenInexact indicates older history may be missing after a core crash.
	ScreenInexact ScreenQuality = "inexact"
)

// StatusState is the OSC 7501 status word reported by a program.
type StatusState string

const (
	// StatusIdle indicates the program is idle and ready for input.
	StatusIdle StatusState = "idle"
	// StatusWorking indicates the program is actively working on a turn.
	StatusWorking StatusState = "working"
	// StatusDone indicates the program finished its task.
	StatusDone StatusState = "done"
	// StatusBlocked indicates the program is waiting on user interaction.
	StatusBlocked StatusState = "blocked"
	// StatusError indicates the program reported an error state.
	StatusError StatusState = "error"
)

// StatusKind classifies a blocked OSC 7501 status record.
type StatusKind string

const (
	// StatusKindPermission indicates a permission prompt.
	StatusKindPermission StatusKind = "permission"
	// StatusKindQuestion indicates a question dialog.
	StatusKindQuestion StatusKind = "question"
	// StatusKindAuth indicates an authentication prompt.
	StatusKindAuth StatusKind = "auth"
)

// ReadHow describes how `terminal.read` collected the returned text.
type ReadHow string

const (
	// ReadHowScreen indicates only the visible screen was read.
	ReadHowScreen ReadHow = "screen"
	// ReadHowHistory indicates visible screen plus scrollback history was read.
	ReadHowHistory ReadHow = "history"
	// ReadHowStitched indicates a full-screen app was read by scrolling it.
	ReadHowStitched ReadHow = "stitched"
)

// WaitReason explains why `terminal.wait` (or a waited `run`/`send`) returned.
type WaitReason string

const (
	// WaitReasonStatus indicates the program left the working status.
	WaitReasonStatus WaitReason = "status"
	// WaitReasonExit indicates the program exited or was lost.
	WaitReasonExit WaitReason = "exit"
	// WaitReasonOutput indicates the requested output substring appeared.
	WaitReasonOutput WaitReason = "output"
	// WaitReasonTimeout indicates the check-in timeout elapsed while still running.
	WaitReasonTimeout WaitReason = "timeout"
	// WaitReasonNotStarted indicates a sent message did not transition the program to working.
	WaitReasonNotStarted WaitReason = "not_started"
	// WaitReasonChildren indicates a children wait completed.
	WaitReasonChildren WaitReason = "children"
	// WaitReasonMessage indicates another terminal sent a message to the waiter.
	WaitReasonMessage WaitReason = "message"
	// WaitReasonRunning indicates a child inside WaitResult.Children is still working.
	WaitReasonRunning WaitReason = "running"
)

// ChildrenMode selects how `terminal.wait` waits on child terminals.
type ChildrenMode string

const (
	// ChildrenAny waits for the next unseen child news or incoming message.
	ChildrenAny ChildrenMode = "any"
	// ChildrenAll waits until no child terminal is working.
	ChildrenAll ChildrenMode = "all"
)

// IdleOrWorking is the status precondition accepted by `terminal.send`'s `if` field.
type IdleOrWorking string

const (
	// IfIdle requires the terminal status to be "idle" before sending.
	IfIdle IdleOrWorking = "idle"
	// IfWorking requires the terminal status to be "working" before sending.
	IfWorking IdleOrWorking = "working"
)

// InterruptOutcome describes what `terminal.interrupt` observed after pressing
// the stop key.
type InterruptOutcome string

const (
	// InterruptStopped indicates the program left working or returned to a prompt.
	InterruptStopped InterruptOutcome = "stopped"
	// InterruptExited indicates the program exited.
	InterruptExited InterruptOutcome = "exited"
	// InterruptStillWorking indicates no state change occurred within timeout.
	InterruptStillWorking InterruptOutcome = "still_working"
	// InterruptUnknown indicates the program does not report status.
	InterruptUnknown InterruptOutcome = "unknown"
)

// MachineState describes the connection state of a peer machine.
type MachineState string

const (
	// MachineConnecting indicates the core is dialing the peer machine.
	MachineConnecting MachineState = "connecting"
	// MachineConnected indicates the peer machine is connected.
	MachineConnected MachineState = "connected"
	// MachineNeedsLogin indicates interactive authentication is required.
	MachineNeedsLogin MachineState = "needs_login"
	// MachineUnreachable indicates the peer machine cannot be reached.
	MachineUnreachable MachineState = "unreachable"
)

// Display reports a viewer's terminal colors and cell geometry to answer
// program display queries before a viewer attaches.
type Display struct {
	// BG is the default background color as "#rrggbb".
	BG *string `json:"bg,omitempty"`
	// Cell is the cell size in pixels as [width, height].
	Cell *[2]uint32 `json:"cell,omitempty"`
	// Cursor is the cursor color as "#rrggbb".
	Cursor *string `json:"cursor,omitempty"`
	// FG is the default foreground color as "#rrggbb".
	FG *string `json:"fg,omitempty"`
}

// InitialSize sets the initial grid size before a program starts.
type InitialSize struct {
	// Cols is the initial terminal width in columns (at least 1).
	Cols uint16 `json:"cols"`
	// Rows is the initial terminal height in rows (at least 1).
	Rows uint16 `json:"rows"`
}

// Foreground describes the foreground process group running inside a live terminal.
type Foreground struct {
	// PID is the foreground process group leader PID.
	PID int32 `json:"pid"`
	// Name is the OS process name (for example "node", "vim", "sh").
	Name string `json:"name"`
	// Argv is the foreground process command line arguments.
	Argv []string `json:"argv"`
	// Cwd is the current working directory resolved by the OS.
	Cwd string `json:"cwd"`
}

// Status is a single OSC 7501 status record reported by a terminal program.
type Status struct {
	// State is the program's own status word (idle, working, done, blocked, error, etc.).
	State StatusState `json:"state"`
	// App is the reporting application name, when provided.
	App string `json:"app,omitempty"`
	// Kind classifies blocked states (permission, question, auth), when provided.
	Kind *StatusKind `json:"kind,omitempty"`
	// Msg is a short status message, when provided.
	Msg string `json:"msg,omitempty"`
	// Progress is a 0..100 progress percentage, when provided.
	Progress *uint8 `json:"progress,omitempty"`
	// Title is a status record title, when provided.
	Title string `json:"title,omitempty"`
}

// FirstMessage reports whether a template's first message was delivered.
type FirstMessage struct {
	// Sent is true when the first message was delivered to the agent.
	Sent bool `json:"sent"`
	// Reason explains why the first message was not sent, if Sent is false.
	Reason *string `json:"reason,omitempty"`
	// Started reports whether the agent started working on the first message.
	Started *bool `json:"started,omitempty"`
	// Turn is the turn number when the first message went in.
	Turn *uint64 `json:"turn,omitempty"`
}

// Terminal holds the observed facts of one herdr-core terminal.
type Terminal struct {
	// Address is the permanent terminal address on this core (for example "t7" or "vps/t7").
	Address string `json:"address"`
	// Name is the optional unique human-readable name among live terminals.
	Name *string `json:"name,omitempty"`
	// Labels holds free-form key/value labels attached to the terminal.
	Labels map[string]string `json:"labels"`
	// Argv is the command and arguments used to start the terminal.
	Argv []string `json:"argv"`
	// Cwd is the launch working directory.
	Cwd string `json:"cwd"`
	// State is the lifecycle state ("live" or "finished").
	State TerminalState `json:"state"`
	// CreatedMS is the creation timestamp in milliseconds since Unix epoch.
	CreatedMS uint64 `json:"created_ms"`
	// FinishedMS is the finish timestamp in milliseconds since Unix epoch, if finished.
	FinishedMS *uint64 `json:"finished_ms,omitempty"`
	// ExitCode is the process exit code, if exited normally.
	ExitCode *int32 `json:"exit_code,omitempty"`
	// Signal is the terminating signal number, if ended by signal.
	Signal *int32 `json:"signal,omitempty"`
	// Reason explains why the terminal ended or is pending.
	Reason *TerminalReason `json:"reason,omitempty"`
	// PID is the child process ID while live, if known.
	PID *uint32 `json:"pid,omitempty"`
	// Parent is the address of the parent terminal that started this one.
	Parent *string `json:"parent,omitempty"`
	// Notify reports whether the parent receives notes about this terminal.
	Notify bool `json:"notify,omitempty"`
	// DieWithParent reports whether this terminal ends when its parent ends.
	DieWithParent bool `json:"die_with_parent,omitempty"`
	// Keep reports whether this terminal recovers in place after unexpected loss.
	Keep bool `json:"keep,omitempty"`
	// RemoveOnExit reports whether this terminal is removed automatically after exit.
	RemoveOnExit bool `json:"rm,omitempty"`
	// Screen indicates whether saved screen history is "exact" or "inexact".
	Screen ScreenQuality `json:"screen"`
	// Cols is the current terminal width in columns.
	Cols uint16 `json:"cols"`
	// Rows is the current terminal height in rows.
	Rows uint16 `json:"rows"`
	// Title is the current terminal window title.
	Title string `json:"title,omitempty"`
	// Identity is the TERM_PROGRAM identity fixed at start.
	Identity string `json:"identity,omitempty"`
	// Template is the template name that started this terminal, if any.
	Template *string `json:"template,omitempty"`
	// Foreground describes the currently running foreground process, if live.
	Foreground *Foreground `json:"foreground,omitempty"`
	// Status is the root OSC 7501 status record, or nil if never reported.
	Status *Status `json:"status,omitempty"`
	// StatusMS is when Status last changed, in milliseconds since Unix epoch.
	StatusMS *uint64 `json:"status_ms,omitempty"`
	// Records holds additional OSC 7501 records keyed by record ID.
	Records map[string]Status `json:"records,omitempty"`
	// Reported is true if the program has ever sent an OSC 7501 report.
	Reported bool `json:"reported,omitempty"`
	// Turn increments each time the program's status leaves "working".
	Turn uint64 `json:"turn,omitempty"`
	// FirstMessage holds template first-message delivery info when retained.
	FirstMessage *FirstMessage `json:"first_message,omitempty"`
	// Submit is the template override submit key, if any.
	Submit *string `json:"submit,omitempty"`
	// Stop is the template override stop key, if any.
	Stop *string `json:"stop,omitempty"`
	// PasteGapMS is the template override pause between paste and submit in ms.
	PasteGapMS *uint64 `json:"paste_gap_ms,omitempty"`
}

// unixMilliToTime converts a uint64 millisecond timestamp to UTC time.Time safely.
func unixMilliToTime(ms uint64) time.Time {
	const maxInt64 = uint64(1<<63 - 1)
	if ms > maxInt64 {
		return time.UnixMilli(int64(maxInt64)).UTC()
	}
	return time.UnixMilli(int64(ms)).UTC()
}

// CreatedAt returns the terminal creation time as a UTC [time.Time].
func (t Terminal) CreatedAt() time.Time {
	return unixMilliToTime(t.CreatedMS)
}

// FinishedAt returns the terminal finish time and true when FinishedMS is set.
func (t Terminal) FinishedAt() (time.Time, bool) {
	if t.FinishedMS == nil {
		return time.Time{}, false
	}
	return unixMilliToTime(*t.FinishedMS), true
}

// PasteGap returns the configured paste gap duration and true when PasteGapMS is set.
func (t Terminal) PasteGap() (time.Duration, bool) {
	if t.PasteGapMS == nil {
		return 0, false
	}
	const maxMS = uint64(1<<63-1) / uint64(time.Millisecond)
	if *t.PasteGapMS > maxMS {
		return time.Duration(1<<63 - 1), true
	}
	return time.Duration(*t.PasteGapMS) * time.Millisecond, true
}

// MachineView describes a registered peer machine as returned by `terminal.list`.
type MachineView struct {
	// Name is the local alias for the peer machine.
	Name string `json:"name"`
	// Target is the SSH target or custom command used to reach the machine.
	Target string `json:"target"`
	// ID is the remote core's permanent identifier.
	ID string `json:"id"`
	// Host is the remote core's hostname.
	Host string `json:"host"`
	// Version is the remote hc version when last seen.
	Version string `json:"version"`
	// State is the current connection state (connecting, connected, needs_login, unreachable).
	State MachineState `json:"state"`
	// Session is the remote hc session name (nil for default).
	Session *string `json:"session,omitempty"`
	// SinceMS is when the machine stopped being connected (ms since epoch).
	SinceMS *uint64 `json:"since_ms,omitempty"`
	// Temporary marks a short-lived sandbox machine.
	Temporary bool `json:"temporary,omitempty"`
	// Via indicates Target is a custom command rather than a plain SSH target.
	Via bool `json:"via,omitempty"`
	// Why explains the current non-connected state, if any.
	Why *string `json:"why,omitempty"`
	// KeepsRunningAfterLogout reports the last observed systemd linger state.
	KeepsRunningAfterLogout *bool `json:"keeps_running_after_logout,omitempty"`
	// LogoutLingerUser is the remote account for loginctl enable-linger.
	LogoutLingerUser *string `json:"logout_linger_user,omitempty"`
}

// WaitResult is returned by [TerminalsService.Wait] and embedded in [RunResult]
// and [SendResult] when `wait` is true.
type WaitResult struct {
	// Terminal is the address of the terminal waited on.
	Terminal string `json:"terminal"`
	// Ended is false on timeout (check-in) or incoming message interruption.
	Ended bool `json:"ended"`
	// Reason explains why the wait returned (status, exit, output, timeout, etc.).
	Reason WaitReason `json:"reason"`
	// Turn is the terminal's turn count at the time the wait returned.
	Turn uint64 `json:"turn"`
	// Status is the program's reported status word, if any.
	Status *string `json:"status,omitempty"`
	// ExitCode is the exit code if the terminal exited.
	ExitCode *int32 `json:"exit_code,omitempty"`
	// Signal is the signal number if the terminal was terminated by signal.
	Signal *int32 `json:"signal,omitempty"`
	// From is the sender's terminal address when Reason is "message" (nil if human).
	From *string `json:"from,omitempty"`
	// Children holds per-child results when waiting with ChildrenMode.
	Children []WaitResult `json:"children"`
}

// RunOptions configures [TerminalsService.Run] (`terminal.run`).
//
// Env values are treated as sensitive and are redacted from slog output and
// formatted strings.
type RunOptions struct {
	// Argv is the program and arguments, or a template name and its task.
	// When both Argv and Line are empty, the core starts the machine's shell.
	Argv []string
	// Line is a shell command line executed via the machine's shell (`sh -c`
	// on Unix, `%COMSPEC% /d /s /c` on Windows) instead of Argv.
	Line *string
	// Cwd sets the initial working directory.
	Cwd *string
	// Env overrides environment variables on top of the core's environment.
	// Values are never logged or included in errors.
	Env map[string]string
	// Name sets a unique terminal name (1-32 chars of a-z, 0-9, -, _, .).
	Name *string
	// Labels attaches free-form key/value labels to the new terminal.
	Labels map[string]string
	// Parent explicitly sets the parent terminal address.
	Parent *string
	// Caller identifies the calling terminal (equivalent to HC_TERMINAL_ID).
	Caller *string
	// On runs the terminal on a named peer machine (`machine/t7`).
	On *string
	// Display reports initial viewer colors and cell size.
	Display *Display
	// Size sets the initial terminal columns and rows before start.
	Size *InitialSize
	// Keep enables in-place recovery if the terminal is lost unexpectedly.
	Keep *bool
	// NoNotify suppresses automatic notes typed into the parent terminal when
	// this terminal changes state or finishes.
	NoNotify *bool
	// NoParent detaches the terminal from any parent even when started from one.
	NoParent *bool
	// OutliveParent keeps the terminal running after its parent program ends.
	// By default, child terminals end with their parent.
	OutliveParent *bool
	// DieWithParent is accepted for protocol compatibility but ignored by
	// herdr-core 0.1.23+: children already end with their parent by default
	// unless OutliveParent is true.
	DieWithParent *bool
	// RemoveOnExit removes the terminal automatically right after it exits.
	RemoveOnExit *bool
	// Wait waits until the program is not working (like terminal.wait) and
	// populates Output and Wait in [RunResult].
	Wait *bool
	// Timeout bounds Wait before checking in. Nil omits the field so the core
	// uses its configured default (180s).
	Timeout *time.Duration
}

// LogValue redacts Env values so secrets never appear in slog output.
func (o RunOptions) LogValue() slog.Value {
	return slog.GroupValue(
		slog.Int("argv_len", len(o.Argv)),
		slog.Bool("has_line", o.Line != nil),
		slog.Int("env_keys", len(o.Env)),
		slog.Int("label_keys", len(o.Labels)),
	)
}

// String redacts Env values so secrets never appear in formatted output.
func (o RunOptions) String() string {
	return fmt.Sprintf("RunOptions{argv_len:%d, env_keys:%d, label_keys:%d}", len(o.Argv), len(o.Env), len(o.Labels))
}

// runRequest is the wire payload for `terminal.run`.
type runRequest struct {
	// Argv is the program and arguments.
	Argv []string `json:"argv,omitempty"`
	// Caller is the calling terminal address.
	Caller *string `json:"caller,omitempty"`
	// Cwd is the working directory.
	Cwd *string `json:"cwd,omitempty"`
	// DieWithParent is the legacy field ignored by herdr-core 0.1.23+.
	DieWithParent *bool `json:"die_with_parent,omitempty"`
	// Display is the initial viewer display facts.
	Display *Display `json:"display,omitempty"`
	// Env holds environment overrides.
	Env map[string]string `json:"env,omitempty"`
	// Keep enables loss recovery.
	Keep *bool `json:"keep,omitempty"`
	// Labels holds initial labels.
	Labels map[string]string `json:"labels,omitempty"`
	// Line is a shell command line.
	Line *string `json:"line,omitempty"`
	// Name is the unique terminal name.
	Name *string `json:"name,omitempty"`
	// NoNotify disables parent notes.
	NoNotify *bool `json:"no_notify,omitempty"`
	// NoParent clears parent linkage.
	NoParent *bool `json:"no_parent,omitempty"`
	// On selects a peer machine.
	On *string `json:"on,omitempty"`
	// OutliveParent keeps the child running after parent exit.
	OutliveParent *bool `json:"outlive_parent,omitempty"`
	// Parent overrides the parent terminal address.
	Parent *string `json:"parent,omitempty"`
	// RemoveOnExit removes the terminal after exit.
	RemoveOnExit *bool `json:"rm,omitempty"`
	// Size sets the initial grid size.
	Size *InitialSize `json:"size,omitempty"`
	// Timeout is the wait timeout in seconds.
	Timeout *float64 `json:"timeout,omitempty"`
	// Wait waits for the terminal to stop working.
	Wait *bool `json:"wait,omitempty"`
}

// RunResult is returned by [TerminalsService.Run] (`terminal.run`).
type RunResult struct {
	// Terminal embeds all standard terminal facts.
	Terminal
	// Output contains the terminal text when RunOptions.Wait was true.
	Output *string `json:"output,omitempty"`
	// Wait describes how the wait ended when RunOptions.Wait was true.
	Wait *WaitResult `json:"wait,omitempty"`
}

// ListOptions configures [TerminalsService.List] (`terminal.list`).
type ListOptions struct {
	// All includes finished terminals when true.
	All *bool
	// Labels filters to terminals carrying all specified key/value pairs.
	Labels map[string]string
}

// listRequest is the wire payload for `terminal.list`.
type listRequest struct {
	// All includes finished terminals.
	All *bool `json:"all,omitempty"`
	// Labels filters by label pairs.
	Labels map[string]string `json:"labels,omitempty"`
}

// ListResult is returned by [TerminalsService.List] (`terminal.list`).
type ListResult struct {
	// Terminals lists matching terminals on this core and connected machines.
	Terminals []Terminal `json:"terminals"`
	// HiddenFinished is the number of finished terminals omitted because All was false.
	HiddenFinished uint64 `json:"hidden_finished"`
	// Machines lists registered peer machines and their connection status.
	Machines []MachineView `json:"machines"`
}

// GetOptions configures [TerminalsService.Get] (`terminal.get`).
type GetOptions struct {
	// Caller identifies the calling terminal so a parent inspecting its child
	// marks the child's news as seen.
	Caller *string
}

// KillOptions configures [TerminalsService.Kill] (`terminal.kill`).
type KillOptions struct {
	// Caller identifies the calling terminal.
	Caller *string
}

// RemoveOptions configures [TerminalsService.Remove] (`terminal.rm`).
type RemoveOptions struct {
	// Caller identifies the calling terminal.
	Caller *string
}

// terminalCallerRequest is the wire payload for `terminal.get`, `terminal.kill`,
// and `terminal.rm`.
type terminalCallerRequest struct {
	// Terminal is the target terminal address or name.
	Terminal string `json:"terminal"`
	// Caller is the optional calling terminal address.
	Caller *string `json:"caller,omitempty"`
}

// RemoveResult is returned by [TerminalsService.Remove] (`terminal.rm`).
type RemoveResult struct {
	// Removed is the address of the removed terminal.
	Removed string `json:"removed"`
}

// keepRequest is the wire payload for `terminal.keep`.
type keepRequest struct {
	// Terminal is the target terminal address or name.
	Terminal string `json:"terminal"`
	// Keep enables or disables loss recovery.
	Keep bool `json:"keep"`
}

// labelRequest is the wire payload for `terminal.label`.
type labelRequest struct {
	// Terminal is the target terminal address or name.
	Terminal string `json:"terminal"`
	// Labels maps label keys to values (empty value removes the label).
	Labels map[string]string `json:"labels"`
}

// ReadOptions configures [TerminalsService.Read] (`terminal.read`).
type ReadOptions struct {
	// Lines is the number of scrollback history lines above the screen to
	// include. Nil omits the field; 0 explicitly requests screen-only output.
	Lines *uint64
	// Caller identifies the calling terminal.
	Caller *string
}

// readRequest is the wire payload for `terminal.read`.
type readRequest struct {
	// Terminal is the target terminal address or name.
	Terminal string `json:"terminal"`
	// Lines is the number of history lines above the screen.
	Lines *uint64 `json:"lines,omitempty"`
	// Caller is the optional calling terminal address.
	Caller *string `json:"caller,omitempty"`
}

// ReadResult is returned by [TerminalsService.Read] (`terminal.read`).
type ReadResult struct {
	// Text is the terminal screen and requested history text.
	Text string `json:"text"`
	// Complete is false when part of the requested history could not be read.
	Complete bool `json:"complete"`
	// How describes how the text was captured ("screen", "history", or "stitched").
	How ReadHow `json:"how"`
	// Why explains why only the screen was read ("working", "blocked", "error"),
	// or nil when Complete is true.
	Why *string `json:"why,omitempty"`
}

// SendOptions configures [TerminalsService.Send] (`terminal.send`).
type SendOptions struct {
	// Caller identifies the sending terminal so a subsequent wait from the same
	// caller tracks the turn started by this send.
	Caller *string
	// Force delivers the text even if the program's status is "blocked" (for
	// example to answer a prompt). By default blocked terminals refuse sends
	// with [ErrBlocked].
	Force *bool
	// If requires the terminal's current status to be exactly "idle" or
	// "working", failing with [ErrStatusMismatch] otherwise.
	If *IdleOrWorking
	// Wait waits for the turn started by this send and populates WaitResult.
	Wait *bool
	// Timeout bounds Wait before checking in. Nil omits the field so the core
	// uses its configured default (180s).
	Timeout *time.Duration
}

// sendRequest is the wire payload for `terminal.send`.
type sendRequest struct {
	// Terminal is the target terminal address or name.
	Terminal string `json:"terminal"`
	// Text is pasted and submitted with Enter.
	Text string `json:"text"`
	// Caller is the optional sending terminal address.
	Caller *string `json:"caller,omitempty"`
	// Force bypasses the blocked-terminal guard.
	Force *bool `json:"force,omitempty"`
	// If enforces an exact status precondition ("idle" or "working").
	If *IdleOrWorking `json:"if,omitempty"`
	// Wait waits for the turn started by this send.
	Wait *bool `json:"wait,omitempty"`
	// Timeout is the wait timeout in seconds.
	Timeout *float64 `json:"timeout,omitempty"`
}

// SendResult is returned by [TerminalsService.Send] (`terminal.send`).
type SendResult struct {
	// Turn is the turn number when the text went in.
	Turn uint64 `json:"turn"`
	// Status is the program's status word when the text went in, if known.
	Status *string `json:"status,omitempty"`
	// Started reports whether the program transitioned to "working" shortly
	// after delivery (nil when the program does not report status).
	Started *bool `json:"started,omitempty"`
	// Wait describes how the turn ended when SendOptions.Wait was true.
	Wait *WaitResult `json:"wait,omitempty"`
}

// WaitOptions configures [TerminalsService.Wait] (`terminal.wait`).
type WaitOptions struct {
	// Terminal is the target terminal address or name (optional when Children
	// is set, in which case it defaults to Caller).
	Terminal *string
	// Caller identifies the calling terminal.
	Caller *string
	// Children waits on child terminals instead of a single terminal ("any" or "all").
	Children *ChildrenMode
	// Output ends the wait when plain output printed after the wait starts
	// contains this substring (for plain programs, not agents).
	Output *string
	// Timeout bounds how long to wait before checking in. Nil omits the field
	// so the core uses its configured default (180s).
	Timeout *time.Duration
}

// waitRequest is the wire payload for `terminal.wait`.
type waitRequest struct {
	// Terminal is the target terminal address or name.
	Terminal *string `json:"terminal,omitempty"`
	// Caller is the optional calling terminal address.
	Caller *string `json:"caller,omitempty"`
	// Children selects child wait mode ("any" or "all").
	Children *ChildrenMode `json:"children,omitempty"`
	// Output waits for this substring in terminal output.
	Output *string `json:"output,omitempty"`
	// Timeout is the check-in timeout in seconds.
	Timeout *float64 `json:"timeout,omitempty"`
}

// KeysOptions configures [TerminalsService.Keys] (`terminal.keys`).
type KeysOptions struct {
	// Caller identifies the calling terminal.
	Caller *string
}

// keysRequest is the wire payload for `terminal.keys`.
type keysRequest struct {
	// Terminal is the target terminal address or name.
	Terminal string `json:"terminal"`
	// Keys lists named keys to press (for example "enter", "esc", "ctrl+c").
	Keys []string `json:"keys"`
	// Caller is the optional calling terminal address.
	Caller *string `json:"caller,omitempty"`
}

// KeysResult is returned by [TerminalsService.Keys] (`terminal.keys`).
type KeysResult struct {
	// Turn is the terminal turn count when the keys were pressed.
	Turn uint64 `json:"turn"`
	// Status is the program's status word, if reported.
	Status *string `json:"status,omitempty"`
}

// InterruptOptions configures [TerminalsService.Interrupt] (`terminal.interrupt`).
type InterruptOptions struct {
	// Timeout is how long to watch for an effect after pressing the stop key.
	// Nil omits the field so the core uses its default (10s).
	Timeout *time.Duration
}

// interruptRequest is the wire payload for `terminal.interrupt`.
type interruptRequest struct {
	// Terminal is the target terminal address or name.
	Terminal string `json:"terminal"`
	// Timeout is the observation timeout in seconds.
	Timeout *float64 `json:"timeout,omitempty"`
}

// InterruptResult is returned by [TerminalsService.Interrupt] (`terminal.interrupt`).
type InterruptResult struct {
	// Key is the key sent ("esc" for status-reporting programs, else "ctrl+c").
	Key string `json:"key"`
	// Outcome is what was observed ("stopped", "exited", "still_working", "unknown").
	Outcome InterruptOutcome `json:"outcome"`
}

// TerminalsService exposes terminal lifecycle and interaction operations
// (`terminal.*`).
type TerminalsService struct {
	// client is the owning SDK client.
	client *Client
}

// durationSecondsPtr validates a non-negative duration pointer and converts it
// to fractional seconds for the herdr-core JSON-RPC wire format.
func durationSecondsPtr(d *time.Duration) (*float64, error) {
	if d == nil {
		return nil, nil
	}
	if *d < 0 {
		return nil, fmt.Errorf("%w: timeout must not be negative", ErrInvalidParams)
	}
	secs := d.Seconds()
	return &secs, nil
}

// Run starts a program or template in a new terminal (`terminal.run`).
// This call is mutating and is never retried automatically.
func (s *TerminalsService) Run(ctx context.Context, opts *RunOptions) (RunResult, error) {
	var req runRequest
	var waitCall bool
	var waitTimeout *time.Duration
	if opts != nil {
		timeoutSecs, err := durationSecondsPtr(opts.Timeout)
		if err != nil {
			return RunResult{}, err
		}
		if opts.Wait != nil && *opts.Wait {
			waitCall = true
			waitTimeout = opts.Timeout
		}
		req = runRequest{
			Argv:          opts.Argv,
			Caller:        opts.Caller,
			Cwd:           opts.Cwd,
			DieWithParent: opts.DieWithParent,
			Display:       opts.Display,
			Env:           opts.Env,
			Keep:          opts.Keep,
			Labels:        opts.Labels,
			Line:          opts.Line,
			Name:          opts.Name,
			NoNotify:      opts.NoNotify,
			NoParent:      opts.NoParent,
			On:            opts.On,
			OutliveParent: opts.OutliveParent,
			Parent:        opts.Parent,
			RemoveOnExit:  opts.RemoveOnExit,
			Size:          opts.Size,
			Timeout:       timeoutSecs,
			Wait:          opts.Wait,
		}
	}
	var out RunResult
	if err := s.client.callWithOptions(ctx, "terminal.run", req, &out, callOptions{
		mutating:    true,
		waitCall:    waitCall,
		waitTimeout: waitTimeout,
		validateResponse: func(_ json.RawMessage) error {
			if out.Address == "" {
				return errors.New("missing address in terminal.run result")
			}
			return nil
		},
	}); err != nil {
		return RunResult{}, err
	}
	return out, nil
}

// List returns live terminals (and finished terminals when All is true),
// optionally filtered by labels (`terminal.list`).
func (s *TerminalsService) List(ctx context.Context, opts *ListOptions) (ListResult, error) {
	var req listRequest
	if opts != nil {
		req.All = opts.All
		req.Labels = opts.Labels
	}
	var out ListResult
	if err := s.client.callWithOptions(ctx, "terminal.list", req, &out, callOptions{
		validateResponse: func(_ json.RawMessage) error {
			if out.Terminals == nil {
				return errors.New("missing terminals array in terminal.list result")
			}
			return nil
		},
	}); err != nil {
		return ListResult{}, err
	}
	return out, nil
}

// Get returns the observed facts of one terminal, live or finished (`terminal.get`).
func (s *TerminalsService) Get(ctx context.Context, terminal string, opts *GetOptions) (Terminal, error) {
	if terminal == "" {
		return Terminal{}, fmt.Errorf("%w: terminal must not be empty", ErrInvalidParams)
	}
	req := terminalCallerRequest{Terminal: terminal}
	if opts != nil {
		req.Caller = opts.Caller
	}
	var out Terminal
	if err := s.client.callWithOptions(ctx, "terminal.get", req, &out, callOptions{
		validateResponse: func(_ json.RawMessage) error {
			if out.Address == "" {
				return errors.New("missing address in terminal.get result")
			}
			return nil
		},
	}); err != nil {
		return Terminal{}, err
	}
	return out, nil
}

// Kill ends the program in a live terminal (`terminal.kill`).
// This call is mutating and is never retried automatically.
func (s *TerminalsService) Kill(ctx context.Context, terminal string, opts *KillOptions) (Terminal, error) {
	if terminal == "" {
		return Terminal{}, fmt.Errorf("%w: terminal must not be empty", ErrInvalidParams)
	}
	req := terminalCallerRequest{Terminal: terminal}
	if opts != nil {
		req.Caller = opts.Caller
	}
	var out Terminal
	if err := s.client.callWithOptions(ctx, "terminal.kill", req, &out, callOptions{
		mutating: true,
		validateResponse: func(_ json.RawMessage) error {
			if out.Address == "" {
				return errors.New("missing address in terminal.kill result")
			}
			return nil
		},
	}); err != nil {
		return Terminal{}, err
	}
	return out, nil
}

// Remove deletes a finished terminal record (`terminal.rm`).
// This call is mutating and is never retried automatically.
func (s *TerminalsService) Remove(ctx context.Context, terminal string, opts *RemoveOptions) (RemoveResult, error) {
	if terminal == "" {
		return RemoveResult{}, fmt.Errorf("%w: terminal must not be empty", ErrInvalidParams)
	}
	req := terminalCallerRequest{Terminal: terminal}
	if opts != nil {
		req.Caller = opts.Caller
	}
	var out RemoveResult
	if err := s.client.callWithOptions(ctx, "terminal.rm", req, &out, callOptions{
		mutating: true,
		validateResponse: func(_ json.RawMessage) error {
			if out.Removed == "" {
				return errors.New("missing removed address in terminal.rm result")
			}
			return nil
		},
	}); err != nil {
		return RemoveResult{}, err
	}
	return out, nil
}

// Keep toggles whether a live terminal recovers in place after unexpected loss
// (`terminal.keep`). This call is mutating and is never retried automatically.
func (s *TerminalsService) Keep(ctx context.Context, terminal string, keep bool) (Terminal, error) {
	if terminal == "" {
		return Terminal{}, fmt.Errorf("%w: terminal must not be empty", ErrInvalidParams)
	}
	req := keepRequest{Terminal: terminal, Keep: keep}
	var out Terminal
	if err := s.client.callWithOptions(ctx, "terminal.keep", req, &out, callOptions{
		mutating: true,
		validateResponse: func(_ json.RawMessage) error {
			if out.Address == "" {
				return errors.New("missing address in terminal.keep result")
			}
			return nil
		},
	}); err != nil {
		return Terminal{}, err
	}
	return out, nil
}

// Label sets or removes free-form labels on a terminal (`terminal.label`).
// Pass an empty string value for a key to remove that label. This call is
// mutating and is never retried automatically.
func (s *TerminalsService) Label(ctx context.Context, terminal string, labels map[string]string) (Terminal, error) {
	if terminal == "" {
		return Terminal{}, fmt.Errorf("%w: terminal must not be empty", ErrInvalidParams)
	}
	if labels == nil {
		return Terminal{}, fmt.Errorf("%w: labels must not be nil", ErrInvalidParams)
	}
	req := labelRequest{Terminal: terminal, Labels: labels}
	var out Terminal
	if err := s.client.callWithOptions(ctx, "terminal.label", req, &out, callOptions{
		mutating: true,
		validateResponse: func(_ json.RawMessage) error {
			if out.Address == "" {
				return errors.New("missing address in terminal.label result")
			}
			return nil
		},
	}); err != nil {
		return Terminal{}, err
	}
	return out, nil
}

// Read returns the terminal screen plus optional scrollback history (`terminal.read`).
func (s *TerminalsService) Read(ctx context.Context, terminal string, opts *ReadOptions) (ReadResult, error) {
	if terminal == "" {
		return ReadResult{}, fmt.Errorf("%w: terminal must not be empty", ErrInvalidParams)
	}
	req := readRequest{Terminal: terminal}
	if opts != nil {
		req.Lines = opts.Lines
		req.Caller = opts.Caller
	}
	var out ReadResult
	if err := s.client.callWithOptions(ctx, "terminal.read", req, &out, callOptions{
		validateResponse: func(_ json.RawMessage) error {
			if out.How == "" {
				return errors.New("missing how in terminal.read result")
			}
			return nil
		},
	}); err != nil {
		return ReadResult{}, err
	}
	return out, nil
}

// Send pastes text into a live terminal and submits it with Enter (`terminal.send`).
// The sent text is never logged or included in returned errors. This call is
// mutating and is never retried automatically.
func (s *TerminalsService) Send(ctx context.Context, terminal, text string, opts *SendOptions) (SendResult, error) {
	if terminal == "" {
		return SendResult{}, fmt.Errorf("%w: terminal must not be empty", ErrInvalidParams)
	}
	req := sendRequest{Terminal: terminal, Text: text}
	var waitCall bool
	var waitTimeout *time.Duration
	if opts != nil {
		timeoutSecs, err := durationSecondsPtr(opts.Timeout)
		if err != nil {
			return SendResult{}, err
		}
		if opts.Wait != nil && *opts.Wait {
			waitCall = true
			waitTimeout = opts.Timeout
		}
		req.Caller = opts.Caller
		req.Force = opts.Force
		req.If = opts.If
		req.Wait = opts.Wait
		req.Timeout = timeoutSecs
	}
	var out SendResult
	if err := s.client.callWithOptions(ctx, "terminal.send", req, &out, callOptions{
		mutating:    true,
		waitCall:    waitCall,
		waitTimeout: waitTimeout,
		validateResponse: func(raw json.RawMessage) error {
			return requireJSONKey(raw, "turn")
		},
	}); err != nil {
		return SendResult{}, err
	}
	return out, nil
}

// Wait waits until a terminal stops working, exits, prints matching output, or
// a child terminal reports news (`terminal.wait`).
func (s *TerminalsService) Wait(ctx context.Context, opts *WaitOptions) (WaitResult, error) {
	var req waitRequest
	var waitTimeout *time.Duration
	if opts != nil {
		timeoutSecs, err := durationSecondsPtr(opts.Timeout)
		if err != nil {
			return WaitResult{}, err
		}
		waitTimeout = opts.Timeout
		req = waitRequest{
			Terminal: opts.Terminal,
			Caller:   opts.Caller,
			Children: opts.Children,
			Output:   opts.Output,
			Timeout:  timeoutSecs,
		}
	}
	var out WaitResult
	if err := s.client.callWithOptions(ctx, "terminal.wait", req, &out, callOptions{
		waitCall:    true,
		waitTimeout: waitTimeout,
		validateResponse: func(_ json.RawMessage) error {
			if out.Reason == "" {
				return errors.New("missing reason in terminal.wait result")
			}
			return nil
		},
	}); err != nil {
		return WaitResult{}, err
	}
	return out, nil
}

// Keys presses one or more named keys in a live terminal (`terminal.keys`).
// This call is mutating and is never retried automatically.
func (s *TerminalsService) Keys(ctx context.Context, terminal string, keys []string, opts *KeysOptions) (KeysResult, error) {
	if terminal == "" {
		return KeysResult{}, fmt.Errorf("%w: terminal must not be empty", ErrInvalidParams)
	}
	if len(keys) == 0 {
		return KeysResult{}, fmt.Errorf("%w: keys must not be empty", ErrInvalidParams)
	}
	req := keysRequest{Terminal: terminal, Keys: keys}
	if opts != nil {
		req.Caller = opts.Caller
	}
	var out KeysResult
	if err := s.client.callWithOptions(ctx, "terminal.keys", req, &out, callOptions{
		mutating: true,
		validateResponse: func(raw json.RawMessage) error {
			return requireJSONKey(raw, "turn")
		},
	}); err != nil {
		return KeysResult{}, err
	}
	return out, nil
}

// Interrupt presses the terminal's stop key (esc for status-reporting programs,
// else ctrl+c) and reports what happened (`terminal.interrupt`). This call is
// mutating and is never retried automatically.
func (s *TerminalsService) Interrupt(ctx context.Context, terminal string, opts *InterruptOptions) (InterruptResult, error) {
	if terminal == "" {
		return InterruptResult{}, fmt.Errorf("%w: terminal must not be empty", ErrInvalidParams)
	}
	req := interruptRequest{Terminal: terminal}
	var waitTimeout *time.Duration
	if opts != nil {
		timeoutSecs, err := durationSecondsPtr(opts.Timeout)
		if err != nil {
			return InterruptResult{}, err
		}
		waitTimeout = opts.Timeout
		req.Timeout = timeoutSecs
	}
	var out InterruptResult
	if err := s.client.callWithOptions(ctx, "terminal.interrupt", req, &out, callOptions{
		mutating:    true,
		waitCall:    true,
		waitTimeout: waitTimeout,
		validateResponse: func(_ json.RawMessage) error {
			if out.Key == "" || out.Outcome == "" {
				return errors.New("missing key or outcome in terminal.interrupt result")
			}
			return nil
		},
	}); err != nil {
		return InterruptResult{}, err
	}
	return out, nil
}
