# `collections`: Estruturas de Dados Genéricas e Utilitários em Go

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/core/collections.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/core/collections)

O pacote `collections` reúne estruturas de dados genéricas prontas para produção, iteradores nativos (`iter.Seq[T]`), wrappers thread-safe com `sync.RWMutex` e funções utilitárias para slices, usando **apenas a biblioteca padrão do Go** (zero dependências externas).

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/core/collections
```

- **Módulo:** `github.com/promovaweb/go-sdk/core/collections`
- **Versão mínima do Go:** `go 1.27`
- **Dependências externas:** nenhuma (apenas `iter` e `sync` da standard library).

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

## Exemplos de Uso

### Filas (`Queue`, `Deque`, `PriorityQueue` e `RingBuffer`)

```go
package main

import (
	"fmt"

	"github.com/promovaweb/go-sdk/core/collections"
)

func main() {
	// Fila FIFO com iterador iter.Seq[T]
	q := collections.NewQueue[string]()
	q.Push("primeiro")
	q.Push("segundo")
	for item := range q.All() {
		fmt.Println("queue:", item)
	}

	// Deque (inserção e remoção nas duas pontas)
	d := collections.NewDeque[int]()
	d.PushBack(2)
	d.PushFront(1)
	d.PushBack(3)
	front, _ := d.PopFront()
	back, _ := d.PopBack()
	fmt.Println("deque:", front, back)

	// Fila de prioridade (min-heap)
	pq := collections.NewPriorityQueue(func(a, b int) bool { return a < b })
	pq.Push(30)
	pq.Push(10)
	pq.Push(20)
	top, _ := pq.Pop()
	fmt.Println("priority:", top)

	// RingBuffer de capacidade fixa (sobrescreve o mais antigo)
	rb := collections.NewRingBuffer[int](2)
	rb.Push(1)
	rb.Push(2)
	rb.Push(3)
	fmt.Println("ring:", rb.Values()) // [2 3]
}
```

### Pilhas, Listas e Conjuntos (`Stack`, `List` e `Set`)

```go
package main

import (
	"fmt"

	"github.com/promovaweb/go-sdk/core/collections"
)

func main() {
	// Pilha LIFO
	st := collections.NewStack[string]()
	st.Push("a")
	st.Push("b")
	top, _ := st.Pop()
	fmt.Println("stack:", top)

	// Lista duplamente encadeada
	l := collections.NewList[string]()
	n1 := l.PushBack("inicio")
	l.InsertAfter("meio", n1)
	l.PushBack("fim")
	for v := range l.All() {
		fmt.Println("list:", v)
	}

	// Conjunto (Set) com operações matemáticas
	a := collections.NewSet("go", "sql", "http")
	b := collections.NewSet("http", "grpc")
	fmt.Println("union:", a.Union(b).Values())
	fmt.Println("intersect:", a.Intersect(b).Values())
	fmt.Println("difference:", a.Difference(b).Values())
}
```

### Wrappers Concorrentes e Utilitários Funcionais

```go
package main

import (
	"fmt"

	"github.com/promovaweb/go-sdk/core/collections"
)

func main() {
	sq := collections.NewSyncQueue[int]()
	sq.Push(10)
	sq.Push(20)
	val, _ := sq.Pop()
	fmt.Println("sync queue:", val)

	nums := []int{1, 2, 3, 4, 5, 2}
	uniq := collections.Unique(nums)
	evens := collections.Filter(uniq, func(n int) bool { return n%2 == 0 })
	doubled := collections.Map(evens, func(n int) int { return n * 2 })
	total := collections.Reduce(doubled, 0, func(acc, n int) int { return acc + n })
	fmt.Println("total:", total)
}
```

---

## Referência da API

### Estruturas de Fila
- **`Queue[T]`** (`NewQueue`): fila FIFO com `Push`, `Pop`, `Peek`, `Len`, `IsEmpty`, `Clear` e `All() iter.Seq[T]`.
- **`Deque[T]`** (`NewDeque`): fila de duas pontas com `PushFront`, `PushBack`, `PopFront`, `PopBack`, `PeekFront`, `PeekBack`, `Len`, `IsEmpty`, `Clear` e `All() iter.Seq[T]`.
- **`PriorityQueue[T]`** (`NewPriorityQueue(less)`): heap binário genérico com `Push`, `Pop`, `Peek`, `Len`, `IsEmpty` e `Clear`.
- **`RingBuffer[T]`** (`NewRingBuffer(capacity)`): buffer circular de capacidade fixa com `Push` (sobrescreve o mais antigo), `TryPush`, `Pop`, `Peek`, `Len`, `Cap`, `IsEmpty`, `IsFull`, `Clear`, `Values` e `All() iter.Seq[T]`.

### Pilhas, Listas e Conjuntos
- **`Stack[T]`** (`NewStack`): pilha LIFO com `Push`, `Pop`, `Peek`, `Len`, `IsEmpty`, `Clear` e `All() iter.Seq[T]`.
- **`List[T]`** (`NewList`): lista duplamente encadeada com nós `Node[T]` (`Value`, `Next`, `Prev`) e métodos `Front`, `Back`, `PushFront`, `PushBack`, `InsertBefore`, `InsertAfter`, `Remove`, `Find`, `Len`, `IsEmpty`, `Clear` e `All() iter.Seq[T]`.
- **`Set[T comparable]`** (`NewSet(items...)`): conjunto com `Add`, `Remove`, `Has`, `Len`, `IsEmpty`, `Clear`, `Union`, `Intersect`, `Difference`, `Values` e `All() iter.Seq[T]`.

### Concorrência e Utilitários de Slice
- **`SyncQueue[T]`**, **`SyncStack[T]`** e **`SyncSet[T comparable]`**: wrappers protegidos por `sync.RWMutex` com iteração segura baseada em snapshot em `All()`.
- **Utilitários funcionais:** `Map[T, U]`, `Filter[T]`, `Reduce[T, U]`, `Chunk[T]`, `Unique[T comparable]` e `GroupBy[T, K comparable]`.

---

## Testes Offline

```bash
cd collections && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---


---

## Guia de Integração e Boas Práticas

O módulo `core/collections` (`github.com/promovaweb/go-sdk/core/collections`) segue os padrões do Promovaweb Go SDK para facilitar adoção incremental, testes offline e baixo acoplamento entre camadas.

### Operação em Produção

- **Propagação de contexto:** passe sempre um `context.Context` com timeout ou cancelamento explícito nas chamadas de I/O, rede ou subprocessos.
- **Isolamento de credenciais:** carregue tokens, chaves e DSNs de variáveis de ambiente ou cofre de segredos; nunca versione credenciais no repositório.
- **Validação na inicialização:** valide configurações e dependências logo no bootstrap da aplicação para falhar rápido antes de aceitar tráfego.
- **Observabilidade:** registre erros com `fmt.Errorf("...: %w", err)` preservando erros sentinela para checagens com `errors.Is` e `errors.As`.
- **Testes determinísticos:** execute `go vet ./...` e `go test -race ./...` em CI sem depender de serviços externos.

### Resumo de Símbolos Exportados (Extraído do Código)

- **Métodos principais:** `PushFront`, `PushBack`, `PopFront`, `PopBack`, `PeekFront`, `PeekBack`, `Len`, `IsEmpty`, `Clear`, `All`, `Next`, `Prev`, `Front`, `Back`, `InsertBefore`, `InsertAfter`.

### Checklist de Adoção

1. Adicione o módulo com `go get github.com/promovaweb/go-sdk/core/collections`.
2. Defina limites de timeout e retry compatíveis com o SLA do serviço consumidor.
3. Confirme que não há migrations SQL pendentes para este módulo.
4. Cubra o caminho feliz e o tratamento de erros com testes offline usando `GOWORK=off go test -race ./...`.

### Comandos Úteis de Verificação

```bash
cd core/collections && GOWORK=off go vet ./...
cd core/collections && GOWORK=off go test -race -count=1 ./...
```

### Compatibilidade com Outros Módulos do SDK

- Integra-se naturalmente com `core/doctor` para verificações de saúde no startup.
- Pode ser combinado com `runtime/events` e `infra/notify` para alertas e auditoria de falhas operacionais.
- Mantém compatibilidade com execução isolada (`GOWORK=off`) e em workspace Go (`go.work`).

---

## Licença

Consulte o arquivo `LICENSE` na raiz do repositório.

