# 0003 Ergonomia, segurança e testes para módulos SDK

Status: done

## Objetivo

Trazer para a base `go-sdk-mcp` (v0.2.0) os padrões repetidos nos módulos reais (`orkesio-sdk-go/mcp` e `asaas-sdk-go/mcp`) de forma puramente aditiva: leitura tipada de argumentos, prévia segura e conteúdo não confiável, classificação de `uncertain_outcome` e detalhe sanitizado de recusas 4xx, validação de URL pública HTTPS, registro genérico de contas por usuário com ambiente opcional, grupos isolados, confirmação condicional (`ShouldConfirm`), permissão de escrita em massa (`bulk_write`), limite de taxa por ferramenta (`ToolRateLimit`), `oauth.EnsureUser` e asserções gerais em `mcptest` (cobertura de prévia por `inputSchema` e contrato de catálogo).

## Requisitos

- R1: `ToolCall` oferece leitura tipada de argumentos (`String`, `RequiredString`, `StringPtr`, `Int`, `RequiredInt`, `IntPtr`, `Bool`, `RequiredBool`, `BoolPtr`, `StringSlice`, `Date`, `RequiredDate`, `DatePtr`, `RejectUnusedArgs`) com erros `*ToolError` (`invalid_arguments`) claros.
- R2: Helpers de prévia segura e conteúdo não confiável: `SanitizePreviewLine`, `QuotePreviewLabel`, `FormatPreviewBody`, `FormatPreviewSlice`, `PreviewChange`/`FormatPreviewChanges`, `MaskDocument`, `FormatDocument`, `DigitsOnly`, `Untrusted`/`UntrustedText`.
- R3: Classificação de resultado incerto (`CodeUncertainOutcome`, `IsUncertainOutcome`, `UncertainOutcomeError`) para rede, prazo e 5xx após envio sem retry automático, e detalhe sanitizado de recusa 4xx em uma linha com limite e mascaramento de segredos/CPF/CNPJ (`MaskSensitiveText`, `UpstreamRejectionDetail`, `UpstreamRejectionError`).
- R4: Validação de URL pública HTTPS (`ValidatePublicHTTPSURL`, `IsPublicHost`, `SanitizeURLForOutput`, `SanitizeIntegrationURL`) recusando esquemas não-HTTPS, credenciais, fragmentos, portas não-443/inválidas, ponto final, rótulo único, TLD numérico/hex, IPv4 decimal/octal/hex, IPv6 mapeado, CGNAT e redes internas.
- R5: Registro genérico de contas por usuário no pacote `accounts` (`Registry[Cfg, Client]`, `Entry[Cfg]`, `Resolved[Client]`, `Summary`, `Builder`) com ambiente opcional, construção do cliente pelo registro, `HasEnvironment`, `ListAccounts` (`sdkmcp.AccountLister`) e erros padronizados.
- R6: Grupo isolado (`Module.IsolatedGroups`, `Module.AllGroups`, `WithAllGroups()`): grupos isolados só ligam quando citados pelo nome, nunca por "todos" e nunca em `Default: true`.
- R7: Extensões aditivas dos aprendizados: `Tool.ShouldConfirm` (sem dispensar confirmação em `delete`/`BulkDestructive`/`BulkWrite`), permissão `BulkWrite` (`AllowBulkWrite()`, `auth.ScopeBulkWrite`, `CodeBulkWriteDisabled`), `Tool.RateLimit` (`ToolRateLimit` com custo por chamada via `CostFunc` e relógio injetado) e `oauth.EnsureUser`.
- R8: `mcptest` oferece `AssertPreviewCoversInputSchema` (lê `inputSchema`, exige cada argumento na prévia com exceções nomeadas e motivo) e `AssertCatalogContract` + `RequestRecorder` (confere cobertura, ferramenta registrada, método e rota HTTP, e motivo nas exclusões).
- R9: `tooldocs` gera e valida `mcp/docs/tools.md` e `mcp/docs/tools.json` (com `schema_version`, grupos isolados, parâmetros recursivos do `inputSchema`, enums, retorno, erros, exemplo de pedido, exemplo de prévia e `methods[]`) a partir do `sdkmcp.Module` e de um catálogo em português (`tools.pt.json`), rejeitando chaves faltando, sobrando, vazias, `TODO` ou repetição do nome, além de oferecer `Skeleton` e `AssertUpToDate`.

## Uso

```go
name, err := call.RequiredString("name")
if err != nil {
    return nil, err
}
dueDate, err := call.DatePtr("due_date")
if err != nil {
    return nil, err
}
safeLabel := sdkmcp.QuotePreviewLabel(name)
body := sdkmcp.FormatPreviewBody("MESSAGE", "Hello\nWorld")
_ = dueDate
_ = safeLabel
_ = body
```

## Superfície

| Nome | Mudança | Descrição |
| --- | --- | --- |
| `ToolCall.String` | novo | leitura opcional de argumento string |
| `ToolCall.RequiredString` | novo | leitura obrigatória de argumento string não vazio |
| `ToolCall.StringPtr` | novo | leitura de ponteiro string (`nil` quando ausente) |
| `ToolCall.Int` | novo | leitura opcional de argumento inteiro |
| `ToolCall.RequiredInt` | novo | leitura obrigatória de argumento inteiro |
| `ToolCall.IntPtr` | novo | leitura de ponteiro inteiro (`nil` quando ausente) |
| `ToolCall.Bool` | novo | leitura opcional de argumento booleano |
| `ToolCall.RequiredBool` | novo | leitura obrigatória de argumento booleano |
| `ToolCall.BoolPtr` | novo | leitura de ponteiro booleano (`nil` quando ausente) |
| `ToolCall.StringSlice` | novo | leitura de lista de strings |
| `ToolCall.Date` | novo | leitura opcional de data `YYYY-MM-DD` |
| `ToolCall.RequiredDate` | novo | leitura obrigatória de data `YYYY-MM-DD` |
| `ToolCall.DatePtr` | novo | leitura de ponteiro de data `YYYY-MM-DD` (`nil` quando ausente) |
| `ToolCall.RejectUnusedArgs` | novo | recusa argumentos que não pertencem à ação escolhida |
| `SanitizePreviewLine` | novo | sanitiza texto de terceiro em uma linha com teto de runas |
| `QuotePreviewLabel` | novo | sanitiza e envolve rótulo de terceiro entre aspas (teto 60 runas) |
| `FormatPreviewBody` | novo | cita corpo multilinha com `> `, contagem e delimitadores BEGIN/END |
| `FormatPreviewSlice` | novo | formata lista de strings em uma linha segura |
| `PreviewChange` | novo | descreve campo alterado (`Field`, `Before`, `After`) |
| `FormatPreviewChanges` | novo | formata `antes -> depois` somente dos campos alterados |
| `MaskDocument` | novo | mascara CPF e CNPJ preservando dígitos centrais |
| `FormatDocument` | novo | exibe CPF/CNPJ mascarado ou completo conforme o contexto |
| `DigitsOnly` | novo | extrai apenas dígitos ASCII de uma string |
| `UntrustedText` | novo | envelope estruturado de conteúdo não confiável |
| `Untrusted` | novo | construtor de `UntrustedText` |
| `IsUncertainOutcome` | novo | classifica erro após envio (rede, prazo, decode, 5xx) |
| `UncertainOutcomeError` | novo | constrói `*ToolError` `uncertain_outcome` com texto de conferência |
| `MaskSensitiveText` | novo | mascara chaves, tokens e CPF/CNPJ em textos de erro |
| `UpstreamRejectionDetail` | novo | formata detalhes 4xx em linha única limitada e mascarada |
| `UpstreamRejectionError` | novo | constrói `*ToolError` de recusa 4xx com detalhe sanitizado |
| `ValidatePublicHTTPSURL` | novo | valida URL pública HTTPS contra SSRF e endereços internos disfarçados |
| `IsPublicHost` | novo | verifica se um host é público e não interno/disfarçado |
| `SanitizeURLForOutput` | novo | remove credenciais, query e fragmento de URLs em respostas |
| `SanitizeIntegrationURL` | novo | oculta caminho (`/…`), query e credenciais de URLs de webhook/integração |
| `WithAllGroups` | novo | ativa todos os grupos não isolados de todos os módulos |
| `AllowBulkWrite` | novo | libera ferramentas de escrita em massa (`bulk_write`) |
| `ToolRateLimit` | novo | limite de taxa por ferramenta em janela deslizante com custo configurável |
| `accounts.Registry` | novo | registro genérico por usuário com ambiente opcional e construção de cliente |
| `oauth.EnsureUser` | novo | garante a existência de um usuário local e devolve `auth.UserRecord` |
| `mcptest.AssertPreviewCoversInputSchema` | novo | valida que toda propriedade do `inputSchema` aparece na prévia |
| `mcptest.AssertCatalogContract` | novo | valida cobertura de catálogo, existência da ferramenta, método/rota e exclusões |
| `mcptest.RequestRecorder` | novo | gravador thread-safe de requisições HTTP para testes de catálogo |
| `tooldocs.Build` | novo | valida `sdkmcp.Module` + catálogo em português e gera `Document` canônico |
| `tooldocs.RenderMarkdown` | novo | renderiza `mcp/docs/tools.md` portátil em português |
| `tooldocs.RenderJSON` | novo | renderiza `mcp/docs/tools.json` versionado para o espelho `docs/sdk.json` |
| `tooldocs.Skeleton` | novo | gera chaves ausentes com `TODO` preservando textos existentes |
| `tooldocs.WriteFiles` | novo | gera `mcp/docs/tools.md` e `mcp/docs/tools.json` a partir do catálogo |
| `tooldocs.CheckFiles` | novo | valida catálogo e compara Markdown e JSON gerados com os arquivos em disco |
| `tooldocs.AssertUpToDate` | novo | asserção de teste para manter `tools.md` e `tools.json` sempre em dia |

## HTTP

Nenhuma rota HTTP nova; o suporte ao escopo `bulk_write` usa os endpoints OAuth e MCP declarados na spec 0002.

## Variáveis

Nenhuma variável de ambiente nova é lida automaticamente.

## Erros

| Situação | Erro |
| --- | --- |
| Argumento ausente, tipo errado, data inválida ou argumento não usado | `*ToolError` com código `invalid_arguments` |
| Falha de rede, prazo ou HTTP 5xx após envio | `*ToolError` com código `uncertain_outcome` (`Retryable: false`) |
| Recusa HTTP 4xx da API externa | `*ToolError` (`upstream_rejected`/401/403/404/429) com detalhe mascarado em linha única |
| URL não-HTTPS, porta inválida, credencial ou host interno/disfarçado | `*ToolError` com código `invalid_url` |
| Conta ausente, ambígua ou não encontrada em `accounts.Registry` | `*ToolError` (`account_not_configured`, `account_required`, `account_not_found`) |
| Ferramenta `BulkWrite` sem `AllowBulkWrite()` ou escopo `bulk_write` | `*ToolError` com código `bulk_write_disabled` |
| Excesso no limite de taxa por ferramenta (`Tool.RateLimit`) | `*ToolError` com código `rate_limited` (`Retryable: true`) |

## Testes

- [x] R1: TestToolCallTypedArgs: testa leitura tipada de texto, inteiro, booleano, lista, data, ponteiros, overflow/fração e `RejectUnusedArgs`
- [x] R2: TestPreviewHelpersAndUntrusted: testa linha única sem controle/bidi/U+2028, corpo citado com `> ` e contagem, diff somente do que muda, CPF/CNPJ mascarado/completo e `Untrusted`
- [x] R3: TestUncertainOutcomeAndUpstreamRejection: testa classificação de rede, prazo, decode e 5xx como `uncertain_outcome`, e 4xx com detalhe limitado e segredos/CPF/CNPJ mascarados
- [x] R4: TestValidatePublicHTTPSURL: testa bloqueio de endereços internos disfarçados, decimal, octal, hex, IPv6 mapeado, CGNAT, porta inválida/não-443, ponto final, rótulo único e sanitização de URL
- [x] R5: TestAccountsRegistry: testa isolamento por usuário, ambiente opcional/restrito, construção do cliente pelo registro, `ListAccounts`, `HasEnvironment` e erros de ambiguidade
- [x] R6: TestIsolatedGroups: testa que grupo isolado só liga pelo nome, nunca por `WithAllGroups()` ou `Module.AllGroups`, e falha se usado com `Default: true`
- [x] R7: TestShouldConfirmBulkWriteRateLimitAndEnsureUser: testa `ShouldConfirm`, `BulkWrite`/`AllowBulkWrite`/`bulk_write`, `ToolRateLimit` com `CostFunc` e `oauth.EnsureUser`
- [x] R8: TestMCPTestPreviewCoverageAndCatalogContract: testa `AssertPreviewCoversInputSchema` e `AssertCatalogContract` em casos válidos, falhas e exceções nomeadas
- [x] R9: TestToolDocsGenerateAndCheck: testa `tooldocs.Build`, `RenderMarkdown`, `RenderJSON`, `Skeleton`, `WriteFiles`, `CheckFiles`, `AssertUpToDate` e todas as rejeições (falta, sobra, vazio, TODO, repetição do nome)

## Tarefas

- [x] Implementar `args.go`, `preview.go`, `upstream.go`, `urlcheck.go` e extensões em `module.go`, `options.go`, `permissions.go`, `errors.go`, `server.go`, `confirm.go`
- [x] Implementar pacote `accounts` (`accounts/registry.go`) e `oauth.EnsureUser` + suporte a `bulk_write` em `auth`, `auth/oauth` e `httpserver`
- [x] Implementar `mcptest/preview.go`, `mcptest/catalog.go` e pacote `tooldocs` (`tooldocs/tooldocs.go`, `tooldocs/render.go`)
- [x] Escrever testes com 100% de cobertura, validar Go 1.26 e Go 1.27, `-race` e `golangci-lint`
- [x] Atualizar marca (`brand/go-sdk`), `README.md`, `docs/`, `CHANGELOG.md` e versão `0.2.0` (raiz e `store/sqlite`)

## Notas

- 2027-01-01: versão 0.2.0 concluída com 100% de cobertura, `-race`, `golangci-lint` limpo e testes em Go 1.26 e Go 1.27.
