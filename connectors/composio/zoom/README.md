<h1 align="center">Zoom SDK para Go, pelo Composio</h1>

<p align="center">
  <img src="docs/assets/zoom.svg" alt="Zoom" height="48">
  &nbsp;&nbsp;&nbsp;
  <img src="docs/assets/composio.svg" alt="Composio" height="28">
</p>

<p align="center">
  SDK oficial da Promovaweb para integrar o Zoom pelo Composio em aplicacoes Go, com tipos seguros,
  validacao previa, redacao de segredos e servidor MCP em modulo separado.
</p>

> Este connector faz parte do **[Promovaweb Go SDK](https://github.com/promovaweb/go-sdk)**.
> Instale a skill oficial no seu agente de IA com `npx skills add promovaweb/go-sdk`.

## Visao Geral e Recursos

- **Ferramentas tipadas do toolkit Zoom**: chamadas com nomes naturais em Go e validacao local de parametros obrigatórios antes do envio.
- **Inicio simples ou conexao compartilhada**: `NewClientFromEnv()` inicializa o Composio e o cliente Zoom em uma chamada; `NewClient(base, ...)` reaproveita um `*composio.Client` existente.
- **Versao do toolkit fixada por padrao**: envia `DefaultVersion` (`"20261210_00"`), ajustavel via `WithVersion` ou `COMPOSIO_ZOOM_VERSION`.
- **Erros separados da Composio**: falhas da API do Zoom retornam `*ProviderError` (compativel com `ErrProviderAPI` e `composio.ErrProviderError`), com `Code`, `Status` e `Unwrap()` para `*composio.ToolExecutionError`.
- **Seguranca e privacidade**: `start_url`, senhas, `pwd=` e `download_access_token` sao redigidos de erros e logs.
- **Servidor MCP separado (`mcp/`)**: expoe ferramentas Zoom com perfil padrao somente leitura e exemplos STDIO/HTTP ([saiba mais](mcp/README.md)).
- **Dependencia unica e leve**: depende apenas de `connectors/composio` (100% biblioteca padrao do Go).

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
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Instalacao e Variaveis de Ambiente

Requer **Go 1.27+**:

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/zoom@latest
```

Configure suas credenciais do Composio e da conta Zoom conectada:

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_ZOOM_CONNECTED_ACCOUNT_ID="ca_sua_conta"
export COMPOSIO_ZOOM_VERSION="20261210_00"
```

## Exemplos Completos

### 1) Listar reunioes futuras

```go
package main

import (
	"context"
	"fmt"
	"log"

	zoom "github.com/promovaweb/go-sdk/connectors/composio/zoom"
)

func main() {
	ctx := context.Background()
	client, err := zoom.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	res, err := client.UpcomingMeetings(ctx, zoom.UpcomingMeetingsRequest{MaxPages: 5})
	if err != nil {
		log.Fatal(err)
	}
	for _, m := range res.Meetings {
		fmt.Printf("%d: %s (%s)\n", m.ID, m.Topic, m.StartTime)
	}
}
```

### 2) Reaproveitando um `*composio.Client` customizado (HTTP com timeout)

```go
package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/promovaweb/go-sdk/connectors/composio"
	zoom "github.com/promovaweb/go-sdk/connectors/composio/zoom"
)

func main() {
	httpClient := &http.Client{Timeout: 15 * time.Second}
	base, err := composio.NewClient(
		composio.WithAPIKey(os.Getenv("COMPOSIO_API_KEY")),
		composio.WithHTTPClient(httpClient),
	)
	if err != nil {
		log.Fatal(err)
	}
	client, err := zoom.NewClient(base)
	if err != nil {
		log.Fatal(err)
	}
	_ = client
}
```

## Erros, Retry e Redacao de Segredos

- Falhas originadas na API do Zoom retornam `*ProviderError` com `Code` e `Status`.
- Falhas da plataforma Composio permanecem como `*composio.ToolExecutionError`.
- Acoes de escrita, envio ou exclusao **nunca** sao repetidas automaticamente.
- Valores sensiveis (`start_url`, senhas, `pwd=` e `download_access_token`) sao redigidos em erros e logs.
- Use `errors.Is(err, zoom.ErrProviderAPI)` ou `errors.As(err, &pe)` para tratar falhas de forma tipada.

## Exemplos Executaveis do Pacote

Veja os 5 exemplos em [`examples/README.md`](examples/README.md):
- `examples/transcript`: leitura de transcricoes de reunioes.
- `examples/webinar-registrant`: inscricao em webinar (exige `COMPOSIO_CONFIRM_WRITE=yes`).
- `examples/meeting-summary`: obtencao de resumo gerado por IA.
- `examples/attendance-report`: relatorio de presenca dos participantes.
- `examples/export-whiteboard`: exportacao de whiteboard.

## Testes Offline

Nos testes da sua aplicacao, aponte o cliente base da Composio (`composio.WithBaseURL`) para um
`httptest.NewServer` local, sem depender de rede externa nem de chaves reais:

```bash
cd connectors/composio/zoom
go vet ./...
go test -race -count=1 ./...
```

## Webhooks e Seguranca Operacional

Ao combinar o conector com webhooks do Zoom:
- Valide sempre a assinatura criptografica do webhook no seu handler HTTP.
- Trate entregas duplicadas de forma idempotente usando o identificador do evento.
- Nunca registre `start_url` completo ou tokens de download em logs estruturados.
- Restrinja o escopo da conta conectada no Composio ao minimo necessario.

## Documentacao Relacionada

- [Referencia de metodos](docs/methods.md)
- [Servidor MCP (`mcp/`)](mcp/README.md) e [referencia de ferramentas MCP](mcp/docs/tools.md)
- [Primeiros passos](docs/getting-started.md)
- [Conectar conta no Composio](docs/connect-account.md)
- [Reunioes, presenca, gravacoes e resumos](docs/meetings.md)
- [Lista de ferramentas](docs/tools.md)
- [Tratamento de erros](docs/errors.md)
- [Testes com servidor falso](docs/testing.md)
- [Limites do Zoom](docs/limits.md)
- [Arquitetura do pacote](docs/architecture.md)

## Contribuir e Licenca

Veja [CONTRIBUTING.md](../../../CONTRIBUTING.md), [CHANGELOG.md](../../../CHANGELOG.md) e [LICENSE](../../../LICENSE) (MIT).
