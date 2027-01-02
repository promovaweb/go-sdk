# Usar `vault`

O módulo `github.com/promovaweb/go-sdk/core/vault` reúne resolução segura de caminhos de aplicação (`Paths`), cofre de credenciais cifrado com AES-256-GCM (`Store`), rotação atômica de chave mestra e persistência de configurações `settings.toml` validadas por schema (`SettingsStore`).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/core/vault
```

## Quando usar e integrações recomendadas

Use `core/vault` para armazenar segredos locais com permissão `0600` em disco e manter configurações não sensíveis separadas em `settings.toml`.

- **`runtime/cli`**: combine com comandos de status, credenciais e configuração; nunca exiba segredos brutos — use sempre `vault.Mask(secret)`.
- **`runtime/tui`**: use `ctx.Secret` para entrada mascarada de chaves e `store.Status()` para resumos seguros sem expor valores.

## Exemplo completo de uso

```go
package main

import (
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/core/vault"
)

func main() {
	paths, err := vault.NewPaths("myapp", vault.WithEnvPrefix("MYAPP"))
	if err != nil {
		log.Fatal(err)
	}

	store := vault.NewStore(paths)
	if err := store.Set("api_token", "sk_live_secret_value"); err != nil {
		log.Fatal(err)
	}

	val, err := store.Get("api_token")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Token mascarado:", vault.Mask(val))

	// Credencial separada por perfil.
	_ = store.SetForProfile("prod", "webhook_secret", "whsec_abcdef123456")
	status := store.Status()
	fmt.Printf("cofre=%s origem=%s total=%d\n", status.File, status.MasterKeySource, status.Count)
}
```

## Principais tipos, opções `With*` e métodos

### Criptografia

- `KeySize` (`32`), `EncryptedEnvelope` (`Version`, `Algorithm`, `IV`, `Tag`, `Data`)
- `GenerateKey`, `ParseHexKey`, `DeriveKey`, `Encrypt`, `Decrypt`, `IsValidEnvelope`, `Mask`

### Caminhos (`Paths`)

- `NewPaths(appName, opts...)`, `WithEnvPrefix`, `WithBaseDir`, `WithXDG`
- `AppName`, `EnvPrefix`, `HomeEnvVar`, `MasterKeyEnvVar`, `BaseDir`
- `SettingsPath`, `LegacySettingsPath`, `CredentialsPath`, `MasterKeyPath`, `EnsureBaseDir`

### Cofre (`Store`)

- `NewStore(paths)`, `ReservedPrefix` (`"@"`), `MasterKeySource` (`MasterKeyEnv`, `MasterKeyFile`, `MasterKeyNone`)
- `StatusInfo`, `RotateResult`, `Data`, `IsReserved`, `ValidateName` (`^[a-z0-9][a-z0-9_.-]{0,63}$`), `ProfileKey(profile, name)`
- `MasterKeySource()`, `KeyFromEnv()`, `MasterKey(createIfMissing, ignoreEnv)`, `WithLock(fn)`, `RotateMasterKey(fromEnv)`
- `Read`, `Write`, `Update`, `Set`, `Get`, `Remove`, `List`, `Clear`, `Status`
- `SetForProfile`, `GetForProfile`, `RemoveForProfile`, `ListForProfile`, `ListProfiles`, `RemoveProfile`

### Configurações (`SettingsStore`)

- `NewSettingsStore(paths, schema...)`, `SettingType` (`SettingString`, `SettingNumber`, `SettingBoolean`, `SettingEnum`)
- `SettingDefinition`, `Settings`, `FlatEntry`, `Schema`, `DefinitionOf`, `Defaults`, `Validate`, `ConvertValue`, `MigrateLegacy`
- `Read`, `Write`, `Set`, `ParseTOML`, `StringifyTOML`, `GetPath`, `SetPath`, `RemovePath`, `Flatten`

## Precedência de caminhos e segurança

- **Precedência de `Paths`**: `WithBaseDir` > `$<PREFIX>_HOME` > XDG (`$XDG_CONFIG_HOME/<app>` ou `~/.config/<app>`) > `~/.<app>` (permissão `0700`).
- **Envelope v1**: `credentials.json` usa AES-256-GCM (IV de 12 bytes, tag de 16 bytes), lock exclusivo (`credentials.json.lock`) e escrita atômica (`0600`).
- **Rotação**: `RotateMasterKey(fromEnv)` recifra o cofre atomicamente e executa rollback se falhar (`ErrRollbackFailed`).
- **Separação**: mantenha segredos exclusivamente no `Store` cifrado e preferências legíveis em `settings.toml`.

## Erros sentinela

`ErrInvalidAppName`, `ErrInvalidName`, `ErrEmptyValue`, `ErrNotFound`, `ErrMissingMasterKey`, `ErrInvalidMasterKey`, `ErrDecryptionFailed`, `ErrInvalidEnvelope`, `ErrVaultLocked`, `ErrVaultNotFound`, `ErrRollbackFailed`, `ErrInvalidSettings`.

## Testes offline

Aponte `Paths` para `t.TempDir()` com `vault.WithBaseDir(t.TempDir())` para nunca ler o diretório real do usuário e valide com `go test -race ./core/vault/...`.

## Links

- README: https://github.com/promovaweb/go-sdk/blob/main/core/vault/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/vault.md
