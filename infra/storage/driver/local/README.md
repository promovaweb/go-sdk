# `storage/driver/local`: Driver de Armazenamento em Filesystem Local

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/storage/driver/local.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/storage/driver/local)

O pacote `local` implementa `storage.Store` sobre o sistema de arquivos local utilizando apenas a biblioteca padrão do Go e `github.com/promovaweb/go-sdk/infra/storage`. Ele oferece proteção estrita contra path traversal (incluindo symlinks escapando da raiz), gravação atômica via arquivo temporário e `os.Rename`, criação automática de diretórios e detecção de `Content-Type` por extensão.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/storage/driver/local
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/storage/driver/local`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `github.com/promovaweb/go-sdk/infra/storage` e biblioteca padrão do Go.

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

## Uso Básico

```go
package main

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/promovaweb/go-sdk/infra/storage"
	"github.com/promovaweb/go-sdk/infra/storage/driver/local"
)

func main() {
	ctx := context.Background()
	store, err := local.New("./var/storage")
	if err != nil {
		panic(err)
	}

	info, err := store.Put(ctx, "docs/contrato.json", strings.NewReader(`{"ok":true}`), storage.PutOptions{
		MaxBytes: 1024 * 1024,
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("Salvo: %s (%d bytes, %s, ETag=%s)\n", info.Key, info.Size, info.ContentType, info.ETag)

	rc, meta, err := store.Get(ctx, "docs/contrato.json")
	if err != nil {
		panic(err)
	}
	defer rc.Close()

	data, _ := io.ReadAll(rc)
	fmt.Printf("Lido (%s): %s\n", meta.ContentType, string(data))
}
```

---

## Uso Multi-Tenant com `storage.TenantStore`

Combine `local.Store` com `storage.NewTenantStore` para isolar automaticamente cada tenant em seu próprio subdiretório `<tenantID>/`:

```go
base, err := local.New("./var/storage")
if err != nil {
	panic(err)
}
store := storage.NewTenantStore(base)
```

---

## Garantias de Segurança e Confiabilidade

- **Proteção contra Path Traversal:** rejeita chaves com `..`, caminhos absolutos, barras invertidas (`\`), bytes nulos e symlinks (de arquivo ou diretório) que apontem para fora da raiz configurada.
- **Gravação Atômica:** escreve primeiro em arquivo temporário no diretório de destino, executa `Sync()` e promove com `os.Rename`.
- **Limite de Tamanho:** respeita `storage.PutOptions.MaxBytes` e remove o arquivo temporário se o limite for excedido (`storage.ErrTooLarge`).
- **Concorrência:** operações protegidas por `sync.RWMutex` e testadas com `-race`.

---

## Licença

Licenciado sob a Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

