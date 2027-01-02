# `storage/driver/supabase`: Driver Supabase Storage para `infra/storage`

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/storage/driver/supabase.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/storage/driver/supabase)

O pacote `supabase` implementa os contratos `storage.Store` e `storage.Signer` (além de `Exists`) diretamente sobre a **Supabase Storage REST API**, utilizando apenas a biblioteca padrão do Go e `github.com/promovaweb/go-sdk/infra/storage` (zero dependências externas).

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/storage/driver/supabase
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/storage/driver/supabase`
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
	"net/http"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/infra/storage"
	"github.com/promovaweb/go-sdk/infra/storage/driver/supabase"
)

func main() {
	ctx := context.Background()

	disk, err := supabase.New(supabase.Config{
		ProjectURL: "https://seu-projeto.supabase.co",
		APIKey:     "sb_secret_...",
		Bucket:     "documentos",
		Upsert:     true,
	})
	if err != nil {
		panic(err)
	}

	info, err := disk.Put(ctx, "relatorios/2027.txt", strings.NewReader("conteudo"), storage.PutOptions{
		ContentType: "text/plain",
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("Salvo: %s (%d bytes)\n", info.Key, info.Size)

	rc, _, err := disk.Get(ctx, "relatorios/2027.txt")
	if err != nil {
		panic(err)
	}
	defer rc.Close()

	data, _ := io.ReadAll(rc)
	fmt.Println("Conteúdo:", string(data))

	signed, err := disk.SignedURL(ctx, "relatorios/2027.txt", http.MethodGet, 5*time.Minute)
	if err != nil {
		panic(err)
	}
	fmt.Println("URL assinada:", signed)
}
```

---

## Segurança e Tratamento de Erros

- **Headers de autenticação:** todas as requisições enviam `apikey: <APIKey>` e `Authorization: Bearer <APIKey>`.
- **Redação automática de credenciais:** qualquer erro HTTP (`*APIError`) ou de transporte tem todas as ocorrências de `APIKey` substituídas por `[REDACTED]`.
- **Mapeamento de 404:** respostas `404 Not Found` são convertidas para `storage.ErrNotFound`.
- **Validação de chaves:** todas as operações validam a chave com `storage.CleanKey`, bloqueando path traversal e caracteres inválidos.

---

## Licença

Licenciado sob a Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

