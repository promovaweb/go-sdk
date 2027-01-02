# `csv`: Processamento de CSV em Streaming com Validação e Segurança

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/csv.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/csv)

O pacote `csv` oferece importação e exportação de arquivos CSV em streaming construídas **exclusivamente com a biblioteca padrão do Go** (zero dependências externas). Ele resolve desafios comuns em sistemas corporativos e integrações com planilhas: detecção automática de delimitador (`,` ou `;`), remoção de BOM UTF-8, aliases de cabeçalho, relatório detalhado de erros linha a linha e proteção contra CSV Formula Injection.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/csv
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/csv`
- **Versão mínima do Go:** `go 1.27`
- **Dependências externas:** nenhuma (apenas `bufio`, `bytes`, `context`, `encoding/csv`, `errors`, `fmt`, `io` e `strings`).

---

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Exemplo: Importação em Streaming com Relatório

```go
package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/promovaweb/go-sdk/infra/csv"
)

type Contact struct {
	Name  string
	Email string
}

func main() {
	raw := "\xef\xbb\xbfNome;E-mail\nAna Silva;ana@exemplo.com\nSem Email;\nBruno Costa;bruno@exemplo.com\n"

	report, err := csv.Import(
		context.Background(),
		strings.NewReader(raw),
		csv.ReadOptions{TrimSpace: true},
		func(row csv.Row) (Contact, error) {
			email := row.GetAny("email", "E-mail", "mail")
			if email == "" {
				return Contact{}, csv.RowError{
					Field:   "email",
					Message: "email obrigatório",
				}
			}
			return Contact{
				Name:  row.GetAny("name", "Nome"),
				Email: email,
			}, nil
		},
		func(ctx context.Context, c Contact) error {
			fmt.Printf("Importado: %s <%s>\n", c.Name, c.Email)
			return nil
		},
	)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Total: %d | Importados: %d | Ignorados: %d | Erros: %d\n",
		report.TotalRows, report.Imported, report.Skipped, len(report.Errors))
}
```

---

## Exemplo: Exportação Segura para Excel

```go
package main

import (
	"bytes"
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/infra/csv"
)

func main() {
	contacts := []Contact{
		{Name: "=HYPERLINK(\"http://malicioso\")", Email: "ana@exemplo.com"},
		{Name: "Bruno Costa", Email: "+5511999999999"},
	}

	var buf bytes.Buffer
	err := csv.Export(
		context.Background(),
		&buf,
		[]string{"Nome", "Contato"},
		contacts,
		func(c Contact) []string {
			return []string{c.Name, c.Email}
		},
		csv.WriteOptions{
			Delimiter:        ';',
			IncludeBOM:       true,
			SanitizeFormulas: true,
		},
	)
	if err != nil {
		panic(err)
	}

	fmt.Println(buf.String())
}
```

---

## Referência da API

### Leitura e Importação

- `DetectDelimiter(sample []byte) rune`: detecta automaticamente `,` ou `;` na primeira linha não vazia, ignorando BOM UTF-8 e delimitadores dentro de aspas.
- `Row`: representa uma linha lida (`Line int`, `Values map[string]string`, `Raw []string`).
  - `Row.Get(col string) string`: busca o valor da coluna com fallback case-insensitive.
  - `Row.GetAny(cols ...string) string`: retorna o primeiro valor não vazio entre os aliases informados.
- `RowError`: erro estruturado por linha (`Line`, `Field`, `Message`, `Err`), compatível com `errors.Is` e `errors.As`.
- `ImportReport`: resumo da importação (`TotalRows`, `Imported`, `Skipped`, `Errors`).
- `ReadOptions`: controla `Delimiter`, `NoHeader`, `TrimSpace`, `SkipEmptyRows`, `StopOnError`, `MaxRows`, `LazyQuotes` e `FieldsPerRecord`.
- `Import[T any](ctx, r, opts, mapper, sink) (ImportReport, error)`: processa o stream linha a linha, respeitando `MaxRows`, `StopOnError` e cancelamento de `ctx`.

### Escrita e Exportação

- `SanitizeCell(v string) string`: protege contra CSV Formula Injection prefixando com `'` valores iniciados por `=`, `+`, `-`, `@`, `\t` ou `\r`.
- `WriteOptions`: controla `Delimiter`, `IncludeBOM`, `SanitizeFormulas` e `UseCRLF`.
- `Export[T any](ctx, w, headers, items, rowFn, opts) error`: exporta os itens em CSV com suporte a BOM UTF-8 e sanitização automática de células.

---

## Licença

Consulte o arquivo `LICENSE` na raiz do repositório.

