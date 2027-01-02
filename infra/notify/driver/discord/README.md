# `notify/driver/discord` — Driver Discord Webhooks para `notify.Channel`

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/notify/driver/discord.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/notify/driver/discord)

O pacote `notifydiscord` implementa `notify.Channel` sobre **Discord Webhooks** com embeds ricos, escrito **exclusivamente com a biblioteca padrão do Go** (zero dependências externas).

Ele converte automaticamente `notify.Notification` em embeds coloridos por severidade (`info`, `success`, `warning`, `error`), transforma `Metadata` em `fields` ordenados e redige a `WebhookURL` (especialmente o token do webhook) em qualquer erro retornado.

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
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/notify/driver/discord
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/notify/driver/discord`
- **Pacote:** `notifydiscord`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `github.com/promovaweb/go-sdk/infra/notify` (sem dependências externas).

---

## Uso Básico com `notify.Router`

```go
package main

import (
	"context"
	"log"
	"os"

	"github.com/promovaweb/go-sdk/infra/notify"
	notifydiscord "github.com/promovaweb/go-sdk/infra/notify/driver/discord"
)

func main() {
	discordCh, err := notifydiscord.New(notifydiscord.Config{
		WebhookURL: os.Getenv("DISCORD_WEBHOOK_URL"),
		Username:   "Monitoramento",
	})
	if err != nil {
		log.Fatal(err)
	}

	router, err := notify.NewRouter(discordCh)
	if err != nil {
		log.Fatal(err)
	}

	_, err = router.Dispatch(
		context.Background(),
		notify.Recipient{ID: "ops-team"},
		notify.Notification{
			Subject:  "Deploy concluído",
			Body:     "Versão v1.4.0 publicada em produção.",
			Severity: notify.SeveritySuccess,
			Metadata: map[string]string{
				"ambiente": "producao",
				"versao":   "v1.4.0",
			},
		},
	)
	if err != nil {
		log.Fatal(err)
	}
}
```

---

## Mapeamento de Severidade para Cor

| Severidade | Cor | Hex |
| --- | --- | --- |
| `notify.SeverityInfo` | Azul | `#3498DB` |
| `notify.SeveritySuccess` | Verde | `#2ECC71` |
| `notify.SeverityWarning` | Amarelo | `#F1C40F` |
| `notify.SeverityError` | Vermelho | `#E74C3C` |

---

## Testes

```bash
cd infra/notify/driver/discord && go vet ./... && go test -race -v ./...
```

---

## Arquitetura e Segurança

- **Isolamento de `go.mod`:** `infra/notify/driver/discord` possui dependências isoladas para que o módulo principal permaneça enxuto.
- **Credenciais e transporte:** segredos e tokens devem ser fornecidos via variáveis de ambiente ou `core/vault`, nunca versionados em código.
- **Erros e timeouts:** chamadas externas respeitam `context.Context` e clientes HTTP injetáveis para timeouts previsíveis e testes offline com `httptest.NewServer`.
- **Conformidade de contrato:** Canal Discord Webhook para `infra/notify`, intercambiável com implementações em memória nos testes unitários.

---

## Símbolos Exportados (Extraídos do Código)

- `type Config struct`
- `type Channel struct`
- `func New(cfg Config) (*Channel, error)`
- `func (c *Channel) Name() string`
- `func (c *Channel) Send(ctx context.Context, _ notify.Recipient, n notify.Notification) error`

---

## Migrations SQL

Este submódulo não possui `Migrations() fs.FS`.

---

## Testes Offline

```bash
cd infra/notify/driver/discord && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---

## Licença

Distribuído sob a licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.
