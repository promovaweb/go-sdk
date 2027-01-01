# Tratamento de erros

O pacote separa falhas da API do Slack de falhas da plataforma Composio e expõe sentinelas específicas para as proteções dos atalhos.

## Erros da API do Slack vs. Composio

- **`*ProviderError`** (compatível com `errors.Is(err, slack.ErrProviderAPI)` e `errors.Is(err, composio.ErrProviderError)`): falhas originadas na API do Slack (por exemplo, `channel_not_found`, `not_in_channel`, `ratelimited`, `time_in_past`). Expõe `ToolSlug`, `LogID`, `Message`, `Code`, `Status`, `Data` e `Unwrap()` para `*composio.ToolExecutionError`.
- **`*composio.ToolExecutionError`** (compatível com `errors.Is(err, composio.ErrToolExecution)`): falhas da própria plataforma Composio (conta conectada ausente, configuração de autenticação inválida, validação de entrada).

```go
var providerErr *slack.ProviderError
if errors.As(err, &providerErr) {
	log.Printf("Slack retornou %s (status=%d, log_id=%s)", providerErr.Code, providerErr.Status, providerErr.LogID)
}
```

## Sentinelas dos atalhos

| Sentinela | Quando ocorre |
| --- | --- |
| `ErrUnrecognizedResponse` | A ferramenta retornou um formato JSON não reconhecido pelo atalho (`Raw` e `LogID` preservados no resultado). |
| `ErrBroadcastMentionNotAllowed` | Texto contém `<!channel>`, `<!here>`, `<!everyone>` ou `<!subteam^ID>` sem `AllowBroadcastMentions: true`. |
| `ErrPublicExposureRequired` | `DownloadTo` chamado sem `AllowPublicURL: true`. |
| `ErrMessageResultUncertain` | Envio ou agendamento retornou sem `ts` ou `scheduled_message_id`; confira no Slack antes de repetir. |
| `ErrUploadResultUncertain` | Finalização de `UploadStream` retornou sem confirmação de arquivo; confira no Slack antes de repetir. |
| `ErrRepeatedCursor` | Paginação recebeu um cursor já consultado; o resultado devolve os itens já lidos. |
| `ErrIncompleteDownload` | Download terminou com menos bytes do que o `Content-Length` informado. |

## Privacidade e redação

- Conteúdo de mensagens, nomes de usuários, e-mails, URLs públicas de arquivos e a URL temporária de upload de `UploadStream` nunca aparecem em `String()`, `GoString()` nem em mensagens de erro.
- Em operações com várias chamadas (`OpenDM` + envio, paginação, upload em etapas), `LogIDs` e `Raws` preservam todas as chamadas já executadas mesmo quando uma etapa posterior falha.
