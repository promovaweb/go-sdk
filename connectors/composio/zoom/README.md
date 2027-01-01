<p align="center">
  <a href="https://promovaweb.com">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://promovaweb.com/promovaweb-logo-dark-586.png">
      <img alt="Promovaweb" src="https://promovaweb.com/promovaweb-logo-light-586.png" width="240">
    </picture>
  </a>
</p>

<p align="center">
  <img src="brand/logo/icon.svg" alt="Zoom SDK para Go, pelo Composio" height="96">
</p>

<h1 align="center">Zoom SDK para Go, pelo Composio</h1>

<p align="center">
  <img src="docs/assets/zoom.svg" alt="Zoom" height="48">
  &nbsp;&nbsp;&nbsp;
  <img src="docs/assets/composio.svg" alt="Composio" height="28">
</p>

<p align="center">
  SDK da Promovaweb para você integrar o Zoom, pelo Composio, no seu sistema desenvolvido em Go.
</p>

<p align="center">
  <a href="https://github.com/promovaweb/go-sdk/connectors/composio/zoom/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/promovaweb/go-sdk/connectors/composio/zoom/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/promovaweb/go-sdk/connectors/composio/zoom/releases/latest"><img alt="Versão" src="https://img.shields.io/github/v/release/promovaweb/zoom-composio-sdk-go"></a>
  <a href="https://pkg.go.dev/github.com/promovaweb/go-sdk/connectors/composio/zoom"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/connectors/composio/zoom.svg"></a>
  <a href="LICENSE"><img alt="Licença MIT" src="https://img.shields.io/github/license/promovaweb/zoom-composio-sdk-go"></a>
  <a href="https://go.dev"><img alt="Go" src="https://img.shields.io/github/go-mod/go-version/promovaweb/zoom-composio-sdk-go"></a>
</p>

<p align="center">
  <a href="https://promovaweb.com/discord"><img alt="Discord: obter ajuda e conversar com a Comunidade" src="https://img.shields.io/badge/Discord-Obter%20ajuda%20e%20conversar%20com%20a%20Comunidade-5865F2?style=for-the-badge&logo=discord&logoColor=white"></a>
</p>

> Este SDK foi criado com o [Go SDK Starter Kit](https://github.com/promovaweb/go-sdk-starter-kit)
> e as skills do [Go SDK Skills](https://github.com/promovaweb/go-sdk-skills),
> e você pode criar o seu próprio SDK em Go seguindo o mesmo modelo.

## Recursos

- **Ferramentas do toolkit Zoom**: métodos tipados com nomes naturais em Go e validação de parâmetros obrigatórios antes do envio.
- **Início simples ou conexão compartilhada**: `NewClientFromEnv()` cria a conexão com o Composio e o cliente Zoom em uma chamada; `NewClient(base, ...)` reaproveita um `*composio.Client` já configurado.
- **Versão do toolkit fixada por padrão**: envia `DefaultVersion` (`"20261210_00"`) em toda chamada, configurável por `WithVersion` ou `COMPOSIO_ZOOM_VERSION`.
- **Erros do Zoom separados da Composio**: falhas da API do Zoom retornam `*ProviderError` (compatível com `ErrProviderAPI` e `composio.ErrProviderError`), com `Code`, `Status` e `Unwrap()` para `*composio.ToolExecutionError`.
- **Servidor MCP em módulo separado (`mcp/`)**: conecta assistentes de IA ao Zoom pelo Composio com perfil padrão somente leitura, privacidade rígida de senhas/`start_url`, grupos isolados sob confirmação completa e exemplos STDIO e HTTP OAuth 2.1 ([saiba mais](mcp/README.md)).
- **Dependência única e leve**: depende apenas de [composio-sdk-go](https://github.com/promovaweb/go-sdk/connectors/composio) (100% biblioteca padrão do Go).

## Instalação

Requer Go 1.26.0 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/zoom@latest
```

## Primeiro uso

Você precisa de uma conta no [Composio](https://composio.dev), da chave de API dela e da sua conta do Zoom conectada lá ([como conectar](docs/connect-account.md)).

Defina sua chave da Composio em `COMPOSIO_API_KEY` (e, opcionalmente, o ID da conta Zoom conectada em `COMPOSIO_ZOOM_CONNECTED_ACCOUNT_ID`):

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_ZOOM_CONNECTED_ACCOUNT_ID="ca_sua_conta"
```

```go
client, err := zoom.NewClientFromEnv()
if err != nil {
	log.Fatal(err)
}

res, err := client.UpcomingMeetings(ctx, zoom.UpcomingMeetingsRequest{MaxPages: 5})
if err != nil {
	log.Fatal(err)
}
fmt.Printf("%d reuniões encontradas\n", len(res.Meetings))
```

Veja os [5 exemplos executáveis](examples/README.md) para transcrição, inscrição em webinar, resumo IA, relatório de presença e exportação de whiteboard.

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=zoom-composio-sdk-go" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=zoom-composio-sdk-go" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=zoom-composio-sdk-go"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=zoom-composio-sdk-go"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Exemplos

Veja os [5 exemplos executáveis](examples/README.md) para transcrição (`examples/transcript`), inscrição em webinar (`examples/webinar-registrant`), resumo IA (`examples/meeting-summary`), relatório de presença (`examples/attendance-report`) e exportação de whiteboard (`examples/export-whiteboard`). Exemplos de escrita exigem `COMPOSIO_CONFIRM_WRITE=yes`.

## Erros e novas tentativas

Falhas originadas na API do Zoom retornam `*ProviderError` (compatível com `ErrProviderAPI` e `composio.ErrProviderError`), enquanto falhas da plataforma Composio permanecem como `*composio.ToolExecutionError`. Ações de escrita, envio ou exclusão nunca são repetidas automaticamente, e segredos (`start_url`, senhas, `pwd=` e `download_access_token`) são redigidos de erros e logs. Veja [Tratamento de erros](docs/errors.md).

## Testes na sua aplicação

Aponte o cliente base da Composio (`composio.WithBaseURL`) para um `httptest.NewServer` local nos testes da sua aplicação, sem depender de rede externa nem de chaves reais. Veja exemplos prontos em [Testes com servidor falso](docs/testing.md).

## Documentação

- [Referência de métodos](docs/methods.md)
- [Servidor MCP (`mcp/`)](mcp/README.md) e [referência de ferramentas MCP](mcp/docs/tools.md)
- [Primeiros passos](docs/getting-started.md)
- [Conectar conta no Composio](docs/connect-account.md)
- [Reuniões, presença, gravações e resumos](docs/meetings.md)
- [Lista de ferramentas](docs/tools.md)
- [Tratamento de erros](docs/errors.md)
- [Testes com servidor falso](docs/testing.md)
- [Limites do Zoom](docs/limits.md)
- [Arquitetura do pacote](docs/architecture.md)
- [Exemplos executáveis](examples/README.md)

## Feito com o Go SDK Starter Kit

Este repositório segue o padrão do [Go SDK Starter Kit](https://github.com/promovaweb/go-sdk-starter-kit) e as verificações do [Go SDK Skills](https://github.com/promovaweb/go-sdk-skills).

<!-- colaboracao:inicio -->
## Colabore

Não recebemos pull requests neste repositório. Se você encontrou um erro, teve uma ideia ou quer propor uma melhoria, copie a frase abaixo e cole no seu agente de IA para abrir uma issue:

```text
Leia https://raw.githubusercontent.com/promovaweb/zoom-composio-sdk-go/main/CONTRIBUTING.md e abra para mim uma issue no repositório promovaweb/zoom-composio-sdk-go. O que eu quero contar: <escreva aqui o erro, a ideia ou a melhoria, do seu jeito>
```

Prefere escrever direto pelo navegador? [Abra uma issue no GitHub](https://github.com/promovaweb/go-sdk/connectors/composio/zoom/issues/new/choose).
<!-- colaboracao:fim -->

## Contribuir, segurança e licença

Veja [CONTRIBUTING.md](CONTRIBUTING.md), [SECURITY.md](SECURITY.md), [CHANGELOG.md](CHANGELOG.md) e [LICENSE](LICENSE).

Os nomes e logos das ferramentas citadas pertencem aos seus donos.
