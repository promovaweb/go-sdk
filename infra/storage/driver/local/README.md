# `storage/driver/local`: Driver de Armazenamento em Filesystem Local

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/storage/driver/local.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/storage/driver/local)

O pacote `local` implementa `storage.Store` sobre o sistema de arquivos local utilizando apenas a biblioteca padrão do Go e `github.com/promovaweb/go-sdk/infra/storage`. Ele oferece proteção estrita contra path traversal (incluindo symlinks escapando da raiz), gravação atômica via arquivo temporário e `os.Rename`, criação automática de diretórios e detecção de `Content-Type` por extensão.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/storage/driver/local
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/storage/driver/local`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `github.com/promovaweb/go-sdk/infra/storage` e biblioteca padrão do Go.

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
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/promovaweb/go-sdk/infra/storage"
	"github.com/promovaweb/go-sdk/infra/storage/driver/local"
)

func main() {
	ctx := context.Background()
	store, err := local.New("./var/storage")
	if err != nil {
		panic(err)
	}

	info, err := store.Put(ctx, "docs/contrato.json", strings.NewReader(`{"ok":true}`), storage.PutOptions{
		MaxBytes: 1024 * 1024,
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("Salvo: %s (%d bytes, %s, ETag=%s)\n", info.Key, info.Size, info.ContentType, info.ETag)

	rc, meta, err := store.Get(ctx, "docs/contrato.json")
	if err != nil {
		panic(err)
	}
	defer rc.Close()

	data, _ := io.ReadAll(rc)
	fmt.Printf("Lido (%s): %s\n", meta.ContentType, string(data))
}
```

---

## Uso Multi-Tenant com `storage.TenantStore`

Combine `local.Store` com `storage.NewTenantStore` para isolar automaticamente cada tenant em seu próprio subdiretório `<tenantID>/`:

```go
base, err := local.New("./var/storage")
if err != nil {
	panic(err)
}
store := storage.NewTenantStore(base)
```

---

## Garantias de Segurança e Confiabilidade

- **Proteção contra Path Traversal:** rejeita chaves com `..`, caminhos absolutos, barras invertidas (`\`), bytes nulos e symlinks (de arquivo ou diretório) que apontem para fora da raiz configurada.
- **Gravação Atômica:** escreve primeiro em arquivo temporário no diretório de destino, executa `Sync()` e promove com `os.Rename`.
- **Limite de Tamanho:** respeita `storage.PutOptions.MaxBytes` e remove o arquivo temporário se o limite for excedido (`storage.ErrTooLarge`).
- **Concorrência:** operações protegidas por `sync.RWMutex` e testadas com `-race`.

---

## Arquitetura e Segurança

- **Isolamento de `go.mod`:** `infra/storage/driver/local` possui dependências isoladas para que o módulo principal permaneça enxuto.
- **Credenciais e transporte:** segredos e tokens devem ser fornecidos via variáveis de ambiente ou `core/vault`, nunca versionados em código.
- **Erros e timeouts:** chamadas externas respeitam `context.Context` e clientes HTTP injetáveis para timeouts previsíveis e testes offline com `httptest.NewServer`.
- **Conformidade de contrato:** Driver de Sistema de Arquivos Local para `infra/storage`, intercambiável com implementações em memória nos testes unitários.

---

## Símbolos Exportados (Extraídos do Código)

- `var ErrInvalidRoot = errors.New("storage/local: invalid root directory")`
- `type Store struct`
- `func New(rootDir string) (*Store, error)`
- `func (s *Store) Root() string`
- `func (s *Store) Put(ctx context.Context, key string, r io.Reader, opts storage.PutOptions) (storage.ObjectInfo, error)`
- `func (s *Store) Get(ctx context.Context, key string) (io.ReadCloser, storage.ObjectInfo, error)`
- `func (s *Store) Stat(ctx context.Context, key string) (storage.ObjectInfo, error)`
- `func (s *Store) Exists(ctx context.Context, key string) (bool, error)`
- `func (s *Store) Delete(ctx context.Context, key string) error`
- `func (s *Store) List(ctx context.Context, prefix string) ([]storage.ObjectInfo, error)`

---

## Migrations SQL

Este submódulo não possui `Migrations() fs.FS`.

---

## Testes Offline

```bash
cd infra/storage/driver/local && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---


---

## Guia de Integração e Boas Práticas

O módulo `infra/storage/driver/local` (`github.com/promovaweb/go-sdk/infra/storage/driver/local`) segue os padrões do Promovaweb Go SDK para facilitar adoção incremental, testes offline e baixo acoplamento entre camadas.

### Operação em Produção

- **Propagação de contexto:** passe sempre um `context.Context` com timeout ou cancelamento explícito nas chamadas de I/O, rede ou subprocessos.
- **Isolamento de credenciais:** carregue tokens, chaves e DSNs de variáveis de ambiente ou cofre de segredos; nunca versione credenciais no repositório.
- **Validação na inicialização:** valide configurações e dependências logo no bootstrap da aplicação para falhar rápido antes de aceitar tráfego.
- **Observabilidade:** registre erros com `fmt.Errorf("...: %w", err)` preservando erros sentinela para checagens com `errors.Is` e `errors.As`.
- **Testes determinísticos:** execute `go vet ./...` e `go test -race ./...` em CI sem depender de serviços externos.

### Resumo de Símbolos Exportados (Extraído do Código)

- **Tipos e interfaces:** `Store`.
- **Construtores e funções:** `New`.
- **Métodos principais:** `Root`, `Put`, `Get`, `Stat`, `Exists`, `Delete`, `List`.
- **Erros sentinela:** `ErrInvalidRoot`.

### Checklist de Adoção

1. Adicione o módulo com `go get github.com/promovaweb/go-sdk/infra/storage/driver/local`.
2. Defina limites de timeout e retry compatíveis com o SLA do serviço consumidor.
3. Confirme que não há migrations SQL pendentes para este módulo.
4. Cubra o caminho feliz e o tratamento de erros com testes offline usando `GOWORK=off go test -race ./...`.

### Comandos Úteis de Verificação

```bash
cd infra/storage/driver/local && GOWORK=off go vet ./...
cd infra/storage/driver/local && GOWORK=off go test -race -count=1 ./...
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
