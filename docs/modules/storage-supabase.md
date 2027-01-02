# `storage/driver/supabase` — Guia Técnico

Este guia descreve o submódulo `github.com/promovaweb/go-sdk/infra/storage/driver/supabase`, que implementa `storage.Store`, `storage.Signer` e `Exists` sobre a **Supabase Storage REST API** usando exclusivamente a biblioteca padrão do Go além de `github.com/promovaweb/go-sdk/infra/storage`.

---

## Configuração e Opções

A estrutura `Config` define os parâmetros obrigatórios do driver:

- **`ProjectURL`**: URL base do projeto Supabase (`http://` ou `https://`, sem barra final obrigatória).
- **`APIKey`**: chave de API enviada nos headers `apikey` e `Authorization: Bearer <APIKey>`.
- **`Bucket`**: nome do bucket alvo (rejeita vazio, `.`, `..` e barras).
- **`Upsert`**: quando `true`, envia o header `x-upsert: true` nas chamadas `Put`.

Opções funcionais disponíveis em `New(cfg, opts...)`:

- **`WithHTTPClient(client *http.Client)`**: permite injetar um cliente HTTP customizado (útil para timeouts, transporte customizado e testes offline com `httptest.NewServer`).

---

## Mapeamento da REST API

Todas as requisições incluem `apikey` e `Authorization: Bearer <APIKey>` e validam as chaves via `storage.CleanKey`:

- **`Put`**: `POST /storage/v1/object/<bucket>/<key>` com `Content-Type`, `x-upsert: true` (quando `Upsert: true`), `x-metadata` (quando `PutOptions.Metadata` está preenchido) e validação de `PutOptions.MaxBytes` (`storage.ErrTooLarge`).
- **`Get`**: `GET /storage/v1/object/<bucket>/<key>` retornando o stream `io.ReadCloser` e `storage.ObjectInfo` preenchido a partir dos headers HTTP.
- **`Stat`**: `HEAD /storage/v1/object/<bucket>/<key>` retornando `storage.ObjectInfo` sem baixar o corpo.
- **`Exists`**: executa `Stat` e converte `storage.ErrNotFound` em `(false, nil)`.
- **`Delete`**: `DELETE /storage/v1/object/<bucket>/<key>`.
- **`List`**: `POST /storage/v1/object/list/<bucket>` enviando `prefix`, `limit`, `offset` e `sortBy`, retornando resultados ordenados deterministicamente por `Key`.
- **`SignedURL`**: `POST /storage/v1/object/sign/<bucket>/<key>` com `{"expiresIn": <segundos>}`, resolvendo URLs relativas retornadas pela API para a URL completa do projeto.

---

## Segurança e Erros

- Respostas HTTP `404` são traduzidas para `storage.ErrNotFound`.
- Demais erros HTTP são retornados como `*APIError` (`StatusCode`, `Code`, `Message`).
- Todas as ocorrências de `APIKey` em `*APIError` e em erros de transporte HTTP são substituídas por `[REDACTED]`.

---

## Validação Offline

A suíte em `infra/storage/driver/supabase/supabase_test.go` roda 100% offline com `httptest.NewServer`, cobrindo CRUD completo, `x-upsert`, `SignedURL`, mapeamento `404 -> storage.ErrNotFound`, `MaxBytes`, redação de `APIKey` e concorrência sob `-race`:

```bash
cd infra/storage/driver/supabase
go vet ./...
go test -race -v ./...
```
