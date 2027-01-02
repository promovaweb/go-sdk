# Módulo `infra/tempdir`

O módulo `github.com/promovaweb/go-sdk/infra/tempdir` fornece gestão automática de diretórios temporários em disco com limpeza em quatro camadas, controle de cotas em bytes e proteção contra path traversal, utilizando apenas a biblioteca padrão do Go.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/tempdir
```

- **Import path:** `github.com/promovaweb/go-sdk/infra/tempdir`
- **Go:** `1.27+`
- **Dependências:** apenas biblioteca padrão do Go (zero dependências externas)

---

## Visão Geral

Cada escopo criado pelo `Manager` recebe um diretório isolado sob `Root` contendo metadados em `.scope.json` (`ID`, `PID`, `CreatedAt`, `ExpiresAt` e `Label`).

Principais recursos:

- **Limpeza em 4 camadas:**
  1. `Scope.Close()` (idempotente) e `Manager.WithScope()` (captura `panic` e garante remoção).
  2. `CloseOnCancel`: fecha o escopo automaticamente ao cancelar o `context.Context`.
  3. `runtime.AddCleanup`: remove o diretório no GC do Go 1.27 caso o `Scope` seja coletado sem `Close()`.
  4. `Sweep` e `StartReaper`: limpam diretórios expirados por TTL ou órfãos pós-crash via verificação de PID.
- **Anti path-traversal:** `Path`, `WriteFile`, `CreateFile` e `Mkdir` bloqueiam caminhos absolutos, bytes nulos e escapes como `../` retornando `ErrPathTraversal`.
- **Cotas de disco:** `WriteFile` valida `MaxScopeBytes` e `MaxTotalBytes` de forma concorrente, retornando `ErrQuotaExceeded` quando o limite seria excedido.
- **Testabilidade offline:** `WithClock` e `WithPIDChecker` permitem simular expiração de TTL e processos mortos sem dependências externas.

---

## Referência Rápida

- **Erros:** `ErrQuotaExceeded`, `ErrPathTraversal`, `ErrScopeClosed`, `ErrInvalidConfig`.
- **Opções do Manager:** `WithRoot`, `WithDefaultTTL`, `WithMaxTotalBytes`, `WithMaxScopeBytes`, `WithCloseOnCancel`, `WithClock`, `WithPIDChecker`.
- **Opções do Scope:** `WithLabel`, `WithTTL`, `WithScopeMaxBytes`, `WithScopeCloseOnCancel`.
- **Métodos do Manager:** `NewManager`, `NewScope`, `WithScope`, `Sweep`, `StartReaper`, `ListScopes`, `Stats`.
- **Métodos do Scope:** `Path`, `WriteFile`, `CreateFile`, `Mkdir`, `SizeBytes`, `Files`, `Close`.
- **Tipos auxiliares:** `Config`, `ScopeConfig`, `ScopeInfo`, `SweepReport`, `Stats`.
