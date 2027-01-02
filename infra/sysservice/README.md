# `infra/sysservice`: Instalador e Gestor de Serviço do Sistema Operacional em Go

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/sysservice.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/sysservice)

O pacote `sysservice` (`github.com/promovaweb/go-sdk/infra/sysservice`) permite que qualquer aplicação ou CLI em Go gere manifestos nativos e gerencie o ciclo de vida de serviços do sistema operacional no **Linux (`systemd`)** e no **macOS (`launchd`)**, usando 100% da biblioteca padrão do Go.

---

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/sysservice
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/sysservice`
- **Pacote Go:** `sysservice`
- **Versão mínima do Go:** `go 1.27`
- **Dependências externas:** zero. Apenas biblioteca padrão pura do Go (`os`, `os/exec`, `encoding/xml`, `path/filepath`, `regexp`, `runtime`, `sort`, `strconv`, `strings`, `sync`).
- **CGO:** não utilizado.

---

## Principais Recursos

1. **Especificação Tipada e Validada (`ServiceSpec`):**
   - `Name` validado estritamente contra `^[a-zA-Z0-9._-]+$` e sem `..` (evita path traversal).
   - `DisplayName`, `Description`, `Executable`, `Args`, `WorkingDir`, `Env`.
   - `UserScope`: escopo de usuário (`systemd --user` / `~/Library/LaunchAgents`) sem exigir privilégios de `root`, ou escopo de sistema (`/etc/systemd/system` / `/Library/LaunchDaemons`).
   - `RestartPolicy`: `always`, `on-failure` (padrão) ou `no`, com atraso opcional `RestartSec`.
   - `StdoutLog` e `StderrLog` para redirecionamento de logs.
2. **Geradores de Manifesto Seguros:**
   - `RenderSystemdUnit(spec)`: gera unit `.service` escapando `%` como `%%`, citando argumentos com espaços ou caracteres especiais e rejeitando `\r`, `\n` e `\x00`.
   - `RenderLaunchdPlist(spec)`: gera `.plist` XML válido com escape completo via `encoding/xml`.
3. **Execução Direta Sem Shell (`CommandRunner`):**
   - `ExecRunner` executa `systemctl` e `launchctl` diretamente via `os/exec.CommandContext`, sem `sh -c`.
   - `FakeRunner` thread-safe registra chamadas em memória e permite testar o ciclo completo 100% offline.
4. **Ciclo de Vida Completo (`Manager`):**
   - Opções funcionais: `WithPlatform`, `WithRunner`, `WithUnitDir`, `WithDryRun`.
   - Operações: `Install`, `Uninstall`, `Start`, `Stop`, `Restart`, `Status` e `UnitPath`.
   - No modo `DryRun`, valida a especificação e resolve caminhos sem gravar arquivos nem invocar comandos do SO.

---

## Segurança e Escapamento

- **Prevenção de injeção de diretivas:** qualquer campo com `\r`, `\n` ou byte nulo (`\x00`) é rejeitado antes de renderizar o arquivo.
- **Chaves de ambiente estritas:** chaves de `Env` precisam obedecer `^[a-zA-Z_][a-zA-Z0-9_]*$`.
- **Path traversal bloqueado:** nomes contendo `/`, `\`, espaços ou `..` retornam `ErrInvalidName`.
- **XML bem-formado:** valores no `.plist` passam por `xml.EscapeText`, garantindo compatibilidade mesmo com `&`, `<`, `>` e aspas.
- **Sem shell:** nenhum comando é interpolado em strings de shell.

---

## Exemplos de Uso

### 1. Gerando uma Unit `systemd` para Linux

```go
package main

import (
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/infra/sysservice"
)

func main() {
	spec := sysservice.ServiceSpec{
		Name:          "minha-api",
		Description:   "API interna da Promovaweb",
		Executable:    "/usr/local/bin/minha-api",
		Args:          []string{"--port", "8080"},
		WorkingDir:    "/var/lib/minha-api",
		Env:           map[string]string{"APP_ENV": "production"},
		UserScope:     true,
		RestartPolicy: sysservice.RestartAlways,
		RestartSec:    5,
		StdoutLog:     "/var/log/minha-api.out.log",
		StderrLog:     "/var/log/minha-api.err.log",
	}

	unit, err := sysservice.RenderSystemdUnit(spec)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(unit)
}
```

### 2. Gerando um `.plist` `launchd` para macOS

```go
package main

import (
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/infra/sysservice"
)

func main() {
	spec := sysservice.ServiceSpec{
		Name:          "com.promovaweb.worker",
		Executable:    "/usr/local/bin/worker",
		Args:          []string{"--queue", "emails"},
		Env:           map[string]string{"CALLBACK_URL": "https://example.com/?a=1&b=2"},
		UserScope:     true,
		RestartPolicy: sysservice.RestartOnFailure,
		RestartSec:    10,
	}

	plist, err := sysservice.RenderLaunchdPlist(spec)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(plist)
}
```

### 3. Instalando e Gerenciando com `Manager` (e modo `DryRun`)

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
	mgr := sysservice.NewManager(
		sysservice.WithDryRun(true),
	)

	spec := sysservice.ServiceSpec{
		Name:          "promovaweb-sync",
		Executable:    "/usr/local/bin/promovaweb-sync",
		UserScope:     true,
		RestartPolicy: sysservice.RestartAlways,
	}

	if err := mgr.Install(ctx, spec); err != nil {
		log.Fatal(err)
	}

	status, err := mgr.Status(ctx, spec.Name, true)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Unidade: %s | Instalado: %v\n", status.UnitPath, status.Installed)
}
```

### 4. Testando 100% Offline com `FakeRunner`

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
	runner := sysservice.NewFakeRunner(func(_ context.Context, name string, args ...string) ([]byte, error) {
		if name == "systemctl" && len(args) > 1 && args[1] == "show" {
			return []byte("ActiveState=active\nUnitFileState=enabled\nMainPID=1234\n"), nil
		}
		return nil, nil
	})

	mgr := sysservice.NewManager(
		sysservice.WithPlatform(sysservice.PlatformLinux),
		sysservice.WithRunner(runner),
		sysservice.WithUnitDir("/tmp/fake-systemd"),
	)

	status, err := mgr.Status(ctx, "promovaweb-sync", true)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Running=%v Enabled=%v PID=%d Chamadas=%d\n",
		status.Running, status.Enabled, status.PID, len(runner.Calls()))
}
```

---

## Executando os Testes Offline

Os testes usam apenas `FakeRunner` e `t.TempDir()`, sem nunca invocar `systemctl` ou `launchctl` reais:

```bash
GOWORK=off go vet ./...
GOWORK=off go test -race -v ./...
```

---

## Referência Rápida da API

| Símbolo | Descrição |
| --- | --- |
| `ServiceSpec` | Estrutura de configuração do serviço nativo. |
| `ServiceStatus` | Estado observado (`Installed`, `Running`, `Enabled`, `PID`, `UnitPath`, `RawState`). |
| `RestartPolicy` | `RestartAlways`, `RestartOnFailure`, `RestartNo`. |
| `Platform` | `PlatformLinux`, `PlatformDarwin`. |
| `RenderSystemdUnit` | Gera o conteúdo de um arquivo `.service` para `systemd`. |
| `RenderLaunchdPlist` | Gera o conteúdo de um arquivo `.plist` XML para `launchd`. |
| `CommandRunner` | Interface para execução direta de comandos sem shell. |
| `ExecRunner` | Implementação real sobre `os/exec.CommandContext`. |
| `FakeRunner` | Implementação thread-safe em memória para testes offline. |
| `Manager` | Orquestra `Install`, `Uninstall`, `Start`, `Stop`, `Restart`, `Status` e `UnitPath`. |

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.
