# Tratamento de erros e segurança

O pacote separa falhas da API do Google Sheets de falhas da plataforma Composio e protege logs contra vazamento de dados de planilhas e credenciais.

## Separando erros do Google Sheets e da Composio

- **Erros da API do Google Sheets** (como `403 PERMISSION_DENIED`, `404 NOT_FOUND`, `429 RESOURCE_EXHAUSTED` / cota excedida ou `400 INVALID_ARGUMENT`) são encapsulados em `*sheets.ProviderError`.
  - Compatível com `errors.Is(err, sheets.ErrProviderAPI)`.
  - Compatível com `errors.Is(err, composio.ErrProviderError)`.
  - `Unwrap()` devolve o `*composio.ToolExecutionError` subjacente.
- **Erros da plataforma Composio** (conta conectada ausente, ferramenta inválida, erro de autenticação na Composio) permanecem como `*composio.ToolExecutionError` (`errors.Is(err, composio.ErrToolExecution)`).

```go
res, err := client.ReadRows(ctx, sheets.ReadRowsRequest{
	SpreadsheetID: spreadsheetID,
	Range:         "'Vendas'!A1:E50",
})
if err != nil {
	var pe *sheets.ProviderError
	if errors.As(err, &pe) {
		return fmt.Errorf("google sheets status=%d code=%s log=%s: %w", pe.Status, pe.Code, pe.LogID, err)
	}
	return err
}
```

## Privacidade nos erros

- `*ProviderError.Error()` limita o comprimento da mensagem a 512 bytes, remove quebras de linha e caracteres de controle e trunca o `log_id` em 64 bytes.
- O cliente base `composio-sdk-go` já aplica redação de credenciais e tokens em `*composio.ToolExecutionError`.
- Erros de validação e codificação nos atalhos nunca incluem valores das células, nomes, e-mails ou tokens.

## Escritas sem repetição automática, sentinelas de criação e ações irreversíveis

- Nenhuma operação de escrita ou exclusão é repetida automaticamente pelo cliente. Em caso de `composio.ErrWriteResponseUnreadable`, verifique a planilha antes de tentar novamente.
- Em `ReadRows`, `AppendRows`, `UpdateRange` e `Create`, os campos `LogID` e `Raw` do resultado também ficam preenchidos quando a ferramenta devolve erro, facilitando o diagnóstico.
- Em `ReadRows`, uma resposta que não traz nenhuma forma reconhecida retorna `sheets.ErrUnrecognizedResponse` (com `LogID` e `Raw` preenchidos), nunca uma lista vazia silenciosa.
- Em `Create`:
  - `sheets.ErrCreateResultUncertain` indica que a chamada de criação concluiu sem retornar `spreadsheetId`; confira o Google Drive antes de repetir.
  - `sheets.ErrInitialDataNotWritten` indica que a planilha foi criada (`CreateResult.SpreadsheetID` está preenchido), mas os dados iniciais (`Headers`/`Rows`) não foram gravados (por falta do nome da primeira aba ou por erro na escrita, que permanece acessível via `errors.Is`/`errors.As`).
- As ferramentas destrutivas sem desfazimento via API estão marcadas em [tools.md](tools.md): `DeleteSheet`, `DeleteDimension`, `DeleteChart`, `ClearValues`, `BatchClearValues` e `BatchClearValuesByDataFilter`.
- Nos exemplos executáveis em [examples/](../examples/README.md), toda operação de escrita exige `COMPOSIO_CONFIRM_WRITE=yes`.
