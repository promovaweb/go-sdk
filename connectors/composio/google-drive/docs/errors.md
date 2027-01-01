# Tratamento de erros

O pacote separa falhas da plataforma Composio (conta desconectada, chave inválida, slug inexistente) de falhas vindas da API do Google Drive.

## Erros da API do Google Drive (`*ProviderError`)

Quando o Google Drive rejeita uma operação (por exemplo, arquivo não encontrado, permissão insuficiente ou cota excedida), o método retorna `*drive.ProviderError`, compatível com:

- `errors.Is(err, drive.ErrProviderAPI)`
- `errors.Is(err, composio.ErrProviderError)`
- `errors.As(err, &providerErr)` (expõe `ToolSlug`, `LogID`, `Message`, `Code`, `Status` e `Data`)
- `Unwrap()` para `*composio.ToolExecutionError`

```go
var pe *drive.ProviderError
if errors.As(err, &pe) {
	fmt.Printf("drive falhou: status=%d code=%s log_id=%s\n", pe.Status, pe.Code, pe.LogID)
}
```

## Erros sentinela dos atalhos

- `ErrUnrecognizedResponse` — a ferramenta retornou sucesso em um formato não reconhecido pelo pacote (ou um item de lista que não decodifica como objeto). `LogID` e `Raw` continuam preenchidos no resultado devolvido.
- `ErrPublicShareRequiresOptIn` — `Share` com `Type: "anyone"` sem `AllowPublic: true`.
- `ErrOwnershipTransferRequiresOptIn` — `Share` com `Role: "owner"` sem `AllowOwnershipTransfer: true`.
- `ErrIncompleteDownload` — `DownloadTo` recebeu menos bytes do que o `Content-Length` informado.
- `ErrMissingResultField` — o Composio respondeu sucesso sem um campo essencial (em `UploadStream` e `MakeFolder`, o erro alerta que o item já pode existir no Drive e pede conferência antes de repetir).

## Proteção de segredos e dados pessoais

- `ProviderError.Error()` remove caracteres de controle e limita o tamanho final a 512 bytes.
- URLs assinadas de upload e download nunca aparecem em erros nem em `DownloadResult.String()`.
- E-mails, mensagens de notificação e conteúdo de arquivos não são incluídos em erros gerados pelo cliente.
