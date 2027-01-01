package herdrcoretest

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"maps"
	"net"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	herdrcore "github.com/promovaweb/go-sdk/connectors/herdr"
	"github.com/promovaweb/go-sdk/connectors/herdr/internal/rpctest"
)

// defaultMethods lists the 31 plain-mode RPC methods implemented by the fake core.
var defaultMethods = []string{
	"hello",
	"rpc.discover",
	"server.status",
	"server.stop",
	"server.restart",
	"templates.list",
	"terminal.run",
	"terminal.list",
	"terminal.get",
	"terminal.kill",
	"terminal.rm",
	"terminal.keep",
	"terminal.label",
	"terminal.read",
	"terminal.send",
	"terminal.wait",
	"terminal.keys",
	"terminal.interrupt",
	"terminal.put",
	"events.subscribe",
	"file.read",
	"file.write",
	"file.edit",
	"doc.get",
	"doc.set",
	"machine.add",
	"machine.list",
	"machine.connect",
	"machine.rename",
	"machine.rm",
	"machine.exec",
}

// Option configures a fake [Server].
type Option func(*Server)

// WithVersion sets the herdr-core version string advertised by hello and
// server.status (default "0.1.23-test").
func WithVersion(version string) Option {
	return func(s *Server) {
		s.version = version
	}
}

// WithGeneration overrides the protocol generation returned by hello
// (default [herdrcore.ProtocolGeneration]).
func WithGeneration(gen uint32) Option {
	return func(s *Server) {
		s.generation = gen
	}
}

// WithMethods overrides the method list advertised by hello.
func WithMethods(methods ...string) Option {
	return func(s *Server) {
		s.methods = append([]string(nil), methods...)
	}
}

// WithTemplates seeds the templates returned by templates.list.
func WithTemplates(templates ...herdrcore.TemplateInfo) Option {
	return func(s *Server) {
		s.templates = append([]herdrcore.TemplateInfo(nil), templates...)
	}
}

// WithTerminals seeds initial terminals in the fake core.
func WithTerminals(terminals ...herdrcore.Terminal) Option {
	return func(s *Server) {
		for _, term := range terminals {
			cp := cloneTerminal(term)
			if cp.Labels == nil {
				cp.Labels = map[string]string{}
			}
			s.terminals[cp.Address] = &terminalEntry{
				term:   cp,
				screen: "",
			}
		}
	}
}

// WithFiles seeds initial files in the fake core's in-memory filesystem.
func WithFiles(files map[string][]byte) Option {
	return func(s *Server) {
		for path, data := range files {
			s.files[path] = append([]byte(nil), data...)
		}
	}
}

// WithMachines seeds initial peer machines in the fake core.
func WithMachines(machines ...herdrcore.MachineView) Option {
	return func(s *Server) {
		for _, m := range machines {
			s.machines[m.Name] = m
		}
	}
}

// docEntry stores one versioned opaque JSON document in the fake core.
type docEntry struct {
	// value holds the serialized JSON value (or "null" after deletion).
	value json.RawMessage
	// version increments on every successful doc.set.
	version uint64
}

// terminalEntry stores one fake terminal and its recorded screen/interactions.
type terminalEntry struct {
	// term is the terminal's current metadata.
	term herdrcore.Terminal
	// screen holds the fake screen text returned by terminal.read.
	screen string
	// sentTexts records texts delivered via terminal.send.
	sentTexts []string
	// sentKeys records key batches delivered via terminal.keys.
	sentKeys [][]string
}

// Server is an in-memory fake herdr-core JSON-RPC 2.0 server backed by
// net.Pipe. It never touches real sockets or external processes.
type Server struct {
	// rpc is the underlying in-memory JSON-RPC test server.
	rpc *rpctest.Server

	// mu guards all mutable state below.
	mu sync.Mutex
	// version is the advertised herdr-core version string.
	version string
	// generation is the advertised protocol generation.
	generation uint32
	// core is the fake core identity.
	core herdrcore.CoreInfo
	// methods lists the methods advertised in hello.
	methods []string
	// templates holds seeded templates.
	templates []herdrcore.TemplateInfo
	// terminals maps terminal address to its mutable entry.
	terminals map[string]*terminalEntry
	// nextID increments for each newly created terminal (t1, t2, ...).
	nextID uint32
	// eventSeq increments for each emitted fake event notification.
	eventSeq uint64
	// stopped records whether server.stop was called.
	stopped bool
	// restarted records whether server.restart was called.
	restarted bool
	// methodErrors maps method name to an injected fake error.
	methodErrors map[string]injectedError
	// files maps file path to its raw bytes in memory.
	files map[string][]byte
	// docs maps document name to its versioned entry.
	docs map[string]*docEntry
	// machines maps local machine alias to its MachineView.
	machines map[string]herdrcore.MachineView
	// putFiles maps terminal address -> filename -> uploaded bytes.
	putFiles map[string]map[string][]byte
	// execHandler optionally customizes machine.exec responses in tests.
	execHandler func(argv []string, input []byte) (herdrcore.ExecResult, error)
}

// injectedError represents a test-injected JSON-RPC error response.
type injectedError struct {
	// code is the JSON-RPC error code.
	code int
	// kind is the data.kind error string.
	kind herdrcore.ErrorKind
	// message is the human-readable error message.
	message string
	// hint is an optional data.hint string.
	hint string
}

// NewServer creates and starts an in-memory fake herdr-core server registered
// with t.Cleanup.
func NewServer(t testing.TB, opts ...Option) *Server {
	t.Helper()
	s := &Server{
		rpc:        rpctest.NewMemoryServer(t),
		version:    "0.1.23-test",
		generation: herdrcore.ProtocolGeneration,
		core: herdrcore.CoreInfo{
			ID:   "core-test-001",
			Name: "test-host",
		},
		methods:      append([]string(nil), defaultMethods...),
		terminals:    make(map[string]*terminalEntry),
		methodErrors: make(map[string]injectedError),
		files:        make(map[string][]byte),
		docs:         make(map[string]*docEntry),
		machines:     make(map[string]herdrcore.MachineView),
		putFiles:     make(map[string]map[string][]byte),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	s.registerHandlers()
	return s
}

// Client returns a [*herdrcore.Client] wired to this in-memory server via
// [herdrcore.WithDialFunc] and registers [herdrcore.Client.Close] in t.Cleanup.
func (s *Server) Client(t testing.TB, opts ...herdrcore.Option) (*herdrcore.Client, error) {
	t.Helper()
	allOpts := append([]herdrcore.Option{
		herdrcore.WithDialFunc(func(_ context.Context) (net.Conn, error) {
			return s.rpc.Dial()
		}),
	}, opts...)
	c, err := herdrcore.NewClient(allOpts...)
	if err != nil {
		return nil, err
	}
	t.Cleanup(func() { _ = c.Close() })
	return c, nil
}

// SetError injects a structured herdr-core error for method. Pass an empty
// kind and message to clear the injected error.
func (s *Server) SetError(method string, kind herdrcore.ErrorKind, message string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if kind == "" && message == "" {
		delete(s.methodErrors, method)
		return
	}
	code := -32000
	switch kind {
	case herdrcore.KindInvalidParams:
		code = -32602
	case herdrcore.KindInternal:
		code = -32603
	}
	s.methodErrors[method] = injectedError{
		code:    code,
		kind:    kind,
		message: message,
	}
}

// SetScreen sets the screen text returned by terminal.read for a terminal.
func (s *Server) SetScreen(address, text string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if entry, ok := s.terminals[address]; ok {
		entry.screen = text
	}
}

// DropOn configures the server to drop the connection immediately when method
// is received, simulating a mid-flight transport failure.
func (s *Server) DropOn(method string) {
	s.rpc.DropOnMethod(method, nil)
}

// HoldMethod pauses method handling until the returned release function is
// called, enabling deterministic concurrency and cancellation tests.
func (s *Server) HoldMethod(method string) (release func()) {
	ch := make(chan struct{})
	s.rpc.HoldMethod(method, ch)
	var once sync.Once
	return func() {
		once.Do(func() { close(ch) })
	}
}

// Calls returns all JSON-RPC method names received by the fake server in order.
func (s *Server) Calls() []string {
	recorded := s.rpc.Calls()
	names := make([]string, len(recorded))
	for i, c := range recorded {
		names[i] = c.Method
	}
	return names
}

// SentTexts returns a copy of all texts delivered to terminal via terminal.send.
func (s *Server) SentTexts(address string) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.terminals[address]
	if !ok {
		return nil
	}
	return append([]string(nil), entry.sentTexts...)
}

// FileBytes returns a copy of the bytes stored at path in the fake core, and
// whether the file exists.
func (s *Server) FileBytes(path string) ([]byte, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, ok := s.files[path]
	if !ok {
		return nil, false
	}
	return append([]byte(nil), data...), true
}

// PutFiles returns a copy of all files uploaded via terminal.put for address.
func (s *Server) PutFiles(address string) map[string][]byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, ok := s.putFiles[address]
	if !ok {
		return nil
	}
	out := make(map[string][]byte, len(m))
	for k, v := range m {
		out[k] = append([]byte(nil), v...)
	}
	return out
}

// SetExecHandler registers a custom handler for machine.exec calls on the fake
// core. When nil, machine.exec returns exit code 0 with empty stdout/stderr.
func (s *Server) SetExecHandler(fn func(argv []string, input []byte) (herdrcore.ExecResult, error)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.execHandler = fn
}

// registerHandlers wires all 18 fake core RPC handlers onto s.rpc.
func (s *Server) registerHandlers() {
	s.rpc.Handle("hello", s.handleHello)
	s.rpc.Handle("rpc.discover", s.handleDiscover)
	s.rpc.Handle("server.status", s.handleServerStatus)
	s.rpc.Handle("server.stop", s.handleServerStop)
	s.rpc.Handle("server.restart", s.handleServerRestart)
	s.rpc.Handle("templates.list", s.handleTemplatesList)
	s.rpc.Handle("terminal.run", s.handleTerminalRun)
	s.rpc.Handle("terminal.list", s.handleTerminalList)
	s.rpc.Handle("terminal.get", s.handleTerminalGet)
	s.rpc.Handle("terminal.kill", s.handleTerminalKill)
	s.rpc.Handle("terminal.rm", s.handleTerminalRemove)
	s.rpc.Handle("terminal.keep", s.handleTerminalKeep)
	s.rpc.Handle("terminal.label", s.handleTerminalLabel)
	s.rpc.Handle("terminal.read", s.handleTerminalRead)
	s.rpc.Handle("terminal.send", s.handleTerminalSend)
	s.rpc.Handle("terminal.wait", s.handleTerminalWait)
	s.rpc.Handle("terminal.keys", s.handleTerminalKeys)
	s.rpc.Handle("terminal.interrupt", s.handleTerminalInterrupt)
	s.rpc.Handle("terminal.put", s.handleTerminalPut)
	s.rpc.Handle("terminal.put_begin", s.handleNeedsFramed)
	s.rpc.Handle("terminal.put_chunk", s.handleNeedsFramed)
	s.rpc.Handle("terminal.put_finish", s.handleNeedsFramed)
	s.rpc.Handle("terminal.put_abort", s.handleNeedsFramed)
	s.rpc.Handle("events.subscribe", s.handleEventsSubscribe)
	s.rpc.Handle("file.read", s.handleFileRead)
	s.rpc.Handle("file.write", s.handleFileWrite)
	s.rpc.Handle("file.edit", s.handleFileEdit)
	s.rpc.Handle("doc.get", s.handleDocGet)
	s.rpc.Handle("doc.set", s.handleDocSet)
	s.rpc.Handle("machine.add", s.handleMachineAdd)
	s.rpc.Handle("machine.list", s.handleMachineList)
	s.rpc.Handle("machine.connect", s.handleMachineConnect)
	s.rpc.Handle("machine.rename", s.handleMachineRename)
	s.rpc.Handle("machine.rm", s.handleMachineRemove)
	s.rpc.Handle("machine.exec", s.handleMachineExec)
}

// checkInjectedError returns a fake JSON-RPC error if one was registered for method.
func (s *Server) checkInjectedError(method string) error {
	ie, ok := s.methodErrors[method]
	if !ok {
		return nil
	}
	return makeRPCError(ie.code, ie.kind, ie.message, ie.hint)
}

// makeRPCError constructs an *rpctest.RPCError carrying data.kind and optional data.hint.
func makeRPCError(code int, kind herdrcore.ErrorKind, message, hint string) error {
	data := map[string]string{"kind": string(kind)}
	if hint != "" {
		data["hint"] = hint
	}
	return &rpctest.RPCError{
		Code:    code,
		Message: message,
		Data:    data,
	}
}

// lookupTerminalLocked finds a terminal entry by address or unique live name.
func (s *Server) lookupTerminalLocked(ref string) *terminalEntry {
	if e, ok := s.terminals[ref]; ok {
		return e
	}
	for _, e := range s.terminals {
		if e.term.Name != nil && *e.term.Name == ref {
			return e
		}
	}
	return nil
}

// handleHello handles the `hello` handshake method.
func (s *Server) handleHello(_ context.Context, params json.RawMessage) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkInjectedError("hello"); err != nil {
		return nil, err
	}
	var req struct {
		Generation *uint32 `json:"generation"`
		Framed     bool    `json:"framed"`
	}
	if len(params) > 0 {
		_ = json.Unmarshal(params, &req)
	}
	if req.Generation != nil && *req.Generation != s.generation {
		return nil, makeRPCError(-32000, herdrcore.KindUnsupportedGeneration, "unsupported protocol generation", "")
	}
	return herdrcore.HelloResult{
		Generation: s.generation,
		Version:    s.version,
		Core:       s.core,
		Framed:     false,
		Methods:    append([]string(nil), s.methods...),
		Features:   []string{"automatic_input"},
	}, nil
}

// handleDiscover handles `rpc.discover`.
func (s *Server) handleDiscover(_ context.Context, _ json.RawMessage) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkInjectedError("rpc.discover"); err != nil {
		return nil, err
	}
	return map[string]any{
		"openrpc": "1.3.2",
		"info": map[string]any{
			"title":   "herdr-core",
			"version": s.version,
		},
		"methods": []any{},
	}, nil
}

// handleServerStatus handles `server.status`.
func (s *Server) handleServerStatus(_ context.Context, _ json.RawMessage) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkInjectedError("server.status"); err != nil {
		return nil, err
	}
	var live, finished uint64
	for _, e := range s.terminals {
		if e.term.State == herdrcore.TerminalStateLive {
			live++
		} else {
			finished++
		}
	}
	holder := &herdrcore.HolderInfo{
		PID:       4242,
		Instance:  "holder-1",
		Current:   true,
		Terminals: live,
	}
	return herdrcore.ServerStatus{
		Core:     s.core,
		Version:  s.version,
		PID:      4200,
		UptimeMS: 12345,
		Holder:   holder,
		Holders:  []herdrcore.HolderInfo{*holder},
		Live:     live,
		Finished: finished,
	}, nil
}

// handleServerStop handles `server.stop`.
func (s *Server) handleServerStop(_ context.Context, _ json.RawMessage) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkInjectedError("server.stop"); err != nil {
		return nil, err
	}
	s.stopped = true
	return herdrcore.StopResult{Stopped: true}, nil
}

// handleServerRestart handles `server.restart`.
func (s *Server) handleServerRestart(_ context.Context, _ json.RawMessage) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkInjectedError("server.restart"); err != nil {
		return nil, err
	}
	s.restarted = true
	return herdrcore.StopResult{Stopped: true}, nil
}

// handleTemplatesList handles `templates.list`.
func (s *Server) handleTemplatesList(_ context.Context, _ json.RawMessage) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkInjectedError("templates.list"); err != nil {
		return nil, err
	}
	list := s.templates
	if list == nil {
		list = []herdrcore.TemplateInfo{}
	}
	return herdrcore.TemplatesResult{Templates: list}, nil
}

// handleTerminalRun handles `terminal.run`.
func (s *Server) handleTerminalRun(_ context.Context, params json.RawMessage) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkInjectedError("terminal.run"); err != nil {
		return nil, err
	}
	var req struct {
		Argv          []string               `json:"argv"`
		Line          *string                `json:"line"`
		Cwd           *string                `json:"cwd"`
		Name          *string                `json:"name"`
		Labels        map[string]string      `json:"labels"`
		Keep          bool                   `json:"keep"`
		NoNotify      bool                   `json:"no_notify"`
		OutliveParent bool                   `json:"outlive_parent"`
		RemoveOnExit  bool                   `json:"rm"`
		Size          *herdrcore.InitialSize `json:"size"`
		Wait          bool                   `json:"wait"`
	}
	if len(params) > 0 {
		_ = json.Unmarshal(params, &req)
	}
	if req.Name != nil {
		for _, e := range s.terminals {
			if e.term.State == herdrcore.TerminalStateLive && e.term.Name != nil && *e.term.Name == *req.Name {
				return nil, makeRPCError(-32000, herdrcore.KindNameTaken, "terminal name already in use", "")
			}
		}
	}
	s.nextID++
	addr := fmt.Sprintf("t%d", s.nextID)
	cwd := "/work"
	if req.Cwd != nil {
		cwd = *req.Cwd
	}
	cols, rows := uint16(200), uint16(120)
	if req.Size != nil {
		cols, rows = req.Size.Cols, req.Size.Rows
	}
	labels := map[string]string{}
	maps.Copy(labels, req.Labels)
	argv := req.Argv
	if len(argv) == 0 && req.Line != nil {
		argv = []string{"sh", "-c", *req.Line}
	}
	if len(argv) == 0 {
		argv = []string{"sh"}
	}
	pid := 10000 + s.nextID
	term := herdrcore.Terminal{
		Address:       addr,
		Name:          req.Name,
		Labels:        labels,
		Argv:          argv,
		Cwd:           cwd,
		State:         herdrcore.TerminalStateLive,
		CreatedMS:     uint64(time.Now().UnixMilli()),
		PID:           &pid,
		Notify:        !req.NoNotify,
		DieWithParent: !req.OutliveParent,
		Keep:          req.Keep,
		RemoveOnExit:  req.RemoveOnExit,
		Screen:        herdrcore.ScreenExact,
		Cols:          cols,
		Rows:          rows,
	}
	s.terminals[addr] = &terminalEntry{term: term}

	res := herdrcore.RunResult{Terminal: cloneTerminal(term)}
	if req.Wait {
		out := ""
		res.Output = &out
		res.Wait = &herdrcore.WaitResult{
			Terminal: addr,
			Ended:    true,
			Reason:   herdrcore.WaitReasonStatus,
			Turn:     0,
			Children: []herdrcore.WaitResult{},
		}
	}
	return res, nil
}

// handleTerminalList handles `terminal.list`.
func (s *Server) handleTerminalList(_ context.Context, params json.RawMessage) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkInjectedError("terminal.list"); err != nil {
		return nil, err
	}
	var req struct {
		All    bool              `json:"all"`
		Labels map[string]string `json:"labels"`
	}
	if len(params) > 0 {
		_ = json.Unmarshal(params, &req)
	}
	var (
		list   []herdrcore.Terminal
		hidden uint64
	)
	addrs := make([]string, 0, len(s.terminals))
	for addr := range s.terminals {
		addrs = append(addrs, addr)
	}
	slices.Sort(addrs)
	for _, addr := range addrs {
		e := s.terminals[addr]
		if !req.All && e.term.State != herdrcore.TerminalStateLive {
			hidden++
			continue
		}
		if !matchesLabels(e.term.Labels, req.Labels) {
			continue
		}
		list = append(list, cloneTerminal(e.term))
	}
	if list == nil {
		list = []herdrcore.Terminal{}
	}
	return herdrcore.ListResult{
		Terminals:      list,
		HiddenFinished: hidden,
		Machines:       []herdrcore.MachineView{},
	}, nil
}

// handleTerminalGet handles `terminal.get`.
func (s *Server) handleTerminalGet(_ context.Context, params json.RawMessage) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkInjectedError("terminal.get"); err != nil {
		return nil, err
	}
	var req struct {
		Terminal string `json:"terminal"`
	}
	_ = json.Unmarshal(params, &req)
	entry := s.lookupTerminalLocked(req.Terminal)
	if entry == nil {
		return nil, makeRPCError(-32000, herdrcore.KindNotFound, "no terminal "+req.Terminal, "")
	}
	return cloneTerminal(entry.term), nil
}

// handleTerminalKill handles `terminal.kill`.
func (s *Server) handleTerminalKill(_ context.Context, params json.RawMessage) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkInjectedError("terminal.kill"); err != nil {
		return nil, err
	}
	var req struct {
		Terminal string `json:"terminal"`
	}
	_ = json.Unmarshal(params, &req)
	entry := s.lookupTerminalLocked(req.Terminal)
	if entry == nil {
		return nil, makeRPCError(-32000, herdrcore.KindNotFound, "no terminal "+req.Terminal, "")
	}
	reason := herdrcore.ReasonKilled
	now := uint64(time.Now().UnixMilli())
	entry.term.State = herdrcore.TerminalStateFinished
	entry.term.Reason = &reason
	entry.term.FinishedMS = &now
	entry.term.PID = nil
	return cloneTerminal(entry.term), nil
}

// handleTerminalRemove handles `terminal.rm`.
func (s *Server) handleTerminalRemove(_ context.Context, params json.RawMessage) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkInjectedError("terminal.rm"); err != nil {
		return nil, err
	}
	var req struct {
		Terminal string `json:"terminal"`
	}
	_ = json.Unmarshal(params, &req)
	entry := s.lookupTerminalLocked(req.Terminal)
	if entry == nil {
		return nil, makeRPCError(-32000, herdrcore.KindNotFound, "no terminal "+req.Terminal, "")
	}
	if entry.term.State == herdrcore.TerminalStateLive {
		return nil, makeRPCError(-32000, herdrcore.KindLive, "terminal is still live", "kill it first")
	}
	addr := entry.term.Address
	delete(s.terminals, addr)
	return herdrcore.RemoveResult{Removed: addr}, nil
}

// handleTerminalKeep handles `terminal.keep`.
func (s *Server) handleTerminalKeep(_ context.Context, params json.RawMessage) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkInjectedError("terminal.keep"); err != nil {
		return nil, err
	}
	var req struct {
		Terminal string `json:"terminal"`
		Keep     bool   `json:"keep"`
	}
	_ = json.Unmarshal(params, &req)
	entry := s.lookupTerminalLocked(req.Terminal)
	if entry == nil {
		return nil, makeRPCError(-32000, herdrcore.KindNotFound, "no terminal "+req.Terminal, "")
	}
	entry.term.Keep = req.Keep
	return cloneTerminal(entry.term), nil
}

// handleTerminalLabel handles `terminal.label`.
func (s *Server) handleTerminalLabel(_ context.Context, params json.RawMessage) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkInjectedError("terminal.label"); err != nil {
		return nil, err
	}
	var req struct {
		Terminal string            `json:"terminal"`
		Labels   map[string]string `json:"labels"`
	}
	_ = json.Unmarshal(params, &req)
	entry := s.lookupTerminalLocked(req.Terminal)
	if entry == nil {
		return nil, makeRPCError(-32000, herdrcore.KindNotFound, "no terminal "+req.Terminal, "")
	}
	if entry.term.Labels == nil {
		entry.term.Labels = map[string]string{}
	}
	for k, v := range req.Labels {
		if v == "" {
			delete(entry.term.Labels, k)
		} else {
			entry.term.Labels[k] = v
		}
	}
	return cloneTerminal(entry.term), nil
}

// handleTerminalRead handles `terminal.read`.
func (s *Server) handleTerminalRead(_ context.Context, params json.RawMessage) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkInjectedError("terminal.read"); err != nil {
		return nil, err
	}
	var req struct {
		Terminal string  `json:"terminal"`
		Lines    *uint64 `json:"lines"`
	}
	_ = json.Unmarshal(params, &req)
	entry := s.lookupTerminalLocked(req.Terminal)
	if entry == nil {
		return nil, makeRPCError(-32000, herdrcore.KindNotFound, "no terminal "+req.Terminal, "")
	}
	how := herdrcore.ReadHowScreen
	if req.Lines != nil && *req.Lines > 0 {
		how = herdrcore.ReadHowHistory
	}
	return herdrcore.ReadResult{
		Text:     entry.screen,
		Complete: true,
		How:      how,
	}, nil
}

// handleTerminalSend handles `terminal.send`.
func (s *Server) handleTerminalSend(_ context.Context, params json.RawMessage) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkInjectedError("terminal.send"); err != nil {
		return nil, err
	}
	var req struct {
		Terminal string                   `json:"terminal"`
		Text     string                   `json:"text"`
		Force    bool                     `json:"force"`
		If       *herdrcore.IdleOrWorking `json:"if"`
		Wait     bool                     `json:"wait"`
	}
	_ = json.Unmarshal(params, &req)
	entry := s.lookupTerminalLocked(req.Terminal)
	if entry == nil {
		return nil, makeRPCError(-32000, herdrcore.KindNotFound, "no terminal "+req.Terminal, "")
	}
	if entry.term.State != herdrcore.TerminalStateLive {
		return nil, makeRPCError(-32000, herdrcore.KindFinished, "terminal is finished", "")
	}
	if entry.term.Status != nil && entry.term.Status.State == herdrcore.StatusBlocked && !req.Force {
		return nil, makeRPCError(-32000, herdrcore.KindBlocked, "terminal is blocked", "use force to override")
	}
	if req.If != nil {
		var current string
		if entry.term.Status != nil {
			current = string(entry.term.Status.State)
		}
		if current != string(*req.If) {
			return nil, makeRPCError(-32000, herdrcore.KindStatusMismatch, "terminal status did not match", "")
		}
	}
	entry.sentTexts = append(entry.sentTexts, req.Text)
	entry.term.Turn++
	started := true
	var statusStr *string
	if entry.term.Status != nil {
		st := string(entry.term.Status.State)
		statusStr = &st
	}
	res := herdrcore.SendResult{
		Turn:    entry.term.Turn,
		Status:  statusStr,
		Started: &started,
	}
	if req.Wait {
		res.Wait = &herdrcore.WaitResult{
			Terminal: entry.term.Address,
			Ended:    true,
			Reason:   herdrcore.WaitReasonStatus,
			Turn:     entry.term.Turn,
			Status:   statusStr,
			Children: []herdrcore.WaitResult{},
		}
	}
	return res, nil
}

// handleTerminalWait handles `terminal.wait`.
func (s *Server) handleTerminalWait(_ context.Context, params json.RawMessage) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkInjectedError("terminal.wait"); err != nil {
		return nil, err
	}
	var req struct {
		Terminal *string                 `json:"terminal"`
		Children *herdrcore.ChildrenMode `json:"children"`
		Output   *string                 `json:"output"`
	}
	if len(params) > 0 {
		_ = json.Unmarshal(params, &req)
	}
	if req.Children != nil {
		return herdrcore.WaitResult{
			Terminal: "",
			Ended:    true,
			Reason:   herdrcore.WaitReasonChildren,
			Turn:     0,
			Children: []herdrcore.WaitResult{},
		}, nil
	}
	if req.Terminal == nil || *req.Terminal == "" {
		return nil, makeRPCError(-32000, herdrcore.KindNeedsTarget, "terminal target required", "")
	}
	entry := s.lookupTerminalLocked(*req.Terminal)
	if entry == nil {
		return nil, makeRPCError(-32000, herdrcore.KindNotFound, "no terminal "+*req.Terminal, "")
	}
	reason := herdrcore.WaitReasonStatus
	if entry.term.State == herdrcore.TerminalStateFinished {
		reason = herdrcore.WaitReasonExit
	} else if req.Output != nil && strings.Contains(entry.screen, *req.Output) {
		reason = herdrcore.WaitReasonOutput
	}
	return herdrcore.WaitResult{
		Terminal: entry.term.Address,
		Ended:    true,
		Reason:   reason,
		Turn:     entry.term.Turn,
		ExitCode: entry.term.ExitCode,
		Signal:   entry.term.Signal,
		Children: []herdrcore.WaitResult{},
	}, nil
}

// handleTerminalKeys handles `terminal.keys`.
func (s *Server) handleTerminalKeys(_ context.Context, params json.RawMessage) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkInjectedError("terminal.keys"); err != nil {
		return nil, err
	}
	var req struct {
		Terminal string   `json:"terminal"`
		Keys     []string `json:"keys"`
	}
	_ = json.Unmarshal(params, &req)
	entry := s.lookupTerminalLocked(req.Terminal)
	if entry == nil {
		return nil, makeRPCError(-32000, herdrcore.KindNotFound, "no terminal "+req.Terminal, "")
	}
	if entry.term.State != herdrcore.TerminalStateLive {
		return nil, makeRPCError(-32000, herdrcore.KindFinished, "terminal is finished", "")
	}
	entry.sentKeys = append(entry.sentKeys, append([]string(nil), req.Keys...))
	var statusStr *string
	if entry.term.Status != nil {
		st := string(entry.term.Status.State)
		statusStr = &st
	}
	return herdrcore.KeysResult{
		Turn:   entry.term.Turn,
		Status: statusStr,
	}, nil
}

// handleTerminalInterrupt handles `terminal.interrupt`.
func (s *Server) handleTerminalInterrupt(_ context.Context, params json.RawMessage) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkInjectedError("terminal.interrupt"); err != nil {
		return nil, err
	}
	var req struct {
		Terminal string `json:"terminal"`
	}
	_ = json.Unmarshal(params, &req)
	entry := s.lookupTerminalLocked(req.Terminal)
	if entry == nil {
		return nil, makeRPCError(-32000, herdrcore.KindNotFound, "no terminal "+req.Terminal, "")
	}
	if entry.term.State != herdrcore.TerminalStateLive {
		return nil, makeRPCError(-32000, herdrcore.KindFinished, "terminal is finished", "")
	}
	key := "ctrl+c"
	outcome := herdrcore.InterruptUnknown
	if entry.term.Reported || entry.term.Status != nil {
		key = "esc"
		outcome = herdrcore.InterruptStopped
	}
	return herdrcore.InterruptResult{
		Key:     key,
		Outcome: outcome,
	}, nil
}

// EmitEvent sends a synthetic `event` notification to connected subscribers
// with a monotonically increasing sequence number.
func (s *Server) EmitEvent(evType herdrcore.EventType, terminal string, data any) uint64 {
	s.mu.Lock()
	s.eventSeq++
	seq := s.eventSeq
	s.mu.Unlock()

	params := map[string]any{
		"seq":  seq,
		"type": evType,
		"data": data,
	}
	if terminal != "" {
		params["terminal"] = terminal
	}
	_ = s.rpc.Notify("event", params)
	return seq
}

// handleEventsSubscribe handles `events.subscribe` by returning the current
// sequence number and matching terminal snapshot.
func (s *Server) handleEventsSubscribe(_ context.Context, params json.RawMessage) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkInjectedError("events.subscribe"); err != nil {
		return nil, err
	}
	var req struct {
		Terminal   *string           `json:"terminal"`
		ChildrenOf *string           `json:"children_of"`
		Labels     map[string]string `json:"labels"`
		Docs       []string          `json:"docs"`
	}
	_ = json.Unmarshal(params, &req)

	docOnly := len(req.Docs) > 0 && req.Terminal == nil && req.ChildrenOf == nil && len(req.Labels) == 0
	out := make([]herdrcore.Terminal, 0)
	if !docOnly {
		for _, entry := range s.terminals {
			if req.Terminal != nil && entry.term.Address != *req.Terminal && (entry.term.Name == nil || *entry.term.Name != *req.Terminal) {
				continue
			}
			if req.ChildrenOf != nil && (entry.term.Parent == nil || *entry.term.Parent != *req.ChildrenOf) {
				continue
			}
			if len(req.Labels) > 0 && !matchesLabels(entry.term.Labels, req.Labels) {
				continue
			}
			out = append(out, cloneTerminal(entry.term))
		}
	}
	return map[string]any{
		"seq":       s.eventSeq,
		"terminals": out,
	}, nil
}

// handleNeedsFramed rejects framed-only methods on the plain-mode fake server.
func (s *Server) handleNeedsFramed(_ context.Context, _ json.RawMessage) (any, error) {
	return nil, makeRPCError(-32000, herdrcore.KindNeedsFramed, "method requires framed mode", "")
}

// handleTerminalPut handles `terminal.put`.
func (s *Server) handleTerminalPut(_ context.Context, params json.RawMessage) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkInjectedError("terminal.put"); err != nil {
		return nil, err
	}
	var req struct {
		Terminal string `json:"terminal"`
		Name     string `json:"name"`
		Data     string `json:"data"`
	}
	_ = json.Unmarshal(params, &req)
	entry := s.lookupTerminalLocked(req.Terminal)
	if entry == nil {
		return nil, makeRPCError(-32000, herdrcore.KindNotFound, "no terminal "+req.Terminal, "")
	}
	if entry.term.State != herdrcore.TerminalStateLive {
		return nil, makeRPCError(-32000, herdrcore.KindFinished, "terminal is finished", "")
	}
	raw, err := base64.StdEncoding.DecodeString(req.Data)
	if err != nil {
		return nil, makeRPCError(-32602, herdrcore.KindInvalidParams, "invalid base64", "")
	}
	if s.putFiles[entry.term.Address] == nil {
		s.putFiles[entry.term.Address] = make(map[string][]byte)
	}
	s.putFiles[entry.term.Address][req.Name] = raw
	return herdrcore.PutResult{
		Path:  "/fake/" + entry.term.Address + "/" + req.Name,
		Bytes: uint64(len(raw)),
	}, nil
}

// handleFileRead handles `file.read`.
func (s *Server) handleFileRead(_ context.Context, params json.RawMessage) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkInjectedError("file.read"); err != nil {
		return nil, err
	}
	var req struct {
		Path   string  `json:"path"`
		Offset *uint64 `json:"offset"`
		Limit  *uint64 `json:"limit"`
	}
	_ = json.Unmarshal(params, &req)
	raw, ok := s.files[req.Path]
	if !ok {
		return nil, makeRPCError(-32000, herdrcore.KindNotFound, "file not found", "")
	}
	if !utf8.Valid(raw) {
		return nil, makeRPCError(-32000, herdrcore.KindNotText, "file is not valid utf-8 text", "")
	}
	text := string(raw)
	lines := strings.SplitAfter(text, "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	total := uint64(len(lines))
	first := uint64(1)
	if req.Offset != nil && *req.Offset > 0 {
		first = *req.Offset
	}
	if first > total {
		return herdrcore.FileReadResult{Text: "", First: first, Last: 0, Lines: total}, nil
	}
	last := total
	if req.Limit != nil && first-1+*req.Limit < last {
		last = first - 1 + *req.Limit
	}
	return herdrcore.FileReadResult{
		Text:  strings.Join(lines[first-1:last], ""),
		First: first,
		Last:  last,
		Lines: total,
	}, nil
}

// handleFileWrite handles `file.write`.
func (s *Server) handleFileWrite(_ context.Context, params json.RawMessage) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkInjectedError("file.write"); err != nil {
		return nil, err
	}
	var req struct {
		Path string `json:"path"`
		Data string `json:"data"`
	}
	_ = json.Unmarshal(params, &req)
	raw, err := base64.StdEncoding.DecodeString(req.Data)
	if err != nil {
		return nil, makeRPCError(-32602, herdrcore.KindInvalidParams, "invalid base64", "")
	}
	s.files[req.Path] = raw
	return herdrcore.FileResult{
		Path:  req.Path,
		Bytes: uint64(len(raw)),
	}, nil
}

// handleFileEdit handles `file.edit`.
func (s *Server) handleFileEdit(_ context.Context, params json.RawMessage) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkInjectedError("file.edit"); err != nil {
		return nil, err
	}
	var req struct {
		Path  string               `json:"path"`
		Edits []herdrcore.FileEdit `json:"edits"`
	}
	_ = json.Unmarshal(params, &req)
	raw, ok := s.files[req.Path]
	if !ok {
		return nil, makeRPCError(-32000, herdrcore.KindNotFound, "file not found", "")
	}
	if !utf8.Valid(raw) {
		return nil, makeRPCError(-32000, herdrcore.KindNotText, "file is not text", "")
	}
	content := string(raw)
	for _, ed := range req.Edits {
		if ed.Old == "" || strings.Count(content, ed.Old) != 1 {
			return nil, makeRPCError(-32000, herdrcore.KindEditFailed, "edit old text must match once", "")
		}
		content = strings.Replace(content, ed.Old, ed.New, 1)
	}
	updated := []byte(content)
	s.files[req.Path] = updated
	return herdrcore.FileResult{
		Path:  req.Path,
		Bytes: uint64(len(updated)),
	}, nil
}

// handleDocGet handles `doc.get`.
func (s *Server) handleDocGet(_ context.Context, params json.RawMessage) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkInjectedError("doc.get"); err != nil {
		return nil, err
	}
	var req struct {
		Name string `json:"name"`
	}
	_ = json.Unmarshal(params, &req)
	entry, ok := s.docs[req.Name]
	if !ok {
		return herdrcore.DocGetResult{Value: json.RawMessage("null"), Version: 0}, nil
	}
	return herdrcore.DocGetResult{
		Value:   append(json.RawMessage(nil), entry.value...),
		Version: entry.version,
	}, nil
}

// handleDocSet handles `doc.set` with optimistic version conflict checking.
func (s *Server) handleDocSet(_ context.Context, params json.RawMessage) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkInjectedError("doc.set"); err != nil {
		return nil, err
	}
	var req struct {
		Name    string          `json:"name"`
		Value   json.RawMessage `json:"value"`
		Version uint64          `json:"version"`
	}
	_ = json.Unmarshal(params, &req)
	entry, ok := s.docs[req.Name]
	var currentVersion uint64
	if ok {
		currentVersion = entry.version
	}
	if req.Version != currentVersion {
		return nil, makeRPCError(-32000, herdrcore.KindConflict, "document version mismatch", "")
	}
	nextVersion := currentVersion + 1
	val := append(json.RawMessage(nil), req.Value...)
	if len(val) == 0 {
		val = json.RawMessage("null")
	}
	s.docs[req.Name] = &docEntry{value: val, version: nextVersion}
	return herdrcore.DocSetResult{Version: nextVersion}, nil
}

// handleMachineAdd handles `machine.add`.
func (s *Server) handleMachineAdd(_ context.Context, params json.RawMessage) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkInjectedError("machine.add"); err != nil {
		return nil, err
	}
	var req struct {
		Name      *string `json:"name"`
		Session   *string `json:"session"`
		Target    *string `json:"target"`
		Temporary bool    `json:"temporary"`
		Via       *string `json:"via"`
	}
	_ = json.Unmarshal(params, &req)
	target := ""
	isVia := false
	if req.Via != nil && *req.Via != "" {
		target = *req.Via
		isVia = true
	} else if req.Target != nil {
		target = *req.Target
	}
	name := target
	if req.Name != nil && *req.Name != "" {
		name = *req.Name
	}
	if _, exists := s.machines[name]; exists {
		return nil, makeRPCError(-32000, herdrcore.KindNameTaken, "machine name already taken", "")
	}
	m := herdrcore.MachineView{
		Name:      name,
		Target:    target,
		ID:        "machine-" + name,
		Host:      name,
		Version:   s.version,
		State:     herdrcore.MachineConnected,
		Session:   req.Session,
		Temporary: req.Temporary,
		Via:       isVia,
	}
	s.machines[name] = m
	return herdrcore.Machine{
		Name:      m.Name,
		Target:    m.Target,
		ID:        m.ID,
		Host:      m.Host,
		Version:   m.Version,
		Session:   m.Session,
		Temporary: m.Temporary,
		Via:       m.Via,
	}, nil
}

// handleMachineList handles `machine.list`.
func (s *Server) handleMachineList(_ context.Context, _ json.RawMessage) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkInjectedError("machine.list"); err != nil {
		return nil, err
	}
	names := make([]string, 0, len(s.machines))
	for name := range s.machines {
		names = append(names, name)
	}
	slices.Sort(names)
	list := make([]herdrcore.MachineView, 0, len(names))
	for _, name := range names {
		list = append(list, s.machines[name])
	}
	return herdrcore.MachineListResult{Machines: list}, nil
}

// handleMachineConnect handles `machine.connect`.
func (s *Server) handleMachineConnect(_ context.Context, params json.RawMessage) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkInjectedError("machine.connect"); err != nil {
		return nil, err
	}
	var req struct {
		Machine string `json:"machine"`
	}
	_ = json.Unmarshal(params, &req)
	m, ok := s.machines[req.Machine]
	if !ok {
		return nil, makeRPCError(-32000, herdrcore.KindMachineUnknown, "unknown machine "+req.Machine, "")
	}
	m.State = herdrcore.MachineConnected
	s.machines[req.Machine] = m
	return m, nil
}

// handleMachineRename handles `machine.rename`.
func (s *Server) handleMachineRename(_ context.Context, params json.RawMessage) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkInjectedError("machine.rename"); err != nil {
		return nil, err
	}
	var req struct {
		Machine string `json:"machine"`
		NewName string `json:"new_name"`
	}
	_ = json.Unmarshal(params, &req)
	m, ok := s.machines[req.Machine]
	if !ok {
		return nil, makeRPCError(-32000, herdrcore.KindMachineUnknown, "unknown machine "+req.Machine, "")
	}
	if _, taken := s.machines[req.NewName]; taken {
		return nil, makeRPCError(-32000, herdrcore.KindNameTaken, "machine name already taken", "")
	}
	delete(s.machines, req.Machine)
	m.Name = req.NewName
	s.machines[req.NewName] = m
	return herdrcore.Machine{
		Name:      m.Name,
		Target:    m.Target,
		ID:        m.ID,
		Host:      m.Host,
		Version:   m.Version,
		Session:   m.Session,
		Temporary: m.Temporary,
		Via:       m.Via,
	}, nil
}

// handleMachineRemove handles `machine.rm`.
func (s *Server) handleMachineRemove(_ context.Context, params json.RawMessage) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkInjectedError("machine.rm"); err != nil {
		return nil, err
	}
	var req struct {
		Machine string `json:"machine"`
	}
	_ = json.Unmarshal(params, &req)
	if _, ok := s.machines[req.Machine]; !ok {
		return nil, makeRPCError(-32000, herdrcore.KindMachineUnknown, "unknown machine "+req.Machine, "")
	}
	delete(s.machines, req.Machine)
	return herdrcore.RemoveResult{Removed: req.Machine}, nil
}

// handleMachineExec handles `machine.exec`.
func (s *Server) handleMachineExec(_ context.Context, params json.RawMessage) (any, error) {
	s.mu.Lock()
	if err := s.checkInjectedError("machine.exec"); err != nil {
		s.mu.Unlock()
		return nil, err
	}
	handler := s.execHandler
	s.mu.Unlock()

	var req struct {
		Argv  []string `json:"argv"`
		Input *string  `json:"input"`
	}
	_ = json.Unmarshal(params, &req)
	var input []byte
	if req.Input != nil {
		raw, err := base64.StdEncoding.DecodeString(*req.Input)
		if err != nil {
			return nil, makeRPCError(-32602, herdrcore.KindInvalidParams, "invalid base64 input", "")
		}
		input = raw
	}
	if handler != nil {
		return handler(req.Argv, input)
	}
	zero := int32(0)
	return herdrcore.ExecResult{
		Code:   &zero,
		Stdout: []byte{},
		Stderr: []byte{},
		MS:     1,
	}, nil
}

// matchesLabels reports whether termLabels contains every key/value in filter.
func matchesLabels(termLabels, filter map[string]string) bool {
	for k, v := range filter {
		if termLabels[k] != v {
			return false
		}
	}
	return true
}

// cloneTerminal returns a shallow copy of t with cloned Labels and Argv slices.
func cloneTerminal(t herdrcore.Terminal) herdrcore.Terminal {
	cp := t
	if t.Labels != nil {
		cp.Labels = maps.Clone(t.Labels)
	}
	if t.Argv != nil {
		cp.Argv = append([]string(nil), t.Argv...)
	}
	return cp
}
