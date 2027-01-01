# Tratamento de erros

O pacote separa falhas da API do TikTok de falhas da plataforma Composio e valida parâmetros antes do envio.

## Erros da API do TikTok (`*ProviderError`)

Quando o TikTok devolve erro (por exemplo, `403`, `429`, `scope_not_authorized` ou `spam_risk_too_many_posts`), o cliente envolve o erro em `*ProviderError`:

```go
_, err := client.PublishPhotos(ctx, in)
var provErr *tiktok.ProviderError
if errors.As(err, &provErr) {
	fmt.Printf("TikTok falhou: code=%s status=%d log_id=%s\n", provErr.Code, provErr.Status, provErr.LogID)
}
if errors.Is(err, tiktok.ErrProviderAPI) {
	// erro originado na API do TikTok
}
if errors.Is(err, composio.ErrProviderError) {
	// compatível com o erro sentinela da base Composio
}
```

## Sentinelas dos atalhos

| Sentinela | Quando ocorre |
| --- | --- |
| `ErrProviderAPI` | Falha retornada pela API do TikTok |
| `ErrUnrecognizedResponse` | Ferramenta retornou sucesso com formato não reconhecido (veja `Raw` e `LogID`) |
| `ErrInvalidPrivacyLevel` | `PrivacyLevel` fora dos 4 valores aceitos pelo TikTok |
| `ErrPrivacyLevelNotAllowed` | `PrivacyLevel` não permitido pela conta em `QueryCreatorInfo` |
| `ErrInvalidPhotoMode` | `Mode` diferente de `MEDIA_UPLOAD` e `DIRECT_POST` |
| `ErrInvalidPhotoURL` | URL vazia, sem `https://` ou com caractere de controle |
| `ErrConfirmationRequired` | `LeaveCollab` chamado sem `ConfirmLeave: true` |
| `ErrPublishFailed` | `WaitPublishStatus` recebeu status `FAILED` (veja `FailReason`) |
| `ErrPublishPending` | `WaitPublishStatus` atingiu `Timeout`, `MaxAttempts` ou cancelamento enquanto ainda processa |
| `ErrRepeatedCursor` | `RecentVideosSummary` detectou repetição de cursor na paginação |
| `ErrMissingResultField` | Resposta sem identificador essencial (ex.: `publish_id`); confira no TikTok antes de repetir |

## Segurança em logs e erros

- `*ProviderError.Error()` remove caracteres de controle e limita o tamanho a 512 bytes.
- `String()` e `GoString()` dos resultados de atalhos omitem `Raw`, `Raws` e conteúdo bruto.
- `LogID` e `Raw` são preenchidos também quando a ferramenta devolve erro.
