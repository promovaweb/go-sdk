# `notify/driver/googlechat` — Driver Google Chat Webhooks para `notify`

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/notify/driver/googlechat.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/notify/driver/googlechat)

O pacote `notifygooglechat` implementa o contrato `notify.Channel` do módulo `infra/notify` sobre **Google Chat Incoming Webhooks**, com suporte a **Cards v2** ricos e **mensagens em texto simples**, utilizando **exclusivamente a biblioteca padrão do Go** (zero dependências externas).

Ele redige automaticamente credenciais sensíveis da `WebhookURL` (`?key=` e `&token=`) em qualquer erro retornado, evitando vazamento de segredos em logs ou relatórios de entrega.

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
go get github.com/promovaweb/go-sdk/infra/notify/driver/googlechat
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/notify/driver/googlechat`
- **Pacote:** `notifygooglechat`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** apenas `github.com/promovaweb/go-sdk/infra/notify` (biblioteca padrão pura).

---

## Uso Básico

```go
package main

import (
	"context"
	"log"
	"os"

	"github.com/promovaweb/go-sdk/infra/notify"
	notifygooglechat "github.com/promovaweb/go-sdk/infra/notify/driver/googlechat"
)

func main() {
	cfg := notifygooglechat.DefaultConfig(os.Getenv("GOOGLE_CHAT_WEBHOOK_URL"))
	cfg.ThreadKey = "alerts-prod"

	gchat, err := notifygooglechat.New(cfg)
	if err != nil {
		log.Fatal(err)
	}

	router, err := notify.NewRouter(gchat)
	if err != nil {
		log.Fatal(err)
	}

	_, err = router.Dispatch(
		context.Background(),
		notify.Recipient{ID: "ops", Name: "Equipe SRE"},
		notify.Notification{
			ID:       "ntf_01",
			Category: "deploy",
			Subject:  "Deploy em produção concluído",
			Body:     "A versão v2.4.0 está ativa em todas as instâncias.",
			Severity: notify.SeveritySuccess,
			Metadata: map[string]string{
				"ambiente": "producao",
				"versao":   "v2.4.0",
			},
		},
	)
	if err != nil {
		log.Fatal(err)
	}
}
```

---

## Segurança e Redação de URL

As URLs de webhook do Google Chat carregam parâmetros sensíveis (`?key=...&token=...`). O driver redige automaticamente esses parâmetros em qualquer erro de validação, rede ou resposta HTTP não-2xx.

---

## Testes

```bash
cd infra/notify/driver/googlechat && go vet ./... && go test -race -v ./...
```

---

## Arquitetura e Segurança

- **Isolamento de `go.mod`:** `infra/notify/driver/googlechat` possui dependências isoladas para que o módulo principal permaneça enxuto.
- **Credenciais e transporte:** segredos e tokens devem ser fornecidos via variáveis de ambiente ou `core/vault`, nunca versionados em código.
- **Erros e timeouts:** chamadas externas respeitam `context.Context` e clientes HTTP injetáveis para timeouts previsíveis e testes offline com `httptest.NewServer`.
- **Conformidade de contrato:** Canal Google Chat Webhook para `infra/notify`, intercambiável com implementações em memória nos testes unitários.

---

## Símbolos Exportados (Extraídos do Código)

- `type Config struct`
- `func DefaultConfig(webhookURL string) Config`
- `type Channel struct`
- `func New(cfg Config) (*Channel, error)`
- `func (c *Channel) Name() string`
- `func (c *Channel) Send(ctx context.Context, recipient notify.Recipient, n notify.Notification) error`

---

## Migrations SQL

Este submódulo não possui `Migrations() fs.FS`.

---

## Testes Offline

```bash
cd infra/notify/driver/googlechat && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---


---

## Guia de Integração e Boas Práticas

O módulo `infra/notify/driver/googlechat` (`github.com/promovaweb/go-sdk/infra/notify/driver/googlechat`) segue os padrões do Promovaweb Go SDK para facilitar adoção incremental, testes offline e baixo acoplamento entre camadas.

### Operação em Produção

- **Propagação de contexto:** passe sempre um `context.Context` com timeout ou cancelamento explícito nas chamadas de I/O, rede ou subprocessos.
- **Isolamento de credenciais:** carregue tokens, chaves e DSNs de variáveis de ambiente ou cofre de segredos; nunca versione credenciais no repositório.
- **Validação na inicialização:** valide configurações e dependências logo no bootstrap da aplicação para falhar rápido antes de aceitar tráfego.
- **Observabilidade:** registre erros com `fmt.Errorf("...: %w", err)` preservando erros sentinela para checagens com `errors.Is` e `errors.As`.
- **Testes determinísticos:** execute `go vet ./...` e `go test -race ./...` em CI sem depender de serviços externos.

### Resumo de Símbolos Exportados (Extraído do Código)

- **Tipos e interfaces:** `Config`, `Channel`.
- **Construtores e funções:** `DefaultConfig`, `New`.
- **Métodos principais:** `Name`, `Send`.

### Checklist de Adoção

1. Adicione o módulo com `go get github.com/promovaweb/go-sdk/infra/notify/driver/googlechat`.
2. Defina limites de timeout e retry compatíveis com o SLA do serviço consumidor.
3. Confirme que não há migrations SQL pendentes para este módulo.
4. Cubra o caminho feliz e o tratamento de erros com testes offline usando `GOWORK=off go test -race ./...`.

### Comandos Úteis de Verificação

```bash
cd infra/notify/driver/googlechat && GOWORK=off go vet ./...
cd infra/notify/driver/googlechat && GOWORK=off go test -race -count=1 ./...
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
