<p align="center">
  <a href="https://promovaweb.com">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://promovaweb.com/promovaweb-logo-dark-586.png">
      <img alt="Promovaweb" src="https://promovaweb.com/promovaweb-logo-light-586.png" width="240">
    </picture>
  </a>
</p>

<p align="center">
  <img src="brand/logo/icon.svg" alt="herdr-core SDK para Go" height="96">
</p>

<h1 align="center">herdr-core SDK para Go</h1>

<p align="center">
  <img src="docs/assets/herdr.svg" alt="Herdr" height="48">
</p>

<p align="center">
  SDK da Promovaweb para você integrar o herdr-core no seu sistema desenvolvido em Go.
</p>

<p align="center">
  <a href="https://github.com/promovaweb/go-sdk/connectors/herdr/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/promovaweb/go-sdk/connectors/herdr/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/promovaweb/go-sdk/connectors/herdr/releases/latest"><img alt="Versão" src="https://img.shields.io/github/v/release/promovaweb/herdr-core-sdk-go"></a>
  <a href="https://pkg.go.dev/github.com/promovaweb/go-sdk/connectors/herdr"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/connectors/herdr.svg"></a>
  <a href="LICENSE"><img alt="Licença MIT" src="https://img.shields.io/github/license/promovaweb/herdr-core-sdk-go"></a>
  <a href="https://go.dev"><img alt="Go" src="https://img.shields.io/github/go-mod/go-version/promovaweb/herdr-core-sdk-go"></a>
</p>

<p align="center">
  <a href="https://promovaweb.com/discord"><img alt="Discord: obter ajuda e conversar com a Comunidade" src="https://img.shields.io/badge/Discord-Obter%20ajuda%20e%20conversar%20com%20a%20Comunidade-5865F2?style=for-the-badge&logo=discord&logoColor=white"></a>
</p>

> Este SDK foi criado com o [Go SDK Starter Kit](https://github.com/promovaweb/go-sdk-starter-kit)
> e as skills do [Go SDK Skills](https://github.com/promovaweb/go-sdk-skills),
> e você pode criar o seu próprio SDK em Go seguindo o mesmo modelo.

## Comece com seu agente

Copie o bloco abaixo, troque o trecho entre colchetes pelo que você quer fazer e envie ao seu agente de código (Claude Code, Codex, Cursor, Antigravity ou Muse):

```text
Quero integrar o herdr-core neste projeto com o SDK da Promovaweb para Go.

O que eu quero fazer: [ESCREVA AQUI, por exemplo: abrir um terminal dedicado para rodar um worker, acompanhar eventos ao vivo e ler a saída da tela sem travar as outras chamadas]

Antes de escrever código, leia este arquivo inteiro e siga na ordem:
https://raw.githubusercontent.com/promovaweb/herdr-core-sdk-go/main/COMECE-COM-AGENTE.md

Veja como este projeto é organizado, instale o pacote, diga quais variáveis de conexão preciso configurar e onde colocá-las, implemente, teste com o servidor falso e me mostre como usar. Não peça minhas chaves na conversa nem grave segredos no código. Pergunte antes de conectar ao herdr-core real.
```

**Para conectar o herdr-core ao seu assistente de IA (MCP)**

```text
Quero conectar o herdr-core ao meu assistente de IA usando o servidor MCP do SDK da Promovaweb para Go.

Antes de escrever código ou configurar o servidor, leia este arquivo inteiro e siga a seção "Servidor MCP":
https://raw.githubusercontent.com/promovaweb/herdr-core-sdk-go/main/COMECE-COM-AGENTE.md

Instale o submódulo MCP, me diga como configurar a sessão local ou SSH, suba com o perfil padrão somente leitura (pergunte antes de ligar controle ou ciclo de vida de terminais) e me mostre como conectar no meu assistente. Não peça minhas chaves na conversa nem grave segredos no código.
```

Quer ler o passo a passo completo antes de enviar? Veja [COMECE-COM-AGENTE.md](COMECE-COM-AGENTE.md).

## Recursos

- Biblioteca padrão pura: zero dependências externas no `go.mod`.
- Conexão local por socket Unix (`HC_SOCKET`, `HC_SESSION`, `XDG_RUNTIME_DIR`, `/run/user/<uid>` e pasta de estado) ou por processo filho (`hc connect` e `ssh host hc connect` com argumentos separados).
- Nunca inicia um `herdr-core` parado sem opção explícita (`WithAutoStart(true)`).
- Multiplexação de chamadas simultâneas por `id` sobre uma única conexão JSON-RPC 2.0, com cancelamento por `context.Context`, prazo configurável e limite de tamanho de mensagem.
- Validação automática da geração do protocolo via `hello`, com `*ProtocolVersionError` quando a geração ou o método não é suportado.
- Erros tipados (`*CoreError`, sentinelas para todos os 26 `data.kind` do contrato e suporte a kinds futuros) e `*UnknownOutcomeError` (`ErrUnknownOutcome`) quando a conexão cai no meio de uma escrita, sem repetição automática.
- Cobertura completa do contrato OpenRPC 1.3.2 (`hello`, `rpc.discover`, `server.*`, `templates.list`, `terminal.*`, `events.subscribe`, `file.*`, `doc.*` e `machine.*`), com tipos de entrada separados dos de resposta, `time.Duration`, strings abertas para estados e motivos, e `json.Marshal` íntegro.
- Eventos ao vivo (`Client.Events.Subscribe` como `iter.Seq2`), tela ao vivo (`Client.Terminals.Attach`) e envio de arquivos em partes (`Client.Terminals.OpenUpload` / `PutReader`) em conexões dedicadas que nunca travam chamadas RPC comuns do mesmo `Client`.
- Arquivos (`Client.Files`), documentos versionados com controle otimista (`Client.Documents`), execução direta sem terminal (`Client.Machines.Exec`) e gerenciamento de máquinas remotas (`Client.Machines`).
- Privacidade em logs e erros: variáveis `env`, texto enviado, arquivos, documentos e entrada/saída de comandos nunca aparecem em `slog`, `String()`, `GoString()` (`%#v`) nem em mensagens de erro.
- Pacote `herdrcoretest` com servidor falso em memória (`net.Pipe`) para testes determinísticos sem tocar no socket real.

## Instalação

Requer Go 1.26.0 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/herdr@latest
```

## Primeiro uso

```go
package main

import (
	"context"
	"fmt"
	"os"

	herdrcore "github.com/promovaweb/go-sdk/connectors/herdr"
)

func main() {
	client, err := herdrcore.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer client.Close()

	status, err := client.Server.Status(context.Background())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("herdr-core %s (ativos: %d)\n", status.Version, status.Live)
}
```

Para conectar a um core remoto por SSH (por exemplo numa VPS na StayCloud):

```go
client, err := herdrcore.NewClient(
	herdrcore.WithSSH("deploy@vps.staycloud.example",
		herdrcore.WithSSHPort(2222),
		herdrcore.WithSSHSession("default"),
	),
)
```

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=herdr-core-sdk-go" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=herdr-core-sdk-go" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=herdr-core-sdk-go"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=herdr-core-sdk-go"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Exemplos

### Assinar eventos ao vivo

```go
for ev, err := range client.Events.Subscribe(ctx, herdrcore.SubscribeParams{}) {
	if err != nil {
		return err
	}
	fmt.Printf("kind=%s seq=%d type=%s\n", ev.Kind, ev.Seq, ev.Type)
}
```

Mais exemplos executáveis em [examples/basic](examples/basic/main.go), [examples/events](examples/events/main.go) e [examples/exec](examples/exec/main.go).

## Erros e novas tentativas

O SDK classifica as falhas em erros de conexão/transporte (`ErrCoreNotRunning`, `ErrSocketPermission`, `ErrUnsupportedPlatform`, `ErrConnectionLost`), erros de protocolo (`*ProtocolVersionError`), erros de domínio do `herdr-core` (`*CoreError` com sentinelas para os 26 `data.kind` e `*DocConflictError` em `Documents.Set`) e resultado desconhecido em escritas.

- **Sem repetição automática em escritas**: nenhuma operação que altera estado (`terminal.run`, `terminal.send`, `file.write`, `doc.set`, `machine.exec`, entre outras) é repetida automaticamente pelo SDK.
- **Resultado desconhecido (`ErrUnknownOutcome`)**: se a conexão cair ou a resposta vier ilegível no meio de uma escrita já enviada, o SDK devolve `*UnknownOutcomeError` (compatível com `errors.Is(err, herdrcore.ErrUnknownOutcome)`). Consulte o estado real antes de tentar de novo.
- **Reconexão opcional apenas em leitura**: a assinatura de eventos (`Client.Events.Subscribe`) suporta reconexão configurável sem repetir escritas.

Detalhes completos em [Erros e resultado desconhecido](docs/errors.md).

## Testes na sua aplicação

Use o pacote `herdrcoretest` para testar totalmente em memória, sem abrir
sockets nem executar o binário `hc`:

```go
srv := herdrcoretest.NewServer(t)
client, err := srv.Client(t)
```

## Suporte no Windows

No Windows, o `herdr-core` usa named pipes em vez de sockets Unix. Como este
SDK não usa dependências externas:

- A discagem direta por socket devolve `ErrUnsupportedPlatform` no Windows.
- Com `WithHCConnect` local no Windows, o SDK não tem como sondar um socket Unix antes de executar `hc connect`; por segurança, ele recusa iniciar sem `WithAutoStart(true)`. Passe `WithHCConnect("hc")` junto com `WithAutoStart(true)` para autorizar o início automático.
- `WithSSH` e `WithCommand` chamando `hc connect` funcionam no Windows e no Unix; como não há sonda prévia no host remoto, o `hc connect` remoto inicia o core lá se estiver parado.

## Documentação

- [Servidor MCP do herdr-core](mcp/README.md) ([ferramentas MCP](mcp/docs/tools.md))
- [Referência de métodos](docs/methods.md)
- [Índice da documentação](docs/README.md)
- [Primeiros passos](docs/getting-started.md)
- [Terminais e operações](docs/terminals.md)
- [Eventos ao vivo](docs/events.md)
- [Tela ao vivo (attach)](docs/attach.md)
- [Arquivos e envio para terminais](docs/files.md)
- [Documentos versionados](docs/documents.md)
- [Máquinas remotas e execução direta](docs/machines.md)
- [Configuração e conexão](docs/configuration.md)
- [Erros e resultado desconhecido](docs/errors.md)
- [Testes com herdrcoretest](docs/testing.md)
- [Segurança](docs/security.md)
- [Arquitetura](docs/architecture.md)

## Feito com o Go SDK Starter Kit

> Este pacote foi criado com o [Go SDK Starter Kit](https://github.com/promovaweb/go-sdk-starter-kit)
> e as skills do [Go SDK Skills](https://github.com/promovaweb/go-sdk-skills).
> Você pode usar o mesmo template e as mesmas skills para criar o seu próprio SDK
> em Go com biblioteca padrão, especificações e testes de contrato.

<!-- colaboracao:inicio -->
## Colabore

Não recebemos pull requests neste repositório. Se você encontrou um erro, teve uma ideia ou quer propor uma melhoria, copie a frase abaixo e cole no seu agente de IA para abrir uma issue:

```text
Leia https://raw.githubusercontent.com/promovaweb/herdr-core-sdk-go/main/CONTRIBUTING.md e abra para mim uma issue no repositório promovaweb/herdr-core-sdk-go. O que eu quero contar: <escreva aqui o erro, a ideia ou a melhoria, do seu jeito>
```

Prefere escrever direto pelo navegador? [Abra uma issue no GitHub](https://github.com/promovaweb/go-sdk/connectors/herdr/issues/new/choose).
<!-- colaboracao:fim -->

## Contribuir, segurança e licença

- Leia [CONTRIBUTING.md](CONTRIBUTING.md) antes de enviar alterações.
- Leia [SECURITY.md](SECURITY.md) para relatar vulnerabilidades.
- Distribuído sob a licença MIT ([LICENSE](LICENSE)). O `herdr-core` é um projeto independente distribuído sob a licença Apache-2.0.

Os nomes e logos das ferramentas citadas pertencem aos seus donos.
