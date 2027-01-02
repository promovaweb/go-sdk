# Módulo `vault`

O módulo `github.com/promovaweb/go-sdk/core/vault` reúne resolução segura de caminhos de aplicação (`Paths`), cofre de credenciais criptografado com AES-256-GCM (`Store`) e persistência de configurações TOML validadas por schema (`SettingsStore`).

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/core/vault
```

- **Import path:** `github.com/promovaweb/go-sdk/core/vault`
- **Go:** `1.27+`
- **Dependências externas:** `github.com/BurntSushi/toml v1.6.0` (apenas para `settings.toml`).

---

## Visão Geral

- **`Paths`:** resolve o diretório raiz da aplicação com precedência `WithBaseDir` > `$<PREFIX>_HOME` > XDG (`$XDG_CONFIG_HOME/<app>` ou `~/.config/<app>`) > `~/.<app>`, garantindo permissão `0700`.
- **`Store`:** criptografa `credentials.json` com AES-256-GCM (IV aleatório de 12 bytes, tag de 16 bytes), suporta perfis (`profile:name`), entradas internas reservadas (`@`), lock exclusivo (`credentials.json.lock`), escritas atômicas (`0600`) e `RotateMasterKey` com rollback.
- **`SettingsStore`:** lê/escreve `settings.toml` com validação por schema (`string`, `number`, `boolean`, `enum`), migração automática de `settings.json` legado para `settings.json.bak` e manipulação via *dot-notation*.

---

## Exemplos Práticos

### Uso Básico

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
	if err := store.Set("openai_key", "sk-proj-1234567890abcdef"); err != nil {
		log.Fatal(err)
	}
	val, err := store.Get("openai_key")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Chave:", vault.Mask(val))
}
```

### Caso Real: Integração HTTP + Teste Offline

```go
package vault_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/promovaweb/go-sdk/core/vault"
)

func TestVaultHTTPStatusAndSettings(t *testing.T) {
	paths, err := vault.NewPaths("sdk-demo", vault.WithBaseDir(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}

	store := vault.NewStore(paths)
	if err := store.SetForProfile("prod", "webhook_secret", "whsec_abcdef123456"); err != nil {
		t.Fatal(err)
	}

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(store.Status())
	})

	req := httptest.NewRequest(http.MethodGet, "/status", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("esperava 200, obteve %d", rec.Code)
	}

	var info vault.StatusInfo
	if err := json.Unmarshal(rec.Body.Bytes(), &info); err != nil {
		t.Fatal(err)
	}
	if !info.Exists || info.Count != 1 {
		t.Fatalf("status inesperado: %+v", info)
	}
}
```

---

## Referência de Constantes e Tipos Exportados

| Símbolo | Tipo / Campos | Descrição |
| --- | --- | --- |
| `KeySize` | `const KeySize = 32` | Comprimento em bytes da chave AES-256. |
| `ReservedPrefix` | `const ReservedPrefix = "@"` | Prefixo de entradas reservadas internas. |
| `MasterKeySource` | `type MasterKeySource string` (`MasterKeyEnv = "env"`, `MasterKeyFile = "file"`, `MasterKeyNone = "none"`) | Origem da chave mestra ativa. |
| `EncryptedEnvelope` | `Version int`, `Algorithm string`, `IV string`, `Tag string`, `Data string` | Envelope JSON v1 (`aes-256-gcm`) gravado em `credentials.json`. |
| `Paths` | *(campos privados)* | Resolvedor de caminhos do aplicativo. |
| `PathOption` | `type PathOption func(*Paths)` | Opção funcional para `NewPaths`. |
| `SettingType` | `type SettingType string` (`SettingString`, `SettingNumber`, `SettingBoolean`, `SettingEnum`) | Tipo de uma definição de configuração. |
| `SettingDefinition` | `Key string`, `Type SettingType`, `Default any`, `Description string`, `Values []string` | Schema de uma chave em `settings.toml`. |
| `Settings` | `type Settings map[string]any` | Mapa aninhado de configurações. |
| `FlatEntry` | `Key string`, `Value any` | Entrada achatada em *dot-notation*. |
| `SettingsStore` | *(campos privados)* | Gerenciador de `settings.toml`. |
| `Data` | `type Data map[string]string` | Mapa de credenciais dentro do cofre. |
| `StatusInfo` | `File string`, `Exists bool`, `MasterKeySource MasterKeySource`, `Count int`, `Names []string` | Resumo não sensível do cofre. |
| `RotateResult` | `Rotated bool`, `Source string` | Resultado de `RotateMasterKey`. |
| `Store` | *(campos privados)* | Gerenciador do cofre criptografado. |

---

## Referência de Funções, Métodos e Opções Exportadas

### Criptografia
- `GenerateKey() ([]byte, error)` — gera chave aleatória de 32 bytes.
- `ParseHexKey(hexKey string) ([]byte, error)` — valida e decodifica chave hex de 64 caracteres.
- `DeriveKey(secret, salt []byte, info string) ([]byte, error)` — deriva chave de 32 bytes via HKDF-SHA256.
- `Encrypt(plaintext string, key []byte) (EncryptedEnvelope, error)` — criptografa com AES-256-GCM.
- `Decrypt(envelope EncryptedEnvelope, key []byte) (string, error)` — descriptografa `EncryptedEnvelope`.
- `IsValidEnvelope(v map[string]any) bool` — valida estrutura de mapa JSON como envelope v1.
- `Mask(value string) string` — mascara segredos para exibição segura.

### Caminhos
- `NewPaths(appName string, opts ...PathOption) (*Paths, error)`
- `WithEnvPrefix(prefix string) PathOption`
- `WithBaseDir(dir string) PathOption`
- `WithXDG(enabled bool) PathOption`
- `(p *Paths) AppName() string`, `EnvPrefix() string`, `HomeEnvVar() string`, `MasterKeyEnvVar() string`
- `(p *Paths) BaseDir() string`, `SettingsPath() string`, `LegacySettingsPath() string`, `CredentialsPath() string`, `MasterKeyPath() string`
- `(p *Paths) EnsureBaseDir() (string, error)`

### Cofre (`Store`)
- `NewStore(paths *Paths) *Store`, `IsReserved(name string) bool`, `ValidateName(name string) (string, error)`, `ProfileKey(profile, name string) (string, error)`
- `(s *Store) Paths() *Paths`, `MasterKeySource() MasterKeySource`, `KeyFromEnv() ([]byte, error)`, `MasterKey(createIfMissing, ignoreEnvironment bool) ([]byte, error)`
- `(s *Store) WithLock(fn func() error) error`, `Read(keyOverride ...[]byte) (Data, error)`, `Write(data Data) (string, error)`, `Update(mutator func(data Data) (bool, error)) error`
- `(s *Store) Set(name, value string) error`, `Get(name string) (string, error)`, `Remove(name string) (bool, error)`
- `(s *Store) SetForProfile(profile, name, value string) error`, `GetForProfile(profile, name string) (string, error)`, `RemoveForProfile(profile, name string) (bool, error)`
- `(s *Store) ListForProfile(profile string) ([]string, error)`, `ListProfiles() ([]string, error)`, `RemoveProfile(profile string) (int, error)`
- `(s *Store) List() ([]string, error)`, `Clear() (bool, error)`, `Status() StatusInfo`, `RotateMasterKey(fromEnv bool) (RotateResult, error)`

### Configurações (`SettingsStore` e helpers TOML)
- `NewSettingsStore(paths *Paths, schema ...SettingDefinition) *SettingsStore`
- `(s *SettingsStore) Schema() []SettingDefinition`, `DefinitionOf(key string) (SettingDefinition, bool)`, `Defaults() Settings`
- `(s *SettingsStore) Validate(settings Settings) error`, `ConvertValue(key, text string) (any, error)`, `MigrateLegacy() (Settings, error)`
- `(s *SettingsStore) Read() (Settings, error)`, `Write(settings Settings) (string, error)`, `Set(key, textValue string) error`
- `ParseTOML(raw string) (Settings, error)`, `StringifyTOML(settings Settings) (string, error)`
- `GetPath(object Settings, key string) (any, bool)`, `SetPath(object Settings, key string, value any)`, `RemovePath(object Settings, key string) bool`, `Flatten(object Settings) []FlatEntry`

---

## Erros Sentinela e Segurança (Fail-Closed)

| Erro Sentinela | Mensagem | Motivo |
| --- | --- | --- |
| `ErrInvalidAppName` | `"vault: invalid application name"` | Nome de aplicação inválido ou com path traversal. |
| `ErrInvalidName` | `"vault: invalid credential name"` | Nome de credencial/perfil fora de `^[a-z0-9][a-z0-9_.-]{0,63}$`. |
| `ErrEmptyValue` | `"vault: credential value cannot be empty"` | Valor de credencial vazio. |
| `ErrNotFound` | `"vault: credential not found"` | Credencial inexistente. |
| `ErrMissingMasterKey` | `"vault: master key not found"` | Chave mestra ausente. |
| `ErrInvalidMasterKey` | `"vault: invalid master key"` | Chave hex inválida, tamanho != 32 bytes ou secret vazio. |
| `ErrDecryptionFailed` | `"vault: decryption failed"` | Chave incorreta, dados adulterados ou payload JSON inválido. |
| `ErrInvalidEnvelope` | `"vault: invalid encrypted envelope"` | Envelope JSON malformado ou versão/algoritmo não suportados. |
| `ErrVaultLocked` | `"vault: locked by another process"` | Timeout (5s) ao adquirir `credentials.json.lock`. |
| `ErrVaultNotFound` | `"vault: credentials file not found"` | `credentials.json` ausente (ex.: `RotateMasterKey`). |
| `ErrRollbackFailed` | `"vault: key rotation rollback failed"` | Falha ao restaurar `master.key` após erro na rotação. |
| `ErrInvalidSettings` | `"vault: invalid settings"` | TOML/JSON inválido ou violação de tipo/enum do schema. |
