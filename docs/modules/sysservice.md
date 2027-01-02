# `infra/sysservice` — Instalador e Gestor de Serviço do SO

O módulo `github.com/promovaweb/go-sdk/infra/sysservice` fornece uma camada em Go puro (100% biblioteca padrão, zero dependências externas, `go 1.27`) para registrar, iniciar, parar, reiniciar, remover e inspecionar aplicações ou CLIs como serviços nativos do sistema operacional no **Linux (`systemd`)** e no **macOS (`launchd`)**.

## Motivação

Aplicações e CLIs de longa duração frequentemente precisam ser executadas em segundo plano com reinício automático após falhas ou inicialização junto ao sistema. Em vez de manter templates frágeis em shell script, o `sysservice` centraliza:

- validação estrita da especificação (`ServiceSpec`);
- renderização segura de arquivos `.service` e `.plist`;
- execução direta de comandos sem `sh -c` através de `CommandRunner`;
- testabilidade completa offline com `FakeRunner` e `t.TempDir()`.

## Arquitetura

- **`types.go`**: define `RestartPolicy` (`always`, `on-failure`, `no`), `Platform` (`linux`, `darwin`), `ServiceSpec`, `ServiceStatus`, erros sentinela (`ErrInvalidSpec`, `ErrInvalidName`, `ErrUnsupportedPlatform`) e `ServiceSpec.Validate()`.
- **`render.go`**: implementa `RenderSystemdUnit` e `RenderLaunchdPlist` com escapamento apropriado para cada formato (`%%` e aspas no `systemd`; `encoding/xml` no `launchd`).
- **`runner.go`**: define a interface `CommandRunner`, a implementação real `ExecRunner` (`os/exec.CommandContext` direto) e o `FakeRunner` thread-safe para testes determinísticos.
- **`manager.go`**: implementa `Manager` com opções funcionais (`WithPlatform`, `WithRunner`, `WithUnitDir`, `WithDryRun`) e métodos `Install`, `Uninstall`, `Start`, `Stop`, `Restart`, `Status` e `UnitPath`.

## Caminhos Padrão por Plataforma e Escopo

| Plataforma | `UserScope: true` | `UserScope: false` | Extensão |
| --- | --- | --- | --- |
| `linux` (`systemd`) | `~/.config/systemd/user/` | `/etc/systemd/system/` | `.service` |
| `darwin` (`launchd`) | `~/Library/LaunchAgents/` | `/Library/LaunchDaemons/` | `.plist` |

Quando `WithUnitDir(dir)` é informado, o `Manager` utiliza `dir` diretamente, o que simplifica testes isolados com `t.TempDir()` e ambientes customizados.

## Segurança

1. **Nomes de serviço restritos:** `Name` deve satisfazer `^[a-zA-Z0-9._-]+$` e não pode conter `..`.
2. **Sem injeção de quebras de linha:** `DisplayName`, `Description`, `Executable`, `WorkingDir`, `StdoutLog`, `StderrLog`, `Args` e valores de `Env` rejeitam `\r`, `\n` e `\x00`.
3. **Chaves de ambiente validadas:** cada chave de `Env` deve satisfazer `^[a-zA-Z_][a-zA-Z0-9_]*$`.
4. **Sem shell intermediário:** `ExecRunner` nunca invoca `sh -c`.

## Exemplo Integrado

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/infra/sysservice"
)

func main() {
	ctx := context.Background()
	mgr := sysservice.NewManager(sysservice.WithDryRun(true))

	spec := sysservice.ServiceSpec{
		Name:          "promovaweb-daemon",
		Description:   "Daemon local da Promovaweb",
		Executable:    "/usr/local/bin/promovaweb-daemon",
		Args:          []string{"serve"},
		WorkingDir:    "/var/lib/promovaweb",
		Env:           map[string]string{"LOG_LEVEL": "info"},
		UserScope:     true,
		RestartPolicy: sysservice.RestartOnFailure,
		RestartSec:    5,
	}

	if err := mgr.Install(ctx, spec); err != nil {
		log.Fatal(err)
	}
	path, err := mgr.UnitPath(spec.Name)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Manifesto resolvido:", path)
}
```

## Política de Reinício (`RestartPolicy`)

- `RestartAlways`: reinicia sempre que o processo encerrar (`Restart=always` no systemd; `<KeepAlive><true/></KeepAlive>` no launchd).
- `RestartOnFailure` (padrão quando vazio): reinicia apenas em saída com erro (`Restart=on-failure` no systemd; `SuccessfulExit: false` no launchd).
- `RestartNo`: desativa reinício automático (`Restart=no` no systemd; `<KeepAlive><false/></KeepAlive>` no launchd).

## Testes

Execute sempre com `GOWORK=off` dentro de `infra/sysservice`:

```bash
GOWORK=off go vet ./...
GOWORK=off go test -race -v ./...
```

Os testes cobrem:

- renderização completa de `.service` (escopo de usuário e sistema) e `.plist` (validação XML real);
- todas as políticas de reinício;
- rejeição de especificações inválidas (`ErrInvalidName`, `ErrInvalidSpec`);
- ciclo de vida completo (`Install`, `Start`, `Restart`, `Status`, `Stop`, `Uninstall`) em Linux e macOS via `FakeRunner`;
- modo `DryRun` sem escrita em disco e sem chamadas ao runner;
- concorrência no `FakeRunner` sob detector de corrida (`-race`).

## Integração em CLIs

Ao adicionar subcomandos como `service install`, `service uninstall`, `service start`, `service stop`, `service restart` e `service status` em uma CLI Go, exponha uma flag `--dry-run` conectada diretamente a `sysservice.WithDryRun`. Isso permite que o usuário inspecione o caminho e valide o manifesto antes de alterar o sistema.

## Boas Práticas

- Prefira `UserScope: true` para agentes e CLIs de usuário final, evitando exigir `sudo`.
- Defina `StdoutLog` e `StderrLog` quando desejar retenção previsível de logs fora do journal.
- Utilize `WithRunner(sysservice.NewFakeRunner(...))` em toda suíte de testes automatizados para nunca depender do init do host.
