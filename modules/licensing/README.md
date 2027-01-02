# `modules/licensing`

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/licensing.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/modules/licensing)

O módulo `licensing` oferece gestão de licenças de software multi-tenant, geração e validação de chaves seriais legíveis com checksum embutido, controle de assentos por máquina (`fingerprint`), entitlements e verificação 100% offline assinada com `crypto/ed25519`.

Construído apenas com a biblioteca padrão do Go além de `identity` e `tenant`, o serviço adota postura `fail-closed`: todas as operações exigem um tenant validado em `context.Context` via `tenant.FromContext` / `tenant.Require` e o `MemoryStore` incluído permite testes unitários e de concorrência completamente offline.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/licensing
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/licensing`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `github.com/promovaweb/go-sdk/core/identity` e `github.com/promovaweb/go-sdk/core/tenant`.

---

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Exemplo Completo: Fluxo Online Multi-Tenant

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/modules/licensing"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	svc := licensing.NewService(
		licensing.NewMemoryStore(),
		licensing.WithDefaultPrefix("PRO"),
	)

	ctx := tenant.MustWithTenant(context.Background(), "acme")
	ctx = identity.WithActor(ctx, identity.Actor{
		ID:       "cust_ana",
		Type:     identity.TypeUser,
		TenantID: "acme",
	})

	expiresAt := time.Now().UTC().Add(365 * 24 * time.Hour)
	lic, err := svc.Issue(ctx, licensing.IssueInput{
		Product:        "cli-studio",
		Plan:           "team",
		MaxActivations: 3,
		Entitlements:   []string{"sync", "export-pdf"},
		ExpiresAt:      &expiresAt,
	})
	if err != nil {
		log.Fatal(err)
	}

	// Valida formato e checksum antes de consultar banco ou API.
	if err := licensing.ValidateKeyFormat(lic.Key); err != nil {
		log.Fatal(err)
	}

	// Ativa uma máquina (idempotente para o mesmo fingerprint).
	if _, err := svc.Activate(ctx, lic.Key, "hw-macbook-01", "MacBook Ana"); err != nil {
		log.Fatal(err)
	}

	// Verifica licença ativa, expiração e assento, obtendo os entitlements.
	res, err := svc.Verify(ctx, lic.Key, "hw-macbook-01")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Chave: %s | Plano: %s | Entitlements: %v\n",
		res.License.Key, res.License.Plan, res.Entitlements)
}
```

---

## Exemplo Completo: Verificação 100% Offline com Ed25519

```go
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/promovaweb/go-sdk/modules/licensing"
)

func main() {
	// Par de chaves gerado no servidor de licenciamento.
	// A chave pública é embarcada no binário do cliente; a privada fica segura no servidor.
	pub, priv, err := licensing.GenerateKeyPair()
	if err != nil {
		log.Fatal(err)
	}

	key, err := licensing.GenerateKey("APP")
	if err != nil {
		log.Fatal(err)
	}

	now := time.Now().UTC()
	token, err := licensing.SignOfflineToken(priv, licensing.OfflineClaims{
		LicenseID:    "lic_01",
		Key:          key,
		Product:      "desktop-app",
		Plan:         "enterprise",
		Fingerprint:  "hw-workstation-09",
		Entitlements: []string{"offline-mode", "ai-local"},
		IssuedAt:     now,
		ExpiresAt:    now.Add(14 * 24 * time.Hour),
	})
	if err != nil {
		log.Fatal(err)
	}

	// No cliente (sem rede): valida assinatura Ed25519 e expiração.
	claims, err := licensing.VerifyOfflineToken(pub, token, now.Add(24*time.Hour))
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Token válido para %s (%s): %v\n",
		claims.Fingerprint, claims.Plan, claims.Entitlements)
}
```

---

## Referência da API

### Seriais com Checksum

- `GenerateKey(prefix string) (string, error)`: gera chave legível `PREFIX-XXXX-XXXX-XXXX-CCCC` usando alfabeto Base32 sem caracteres ambíguos (`0`, `O`, `1`, `I`) e checksum de 4 caracteres calculado com SHA-256.
- `ValidateKeyFormat(key string) error`: valida formato, conjunto de caracteres e checksum em tempo constante antes de qualquer consulta ao banco.
- `NormalizeKey(key string) string`: remove espaços nas bordas e converte a chave para maiúsculas.

### Status e Tipos de Domínio

- `Status`: `StatusActive` (`"active"`), `StatusSuspended` (`"suspended"`), `StatusRevoked` (`"revoked"`), `StatusExpired` (`"expired"`). Possui `Valid() bool` e `String() string`.
- `License`: `ID`, `TenantID`, `Key`, `Product`, `Plan`, `CustomerID`, `Status`, `MaxActivations`, `Entitlements`, `ExpiresAt`, `Metadata`, `CreatedAt`, `UpdatedAt`. Possui `Clone()`, `IsExpired(now)` e `HasEntitlement(entitlement)`.
- `Activation`: `LicenseID`, `Fingerprint`, `Label`, `ActivatedAt`, `LastSeenAt`.
- `VerificationResult`: `License`, `Activation`, `Entitlements`.
- `IssueInput`: `Prefix`, `Key`, `Product`, `Plan`, `CustomerID`, `MaxActivations`, `Entitlements`, `ExpiresAt`, `Metadata`.

### Persistência (`Store`, `MemoryStore` e `SQLStore`)

- `Store`: interface de persistência isolada por `tenantID` para licenças e ativações de assentos.
- `NewMemoryStore() *MemoryStore`: implementação em memória thread-safe (`sync.RWMutex`) com cópias defensivas, isolamento por tenant e ativação atômica de assentos.

### Migrations SQL & SQLStore

O módulo embute suas migrations SQL (compatíveis com PostgreSQL e SQLite, prontas para `infra/db.Migrator`) e oferece `SQLStore` sobre `*sql.DB` puro (zero CGO):

```go
store, err := licensing.NewSQLStore(db, licensing.WithPostgresPlaceholders()) // omita para SQLite (?)
if err != nil {
	log.Fatal(err)
}
svc := licensing.NewService(store)

// Migrations embutidas (fs.FS) prontas para infra/db.Migrator:
mfs := licensing.Migrations()
_ = mfs
```

- `Migrations() fs.FS`: retorna os arquivos SQL embutidos em `migrations/*.sql`.
- `NewSQLStore(db *sql.DB, opts ...SQLOption) (*SQLStore, error)`: implementa `Store` com isolamento por `tenant_id`.
- `WithPostgresPlaceholders() SQLOption`: converte placeholders `?` para `$1, $2, ...`.
- `ErrNilDB`: erro retornado quando `db == nil`.

### Serviço Multi-Tenant (`Service`)

- `NewService(store Store, opts ...Option) *Service`: cria o serviço (instancia `MemoryStore` quando `store == nil`).
- Opções: `WithClock(fn)`, `WithIDGenerator(fn)`, `WithDefaultPrefix(prefix)`.
- `Issue(ctx, input) (License, error)`: emite licença no tenant atual; usa `identity.FromContext(ctx)` quando `CustomerID` está vazio.
- `GetByKey(ctx, key) (License, error)`: valida formato/checksum e busca a licença no tenant atual.
- `Activate(ctx, key, fingerprint, label) (Activation, error)`: ativa um assento; é idempotente para o mesmo `fingerprint` e retorna `ErrMaxActivationsReached` ao exceder `MaxActivations`.
- `Verify(ctx, key, fingerprint) (VerificationResult, error)`: verifica status, expiração e ativação da máquina, atualiza `LastSeenAt` e retorna `Entitlements`.
- `Deactivate(ctx, key, fingerprint) error`: libera o assento ocupado pelo `fingerprint`.
- `ListActivations(ctx, key) ([]Activation, error)`: lista os assentos ativos da licença.
- `Suspend(ctx, key) (License, error)`: suspende temporariamente uma licença ativa (bloqueia licenças revogadas).
- `Revoke(ctx, key) (License, error)`: revoga permanentemente a licença.
- `Renew(ctx, key, newExpiresAt) (License, error)`: estende a validade e reativa licenças expiradas ou suspensas quando a nova data está no futuro.

### Tokens Offline (`crypto/ed25519`)

- `OfflineClaims`: `LicenseID`, `Key`, `Product`, `Plan`, `Fingerprint`, `Entitlements`, `IssuedAt`, `ExpiresAt`.
- `GenerateKeyPair() (ed25519.PublicKey, ed25519.PrivateKey, error)`: gera par de chaves Ed25519.
- `SignOfflineToken(priv ed25519.PrivateKey, claims OfflineClaims) (string, error)`: serializa claims em JSON, codifica em base64url sem padding e assina no formato `<payload>.<sig>`.
- `VerifyOfflineToken(pub ed25519.PublicKey, token string, now time.Time) (OfflineClaims, error)`: valida assinatura Ed25519 e expiração 100% offline.

### Erros Sentinela

- Chaves: `ErrInvalidKey`, `ErrInvalidChecksum`.
- Licenças: `ErrInvalidLicense`, `ErrLicenseNotFound`, `ErrLicenseAlreadyExists`, `ErrLicenseSuspended`, `ErrLicenseRevoked`, `ErrLicenseExpired`.
- Assentos: `ErrMaxActivationsReached`, `ErrActivationNotFound`, `ErrInvalidFingerprint`.
- Tokens offline: `ErrInvalidToken`, `ErrInvalidSignature`, `ErrTokenExpired`.

---

## Licença

MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

