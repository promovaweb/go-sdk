# Família `core/` — Fundação e Utilitários Puros

Módulos de fundação leve e utilitários puros do **Promovaweb Go SDK**, com isolamento estrito de `go.mod`, foco em segurança *fail-closed*, identidade imutável, multi-tenancy, configuração em camadas, autorização avançada e diagnóstico de ambiente.

A maioria dos módulos desta família utiliza apenas a biblioteca padrão do Go (*stdlib pura*), garantindo compilação instantânea, superfície mínima de ataque e reuso direto em **Termfy Go** (CLIs/TUIs/MCPs), **Full-Stack Go** (APIs, SaaS e SPA embutida) e **Laravel Go** (serviços e pacotes de domínio).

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
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

---

## Módulos disponíveis

- **[`core/identity`](identity/README.md)** — Modelo imutável de ator (`Actor`), papéis, escopos e propagação segura em `context.Context`. *(stdlib pura)*
- **[`core/tenant`](tenant/README.md)** — Isolamento multi-tenant *fail-closed* com validação estrita de ID e middleware `net/http`. *(stdlib pura)*
- **[`core/vault`](vault/README.md)** — Cofre cifrado AES-256-GCM multiconta, rotação de chave mestra, mascaramento em logs e `settings.toml`.
- **[`core/authz`](authz/README.md)** — Autorização avançada com `Scope` polimórfico (global/account/resource), `Allow` + `Deny` explícito, herança de papéis, `PermissionCatalog`, `Decide` explicável, auditoria, `EffectivePermissions` e pontes para `accounts`/`billing`/`mcp`.
- **[`core/config`](config/README.md)** — Configuração em camadas (defaults → `.env` → variáveis de ambiente → banco por tenant) com redação de `Secret`.
- **[`core/spec`](spec/README.md)** — Parser, validador e renderizador de especificações Markdown + frontmatter YAML com cálculo de progresso de checklists. *(stdlib pura)*
- **[`core/doctor`](doctor/README.md)** — Motor de diagnóstico de ambiente com checks embutidos (`EnvCheck`, `BinaryCheck`, `DirWritableCheck`, `HTTPCheck`) e saída JSON/Texto. *(stdlib pura)*
- **[`core/brand`](brand/README.md)** — Tokens de marca, cálculo de contraste WCAG AA/AAA e exportação determinística para CSS `:root` e JSON. *(stdlib pura)*
- **[`core/scaffold`](scaffold/README.md)** — Motor de geração de arquivos/projetos sobre `fs.FS` + `text/template` com `DryRun`, helpers de casing e gravação atômica. *(stdlib pura)*
- **[`core/collections`](collections/README.md)** — Estruturas de dados genéricas (`Queue[T]`, `Stack[T]`, `List[T]`, `Deque[T]`, `PriorityQueue[T]`, `RingBuffer[T]`, `Set[T]`) com variantes thread-safe e zero dependências. *(stdlib pura)*
- **[`core/slug`](slug/README.md)** — Framework de slugs PT-BR/Unicode, códigos curtos aleatórios (`ShortID`), palavras reservadas, unicidade plugável (`SQLChecker` anti-SQLi) e histórico para redirects HTTP 301. *(stdlib pura)*

---

## Instalação e Dependências

Cada módulo em `core/` possui seu próprio `go.mod` isolado. Instale apenas o que sua aplicação consome:

```bash
go get github.com/promovaweb/go-sdk/core/identity
go get github.com/promovaweb/go-sdk/core/tenant
go get github.com/promovaweb/go-sdk/core/vault
go get github.com/promovaweb/go-sdk/core/authz
go get github.com/promovaweb/go-sdk/core/config
go get github.com/promovaweb/go-sdk/core/spec
go get github.com/promovaweb/go-sdk/core/doctor
go get github.com/promovaweb/go-sdk/core/brand
go get github.com/promovaweb/go-sdk/core/scaffold
go get github.com/promovaweb/go-sdk/core/collections
go get github.com/promovaweb/go-sdk/core/slug
```

- **Versão mínima do Go:** `go 1.27`
- **Dependências externas:** nenhuma nos módulos *stdlib pura*. `core/authz` depende apenas de `core/identity` e `core/tenant`.

---

## Ordem Recomendada de Composição

Em aplicações completas do SDK, os módulos de `core/` se compõem de baixo para cima:

1. **`core/config`** carrega defaults, `.env`, variáveis de ambiente e overrides por tenant sem vazar segredos.
2. **`core/vault`** protege credenciais multiconta com AES-256-GCM e rotação de chave mestra.
3. **`core/identity`** e **`core/tenant`** estabelecem quem está executando a operação e em qual tenant isolado.
4. **`core/authz`** avalia permissões, escopos polimórficos (`global`, `account`, `resource`), políticas e auditoria com postura *fail-closed*.
5. **`core/doctor`** valida saúde do ambiente em comandos `doctor` de CLIs e endpoints de readiness.
6. **`core/spec`**, **`core/brand`**, **`core/scaffold`**, **`core/collections`** e **`core/slug`** oferecem utilitários puros para especificações, design tokens, geração de código, estruturas de dados e URLs amigáveis.

---

## Arquitetura e Segurança

- **Isolamento de `go.mod`:** cada módulo tem dependências mínimas e independentes, evitando conflitos transitivos entre projetos.
- **Segurança *fail-closed*:** `identity`, `tenant` e `authz` recusam acesso quando contexto, ator ou escopo estiver ausente ou inválido.
- **Zero vazamento de segredos:** `config.Snapshot` substitui chaves `Secret: true` por `[REDACTED]`, `vault` cifra valores em repouso e `doctor.EnvCheck` nunca imprime valores de variáveis.
- **Proteção contra path traversal e SQLi:** `core/scaffold` bloqueia qualquer caminho que escape de `targetDir`; `core/slug.SQLChecker` valida identificadores contra regex estrita antes de montar a query parametrizada.
- **Testabilidade offline:** `WithEnvMap`, `MemoryRoleStore`, `LookupEnv`, `LookPath`, `fs.FS` e `collections` permitem rodar `go test -race ./...` sem rede nem disco compartilhado.

---

## Exemplos de Composição

### 1. Contexto autenticado com Tenant + Identity + Authz

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/core/authz"
	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	ctx := context.Background()
	ctx, err := tenant.WithTenant(ctx, "acme")
	if err != nil {
		log.Fatal(err)
	}
	actor := identity.Actor{ID: "usr_42", Type: identity.TypeUser, Roles: []string{"editor"}}
	ctx = identity.WithActor(ctx, actor)
	ctx = authz.WithScope(ctx, authz.AccountScope("acc_1"))

	store := authz.NewMemoryRoleStore()
	store.DefineRole("acme", "editor", "posts.read", "posts.write")

	gate := authz.NewGate(authz.WithRoleStore(store))
	fmt.Println("Pode editar posts:", gate.Allows(ctx, "posts.write", nil))
}
```

### 2. Diagnóstico de ambiente em CLI + Tokens de Marca

```go
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/promovaweb/go-sdk/core/brand"
	"github.com/promovaweb/go-sdk/core/doctor"
)

func main() {
	runner := doctor.NewRunner(doctor.WithParallel(true), doctor.WithTimeout(3*time.Second))
	runner.Register(
		doctor.NewEnvCheck("env", "APP_ENV"),
		doctor.NewDirWritableCheck("tmp", os.TempDir()),
	)
	report := runner.Run(context.Background())
	fmt.Print(report.Text())

	b := brand.Brand{
		Name:    "Promovaweb",
		Palette: brand.Palette{Primary: "#0F62FE", Background: "#FFFFFF", Text: "#161616"},
	}
	if errs := b.Validate(); len(errs) == 0 {
		fmt.Println("Tokens CSS prontos:", len(b.ExportCSS()), "bytes")
	}
}
```

---

## Matriz de Escolha Rápida

| Necessidade | Módulo | Dependências |
| --- | --- | --- |
| Ator e papéis no `context.Context` | `core/identity` | stdlib pura |
| Isolamento multi-tenant HTTP | `core/tenant` | stdlib pura |
| Cofre cifrado AES-256-GCM | `core/vault` | mínimo |
| RBAC, Policies, Gate e Auditoria | `core/authz` | `identity`, `tenant` |
| Config em camadas com redação | `core/config` | stdlib / mínimo |
| Specs Markdown + checklists | `core/spec` | stdlib pura |
| Diagnóstico de ambiente (`doctor`) | `core/doctor` | stdlib pura |
| Marca, WCAG 2.1 e CSS `:root` | `core/brand` | stdlib pura |
| Geração de arquivos via `fs.FS` | `core/scaffold` | stdlib pura |
| Estruturas de dados genéricas | `core/collections` | stdlib pura |
| Slugs PT-BR, ShortID e histórico | `core/slug` | stdlib pura |

---

## Testes Offline

Para validar todos os módulos da família `core/` localmente sem acesso à rede:

```bash
for m in core/*/; do
  if [ -f "$m/go.mod" ]; then
    echo "=== $m ==="
    (cd "$m" && GOWORK=off go vet ./... && GOWORK=off go test -race ./...)
  fi
done
```

---

## Licença

Distribuído sob a licença [MIT](../LICENSE). Copyright (c) 2027 Promovaweb.
