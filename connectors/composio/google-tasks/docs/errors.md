# Tratamento de erros

O pacote separa falhas da plataforma Composio, falhas da API do Google Tasks e falhas de contrato ou confirmação nos atalhos.

## Erros da API do Google Tasks (`*ProviderError`)

Quando uma ferramenta falha por motivo devolvido pela API do Google Tasks (por exemplo, cota esgotada, permissão insuficiente ou tarefa inexistente), o erro retornado é um `*tasks.ProviderError`:

```go
var providerErr *tasks.ProviderError
if errors.As(err, &providerErr) {
	fmt.Println("slug:", providerErr.ToolSlug)
	fmt.Println("status:", providerErr.Status, "code:", providerErr.Code)
	fmt.Println("log_id:", providerErr.LogID)
}
```

- `errors.Is(err, tasks.ErrProviderAPI)` é `true`.
- `errors.Is(err, composio.ErrProviderError)` também é `true`.
- `providerErr.Unwrap()` retorna o `*composio.ToolExecutionError` original.
- `Error()` tem limite de 512 bytes, remove quebras de linha e caracteres de controle e preserva a redação de segredos e dados pessoais feita pela base `composio-sdk-go`.

## Erros da plataforma Composio

Problemas como conta conectada inativa, parâmetro obrigatório rejeitado pela Composio ou erro HTTP de autenticação permanecem como `*composio.ToolExecutionError` ou erro HTTP da base (não correspondem a `ErrProviderAPI`).

## Preservação de `LogID` e `Raw`

Tanto os métodos gerados (`ToolResult`) quanto os atalhos (`CreateTaskResult`, `TaskResult`, `DueTasksResult`, `ClearCompletedResult`, `RemoveTaskListResult`) devolvem `LogID` (ou `LogIDs`) e `Raw` preenchidos mesmo quando a execução retorna erro, permitindo auditoria sem expor conteúdo pessoal na mensagem de erro. Atalhos que fazem várias chamadas (`CreateTask` com subtarefas e `ListDueTasks` paginado) devolvem também `Raws` com o payload original de todas as chamadas em ordem.

## Sentinelas dos atalhos

| Sentinela | Quando ocorre |
| --- | --- |
| `ErrProviderAPI` | Falha originada na API do Google Tasks. |
| `ErrUnrecognizedResponse` | A ferramenta respondeu sucesso, mas em um formato que o atalho não reconhece (nunca vira lista vazia silenciosa). Inspecione `Raw` e `LogID`. |
| `ErrInvalidDate` | Data de vencimento inválida ou fora do calendário gregoriano. |
| `ErrConfirmationRequired` | `ClearCompletedTasks` sem `ConfirmClear: true` ou `RemoveTaskList` sem `ConfirmDelete: true`. |
| `ErrRepeatedPageToken` | `ListDueTasks` recebeu um `nextPageToken` repetido; devolve o que já foi lido junto com o erro. |
| `ErrTaskResultUncertain` | `CreateTask` recebeu sucesso sem `id` na resposta; verifique a lista antes de tentar novamente para evitar duplicidade. |
