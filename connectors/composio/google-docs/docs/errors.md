# Tratamento de erros

O pacote separa falhas originadas na API do Google Docs de falhas da plataforma Composio ou de transporte HTTP.

## Tipos e sentinelas

| Erro | Quando ocorre | Como verificar |
| --- | --- | --- |
| `*ProviderError` | Erro devolvido pela API do Google Docs (cota, permissão, documento não encontrado, argumento inválido) | `errors.Is(err, docs.ErrProviderAPI)`, `errors.Is(err, composio.ErrProviderError)` ou `errors.As(err, &pe)` |
| `*composio.ToolExecutionError` | Erro da plataforma Composio (conta desconectada, auth config, validação da plataforma) | `errors.Is(err, composio.ErrToolExecution)` ou `errors.As(err, &toolErr)` |
| `ErrUnrecognizedResponse` | A ferramenta respondeu em formato não reconhecido pelo pacote (`LogID` e `Raw` preservados) | `errors.Is(err, docs.ErrUnrecognizedResponse)` |
| `ErrCreateResultUncertain` | `CreateFromMarkdown` retornou sucesso sem `documentId` | `errors.Is(err, docs.ErrCreateResultUncertain)` |
| `ErrCopyResultUncertain` | `FillTemplate` copiou o modelo sem receber `documentId` | `errors.Is(err, docs.ErrCopyResultUncertain)` |
| `ErrConflictingPlaceholderValue` | Um valor em `FillTemplate` contém outro marcador (recusado antes da cópia) | `errors.Is(err, docs.ErrConflictingPlaceholderValue)` |
| `ErrPlaceholdersUnmatched` | Um ou mais marcadores em `FillTemplate` tiveram zero ocorrências substituídas | `errors.Is(err, docs.ErrPlaceholdersUnmatched)` |
| `ErrReplacementsUnverified` | Uma ou mais respostas de troca em `FillTemplate` vieram sem informação de quantidade (`Unverified`) | `errors.Is(err, docs.ErrReplacementsUnverified)` |
| `ErrDocumentTextMissing` | `ReadText` não encontrou campo de texto na resposta (também casa `ErrUnrecognizedResponse`) | `errors.Is(err, docs.ErrDocumentTextMissing)` |
| `ErrExportContentMissing` | `ExportPDF` ou `ExportPDFTo` não recebeu bytes nem referência baixável | `errors.Is(err, docs.ErrExportContentMissing)` |
| `ErrPDFTooLarge` | PDF exportado excede `MaxPDFExportBytes` (10 MiB) ou `MaxBytes` em `ExportPDFTo` | `errors.Is(err, docs.ErrPDFTooLarge)` |
| `ErrIncompleteDownload` | Stream de `ExportPDFTo` terminou com menos bytes que `Content-Length` | `errors.Is(err, docs.ErrIncompleteDownload)` |

## Inspecionando `*ProviderError`

```go
var pe *docs.ProviderError
if errors.As(err, &pe) {
	fmt.Printf("slug=%s code=%s status=%d log_id=%s\n", pe.ToolSlug, pe.Code, pe.Status, pe.LogID)
}
```

`*ProviderError.Unwrap()` expõe o `*composio.ToolExecutionError` subjacente, mantendo a redação de credenciais e dados pessoais feita pelo `composio-sdk-go`. As mensagens de `Error()` têm tamanho limitado a 512 bytes e removem quebras de linha e caracteres de controle para uso seguro em logs.
