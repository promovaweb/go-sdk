# Módulo `csv`

Processamento de arquivos CSV em streaming com detecção automática de delimitador, suporte a BOM UTF-8, aliases de cabeçalho, relatório de erros linha a linha e proteção contra CSV Formula Injection.

- **Import path:** `github.com/promovaweb/go-sdk/infra/csv`
- **Dependências externas:** nenhuma (biblioteca padrão pura do Go)

## Recursos Principais

- **Detecção automática de delimitador:** `DetectDelimiter` identifica `,` ou `;` mesmo com BOM UTF-8 e campos entre aspas.
- **Mapeamento flexível de colunas:** `Row.Get` faz busca case-insensitive e `Row.GetAny` aceita múltiplos aliases de cabeçalho.
- **Importação resiliente em streaming:** `Import[T]` processa linha a linha com `ImportReport` (`TotalRows`, `Imported`, `Skipped`, `Errors`), suporte a `MaxRows`, `StopOnError` e cancelamento via `context.Context`.
- **Exportação segura:** `Export[T]` suporta delimitador configurável, `IncludeBOM` para Excel e `SanitizeFormulas` via `SanitizeCell` para neutralizar payloads iniciados por `=`, `+`, `-`, `@`, `\t` e `\r`.

## Uso Rápido

### Importação

```go
report, err := csv.Import(
	ctx,
	reader,
	csv.ReadOptions{TrimSpace: true, MaxRows: 10000},
	func(r csv.Row) (MyRecord, error) {
		email := r.GetAny("email", "E-mail")
		if email == "" {
			return MyRecord{}, csv.RowError{Field: "email", Message: "obrigatório"}
		}
		return MyRecord{Email: email}, nil
	},
	func(ctx context.Context, rec MyRecord) error {
		return repo.Save(ctx, rec)
	},
)
```

### Exportação

```go
err := csv.Export(
	ctx,
	writer,
	[]string{"Nome", "E-mail"},
	records,
	func(rec MyRecord) []string {
		return []string{rec.Name, rec.Email}
	},
	csv.WriteOptions{
		Delimiter:        ';',
		IncludeBOM:       true,
		SanitizeFormulas: true,
	},
)
```
