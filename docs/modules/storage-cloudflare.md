# `storage/driver/cloudflare` — Guia Técnico

Este guia detalha o funcionamento interno do submódulo `github.com/promovaweb/go-sdk/infra/storage/driver/cloudflare`, que implementa `storage.Store` e `storage.Signer` sobre a API S3-compatível do **Cloudflare R2** utilizando apenas a biblioteca padrão do Go e `github.com/promovaweb/go-sdk/infra/storage`.

---

## Arquitetura e Assinatura SigV4

Todas as requisições HTTP são enviadas no formato path-style (`https://<account_id>.r2.cloudflarestorage.com/<bucket>/<key>` ou `Config.Endpoint` customizado) e assinadas com **AWS Signature Version 4 (SigV4)** com `region = "auto"` e `service = "s3"`:

- **Assinatura por cabeçalho (`Authorization`)**: usada em `Put`, `Get`, `Stat`, `Delete` e `List`. Calcula o SHA-256 do payload (`X-Amz-Content-Sha256`), define `X-Amz-Date` em UTC e deriva a chave de assinatura via cadeia `HMAC-SHA256` (`AWS4<secret>` → data → `auto` → `s3` → `aws4_request`).
- **URLs pré-assinadas (`PresignGet`, `PresignPut`, `SignedURL`)**: utilizam assinatura por query-string SigV4 com `X-Amz-Algorithm=AWS4-HMAC-SHA256`, `X-Amz-Credential`, `X-Amz-Date`, `X-Amz-Expires`, `X-Amz-SignedHeaders=host`, `UNSIGNED-PAYLOAD` e `X-Amz-Signature`. O TTL deve estar entre `1s` e `7 dias` (`ErrInvalidTTL`).

---

## Mapeamento de Operações

- **`Put` (`PUT /<bucket>/<key>`)**: valida a chave com `storage.CleanKey`, aplica `PutOptions.MaxBytes` antes do envio (`storage.ErrTooLarge`), envia `Content-Type` (padrão `application/octet-stream`) e metadados customizados em cabeçalhos `X-Amz-Meta-*`.
- **`Get` (`GET /<bucket>/<key>`)**: retorna o `io.ReadCloser` do corpo e os metadados extraídos de `Content-Length`, `Content-Type`, `ETag`, `Last-Modified` e `X-Amz-Meta-*`. Converte HTTP `404` em `storage.ErrNotFound`.
- **`Stat` (`HEAD /<bucket>/<key>`)** e **`Exists`**: consultam apenas cabeçalhos sem transferir o payload.
- **`Delete` (`DELETE /<bucket>/<key>`)**: remove o objeto; converte HTTP `404` em `storage.ErrNotFound`.
- **`List` (`GET /<bucket>?list-type=2`)**: decodifica a resposta XML `ListBucketResult`, percorre todas as páginas via `IsTruncated` e `NextContinuationToken` e ordena o resultado por `Key`.

---

## Segurança e Redação de Credenciais

Qualquer erro retornado pela API XML do R2 (`*APIError`) ou erro de transporte passa pela rotina interna de redação antes de ser devolvido ao chamador. Ocorrências de `AccessKeyID` ou `SecretAccessKey` são substituídas por `[REDACTED]`.

---

## Validação Offline

A suíte em `infra/storage/driver/cloudflare/cloudflare_test.go` usa `httptest.NewServer` em loopback para validar SigV4, operações CRUD, paginação `ListObjectsV2`, URLs pré-assinadas, redação de segredos e concorrência sob `-race`:

```bash
cd infra/storage/driver/cloudflare
go vet ./...
go test -race -v ./...
```
