# Tratamento de erros

O pacote separa falhas da plataforma Composio de falhas vindas da API do Google Meet e expõe sentinelas próprias para os atalhos.

## Erros do Google Meet vs. erros da Composio

- **Erro da API do Google Meet (`*ProviderError`):** quando o Google Meet responde com erro (por exemplo, `403 PERMISSION_DENIED`, `404 NOT_FOUND` ou `429 RESOURCE_EXHAUSTED`), o cliente envolve o `*composio.ToolExecutionError` em `*meet.ProviderError`.
  - `errors.Is(err, meet.ErrProviderAPI)` retorna `true`.
  - `errors.Is(err, composio.ErrProviderError)` retorna `true`.
  - `errors.As(err, &pe)` expõe `pe.ToolSlug`, `pe.LogID`, `pe.Code`, `pe.Status`, `pe.Message` e `pe.Data`.
  - `pe.Unwrap()` devolve o `*composio.ToolExecutionError` original.
- **Erro da plataforma Composio:** falhas de autenticação na Composio, conta conectada inválida ou parâmetro ausente na plataforma permanecem como `*composio.ToolExecutionError` ou `*composio.APIError`, sem virar `*ProviderError`.

```go
var pe *meet.ProviderError
if errors.As(err, &pe) {
	log.Printf("erro Google Meet %s (status=%d code=%s log_id=%s)", pe.ToolSlug, pe.Status, pe.Code, pe.LogID)
}
```

## Sentinelas dos atalhos

- `ErrUnrecognizedResponse`: a ferramenta respondeu sucesso, mas em um formato não reconhecido pelo atalho (ou com um item de lista que não é objeto JSON). `LogID` e `Raw` continuam preenchidos no resultado devolvido.
- `ErrConfirmationRequired`: `EndConference` foi chamado sem `ConfirmEndActive: true`. Nenhuma chamada HTTP é enviada.
- `ErrRoomResultUncertain`: `CreateRoom` recebeu sucesso sem `name` nem `meetingUri`. Confira no Google Meet antes de repetir para não criar sala duplicada.
- `ErrConferenceNotFound`: `LatestConference` recebeu uma lista vazia reconhecida.
- `ErrTranscriptNotFound`: `FullTranscript` não encontrou nenhuma transcrição para a conferência informada.
- `ErrRepeatedPageToken`: o serviço repetiu o mesmo cursor de paginação (`nextPageToken`). O atalho interrompe o laço e devolve os itens já lidos junto com o erro.

## `LogID`, `Raw` e proteção de dados pessoais

- Mesmo quando uma chamada retorna erro, `LogID` (ou `LogIDs`) e `Raw` (e `Raws` em atalhos com várias chamadas) são preservados no resultado para diagnóstico.
- `ProviderError.Error()` remove quebras de linha e caracteres de controle e limita o tamanho final a 512 bytes.
- Mensagens de erro do pacote nunca incluem e-mails de participantes, nomes de pessoas, falas de transcrição ou chaves de API.
