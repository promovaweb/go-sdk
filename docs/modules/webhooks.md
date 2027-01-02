# Módulo `webhooks`

O módulo `github.com/promovaweb/go-sdk/runtime/webhooks` oferece primitivas em biblioteca padrão pura do Go para recebimento seguro (inbound) e entrega confiável (outbound) de webhooks.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/runtime/webhooks
```

- **Import path:** `github.com/promovaweb/go-sdk/runtime/webhooks`
- **Go:** `1.27+`
- **Dependências externas:** nenhuma (apenas standard library).

---

## Modelo de Assinatura e Segurança

A assinatura segue o formato versionado `v1=<hex>`, calculada via HMAC-SHA256 sobre a mensagem canônica:

```text
<id>.<unix_timestamp>.<payload>
```

### Garantias de Segurança

1. **Comparação em tempo constante:** `Verify` e `VerifyAny` utilizam `hmac.Equal`, evitando ataques de timing.
2. **Proteção contra replay:** timestamps fora da janela `Tolerance` (padrão `5 * time.Minute`), tanto no passado quanto no futuro, retornam `ErrTimestampExpired`.
3. **Rotação de segredos sem downtime:** `VerifyAny` (e `ReceiverConfig.Secrets`) aceita múltiplos segredos simultâneos durante janelas de rotação.
4. **Proteção contra payloads abusivos:** `NewHandler` envolve `r.Body` com `http.MaxBytesReader` (padrão `1 MiB`) e responde `413 Request Entity Too Large` quando excedido.
5. **Idempotência no recebimento:** quando um `Deduper` está configurado, eventos já processados dentro do `DedupeTTL` recebem `200 OK` sem reexecutar o callback de negócio.

---

## Recebimento Inbound (`NewHandler`)

O `NewHandler` valida o fluxo completo antes de chamar a função de negócio:

- Método diferente de `POST` -> `405 Method Not Allowed`.
- Headers obrigatórios (`X-Webhook-Id`, `X-Webhook-Timestamp`, `X-Webhook-Signature`) ausentes ou timestamp não numérico -> `400 Bad Request`.
- Corpo acima de `MaxBodyBytes` -> `413 Request Entity Too Large`.
- Assinatura inválida ou timestamp expirado -> `401 Unauthorized`.
- Erro no `Deduper` ou erro retornado pelo callback `fn` -> `500 Internal Server Error`.
- Evento duplicado ou processado com sucesso -> `200 OK`.

### Deduplicação em Memória vs. Distribuída

Para instâncias únicas ou testes, use `webhooks.NewMemoryDeduper()`, que é seguro para uso concorrente e limpa entradas expiradas automaticamente. Em ambientes distribuídos (múltiplas réplicas), implemente a interface `webhooks.Deduper` sobre Redis ou banco de dados SQL.

---

## Envio Outbound (`Dispatcher`)

O `Dispatcher` assina automaticamente cada entrega com `X-Webhook-Id`, `X-Webhook-Timestamp`, `X-Webhook-Signature` (e `X-Webhook-Type`, quando preenchido).

### Política de Retry

- **Com retry (backoff exponencial):** erros de transporte/rede, `429 Too Many Requests` e respostas `5xx`.
- **Sem retry (falha imediata):** respostas `4xx` definitivas (exceto `429`), erro de URL inválida (`ErrInvalidTarget`) ou segredo vazio (`ErrEmptySecret`).
- **Cancelamento:** o backoff respeita `ctx.Done()`, interrompendo novas tentativas imediatamente quando o contexto é cancelado.

---

## Testes Offline

Todos os fluxos de `webhooks` podem ser testados 100% offline usando `net/http/httptest`:

```bash
cd webhooks && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```
