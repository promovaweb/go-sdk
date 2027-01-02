<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/logo-dark.svg" />
    <source media="(prefers-color-scheme: light)" srcset="assets/logo-light.svg" />
    <img src="assets/logo-light.svg" alt="Promovaweb Go SDK" width="320" />
  </picture>
</p>

<h3 align="center">Kit de Desenvolvimento em Go com Baterias Inclusas para Agentes</h3>

<p align="center">
  <img src="assets/mascot.png" alt="Mascote Go Gopher com óculos da Promovaweb" width="108" />
</p>

<p align="center">
  <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.27+-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.27+" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/Licença-MIT-14E0C8?style=flat-square" alt="Licença MIT" /></a>
  <a href="COMECE-COM-AGENTE.md"><img src="https://img.shields.io/badge/Agentes-Antigravity%20%7C%20Claude%20%7C%20Codex-00161E?style=flat-square" alt="Compatível com Agentes" /></a>
  <a href="https://promovaweb.com/discord"><img src="https://img.shields.io/badge/Discord-Comunidade%20Promovaweb-5865F2?style=flat-square&logo=discord&logoColor=white" alt="Discord Promovaweb" /></a>
</p>

---

Construa **CLIs profissionais**, **interfaces de terminal (TUI)**, **servidores MCP seguros**, **APIs REST com OpenAPI** e **integrações com sistemas externos** em Go — sem reinventar autenticação, multi-tenancy, cofre de credenciais ou protocolos de IA a cada novo projeto.

O **Promovaweb Go SDK** reúne blocos independentes, testados 100% offline e prontos para você (ou o seu agente de IA) montar ferramentas e aplicações Go em produção muito mais rápido.

---

## Por que usar o Promovaweb Go SDK?

- **Baterias inclusas, zero peso morto:** cada capacidade vive em seu próprio módulo Go (`go.mod` independente). Precisa só de identidade e multi-tenancy? Puxa zero dependências externas. Precisa de um servidor MCP? Nunca puxa interface de terminal nem CLI junto.
- **Feito para trabalhar com agentes de IA:** acompanha uma única skill oficial (`skills/go-sdk`) com referências sob demanda compatível com **Antigravity (`agy`)**, **Claude Code** e **Codex** — sem poluir a lista de skills do seu agente.
- **Segurança pronta de fábrica:** multi-tenancy *fail-closed*, cofre cifrado AES-256-GCM com rotação de chave mestra, OAuth 2.1 completo, permissões em duas camadas e confirmação vinculada à prévia antes de ações sensíveis.
- **Um ecossistema, três formas de entregar:** funciona perfeitamente em ferramentas de terminal (**Termfy Go**), aplicações web (**Full-Stack Go**) e projetos em **Laravel Go**.
- **Confiável e previsível:** toda a suíte de testes roda 100% offline com detector de race conditions (`go test -race ./...`), sem depender de credenciais reais nem chamadas externas.

---

## O que já vem pronto

| Bloco | O que resolve no seu projeto | Peso |
| --- | --- | --- |
| **Identity (`identity`)** | Representa usuários, serviços e agentes com papéis, escopos e propagação segura no contexto. | Biblioteca padrão do Go (zero deps) |
| **Tenant (`tenant`)** | Isolamento multi-tenant *fail-closed* com validação de ID e middleware HTTP pronto. | Biblioteca padrão do Go (zero deps) |
| **Vault (`vault`)** | Cofre cifrado AES-256-GCM para credenciais multiconta, rotação de chave, mascaramento em logs e `settings.toml`. | Mínimo (`toml`, `x/crypto`) |
| **MCP (`mcp` + `mcp/store/sqlite`)** | Servidor MCP (stdio e Streamable HTTP) com OAuth 2.1, permissões, confirmações, Resources, Prompts, Completion, `Catalog()` e execução in-process. | Isolado (sem CLI nem TUI) |
| **CLI (`cli`)** | Motor completo para CLIs modernas com saída `--json`, descrição OpenCLI, documentação embutida `--skill`, autocomplete e códigos de saída padronizados. | Somente motor CLI |
| **TUI (`tui`)** | Motor visual em Bubble Tea v2 com shell, componentes, overlays, tema *modern unix* e testes por frame. | Somente motor visual |
| **Server (`server`)** | Servidor HTTP com `/api/v1`, OpenAPI automático, front-end SPA embutido e endpoint `/mcp` unificados. | Construído sobre `go-sdk/mcp` |
| **Connector Asaas (`connectors/asaas` + `/mcp`)** | 224 operações da API Asaas v3, `Money` em centavos, webhooks e servidor MCP com isolamento financeiro. | Client stdlib pura + MCP isolado |
| **Connector Orkesio (`connectors/orkesio` + `/mcp`)** | 156 operações da API nova da Orkesio, SSE, Standard Webhooks e servidor MCP. | Client stdlib pura + MCP isolado |
| **Connector Hotmart (`connectors/hotmart` + `/mcp`)** | 55 operações da API Hotmart Developers, OAuth 2.0, Webhooks v2 e servidor MCP. | Client stdlib pura + MCP isolado |
| **10 Connectors Diretos (`connectors/{clickup,chatwoot,mautic,n8n,supabase,brevo,hubspot,todoist,eduzz,herdr}`)** | ClickUp (211 ops), Chatwoot (163 ops), Mautic (363 rotas), n8n (227 ops), Supabase (176 ops), Brevo (326 ops), HubSpot (53 ops), Todoist (126 ops), Eduzz (113 ops) e Herdr Core. | 100% stdlib pura (zero deps) |
| **Suíte Composio (`connectors/composio` + 17 serviços + `/mcp`)** | Base Composio v3.1 + Discord, Facebook, Gmail, Google (Calendar, Docs, Drive, Meet, Sheets, Tasks), Instagram, LinkedIn, Meta Ads, Notion, Slack, TikTok, YouTube e Zoom — todos com módulo `/mcp`. | Client stdlib pura + MCP isolado |
| **CLI `gosdk` (`cmd/gosdk`)** | Catálogo de módulos (`catalog`), validação de isolamento (`check`), scaffold de novos connectors/módulos (`scaffold`) e gestão `sdk-spec` (`spec`). | Biblioteca padrão do Go (zero deps) |

👉 **[Documentação completa (`docs/`)](docs/README.md)** · **[Catálogo de Connectors (`docs/connectors.md`)](docs/connectors.md)** · **[Exemplos práticos (`examples/`)](examples/)**

---

## Comece em 1 minuto com seu agente de IA

Você não precisa decorar pacotes nem configurar boilerplate na mão. Instale a skill oficial no seu agente (**Antigravity**, **Claude Code** ou **Codex**):

```bash
npx skills add promovaweb/go-sdk
```

Depois, abra o guia passo a passo com tudo o que seu agente consegue fazer por você e prompts prontos para copiar e colar:

👉 **[Leia o Guia Completo: Comece com seu Agente (`COMECE-COM-AGENTE.md`)](COMECE-COM-AGENTE.md)**

---

## Instalação manual (Go 1.27+)

Instale apenas os blocos que o seu projeto precisa:

```bash
go get github.com/promovaweb/go-sdk/identity
go get github.com/promovaweb/go-sdk/tenant
go get github.com/promovaweb/go-sdk/vault
go get github.com/promovaweb/go-sdk/mcp
go get github.com/promovaweb/go-sdk/cli
go get github.com/promovaweb/go-sdk/tui
go get github.com/promovaweb/go-sdk/server
```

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

---

## Comunidade e Colaboração

- **Comunidade Promovaweb:** tire dúvidas, compartilhe o que construiu e acompanhe as novidades no [Discord da Promovaweb](https://promovaweb.com/discord).
- **Formações e Planos:** conheça os programas e ecossistema completo em [promovaweb.com/planos](https://promovaweb.com/planos).
- **Relatar bugs ou sugerir melhorias:** a colaboração externa acontece exclusivamente via **Issues**. Veja detalhes em [CONTRIBUTING.md](CONTRIBUTING.md).

## Licença

Distribuído sob a licença [MIT](LICENSE). Copyright (c) 2027 Promovaweb.
