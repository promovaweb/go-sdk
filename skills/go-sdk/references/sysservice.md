# Referência Rápida: `infra/sysservice`

Módulo isolado em Go puro (`github.com/promovaweb/go-sdk/infra/sysservice`, `go 1.27`, zero dependências externas) para instalar e gerenciar aplicações Go como serviços nativos do sistema operacional no **Linux (`systemd`)** e no **macOS (`launchd`)**.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/sysservice
```

## Tipos Principais

- `RestartPolicy`: `RestartAlways` (`"always"`), `RestartOnFailure` (`"on-failure"`, padrão), `RestartNo` (`"no"`).
- `Platform`: `PlatformLinux` (`"linux"`), `PlatformDarwin` (`"darwin"`).
- `ServiceSpec`:
  - `Name`: validado contra `^[a-zA-Z0-9._-]+$` e sem `..`.
  - `DisplayName`, `Description`, `Executable`, `Args []string`, `WorkingDir`.
  - `Env map[string]string`: chaves devem obedecer `^[a-zA-Z_][a-zA-Z0-9_]*$`.
  - `UserScope bool`: `true` usa `systemd --user` / `LaunchAgents`.
  - `RestartPolicy`, `RestartSec int`, `StdoutLog`, `StderrLog`.
- `ServiceStatus`: `Installed`, `Running`, `Enabled`, `PID`, `UnitPath`, `RawState`.

## Renderizadores Seguros

```go
unit, err := sysservice.RenderSystemdUnit(spec)   // .service (escapa %, rejeita \r\n\x00)
plist, err := sysservice.RenderLaunchdPlist(spec) // .plist XML válido via encoding/xml
```

## Execução de Comandos

- `CommandRunner`: interface `Run(ctx context.Context, name string, args ...string) ([]byte, error)`.
- `ExecRunner`: execução direta via `os/exec.CommandContext` sem `sh -c`.
- `FakeRunner`: implementação thread-safe em memória (`NewFakeRunner`, `Calls()`, `Reset()`).

## Ciclo de Vida com `Manager`

```go
mgr := sysservice.NewManager(
	sysservice.WithPlatform(sysservice.PlatformLinux),
	sysservice.WithRunner(sysservice.NewFakeRunner(nil)),
	sysservice.WithUnitDir(dir),
	sysservice.WithDryRun(false),
)

_ = mgr.Install(ctx, spec)
_ = mgr.Start(ctx, spec.Name, spec.UserScope)
_ = mgr.Restart(ctx, spec.Name, spec.UserScope)
status, _ := mgr.Status(ctx, spec.Name, spec.UserScope)
_ = mgr.Stop(ctx, spec.Name, spec.UserScope)
_ = mgr.Uninstall(ctx, spec.Name, spec.UserScope)
path, _ := mgr.UnitPath(spec.Name)
```

## Regras de Segurança

- Nomes com `/`, `\`, espaços ou `..` retornam `ErrInvalidName`.
- Campos com `\r`, `\n` ou `\x00` retornam `ErrInvalidSpec`.
- `RestartSec < 0` ou `RestartPolicy` desconhecida retornam `ErrInvalidSpec`.
- Comandos nunca passam por `sh -c`.

## Testes 100% Offline

Nunca execute `systemctl` ou `launchctl` reais em testes. Use `FakeRunner` e `t.TempDir()`:

```bash
cd infra/sysservice
GOWORK=off go vet ./...
GOWORK=off go test -race -v ./...
```

## Diretórios Padrão

- Linux (`UserScope: true`): `~/.config/systemd/user/<name>.service`
- Linux (`UserScope: false`): `/etc/systemd/system/<name>.service`
- macOS (`UserScope: true`): `~/Library/LaunchAgents/<name>.plist`
- macOS (`UserScope: false`): `/Library/LaunchDaemons/<name>.plist`
