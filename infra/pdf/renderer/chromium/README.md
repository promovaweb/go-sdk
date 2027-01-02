# `chromium`: Renderer Headless Local para `infra/pdf`

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/pdf/renderer/chromium.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/pdf/renderer/chromium)

O pacote `chromium` implementa a interface `pdf.Renderer` executando binários headless locais em servidores Linux (**Chromium**, **Google Chrome Headless**, **Playwright CLI** ou **Puppeteer CLI**), com `CommandRunner` injetável, **zero `sh -c`** e **100% testável offline** — usando apenas a biblioteca padrão do Go e `github.com/promovaweb/go-sdk/infra/pdf`.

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

## Instalação do Módulo Go

```bash
go get github.com/promovaweb/go-sdk/infra/pdf/renderer/chromium
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/pdf/renderer/chromium`
- **Versão mínima do Go:** `go 1.27`
- **Dependências Go:** `github.com/promovaweb/go-sdk/infra/pdf` + biblioteca padrão pura.

---

## Dependências de Servidor (Binários Headless)

O driver executa diretamente o binário instalado no sistema (sem shell `sh -c`). Instale pelo menos um dos engines suportados no ambiente de produção:

### Debian / Ubuntu (`apt`)

```bash
sudo apt-get update && sudo apt-get install -y chromium
```

### Alpine Linux / Containers (`apk`)

```bash
apk add --no-cache chromium
```

> Em containers Docker rodando como root ou sem namespace de usuário, habilite `NoSandbox: true` na `Config`.

### macOS (`brew`)

```bash
brew install --cask chromium
```

### Playwright CLI (`npx`)

```bash
npx playwright install --with-deps chromium
```

### Diagnóstico Programático

Use `chromium.CheckDependencies(nil)` na inicialização da aplicação para verificar quais binários estão disponíveis no host e obter dicas de instalação (`apt`, `apk`, `brew`, `npx`).

---

## Exemplo de Uso

```go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/promovaweb/go-sdk/infra/pdf"
	"github.com/promovaweb/go-sdk/infra/pdf/renderer/chromium"
)

func main() {
	renderer, err := chromium.New(chromium.Config{
		Engine:    chromium.EngineChromium,
		NoSandbox: true,
		Timeout:   60 * time.Second,
	})
	if err != nil {
		panic(err)
	}

	doc := pdf.NewDocument("Fatura #101").
		AddHeading(1, "Fatura #101").
		AddParagraph("Renderizado localmente com Chromium Headless.")

	data, err := doc.Render(context.Background(), renderer, pdf.DefaultPDFOptions())
	if err != nil {
		panic(err)
	}
	fmt.Printf("PDF gerado (%d bytes)\n", len(data))
}
```

---

## Testes Offline

Todos os testes utilizam `chromium.FakeRunner` (thread-safe) e não dependem de binários instalados ou rede:

```bash
cd infra/pdf/renderer/chromium && go vet ./... && go test -race -v ./...
```

---

## Arquitetura e Segurança

- **Isolamento de `go.mod`:** `infra/pdf/renderer/chromium` possui dependências isoladas para que o módulo principal permaneça enxuto.
- **Credenciais e transporte:** segredos e tokens devem ser fornecidos via variáveis de ambiente ou `core/vault`, nunca versionados em código.
- **Erros e timeouts:** chamadas externas respeitam `context.Context` e clientes HTTP injetáveis para timeouts previsíveis e testes offline com `httptest.NewServer`.
- **Conformidade de contrato:** Renderer Chromium/Playwright/Puppeteer para `infra/pdf`, intercambiável com implementações em memória nos testes unitários.

---

## Símbolos Exportados (Extraídos do Código)

- `type Engine string`
- `const DefaultTimeout = 60 * time.Second`
- `type CommandRunner interface`
- `type ExecRunner struct{}`
- `func (ExecRunner) LookPath(file string) (string, error)`
- `func (ExecRunner) Run(ctx context.Context, binary string, args []string) ([]byte, []byte, error)`
- `type FakeCall struct`
- `type FakeRunner struct`
- `func NewFakeRunner() *FakeRunner`
- `func (f *FakeRunner) SetPath(name, resolvedPath string)`
- `func (f *FakeRunner) SetRunFunc(fn func(ctx context.Context, binary string, args []string) ([]byte, []byte, error))`
- `func (f *FakeRunner) LookPath(file string) (string, error)`
- `func (f *FakeRunner) Run(ctx context.Context, binary string, args []string) ([]byte, []byte, error)`
- `func (f *FakeRunner) Calls() []FakeCall`
- `func (f *FakeRunner) Reset()`
- `type DependencyStatus struct`
- `func CheckDependencies(runner CommandRunner) []DependencyStatus`
- `type Config struct`

---

## Migrations SQL

Este submódulo não possui `Migrations() fs.FS`.

---

## Testes Offline

```bash
cd infra/pdf/renderer/chromium && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---

## Licença

Distribuído sob a licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.
