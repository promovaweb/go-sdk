# `storage/driver/supabase`: Driver Supabase Storage para `infra/storage`

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/storage/driver/supabase.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/storage/driver/supabase)

O pacote `supabase` implementa os contratos `storage.Store` e `storage.Signer` (além de `Exists`) diretamente sobre a **Supabase Storage REST API**, utilizando apenas a biblioteca padrão do Go e `github.com/promovaweb/go-sdk/infra/storage` (zero dependências externas).

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/storage/driver/supabase
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/storage/driver/supabase`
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
	"net/http"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/infra/storage"
	"github.com/promovaweb/go-sdk/infra/storage/driver/supabase"
)

func main() {
	ctx := context.Background()

	disk, err := supabase.New(supabase.Config{
		ProjectURL: "https://seu-projeto.supabase.co",
		APIKey:     "sb_secret_...",
		Bucket:     "documentos",
		Upsert:     true,
	})
	if err != nil {
		panic(err)
	}

	info, err := disk.Put(ctx, "relatorios/2027.txt", strings.NewReader("conteudo"), storage.PutOptions{
		ContentType: "text/plain",
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("Salvo: %s (%d bytes)\n", info.Key, info.Size)

	rc, _, err := disk.Get(ctx, "relatorios/2027.txt")
	if err != nil {
		panic(err)
	}
	defer rc.Close()

	data, _ := io.ReadAll(rc)
	fmt.Println("Conteúdo:", string(data))

	signed, err := disk.SignedURL(ctx, "relatorios/2027.txt", http.MethodGet, 5*time.Minute)
	if err != nil {
		panic(err)
	}
	fmt.Println("URL assinada:", signed)
}
```

---

## Segurança e Tratamento de Erros

- **Headers de autenticação:** todas as requisições enviam `apikey: <APIKey>` e `Authorization: Bearer <APIKey>`.
- **Redação automática de credenciais:** qualquer erro HTTP (`*APIError`) ou de transporte tem todas as ocorrências de `APIKey` substituídas por `[REDACTED]`.
- **Mapeamento de 404:** respostas `404 Not Found` são convertidas para `storage.ErrNotFound`.
- **Validação de chaves:** todas as operações validam a chave com `storage.CleanKey`, bloqueando path traversal e caracteres inválidos.

---

## Arquitetura e Segurança

- **Isolamento de `go.mod`:** `infra/storage/driver/supabase` possui dependências isoladas para que o módulo principal permaneça enxuto.
- **Credenciais e transporte:** segredos e tokens devem ser fornecidos via variáveis de ambiente ou `core/vault`, nunca versionados em código.
- **Erros e timeouts:** chamadas externas respeitam `context.Context` e clientes HTTP injetáveis para timeouts previsíveis e testes offline com `httptest.NewServer`.
- **Conformidade de contrato:** Driver Supabase Storage para `infra/storage`, intercambiável com implementações em memória nos testes unitários.

---

## Símbolos Exportados (Extraídos do Código)

- `type Config struct`
- `type Option func(*Disk)`
- `func WithHTTPClient(client *http.Client) Option`
- `type APIError struct`
- `func (e *APIError) Error() string`
- `type Disk struct`
- `func New(cfg Config, opts ...Option) (*Disk, error)`
- `func (d *Disk) Put(ctx context.Context, key string, r io.Reader, opts storage.PutOptions) (storage.ObjectInfo, error)`
- `func (d *Disk) Get(ctx context.Context, key string) (io.ReadCloser, storage.ObjectInfo, error)`
- `func (d *Disk) Stat(ctx context.Context, key string) (storage.ObjectInfo, error)`
- `func (d *Disk) Exists(ctx context.Context, key string) (bool, error)`
- `func (d *Disk) Delete(ctx context.Context, key string) error`
- `func (d *Disk) List(ctx context.Context, prefix string) ([]storage.ObjectInfo, error)`
- `func (d *Disk) SignedURL(ctx context.Context, key string, method string, ttl time.Duration) (string, error)`

---

## Migrations SQL

Este submódulo não possui `Migrations() fs.FS`.

---

## Testes Offline

```bash
cd infra/storage/driver/supabase && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---


---

## Guia de Integração e Boas Práticas

O módulo `infra/storage/driver/supabase` (`github.com/promovaweb/go-sdk/infra/storage/driver/supabase`) segue os padrões do Promovaweb Go SDK para facilitar adoção incremental, testes offline e baixo acoplamento entre camadas.

### Operação em Produção

- **Propagação de contexto:** passe sempre um `context.Context` com timeout ou cancelamento explícito nas chamadas de I/O, rede ou subprocessos.
- **Isolamento de credenciais:** carregue tokens, chaves e DSNs de variáveis de ambiente ou cofre de segredos; nunca versione credenciais no repositório.
- **Validação na inicialização:** valide configurações e dependências logo no bootstrap da aplicação para falhar rápido antes de aceitar tráfego.
- **Observabilidade:** registre erros com `fmt.Errorf("...: %w", err)` preservando erros sentinela para checagens com `errors.Is` e `errors.As`.
- **Testes determinísticos:** execute `go vet ./...` e `go test -race ./...` em CI sem depender de serviços externos.

### Resumo de Símbolos Exportados (Extraído do Código)

- **Tipos e interfaces:** `Config`, `Option`, `APIError`, `Disk`.
- **Opções `With*`:** `WithHTTPClient`.
- **Construtores e funções:** `New`.
- **Métodos principais:** `Error`, `Put`, `Get`, `Stat`, `Exists`, `Delete`, `List`, `SignedURL`.

### Checklist de Adoção

1. Adicione o módulo com `go get github.com/promovaweb/go-sdk/infra/storage/driver/supabase`.
2. Defina limites de timeout e retry compatíveis com o SLA do serviço consumidor.
3. Confirme que não há migrations SQL pendentes para este módulo.
4. Cubra o caminho feliz e o tratamento de erros com testes offline usando `GOWORK=off go test -race ./...`.

### Comandos Úteis de Verificação

```bash
cd infra/storage/driver/supabase && GOWORK=off go vet ./...
cd infra/storage/driver/supabase && GOWORK=off go test -race -count=1 ./...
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
