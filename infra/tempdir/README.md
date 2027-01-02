# `infra/tempdir`: Gerenciamento Seguro de Diretórios Temporários com TTL e Cotas

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/tempdir.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/tempdir)

O pacote `tempdir` oferece um gerenciador (`Manager`) de diretórios temporários isolados (`Scope`) com expiração por TTL, limites de espaço em bytes (por escopo e global), limpeza automática em cancelamento de contexto e varredura de diretórios órfãos — usando **apenas a biblioteca padrão do Go**.

## Visão Geral e Casos de Uso

Pipelines de conversão de vídeo, geração de PDFs, descompactação de arquivos e processamento de uploads frequentemente deixam lixo em `/tmp` quando ocorrem falhas, timeouts ou restarts abruptos.

O `infra/tempdir` resolve esse problema:

- **Escopos isolados por operação:** cada tarefa cria um `*Scope` com `Path`, `WriteFile`, `CreateFile`, `Mkdir`, `SizeBytes`, `Files` e `Close`.
- **Proteção contra path traversal:** caminhos relativos são validados antes de tocar o sistema de arquivos.
- **Controle de disco:** configure `WithMaxTotalBytes`, `WithMaxScopeBytes` e `WithDefaultTTL` para evitar que um worker encha o disco.
- **Testabilidade:** injete relógio customizado (`WithClock`) e checagem de PID (`WithPIDChecker`) para testar expiração e limpeza de órfãos sem `time.Sleep`.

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
go get github.com/promovaweb/go-sdk/infra/tempdir
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/tempdir`
- **Versão mínima do Go:** `go 1.27`
- **Dependências externas:** nenhuma (apenas biblioteca padrão do Go).

---

## Arquitetura e Segurança

- **Confinamento de caminho:** `Scope.Path(rel)` garante que o caminho resolvido permaneça dentro da raiz do escopo, bloqueando `..` e escapes.
- **Limpeza garantida:** `WithCloseOnCancel(true)` permite remover automaticamente os arquivos temporários quando o `context.Context` da operação é cancelado.
- **Cotas de armazenamento:** o `Manager` monitora o tamanho usado por escopo e no total, evitando exaustão de disco em cargas concorrentes.
- **Varredura de órfãos:** `SweepReport` resume quantos escopos expirados ou de processos mortos foram removidos.

---

## Exemplos de Uso

### 1. Setup Básico: Criando e Fechando um Escopo Temporário

```go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/promovaweb/go-sdk/infra/tempdir"
)

func main() {
	mgr, err := tempdir.NewManager(
		tempdir.WithDefaultTTL(15*time.Minute),
		tempdir.WithMaxTotalBytes(512<<20),
	)
	if err != nil {
		panic(err)
	}

	scope, err := mgr.NewScope(context.Background(), tempdir.WithLabel("upload-job"))
	if err != nil {
		panic(err)
	}
	defer scope.Close()

	if err := scope.WriteFile("dados.txt", []byte("conteúdo temporário"), 0o600); err != nil {
		panic(err)
	}

	size, err := scope.SizeBytes()
	if err != nil {
		panic(err)
	}
	fmt.Printf("Escopo ativo usando %d bytes\n", size)
}
```

### 2. Uso Avançado: Subdiretórios, Listagem e Cota por Escopo

```go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/promovaweb/go-sdk/infra/tempdir"
)

func main() {
	mgr, err := tempdir.NewManager(
		tempdir.WithRoot("/tmp/meu-app-work"),
		tempdir.WithCloseOnCancel(true),
	)
	if err != nil {
		panic(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	scope, err := mgr.NewScope(ctx,
		tempdir.WithLabel("export-batch"),
		tempdir.WithTTL(10*time.Minute),
		tempdir.WithScopeMaxBytes(64<<20),
	)
	if err != nil {
		panic(err)
	}
	defer scope.Close()

	if err := scope.Mkdir("frames"); err != nil {
		panic(err)
	}
	f, err := scope.CreateFile("frames/001.bin")
	if err != nil {
		panic(err)
	}
	_ = f.Close()

	files, err := scope.Files()
	if err != nil {
		panic(err)
	}
	fmt.Printf("Arquivos no escopo: %v\n", files)
}
```

### 3. Integração com `infra/media` e `infra/tools`

```go
package main

import (
	"context"

	"github.com/promovaweb/go-sdk/infra/media"
	"github.com/promovaweb/go-sdk/infra/tempdir"
)

func extrairAudioTemporario(ctx context.Context, mgr *tempdir.Manager, videoPath string) error {
	scope, err := mgr.NewScope(ctx, tempdir.WithLabel("audio-extract"))
	if err != nil {
		return err
	}
	defer scope.Close()

	audioOut, err := scope.Path("audio.mp3")
	if err != nil {
		return err
	}

	proc := media.NewVideoProcessor(media.ExecRunner{})
	return proc.ExtractAudio(ctx, videoPath, audioOut, "mp3")
}
```

---

## Referência Completa da API

### Configuração do `Manager` (`ManagerOption`)

- `Config`, `Manager`, `NewManager(opts ...ManagerOption) (*Manager, error)`
- `WithRoot(dir string) ManagerOption`
- `WithDefaultTTL(d time.Duration) ManagerOption`
- `WithMaxTotalBytes(n int64) ManagerOption`
- `WithMaxScopeBytes(n int64) ManagerOption`
- `WithCloseOnCancel(enabled bool) ManagerOption`
- `WithClock(fn func() time.Time) ManagerOption`
- `WithPIDChecker(fn func(int) bool) ManagerOption`

### Opções de Escopo (`ScopeOption`)

- `ScopeConfig`, `ScopeInfo`, `SweepReport`, `Stats`
- `WithLabel(label string) ScopeOption`
- `WithTTL(d time.Duration) ScopeOption`
- `WithScopeMaxBytes(n int64) ScopeOption`
- `WithScopeCloseOnCancel(enabled bool) ScopeOption`

### Métodos de `*Scope`

- `Path(rel string) (string, error)`
- `WriteFile(rel string, data []byte, perm fs.FileMode) error`
- `CreateFile(rel string) (*os.File, error)`
- `Mkdir(rel string) error`
- `SizeBytes() (int64, error)`
- `Files() ([]string, error)`
- `Close() error`

---

## Migrations SQL

Este módulo não possui `Migrations() fs.FS`.

---

## Testes Offline

```bash
cd infra/tempdir && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.
