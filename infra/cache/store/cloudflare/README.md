# `cache/store/cloudflare`: Driver Cloudflare Workers KV para `cache.Store`

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/cache/store/cloudflare.svg)](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/cache/store/cloudflare)

O submódulo `cache/store/cloudflare` implementa a interface `cache.Store` sobre a **Cloudflare Workers KV REST API** utilizando **exclusivamente a biblioteca padrão do Go** além de `github.com/promovaweb/go-sdk/infra/cache` (zero dependências externas).

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/cache/store/cloudflare
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/cache/store/cloudflare`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** apenas `github.com/promovaweb/go-sdk/infra/cache` e biblioteca padrão do Go.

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

## Uso Básico (`cloudflare.Store` + `cache.Remember[T]`)

```go
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/promovaweb/go-sdk/infra/cache"
	"github.com/promovaweb/go-sdk/infra/cache/store/cloudflare"
)

type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func main() {
	ctx := context.Background()

	store, err := cloudflare.New(
		cloudflare.Config{
			AccountID:   os.Getenv("CF_ACCOUNT_ID"),
			NamespaceID: os.Getenv("CF_KV_NAMESPACE_ID"),
			APIToken:    os.Getenv("CF_API_TOKEN"),
		},
		cloudflare.WithKeyPrefix("app:"),
	)
	if err != nil {
		panic(err)
	}

	user, err := cache.Remember(ctx, store, "user:42", 5*time.Minute, func(ctx context.Context) (User, error) {
		return User{ID: "42", Name: "Ana Silva"}, nil
	})
	if err != nil {
		panic(err)
	}

	fmt.Printf("Usuário: %s (%s)\n", user.Name, user.ID)
}
```

---

## Referência da API

### Configuração e Opções

- **`Config`**: estrutura de conexão com os campos `AccountID`, `NamespaceID`, `APIToken` (redigido automaticamente em erros), `BaseURL` (padrão `https://api.cloudflare.com/client/v4`), `KeyPrefix` (opcional) e `HTTPClient` (`*http.Client` opcional).
- **`New(cfg Config, opts ...Option) (*Store, error)`**: valida as credenciais obrigatórias e retorna um `*Store` pronto para uso concorrente.
- **`WithHTTPClient(client *http.Client)`**: injeta um `*http.Client` customizado.
- **`WithBaseURL(baseURL string)`**: sobrescreve a URL base da API (útil para proxies ou testes locais com `httptest`).
- **`WithKeyPrefix(prefix string)`**: define um prefixo aplicado automaticamente a todas as chaves e ao escopo de `Clear`.

### Operações de `cache.Store`

- **`Get(ctx, key)`**: lê a chave via `GET .../values/{key}`; retorna `cache.ErrNotFound` em HTTP `404` e `cache.ErrInvalidKey` para chaves vazias.
- **`Set(ctx, key, value, ttl)`**: grava via `PUT .../values/{key}`; quando `ttl > 0`, envia `?expiration_ttl=<segundos>` arredondado para cima com mínimo de `60` segundos (limite da Cloudflare Workers KV).
- **`Delete(ctx, key)`**: remove a chave via `DELETE .../values/{key}`; HTTP `404` é tratado de forma idempotente (`nil`).
- **`Has(ctx, key)`**: verifica a existência da chave via `Get`, retornando `false, nil` quando ausente.
- **`Clear(ctx)`**: lista as chaves paginadas via `GET .../keys` (respeitando `KeyPrefix` quando definido) e remove em lote via `POST .../bulk/delete`.

### Erros

- **`ErrMissingAccountID`**, **`ErrMissingNamespaceID`**, **`ErrMissingAPIToken`**: retornados por `New` quando campos obrigatórios estão vazios.
- **`*APIError`**: encapsula falhas HTTP e envelopes de erro da Cloudflare (`StatusCode`, `Method`, `Endpoint`, `Message`, `Codes`) com redação automática de qualquer ocorrência de `APIToken` para `[REDACTED]`.

---

## Arquitetura e Segurança

- **Isolamento de `go.mod`:** `infra/cache/store/cloudflare` possui dependências isoladas para que o módulo principal permaneça enxuto.
- **Credenciais e transporte:** segredos e tokens devem ser fornecidos via variáveis de ambiente ou `core/vault`, nunca versionados em código.
- **Erros e timeouts:** chamadas externas respeitam `context.Context` e clientes HTTP injetáveis para timeouts previsíveis e testes offline com `httptest.NewServer`.
- **Conformidade de contrato:** Driver Cloudflare Workers KV para `infra/cache`, intercambiável com implementações em memória nos testes unitários.

---

## Símbolos Exportados (Extraídos do Código)

- `type Config struct`
- `type Option func(*Config)`
- `func WithHTTPClient(client *http.Client) Option`
- `func WithBaseURL(baseURL string) Option`
- `func WithKeyPrefix(prefix string) Option`
- `type APIError struct`
- `func (e *APIError) Error() string`
- `type Store struct`
- `func New(cfg Config, opts ...Option) (*Store, error)`
- `func (s *Store) Get(ctx context.Context, key string) ([]byte, error)`
- `func (s *Store) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error`
- `func (s *Store) Delete(ctx context.Context, key string) error`
- `func (s *Store) Has(ctx context.Context, key string) (bool, error)`
- `func (s *Store) Clear(ctx context.Context) error`

---

## Migrations SQL

Este submódulo não possui `Migrations() fs.FS`.

---

## Testes Offline

```bash
cd infra/cache/store/cloudflare && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---


---

## Guia de Integração e Boas Práticas

O módulo `infra/cache/store/cloudflare` (`github.com/promovaweb/go-sdk/infra/cache/store/cloudflare`) segue os padrões do Promovaweb Go SDK para facilitar adoção incremental, testes offline e baixo acoplamento entre camadas.

### Operação em Produção

- **Propagação de contexto:** passe sempre um `context.Context` com timeout ou cancelamento explícito nas chamadas de I/O, rede ou subprocessos.
- **Isolamento de credenciais:** carregue tokens, chaves e DSNs de variáveis de ambiente ou cofre de segredos; nunca versione credenciais no repositório.
- **Validação na inicialização:** valide configurações e dependências logo no bootstrap da aplicação para falhar rápido antes de aceitar tráfego.
- **Observabilidade:** registre erros com `fmt.Errorf("...: %w", err)` preservando erros sentinela para checagens com `errors.Is` e `errors.As`.
- **Testes determinísticos:** execute `go vet ./...` e `go test -race ./...` em CI sem depender de serviços externos.

### Resumo de Símbolos Exportados (Extraído do Código)

- **Tipos e interfaces:** `Config`, `Option`, `APIError`, `Store`.
- **Opções `With*`:** `WithHTTPClient`, `WithBaseURL`, `WithKeyPrefix`.
- **Construtores e funções:** `New`.
- **Métodos principais:** `Error`, `Get`, `Set`, `Delete`, `Has`, `Clear`.

### Checklist de Adoção

1. Adicione o módulo com `go get github.com/promovaweb/go-sdk/infra/cache/store/cloudflare`.
2. Defina limites de timeout e retry compatíveis com o SLA do serviço consumidor.
3. Confirme que não há migrations SQL pendentes para este módulo.
4. Cubra o caminho feliz e o tratamento de erros com testes offline usando `GOWORK=off go test -race ./...`.

### Comandos Úteis de Verificação

```bash
cd infra/cache/store/cloudflare && GOWORK=off go vet ./...
cd infra/cache/store/cloudflare && GOWORK=off go test -race -count=1 ./...
```

### Compatibilidade com Outros Módulos do SDK

- Integra-se naturalmente com `core/doctor` para verificações de saúde no startup.
- Pode ser combinado com `runtime/events` e `infra/notify` para alertas e auditoria de falhas operacionais.
- Mantém compatibilidade com execução isolada (`GOWORK=off`) e em workspace Go (`go.work`).

---


### Notas de Manutenção

- Ao adicionar novas opções `With*` ou métodos exportados, atualize este README no mesmo PR.
- Evite dependências externas desnecessárias para manter o tempo de compilação baixo.
- Prefira interfaces pequenas e doubles em memória para testes rápidos e confiáveis.
- Mantenha mensagens de erro claras, acionáveis e em conformidade com o padrão do SDK.
- Revise periodicamente os limites de timeout, tamanho de payload e concorrência.

---

## Licença

Distribuído sob a licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.
