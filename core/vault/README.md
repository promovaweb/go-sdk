# `vault` — Cofre de Credenciais AES-256-GCM, Caminhos de App e Configurações TOML

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/vault.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/core/vault)

O pacote `vault` fornece três blocos integrados para CLIs, daemons e serviços Go:

1. **Resolução de caminhos (`Paths`):** diretórios de configuração com precedência determinística (`WithBaseDir` > `$<PREFIX>_HOME` > XDG > `~/.<app>`), validação anti-path-traversal e permissões restritas (`0700`).
2. **Cofre de credenciais criptografado (`Store`):** armazenamento local em `credentials.json` cifrado com **AES-256-GCM**, suporte a credenciais planas e por perfil (`profile:name`), entradas reservadas (`@`), lock exclusivo em disco, escritas atômicas (`0600`) e rotação de chave mestra (`RotateMasterKey`) com rollback automático.
3. **Persistência de configurações TOML (`SettingsStore`):** leitura, validação por schema (`string`, `number`, `boolean`, `enum`), migração automática de `settings.json` legado para `settings.toml`, utilitários de *dot-notation* e escrita atômica (`0600`).

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/core/vault
```

- **Módulo:** `github.com/promovaweb/go-sdk/core/vault`
- **Versão mínima do Go:** `go 1.27`
- **Dependências externas:**
  - `github.com/BurntSushi/toml v1.6.0` (codificação/decodificação de `settings.toml`).
  - Toda a criptografia (`crypto/aes`, `crypto/cipher`, `crypto/hkdf`, `crypto/rand`, `crypto/sha256`) utiliza exclusivamente a biblioteca padrão do Go.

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

## Uso Básico

```go
package main

import (
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/core/vault"
)

func main() {
	paths, err := vault.NewPaths("meuapp", vault.WithXDG(true))
	if err != nil {
		log.Fatal(err)
	}

	// 1) Cofre de credenciais criptografado (gera master.key 0600 se não existir)
	store := vault.NewStore(paths)
	if err := store.Set("api_token", "sk_live_9876543210abcdef"); err != nil {
		log.Fatal(err)
	}
	if err := store.SetForProfile("prod", "db_pass", "s3cr3t-prod-pass"); err != nil {
		log.Fatal(err)
	}

	token, err := store.Get("api_token")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Token mascarado:", vault.Mask(token))

	// 2) Configurações TOML validadas por schema
	settingsStore := vault.NewSettingsStore(paths,
		vault.SettingDefinition{
			Key:     "output.format",
			Type:    vault.SettingEnum,
			Default: "json",
			Values:  []string{"json", "table"},
		},
		vault.SettingDefinition{
			Key:     "http.timeout",
			Type:    vault.SettingNumber,
			Default: int64(30),
		},
	)
	if err := settingsStore.Set("output.format", "table"); err != nil {
		log.Fatal(err)
	}
	cfg, err := settingsStore.Read()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Configurações achatadas:", vault.Flatten(cfg))
}
```

---

## Exemplo Completo: Serviço HTTP com Credenciais do Vault + Teste Offline

```go
package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/promovaweb/go-sdk/core/vault"
)

func StatusHandler(store *vault.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Status() nunca expõe valores secretos, apenas metadados e nomes.
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(store.Status())
	}
}

func TestVaultOfflineAndRotation(t *testing.T) {
	// Isola o cofre em t.TempDir() para testes 100% offline e determinísticos.
	paths, err := vault.NewPaths("demo-cli", vault.WithBaseDir(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	store := vault.NewStore(paths)

	if err := store.SetForProfile("staging", "api_key", "key_staging_123456"); err != nil {
		t.Fatal(err)
	}

	// Rotaciona a master key gerando uma nova chave em disco com rollback seguro.
	res, err := store.RotateMasterKey(false)
	if err != nil || !res.Rotated {
		t.Fatalf("falha na rotação: res=%+v err=%v", res, err)
	}

	// Verifica que a credencial continua legível após rotação.
	got, err := store.GetForProfile("staging", "api_key")
	if err != nil || got != "key_staging_123456" {
		t.Fatalf("esperava key_staging_123456, obteve %q (err=%v)", got, err)
	}

	// Testa o endpoint HTTP de status sem vazar segredos.
	req := httptest.NewRequest(http.MethodGet, "/vault/status", nil)
	rec := httptest.NewRecorder()
	StatusHandler(store).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("esperava 200, obteve %d", rec.Code)
	}
}
```

---

## Referência da API

### Constantes Exportadas

#### Chave e Cofre

- **`KeySize`** (`int` untyped, valor `32`): Tamanho obrigatório em bytes da chave AES-256.
- **`ReservedPrefix`** (`string` untyped, valor `"@"`): Prefixo de entradas internas do cofre, ocultas em `List()`/`ListProfiles()` e preservadas em `Clear()`.

#### Origem da Chave Mestra (`MasterKeySource`)

- **`MasterKeyEnv`** (`MasterKeySource`, valor `"env"`): Chave mestra fornecida via variável de ambiente (`<PREFIX>_MASTER_KEY`).
- **`MasterKeyFile`** (`MasterKeySource`, valor `"file"`): Chave mestra armazenada em `master.key` no disco.
- **`MasterKeyNone`** (`MasterKeySource`, valor `"none"`): Nenhuma chave mestra disponível no momento.

#### Tipos de Configuração (`SettingType`)

- **`SettingString`** (`SettingType`, valor `"string"`): Tipo de configuração texto.
- **`SettingNumber`** (`SettingType`, valor `"number"`): Tipo de configuração numérico (inteiros ou floats).
- **`SettingBoolean`** (`SettingType`, valor `"boolean"`): Tipo de configuração booleano.
- **`SettingEnum`** (`SettingType`, valor `"enum"`): Tipo de configuração restrito à lista `Values`.

---

### Tipos Exportados

#### Criptografia e Cofre

- **`EncryptedEnvelope`**: Envelope JSON serializado em `credentials.json` (versão `1`, algoritmo `"aes-256-gcm"`, campos `IV`, `Tag` e `Data` em Base64).
  - **Campos:** `Version int` (`json:"version"`), `Algorithm string` (`json:"algorithm"`), `IV string` (`json:"iv"`), `Tag string` (`json:"tag"`), `Data string` (`json:"data"`).
- **`MasterKeySource`** (`type MasterKeySource string`): Origem da chave mestra ativa (`MasterKeyEnv`, `MasterKeyFile` ou `MasterKeyNone`).
- **`Data`** (`type Data map[string]string`): Mapa de identificadores de credenciais para valores secretos dentro do cofre.
- **`StatusInfo`**: Resumo não sensível do estado do cofre retornado por `Store.Status()`.
  - **Campos:** `File string` (`json:"file"`), `Exists bool` (`json:"exists"`), `MasterKeySource MasterKeySource` (`json:"masterKeySource"`), `Count int` (`json:"count"`), `Names []string` (`json:"names"`).
- **`RotateResult`**: Resultado de `Store.RotateMasterKey(fromEnv)`.
  - **Campos:** `Rotated bool` (`json:"rotated"`), `Source string` (`json:"source"`).
- **`Store`** *(campos privados)*: Gerenciador do cofre `credentials.json` criptografado em disco.

#### Caminhos (`Paths`)

- **`Paths`** *(campos privados)*: Resolvedor de caminhos de `settings.toml`, `settings.json`, `credentials.json` e `master.key`.
- **`PathOption`** (`type PathOption func(*Paths)`): Opção funcional para configurar `NewPaths`.

#### Configurações (`Settings`)

- **`SettingType`** (`type SettingType string`): Tipo esperado de uma chave no schema (`SettingString`, `SettingNumber`, `SettingBoolean`, `SettingEnum`).
- **`SettingDefinition`**: Definição de schema de uma chave em `settings.toml`.
  - **Campos:** `Key string` (`json:"key"`), `Type SettingType` (`json:"type"`), `Default any` (`json:"default"`), `Description string` (`json:"description,omitempty"`), `Values []string` (`json:"values,omitempty"`).
- **`Settings`** (`type Settings map[string]any`): Árvore aninhada de configurações persistida em `settings.toml`.
- **`FlatEntry`**: Par chave/valor em *dot-notation* retornado por `Flatten`.
  - **Campos:** `Key string`, `Value any`.
- **`SettingsStore`** *(campos privados)*: Gerenciador de leitura, validação, migração e escrita atômica de `settings.toml`.

---

### Funções, Métodos e Opções Exportadas

#### Criptografia (`crypto.go`)

- **`GenerateKey() ([]byte, error)`**
  - **Parâmetros:** nenhum | **Retorno:** `([]byte, error)`
  - **Descrição:** Gera uma chave AES-256 aleatória de 32 bytes usando `crypto/rand`.
- **`ParseHexKey(hexKey string) ([]byte, error)`**
  - **Parâmetros:** `hexKey string` | **Retorno:** `([]byte, error)`
  - **Descrição:** Valida e decodifica uma chave hexadecimal de 64 caracteres (32 bytes).
- **`DeriveKey(secret, salt []byte, info string) ([]byte, error)`**
  - **Parâmetros:** `secret []byte`, `salt []byte`, `info string` | **Retorno:** `([]byte, error)`
  - **Descrição:** Deriva uma chave AES-256 de 32 bytes via HKDF-SHA256.
- **`Encrypt(plaintext string, key []byte) (EncryptedEnvelope, error)`**
  - **Parâmetros:** `plaintext string`, `key []byte` | **Retorno:** `(EncryptedEnvelope, error)`
  - **Descrição:** Criptografa `plaintext` com AES-256-GCM e IV aleatório de 12 bytes.
- **`Decrypt(envelope EncryptedEnvelope, key []byte) (string, error)`**
  - **Parâmetros:** `envelope EncryptedEnvelope`, `key []byte` | **Retorno:** `(string, error)`
  - **Descrição:** Valida o envelope e descriptografa com AES-256-GCM.
- **`IsValidEnvelope(v map[string]any) bool`**
  - **Parâmetros:** `v map[string]any` | **Retorno:** `bool`
  - **Descrição:** Verifica se um mapa JSON decodificado possui a estrutura válida do envelope v1 (`aes-256-gcm`, `iv`, `tag`, `data`).
- **`Mask(value string) string`**
  - **Parâmetros:** `value string` | **Retorno:** `string`
  - **Descrição:** Mascara segredos para logs/UI: valores com `<= 8` runes viram `*`; maiores preservam 4 runes iniciais e 2 finais (com até 12 `*` no meio).

#### Caminhos (`paths.go`)

<details>
<summary>Ver todas as 14 funções, opções e métodos de <code>Paths</code></summary>

- **`NewPaths(appName string, opts ...PathOption) (*Paths, error)`**
  - **Parâmetros:** `appName string`, `opts ...PathOption` | **Retorno:** `(*Paths, error)`
  - **Descrição:** Cria um `*Paths` validando `appName` (`[a-zA-Z0-9._-]`, 1..64 chars, sem `..`).
- **`WithEnvPrefix(prefix string) PathOption`**
  - **Parâmetros:** `prefix string` | **Retorno:** `PathOption`
  - **Descrição:** Sobrescreve o prefixo das variáveis de ambiente (padrão: `appName` normalizado em maiúsculas).
- **`WithBaseDir(dir string) PathOption`**
  - **Parâmetros:** `dir string` | **Retorno:** `PathOption`
  - **Descrição:** Fixa explicitamente o diretório base (maior prioridade).
- **`WithXDG(enabled bool) PathOption`**
  - **Parâmetros:** `enabled bool` | **Retorno:** `PathOption`
  - **Descrição:** Habilita resolução XDG (`$XDG_CONFIG_HOME/<app>` ou `~/.config/<app>`).
- **`(p *Paths) AppName() string`**
  - **Parâmetros:** nenhum | **Retorno:** `string`
  - **Descrição:** Retorna o nome da aplicação.
- **`(p *Paths) EnvPrefix() string`**
  - **Parâmetros:** nenhum | **Retorno:** `string`
  - **Descrição:** Retorna o prefixo de variáveis de ambiente.
- **`(p *Paths) HomeEnvVar() string`**
  - **Parâmetros:** nenhum | **Retorno:** `string`
  - **Descrição:** Retorna `<PREFIX>_HOME`.
- **`(p *Paths) MasterKeyEnvVar() string`**
  - **Parâmetros:** nenhum | **Retorno:** `string`
  - **Descrição:** Retorna `<PREFIX>_MASTER_KEY`.
- **`(p *Paths) BaseDir() string`**
  - **Parâmetros:** nenhum | **Retorno:** `string`
  - **Descrição:** Resolve o diretório raiz seguindo a precedência: `WithBaseDir` > `$<PREFIX>_HOME` > XDG > `~/.<app>`.
- **`(p *Paths) SettingsPath() string`**
  - **Parâmetros:** nenhum | **Retorno:** `string`
  - **Descrição:** Caminho de `settings.toml`.
- **`(p *Paths) LegacySettingsPath() string`**
  - **Parâmetros:** nenhum | **Retorno:** `string`
  - **Descrição:** Caminho de `settings.json` legado.
- **`(p *Paths) CredentialsPath() string`**
  - **Parâmetros:** nenhum | **Retorno:** `string`
  - **Descrição:** Caminho de `credentials.json`.
- **`(p *Paths) MasterKeyPath() string`**
  - **Parâmetros:** nenhum | **Retorno:** `string`
  - **Descrição:** Caminho de `master.key`.
- **`(p *Paths) EnsureBaseDir() (string, error)`**
  - **Parâmetros:** nenhum | **Retorno:** `(string, error)`
  - **Descrição:** Cria o diretório base (se não existir) e garante permissão `0700`.

</details>

#### Cofre (`store.go`)

<details>
<summary>Ver todas as 25 funções e métodos de <code>Store</code></summary>

- **`NewStore(paths *Paths) *Store`**
  - **Parâmetros:** `paths *Paths` | **Retorno:** `*Store`
  - **Descrição:** Cria um `*Store` vinculado a `paths`.
- **`IsReserved(name string) bool`**
  - **Parâmetros:** `name string` | **Retorno:** `bool`
  - **Descrição:** Informa se `name` começa com `ReservedPrefix` (`"@"`).
- **`ValidateName(name string) (string, error)`**
  - **Parâmetros:** `name string` | **Retorno:** `(string, error)`
  - **Descrição:** Normaliza (`TrimSpace` + `ToLower`) e valida contra `^[a-z0-9][a-z0-9_.-]{0,63}$`.
- **`ProfileKey(profile, name string) (string, error)`**
  - **Parâmetros:** `profile string`, `name string` | **Retorno:** `(string, error)`
  - **Descrição:** Valida `profile` e `name` e retorna `"<profile>:<name>"`.
- **`(s *Store) Paths() *Paths`**
  - **Parâmetros:** nenhum | **Retorno:** `*Paths`
  - **Descrição:** Retorna o `*Paths` associado.
- **`(s *Store) MasterKeySource() MasterKeySource`**
  - **Parâmetros:** nenhum | **Retorno:** `MasterKeySource`
  - **Descrição:** Informa a origem da chave mestra (`env`, `file` ou `none`) sem criar arquivos.
- **`(s *Store) KeyFromEnv() ([]byte, error)`**
  - **Parâmetros:** nenhum | **Retorno:** `([]byte, error)`
  - **Descrição:** Lê e valida `<PREFIX>_MASTER_KEY` sem fallback para disco; retorna `(nil, nil)` se não definida.
- **`(s *Store) MasterKey(createIfMissing, ignoreEnvironment bool) ([]byte, error)`**
  - **Parâmetros:** `createIfMissing bool`, `ignoreEnvironment bool` | **Retorno:** `([]byte, error)`
  - **Descrição:** Obtém a chave mestra ativa de 32 bytes; se `createIfMissing`, gera `master.key` (`0600`) quando ausente.
- **`(s *Store) WithLock(fn func() error) error`**
  - **Parâmetros:** `fn func() error` | **Retorno:** `error`
  - **Descrição:** Executa `fn` sob lock exclusivo (`credentials.json.lock`, timeout 5s, limpeza de lock obsoleto após 15s).
- **`(s *Store) Read(keyOverride ...[]byte) (Data, error)`**
  - **Parâmetros:** `keyOverride ...[]byte` | **Retorno:** `(Data, error)`
  - **Descrição:** Lê e descriptografa `credentials.json`; arquivo ausente retorna `Data{}` vazio.
- **`(s *Store) Write(data Data) (string, error)`**
  - **Parâmetros:** `data Data` | **Retorno:** `(string, error)`
  - **Descrição:** Criptografa e grava `credentials.json` atomicamente (`0600`), gerando `master.key` se necessário.
- **`(s *Store) Update(mutator func(data Data) (bool, error)) error`**
  - **Parâmetros:** `mutator func(data Data) (bool, error)` | **Retorno:** `error`
  - **Descrição:** Lê, aplica `mutator` e grava sob `WithLock`; não grava se `mutator` retornar `(false, nil)`.
- **`(s *Store) Set(name, value string) error`**
  - **Parâmetros:** `name string`, `value string` | **Retorno:** `error`
  - **Descrição:** Salva ou substitui uma credencial plana (valor não vazio).
- **`(s *Store) Get(name string) (string, error)`**
  - **Parâmetros:** `name string` | **Retorno:** `(string, error)`
  - **Descrição:** Recupera uma credencial plana ou retorna `ErrNotFound`.
- **`(s *Store) Remove(name string) (bool, error)`**
  - **Parâmetros:** `name string` | **Retorno:** `(bool, error)`
  - **Descrição:** Remove uma credencial plana e informa se ela existia.
- **`(s *Store) SetForProfile(profile, name, value string) error`**
  - **Parâmetros:** `profile string`, `name string`, `value string` | **Retorno:** `error`
  - **Descrição:** Salva ou substitui credencial sob `<profile>:<name>`.
- **`(s *Store) GetForProfile(profile, name string) (string, error)`**
  - **Parâmetros:** `profile string`, `name string` | **Retorno:** `(string, error)`
  - **Descrição:** Recupera credencial de um perfil ou retorna `ErrNotFound`.
- **`(s *Store) RemoveForProfile(profile, name string) (bool, error)`**
  - **Parâmetros:** `profile string`, `name string` | **Retorno:** `(bool, error)`
  - **Descrição:** Remove credencial de um perfil e informa se existia.
- **`(s *Store) ListForProfile(profile string) ([]string, error)`**
  - **Parâmetros:** `profile string` | **Retorno:** `([]string, error)`
  - **Descrição:** Lista nomes ordenados das credenciais de `profile`.
- **`(s *Store) ListProfiles() ([]string, error)`**
  - **Parâmetros:** nenhum | **Retorno:** `([]string, error)`
  - **Descrição:** Lista nomes distintos e ordenados de perfis presentes no cofre (ignora `@`).
- **`(s *Store) RemoveProfile(profile string) (int, error)`**
  - **Parâmetros:** `profile string` | **Retorno:** `(int, error)`
  - **Descrição:** Remove todas as credenciais de `profile` e retorna a quantidade removida.
- **`(s *Store) List() ([]string, error)`**
  - **Parâmetros:** nenhum | **Retorno:** `([]string, error)`
  - **Descrição:** Lista todas as credenciais não reservadas em ordem alfabética.
- **`(s *Store) Clear() (bool, error)`**
  - **Parâmetros:** nenhum | **Retorno:** `(bool, error)`
  - **Descrição:** Remove todas as credenciais do usuário preservando entradas `@` (ou remove `credentials.json` se não houver `@`). Mantém `master.key`.
- **`(s *Store) Status() StatusInfo`**
  - **Parâmetros:** nenhum | **Retorno:** `StatusInfo`
  - **Descrição:** Retorna resumo não sensível do cofre.
- **`(s *Store) RotateMasterKey(fromEnv bool) (RotateResult, error)`**
  - **Parâmetros:** `fromEnv bool` | **Retorno:** `(RotateResult, error)`
  - **Descrição:** Re-criptografa o cofre com nova chave (gerada ou de `<PREFIX>_MASTER_KEY` quando `fromEnv=true`), atualizando `master.key` e `credentials.json` com rollback em falha.

</details>

#### Configurações TOML (`settings.go`)

<details>
<summary>Ver todas as 16 funções e métodos de <code>SettingsStore</code> e utilitários TOML</summary>

- **`NewSettingsStore(paths *Paths, schema ...SettingDefinition) *SettingsStore`**
  - **Parâmetros:** `paths *Paths`, `schema ...SettingDefinition` | **Retorno:** `*SettingsStore`
  - **Descrição:** Cria um `*SettingsStore` com cópia defensiva do schema.
- **`(s *SettingsStore) Schema() []SettingDefinition`**
  - **Parâmetros:** nenhum | **Retorno:** `[]SettingDefinition`
  - **Descrição:** Retorna cópia defensiva das definições do schema.
- **`(s *SettingsStore) DefinitionOf(key string) (SettingDefinition, bool)`**
  - **Parâmetros:** `key string` | **Retorno:** `(SettingDefinition, bool)`
  - **Descrição:** Busca a definição de uma chave no schema.
- **`(s *SettingsStore) Defaults() Settings`**
  - **Parâmetros:** nenhum | **Retorno:** `Settings`
  - **Descrição:** Constrói um `Settings` populado com todos os valores padrão do schema.
- **`(s *SettingsStore) Validate(settings Settings) error`**
  - **Parâmetros:** `settings Settings` | **Retorno:** `error`
  - **Descrição:** Valida chaves presentes no schema; chaves desconhecidas são preservadas sem erro.
- **`(s *SettingsStore) ConvertValue(key, text string) (any, error)`**
  - **Parâmetros:** `key string`, `text string` | **Retorno:** `(any, error)`
  - **Descrição:** Converte `text` conforme o tipo no schema (`boolean`, `number`, `enum`, `string`).
- **`(s *SettingsStore) MigrateLegacy() (Settings, error)`**
  - **Parâmetros:** nenhum | **Retorno:** `(Settings, error)`
  - **Descrição:** Migra `settings.json` para `settings.toml` e renomeia o legado para `settings.json.bak`.
- **`(s *SettingsStore) Read() (Settings, error)`**
  - **Parâmetros:** nenhum | **Retorno:** `(Settings, error)`
  - **Descrição:** Executa `MigrateLegacy()`, lê `settings.toml`, mescla com `Defaults()` e valida.
- **`(s *SettingsStore) Write(settings Settings) (string, error)`**
  - **Parâmetros:** `settings Settings` | **Retorno:** `(string, error)`
  - **Descrição:** Valida e grava `settings.toml` atomicamente com permissão `0600`.
- **`(s *SettingsStore) Set(key, textValue string) error`**
  - **Parâmetros:** `key string`, `textValue string` | **Retorno:** `error`
  - **Descrição:** Converte `textValue`, atualiza `key` e persiste atomicamente em `settings.toml`.
- **`ParseTOML(raw string) (Settings, error)`**
  - **Parâmetros:** `raw string` | **Retorno:** `(Settings, error)`
  - **Descrição:** Decodifica texto TOML em `Settings`.
- **`StringifyTOML(settings Settings) (string, error)`**
  - **Parâmetros:** `settings Settings` | **Retorno:** `(string, error)`
  - **Descrição:** Codifica `Settings` em texto TOML terminado com `\n`.
- **`GetPath(object Settings, key string) (any, bool)`**
  - **Parâmetros:** `object Settings`, `key string` | **Retorno:** `(any, bool)`
  - **Descrição:** Lê valor por *dot-notation* (ex.: `"http.timeout"`).
- **`SetPath(object Settings, key string, value any)`**
  - **Parâmetros:** `object Settings`, `key string`, `value any` | **Retorno:** nenhum
  - **Descrição:** Define valor por *dot-notation*, criando mapas intermediários se necessário.
- **`RemovePath(object Settings, key string) bool`**
  - **Parâmetros:** `object Settings`, `key string` | **Retorno:** `bool`
  - **Descrição:** Remove chave por *dot-notation* e informa se existia.
- **`Flatten(object Settings) []FlatEntry`**
  - **Parâmetros:** `object Settings` | **Retorno:** `[]FlatEntry`
  - **Descrição:** Achata `Settings` em lista ordenada de pares `FlatEntry`.

</details>

---

## Erros Sentinela e Segurança (Fail-Closed)

- **`ErrInvalidAppName`** (`"vault: invalid application name"`): `appName` vazio, `> 64` chars, `"."`, `".."`, contém `".."` ou caractere fora de `[a-zA-Z0-9._-]`.
- **`ErrInvalidName`** (`"vault: invalid credential name"`): Nome de credencial ou perfil não casa com `^[a-z0-9][a-z0-9_.-]{0,63}$`.
- **`ErrEmptyValue`** (`"vault: credential value cannot be empty"`): Tentativa de salvar valor vazio em `Set` ou `SetForProfile`.
- **`ErrNotFound`** (`"vault: credential not found"`): Credencial ausente em `Get` ou `GetForProfile`.
- **`ErrMissingMasterKey`** (`"vault: master key not found"`): Nenhuma chave mestra disponível (env ou disco) quando `createIfMissing=false`, ou `<PREFIX>_MASTER_KEY` ausente em `RotateMasterKey(true)`.
- **`ErrInvalidMasterKey`** (`"vault: invalid master key"`): Chave hexadecimal fora do padrão de 64 chars hex, tamanho diferente de 32 bytes ou `secret` vazio em `DeriveKey`.
- **`ErrDecryptionFailed`** (`"vault: decryption failed"`): Chave mestra incorreta, ciphertext/IV/tag adulterados ou payload descriptografado não é um objeto JSON de strings.
- **`ErrInvalidEnvelope`** (`"vault: invalid encrypted envelope"`): `credentials.json` não é JSON válido, versão diferente de `1`, algoritmo diferente de `"aes-256-gcm"` ou campos ausentes.
- **`ErrVaultLocked`** (`"vault: locked by another process"`): Lock exclusivo `credentials.json.lock` não obtido dentro do timeout de 5 segundos.
- **`ErrVaultNotFound`** (`"vault: credentials file not found"`): `credentials.json` não existe quando obrigatório (ex.: `RotateMasterKey`).
- **`ErrRollbackFailed`** (`"vault: key rotation rollback failed"`): Falha na rotação de chave seguida de falha ao restaurar `master.key`; arquivos de recuperação ficam retidos no diretório `.rotate-*`.
- **`ErrInvalidSettings`** (`"vault: invalid settings"`): `settings.toml` ou `settings.json` inválido, ou valor incompatível com o tipo/enum definido no schema.

### Garantias de Segurança

- **Permissões restritas:** diretório base criado com `0700`; `master.key`, `credentials.json`, `credentials.json.lock` e `settings.toml` gravados com `0600`.
- **Escritas atômicas:** gravação em arquivo temporário no mesmo diretório seguida de `chmod 0600` e `os.Rename`, evitando arquivos truncados ou corrompidos.
- **Rotação transacional:** `RotateMasterKey` prepara os novos arquivos em diretório temporário `.rotate-*` (`0700`) com backup da chave anterior e executa rollback automático se a troca de `credentials.json` falhar.

---

## Licença

Consulte o arquivo `LICENSE` na raiz do repositório.

