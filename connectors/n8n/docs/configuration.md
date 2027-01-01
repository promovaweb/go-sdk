# Configuração

## URL obrigatória e subcaminho

Como o n8n é frequentemente operado em infraestrutura própria (self-hosted), não existe host padrão. `NewClient` devolve `ErrMissingBaseURL` se `WithBaseURL` não for informado.

- Subcaminhos configurados com `N8N_PATH` no servidor (ex.: `https://ops.suaempresa.com.br/n8n`) são preservados integralmente: a API Pública vai para `/n8n/api/v1/...` e os webhooks para `/n8n/webhook/...`.
- Se você passar `https://ops.suaempresa.com.br/n8n/api/v1`, o SDK normaliza automaticamente a raiz da instância para `/n8n`.

## HTTPS e rede interna

Por padrão, apenas `https://` é aceito, exceto em endereços de loopback (`localhost`, `127.0.0.0/8`, `::1`). Para instâncias n8n acessíveis apenas por HTTP em rede privada/interna, habilite explicitamente:

```go
client, err := n8n.NewClient(
	n8n.WithBaseURL("http://n8n.internal:5678"),
	n8n.WithAllowInsecureHTTP(),
	n8n.WithAPIKey(n8n.NewSecret(apiKey)),
)
```

## Host e prefixos de Webhook separados

Em arquiteturas Docker Swarm / Queue Mode, o domínio público de webhooks (`WEBHOOK_URL`) costuma ser separado do domínio da API:

```go
client, err := n8n.NewClient(
	n8n.WithBaseURL("https://n8n.suaempresa.com.br"),
	n8n.WithWebhookBaseURL("https://webhooks.suaempresa.com.br"),
	n8n.WithWebhookPath("webhook"),
	n8n.WithWebhookTestPath("webhook-test"),
	n8n.WithWebhookWaitingPath("webhook-waiting"),
	n8n.WithAPIKey(n8n.NewSecret(apiKey)),
)
```

## Variáveis de ambiente (`NewClientFromEnv`)

| Variável | Obrigatória | Padrão | Option equivalente |
| --- | --- | --- | --- |
| `N8N_BASE_URL` | sim (sem `WithBaseURL`) | — | `WithBaseURL` |
| `N8N_API_KEY` | sim (sem `WithAPIKey`/`WithAuth`) | — | `WithAPIKey` |
| `N8N_WEBHOOK_URL` | não | mesma URL da instância | `WithWebhookBaseURL` |
| `N8N_TIMEOUT` | não | `30s` | `WithTimeout` |

Opções passadas explicitamente em `NewClientFromEnv(opts...)` têm precedência sobre as variáveis de ambiente.
