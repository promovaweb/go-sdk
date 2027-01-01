# Erros e proteção contra duplicação

## Erros da API do LinkedIn vs. erros da Composio

Quando a execução de uma ferramenta falha com HTTP 200 e `successful: false`, o pacote classifica automaticamente a origem do erro:

- **Erro da API do LinkedIn (`*linkedin.ProviderError`)**: compatível com `errors.Is(err, linkedin.ErrProviderAPI)`, `errors.Is(err, composio.ErrProviderError)` e `errors.Is(err, composio.ErrToolExecution)`. Expõe `Code`, `Status`, `ToolSlug`, `LogID`, `Message` e `Data`, e implementa `Unwrap()` para o `*composio.ToolExecutionError` original.
- **Erro da plataforma Composio (`*composio.ToolExecutionError`)**: exemplos como conta conectada inativa, Auth Config ausente ou parâmetro inválido. Compatível com `errors.Is(err, composio.ErrToolExecution)`, mas **não** com `linkedin.ErrProviderAPI`.
- **Erro HTTP da Composio (`*composio.APIError`)**: status HTTP não `2xx` (como `401 Unauthorized` ou `429 Too Many Requests`), compatível com `composio.ErrUnauthorized`, `composio.ErrRateLimited` e demais sentinelas de `composio-sdk-go`.

```go
res, _, err := li.CreatePost(ctx, linkedin.CreatePostParams{
	Author:     "urn:li:organization:123",
	Commentary: "Atualização da empresa",
})
if errors.Is(err, linkedin.ErrProviderAPI) {
	var pe *linkedin.ProviderError
	if errors.As(err, &pe) {
		return fmt.Errorf("linkedin rejeitou (status=%d code=%s log=%s): %w", pe.Status, pe.Code, pe.LogID, err)
	}
}
if errors.Is(err, composio.ErrToolExecution) {
	return fmt.Errorf("erro na plataforma composio: %w", err)
}
```

## Sentinelas dos atalhos de publicação

| Sentinela | Quando ocorre | Como reagir |
| --- | --- | --- |
| `linkedin.ErrProviderAPI` | Falha originada na API do LinkedIn | Conferir `ProviderError.Status` e `Code` (ex.: `403` sem `w_organization_social`) |
| `linkedin.ErrAssetNotReady` | Imagem, documento ou vídeo entrou em `PROCESSING_FAILED` ou esgotou tentativas de polling | Inspecionar o URN retornado no resultado; nenhuma publicação foi feita |
| `linkedin.ErrPublishResultUncertain` | A publicação retornou sucesso sem `post_id`/`id`/`post_urn` | **Não repita automaticamente**: confira o feed do LinkedIn antes de tentar novamente |
| `composio.ErrWriteResponseUnreadable` | Resposta `2xx` ilegível em operação de escrita | **Não repita automaticamente**: confira o feed antes de tentar novamente |

## Proteção contra post duplicado e vazamento de credenciais

- Operações de publicação, comentário, upload e exclusão **nunca são repetidas automaticamente** pelo cliente HTTP nem seguem redirecionamentos.
- Em `PublishImagePost`, `PublishVideoPost` e `UploadDocumentAndWait`, uma falha em qualquer etapa devolve o resultado com o URN já criado (`ImageURN`, `VideoURN`, `DocumentURN`) e o último `Status` observado, e o pacote **nunca publica** antes do ativo chegar a `AVAILABLE`.
- Credenciais da Composio (`Secret`) e dados pessoais ecoados pela API são redigidos automaticamente antes de chegarem a `*ProviderError` ou `*composio.ToolExecutionError`.
- URLs pré-assinadas usadas em `PublishImagePost` e `UploadDocumentAndWait` nunca recebem chaves da Composio e nunca aparecem em erros ou logs.
