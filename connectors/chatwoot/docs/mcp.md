# Servidor MCP do Chatwoot

O servidor MCP do Chatwoot vive no módulo separado `github.com/promovaweb/go-sdk/connectors/chatwoot/mcp`,
construído sobre o [go-sdk-mcp](https://github.com/promovaweb/go-sdk-mcp), para
que o SDK principal continue usando apenas a biblioteca padrão do Go.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/chatwoot/mcp
```

## Segurança por padrão

- **Somente leitura no perfil padrão**: responde quem está aguardando resposta e
  há quanto tempo, quantas conversas abertas existem por caixa de entrada,
  agente e equipe, o histórico completo de um contato e quais conversas estão
  sem responsável.
- **Instância self-hosted com HTTPS obrigatório**: toda conta cadastrada exige a
  URL base da instância (`BaseURL`) em `https://`; `http://` plano só é aceito
  em loopback com `chatwootmcp.WithAllowLocalHTTP()` para testes locais.
- **Nota interna separada de resposta ao cliente**: notas privadas para a equipe
  ficam em `chatwoot_add_internal_note` (grupo `conversations`); respostas
  externas enviadas ao cliente ficam no grupo isolado `messaging`
  (`chatwoot_reply_to_customer`), habilitado apenas com
  `chatwootmcp.WithCustomerMessaging()` e ativação explícita do grupo.
- **Platform API isolada**: gestão de contas e usuários pela Platform API fica
  no grupo isolado `platform`, habilitado apenas com `chatwootmcp.WithPlatform()`.
  Operações que recebem ou devolvem senhas e tokens de acesso ficam fora do MCP.
- **Prévia obrigatória**: toda escrita ou exclusão consulta a instância Chatwoot
  para confirmar o alvo, o destinatário e o texto completo antes de gerar o
  token de confirmação, recusando a prévia quando o alvo não existe ou está em
  estado incompatível.
- **Proteção de dados e erros**: emails e telefones são mascarados nas
  listagens; mensagens e nomes vindos de terceiros saem em `untrusted_content`;
  falhas de rede ou `5xx` após escrita retornam `uncertain_outcome` com a
  ferramenta de conferência, sem repetir a operação sozinho.

## Exemplos executáveis

- **STDIO local**: [mcp/examples/stdio/main.go](../mcp/examples/stdio/main.go)
- **Streamable HTTP com OAuth 2.1**: [mcp/examples/http/main.go](../mcp/examples/http/main.go)

## Catálogo de ferramentas

Consulte todas as ferramentas, parâmetros, retornos, erros e operações excluídas
em [mcp/docs/tools.md](../mcp/docs/tools.md) e no guia do módulo em
[mcp/README.md](../mcp/README.md).
