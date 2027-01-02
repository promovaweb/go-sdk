# Módulo `modules/tags`

O módulo `github.com/promovaweb/go-sdk/modules/tags` fornece taxonomia e associação polimórfica de tags multi-tenant para entidades de domínio.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/tags
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/tags`
- **Go:** `1.27+`
- **Dependência:** `github.com/promovaweb/go-sdk/core/tenant`

---

## Visão Geral

O módulo separa a definição de taxonomia da persistência por meio da interface `Store`, entregando uma implementação `MemoryStore` thread-safe pronta para testes offline.

Principais garantias:

- **Fail-closed por tenant:** todos os métodos de `Service` exigem um tenant válido em `context.Context` via `tenant.FromContext`. Sem tenant, retornam `tenant.ErrMissingTenant`.
- **Isolamento estrito:** tags e associações de um tenant não são visíveis nem podem ser vinculadas ou removidas por outro tenant.
- **Idempotência:** `FindOrCreate` normaliza o nome com `Slugify` e garante unicidade por `(tenant, type, slug)`.
- **Polimorfismo:** qualquer entidade representada por `Subject{Type, ID}` pode receber tags com `Attach`, `Detach` e `Sync`, além de suportar consulta direta (`TagsForSubject`) e consulta reversa (`SubjectsWithTag`).

---

## Exemplo de Uso

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/modules/tags"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	svc := tags.NewService(tags.NewMemoryStore())

	ctx, err := tenant.WithTenant(context.Background(), "empresa-01")
	if err != nil {
		log.Fatal(err)
	}

	tag, err := svc.FindOrCreate(ctx, "Gestão Financeira", "area")
	if err != nil {
		log.Fatal(err)
	}

	doc := tags.Subject{Type: "document", ID: "doc_99"}
	if err := svc.Attach(ctx, doc, tag.ID); err != nil {
		log.Fatal(err)
	}

	docs, err := svc.SubjectsWithTag(ctx, tag.ID, "document")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Documentos encontrados:", docs)
}
```

---

## Referência Rápida

- **Tipos:** `Tag`, `Subject`, `Store`, `MemoryStore`, `Service`, `Option`.
- **Funções:** `Slugify`, `NewMemoryStore`, `NewService`, `WithClock`, `WithIDGenerator`.
- **Operações em `Service`:** `FindOrCreate`, `List`, `Delete`, `Attach`, `Detach`, `Sync`, `TagsForSubject`, `SubjectsWithTag`.
- **Erros:** `tenant.ErrMissingTenant`, `ErrInvalidName`, `ErrInvalidSubject`, `ErrInvalidTagID`, `ErrNotFound`.
