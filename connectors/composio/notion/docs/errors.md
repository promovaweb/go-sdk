# Tratamento de erros

O pacote separa falhas da plataforma Composio de falhas devolvidas pela API do Notion e nunca transforma uma resposta desconhecida em sucesso vazio.

## Erros da API do Notion (`*ProviderError`)

Quando uma ferramenta falha por erro originado na API do Notion (por exemplo `object_not_found`, `validation_error`, `rate_limited`, status HTTP `4xx`/`5xx`), o método retorna `*ProviderError`:

```go
_, _, err := client.RetrievePage(ctx, notion.RetrievePageParams{PageID: id})
if err != nil {
	var provErr *notion.ProviderError
	if errors.As(err, &provErr) {
		log.Printf("Notion API error: code=%s status=%d log_id=%s", provErr.Code, provErr.Status, provErr.LogID)
	}
}
```

`*ProviderError` implementa:

- `errors.Is(err, notion.ErrProviderAPI)` → `true`
- `errors.Is(err, composio.ErrProviderError)` → `true`
- `Unwrap()` → devolve o `*composio.ToolExecutionError` original
- `Error()` → mensagem sanitizada em linha única (sem quebras de linha nem caracteres de controle) e limitada a 512 bytes, sem expor conteúdo de páginas, e-mails ou tokens.

## Erros da plataforma Composio

Erros como conta conectada ausente, chave de API inválida ou ferramenta inexistente permanecem como `*composio.ToolExecutionError` (ou outros tipos de erro do `composio-sdk-go`), sem serem embrulhados em `*ProviderError`.

## Sentinelas dos atalhos e progresso parcial

Nenhuma operação de escrita faz retry automático, e `LogID` e `Raw` são devolvidos também quando ocorre erro:

- `ErrUnrecognizedResponse`: `QueryDatabaseSimple` ou `Search` recebeu uma resposta fora do formato esperado ou um item que não decodifica como objeto JSON (nunca devolve lista vazia silenciosamente nem pula itens).
- `ErrPageCreateUncertain`: `CreateMarkdownPage` recebeu sucesso sem identificador da página.
- `ErrItemCreateUncertain`: `CreateDatabaseItem` recebeu sucesso sem identificador do item.
- `ErrAppendCursorMissing`: `AppendContent` com `After` em vários lotes não encontrou o ID do último bloco devolvido para encadear o lote seguinte; o resultado traz `Chunks`, `NextIndex`, `LogIDs` e `Raw`.
- `ErrTextTooLong`: propriedade `title` ou `rich_text` excede `MaxBlockTextUnits` (`2000` unidades UTF-16).
- `composio.ErrWriteResponseUnreadable`: a resposta de escrita não pôde ser lida após o envio.

Em todos esses casos, inspecione `LogID`, `Raw` e o workspace do Notion antes de tentar novamente.
