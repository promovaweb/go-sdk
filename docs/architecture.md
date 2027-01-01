# Arquitetura do Promovaweb Go SDK

O **Promovaweb Go SDK** adota uma arquitetura **multi-módulo** rigorosa: cada capacidade vive em seu próprio diretório com um `go.mod` independente. O objetivo é permitir que qualquer aplicação ou ferramenta importe exatamente o que precisa, sem carregar dependências transitivas indesejadas.

## Isolamento de `go.mod`

Cada módulo do ecossistema possui fronteiras claras de dependência:

| Camada | Módulos | Dependências externas |
| --- | --- | --- |
| **Núcleo puro (stdlib)** | `identity`, `tenant` | Zero (apenas biblioteca padrão do Go) |
| **Segurança e configuração** | `vault` | Mínimas (`toml`, `x/crypto`) |
| **Protocolo MCP** | `mcp`, `mcp/store/sqlite` | SDK MCP oficial; transporte HTTP e SQLite ficam isolados para manter binários STDIO enxutos |
| **Interface de linha de comando** | `cli`, `tui` | `cli` carrega apenas o motor CLI; `tui` carrega Bubble Tea v2 de forma isolada |
| **Servidor HTTP + OpenAPI** | `server` | Construído sobre `mcp`, `identity` e `tenant` — sem puxar `cli` nem `tui` |
| **Connectors (clientes HTTP)** | `connectors/*` e `connectors/composio/*` | 100% biblioteca padrão do Go (zero dependências externas) |
| **Connectors MCP** | `connectors/*/mcp` e `connectors/composio/*/mcp` | Submódulo separado que depende apenas do respectivo client e de `go-sdk/mcp` |

### Por que separar o client do submódulo `/mcp`?

1. **Binários menores:** uma API REST ou worker em Go que só consome a API do Asaas ou da Hotmart importa `connectors/asaas` ou `connectors/hotmart` com **zero dependências externas**.
2. **Composição de Super-MCPs:** servidores MCP que combinam múltiplos conectores importam apenas os submódulos `/mcp` desejados (ex.: `connectors/asaas/mcp` + `connectors/hotmart/mcp`) e os registram em um único `sdkmcp.Server` via `sdkmcp.WithModule(...)`.
3. **Sem acoplamento entre UI e servidor:** o `server` nunca depende de `cli` nem de `tui`, e um binário `cli` puro nunca precisa carregar `server` ou `sqlite`.

## Princípios de segurança embutidos

- **Multi-tenancy *fail-closed*:** `tenant.Middleware` e `tenant.Require` rejeitam requisições sem `tenant_id` válido antes que cheguem às regras de negócio.
- **Identidade imutável no contexto:** `identity.Actor` trafega via `context.Context` com papéis (`Roles`), escopos (`Scopes`) e `TenantID`, permitindo auditoria e autorização consistentes em HTTP e MCP.
- **MCP seguro por padrão:** servidores construídos com `go-sdk/mcp` iniciam em modo somente leitura (*read-only*), exigem anotações obrigatórias em todas as tools, aplicam permissões em duas camadas (listagem e execução) e solicitam confirmação vinculada à prévia em ações sensíveis.
- **Testes 100% offline:** toda a suíte do SDK e dos connectors valida contratos, erros, retries e fluxos HTTP usando `net/http/httptest`, sem credenciais reais ou chamadas de rede externas.

## Compatibilidade com as três frentes do ecossistema

O SDK foi desenhado para operar de forma nativa nas três arquiteturas suportadas pela Promovaweb:

### 1. Termfy Go (CLIs e TUIs)
- Combine `cli`, `tui`, `vault` e `connectors/*` para entregar ferramentas de terminal rápidas, com saída `--json`, descrição OpenCLI, documentação `--skill` e armazenamento cifrado de credenciais em `vault`.
- Quando a ferramenta também precisa expor um servidor MCP local via STDIO, basta adicionar `mcp` (sem precisar de `server` nem `sqlite`).

### 2. Full-Stack Go (APIs + SPA + Super-MCP)
- Use `server` em conjunto com `mcp`, `identity`, `tenant` e quantos `connectors/*/mcp` forem necessários.
- Um único binário Go expõe `/healthz`, `/api/v1/status`, `/api/v1/tools`, `/api/v1/openapi.json`, o endpoint Streamable HTTP `/mcp` (com OAuth 2.1 ou autenticação externa) e, opcionalmente, o front-end SPA embutido via `WebFS`.

### 3. Laravel Go (APIs e serviços híbridos)
- Serviços Go integrados a ecossistemas Laravel podem adotar apenas `identity`, `tenant` e `connectors/*` diretamente sobre `net/http`.
- O middleware `tenant.Middleware` valida o cabeçalho `X-Tenant-ID` (ou subdomínio) em modo *fail-closed*, enquanto `identity.WithActor` propaga o ator autenticado vindo do gateway/JWT para toda a pilha de handlers e chamadas de conectores.

Veja os exemplos práticos em [`examples/super-mcp`](../examples/super-mcp) e [`examples/http-tenant`](../examples/http-tenant).
