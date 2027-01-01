# Erros

As chamadas do pacote `instagram` podem falhar em três camadas distintas, todas
tratáveis com `errors.Is` e `errors.As`:

1. **Erros da Meta / Instagram Graph API (`*instagram.ProviderError`)**: falha
   retornada pela Meta durante a execução de uma ferramenta.
2. **Erros da plataforma Composio (`*composio.ToolExecutionError` ou `*composio.APIError`)**:
   conta conectada ausente, chave inválida, limite da Composio ou erro HTTP.
3. **Erros dos ajudantes de publicação (`ErrMediaNotReady`, `ErrPublishResultUncertain`)**:
   container que não atingiu `FINISHED` ou resposta de publicação sem `media_id`.

## Erros da Meta (`*ProviderError` e `ErrProviderAPI`)

Quando uma ferramenta retorna HTTP 200 com `successful: false` por causa da
Meta / Instagram Graph API, o pacote envolve o `*composio.ToolExecutionError`
em um `*instagram.ProviderError`, que casa com:

- `errors.Is(err, instagram.ErrProviderAPI)`
- `errors.Is(err, composio.ErrProviderError)`
- `errors.Is(err, composio.ErrToolExecution)`

```go
_, err := ig.PublishPhoto(ctx, req)
if errors.Is(err, instagram.ErrProviderAPI) {
	var provErr *instagram.ProviderError
	if errors.As(err, &provErr) {
		fmt.Printf("Meta code=%s subcode=%s status=%d type=%s fbtrace=%s log=%s\n",
			provErr.Code, provErr.Subcode, provErr.Status,
			provErr.Type, provErr.FBTraceID, provErr.LogID)
	}
}
```

### Códigos frequentes da Meta Graph API

| Código | Significado comum |
| --- | --- |
| `10` | Aplicativo sem permissão aprovada (exige App Review / escopo no Meta App) |
| `190` | Token expirado ou revogado (reconecte a conta na Composio) |
| `368` | Bloqueio temporário por política ou limite de uso |
| `9007` | Mídia ainda não pronta para publicação (`Media ID is not available`) |

## Erros da plataforma Composio

Erros originados na própria Composio (como conta conectada não encontrada,
`auth_config` inválido, validação de entrada ou código `7800`) **não** casam
com `instagram.ErrProviderAPI`; chegam como `*composio.ToolExecutionError` (para
erros lógicos de execução) ou `*composio.APIError` (para respostas HTTP não
2xx, como `composio.ErrUnauthorized`, `composio.ErrRateLimited`, etc.).

## Erros dos ajudantes multi-etapa

| Sentinela | Quando ocorre | O que fazer |
| --- | --- | --- |
| `instagram.ErrMediaNotReady` | Container em `ERROR`, `EXPIRED`, status inesperado ou esgotamento de `WithMaxPollAttempts` | Nenhum post foi publicado; inspecione `res.ContainerID` e `res.Status` |
| `instagram.ErrPublishResultUncertain` | `PublishMedia` respondeu sucesso sem `media_id` | **Não repita automaticamente**; consulte a conta antes de tentar de novo |
| `composio.ErrWriteResponseUnreadable` | Conexão caiu ao ler resposta 2xx de escrita | **Não repita automaticamente**; consulte a conta antes de tentar de novo |

## Proteção contra vazamento de credenciais e dados pessoais

Toda mensagem e payload de `*ProviderError` herda a redação automática executada
por `github.com/promovaweb/go-sdk/connectors/composio`: chaves de API (`COMPOSIO_API_KEY`),
valores `Secret` e dados sensíveis ecoados em erros são substituídos antes de
chegar ao chamador.
