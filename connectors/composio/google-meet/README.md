<p align="center">
  <a href="https://promovaweb.com">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://promovaweb.com/promovaweb-logo-dark-586.png">
      <img alt="Promovaweb" src="https://promovaweb.com/promovaweb-logo-light-586.png" width="240">
    </picture>
  </a>
</p>

<p align="center">
  <img src="brand/logo/icon.svg" alt="Google Meet SDK para Go, pelo Composio" height="96">
</p>

<h1 align="center">Google Meet SDK para Go, pelo Composio</h1>

<p align="center">
  <img src="docs/assets/google-meet.svg" alt="Google Meet" height="48">
  &nbsp;&nbsp;&nbsp;
  <img src="docs/assets/composio.svg" alt="Composio" height="28">
</p>

<p align="center">
  SDK da Promovaweb para você integrar o Google Meet, pelo Composio, no seu sistema desenvolvido em Go.
</p>

<p align="center">
  <a href="https://github.com/promovaweb/go-sdk/connectors/composio/google-meet/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/promovaweb/go-sdk/connectors/composio/google-meet/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/promovaweb/go-sdk/connectors/composio/google-meet/releases/latest"><img alt="Versão" src="https://img.shields.io/github/v/release/promovaweb/google-meet-composio-sdk-go"></a>
  <a href="https://pkg.go.dev/github.com/promovaweb/go-sdk/connectors/composio/google-meet"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/connectors/composio/google-meet.svg"></a>
  <a href="LICENSE"><img alt="Licença MIT" src="https://img.shields.io/github/license/promovaweb/google-meet-composio-sdk-go"></a>
  <a href="https://go.dev"><img alt="Go" src="https://img.shields.io/github/go-mod/go-version/promovaweb/google-meet-composio-sdk-go"></a>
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
Quero integrar o Google Meet neste projeto com o SDK da Promovaweb para Go.

O que eu quero fazer: [ESCREVA AQUI, por exemplo: criar uma sala do Google Meet com acesso TRUSTED e consultar o relatório de presença da última conferência]

Antes de escrever código, leia este arquivo inteiro e siga na ordem:
https://raw.githubusercontent.com/promovaweb/google-meet-composio-sdk-go/main/COMECE-COM-AGENTE.md

Veja como este projeto é organizado, instale o pacote, diga quais credenciais preciso criar e onde colocá-las, implemente, teste com o servidor falso e me mostre como usar. Não peça minhas chaves na conversa nem grave chaves no código. Pergunte antes de chamar a API de verdade.
```

**Para conectar o Google Meet ao seu assistente de IA (MCP)**

```text
Quero conectar o Google Meet ao meu assistente de IA usando o servidor MCP do SDK da Promovaweb para Go.

Antes de escrever código ou configurar o servidor, leia este arquivo inteiro e siga a seção "Servidor MCP":
https://raw.githubusercontent.com/promovaweb/google-meet-composio-sdk-go/main/COMECE-COM-AGENTE.md

Instale o submódulo MCP, me diga onde gerar a chave da Composio e em qual variável colocar, suba com o perfil padrão somente leitura (pergunte antes de ligar criação de salas ou encerramento de conferências) e me mostre como conectar no meu assistente. Não peça minhas chaves na conversa nem grave chaves no código.
```

Quer ler o passo a passo completo antes de enviar? Veja [COMECE-COM-AGENTE.md](COMECE-COM-AGENTE.md).

## Recursos

- **Ferramentas do toolkit Google Meet**: métodos tipados com nomes naturais em Go e validação de parâmetros obrigatórios antes do envio.
- **Seis atalhos para as tarefas mais comuns**: `CreateRoom`, `LatestConference`, `AttendanceReport` (com fusão de sessões sobrepostas e detecção de sessão em andamento), `FullTranscript` (todas as páginas em ordem cronológica e resolução opcional de falantes), `ConferenceRecordings` e `EndConference` (com confirmação explícita).
- **Início simples ou conexão compartilhada**: `NewClientFromEnv()` cria a conexão com o Composio e o cliente Google Meet em uma chamada; `NewClient(base, ...)` reaproveita um `*composio.Client` já configurado.
- **Versão do toolkit fixada por padrão**: envia `DefaultVersion` (`"20261125_00"`) em toda chamada, configurável por `WithVersion` ou `COMPOSIO_GOOGLEMEET_VERSION`.
- **Erros do Google Meet separados da Composio**: falhas da API do Google Meet retornam `*ProviderError` (compatível com `ErrProviderAPI` e `composio.ErrProviderError`), com `Code`, `Status` e `Unwrap()` para `*composio.ToolExecutionError`.
- **Dependência única e leve**: depende apenas de [composio-sdk-go](https://github.com/promovaweb/go-sdk/connectors/composio) (100% biblioteca padrão do Go).

## Instalação

Requer Go 1.26.0 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/google-meet@latest
```

## Primeiro uso

Você precisa de uma conta no [Composio](https://composio.dev), da chave de API dela e da sua conta do Google Meet conectada lá ([como conectar](docs/connect-account.md)).

Defina sua chave da Composio em `COMPOSIO_API_KEY` (e, opcionalmente, o ID da conta Google Meet conectada em `COMPOSIO_GOOGLEMEET_CONNECTED_ACCOUNT_ID`):

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_GOOGLEMEET_CONNECTED_ACCOUNT_ID="ca_sua_conta"
```

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	meet "github.com/promovaweb/go-sdk/connectors/composio/google-meet"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client, err := meet.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	latest, err := client.LatestConference(ctx, meet.LatestConferenceRequest{})
	if err != nil {
		log.Fatal(err)
	}

	report, err := client.AttendanceReport(ctx, meet.AttendanceRequest{
		ConferenceRecordID: latest.Conference.ID,
	})
	if err != nil {
		log.Fatal(err)
	}

	for _, entry := range report.Entries {
		fmt.Printf("%s: %s (em andamento=%v)\n", entry.DisplayName, entry.TotalDuration, entry.Ongoing)
	}
}
```

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=google-meet-composio-sdk-go" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=google-meet-composio-sdk-go" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=google-meet-composio-sdk-go"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=google-meet-composio-sdk-go"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Exemplos

Cinco programas curtos em [`examples/`](examples/README.md) cobrem os usos mais comuns:

- [`examples/transcript_minutes`](examples/transcript_minutes/main.go): ata pós-reunião com transcrição ordenada e nomes de quem falou.
- [`examples/attendance_report`](examples/attendance_report/main.go): lista de presença com tempo total por participante (sem contar duas vezes sessões sobrepostas e marcando sessões em andamento).
- [`examples/create_room`](examples/create_room/main.go): cria sala com moderação, gravação automática e co-hosts (exige `COMPOSIO_CONFIRM_WRITE=yes`).
- [`examples/weekly_recordings`](examples/weekly_recordings/main.go): coleta IDs de gravações MP4 no Google Drive das reuniões dos últimos 7 dias.
- [`examples/smart_notes`](examples/smart_notes/main.go): lista metadados e links de Google Docs das Smart Notes do Gemini.

## Erros e novas tentativas

- Erros da API do Google Meet chegam como `*meet.ProviderError` (`errors.Is(err, meet.ErrProviderAPI)` e `errors.Is(err, composio.ErrProviderError)`), preservando `LogID`, `Code`, `Status` e `Unwrap()` para `*composio.ToolExecutionError`.
- Falhas da plataforma Composio permanecem como `*composio.ToolExecutionError` ou `*composio.APIError`.
- Ações que escrevem, encerram ou apagam (`CreateSpace`, `CreateRoom`, `CreateMember`, `UpdateSpace`, `UpdateMember`, `BatchUpdateMembers`, `DeleteMember`, `EndActiveConference` e `EndConference`) nunca se repetem automaticamente.
- `EndConference` exige `ConfirmEndActive: true`; caso contrário devolve `ErrConfirmationRequired` sem chamar a API.
- Veja todas as sentinelas em [Tratamento de erros](docs/errors.md).

## Testes na sua aplicação

Use o servidor falso `composiotest.Server` do [composio-sdk-go](https://github.com/promovaweb/go-sdk/connectors/composio) para testar chamadas do Google Meet localmente, sem chave real e sem rede externa. Veja um exemplo completo em [Testes com servidor falso](docs/testing.md).

## Servidor MCP

O módulo separado `github.com/promovaweb/go-sdk/connectors/composio/google-meet/mcp`
conecta assistentes de IA ao Google Meet via Composio com perfil padrão somente
leitura, proteção de dados pessoais em `untrusted_content` e grupos isolados
sob confirmação humana para criar ou alterar salas e encerrar conferências
ativas. Veja o [guia do servidor MCP](docs/mcp.md) e a
[referência das ferramentas](mcp/docs/tools.md).

## Documentação

- [Referência de métodos](docs/methods.md)
- [Servidor MCP](docs/mcp.md)
- [Primeiros passos](docs/getting-started.md)
- [Conectar conta no Composio](docs/connect-account.md)
- [Lista de ferramentas](docs/tools.md)
- [Tratamento de erros](docs/errors.md)
- [Testes com servidor falso](docs/testing.md)
- [Limites do Google Meet](docs/limits.md)
- [Arquitetura do pacote](docs/architecture.md)
- [Exemplos executáveis](examples/README.md)

## Feito com o Go SDK Starter Kit

Este pacote foi construído com o [Go SDK Starter Kit](https://github.com/promovaweb/go-sdk-starter-kit) e validado com o [Go SDK Skills](https://github.com/promovaweb/go-sdk-skills), seguindo o padrão de SDKs em Go da Promovaweb.

<!-- colaboracao:inicio -->
## Colabore

Não recebemos pull requests neste repositório. Se você encontrou um erro, teve uma ideia ou quer propor uma melhoria, copie a frase abaixo e cole no seu agente de IA para abrir uma issue:

```text
Leia https://raw.githubusercontent.com/promovaweb/google-meet-composio-sdk-go/main/CONTRIBUTING.md e abra para mim uma issue no repositório promovaweb/google-meet-composio-sdk-go. O que eu quero contar: <escreva aqui o erro, a ideia ou a melhoria, do seu jeito>
```

Prefere escrever direto pelo navegador? [Abra uma issue no GitHub](https://github.com/promovaweb/go-sdk/connectors/composio/google-meet/issues/new/choose).
<!-- colaboracao:fim -->

## Contribuir, segurança e licença

Veja [CONTRIBUTING.md](CONTRIBUTING.md), [SECURITY.md](SECURITY.md), [CHANGELOG.md](CHANGELOG.md) e [LICENSE](LICENSE).

Os nomes e logos das ferramentas citadas pertencem aos seus donos.
