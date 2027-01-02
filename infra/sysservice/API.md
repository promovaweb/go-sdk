# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/sysservice`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 10 tipo(s), 8 função(ões), 12 método(s), 0 constante(s), 3 variável(is)

## Pacote `sysservice`

```go
import "github.com/promovaweb/go-sdk/infra/sysservice"
```

Package sysservice provides a pure standard-library installer and lifecycle
manager for native operating system services on Linux (systemd) and macOS
(launchd).

Applications and CLIs can describe a service with [ServiceSpec], render safe
native unit or plist manifests with [RenderSystemdUnit] and
[RenderLaunchdPlist], and manage installation, startup, shutdown, restart,
and status inspection through [Manager].

All OS commands are executed through the [CommandRunner] interface without
invoking a shell (`sh -c`). Use [FakeRunner] for deterministic offline tests
that never touch the host operating system.

### Variáveis e Erros

- `ErrInvalidName`: ErrInvalidName indicates that a service name contains disallowed characters.
- `ErrInvalidSpec`: ErrInvalidSpec indicates that a ServiceSpec failed validation.
- `ErrUnsupportedPlatform`: ErrUnsupportedPlatform indicates that a requested platform is not supported.

### Funções

```go
func RenderLaunchdPlist(spec ServiceSpec) (string, error)
```

- **Parâmetros:** `spec ServiceSpec`
- **Retornos:** `string`, `error`

RenderLaunchdPlist generates a valid macOS launchd XML property list (.plist)
from spec. All string values are safely XML-escaped.

```go
func RenderSystemdUnit(spec ServiceSpec) (string, error)
```

- **Parâmetros:** `spec ServiceSpec`
- **Retornos:** `string`, `error`

RenderSystemdUnit generates a systemd .service unit file from spec.
It validates spec and prevents directive injection via newlines or NUL bytes.

### Tipos

#### `type CommandRunner` (interface)

```go
type CommandRunner interface {
	Run(ctx context.Context, name string, args ...string) ([]byte, error)
}
```

CommandRunner executes external OS service management commands directly
without invoking a shell.

**Métodos da interface:**

- `Run` (`func(ctx context.Context, name string, args ...string) ([]byte, error)`)

#### `type ExecRunner` (struct)

```go
type ExecRunner struct{}
```

ExecRunner executes commands directly via os/exec without using `sh -c`.

**Métodos:**

```go
func (ExecRunner) Run(ctx context.Context, name string, args ...string) ([]byte, error)
```

- **Parâmetros:** `ctx context.Context`, `name string`, `args ...string`
- **Retornos:** `[]byte`, `error`

Run executes name with args directly via exec.CommandContext and returns the
combined stdout and stderr output.

#### `type FakeRunner` (struct)

```go
type FakeRunner struct {
	mu      sync.Mutex
	calls   []RecordedCall
	handler func(ctx context.Context, name string, args ...string) ([]byte, error)
}
```

FakeRunner is a thread-safe in-memory CommandRunner intended for offline unit
tests that must never touch the host operating system.

**Construtores:**

```go
func NewFakeRunner(handler func(ctx context.Context, name string, args ...string) ([]byte, error)) *FakeRunner
```

- **Parâmetros:** `handler func(ctx context.Context, name string, args ...string) ([]byte, error)`
- **Retornos:** `*FakeRunner`

NewFakeRunner returns a new FakeRunner. If handler is nil, commands succeed
with empty output.

**Métodos:**

```go
func (f *FakeRunner) Calls() []RecordedCall
```

- **Retornos:** `[]RecordedCall`

Calls returns a snapshot copy of all recorded invocations.

```go
func (f *FakeRunner) Reset()
```

Reset clears all recorded invocations.

```go
func (f *FakeRunner) Run(ctx context.Context, name string, args ...string) ([]byte, error)
```

- **Parâmetros:** `ctx context.Context`, `name string`, `args ...string`
- **Retornos:** `[]byte`, `error`

Run records the invocation and delegates to the configured handler, if any.

#### `type Manager` (struct)

```go
type Manager struct {
	platform Platform
	runner   CommandRunner
	unitDir  string
	dryRun   bool
}
```

Manager installs, removes, controls, and inspects native OS services on Linux
(systemd) and macOS (launchd).

**Construtores:**

```go
func NewManager(opts ...Option) *Manager
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Manager`

NewManager creates a Manager configured with the supplied options.

**Métodos:**

```go
func (m *Manager) Install(ctx context.Context, spec ServiceSpec) error
```

- **Parâmetros:** `ctx context.Context`, `spec ServiceSpec`
- **Retornos:** `error`

Install renders the native unit or plist file, writes it to disk, reloads the
service manager, and enables the service.

```go
func (m *Manager) Restart(ctx context.Context, name string, userScope bool) error
```

- **Parâmetros:** `ctx context.Context`, `name string`, `userScope bool`
- **Retornos:** `error`

Restart restarts the named service.

```go
func (m *Manager) Start(ctx context.Context, name string, userScope bool) error
```

- **Parâmetros:** `ctx context.Context`, `name string`, `userScope bool`
- **Retornos:** `error`

Start starts the named service.

```go
func (m *Manager) Status(ctx context.Context, name string, userScope bool) (ServiceStatus, error)
```

- **Parâmetros:** `ctx context.Context`, `name string`, `userScope bool`
- **Retornos:** `ServiceStatus`, `error`

Status inspects the installation and runtime state of the named service.

```go
func (m *Manager) Stop(ctx context.Context, name string, userScope bool) error
```

- **Parâmetros:** `ctx context.Context`, `name string`, `userScope bool`
- **Retornos:** `error`

Stop stops the named service.

```go
func (m *Manager) Uninstall(ctx context.Context, name string, userScope bool) error
```

- **Parâmetros:** `ctx context.Context`, `name string`, `userScope bool`
- **Retornos:** `error`

Uninstall disables/unloads the service and removes its unit or plist file.

```go
func (m *Manager) UnitPath(name string) (string, error)
```

- **Parâmetros:** `name string`
- **Retornos:** `string`, `error`

UnitPath returns the resolved filesystem path for the named service's unit
or plist file.

#### `type Option` (named)

```go
type Option func(*Manager)
```

Option configures a Manager instance.

**Construtores:**

```go
func WithDryRun(dryRun bool) Option
```

- **Parâmetros:** `dryRun bool`
- **Retornos:** `Option`

WithDryRun toggles dry-run mode. When enabled, Manager performs validation
and path resolution without writing/removing files or executing OS commands.

```go
func WithPlatform(p Platform) Option
```

- **Parâmetros:** `p Platform`
- **Retornos:** `Option`

WithPlatform overrides the target platform (defaults to runtime.GOOS).

```go
func WithRunner(r CommandRunner) Option
```

- **Parâmetros:** `r CommandRunner`
- **Retornos:** `Option`

WithRunner sets the CommandRunner used to invoke systemctl/launchctl.

```go
func WithUnitDir(dir string) Option
```

- **Parâmetros:** `dir string`
- **Retornos:** `Option`

WithUnitDir overrides the directory where unit (.service) or plist (.plist)
files are written and looked up.

#### `type Platform` (named)

```go
type Platform string
```

Platform identifies the target operating system service manager.

#### `type RecordedCall` (struct)

```go
type RecordedCall struct {
	Name string
	Args []string
}
```

RecordedCall stores a single invocation recorded by FakeRunner.

**Campos:**

- `Name` (`string`)
- `Args` (`[]string`)

#### `type RestartPolicy` (named)

```go
type RestartPolicy string
```

RestartPolicy controls whether and when the service manager restarts the
service process after it exits.

#### `type ServiceSpec` (struct)

```go
type ServiceSpec struct {
	// Name is the unique service identifier (must match ^[a-zA-Z0-9._-]+$).
	Name string
	// DisplayName is an optional human-readable label.
	DisplayName string
	// Description explains the purpose of the service (used by systemd).
	Description string
	// Executable is the path to the service binary.
	Executable string
	// Args are optional command-line arguments passed to Executable.
	Args []string
	// WorkingDir is the optional working directory for the service process.
	WorkingDir string
	// Env defines optional environment variables for the service process.
	Env map[string]string
	// UserScope installs the service for the current user (systemd --user / LaunchAgents)
	// rather than system-wide.
	UserScope bool
	// RestartPolicy defines the restart strategy. Defaults to RestartOnFailure when empty.
	RestartPolicy RestartPolicy
	// RestartSec is the delay in seconds before restarting (must be >= 0).
	RestartSec int
	// StdoutLog is an optional file path for standard output logs.
	StdoutLog string
	// StderrLog is an optional file path for standard error logs.
	StderrLog string
}
```

ServiceSpec describes a native OS service definition for systemd or launchd.

**Campos:**

- `Name` (`string`): Name is the unique service identifier (must match ^[a-zA-Z0-9._-]+$).
- `DisplayName` (`string`): DisplayName is an optional human-readable label.
- `Description` (`string`): Description explains the purpose of the service (used by systemd).
- `Executable` (`string`): Executable is the path to the service binary.
- `Args` (`[]string`): Args are optional command-line arguments passed to Executable.
- `WorkingDir` (`string`): WorkingDir is the optional working directory for the service process.
- `Env` (`map[string]string`): Env defines optional environment variables for the service process.
- `UserScope` (`bool`): UserScope installs the service for the current user (systemd --user / LaunchAgents)
- `RestartPolicy` (`RestartPolicy`): RestartPolicy defines the restart strategy. Defaults to RestartOnFailure when empty.
- `RestartSec` (`int`): RestartSec is the delay in seconds before restarting (must be >= 0).
- `StdoutLog` (`string`): StdoutLog is an optional file path for standard output logs.
- `StderrLog` (`string`): StderrLog is an optional file path for standard error logs.

**Métodos:**

```go
func (s ServiceSpec) Validate() error
```

- **Retornos:** `error`

Validate checks that s contains safe and valid values for rendering and
lifecycle management.

#### `type ServiceStatus` (struct)

```go
type ServiceStatus struct {
	// Installed reports whether the unit or plist file exists on disk.
	Installed bool
	// Running reports whether the service is currently active/running.
	Running bool
	// Enabled reports whether the service is enabled to start automatically.
	Enabled bool
	// PID is the main process ID if running and available, otherwise 0.
	PID int
	// UnitPath is the resolved filesystem path for the unit or plist file.
	UnitPath string
	// RawState holds the raw status output returned by the service manager.
	RawState string
}
```

ServiceStatus captures the observed runtime and installation state of a service.

**Campos:**

- `Installed` (`bool`): Installed reports whether the unit or plist file exists on disk.
- `Running` (`bool`): Running reports whether the service is currently active/running.
- `Enabled` (`bool`): Enabled reports whether the service is enabled to start automatically.
- `PID` (`int`): PID is the main process ID if running and available, otherwise 0.
- `UnitPath` (`string`): UnitPath is the resolved filesystem path for the unit or plist file.
- `RawState` (`string`): RawState holds the raw status output returned by the service manager.

