# Referência: `modules/licensing`

Gestão multi-tenant fail-closed de licenças, chaves seriais com checksum (`PREFIX-XXXX-XXXX-XXXX-CCCC`), controle de assentos por máquina (`fingerprint`), entitlements e verificação 100% offline assinada com `crypto/ed25519`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/licensing
```

- **Pacote:** `licensing`
- **Dependências:** `core/identity`, `core/tenant`

## Quando usar e integrações

Use para licenciamento de CLIs, apps desktop e software self-hosted com ativação online e validação offline sem rede.

- **`modules/billing`**: emita ou renove licenças quando uma assinatura/compra avulsa for paga e suspenda em inadimplência.
- **`core/tenant`**: toda operação de `Service` é fail-closed em `tenant.Require(ctx)`.

## Exemplo completo de uso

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

	pub, priv, err := licensing.GenerateKeyPair()
	if err != nil {
		log.Fatal(err)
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
		log.Fatal(err)
	}
	claims, err := licensing.VerifyOfflineToken(pub, token, time.Now().UTC())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(claims.Product, claims.Entitlements)
}
```

## Principais tipos, opções e métodos

- **Status:** `StatusActive`, `StatusSuspended`, `StatusRevoked`, `StatusExpired`.
- **Entidades:**
  - `License`: `ID`, `TenantID`, `Key`, `Product`, `Plan`, `CustomerID`, `Status`, `MaxActivations`, `Entitlements`, `ExpiresAt`, `Metadata`, `CreatedAt`, `UpdatedAt`.
  - `Activation`: `LicenseID`, `Fingerprint`, `Label`, `ActivatedAt`, `LastSeenAt`.
  - `VerificationResult`: `License`, `Activation`, `Entitlements`.
  - `OfflineClaims`: `LicenseID`, `Key`, `Product`, `Plan`, `Fingerprint`, `Entitlements`, `IssuedAt`, `ExpiresAt`.
  - `IssueInput`, `Store`, `MemoryStore`, `SQLStore`, `Service`.
- **Chaves e Ed25519:**
  - `GenerateKey(prefix)`: alfabeto Base32 sem caracteres ambíguos (`0`, `O`, `1`, `I`).
  - `ValidateKeyFormat(key)`: valida formato e checksum antes de consultar o banco.
  - `GenerateKeyPair`, `SignOfflineToken(priv, claims)`, `VerifyOfflineToken(pub, token, now)`.
- **Opções `Service`:** `WithDefaultPrefix(prefix)`, `WithClock(fn)`.
- **Opções `SQLStore`:** `WithPostgresPlaceholders()`.
- **Métodos de `Service` (fail-closed em `tenant.Require`):**
  - Licenças: `Issue`, `GetByKey`, `Suspend`, `Renew`, `Revoke`.
  - Assentos: `Activate` (idempotente para mesmo `fingerprint`), `Verify`, `Deactivate`, `ListActivations`.

## Erros sentinela

- `tenant.ErrMissingTenant`
- `ErrMaxActivationsReached`
- `ErrInvalidSignature`, `ErrInvalidToken`, `ErrTokenExpired`

## Migrations SQL & SQLStore

```go
migrator := db.NewMigrator(sqlDB, licensing.Migrations())
if err := migrator.Up(ctx); err != nil {
	return nil, err
}
store, err := licensing.NewSQLStore(sqlDB, licensing.WithPostgresPlaceholders())
if err != nil {
	return nil, err
}
svc := licensing.NewService(store)
```

Exportação para Laravel:

```bash
gosdk migrations export --modules licensing --format laravel
```

## Links diretos

- README: https://github.com/promovaweb/go-sdk/blob/main/modules/licensing/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/licensing.md
