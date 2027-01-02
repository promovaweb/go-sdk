# Módulo `modules/licensing`

O módulo `github.com/promovaweb/go-sdk/modules/licensing` fornece emissão e gestão de licenças multi-tenant, geração de chaves seriais legíveis com checksum embutido, controle de assentos por máquina (`fingerprint`), entitlements e verificação 100% offline assinada com `crypto/ed25519`.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/licensing
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/licensing`
- **Go:** `1.27+`
- **Dependências:** `github.com/promovaweb/go-sdk/core/identity` e `github.com/promovaweb/go-sdk/core/tenant`.

---

## Visão Geral

O pacote organiza o domínio de licenciamento em três blocos independentes:

1. **Chaves seriais com checksum (`GenerateKey`, `ValidateKeyFormat`):** gera chaves no formato `PREFIX-XXXX-XXXX-XXXX-CCCC` usando alfabeto Base32 sem caracteres ambíguos (`0`, `O`, `1`, `I`). `ValidateKeyFormat` rejeita erros de digitação e adulterações antes de qualquer consulta ao banco.
2. **Gestão multi-tenant de licenças e assentos (`Service`, `Store`, `MemoryStore`):** `NewService(store, opts...)` exige `tenant.Require(ctx)` em todas as chamadas (`fail-closed`). Controla o ciclo de vida (`StatusActive`, `StatusSuspended`, `StatusRevoked`, `StatusExpired`), limite de assentos (`MaxActivations`), idempotência de ativação por `fingerprint` e `Entitlements`.
3. **Tokens offline com Ed25519 (`GenerateKeyPair`, `SignOfflineToken`, `VerifyOfflineToken`):** gera tokens assinados `<payload>.<sig>` em base64url contendo `OfflineClaims` para validação criptográfica e de expiração sem acesso à rede.

---

## Segurança e Regras de Domínio

- **Isolamento multi-tenant:** licenças e ativações de um tenant nunca são visíveis ou manipuláveis a partir do contexto de outro tenant.
- **Ativação idempotente com proteção contra corrida:** reativar o mesmo `fingerprint` atualiza `LastSeenAt` sem consumir outro assento. Novos `fingerprints` acima de `MaxActivations` retornam `ErrMaxActivationsReached`, garantido atomicamente sob escrita no `MemoryStore`.
- **Ciclo de vida seguro:** `Revoke` é permanente (impede `Verify`, `Suspend` e `Renew`). `Suspend` pausa temporariamente a licença e pode ser revertido com `Renew` para uma data futura.
- **Verificação offline:** `VerifyOfflineToken` rejeita assinaturas adulteradas (`ErrInvalidSignature`), tokens malformados (`ErrInvalidToken`) e tokens vencidos (`ErrTokenExpired`).

---

## Exemplo Prático

```go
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
	return err
}

if _, err := svc.Activate(ctx, lic.Key, "fp-host-1", "MacBook"); err != nil {
	return err
}

res, err := svc.Verify(ctx, lic.Key, "fp-host-1")
if err != nil {
	return err
}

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

_, err = licensing.VerifyOfflineToken(pub, token, time.Now().UTC())
```
