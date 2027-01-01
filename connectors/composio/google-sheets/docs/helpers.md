# Atalhos de leitura e escrita

Além dos 58 métodos tipados que correspondem um a um às ferramentas do catálogo, o pacote oferece quatro atalhos para as tarefas mais frequentes, sem exigir `json.RawMessage` de quem chama. Todos devolvem os campos reconhecidos junto com o `Raw` original retornado pela Composio.

## Segurança de entrada: `RAW` por padrão vs `USER_ENTERED`

Todos os atalhos de escrita (`AppendRows`, `UpdateRange` e `Create`) enviam `ValueInputOption: sheets.ValueInputRaw` (`"RAW"`) por padrão.

Com `RAW`, o Google Sheets grava cada texto exatamente como enviado, sem avaliar expressões iniciadas por `=`, `+`, `-` ou `@`. Isso evita **injeção de fórmulas** quando os dados vêm de formulários, webhooks ou terceiros.

Use `sheets.ValueInputUserEntered` (`"USER_ENTERED"`) **somente** quando os dados forem confiáveis e você quiser que o Google Sheets interprete fórmulas, números ou datas como se fossem digitados na interface:

```go
res, err := client.UpdateRange(ctx, sheets.UpdateRangeRequest{
	SpreadsheetID:    spreadsheetID,
	Range:            "'Resumo'!B2",
	Values:           [][]any{{"=SUM(Vendas!C2:C100)"}},
	ValueInputOption: sheets.ValueInputUserEntered,
})
```

## 1. `ReadRows` — ler intervalo como linhas com cabeçalho

Chama `GOOGLESHEETS_VALUES_GET` com `major_dimension: "ROWS"` e transforma a primeira linha em cabeçalhos para mapear cada linha seguinte em `map[string]string`:

- **Cabeçalhos vazios** viram `col_1`, `col_2`, conforme a posição.
- **Cabeçalhos repetidos** recebem sufixos `_2`, `_3`, sem descartar nenhuma coluna.
- **Linhas mais largas que o cabeçalho** recebem chaves `col_N` para as colunas extras; células faltantes viram `""`.
- **Números grandes** são decodificados com `json.Decoder.UseNumber()`, preservando todos os dígitos sem arredondamento de ponto flutuante.
- **Intervalo vazio**: uma resposta reconhecida sem `values` (ou com `values: []`) retorna resultado vazio com `err == nil`; respostas irreconhecíveis retornam `sheets.ErrUnrecognizedResponse` com `LogID` e `Raw` preenchidos.
- **Conteúdo preservado**: espaços no início ou fim das células são mantidos exatamente como vieram da planilha (sem `TrimSpace`).

```go
res, err := client.ReadRows(ctx, sheets.ReadRowsRequest{
	SpreadsheetID: spreadsheetID,
	Range:         "'Clientes'!A1:D200",
})
```

## 2. `AppendRows` — acrescentar linhas

Valida `SpreadsheetID`, `Range` e recusa lote vazio (`len(Rows) == 0`). Chama `GOOGLESHEETS_SPREADSHEETS_VALUES_APPEND` com `ValueInputRaw` e `InsertDataInsertRows` por padrão, sem repetição automática. Em caso de erro da ferramenta, `LogID` e `Raw` continuam preenchidos no resultado.

Em células de escrita, `nil` (JSON `null`) pula a célula sem preencher conteúdo e `""` grava uma string vazia.

```go
res, err := client.AppendRows(ctx, sheets.AppendRowsRequest{
	SpreadsheetID: spreadsheetID,
	Range:         "'Clientes'!A:C",
	Rows: [][]any{
		{"ana@example.com", "Ana Silva", "Ativo"},
	},
})
```

## 3. `UpdateRange` — atualizar célula ou intervalo

Valida `SpreadsheetID`, `Range` e recusa lista vazia. Chama `GOOGLESHEETS_VALUES_UPDATE` com `ValueInputRaw` por padrão, sem repetição automática. Em caso de erro da ferramenta, `LogID` e `Raw` continuam preenchidos no resultado.

Conforme a API oficial do Google Sheets (`spreadsheets.values.update`), `nil` (JSON `null`) mantém o valor existente na célula sem alterá-lo, enquanto `""` (string vazia) limpa a célula.

```go
res, err := client.UpdateRange(ctx, sheets.UpdateRangeRequest{
	SpreadsheetID: spreadsheetID,
	Range:         "'Clientes'!C2",
	Values:        [][]any{{"Inativo"}},
})
```

## 4. `Create` — criar planilha (com dados iniciais opcionais)

Chama `GOOGLESHEETS_CREATE_GOOGLE_SHEET1` sem repetição automática. Em caso de erro da ferramenta, `LogID` e `Raw` são preservados no resultado.

- Se a resposta vier com sucesso mas sem `spreadsheetId`, `Create` retorna `sheets.ErrCreateResultUncertain`: confira o Google Drive antes de tentar novamente para evitar planilhas duplicadas.
- Quando `Headers` ou `Rows` são informados, o atalho usa o nome da **primeira aba devolvida pela resposta de criação** (`sheets[0].properties.title`), nunca supondo `"Sheet1"`.
- Se a resposta não trouxer o nome da primeira aba ou se a gravação inicial falhar, `Create` devolve o `CreateResult` parcial (já com `SpreadsheetID`, `LogID` e `Raw`) e um erro compatível com `errors.Is(err, sheets.ErrInitialDataNotWritten)` (preservando também o erro original da escrita).

```go
res, err := client.Create(ctx, sheets.CreateRequest{
	Title:   "Controle de Leads 2027",
	Headers: []string{"Email", "Nome", "Origem"},
	Rows: [][]any{
		{"contato@example.com", "Contato Inicial", "Site"},
	},
})
```
