# `core/slug`: Slugs PT-BR/Unicode, ShortIDs, Unicidade e Histórico 301

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/core/slug.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/core/slug)

O pacote `slug` fornece um framework completo para geração, validação, unicidade plugável e histórico de slugs (para redirecionamentos HTTP 301) em Go puro, usando **apenas a biblioteca padrão do Go** (zero dependências externas).

Ideal para URLs amigáveis de blogs, produtos, páginas CMS, identificadores públicos curtos (`usr_k7x9m2p4`), verificação multi-tenant de unicidade em banco SQL e preservação de SEO via resolução de histórico de renomeações.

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
go get github.com/promovaweb/go-sdk/core/slug
```

- **Módulo:** `github.com/promovaweb/go-sdk/core/slug`
- **Versão mínima do Go:** `go 1.27`
- **Dependências externas:** nenhuma (apenas biblioteca padrão do Go).

---

## Arquitetura e Segurança

- **Entropia criptográfica:** `RandomCode` e `ModeRandom` usam `crypto/rand` com alfabeto sem caracteres ambíguos (`23456789abcdefghjkmnpqrstuvwxyz`).
- **Prevenção contra SQL Injection:** `SQLChecker` valida nomes de tabela e colunas contra `^[a-zA-Z_][a-zA-Z0-9_]*$` e parametriza todos os valores (`?` ou `$1`).
- **Concorrência segura:** `MemoryHistoryStore` utiliza sincronização interna para leitura e escrita seguras em servidores HTTP.
- **Proteção de rotas reservadas:** `DefaultReserved()` bloqueia 26 slugs críticos (extensível com `WithReserved` ou substituível com `WithoutDefaultReserved`).
- **Cadeias de redirecionamento:** `ResolveCurrent` segue renomeações encadeadas (`A -> B -> C`) e devolve diretamente o destino final (`C`, `redirected = true`) evitando loops ou múltiplos saltos HTTP 301.

---

## Exemplos de Uso

### 1. Transliteração PT-BR, Validação e ShortID

```go
package main

import (
	"fmt"

	"github.com/promovaweb/go-sdk/core/slug"
)

func main() {
	s := slug.Slugify("Programação em Go: Ação & Soluções!", slug.WithMaxLength(32))
	fmt.Println(s) // programacao-em-go-acao-solucoes
	fmt.Println("Válido:", slug.IsValid(s))

	gen := slug.NewGenerator(
		slug.WithMode(slug.ModeRandom),
		slug.WithPrefix("usr_"),
		slug.WithRandomLength(8),
	)
	id, _ := gen.Generate("")
	fmt.Println(id) // usr_k7x9m2p4
}
```

### 2. Unicidade com `CheckerFunc` e `SQLChecker`

```go
gen := slug.NewGenerator(slug.WithCollisionStrategy(slug.CollisionSequential))
unique, err := gen.GenerateUnique(ctx, "Meu Artigo", slug.CheckerFunc(func(ctx context.Context, s string) (bool, error) {
	return s == "meu-artigo", nil
}))
// unique == "meu-artigo-2"

checker, err := slug.NewSQLChecker(db, "posts", "slug",
	slug.WithTenantFilter("tenant_id", "tenant-1"),
	slug.WithExcludeID("id", 42),
	slug.WithPlaceholderStyle(slug.PlaceholderDollar),
)
```

### 3. Histórico de Slugs para Redirects HTTP 301

```go
store := slug.NewMemoryHistoryStore()
_ = store.RecordChange(ctx, slug.HistoryEntry{
	TenantID: "t1", EntityType: "post", EntityID: "1",
	OldSlug: "titulo-antigo", CurrentSlug: "titulo-intermediario",
})
_ = store.RecordChange(ctx, slug.HistoryEntry{
	TenantID: "t1", EntityType: "post", EntityID: "1",
	OldSlug: "titulo-intermediario", CurrentSlug: "titulo-final",
})

current, redirected, _ := store.ResolveCurrent(ctx, "t1", "post", "titulo-antigo")
// current == "titulo-final", redirected == true
```

---

## Referência Completa da API

### Funções e Modos

| Símbolo | Descrição |
| --- | --- |
| `Slugify(input, opts...) string` | Translitera PT-BR/Unicode e aplica separador, casing e `MaxLength` |
| `RandomCode(length, alphabet) (string, error)` | Gera código aleatório via `crypto/rand` |
| `Validate(s, opts...) error` / `IsValid(s, opts...) bool` | Valida formato, comprimento e palavras reservadas |
| `DefaultReserved() []string` | Lista de 26 termos reservados padrão |
| `DefaultAlphabet` | `"23456789abcdefghjkmnpqrstuvwxyz"` |
| `Mode` | `ModeText`, `ModeTextWithSuffix`, `ModeRandom` |
| `CollisionStrategy` | `CollisionSequential`, `CollisionRandomSuffix` |

### Opções `With*` e `Generator`

- `WithMode(mode)`, `WithSeparator(sep)`, `WithMaxLength(n)`, `WithMinLength(n)`, `WithLowercase(v)`
- `WithSuffixLength(n)`, `WithRandomLength(n)`, `WithAlphabet(alphabet)`, `WithPrefix(prefix)`
- `WithReserved(words...)`, `WithoutDefaultReserved()`, `WithCollisionStrategy(s)`, `WithMaxAttempts(n)`
- `NewGenerator(opts...)`, `(*Generator) Generate(input)`, `(*Generator) GenerateUnique(ctx, input, checker)`

### Unicidade SQL e Histórico

- **`Checker` / `CheckerFunc`**: interface `Exists(ctx, slug) (bool, error)` e adaptador funcional.
- **`NewSQLChecker(db, table, column, opts...)`**: cria checker SQL com `WithTenantFilter(tenantCol, tenantID)`, `WithExcludeID(idCol, id)` e `WithPlaceholderStyle(PlaceholderQuestion | PlaceholderDollar)`.
- **`(*SQLChecker) BuildQuery(slug) (string, []any)`**: constrói query parametrizada de verificação.
- **`NewMemoryHistoryStore()`**: `RecordChange(ctx, entry)`, `ResolveCurrent(ctx, tenantID, entityType, slug)`, `ListByEntity(ctx, tenantID, entityType, entityID)`.

---

## Migrations SQL

Este módulo não possui `Migrations() fs.FS`. O `SQLChecker` opera sobre qualquer tabela existente contendo a coluna de slug.

---

## Testes Offline

```bash
cd core/slug && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---


---

## Guia de Integração e Boas Práticas

O módulo `core/slug` (`github.com/promovaweb/go-sdk/core/slug`) segue os padrões do Promovaweb Go SDK para facilitar adoção incremental, testes offline e baixo acoplamento entre camadas.

### Operação em Produção

- **Propagação de contexto:** passe sempre um `context.Context` com timeout ou cancelamento explícito nas chamadas de I/O, rede ou subprocessos.
- **Isolamento de credenciais:** carregue tokens, chaves e DSNs de variáveis de ambiente ou cofre de segredos; nunca versione credenciais no repositório.
- **Validação na inicialização:** valide configurações e dependências logo no bootstrap da aplicação para falhar rápido antes de aceitar tráfego.
- **Observabilidade:** registre erros com `fmt.Errorf("...: %w", err)` preservando erros sentinela para checagens com `errors.Is` e `errors.As`.
- **Testes determinísticos:** execute `go vet ./...` e `go test -race ./...` em CI sem depender de serviços externos.

### Resumo de Símbolos Exportados (Extraído do Código)

- **Tipos e interfaces:** `HistoryEntry`, `HistoryStore`, `MemoryHistoryStore`, `Mode`, `CollisionStrategy`, `Option`, `Generator`, `Checker`, `CheckerFunc`, `PlaceholderStyle`, `SQLOption`, `SQLChecker`.
- **Opções `With*`:** `WithMode`, `WithSeparator`, `WithMaxLength`, `WithMinLength`, `WithLowercase`, `WithSuffixLength`, `WithRandomLength`, `WithAlphabet`, `WithPrefix`, `WithReserved`, `WithCollisionStrategy`, `WithMaxAttempts`, `WithTenantFilter`, `WithExcludeID`.
- **Construtores e funções:** `NewMemoryHistoryStore`, `DefaultReserved`, `Slugify`, `RandomCode`, `Validate`, `IsValid`, `NewGenerator`, `NewSQLChecker`.
- **Métodos principais:** `RecordChange`, `ResolveCurrent`, `ListByEntity`, `Generate`, `Exists`, `GenerateUnique`, `BuildQuery`.

### Checklist de Adoção

1. Adicione o módulo com `go get github.com/promovaweb/go-sdk/core/slug`.
2. Defina limites de timeout e retry compatíveis com o SLA do serviço consumidor.
3. Confirme que não há migrations SQL pendentes para este módulo.
4. Cubra o caminho feliz e o tratamento de erros com testes offline usando `GOWORK=off go test -race ./...`.

### Comandos Úteis de Verificação

```bash
cd core/slug && GOWORK=off go vet ./...
cd core/slug && GOWORK=off go test -race -count=1 ./...
```

### Compatibilidade com Outros Módulos do SDK

- Integra-se naturalmente com `core/doctor` para verificações de saúde no startup.
- Pode ser combinado com `runtime/events` e `infra/notify` para alertas e auditoria de falhas operacionais.
- Mantém compatibilidade com execução isolada (`GOWORK=off`) e em workspace Go (`go.work`).

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.
