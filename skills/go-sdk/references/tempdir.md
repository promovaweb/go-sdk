# `infra/tempdir` — Diretórios Temporários com Limpeza em 4 Camadas

Gerenciador automático de diretórios temporários em disco (`stdlib` pura, zero dependências externas) com limpeza em 4 camadas (`Close`/`WithScope`, cancelamento de `context.Context`, `runtime.AddCleanup` no GC e `Sweep`/`StartReaper` pós-crash via TTL e PID) e cotas de espaço por escopo e total.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/tempdir
```

## Quando usar e integrações

- **Quando usar**: processar uploads, PDFs, vídeos, conversões ou exports em disco garantindo remoção após erros, panics ou reinicializações abruptas, além de limitar o uso total de disco temporário.
- **Integrações recomendadas**:
  - `infra/tools` para gravar arquivos intermediários de `soffice`, `gs`, `pdftotext` ou `whisper`.
  - `runtime/agentrun` para fornecer um `Spec.Dir` isolado por execução.
  - `infra/csv` para staging de grandes exportações antes de upload ao storage.

## Exemplo completo de uso

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/promovaweb/go-sdk/infra/tempdir"
)

func main() {
	ctx := context.Background()

	mgr, err := tempdir.NewManager(
		tempdir.WithRoot(os.TempDir()),
		tempdir.WithDefaultTTL(30*time.Minute),
		tempdir.WithMaxScopeBytes(64<<20),
		tempdir.WithMaxTotalBytes(512<<20),
		tempdir.WithCloseOnCancel(true),
	)
	if err != nil {
		log.Fatal(err)
	}

	stopReaper := mgr.StartReaper(ctx, 5*time.Minute)
	defer stopReaper()

	err = mgr.WithScope(ctx, func(scope *tempdir.Scope) error {
		if _, err := scope.WriteFile("dados.csv", []byte("id,nome\n1,Ana\n"), 0o600); err != nil {
			return err
		}
		fmt.Printf("arquivo=%s bytes=%d\n", scope.Path("dados.csv"), scope.SizeBytes())
		return nil
	}, tempdir.WithLabel("export-csv"), tempdir.WithTTL(10*time.Minute))
	if err != nil {
		log.Fatal(err)
	}

	report, err := mgr.Sweep(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("sweep concluído: %+v\n", report)
}
```

## Referência da API

### `Manager` e opções `With*`

- `NewManager(opts ...ManagerOption) (*Manager, error)`
- `WithRoot(dir string)` — diretório raiz onde os escopos são criados.
- `WithDefaultTTL(d time.Duration)` — tempo de vida padrão (padrão `1 * time.Hour`).
- `WithMaxTotalBytes(n int64)` — limite somado em todos os escopos (`<= 0` desabilita).
- `WithMaxScopeBytes(n int64)` — limite por escopo individual (`<= 0` desabilita).
- `WithCloseOnCancel(enabled bool)` — fecha o escopo quando o `context.Context` é cancelado.
- `WithClock(fn func() time.Time)` — relógio injetável para testes determinísticos.
- `WithPIDChecker(fn func(int) bool)` — verificador de PID ativo para testes de `Sweep`.

### Métodos do `Manager`

- `NewScope(ctx context.Context, opts ...ScopeOption) (*Scope, error)`
- `WithScope(ctx context.Context, fn func(*Scope) error, opts ...ScopeOption) error` — captura panics, converte em erro e garante remoção do diretório.
- `Sweep(ctx context.Context) (SweepReport, error)` — remove escopos expirados por TTL ou com PID inativo em `.scope.json`.
- `StartReaper(ctx context.Context, interval time.Duration) (stop func())` — executa `Sweep` periodicamente.
- `ListScopes()` e `Stats()` — inspeção e métricas acumuladas.

### `Scope`, opções e erros sentinela

- `ScopeOption`: `WithLabel(string)`, `WithTTL(time.Duration)`, `WithScopeMaxBytes(int64)`, `WithScopeCloseOnCancel(bool)`.
- Métodos de `Scope`: `Path(rel)`, `WriteFile(rel, data, perm)` (valida cotas antes de gravar), `CreateFile(rel)`, `Mkdir(rel)`, `SizeBytes()`, `Files()`, `Close()` (idempotente).
- Erros sentinela:
  - `ErrQuotaExceeded` — operação ultrapassaria `MaxScopeBytes` ou `MaxTotalBytes`.
  - `ErrPathTraversal` — tentativa de acesso fora do diretório do escopo.
  - `ErrScopeClosed` — escopo já fechado.
  - `ErrInvalidConfig` — configuração inválida no `Manager` ou `Scope`.

## Links

- README: https://github.com/promovaweb/go-sdk/blob/main/infra/tempdir/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/tempdir.md
