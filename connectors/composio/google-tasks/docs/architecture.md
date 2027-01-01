# Arquitetura do pacote

O pacote `tasks` (`github.com/promovaweb/go-sdk/connectors/composio/google-tasks`) é uma camada fina e tipada sobre [`github.com/promovaweb/go-sdk/connectors/composio`](https://github.com/promovaweb/go-sdk/connectors/composio).

## Estrutura de arquivos

- `client.go`: `Client`, `Option` (`WithVersion`, `WithConnectedAccountID`, `WithUserID`), `ToolResult` e `DefaultVersion` (`"20261116_00"`).
- `env.go`: `NewClientFromEnv` para inicializar a base Composio e o cliente Google Tasks em uma única chamada.
- `errors.go`: `*ProviderError`, `ErrProviderAPI`, `ErrUnrecognizedResponse` e classificação de falhas da API do Google Tasks vs. plataforma Composio.
- `tools.go`: constantes `Slug*`, structs `*Params` e métodos para todas as 18 ferramentas do catálogo oficial, com validação de obrigatórios antes do envio.
- `date.go`: tipo `Date` (calendário `AAAA-MM-DD` sem hora e sem conversão de fuso).
- `helpers.go`: atalhos de alto nível (`CreateTask`, `ListDueTasks`, `CompleteTask`, `ReopenTask`, `MoveTaskToList`, `ClearCompletedTasks`, `RemoveTaskList`) com leitura tolerante, preservação de `Title`/`Notes` sem `TrimSpace` e confirmação explícita em ações destrutivas.
- `catalog_reflect_test.go`: verificação por reflexão de todas as structs `*Params` contra o catálogo JSON da Composio.

## Garantias operacionais

1. **Dependência única**: o `go.mod` depende apenas de `github.com/promovaweb/go-sdk/connectors/composio`.
2. **Concorrência**: `Client` é imutável após a construção e seguro para uso simultâneo em múltiplas goroutines.
3. **Sem repetição automática em escrita**: toda execução de ferramenta passa por `composio.ToolsService.Execute`, que nunca repete automaticamente mutações ou exclusões.
4. **Privacidade em erros**: conteúdo de tarefas, títulos, notas e segredos não são interpolados em mensagens de erro.
