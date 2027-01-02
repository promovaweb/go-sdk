# `infra/csv`

Módulo de importação e exportação CSV em streaming para o **Promovaweb Go SDK**, escrito em **Go puro (stdlib)**. Suporta detecção automática de delimitador, remoção transparente de BOM UTF-8, mapeamento tipado para structs e proteção automática contra *CSV Formula Injection*.

## Visão Geral e Casos de Uso

Use `infra/csv` quando precisar de:

- Importar planilhas de clientes (`,` ou `;`) sem carregar o arquivo inteiro na memória.
- Exportar relatórios para Excel/LibreOffice com BOM UTF-8 opcional e sanitização contra fórmulas (`=`, `+`, `-`, `@`).
- Integrar importação/exportação com `infra/storage` ou `infra/jobs`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/csv
```

Nenhuma dependência externa ou pacote de sistema é necessário.

## Exemplos Completos de Código em Go

### 1. Importando CSV em streaming com `Import[T]`

```go
package main

import (
	"context"
	"log"
	"strings"

	"github.com/promovaweb/go-sdk/infra/csv"
)

type Contact struct {
	Email string `csv:"email"`
	Name  string `csv:"name"`
}

func main() {
	raw := "email;name\nana@example.com;Ana\nbeto@example.com;Beto\n"
	res, err := csv.Import[Contact](context.Background(), strings.NewReader(raw))
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("importados: %d registros", len(res))
}
```

### 2. Exportando registros com proteção contra *Formula Injection*

```go
package main

import (
	"bytes"
	"context"
	"log"

	"github.com/promovaweb/go-sdk/infra/csv"
)

func exportContacts(ctx context.Context, items []Contact) ([]byte, error) {
	var buf bytes.Buffer
	if err := csv.Export(ctx, &buf, items); err != nil {
		return nil, err
	}
	log.Printf("exportados %d bytes", buf.Len())
	return buf.Bytes(), nil
}
```

## Referência Completa da API

- `Import[T any](ctx context.Context, r io.Reader, opts ...ReadOption) ([]T, error)`: lê em streaming com detecção automática de delimitador e BOM UTF-8.
- `Export[T any](ctx context.Context, w io.Writer, rows []T, opts ...WriteOption) error`: escreve cabeçalhos e linhas com sanitização opcional contra fórmulas.
- `ReadOption` / `WriteOption`: opções para delimitador, BOM, tamanho máximo e tratamento de linhas inválidas.

## Testes Offline

```bash
go test -race ./infra/csv/...
```

## Links Relacionados

- Armazenamento de arquivos: [`storage.md`](storage.md)
- Jobs em segundo plano: [`jobs.md`](jobs.md)
- Código-fonte: [`infra/csv`](../../infra/csv/README.md)
