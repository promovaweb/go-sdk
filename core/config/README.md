# `config`: Configuração em Camadas com Overrides por Tenant

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/config.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/core/config)

O pacote `config` oferece carregamento unificado de configurações em camadas com precedência determinística, validação de chaves obrigatórias no boot, leitores tipados, redação automática de segredos e overrides dinâmicos por tenant em memória ou banco SQL.

Construído com a biblioteca padrão do Go (`go 1.27`) e integração nativa com `github.com/promovaweb/go-sdk/core/tenant`, sem dependências externas adicionais.

---

## Ordem de Precedência

As camadas são avaliadas em ordem crescente de prioridade (a camada seguinte sobrescreve a anterior):

1. **Defaults do schema (`KeySpec.Default`)**: valores padrão declarados no código.
2. **Arquivo `.env` (`ParseDotEnv`, `WithDotEnv`, `WithDotEnvFile`, `WithOptionalDotEnvFile`)**: suporte a comentários `#`, aspas simples e duplas, prefixo `export KEY=VAL` e espaços.
3. **Variáveis de ambiente (`os.Environ()` ou `WithEnvMap`)**: variáveis do processo ou mapa injetável para testes offline isolados.
4. **Overrides dinâmicos por tenant (`Store`)**: valores persistidos por `tenantID` (via `MemoryStore` ou `SQLStore` sobre `*sql.DB`), resolvidos automaticamente quando o contexto carrega um tenant válido via `tenant.FromContext`.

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

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/core/config
```

- **Módulo:** `github.com/promovaweb/go-sdk/core/config`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `github.com/promovaweb/go-sdk/core/tenant` e biblioteca padrão do Go.

---

## Exemplo Completo: `.env`, Env, Banco por Tenant e `Snapshot`

```go
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strings"

	"github.com/promovaweb/go-sdk/core/config"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	ctx := context.Background()

	// Em produção, abra seu *sql.DB (SQLite, PostgreSQL, MySQL).
	// Aqui usamos MemoryStore para execução imediata; para SQL use config.NewSQLStore(db, "").
	var db *sql.DB
	var store config.Store = config.NewMemoryStore()
	if db != nil {
		sqlStore, err := config.NewSQLStore(db, "")
		if err != nil {
			log.Fatal(err)
		}
		if err := sqlStore.EnsureSchema(ctx); err != nil {
			log.Fatal(err)
		}
		store = sqlStore
	}

	// Override dinâmico exclusivo do tenant "acme"
	if err := store.Set(ctx, "acme", "RATE_LIMIT", "500"); err != nil {
		log.Fatal(err)
	}

	dotEnv := strings.NewReader(`
# Configurações locais
export APP_PORT=8080
RATE_LIMIT=120
ALLOWED_ORIGINS="https://app.acme.com, https://admin.acme.com"
`)

	cfg, err := config.New(
		config.WithSchema(
			config.KeySpec{Key: "APP_PORT", Default: "3000", Description: "Porta HTTP"},
			config.KeySpec{Key: "RATE_LIMIT", Default: "60", Description: "Requisições por minuto"},
			config.KeySpec{Key: "REQUEST_TIMEOUT", Default: "5s", Description: "Timeout padrão"},
			config.KeySpec{Key: "API_SECRET", Required: true, Secret: true, Description: "Chave secreta"},
		),
		config.WithDotEnv(dotEnv),
		config.WithEnvMap(map[string]string{
			"API_SECRET": "sk_live_super_secret",
		}),
		config.WithStore(store),
	)
	if err != nil {
		log.Fatal(err)
	}

	// Falha no boot se qualquer chave Required estiver ausente.
	if err := cfg.Validate(ctx); err != nil {
		log.Fatal(err)
	}

	ctxAcme := tenant.MustWithTenant(ctx, "acme")

	port, _ := cfg.Int(ctxAcme, "APP_PORT")
	rateLimit, _ := cfg.Int(ctxAcme, "RATE_LIMIT")
	timeout, _ := cfg.Duration(ctxAcme, "REQUEST_TIMEOUT")
	origins, _ := cfg.Slice(ctxAcme, "ALLOWED_ORIGINS")

	fmt.Printf("Port=%d RateLimit=%d Timeout=%s Origins=%v\n", port, rateLimit, timeout, origins)

	// Snapshot mascara automaticamente todas as chaves Secret: true como "[REDACTED]".
	snap, err := cfg.Snapshot(ctxAcme)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Snapshot API_SECRET=%s\n", snap["API_SECRET"])
}
```

---

## Referência da API

### Tipos e Constantes

- **`RedactedValue`**: constante `"[REDACTED]"` usada em `Snapshot` para chaves marcadas como `Secret: true`.
- **`DefaultTableName`**: nome padrão da tabela SQL (`"config_overrides"`).
- **`KeySpec`**: define metadados de uma chave (`Key`, `Default`, `Required`, `Secret`, `Description`).
- **`Option`**: função de configuração passada para `New` ou `NewLoader`.
- **`Loader`**: construtor de camadas com `NewLoader(opts ...Option)` e `Load() (*Config, error)`.
- **`Config`**: resolvedor de configurações em camadas seguro para uso concorrente.
- **`Store`**: interface de persistência por tenant com `Get`, `Set`, `Delete` e `List`.
- **`MemoryStore`**: implementação em memória de `Store` com `sync.RWMutex`.
- **`SQLStore`**: implementação SQL de `Store` sobre `*sql.DB` com `EnsureSchema(ctx)`.

### Opções de Carregamento

- **`WithSchema(specs ...KeySpec)`**: registra especificações de chaves, defaults, obrigatoriedade e sigilo.
- **`WithDotEnv(r io.Reader)`**: carrega pares chave-valor de um stream `.env`.
- **`WithDotEnvFile(path string)`**: carrega um arquivo `.env` obrigatório (retorna erro se ausente).
- **`WithOptionalDotEnvFile(path string)`**: carrega um arquivo `.env` ignorando `os.ErrNotExist`.
- **`WithEnvMap(env map[string]string)`**: injeta mapa de ambiente no lugar de `os.Environ()` para testes isolados.
- **`WithStore(store Store)`**: conecta um `Store` de overrides dinâmicos por tenant.

### Funções e Métodos Principais

- **`ParseDotEnv(r io.Reader) (map[string]string, error)`**: faz parsing de formato `.env` com comentários, aspas simples/duplas, `export` e espaços.
- **`New(opts ...Option) (*Config, error)`**: cria o `Loader` e executa `Load()`.
- **`(*Config) Validate(ctx context.Context) error`**: valida todas as chaves `Required: true` e retorna `ErrMissingRequired` se alguma faltar.
- **`(*Config) Lookup(ctx context.Context, key string) (string, bool, error)`**: resolve o valor bruto respeitando toda a precedência.
- **`(*Config) String(ctx context.Context, key string) (string, error)`**: retorna o valor como `string` ou `ErrKeyNotFound`.
- **`(*Config) Int(ctx context.Context, key string) (int, error)`**: converte o valor para `int` ou retorna `ErrInvalidValue`.
- **`(*Config) Bool(ctx context.Context, key string) (bool, error)`**: converte o valor para `bool` ou retorna `ErrInvalidValue`.
- **`(*Config) Duration(ctx context.Context, key string) (time.Duration, error)`**: converte o valor com `time.ParseDuration`.
- **`(*Config) Slice(ctx context.Context, key string) ([]string, error)`**: separa por vírgula, remove espaços e ignora itens vazios.
- **`(*Config) Snapshot(ctx context.Context) (map[string]string, error)`**: retorna todas as chaves efetivas com segredos mascarados em `"[REDACTED]"`.
- **`NewMemoryStore() *MemoryStore`**: cria um store em memória isolado por tenant.
- **`NewSQLStore(db *sql.DB, tableName string) (*SQLStore, error)`**: cria um store SQL validando o nome da tabela.

### Erros Sentinela

- **`ErrMissingRequired`**: uma ou mais chaves `Required: true` não possuem valor.
- **`ErrKeyNotFound`**: chave não encontrada em nenhuma camada.
- **`ErrInvalidKey`**: nome de chave vazio ou inválido.
- **`ErrInvalidValue`**: falha ao converter o valor para o tipo solicitado (`Int`, `Bool`, `Duration`).
- **`ErrInvalidDotEnv`**: erro de sintaxe ao ler um arquivo ou stream `.env`.

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

