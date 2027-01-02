# Catálogo de Connectors — Promovaweb Go SDK

Todos os connectors do **Promovaweb Go SDK** são escritos em **Go puro (biblioteca padrão, zero dependências externas)**, com suporte a testes 100% offline, mascaramento de segredos em logs/erros e proteção para operações de escrita.

Os connectors que possuem submódulo `/mcp` expõem suas operações como `sdkmcp.Module` pronto para ser montado em qualquer `go-sdk/mcp` ou `go-sdk/server`.

---

## 1. Connectors Diretos (14)

| Connector | Import path do Client | Submódulo `/mcp` | Escopo / Destaques |
| --- | --- | --- | --- |
| **Asaas** | `github.com/promovaweb/go-sdk/connectors/asaas` | Sim (`.../connectors/asaas/mcp`) | 224 operações da API Asaas v3, `Money` em centavos, webhooks e isolamento financeiro no MCP. |
| **Stripe** | `github.com/promovaweb/go-sdk/connectors/stripe` | Sim (`.../connectors/stripe/mcp`) | Clientes, cobranças, assinaturas, faturas, webhooks assinados e servidor MCP em Go puro. |
| **Orkesio** | `github.com/promovaweb/go-sdk/connectors/orkesio` | Sim (`.../connectors/orkesio/mcp`) | 156 operações da API nova da Orkesio, SSE, Standard Webhooks e servidor MCP. |
| **Hotmart** | `github.com/promovaweb/go-sdk/connectors/hotmart` | Sim (`.../connectors/hotmart/mcp`) | 55 operações da API Hotmart Developers, OAuth 2.0, Webhooks v2 e servidor MCP. |
| **ClickUp** | `github.com/promovaweb/go-sdk/connectors/clickup` | Sim (`.../connectors/clickup/mcp`) | 211 operações da API ClickUp (workspaces, espaços, listas, tarefas, docs e tempo). |
| **Chatwoot** | `github.com/promovaweb/go-sdk/connectors/chatwoot` | Sim (`.../connectors/chatwoot/mcp`) | 163 operações da API Chatwoot (conversas, contatos, caixas de entrada, agentes e automações). |
| **Mautic** | `github.com/promovaweb/go-sdk/connectors/mautic` | Sim (`.../connectors/mautic/mcp`) | 363 rotas da API Mautic (contatos, segmentos, campanhas, e-mails e formulários). |
| **n8n** | `github.com/promovaweb/go-sdk/connectors/n8n` | Sim (`.../connectors/n8n/mcp`) | 227 operações da API n8n (workflows, execuções, credenciais e tags). |
| **Supabase** | `github.com/promovaweb/go-sdk/connectors/supabase` | Sim (`.../connectors/supabase/mcp`) | 176 operações da plataforma Supabase (projetos, banco, storage, auth e funções). |
| **Brevo** | `github.com/promovaweb/go-sdk/connectors/brevo` | Sim (`.../connectors/brevo/mcp`) | 326 operações da API Brevo (e-mail transacional, campanhas, contatos, SMS e CRM). |
| **HubSpot** | `github.com/promovaweb/go-sdk/connectors/hubspot` | Sim (`.../connectors/hubspot/mcp`) | 53 operações da API HubSpot (CRM, contatos, empresas, negócios e pipelines). |
| **Todoist** | `github.com/promovaweb/go-sdk/connectors/todoist` | Sim (`.../connectors/todoist/mcp`) | 126 operações da API Todoist (projetos, seções, tarefas, rótulos e comentários). |
| **Eduzz** | `github.com/promovaweb/go-sdk/connectors/eduzz` | Sim (`.../connectors/eduzz/mcp`) | 113 operações da API Eduzz (vendas, assinaturas, produtos, clientes e webhooks). |
| **Herdr** | `github.com/promovaweb/go-sdk/connectors/herdr` | Sim (`.../connectors/herdr/mcp`) | Cliente nativo para o Herdr Core (terminais, sessões e controle de execução). |

> Todos os **32/32** conectores (14 diretos + 1 base Composio + 17 serviços Composio) expõem submódulo `/mcp` pronto para registro em `go-sdk/mcp`.

---

## 2. Suíte Composio (Base + 17 Serviços)

A suíte Composio fornece o cliente base da API Composio v3.1 e 17 serviços tipados — **todos com submódulo `/mcp` próprio**.

### Módulo base

| Módulo | Import path do Client | Submódulo `/mcp` |
| --- | --- | --- |
| **Composio (Base)** | `github.com/promovaweb/go-sdk/connectors/composio` | Sim (`github.com/promovaweb/go-sdk/connectors/composio/mcp`) |

### 17 Serviços Composio

| Serviço | Import path do Client | Submódulo `/mcp` |
| --- | --- | --- |
| **Discord** | `github.com/promovaweb/go-sdk/connectors/composio/discord` | Sim (`.../composio/discord/mcp`) |
| **Facebook** | `github.com/promovaweb/go-sdk/connectors/composio/facebook` | Sim (`.../composio/facebook/mcp`) |
| **Gmail** | `github.com/promovaweb/go-sdk/connectors/composio/gmail` | Sim (`.../composio/gmail/mcp`) |
| **Google Calendar** | `github.com/promovaweb/go-sdk/connectors/composio/google-calendar` | Sim (`.../composio/google-calendar/mcp`) |
| **Google Docs** | `github.com/promovaweb/go-sdk/connectors/composio/google-docs` | Sim (`.../composio/google-docs/mcp`) |
| **Google Drive** | `github.com/promovaweb/go-sdk/connectors/composio/google-drive` | Sim (`.../composio/google-drive/mcp`) |
| **Google Meet** | `github.com/promovaweb/go-sdk/connectors/composio/google-meet` | Sim (`.../composio/google-meet/mcp`) |
| **Google Sheets** | `github.com/promovaweb/go-sdk/connectors/composio/google-sheets` | Sim (`.../composio/google-sheets/mcp`) |
| **Google Tasks** | `github.com/promovaweb/go-sdk/connectors/composio/google-tasks` | Sim (`.../composio/google-tasks/mcp`) |
| **Instagram** | `github.com/promovaweb/go-sdk/connectors/composio/instagram` | Sim (`.../composio/instagram/mcp`) |
| **LinkedIn** | `github.com/promovaweb/go-sdk/connectors/composio/linkedin` | Sim (`.../composio/linkedin/mcp`) |
| **Meta Ads** | `github.com/promovaweb/go-sdk/connectors/composio/meta-ads` | Sim (`.../composio/meta-ads/mcp`) |
| **Notion** | `github.com/promovaweb/go-sdk/connectors/composio/notion` | Sim (`.../composio/notion/mcp`) |
| **Slack** | `github.com/promovaweb/go-sdk/connectors/composio/slack` | Sim (`.../composio/slack/mcp`) |
| **TikTok** | `github.com/promovaweb/go-sdk/connectors/composio/tiktok` | Sim (`.../composio/tiktok/mcp`) |
| **YouTube** | `github.com/promovaweb/go-sdk/connectors/composio/youtube` | Sim (`.../composio/youtube/mcp`) |
| **Zoom** | `github.com/promovaweb/go-sdk/connectors/composio/zoom` | Sim (`.../composio/zoom/mcp`) |

---

## Como combinar múltiplos connectors em um Super-MCP

Basta importar os submódulos `/mcp` desejados e registrá-los no mesmo `sdkmcp.Server`:

```go
mcpSrv, err := sdkmcp.New(
    sdkmcp.WithBranding(sdkmcp.Branding{Name: "super-mcp", Version: "0.1.0"}),
    sdkmcp.WithModule(asaasmcp.Module(asaasReg)),
    sdkmcp.WithModule(hotmartmcp.Module(hotmartReg)),
)
```

Veja um exemplo completo e testado offline em [`examples/super-mcp`](../examples/super-mcp).
