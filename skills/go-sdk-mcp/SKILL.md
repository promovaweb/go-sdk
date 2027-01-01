---
name: go-sdk-mcp
description: Projeta e implementa servidores MCP sobre github.com/promovaweb/go-sdk/mcp (stdio e Streamable HTTP, OAuth 2.1, permissões em duas camadas, confirmação vinculada à prévia, Resources, Prompts, Completion, Catalog(), CallTool in-process e mcp/store/sqlite). Use quando a pessoa pedir para criar, evoluir ou endurecer um servidor MCP.
---

# Construir servidores MCP com `go-sdk/mcp`

Um servidor MCP apoia-se em `github.com/promovaweb/go-sdk/mcp` (com persistência
SQLite opcional em `github.com/promovaweb/go-sdk/mcp/store/sqlite`) e integra-se
diretamente com `identity/` e `tenant/`. Nunca reescreva o que a fundação já
entrega e nunca acople `mcp/` a Bubble Tea (`tui/`) ou Cobra (`cli/`).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/mcp
go get github.com/promovaweb/go-sdk/mcp/store/sqlite
```

## Capacidades da fundação

- **Transportes**: STDIO local (`RunStdio`, `ConnectStdio`) e Streamable HTTP (`mcp/httpserver`) com hooks limpos de `http.Handler` e OAuth 2.1 (`mcp/auth/oauth`).
- **Permissões em duas camadas**: teto global no servidor (`Permissions`) e teto por módulo (`Module`), com escrita desligada por padrão, exclusão separada e lotes marcados com `BulkWrite: true` (`AllowBulkWrite()`).
- **Confirmação vinculada à prévia**: `confirm_token` e Elicitation com vínculo à prévia (`preview_changed`) e limite de 32 KiB (`preview_too_large`).
- **Resources, Prompts e Completion**: suporte nativo às primitivas MCP além de ferramentas.
- **Introspecção e invocação in-process**: `Catalog()` expõe o catálogo completo de ferramentas para documentação, `go-sdk/server` e CLI; `CallTool` permite invocar ferramentas dentro do mesmo processo passando pelo mesmo pipeline de validação e permissões.
- **Persistência**: `mcp/store/memory` para testes e uso efêmero; `mcp/store/sqlite` (`modernc.org/sqlite`) para persistência local sem CGO.
- **Multi-conta e ambiente**: contas isoladas por usuário via `mcp/accounts` (`accounts.Registry`), com ambiente (`sandbox` ou `production`) explícito nas respostas e prévias.

## Estrutura recomendada de um servidor MCP

1. Submódulo `<repo>/mcp` (ou pacote dedicado) com `go.mod` sem `replace` apontando para versões publicadas.
2. Exemplos executáveis em `examples/stdio` e `examples/http` (Streamable HTTP com OAuth 2.1).
3. Nomes de ferramentas no padrão `<servico>_*`, descrições e `inputSchema` em inglês (para o modelo ler) e documentação humana em português gerada pelo pacote `mcp/tooldocs` (`tools.md` e `tools.json`) com prévias reais gravadas (`mcptest.RecordPreviews`).
4. Perfil padrão enxuto (até 14 ferramentas) e somente leitura, desenhado a partir das perguntas reais de quem usa o serviço.
5. Operações que movem dinheiro, devolvem valor, cobram ou enviam mensagens a terceiros em `Module.IsolatedGroups`, com opção explícita do servidor e confirmação obrigatória.
6. Leitura tipada de argumentos pelos métodos de `sdkmcp.ToolCall` (`RequiredString`, `StringPtr`, `RequiredInt`, `Date`, `RejectUnusedArgs`).

## Regras essenciais de segurança e qualidade

- **Contagem e soma**: desconhecido nunca vira zero; `complete: true` só quando tudo foi lido e comparado com o total informado; soma de dinheiro com lista incompleta sai como `"desconhecido"`; filtro vale para todas as partes do resumo; moedas separadas em decimal exato.
- **Identidade e tenant**: confira ID, dono, tipo real do objeto e versão devolvidos pela API; vazio ou trocado recusa; dono nunca sai do conteúdo da resposta; propague `identity.Actor` e `tenant.Require(ctx)`.
- **Confirmação**: mostre inteiro tudo o que será enviado, apenas os campos pedidos com antes e depois, troca de lista mostrando quem entra, quem sai e quem continua, pessoas pelo nome, listas de argumentos item por item entre aspas e texto externo com `FormatPreviewField` ou `FormatPreviewBody`. Recuse argumento inválido, valor atual ilegível (nunca mostrar `"none"`) e ação em item já no estado pedido ainda na prévia.
- **Alcance lateral e destinos**: grupo desligado não pode ser disparado por outra ferramenta; URL de webhook, retorno ou mídia só aceita hosts HTTPS exatos configurados por quem monta o servidor (`urlcheck.go`).
- **Falhas, números e segredos**: `success: false` e falha parcial nunca saem como sucesso comum; envio incerto devolve `UncertainOutcomeError` sem repetir sozinho; chave de idempotência nova por execução; JSON do usuário sem `float64`; lista vazia é `[]`; segredos mascarados também em erros e consultas; identificador validado antes de entrar em caminho de URL.

## Verificação

Teste cada ferramenta com `github.com/promovaweb/go-sdk/mcp/mcptest` cobrindo
sucesso, permissão negada, prévia alterada, limites e casos hostis, garantindo
`go test -race ./...` e `go vet ./...` 100% offline.
