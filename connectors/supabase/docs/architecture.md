# Arquitetura do pacote

O repositório mantém módulo único na raiz (`github.com/promovaweb/go-sdk/connectors/supabase`)
com zero dependências externas e subpacote de testes (`supabasetest`).

## Organização dos arquivos

- `client.go`, `options.go`, `env.go`: construtores e isolamento de credenciais
  entre `ManagementClient`, `QueuesClient` e `FunctionsClient`, cada um com sua
  própria instância de `transport`.
- `request.go`, `retry.go`, `ratelimit.go`, `errors.go`: transporte HTTP,
  retries restritos a leituras, leitura de `x-ratelimit-*` / `RateLimit-*`,
  `ErrWriteResponseUnreadable` e redação de segredos.
- `secret.go`, `auth.go`, `oauth2.go`: tipo `Secret`, autenticadores e cache
  OAuth 2.0 com invalidação segura em `401`.
- `files.go`: streaming `multipart/form-data` e download em fluxo com prazo de
  inatividade e cancelamento seguro.
- `extra.go`, `nullable.go`: preservação de campos desconhecidos (`Extra`) em
  round-trips JSON, codificação de `Secret` apenas na saída HTTP e `Nullable[T]`.
- `mgmt_types.go`, `mgmt_unions.go`, `mgmt_form.go` e `mgmt_*.go` (16 serviços):
  tipos e operações das 176 rotas da Management API.
- `queues.go`: cliente `QueuesClient` e funções genéricas para `pgmq_public`.
- `edge_functions_invoke.go`: cliente `FunctionsClient` (JSON, texto, binário e fluxo).
- `supabasetest/`: servidor falso rigoroso para as três superfícies.
