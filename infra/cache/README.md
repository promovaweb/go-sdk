# `infra/cache`: Cache em Memória, Namespaces e Helpers Genéricos JSON

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/cache.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/cache)

O pacote `cache` fornece uma abstração minimalista de cache (`Store`) construída **exclusivamente com a biblioteca padrão do Go** (zero dependências externas), incluindo uma implementação em memória segura para concorrência (`MemoryStore`) com TTL, eviction LRU determinística, cópia defensiva de bytes, isolamento por namespace/tenant (`NamespacedStore`) e helpers genéricos JSON (`GetJSON`, `SetJSON` e `Remember`).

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

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/cache
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/cache`
- **Versão mínima do Go:** `go 1.27`
- **Dependências externas:** nenhuma (apenas biblioteca padrão do Go).

---

## Arquitetura e Segurança

- **Cópia defensiva:** `MemoryStore` copia slices de `[]byte` em `Get` e `Set`, impedindo que mutações externas corrompam entradas em cache.
- **Eviction LRU determinística:** com `WithMaxEntries`, remove a entrada menos recentemente usada quando o limite é atingido.
- **Isolamento por namespace:** `NamespacedStore` prefixa chaves com `<namespace>:` e bloqueia namespaces vazios ou contendo `:` (`ErrInvalidNamespace`).
- **Relógio injetável:** `WithClock` permite testar expiração de TTL de forma determinística, sem `time.Sleep`.
- **Proteção contra cache poisoning:** `Remember` não grava no cache quando `loader` retorna erro.

---

## Exemplos de Uso

### 1. Uso Básico (`MemoryStore` + `Remember`)

```go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/promovaweb/go-sdk/infra/cache"
)

type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func main() {
	ctx := context.Background()

	store := cache.NewMemoryStore(
		cache.WithMaxEntries(1000),
		cache.WithDefaultTTL(5*time.Minute),
	)

	user, err := cache.Remember(ctx, store, "user:42", time.Minute, func(ctx context.Context) (User, error) {
		return User{ID: "42", Name: "Ana Silva"}, nil
	})
	if err != nil {
		panic(err)
	}

	fmt.Printf("Usuário: %s (%s) | Stats: %+v\n", user.Name, user.ID, store.Stats())
}
```

### 2. Isolamento por Tenant (`NamespacedStore`)

```go
base := cache.NewMemoryStore()

acme, err := cache.NewNamespace(base, "acme")
if err != nil {
	panic(err)
}

globex, err := cache.NewNamespace(base, "globex")
if err != nil {
	panic(err)
}

_ = acme.Set(ctx, "settings", []byte(`{"theme":"dark"}`), time.Minute)
_ = globex.Set(ctx, "settings", []byte(`{"theme":"light"}`), time.Minute)
// Chaves armazenadas internamente: "acme:settings" e "globex:settings".
```

---

## Referência Completa da API

### Erros Sentinela

- **`ErrNotFound`**: chave inexistente ou expirada.
- **`ErrInvalidKey`**: chave vazia ou apenas espaços.
- **`ErrInvalidNamespace`**: namespace vazio, com espaços ou contendo `:`.

### Interface `Store`

| Método | Descrição |
| --- | --- |
| `Get(ctx, key) ([]byte, error)` | Retorna valor ou `ErrNotFound` |
| `Set(ctx, key, value, ttl) error` | Grava valor com TTL |
| `Delete(ctx, key) error` | Remove chave (no-op se inexistente) |
| `Has(ctx, key) (bool, error)` | Indica se existe e não expirou |
| `Clear(ctx) error` | Remove todas as entradas |

### `MemoryStore`, `NamespacedStore` e Helpers JSON

- **`NewMemoryStore(opts ...MemoryOption)`**: `WithMaxEntries(max)`, `WithClock(fn)`, `WithDefaultTTL(ttl)`.
- **`Sweep() int`** / **`Stats() Stats`**: limpeza manual de expirados e snapshot de métricas (`Hits`, `Misses`, `Evictions`, `Entries`).
- **`NewNamespace(store, namespace)`**: retorna `*NamespacedStore` com `Namespace() string`.
- **`GetJSON[T]`**, **`SetJSON[T]`**, **`Remember[T]`**: serialização JSON genérica e carregamento *read-through*.

---

## Migrations SQL

Este módulo não possui `Migrations() fs.FS`.

---

## Testes Offline

```bash
cd infra/cache && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---


---

## Guia de Integração e Boas Práticas

O módulo `infra/cache` (`github.com/promovaweb/go-sdk/infra/cache`) segue os padrões do Promovaweb Go SDK para facilitar adoção incremental, testes offline e baixo acoplamento entre camadas.

### Operação em Produção

- **Propagação de contexto:** passe sempre um `context.Context` com timeout ou cancelamento explícito nas chamadas de I/O, rede ou subprocessos.
- **Isolamento de credenciais:** carregue tokens, chaves e DSNs de variáveis de ambiente ou cofre de segredos; nunca versione credenciais no repositório.
- **Validação na inicialização:** valide configurações e dependências logo no bootstrap da aplicação para falhar rápido antes de aceitar tráfego.
- **Observabilidade:** registre erros com `fmt.Errorf("...: %w", err)` preservando erros sentinela para checagens com `errors.Is` e `errors.As`.
- **Testes determinísticos:** execute `go vet ./...` e `go test -race ./...` em CI sem depender de serviços externos.

### Resumo de Símbolos Exportados (Extraído do Código)

- **Tipos e interfaces:** `Store`, `Stats`, `MemoryOption`, `MemoryStore`, `NamespacedStore`.
- **Opções `With*`:** `WithMaxEntries`, `WithClock`, `WithDefaultTTL`.
- **Construtores e funções:** `NewMemoryStore`, `NewNamespace`.
- **Métodos principais:** `Get`, `Set`, `Delete`, `Has`, `Clear`, `Sweep`, `Stats`, `Namespace`.

### Checklist de Adoção

1. Adicione o módulo com `go get github.com/promovaweb/go-sdk/infra/cache`.
2. Defina limites de timeout e retry compatíveis com o SLA do serviço consumidor.
3. Confirme que não há migrations SQL pendentes para este módulo.
4. Cubra o caminho feliz e o tratamento de erros com testes offline usando `GOWORK=off go test -race ./...`.

### Comandos Úteis de Verificação

```bash
cd infra/cache && GOWORK=off go vet ./...
cd infra/cache && GOWORK=off go test -race -count=1 ./...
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

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.
