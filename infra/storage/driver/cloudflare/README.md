# `storage/driver/cloudflare`: Driver Cloudflare R2

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/storage/driver/cloudflare.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/storage/driver/cloudflare)

O pacote `cloudflare` implementa `storage.Store` e `storage.Signer` sobre a API S3-compatível do **Cloudflare R2** (`https://<account_id>.r2.cloudflarestorage.com/<bucket>/<key>`), utilizando assinatura **AWS Signature Version 4 (SigV4)** em biblioteca padrão pura do Go (`crypto/hmac`, `crypto/sha256`, `net/http`, `encoding/xml`), sem dependências externas.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/storage/driver/cloudflare
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/storage/driver/cloudflare`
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
	"os"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/infra/storage"
	"github.com/promovaweb/go-sdk/infra/storage/driver/cloudflare"
)

func main() {
	ctx := context.Background()

	store, err := cloudflare.New(cloudflare.Config{
		AccountID:       os.Getenv("CF_ACCOUNT_ID"),
		Bucket:          os.Getenv("CF_R2_BUCKET"),
		AccessKeyID:     os.Getenv("CF_R2_ACCESS_KEY_ID"),
		SecretAccessKey: os.Getenv("CF_R2_SECRET_ACCESS_KEY"),
		PublicBaseURL:   os.Getenv("CF_R2_PUBLIC_URL"), // opcional
	})
	if err != nil {
		panic(err)
	}

	info, err := store.Put(ctx, "docs/contrato.txt", strings.NewReader("conteudo"), storage.PutOptions{
		ContentType: "text/plain",
		Metadata:    map[string]string{"autor": "equipe"},
		MaxBytes:    5 * 1024 * 1024,
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("Salvo: %s (%d bytes, ETag=%s)\n", info.Key, info.Size, info.ETag)

	rc, meta, err := store.Get(ctx, "docs/contrato.txt")
	if err != nil {
		panic(err)
	}
	defer rc.Close()

	data, _ := io.ReadAll(rc)
	fmt.Printf("Lido (%s): %s\n", meta.ContentType, string(data))

	signedURL, err := store.PresignGet(ctx, "docs/contrato.txt", 15*time.Minute)
	if err != nil {
		panic(err)
	}
	fmt.Println("URL pré-assinada:", signedURL)
}
```

---

## Referência da API

### Configuração e Opções

- **`Config`**: `AccountID`, `Bucket`, `AccessKeyID`, `SecretAccessKey`, `Endpoint` (opcional; padrão `https://<AccountID>.r2.cloudflarestorage.com`) e `PublicBaseURL` (opcional).
- **`New(cfg Config, opts ...Option) (*Store, error)`**: valida a configuração e cria o driver.
- **`WithHTTPClient(client *http.Client)`**: substitui o `*http.Client` padrão (timeout de 30s).
- **`WithClock(clock func() time.Time)`**: substitui o relógio usado nos timestamps SigV4 (útil em testes determinísticos).

### Operações

- **`Put(ctx, key, r, opts)`**: envia objeto via `PUT` assinado com SigV4, valida `MaxBytes` e propaga `X-Amz-Meta-*`.
- **`Get(ctx, key)`**: baixa objeto via `GET` assinado com SigV4; converte `404` em `storage.ErrNotFound`.
- **`Stat(ctx, key)`**: obtém metadados via `HEAD`; converte `404` em `storage.ErrNotFound`.
- **`Exists(ctx, key)`**: verifica existência via `Stat`, retornando `false, nil` quando não encontrado.
- **`Delete(ctx, key)`**: remove o objeto via `DELETE`; converte `404` em `storage.ErrNotFound`.
- **`List(ctx, prefix)`**: lista objetos via `ListObjectsV2` XML com paginação automática (`continuation-token`) e ordenação determinística por chave.
- **`PresignGet(ctx, key, ttl)` / `PresignPut(ctx, key, ttl)` / `SignedURL(ctx, key, method, ttl)`**: gera URLs pré-assinadas via query-string SigV4 (TTL entre 1s e 7 dias).
- **`PublicURL(key)`**: monta a URL pública quando `PublicBaseURL` está configurado.

---

## Licença

Licenciado sob a Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

