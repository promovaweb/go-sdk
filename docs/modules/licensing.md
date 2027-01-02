# Módulo `modules/licensing`

O módulo `github.com/promovaweb/go-sdk/modules/licensing` fornece emissão e gestão de licenças multi-tenant, geração de chaves seriais legíveis com checksum embutido, controle de assentos por máquina (`fingerprint`), entitlements e verificação 100% offline assinada com `crypto/ed25519`.

## Visão Geral e Casos de Uso

Escolha `modules/licensing` quando sua aplicação precisar de:

- **Licenciamento de CLIs, apps desktop e software self-hosted**: valide chaves online ou offline sem depender de serviços externos.
- **Controle de assentos (dispositivos)**: limite ativações por `fingerprint` com reativação idempotente.
- **Entitlements por plano**: habilite ou bloqueie recursos diretamente a partir da licença ou do token assinado.
- **Verificação criptográfica offline**: emita tokens Ed25519 que o cliente valida localmente sem acesso à rede.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/licensing
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/licensing`
- **Go:** `1.27+`
- **Dependências internas:** `core/identity` e `core/tenant`

## Arquitetura e Segurança

- **Fail-closed por tenant**: `NewService(store, opts...)` exige `tenant.Require(ctx)` em todas as operações.
- **Chaves seriais com checksum**: `GenerateKey` gera chaves no formato `PREFIX-XXXX-XXXX-XXXX-CCCC` usando alfabeto Base32 sem caracteres ambíguos (`0`, `O`, `1`, `I`). `ValidateKeyFormat` rejeita adulterações antes de consultar o banco.
- **Ativação idempotente**: reativar o mesmo `fingerprint` atualiza `LastSeenAt` sem consumir outro assento. Novos fingerprints acima de `MaxActivations` retornam `ErrMaxActivationsReached`.
- **Ciclo de vida seguro**: `Revoke` é permanente (impede `Verify`, `Suspend` e `Renew`). `Suspend` pausa temporariamente e pode ser revertido com `Renew`.
- **Tokens Ed25519 offline**: `VerifyOfflineToken` rejeita assinaturas adulteradas (`ErrInvalidSignature`), tokens malformados (`ErrInvalidToken`) e tokens expirados (`ErrTokenExpired`).

## Exemplos Completos de Código

### 1. Emissão, ativação e verificação online

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/licensing"
)

func main() {
	svc := licensing.NewService(
		licensing.NewMemoryStore(),
		licensing.WithDefaultPrefix("PRO"),
	)

	ctx := tenant.MustWithTenant(context.Background(), "acme")

	exp := time.Now().UTC().Add(365 * 24 * time.Hour)
	lic, err := svc.Issue(ctx, licensing.IssueInput{
		Product:        "cli-studio",
		Plan:           "team",
		MaxActivations: 2,
		Entitlements:   []string{"sync", "reports"},
		ExpiresAt:      &exp,
	})
	if err != nil {
		log.Fatal(err)
	}

	if _, err := svc.Activate(ctx, lic.Key, "fp-host-1", "MacBook"); err != nil {
		log.Fatal(err)
	}

	res, err := svc.Verify(ctx, lic.Key, "fp-host-1")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(res.License.Key, res.Entitlements)
}
```

### 2. Assinatura e verificação de token offline (Ed25519)

```go
pub, priv, err := licensing.GenerateKeyPair()
if err != nil {
	return err
}

token, err := licensing.SignOfflineToken(priv, licensing.OfflineClaims{
	LicenseID:    res.License.ID,
	Key:          res.License.Key,
	Product:      res.License.Product,
	Plan:         res.License.Plan,
	Fingerprint:  "fp-host-1",
	Entitlements: res.Entitlements,
	IssuedAt:     time.Now().UTC(),
	ExpiresAt:    time.Now().UTC().Add(7 * 24 * time.Hour),
})
if err != nil {
	return err
}

claims, err := licensing.VerifyOfflineToken(pub, token, time.Now().UTC())
if err != nil {
	return err
}
_ = claims
```

## Persistência SQL, Migrations e Laravel

```go
package main

import (
	"context"
	"database/sql"

	"github.com/promovaweb/go-sdk/infra/db"
	"github.com/promovaweb/go-sdk/modules/licensing"
)

func setupLicensingSQL(ctx context.Context, sqlDB *sql.DB) (*licensing.Service, error) {
	migrator := db.NewMigrator(sqlDB, licensing.Migrations())
	if err := migrator.Up(ctx); err != nil {
		return nil, err
	}

	store, err := licensing.NewSQLStore(sqlDB, licensing.WithPostgresPlaceholders())
	if err != nil {
		return nil, err
	}
	return licensing.NewService(store), nil
}
```

Exportação de migrations para projetos Laravel:

```bash
gosdk migrations export --modules licensing --format laravel
```

## Referência Completa da API

- **Tipos e status:**
  - `License`, `Activation`, `OfflineClaims`, `IssueInput`.
  - Status: `StatusActive`, `StatusSuspended`, `StatusRevoked`, `StatusExpired`.
  - `Store`, `MemoryStore`, `SQLStore`, `Service`, `Option`.
- **Funções de chave e criptografia:**
  - `GenerateKey`, `ValidateKeyFormat`.
  - `GenerateKeyPair`, `SignOfflineToken`, `VerifyOfflineToken`.
- **Opções `Option` (Service):**
  - `WithDefaultPrefix(prefix)`.
- **Opções `SQLOption` (SQLStore):**
  - `WithPostgresPlaceholders()`.
- **Operações do `Service`:**
  - `Issue`, `Activate`, `Verify`, `Suspend`, `Renew`, `Revoke`.
- **Funções utilitárias:**
  - `Migrations() fs.FS`: retorna as migrations SQL embarcadas.
- **Erros sentinela:**
  - `tenant.ErrMissingTenant`
  - `ErrMaxActivationsReached`
  - `ErrInvalidSignature`
  - `ErrInvalidToken`
  - `ErrTokenExpired`

## Testes Offline

```bash
cd modules/licensing && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

## Links Úteis

- [README do módulo](../../modules/licensing/README.md)
- [Código-fonte](../../modules/licensing/)
