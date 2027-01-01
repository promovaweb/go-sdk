# Tratamento de erros

O pacote separa falhas da API do Zoom de falhas da plataforma Composio e nunca expõe segredos do Zoom nas mensagens de erro.

## `*ProviderError` e `ErrProviderAPI`

Quando o Zoom retorna erro (por exemplo, reunião não encontrada `3001`, gravação não encontrada `3301` ou limite de taxa `429`), o cliente envolve o erro em `*ProviderError`:

```go
res, err := client.MeetingSummary(ctx, zoom.MeetingSummaryRequest{
	MeetingID: "83767991819",
})
if err != nil {
	var pe *zoom.ProviderError
	if errors.As(err, &pe) {
		fmt.Printf("Zoom erro code=%s status=%d log_id=%s\n", pe.Code, pe.Status, pe.LogID)
	}
	if errors.Is(err, zoom.ErrProviderAPI) {
		// falha originada na API do Zoom (também casa com composio.ErrProviderError)
	}
}
```

Falhas da plataforma Composio (conta conectada ausente, chave inválida ou erro de validação da Composio) permanecem como `*composio.ToolExecutionError`.

## Sentinelas exportadas

| Sentinela | Quando ocorre |
| --- | --- |
| `ErrProviderAPI` | Falha originada na API do Zoom (`*ProviderError`). |
| `ErrUnrecognizedResponse` | Resposta bem-sucedida com formato não reconhecido pelo atalho; `Raw` e `LogID` ficam disponíveis no resultado. |
| `ErrMeetingResultUncertain` | `ScheduleMeeting` teve sucesso HTTP sem devolver `id` nem `join_url`; confira no Zoom antes de repetir. |
| `ErrConfirmationRequired` | `DeleteRecordings` com `Permanent: true` sem `ConfirmPermanentDelete: true`. |
| `ErrRepeatedPageToken` | Paginação devolveu um `next_page_token` repetido; os itens parciais já lidos acompanham o erro. |
| `ErrInstanceNotFound` | `MeetingSummary` por `MeetingID` numérico não encontrou instâncias passadas encerradas. |

## Redação de segredos em erros e logs

- `Error()`, `String()` e `GoString()` de `*ProviderError` removem caracteres de controle, limitam o tamanho e redigem `start_url`, `pwd=`, `zak=`, `access_token=`, senhas (`password`, `encrypted_password`, `h323_password`, `pstn_password`) e `download_access_token`, inclusive em respostas JSON malformadas.
- `ProtectedValue`, `ScheduledMeeting`, `MeetingSummary`, `UpcomingMeetingsResult` e `MeetingRecordingsResult` também mascaram segredos e `Raw` em `String()`, `GoString()`, `%+v` e `%#v`.
