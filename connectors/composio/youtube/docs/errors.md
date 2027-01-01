# Tratamento de erros e redação de segredos

O pacote separa falhas da plataforma Composio das falhas da API do YouTube:

- **Erros da Composio** (conta desconectada, chave inválida, parâmetro ausente na Composio): retornam o erro original do `composio-sdk-go` (`*composio.ToolExecutionError`, `*composio.APIError`, etc.).
- **Erros da API do YouTube** (cota excedida, vídeo não encontrado, permissão negada, comentários desativados): retornam `*ProviderError`, que responde a `errors.Is(err, youtube.ErrProviderAPI)` e `errors.Is(err, composio.ErrProviderError)` e implementa `Unwrap()` para `*composio.ToolExecutionError`.

```go
var providerErr *youtube.ProviderError
if errors.As(err, &providerErr) {
	log.Printf("YouTube falhou: slug=%s status=%d code=%s log_id=%s",
		providerErr.ToolSlug, providerErr.Status, providerErr.Code, providerErr.LogID)
}
```

## Sentinelas dos atalhos

| Sentinela | Quando ocorre |
| --- | --- |
| `ErrProviderAPI` | Falha originada na API do YouTube |
| `ErrUnrecognizedResponse` | Resposta da ferramenta em formato não reconhecido (verifique `Raw` e `LogID`) |
| `ErrMissingResultField` | Resposta sem identificador essencial (por exemplo `VideoID` após upload) |
| `ErrInvalidPrivacyStatus` | `PrivacyStatus` fora de `"private"`, `"unlisted"` ou `"public"` |
| `ErrInvalidThumbnailURL` | URL de capa inválida ou sem `https://` |
| `ErrRepeatedPageToken` | Cursor de paginação repetido em `ListComments` (retorna itens já lidos junto com o erro) |
| `ErrCaptionTooLarge` | Arquivo de legenda acima de 100 MiB em `UploadCaption` |

## Proteção de chaves de transmissão ao vivo e dados pessoais

As ferramentas de live (`CreateLiveStream`, `ListLiveStreams`, `UpdateLiveStream`) podem retornar a **chave de transmissão ao vivo** (`streamName`) e URLs `rtmp://`/`rtmps://` no payload bruto.

- `ProviderError.Error()`, `ProviderError.String()`, `ProviderError.Message` e `ProviderError.Data` redigem automaticamente chaves de stream (`streamName`, `streamKey`, `ingestionAddress`, `rtmp://`, `rtmps://`).
- `ToolResult.String()` e o `String()` dos resultados de atalhos nunca imprimem o payload bruto (`Raw`), comentários ou chaves.
- **Nunca registre `ToolResult.Data` ou `Raw` em logs** ao chamar ações de live stream, membros do canal ou Super Chat.
