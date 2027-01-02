# `infra/csv`: Processamento de CSV em Streaming com Validação e Segurança

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/csv.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/csv)

O pacote `csv` oferece importação e exportação de arquivos CSV em streaming construídas **exclusivamente com a biblioteca padrão do Go** (zero dependências externas). Ele resolve desafios comuns em sistemas corporativos e integrações com planilhas: detecção automática de delimitador (`,` ou `;`), remoção de BOM UTF-8, aliases de cabeçalho, relatório detalhado de erros linha a linha e proteção contra CSV Formula Injection.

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

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/csv
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/csv`
- **Versão mínima do Go:** `go 1.27`
- **Dependências externas:** nenhuma (apenas biblioteca padrão do Go).

---

## Arquitetura e Segurança

- **Streaming de baixa memória:** `Import[T]` processa linha a linha diretamente do `io.Reader`, sem carregar o arquivo inteiro em RAM.
- **Proteção contra CSV Formula Injection:** `SanitizeCell` prefixa com `'` valores iniciados por `=`, `+`, `-`, `@`, `\t` ou `\r`.
- **Limite de linhas:** `ReadOptions.MaxRows` protege contra arquivos gigantes ou ataques de negação de serviço.
- **BOM UTF-8:** remove automaticamente BOM na leitura e permite emiti-lo com `WriteOptions.IncludeBOM: true` para compatibilidade com planilhas.

---

## Exemplos de Uso

### 1. Importação em Streaming com Relatório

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
				return Contact{}, csv.RowError{Field: "email", Message: "email obrigatório"}
			}
			return Contact{Name: row.GetAny("name", "Nome"), Email: email}, nil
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

### 2. Exportação Segura para Planilhas

```go
var buf bytes.Buffer
err := csv.Export(
	context.Background(),
	&buf,
	[]string{"Nome", "Contato"},
	contacts,
	func(c Contact) []string { return []string{c.Name, c.Email} },
	csv.WriteOptions{Delimiter: ';', IncludeBOM: true, SanitizeFormulas: true},
)
```

---

## Referência Completa da API

| Símbolo | Descrição |
| --- | --- |
| `DetectDelimiter(sample []byte) rune` | Detecta `,` ou `;` na primeira linha não vazia |
| `Row` | `Line`, `Values`, `Raw`, `Get(col)`, `GetAny(cols...)` |
| `RowError` | `Line`, `Field`, `Message`, `Err` |
| `ImportReport` | `TotalRows`, `Imported`, `Skipped`, `Errors` |
| `ReadOptions` | `Delimiter`, `NoHeader`, `TrimSpace`, `SkipEmptyRows`, `StopOnError`, `MaxRows`, `LazyQuotes`, `FieldsPerRecord` |
| `Import[T](ctx, r, opts, mapper, sink)` | Importação em streaming linha a linha |
| `SanitizeCell(v string) string` | Neutraliza fórmulas perigosas em células |
| `WriteOptions` | `Delimiter`, `IncludeBOM`, `SanitizeFormulas`, `UseCRLF` |
| `Export[T](ctx, w, headers, items, rowFn, opts)` | Exportação CSV segura |

---

## Migrations SQL

Este módulo não possui `Migrations() fs.FS`.

---

## Testes Offline

```bash
cd infra/csv && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.
