package herdrcore

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"strconv"
	"strings"
	"time"
)

const (
	// ProtocolGeneration is the herdr-core JSON-RPC protocol generation spoken
	// by this SDK.
	ProtocolGeneration uint32 = 1

	// DefaultTimeout is the default per-call timeout applied when a caller's
	// context does not carry a tighter deadline.
	DefaultTimeout = 30 * time.Second

	// DefaultMaxMessageBytes is the default maximum size in bytes for a single
	// JSON-RPC message on the wire (16 MiB, matching the herdr-core protocol
	// frame limit so 8 MiB base64 payloads fit on both request and response).
	DefaultMaxMessageBytes = 16 << 20
)

// transportMode identifies which connection transport a Client uses.
type transportMode int

const (
	// modeUnixSocket connects directly to a local herdr-core Unix socket.
	modeUnixSocket transportMode = iota
	// modeHCConnect spawns `hc connect` over stdin/stdout.
	modeHCConnect
	// modeCommand spawns an arbitrary command speaking JSON-RPC over stdin/stdout.
	modeCommand
	// modeDialFunc opens connections via a caller-supplied dialer (for tests).
	modeDialFunc
)

// config holds validated Client configuration built from Option functions.
type config struct {
	// mode selects how the Client connects to herdr-core.
	mode transportMode
	// socketPath overrides Unix socket path discovery when non-empty.
	socketPath string
	// session selects the herdr-core session name (default "default").
	session string
	// hcPath is the `hc` executable path used by modeHCConnect.
	hcPath string
	// commandProgram is the executable used by modeCommand.
	commandProgram string
	// commandArgs holds separate arguments passed to commandProgram.
	commandArgs []string
	// processEnv holds explicit environment variables for subprocess transports.
	processEnv []string
	// dialFunc opens a net.Conn for modeDialFunc.
	dialFunc func(ctx context.Context) (net.Conn, error)
	// autoStart permits local modeHCConnect to start a stopped core.
	autoStart bool
	// verifyOwner checks Unix socket ownership and directory permissions.
	verifyOwner bool
	// autoHello runs the hello handshake automatically when opening a connection.
	autoHello bool
	// timeout is the default per-call timeout.
	timeout time.Duration
	// maxMessageBytes bounds each JSON-RPC message frame in bytes.
	maxMessageBytes int
	// logger receives debug logs when non-nil (never logs env or sent text).
	logger *slog.Logger
	// randReader supplies random bytes for generated transfer IDs (nil uses rand.Reader).
	randReader io.Reader
	// backoffWait overrides reconnect backoff wait when non-nil (internal testing).
	backoffWait func(ctx context.Context, delay time.Duration) bool
}

// Option configures a [Client].
type Option func(*config) error

// WithSocketPath configures the Client to connect directly to a herdr-core
// Unix domain socket at path. Connecting never starts a stopped core.
func WithSocketPath(path string) Option {
	return func(c *config) error {
		trimmed := strings.TrimSpace(path)
		if trimmed == "" {
			return fmt.Errorf("%w: socket path must not be empty", ErrInvalidParams)
		}
		c.mode = modeUnixSocket
		c.socketPath = trimmed
		return nil
	}
}

// WithSession selects the herdr-core session name (equivalent to HC_SESSION).
// When used with Unix sockets, it selects `<session>.sock`; when used with
// [WithHCConnect], it passes `--session <session>`.
func WithSession(session string) Option {
	return func(c *config) error {
		trimmed := strings.TrimSpace(session)
		if err := validateSessionName(trimmed); err != nil {
			return err
		}
		c.session = trimmed
		return nil
	}
}

// WithHCConnect configures the Client to speak JSON-RPC 2.0 over stdin/stdout
// by spawning `hc connect` (using hcPath, or "hc" when empty).
//
// Because `hc connect` starts a stopped core on its own, on Unix the SDK probes
// the local socket first and returns [ErrCoreNotRunning] if no core is running
// unless [WithAutoStart](true) is also provided. On platforms without local
// Unix socket probing (such as Windows), [WithHCConnect] refuses to spawn `hc`
// and returns [ErrUnsupportedPlatform] unless [WithAutoStart](true) is passed.
func WithHCConnect(hcPath string) Option {
	return func(c *config) error {
		c.mode = modeHCConnect
		c.hcPath = strings.TrimSpace(hcPath)
		if c.hcPath == "" {
			c.hcPath = "hc"
		}
		return nil
	}
}

// WithCommand configures the Client to speak JSON-RPC 2.0 over stdin/stdout
// with a child process started using program and separate args (never via a
// shell). This supports both test fakes and remote wrappers such as
// `WithCommand("ssh", "box", "hc", "connect")`.
//
// Note: if the command invokes `hc connect` on a local or remote host, `hc`
// itself may start a stopped core there because the SDK cannot probe arbitrary
// commands beforehand.
func WithCommand(program string, args ...string) Option {
	return func(c *config) error {
		trimmed := strings.TrimSpace(program)
		if trimmed == "" {
			return fmt.Errorf("%w: command program must not be empty", ErrInvalidParams)
		}
		c.mode = modeCommand
		c.commandProgram = trimmed
		c.commandArgs = append([]string(nil), args...)
		return nil
	}
}

// SSHOption configures [WithSSH].
type SSHOption func(*sshConfig) error

// sshConfig holds validated SSH transport settings.
type sshConfig struct {
	// binary is the local ssh executable (default "ssh").
	binary string
	// port is an optional TCP port passed with -p.
	port int
	// identityFile is an optional private key path passed with -i.
	identityFile string
	// knownHostsFile is an optional known_hosts file path.
	knownHostsFile string
	// remoteHC is the remote hc binary name (default "hc").
	remoteHC string
	// session is an optional remote --session argument for `hc connect`.
	session string
	// connectTimeoutSeconds is the SSH ConnectTimeout option (default 10).
	connectTimeoutSeconds int
}

// WithSSHBinary sets the local ssh executable path used by [WithSSH].
func WithSSHBinary(path string) SSHOption {
	return func(s *sshConfig) error {
		trimmed := strings.TrimSpace(path)
		if trimmed == "" {
			return fmt.Errorf("%w: ssh binary path must not be empty", ErrInvalidParams)
		}
		s.binary = trimmed
		return nil
	}
}

// WithSSHPort sets the TCP port passed to ssh via -p.
func WithSSHPort(port int) SSHOption {
	return func(s *sshConfig) error {
		if port < 1 || port > 65535 {
			return fmt.Errorf("%w: ssh port %d must be between 1 and 65535", ErrInvalidParams, port)
		}
		s.port = port
		return nil
	}
}

// WithSSHIdentityFile sets the private key file passed to ssh via -i.
// Paths containing whitespace, NUL, or '%' are rejected to prevent ssh option
// token expansion.
func WithSSHIdentityFile(path string) SSHOption {
	return func(s *sshConfig) error {
		if err := validateSSHFilePath("identity file", path); err != nil {
			return err
		}
		s.identityFile = path
		return nil
	}
}

// WithSSHKnownHostsFile sets the UserKnownHostsFile option for ssh.
// Paths containing whitespace, NUL, or '%' are rejected.
func WithSSHKnownHostsFile(path string) SSHOption {
	return func(s *sshConfig) error {
		if err := validateSSHFilePath("known hosts file", path); err != nil {
			return err
		}
		s.knownHostsFile = path
		return nil
	}
}

// WithSSHRemoteHC sets the remote hc executable name invoked over SSH.
func WithSSHRemoteHC(name string) SSHOption {
	return func(s *sshConfig) error {
		if err := validateSSHToken("remote hc", name); err != nil {
			return err
		}
		s.remoteHC = name
		return nil
	}
}

// WithSSHSession selects the remote herdr-core session passed to
// `hc connect --session <session>`.
func WithSSHSession(session string) SSHOption {
	return func(s *sshConfig) error {
		if err := validateSessionName(session); err != nil {
			return err
		}
		s.session = session
		return nil
	}
}

// WithSSHConnectTimeout sets the SSH ConnectTimeout in seconds.
func WithSSHConnectTimeout(d time.Duration) SSHOption {
	return func(s *sshConfig) error {
		secs := int(d.Seconds())
		if secs < 1 {
			return fmt.Errorf("%w: ssh connect timeout must be at least 1s", ErrInvalidParams)
		}
		s.connectTimeoutSeconds = secs
		return nil
	}
}

// WithSSH configures the Client to connect to a remote herdr-core by spawning
// `ssh` with separate arguments (`BatchMode=yes`, `StrictHostKeyChecking=yes`,
// `ForwardAgent=no`, `ClearAllForwardings=yes`, `--`, target, `hc`, `connect`).
//
// Note: because the remote side executes `hc connect` and the SDK cannot probe
// the remote socket beforehand, connecting over SSH starts the remote
// herdr-core if it is stopped.
func WithSSH(target string, opts ...SSHOption) Option {
	return func(c *config) error {
		if err := validateSSHTarget(target); err != nil {
			return err
		}
		sc := sshConfig{
			binary:                "ssh",
			remoteHC:              "hc",
			connectTimeoutSeconds: 10,
		}
		for _, opt := range opts {
			if opt == nil {
				return errors.New("herdrcore: ssh option must not be nil")
			}
			if err := opt(&sc); err != nil {
				return err
			}
		}

		args := []string{
			"-o", "BatchMode=yes",
			"-o", "StrictHostKeyChecking=yes",
			"-o", "ForwardAgent=no",
			"-o", "ClearAllForwardings=yes",
			"-o", "ConnectTimeout=" + strconv.Itoa(sc.connectTimeoutSeconds),
		}
		if sc.port > 0 {
			args = append(args, "-p", strconv.Itoa(sc.port))
		}
		if sc.identityFile != "" {
			args = append(args, "-i", sc.identityFile)
		}
		if sc.knownHostsFile != "" {
			args = append(args, "-o", "UserKnownHostsFile="+sc.knownHostsFile)
		}
		args = append(args, "--", target, sc.remoteHC, "connect")
		if sc.session != "" {
			args = append(args, "--session", sc.session)
		}

		c.mode = modeCommand
		c.commandProgram = sc.binary
		c.commandArgs = args
		return nil
	}
}

// WithAutoStart allows local [WithHCConnect] connections to start a stopped
// herdr-core instance. By default (false), connecting never starts the core.
func WithAutoStart(allow bool) Option {
	return func(c *config) error {
		c.autoStart = allow
		return nil
	}
}

// WithVerifySocketOwner enables or disables Unix socket ownership and parent
// directory permission verification before connecting (enabled by default).
func WithVerifySocketOwner(verify bool) Option {
	return func(c *config) error {
		c.verifyOwner = verify
		return nil
	}
}

// WithAutoHello controls whether the Client automatically sends a `hello`
// handshake with [ProtocolGeneration] when opening a connection (enabled by
// default).
func WithAutoHello(enabled bool) Option {
	return func(c *config) error {
		c.autoHello = enabled
		return nil
	}
}

// WithTimeout sets the default per-call timeout used when a caller's context
// has no deadline (default [DefaultTimeout]). Wait operations
// ([TerminalsService.Wait], [TerminalsService.Interrupt], and Run/Send with
// Wait=true) are not cut short by this default: they honor the wait timeout
// (with a grace margin) or the core's own wait timeout unless the caller's
// context carries a deadline.
func WithTimeout(d time.Duration) Option {
	return func(c *config) error {
		if d <= 0 {
			return fmt.Errorf("%w: timeout must be positive", ErrInvalidParams)
		}
		c.timeout = d
		return nil
	}
}

// WithMaxMessageBytes sets the maximum JSON-RPC message size in bytes
// (default [DefaultMaxMessageBytes]).
func WithMaxMessageBytes(n int) Option {
	return func(c *config) error {
		if n <= 0 {
			return fmt.Errorf("%w: max message bytes must be positive", ErrInvalidParams)
		}
		c.maxMessageBytes = n
		return nil
	}
}

// WithLogger configures an optional structured logger for debug events.
// Terminal environment variables and sent text are never written to the logger.
func WithLogger(logger *slog.Logger) Option {
	return func(c *config) error {
		c.logger = logger
		return nil
	}
}

// WithEnv sets an explicit environment slice for subprocess transports
// ([WithHCConnect], [WithCommand], [WithSSH]). When unset, subprocesses
// receive an empty environment rather than inheriting all parent variables.
func WithEnv(env []string) Option {
	return func(c *config) error {
		c.processEnv = append([]string(nil), env...)
		return nil
	}
}

// WithDialFunc configures the Client to open JSON-RPC connections using fn.
// It is primarily used by [github.com/promovaweb/go-sdk/connectors/herdr/herdrcoretest]
// for in-memory net.Pipe tests.
func WithDialFunc(fn func(ctx context.Context) (net.Conn, error)) Option {
	return func(c *config) error {
		if fn == nil {
			return fmt.Errorf("%w: dial func must not be nil", ErrInvalidParams)
		}
		c.mode = modeDialFunc
		c.dialFunc = fn
		return nil
	}
}

// validateSSHTarget checks that target is a safe SSH destination without
// leading dashes, whitespace, or control characters.
func validateSSHTarget(target string) error {
	if target == "" {
		return fmt.Errorf("%w: ssh target must not be empty", ErrInvalidParams)
	}
	if strings.HasPrefix(target, "-") {
		return fmt.Errorf("%w: ssh target must not start with '-'", ErrInvalidParams)
	}
	for _, r := range target {
		if r <= 0x20 || r == 0x7f {
			return fmt.Errorf("%w: ssh target contains invalid character", ErrInvalidParams)
		}
	}
	return nil
}

// validateSSHToken checks a single remote command token for safe characters.
func validateSSHToken(label, value string) error {
	if value == "" {
		return fmt.Errorf("%w: %s must not be empty", ErrInvalidParams, label)
	}
	if strings.HasPrefix(value, "-") {
		return fmt.Errorf("%w: %s must not start with '-'", ErrInvalidParams, label)
	}
	for _, r := range value {
		if r <= 0x20 || r == 0x7f || strings.ContainsRune(";'\"`$|&<>()\\", r) {
			return fmt.Errorf("%w: %s contains invalid character", ErrInvalidParams, label)
		}
	}
	return nil
}

// validateSSHFilePath rejects empty paths, whitespace, NUL, and '%' tokens in
// SSH identity or known_hosts paths.
func validateSSHFilePath(label, path string) error {
	if path == "" {
		return fmt.Errorf("%w: %s must not be empty", ErrInvalidParams, label)
	}
	for _, r := range path {
		if r <= 0x20 || r == 0x7f || r == '%' {
			return fmt.Errorf("%w: %s contains invalid character", ErrInvalidParams, label)
		}
	}
	return nil
}
