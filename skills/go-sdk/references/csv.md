# `infra/csv` — Importação e Exportação CSV em Streaming

Módulo independente (`stdlib` pura, zero dependências externas) para importação e exportação CSV em streaming com detecção automática de delimitador (`,` ou `;`), remoção transparente de BOM UTF-8, validação linha a linha com `RowError` e proteção contra *CSV Formula Injection*.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/csv
```

## Quando usar e integrações

- **Quando usar**: importar planilhas enviadas por usuários (inclusive Excel em português com `;` e BOM UTF-8) sem carregar o arquivo inteiro na memória e exportar relatórios seguros contra fórmulas maliciosas.
- **Integrações recomendadas**:
  - `infra/tempdir` para staging temporário em uploads e exports grandes.
  - `infra/storage` para persistir o CSV exportado em disco ou object storage.
  - `infra/jobs` para processar importações longas em segundo plano.

## Exemplo completo de uso

```go
package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/promovaweb/go-sdk/infra/csv"
)

type Contact struct {
	Email string
	Name  string
}

func main() {
	ctx := context.Background()
	raw := "\xef\xbb\xbfemail;nome\nana@example.com;Ana\nbeto@example.com;Beto\n"

	var imported []Contact
	report, err := csv.Import(
		ctx,
		strings.NewReader(raw),
		csv.ReadOptions{
			TrimSpace:     true,
			SkipEmptyRows: true,
			MaxRows:       10_000,
		},
		func(row csv.Row) (Contact, error) {
			email := row.GetAny("email", "e-mail")
			if email == "" {
				return Contact{}, errors.New("email obrigatório")
			}
			return Contact{
				Email: email,
				Name:  row.GetAny("nome", "name"),
			}, nil
		},
		func(_ context.Context, c Contact) error {
			imported = append(imported, c)
			return nil
		},
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("total=%d importados=%d erros=%d\n",
		report.TotalRows, report.Imported, len(report.Errors))

	var buf bytes.Buffer
	err = csv.Export(
		ctx,
		&buf,
		[]string{"email", "nome"},
		imported,
		func(c Contact) []string { return []string{c.Email, c.Name} },
		csv.WriteOptions{
			Delimiter:        ';',
			IncludeBOM:       true,
			SanitizeFormulas: true,
		},
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("csv exportado: %d bytes\n", buf.Len())
}
```

## Referência da API

### Leitura e importação

- `DetectDelimiter(sample []byte) rune` — detecta `,` ou `;` removendo BOM UTF-8 e ignorando aspas.
- `Import[T any](ctx context.Context, r io.Reader, opts ReadOptions, mapper func(Row) (T, error), sink func(context.Context, T) error) (ImportReport, error)` — streaming com coleta de `RowError` sem abortar o lote (salvo `StopOnError: true`).
- `ReadOptions`: `Delimiter`, `NoHeader`, `TrimSpace`, `SkipEmptyRows`, `StopOnError`, `MaxRows`, `LazyQuotes`, `FieldsPerRecord`.
- `Row`: `Line int`, `Values map[string]string`, `Raw []string`; métodos `Get(col string)` (exato + case-insensitive) e `GetAny(cols ...string)`.
- `RowError`: `Line`, `Field`, `Message`, `Err`; implementa `error` e `Unwrap()`.
- `ImportReport`: `TotalRows`, `Imported`, `Skipped`, `Errors []RowError`.

### Escrita e exportação

- `SanitizeCell(v string) string` — prefixa com `'` células iniciadas por `=`, `+`, `-`, `@`, `\t` ou `\r`.
- `Export[T any](ctx context.Context, w io.Writer, headers []string, items []T, rowFn func(T) []string, opts WriteOptions) error`
- `WriteOptions`: `Delimiter` (padrão `,`), `IncludeBOM`, `SanitizeFormulas`, `UseCRLF`.

### Boas práticas

- Habilite `SanitizeFormulas: true` sempre que exportar dados vindos de usuários finais.
- Use `IncludeBOM: true` e `Delimiter: ';'` para abertura direta no Excel em português.
- Defina `MaxRows` em endpoints HTTP de upload para limitar consumo de recursos.

## Links

- README: https://github.com/promovaweb/go-sdk/blob/main/infra/csv/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/csv.md
