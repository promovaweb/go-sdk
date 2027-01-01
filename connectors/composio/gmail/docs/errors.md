# Tratamento de erros

O pacote `gmail` separa falhas da plataforma Composio de falhas vindas da API do Gmail.

## Erros da API do Gmail (`*ProviderError`)

Quando o Gmail recusa a chamada (por exemplo, cota excedida `429`, permissão insuficiente `403`, identificador inválido `400` ou recurso inexistente `404`), o método devolve `*gmail.ProviderError`:

- `errors.Is(err, gmail.ErrProviderAPI)` retorna `true`.
- `errors.Is(err, composio.ErrProviderError)` retorna `true`.
- `errors.As(err, &pe)` expõe `ToolSlug`, `LogID`, `Message`, `Code`, `Status`, `Data` e `Unwrap()` para `*composio.ToolExecutionError`.

```go
_, _, err := cli.GetMessage(ctx, gmail.GetMessageParams{MessageID: "id_invalido"})
var pe *gmail.ProviderError
if errors.As(err, &pe) {
	fmt.Printf("gmail status=%d code=%s log=%s\n", pe.Status, pe.Code, pe.LogID)
}
```

## Erros da plataforma Composio

Problemas de conta conectada ausente, Auth Config inválido, chave de API incorreta ou validação da Composio permanecem como `*composio.ToolExecutionError` (`composio.ErrToolExecution`) ou erros HTTP do `composio-sdk-go`, sem envolver em `*ProviderError`.

## Erros dos atalhos

- `ErrUnrecognizedResponse`: a ferramenta retornou sucesso com um formato não reconhecido pelo atalho (ou um item de lista inválido). Inspecione `Raw` e `LogID`.
- `ErrAttachmentsTooLarge`: o tamanho somado dos anexos excedeu 20 MiB (`MaxAttachmentsBytes`); nenhum arquivo é enviado nesse caso.
- `ErrSendResultUncertain`: `SendMessage` ou `ReplyThread` retornou sucesso sem `message_id`. Não repita automaticamente sem conferir a pasta Enviados.
- `ErrDraftResultUncertain`: `ComposeDraft` retornou sucesso sem `draft_id`.
- `ErrAttachmentContentMissing`: `DownloadAttachment` retornou sem bytes inline e sem referência de arquivo.

## Privacidade e segurança em erros

- Mensagens de validação nunca incluem endereços de e-mail, nomes, assuntos, corpos de mensagens ou tokens.
- `ProviderError.Error()` remove quebras de linha e caracteres de controle e limita o tamanho total (512 bytes) para uso seguro em logs estruturados.
- A redação de credenciais de requisição é mantida pelo `composio-sdk-go`.
- Nenhuma operação de escrita, envio ou exclusão se repete sozinha.
