# `cache/store/cloudflare` — Guia Técnico

Este guia detalha o funcionamento interno do submódulo `github.com/promovaweb/go-sdk/infra/cache/store/cloudflare`, que implementa `cache.Store` sobre a **Cloudflare Workers KV REST API** utilizando apenas a biblioteca padrão do Go e `github.com/promovaweb/go-sdk/infra/cache`.

---

## Arquitetura e Mapeamento de Endpoints

Todas as requisições enviam `Authorization: Bearer <APIToken>` contra `BaseURL` (padrão `https://api.cloudflare.com/client/v4`). Quando `KeyPrefix` é configurado, todas as chaves são prefixadas antes do `url.PathEscape(key)`.

- **`Get` (`GET /accounts/{account_id}/storage/kv/namespaces/{namespace_id}/values/{key}`)**
  - Valida a chave (`cache.ErrInvalidKey` se vazia ou apenas espaços).
  - Retorna os bytes crus do corpo em respostas `2xx`.
  - Converte HTTP `404` em `cache.ErrNotFound`.
- **`Set` (`PUT /accounts/{account_id}/storage/kv/namespaces/{namespace_id}/values/{key}`)**
  - Envia o payload com `Content-Type: application/octet-stream`.
  - Quando `ttl > 0`, adiciona `?expiration_ttl=<segundos>` arredondando `ttl.Seconds()` para cima. Como a Cloudflare Workers KV exige mínimo de 60 segundos para `expiration_ttl`, valores positivos menores que `60s` são ajustados para `MinExpirationTTLSeconds` (`60`).
  - Quando `ttl <= 0`, omite `expiration_ttl` (chave sem expiração).
- **`Delete` (`DELETE /accounts/{account_id}/storage/kv/namespaces/{namespace_id}/values/{key}`)**
  - Remove a chave no namespace.
  - Trata HTTP `404` como sucesso idempotente (`nil`), em conformidade com o contrato de `cache.Store`.
- **`Has`**
  - Reutiliza `Get`, retornando `false, nil` quando `errors.Is(err, cache.ErrNotFound)` e `true, nil` em caso de sucesso.
- **`Clear` (`GET .../keys` + `POST .../bulk/delete`)**
  - Pagina `GET /accounts/{account_id}/storage/kv/namespaces/{namespace_id}/keys` usando `result_info.cursor` e, quando `KeyPrefix` está definido, filtra via `?prefix=<KeyPrefix>` para não apagar chaves de outros serviços/tenants no mesmo namespace.
  - Envia os nomes coletados em lotes de até `10000` chaves para `POST /accounts/{account_id}/storage/kv/namespaces/{namespace_id}/bulk/delete`.

---

## Segurança e Redação de Credenciais

Qualquer erro HTTP, envelope JSON com `success: false` ou erro de transporte passa pela função interna de redação antes de ser retornado em `*APIError` ou `error`. Caso o valor de `APIToken` apareça na resposta da API, na URL ou na mensagem de erro, ele é substituído por `[REDACTED]`.

---

## Estratégia de Testes Offline

A suíte em `cache/store/cloudflare/store_test.go` utiliza `httptest.NewServer` em loopback para simular a Cloudflare Workers KV REST API:

- Validação de `Config` (`ErrMissingAccountID`, `ErrMissingNamespaceID`, `ErrMissingAPIToken`) e opções (`WithBaseURL`, `WithHTTPClient`, `WithKeyPrefix`).
- `Set` sem TTL, com TTL `< 60s` (arredondado para `60`) e com TTL `> 60s`.
- `Get` (hit, miss `404 -> cache.ErrNotFound`, chave inválida `cache.ErrInvalidKey`), `Has` e `Delete` idempotente em `404`.
- `Clear` com paginação por `cursor`, isolamento por `KeyPrefix` e deleção em lote via `POST .../bulk/delete`.
- Integração com `cache.Remember[T]` garantindo hit na segunda chamada sem reexecutar o `loader`.
- Verificação de `*APIError` garantindo que `APIToken` nunca vaza na mensagem de erro.
- Teste concorrente sob `-race`.

Para executar a validação localmente:

```bash
cd cache/store/cloudflare
go vet ./...
go test -race -v ./...
```
