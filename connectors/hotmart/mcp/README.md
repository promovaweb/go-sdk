# Hotmart MCP (`github.com/promovaweb/hotmart-sdk-go/mcp`)

Servidor MCP da Hotmart construído sobre [`go-sdk-mcp`](https://github.com/promovaweb/go-sdk-mcp) para consultar vendas, comissões, reembolsos, assinaturas, produtos, cupons, links de pagamento, alunos do Hotmart Club e eventos direto do seu assistente de IA.

## Segurança por padrão

- **Somente leitura e sandbox por padrão**: contas de produção exigem `hotmartmcp.WithProduction()` no registro e no servidor.
- **Contas isoladas por usuário**: gerenciadas por `accounts.Registry`, sem misturar contas entre usuários nem expor credenciais.
- **Grupos isolados**: ações financeiras (`money`) e cancelamento de assinaturas (`subscription_cancel`) só ligam quando ativados pela option própria e pelo nome do grupo, nunca por "todos os grupos".
- **Prévia completa e confirmação humana**: toda escrita e exclusão exibe ambiente, conta, dados atuais lidos da API e indicação de envio de email ao cliente.
- **Proteção contra duplicidade**: falhas de rede, prazo, `WriteResponseError` ou HTTP 5xx após escrita retornam `uncertain_outcome` com a ferramenta de leitura que confere o estado antes de qualquer nova tentativa.

## Instalação

```bash
go get github.com/promovaweb/hotmart-sdk-go/mcp
```

## Referência das ferramentas

Veja a lista completa de grupos, ferramentas, parâmetros, retornos e erros em [docs/tools.md](docs/tools.md) (e o espelho estruturado em [docs/tools.json](docs/tools.json)).

## Exemplos prontos

- STDIO local: [`examples/stdio/`](examples/stdio/)
- Streamable HTTP com OAuth 2.1: [`examples/http/`](examples/http/)
