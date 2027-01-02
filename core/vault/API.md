# Referência Completa de API — `github.com/promovaweb/go-sdk/core/vault`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 13 tipo(s), 22 função(ões), 40 método(s), 2 constante(s), 12 variável(is)

## Pacote `vault`

```go
import "github.com/promovaweb/go-sdk/core/vault"
```

Package vault provides application configuration path resolution, AES-256-GCM
encrypted multi-profile credential storage with atomic writes and key
rotation, and validated TOML settings persistence.

### Constantes

- `KeySize` = `32`: KeySize is the required length in bytes of an AES-256 master key.
- `ReservedPrefix` = `"@"`: ReservedPrefix marks internal vault entries hidden from user-facing listings

### Variáveis e Erros

- `ErrDecryptionFailed`: ErrDecryptionFailed indicates that the vault could not be decrypted with the supplied key.
- `ErrEmptyValue`: ErrEmptyValue indicates that a credential value cannot be empty.
- `ErrInvalidAppName`: ErrInvalidAppName indicates that an application name is empty or contains unsafe characters.
- `ErrInvalidEnvelope`: ErrInvalidEnvelope indicates that the credentials file is not a valid encrypted envelope.
- `ErrInvalidMasterKey`: ErrInvalidMasterKey indicates that a master key is malformed or has an invalid length.
- `ErrInvalidName`: ErrInvalidName indicates that a credential or profile name failed validation.
- `ErrInvalidSettings`: ErrInvalidSettings indicates that settings.toml content or values failed validation.
- `ErrMissingMasterKey`: ErrMissingMasterKey indicates that no master key is available in the environment or on disk.
- `ErrNotFound`: ErrNotFound indicates that a requested credential does not exist in the vault.
- `ErrRollbackFailed`: ErrRollbackFailed indicates that rolling back a failed key rotation did not succeed.
- `ErrVaultLocked`: ErrVaultLocked indicates that the vault lock could not be acquired before the timeout.
- `ErrVaultNotFound`: ErrVaultNotFound indicates that credentials.json does not exist when required (e.g. rotation).

### Funções

```go
func Decrypt(envelope EncryptedEnvelope, key []byte) (string, error)
```

- **Parâmetros:** `envelope EncryptedEnvelope`, `key []byte`
- **Retornos:** `string`, `error`

Decrypt decrypts an EncryptedEnvelope using the provided 32-byte AES-256 key.

```go
func DeriveKey(secret, salt []byte, info string) ([]byte, error)
```

- **Parâmetros:** `secret []byte`, `salt []byte`, `info string`
- **Retornos:** `[]byte`, `error`

DeriveKey derives a 32-byte AES-256 key from secret material using HKDF-SHA256.

```go
func GenerateKey() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

GenerateKey generates a cryptographically random 32-byte AES-256 key.

```go
func GetPath(object Settings, key string) (any, bool)
```

- **Parâmetros:** `object Settings`, `key string`
- **Retornos:** `any`, `bool`

GetPath reads a value by dot notation and reports whether it exists.

```go
func IsReserved(name string) bool
```

- **Parâmetros:** `name string`
- **Retornos:** `bool`

IsReserved reports whether a vault entry name is reserved for internal state.

```go
func IsValidEnvelope(v map[string]any) bool
```

- **Parâmetros:** `v map[string]any`
- **Retornos:** `bool`

IsValidEnvelope reports whether a decoded JSON map has the expected envelope shape.

```go
func Mask(value string) string
```

- **Parâmetros:** `value string`
- **Retornos:** `string`

Mask obscures a secret for safe display in logs or UIs, preserving the first
4 and last 2 runes for values longer than 8 runes.

```go
func ParseHexKey(hexKey string) ([]byte, error)
```

- **Parâmetros:** `hexKey string`
- **Retornos:** `[]byte`, `error`

ParseHexKey validates and decodes a 64-character hexadecimal master key.

```go
func ProfileKey(profile, name string) (string, error)
```

- **Parâmetros:** `profile string`, `name string`
- **Retornos:** `string`, `error`

ProfileKey builds a canonical key for a credential scoped to a profile/account.

```go
func RemovePath(object Settings, key string) bool
```

- **Parâmetros:** `object Settings`, `key string`
- **Retornos:** `bool`

RemovePath deletes a key by dot notation and reports whether it existed.

```go
func SetPath(object Settings, key string, value any)
```

- **Parâmetros:** `object Settings`, `key string`, `value any`

SetPath sets a value by dot notation, creating intermediate maps as needed.

```go
func StringifyTOML(settings Settings) (string, error)
```

- **Parâmetros:** `settings Settings`
- **Retornos:** `string`, `error`

StringifyTOML encodes a nested Settings map into TOML text ending with a newline.

```go
func ValidateName(name string) (string, error)
```

- **Parâmetros:** `name string`
- **Retornos:** `string`, `error`

ValidateName normalizes and validates a credential or profile identifier.

### Tipos

#### `type Data` (named)

```go
type Data map[string]string
```

Data maps credential identifiers to secret values inside the encrypted vault.

#### `type EncryptedEnvelope` (struct)

```go
type EncryptedEnvelope struct {
	Version   int    `json:"version"`
	Algorithm string `json:"algorithm"`
	IV        string `json:"iv"`
	Tag       string `json:"tag"`
	Data      string `json:"data"`
}
```

EncryptedEnvelope is the serialized JSON envelope stored in credentials.json.

**Campos:**

- `Version` (`int`) — tag ``json:"version"``
- `Algorithm` (`string`) — tag ``json:"algorithm"``
- `IV` (`string`) — tag ``json:"iv"``
- `Tag` (`string`) — tag ``json:"tag"``
- `Data` (`string`) — tag ``json:"data"``

**Construtores:**

```go
func Encrypt(plaintext string, key []byte) (EncryptedEnvelope, error)
```

- **Parâmetros:** `plaintext string`, `key []byte`
- **Retornos:** `EncryptedEnvelope`, `error`

Encrypt encrypts plaintext using AES-256-GCM with a random 12-byte IV.

#### `type FlatEntry` (struct)

```go
type FlatEntry struct {
	Key   string
	Value any
}
```

FlatEntry is a single dot-notation key/value pair from a flattened Settings tree.

**Campos:**

- `Key` (`string`)
- `Value` (`any`)

**Construtores:**

```go
func Flatten(object Settings) []FlatEntry
```

- **Parâmetros:** `object Settings`
- **Retornos:** `[]FlatEntry`

Flatten converts a nested Settings map into sorted dot-notation entries.

#### `type MasterKeySource` (named)

```go
type MasterKeySource string
```

MasterKeySource identifies where the active master key comes from.

#### `type PathOption` (named)

```go
type PathOption func(*Paths)
```

PathOption configures Paths created by NewPaths.

**Construtores:**

```go
func WithBaseDir(dir string) PathOption
```

- **Parâmetros:** `dir string`
- **Retornos:** `PathOption`

WithBaseDir explicitly pins the base directory, taking precedence over
environment variables and default home/XDG resolution.

```go
func WithEnvPrefix(prefix string) PathOption
```

- **Parâmetros:** `prefix string`
- **Retornos:** `PathOption`

WithEnvPrefix overrides the environment variable prefix (default: uppercased appName).

```go
func WithXDG(enabled bool) PathOption
```

- **Parâmetros:** `enabled bool`
- **Retornos:** `PathOption`

WithXDG enables XDG Base Directory resolution ($XDG_CONFIG_HOME/<appName> or
~/.config/<appName>) when neither WithBaseDir nor <PREFIX>_HOME is set.

#### `type Paths` (struct)

```go
type Paths struct {
	appName   string
	envPrefix string
	baseDir   string
	useXDG    bool
}
```

Paths resolves filesystem locations for an application's settings,
encrypted credentials vault, and master key.

**Construtores:**

```go
func NewPaths(appName string, opts ...PathOption) (*Paths, error)
```

- **Parâmetros:** `appName string`, `opts ...PathOption`
- **Retornos:** `*Paths`, `error`

NewPaths creates a Paths resolver for appName.
appName must be non-empty and contain only [a-zA-Z0-9._-] without path traversal.

**Métodos:**

```go
func (p *Paths) AppName() string
```

- **Retornos:** `string`

AppName returns the application name.

```go
func (p *Paths) BaseDir() string
```

- **Retornos:** `string`

BaseDir resolves the configuration root directory with the following precedence:
 1. explicit WithBaseDir override;
 2. $<PREFIX>_HOME environment variable;
 3. XDG config directory ($XDG_CONFIG_HOME/<app> or ~/.config/<app>) when WithXDG(true);
 4. ~/.<app>.

```go
func (p *Paths) CredentialsPath() string
```

- **Retornos:** `string`

CredentialsPath returns the path to credentials.json.

```go
func (p *Paths) EnsureBaseDir() (string, error)
```

- **Retornos:** `string`, `error`

EnsureBaseDir creates the base directory with mode 0700 if it does not exist.

```go
func (p *Paths) EnvPrefix() string
```

- **Retornos:** `string`

EnvPrefix returns the environment variable prefix.

```go
func (p *Paths) HomeEnvVar() string
```

- **Retornos:** `string`

HomeEnvVar returns the environment variable name that overrides the base directory.

```go
func (p *Paths) LegacySettingsPath() string
```

- **Retornos:** `string`

LegacySettingsPath returns the path to a legacy settings.json file.

```go
func (p *Paths) MasterKeyEnvVar() string
```

- **Retornos:** `string`

MasterKeyEnvVar returns the environment variable name that supplies a 64-char hex master key.

```go
func (p *Paths) MasterKeyPath() string
```

- **Retornos:** `string`

MasterKeyPath returns the path to master.key.

```go
func (p *Paths) SettingsPath() string
```

- **Retornos:** `string`

SettingsPath returns the path to settings.toml.

#### `type RotateResult` (struct)

```go
type RotateResult struct {
	Rotated bool   `json:"rotated"`
	Source  string `json:"source"`
}
```

RotateResult describes the outcome of RotateMasterKey.

**Campos:**

- `Rotated` (`bool`) — tag ``json:"rotated"``
- `Source` (`string`) — tag ``json:"source"``

#### `type SettingDefinition` (struct)

```go
type SettingDefinition struct {
	Key         string      `json:"key"`
	Type        SettingType `json:"type"`
	Default     any         `json:"default"`
	Description string      `json:"description,omitempty"`
	Values      []string    `json:"values,omitempty"`
}
```

SettingDefinition describes a validated setting key in settings.toml.

**Campos:**

- `Key` (`string`) — tag ``json:"key"``
- `Type` (`SettingType`) — tag ``json:"type"``
- `Default` (`any`) — tag ``json:"default"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `Values` (`[]string`) — tag ``json:"values,omitempty"``

#### `type SettingType` (named)

```go
type SettingType string
```

SettingType identifies the expected value type of a schema-defined setting key.

#### `type Settings` (named)

```go
type Settings map[string]any
```

Settings holds nested configuration values persisted in settings.toml.

**Construtores:**

```go
func ParseTOML(raw string) (Settings, error)
```

- **Parâmetros:** `raw string`
- **Retornos:** `Settings`, `error`

ParseTOML decodes TOML text into a nested Settings map.

#### `type SettingsStore` (struct)

```go
type SettingsStore struct {
	paths  *Paths
	schema []SettingDefinition
}
```

SettingsStore manages reading, validating, migrating, and atomically writing settings.toml.

**Construtores:**

```go
func NewSettingsStore(paths *Paths, schema ...SettingDefinition) *SettingsStore
```

- **Parâmetros:** `paths *Paths`, `schema ...SettingDefinition`
- **Retornos:** `*SettingsStore`

NewSettingsStore creates a SettingsStore bound to paths with an optional schema.

**Métodos:**

```go
func (s *SettingsStore) ConvertValue(key, text string) (any, error)
```

- **Parâmetros:** `key string`, `text string`
- **Retornos:** `any`, `error`

ConvertValue parses a string value according to the schema definition for key.
Keys outside the schema are returned as plain strings.

```go
func (s *SettingsStore) Defaults() Settings
```

- **Retornos:** `Settings`

Defaults returns a nested Settings map populated with all schema default values.

```go
func (s *SettingsStore) DefinitionOf(key string) (SettingDefinition, bool)
```

- **Parâmetros:** `key string`
- **Retornos:** `SettingDefinition`, `bool`

DefinitionOf looks up a setting key in the store's schema.

```go
func (s *SettingsStore) MigrateLegacy() (Settings, error)
```

- **Retornos:** `Settings`, `error`

MigrateLegacy migrates a legacy settings.json file to settings.toml and
renames settings.json to settings.json.bak. Returns nil if no migration is needed.

```go
func (s *SettingsStore) Read() (Settings, error)
```

- **Retornos:** `Settings`, `error`

Read loads settings.toml (migrating a legacy settings.json if present),
merges with schema defaults, and validates schema-defined keys.

```go
func (s *SettingsStore) Schema() []SettingDefinition
```

- **Retornos:** `[]SettingDefinition`

Schema returns a defensive copy of the registered setting definitions.

```go
func (s *SettingsStore) Set(key, textValue string) error
```

- **Parâmetros:** `key string`, `textValue string`
- **Retornos:** `error`

Set converts textValue according to the schema, updates key in settings.toml, and persists atomically.

```go
func (s *SettingsStore) Validate(settings Settings) error
```

- **Parâmetros:** `settings Settings`
- **Retornos:** `error`

Validate checks every schema-defined key present in settings against its declared type.
Unknown keys outside the schema are preserved without error.

```go
func (s *SettingsStore) Write(settings Settings) (string, error)
```

- **Parâmetros:** `settings Settings`
- **Retornos:** `string`, `error`

Write validates settings against the schema and writes settings.toml atomically with mode 0600.

#### `type StatusInfo` (struct)

```go
type StatusInfo struct {
	File            string          `json:"file"`
	Exists          bool            `json:"exists"`
	MasterKeySource MasterKeySource `json:"masterKeySource"`
	Count           int             `json:"count"`
	Names           []string        `json:"names"`
}
```

StatusInfo summarizes the vault state without exposing secret values.

**Campos:**

- `File` (`string`) — tag ``json:"file"``
- `Exists` (`bool`) — tag ``json:"exists"``
- `MasterKeySource` (`MasterKeySource`) — tag ``json:"masterKeySource"``
- `Count` (`int`) — tag ``json:"count"``
- `Names` (`[]string`) — tag ``json:"names"``

#### `type Store` (struct)

```go
type Store struct {
	paths *Paths
}
```

Store manages an AES-256-GCM encrypted credentials vault on disk.

**Construtores:**

```go
func NewStore(paths *Paths) *Store
```

- **Parâmetros:** `paths *Paths`
- **Retornos:** `*Store`

NewStore creates a Store bound to paths.

**Métodos:**

```go
func (s *Store) Clear() (bool, error)
```

- **Retornos:** `bool`, `error`

Clear removes all user credentials while preserving reserved @ entries.
When no reserved entries remain, credentials.json is removed. Keeps master.key.

```go
func (s *Store) Get(name string) (string, error)
```

- **Parâmetros:** `name string`
- **Retornos:** `string`, `error`

Get retrieves a flat credential from the vault, returning ErrNotFound when absent.

```go
func (s *Store) GetForProfile(profile, name string) (string, error)
```

- **Parâmetros:** `profile string`, `name string`
- **Retornos:** `string`, `error`

GetForProfile retrieves a credential scoped to a named profile/account.

```go
func (s *Store) KeyFromEnv() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

KeyFromEnv reads and validates the optional environment master key without disk fallback.

```go
func (s *Store) List() ([]string, error)
```

- **Retornos:** `[]string`, `error`

List returns all non-reserved credential names in alphabetical order.

```go
func (s *Store) ListForProfile(profile string) ([]string, error)
```

- **Parâmetros:** `profile string`
- **Retornos:** `[]string`, `error`

ListForProfile returns sorted credential names stored under the given profile.

```go
func (s *Store) ListProfiles() ([]string, error)
```

- **Retornos:** `[]string`, `error`

ListProfiles returns sorted distinct profile names present in the vault.

```go
func (s *Store) MasterKey(createIfMissing, ignoreEnvironment bool) ([]byte, error)
```

- **Parâmetros:** `createIfMissing bool`, `ignoreEnvironment bool`
- **Retornos:** `[]byte`, `error`

MasterKey returns the active 32-byte master key.
When createIfMissing is true, generates master.key (0600) if neither env nor file exists.
When ignoreEnvironment is true, reads only from master.key on disk.

```go
func (s *Store) MasterKeySource() MasterKeySource
```

- **Retornos:** `MasterKeySource`

MasterKeySource reports where the master key would be loaded from without creating files.

```go
func (s *Store) Paths() *Paths
```

- **Retornos:** `*Paths`

Paths returns the Paths associated with the store.

```go
func (s *Store) Read(keyOverride ...[]byte) (Data, error)
```

- **Parâmetros:** `keyOverride ...[]byte`
- **Retornos:** `Data`, `error`

Read reads and decrypts credentials.json. A missing file returns an empty Data map.

```go
func (s *Store) Remove(name string) (bool, error)
```

- **Parâmetros:** `name string`
- **Retornos:** `bool`, `error`

Remove deletes a flat credential from the vault and reports whether it existed.

```go
func (s *Store) RemoveForProfile(profile, name string) (bool, error)
```

- **Parâmetros:** `profile string`, `name string`
- **Retornos:** `bool`, `error`

RemoveForProfile deletes a credential scoped to a named profile/account.

```go
func (s *Store) RemoveProfile(profile string) (int, error)
```

- **Parâmetros:** `profile string`
- **Retornos:** `int`, `error`

RemoveProfile deletes all credentials stored under profile and returns the count removed.

```go
func (s *Store) RotateMasterKey(fromEnv bool) (RotateResult, error)
```

- **Parâmetros:** `fromEnv bool`
- **Retornos:** `RotateResult`, `error`

RotateMasterKey re-encrypts the vault with a new master key and atomically
updates master.key (0600) and credentials.json (0600) with rollback on failure.
When fromEnv is true, master.key decrypts the existing vault and
<PREFIX>_MASTER_KEY supplies the replacement key.

```go
func (s *Store) Set(name, value string) error
```

- **Parâmetros:** `name string`, `value string`
- **Retornos:** `error`

Set saves or replaces a flat credential in the vault.

```go
func (s *Store) SetForProfile(profile, name, value string) error
```

- **Parâmetros:** `profile string`, `name string`, `value string`
- **Retornos:** `error`

SetForProfile saves or replaces a credential scoped to a named profile/account.

```go
func (s *Store) Status() StatusInfo
```

- **Retornos:** `StatusInfo`

Status returns a non-sensitive summary of the vault.

```go
func (s *Store) Update(mutator func(data Data) (bool, error)) error
```

- **Parâmetros:** `mutator func(data Data) (bool, error)`
- **Retornos:** `error`

Update reads, mutates, and writes the vault under the exclusive lock.
If mutator returns (false, nil), no write occurs.

```go
func (s *Store) WithLock(fn func() error) error
```

- **Parâmetros:** `fn func() error`
- **Retornos:** `error`

WithLock executes fn while holding an exclusive lock file alongside credentials.json.

```go
func (s *Store) Write(data Data) (string, error)
```

- **Parâmetros:** `data Data`
- **Retornos:** `string`, `error`

Write encrypts and writes the entire vault atomically with mode 0600,
generating master.key if needed.

