# Usar `modules/licensing`

O módulo `github.com/promovaweb/go-sdk/modules/licensing` oferece gestão de
licenças multi-tenant, chaves seriais com checksum, controle de assentos por
máquina (`fingerprint`), entitlements e tokens offline assinados com Ed25519.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/licensing
```

## Tipos principais

- `licensing.Status`: `StatusActive`, `StatusSuspended`, `StatusRevoked`, `StatusExpired`.
- `licensing.License`: `ID`, `TenantID`, `Key`, `Product`, `Plan`, `CustomerID`, `Status`, `MaxActivations`, `Entitlements`, `ExpiresAt`, `Metadata`, `CreatedAt`, `UpdatedAt`.
- `licensing.Activation`: `LicenseID`, `Fingerprint`, `Label`, `ActivatedAt`, `LastSeenAt`.
- `licensing.VerificationResult`: `License`, `Activation`, `Entitlements`.
- `licensing.OfflineClaims`: `LicenseID`, `Key`, `Product`, `Plan`, `Fingerprint`, `Entitlements`, `IssuedAt`, `ExpiresAt`.

## Chaves seriais e serviço fail-closed

`GenerateKey(prefix)` cria chaves `PREFIX-XXXX-XXXX-XXXX-CCCC` em alfabeto Base32
sem caracteres ambíguos (`0`, `O`, `1`, `I`) e `ValidateKeyFormat(key)` valida
formato e checksum antes de consultar o banco.

Todas as chamadas de `licensing.Service` exigem `tenant.FromContext(ctx)` e
retornam `tenant.ErrMissingTenant` quando o tenant está ausente. Use
`licensing.NewMemoryStore()` e `licensing.WithClock(fn)` em testes unitários.

```go
svc := licensing.NewService(licensing.NewMemoryStore())
ctx := tenant.MustWithTenant(context.Background(), "acme")

lic, err := svc.Issue(ctx, licensing.IssueInput{
	Prefix:         "PRO",
	Product:        "cli-studio",
	Plan:           "team",
	MaxActivations: 2,
	Entitlements:   []string{"sync"},
})
```

## Operações e regras

- Licenças: `Issue`, `GetByKey`, `Suspend`, `Revoke`, `Renew`.
- Assentos: `Activate` (idempotente para o mesmo `fingerprint`; retorna `ErrMaxActivationsReached` ao exceder `MaxActivations`), `Verify` (checa status, expiração e ativação e retorna `Entitlements`), `Deactivate`, `ListActivations`.
- Verificação 100% offline: `GenerateKeyPair`, `SignOfflineToken(priv, claims)` (formato `<payload>.<sig>` em base64url) e `VerifyOfflineToken(pub, token, now)`.
