# Usar `tempdir`

O módulo `github.com/promovaweb/go-sdk/infra/tempdir` gerencia diretórios temporários em disco com limpeza em 4 camadas (`Close`/`WithScope`, cancelamento de `context`, `runtime.AddCleanup` no GC do Go 1.27 e `Sweep`/`StartReaper` pós-crash via TTL e PID), usando apenas a biblioteca padrão do Go (`go 1.27`, zero dependências externas).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/tempdir
```

## `Manager` e Opções

- `NewManager(opts ...ManagerOption)` aceita `WithRoot(dir)`, `WithDefaultTTL(d)`, `WithMaxTotalBytes(n)`, `WithMaxScopeBytes(n)`, `WithCloseOnCancel(bool)`, `WithClock(fn)` e `WithPIDChecker(fn)`.
- `NewScope(ctx, opts...)` cria um `*Scope` com `WithLabel`, `WithTTL`, `WithScopeMaxBytes` e `WithScopeCloseOnCancel`.
- `WithScope(ctx, fn, opts...)` executa `fn`, captura eventuais panics convertendo em erro e garante a remoção do diretório.
- `Sweep(ctx)` retorna `SweepReport` removendo escopos expirados por TTL ou cujo PID em `.scope.json` não está mais ativo.
- `StartReaper(ctx, interval)` roda `Sweep` periodicamente e retorna `stop func()`.
- `ListScopes()` e `Stats()` expõem inspeção e métricas acumuladas.

## `Scope` e Erros

- Métodos: `Path(rel)`, `WriteFile(rel, data, perm)`, `CreateFile(rel)`, `Mkdir(rel)`, `SizeBytes()`, `Files()` e `Close()` (idempotente).
- `WriteFile` valida `MaxScopeBytes` e `MaxTotalBytes` antes de gravar.
- Erros sentinela: `ErrQuotaExceeded`, `ErrPathTraversal`, `ErrScopeClosed`, `ErrInvalidConfig`.

## Verificação

```bash
cd infra/tempdir && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```
