# Arquitetura

O repositório segue o padrão do Go SDK Starter Kit com zero dependências externas:

- `client.go`, `options.go`, `environment.go`, `env.go`: configuração, ambientes (`Production` e `Sandbox`) e inicialização por variáveis de ambiente.
- `auth.go`, `oauth2.go`, `secret.go`: `Secret`, `BearerAuth` e OAuth 2.0 `client_credentials` no formato da Hotmart com single-flight e bloqueio de redirecionamentos.
- `request.go`, `retry.go`, `ratelimit.go`, `errors.go`: transporte HTTP, política de retry somente para leitura, bloqueio de redirect em escritas, `*APIError` e `*WriteResponseError`.
- `values.go`, `pagination.go`: `Decimal`, `Money` (sem `float64`), `EpochMillis` (ms com validação contra segundos) e paginação por cursor `iter.Seq2`.
- `sales.go`, `subscriptions.go`, `negotiate.go`, `payment_links.go`, `products.go`, `coupons.go`, `club.go`, `tickets.go`, `user.go`, `physical_products.go`: os 11 serviços cobrindo as 55 operações.
- `webhook.go`: verificação de `X-HOTMART-HOTTOK` em tempo constante e decodificadores dos 16 eventos v2.0.0.
- `hotmarttest/`: servidor falso rigoroso e helpers de teste.
