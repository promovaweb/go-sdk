# 0001 Base, permissões e STDIO

Status: done

## Objetivo

Entregar o núcleo do `go-sdk-mcp` sobre `github.com/modelcontextprotocol/go-sdk` v1.9.1 com registro de módulos e ferramentas, permissões em listagem e execução, prévia de ações perigosas (MCP Elicitation e fallback `confirm_token`), respostas enxutas, erros acionáveis, log sanitizado, transporte STDIO, contratos de `auth` para a etapa 2, `mcptest` e exemplo completo em `examples/tickets`.

## Requisitos

- R1: registro de módulos e ferramentas com validação obrigatória de `ToolAnnotations`, grupos opcionais e perfil padrão enxuto.
- R2: permissões somente leitura por padrão, com escrita, exclusão e exclusão em massa por opt-in, conferidas em `tools/list` e `tools/call`.
- R3: confirmação de ações perigosas via MCP Elicitation (SEP-2322 e protocolo anterior) quando o cliente suporta, com fallback para `confirm_token` curto, de uso único e preso à ferramenta, conta e argumentos exatos.
- R4: respostas enxutas com teto de tamanho e aviso de corte, erros acionáveis (`*ToolError`) e registro de uso sanitizado (`UsageRecorder`).
- R5: transporte STDIO limpo (`stdout` exclusivo do protocolo; diagnósticos e logs em `stderr`).
- R6: pacote `auth` pronto para a etapa 2 sem acoplar HTTP ou SQLite ao núcleo STDIO, mais `mcptest` e exemplo `examples/tickets`.

## Uso

```go
srv, err := sdkmcp.New(
    sdkmcp.WithBranding(sdkmcp.Branding{Name: "tickets-mcp", Version: "0.1.0"}),
    sdkmcp.WithModule(ticketsModule),
)
if err != nil {
    return err
}
return srv.RunStdio(ctx)
```

## Superfície

| Nome | Mudança | Descrição |
| --- | --- | --- |
| `Server` | novo | servidor MCP com módulos, permissões, confirmação e STDIO |
| `New` | novo | cria e valida um `*Server` |
| `Module` | novo | agrupa ferramentas, perfil padrão e permissões de um SDK |
| `Tool` | novo | declara uma ferramenta MCP com anotações obrigatórias |
| `Permissions` | novo | política de leitura, escrita, exclusão e exclusão em massa |
| `ToolError` | novo | erro estruturado com código, causa e instrução de correção |
| `ListResult` | novo | envelope paginado com corte automático de itens |
| `UsageRecorder` | novo | interface de auditoria sanitizada sem dados sensíveis |
| `auth.Identity` | novo | identidade autenticada e escopos para a etapa 2 |
| `auth.Store` | novo | contrato de persistência para OAuth, chaves e contas |
| `mcptest.Harness` | novo | cliente MCP em memória para testes sem rede |

## HTTP

Nenhum endpoint HTTP nesta spec; transporte Streamable HTTP fica para a etapa 2.

## Variáveis

Nenhuma variável de ambiente é lida diretamente pela biblioteca.

## Erros

| Situação | Erro |
| --- | --- |
| Ferramenta sem `ToolAnnotations` ou incoerente | erro em `sdkmcp.New` |
| Chamada sem permissão | `*ToolError` (`permission_denied` ou `bulk_destructive_disabled`) |
| `confirm_token` inválido, expirado ou alterado | `*ToolError` (`invalid_confirm_token`) |
| Confirmação recusada ou cancelada | `*ToolError` (`confirmation_declined` ou `confirmation_cancelled`) |

## Testes

- [x] R1: TestNewValidationErrors: valida anotações obrigatórias, esquemas e opções de `New`
- [x] R1: TestProfilesGroupsPrefixAndMultiModule: valida grupos, perfil padrão enxuto, prefixo e composição multimódulo
- [x] R2: TestTwoLayerPermissionsListAndCall: confere permissões em `tools/list`, `tools/call`, teto do módulo e escopos de `auth.Identity`
- [x] R3: TestElicitationConfirmationFlows: cobre confirmação via MCP Elicitation (`accept`, `decline`, `cancel` e erro)
- [x] R3: TestConfirmTokenFallbackSecurity: cobre fallback `confirm_token` de uso único, expiração, alteração de argumentos e exclusão em massa
- [x] R4: TestResponseTruncationAndFormatting: cobre teto de tamanho e aviso de corte em listas e payloads grandes
- [x] R4: TestErrorsAndUsageSanitization: cobre `*ToolError` acionável e registro de uso sem segredos, argumentos nem dados pessoais
- [x] R5: TestStdioTransportIsolation: garante `stdout` exclusivo do protocolo e diagnósticos em `stderr`
- [x] R6: TestIdentityScopeAndExpiration: cobre `auth.Identity`, escopos e expiração
- [x] R6: TestHarnessLifecycleAndHelpers: cobre `mcptest.Harness` em memória e utilitários de teste
- [x] R1: TestInputSchemaValidationBeforeConfirmAndHandler: valida `InputSchema` na subida e antes da confirmação e do handler
- [x] R1: TestUnknownGroupsAndToolsFailInNew: falha em `New` para grupos ou ferramentas inexistentes listando opções válidas
- [x] R2: TestNonStdioWithoutOrExpiredIdentityBlocked: bloqueia conexões não-STDIO sem identidade ou com identidade expirada
- [x] R3: TestInputResponsesBoundToRequestState: prende `InputResponses` ao `RequestState` de uso único e argumentos exatos
- [x] R3: TestConfirmationPromptIncludesSanitizedDetails: sanitiza e limita `Summary` e `Details` na pergunta de confirmação
- [x] R3: TestConfirmStoreCapacityLimit: garante limite de armazenamento em memória de confirmações pendentes
- [x] R4: TestLongNumbersPreserveDigits: preserva inteiros longos de 64 bits via `json.Number`
- [x] R4: TestTruncationClearsNextCursorAndPreservesNumbers: limpa `next_cursor` e preserva números e ordem no corte
- [x] R4: TestInternalErrorCorrelationAndPanicRecovery: grava código de correlação e tipo do erro em `stderr` e recupera `panic`

## Tarefas

- [x] Implementar núcleo `sdkmcp` (`server.go`, `permissions.go`, `confirm.go`, `response.go`, `errors.go`, `usage.go`, `stdio.go`)
- [x] Implementar contratos de `auth` (`auth/auth.go`) sem dependência de HTTP ou SQLite
- [x] Implementar `mcptest` e exemplo completo `examples/tickets` com 100% de cobertura

## Notas

- 2027-01-01: base STDIO concluída com 100% de cobertura, `-race` e conferência de `go vet` para Linux, macOS e Windows.
