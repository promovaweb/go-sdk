# Tratamento de erros

O pacote separa falhas da Meta Graph API de falhas da plataforma Composio e garante que `LogID` e `Raw` fiquem disponíveis mesmo quando uma ferramenta falha.

## Erros da Meta vs. Composio

- **Meta / Facebook Graph API**: retorna `*ProviderError`, compatível com `errors.Is(err, facebook.ErrProviderAPI)` e `errors.Is(err, composio.ErrProviderError)`. Expõe `Code`, `Subcode`, `Status`, `Type`, `FBTraceID`, `LogID`, `ToolSlug` e `Unwrap()` para `*composio.ToolExecutionError`.
- **Plataforma Composio**: permanece `*composio.ToolExecutionError` (ex.: conta conectada ausente, validação de entrada ou erro interno da Composio).

```go
var metaErr *facebook.ProviderError
if errors.As(err, &metaErr) {
	log.Printf("Meta falhou: code=%s subcode=%s trace=%s log_id=%s",
		metaErr.Code, metaErr.Subcode, metaErr.FBTraceID, metaErr.LogID)
}
```

## Sentinelas dos atalhos

| Sentinela | Quando ocorre |
| --- | --- |
| `ErrProviderAPI` | Falha originada na Meta Graph API. |
| `ErrUnrecognizedResponse` | A ferramenta retornou sucesso, mas o formato do JSON não foi reconhecido pelo atalho; inspecione `Raw` e `LogID`. |
| `ErrCursorLoop` | `ListPages` recebeu um cursor `after` repetido; os itens já lidos são devolvidos junto com o erro. |
| `ErrScheduleOutOfRange` | Horário de agendamento fora da faixa aceita pela ação (`CREATE_POST`: >= 10 min; `CREATE_PHOTO_POST`: futuro; `RESCHEDULE_POST`: 10 min a 6 meses). |
| `ErrPublishResultUncertain` | Publicação retornou sucesso sem `post_id`/`photo_id`; confira a Página antes de tentar novamente. |
| `ErrCommentResultUncertain` | Comentário retornou sucesso sem identificador; confira o post antes de tentar novamente. |
| `ErrMessageResultUncertain` | Envio no Messenger retornou sucesso sem `message_id`; confira a conversa antes de tentar novamente. |

## Segurança em mensagens de erro

`ProviderError.Error()` limita o tamanho a 512 bytes, remove quebras de linha e caracteres de controle, e herda a redação de segredos e dados pessoais do `composio-sdk-go`. Conteúdo de mensagens, nomes, e-mails e tokens nunca aparecem nos erros gerados pelo pacote.
