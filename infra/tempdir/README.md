# `infra/tempdir`: Gestão Automática de Diretórios Temporários

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/tempdir.svg)](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/tempdir)

O módulo `infra/tempdir` oferece gestão segura e determinística de diretórios temporários em disco usando apenas a biblioteca padrão do Go (`go 1.27`, zero dependências externas), com limpeza em **quatro camadas**, controle de cotas em bytes e proteção contra path traversal.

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

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/tempdir
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/tempdir`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** apenas biblioteca padrão do Go (zero `require` e zero `replace`)

---

## Limpeza em 4 Camadas

1. **Determinística (`Close` / `WithScope`):** `Scope.Close()` é idempotente e seguro para chamadas concorrentes. `Manager.WithScope` garante a remoção ao final da função, capturando inclusive eventuais panics e convertendo-os em erro.
2. **Reativa (`CloseOnCancel`):** quando habilitada, o cancelamento do `context.Context` fecha e remove o escopo automaticamente.
3. **Coletor de Lixo (`runtime.AddCleanup`):** cada `Scope` registra um cleanup no GC do Go 1.27 (`runtime.AddCleanup`) sem reter referência ao objeto, removendo o diretório caso o escopo seja descartado sem `Close()`.
4. **Pós-crash (`Sweep` / `StartReaper`):** cada escopo grava `.scope.json` com `PID`, `CreatedAt`, `ExpiresAt` e `Label`. `Sweep` e `StartReaper` removem escopos com TTL vencido ou cujo PID de origem não está mais ativo.

---

## Exemplo Completo

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/promovaweb/go-sdk/infra/tempdir"
)

func main() {
	mgr, err := tempdir.NewManager(
		tempdir.WithDefaultTTL(15*time.Minute),
		tempdir.WithMaxScopeBytes(10<<20),  // 10 MiB por escopo
		tempdir.WithMaxTotalBytes(100<<20), // 100 MiB no total
		tempdir.WithCloseOnCancel(true),
	)
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	stopReaper := mgr.StartReaper(ctx, 5*time.Minute)
	defer stopReaper()

	err = mgr.WithScope(ctx, func(s *tempdir.Scope) error {
		if err := s.WriteFile("saida/relatorio.txt", []byte("ok"), 0o600); err != nil {
			return err
		}
		files, err := s.Files()
		if err != nil {
			return err
		}
		fmt.Println("Arquivos no escopo:", files)
		return nil
	}, tempdir.WithLabel("relatorio-mensal"))
	if err != nil {
		log.Fatal(err)
	}
}
```

---

## Erros Sentinela

- `ErrQuotaExceeded`: operação ultrapassaria `MaxScopeBytes` ou `MaxTotalBytes`.
- `ErrPathTraversal`: caminho absoluto, byte nulo ou tentativa de escape (`../`).
- `ErrScopeClosed`: operação invocada após o fechamento do escopo.
- `ErrInvalidConfig`: parâmetro inválido fornecido ao `Manager` ou `Scope`.

---

## Licença

Distribuído sob a licença MIT.
