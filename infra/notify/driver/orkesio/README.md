# `notifyorkesio` — Driver da Orkesio para `infra/notify`

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/notify/driver/orkesio.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/notify/driver/orkesio)

O pacote `notifyorkesio` implementa a interface `notify.Channel` sobre a API da Orkesio (`*.orkesio.dev`) utilizando o conector oficial `connectors/orkesio` com autenticação por headers `token` e `inboxid`.

Ele formata automaticamente severidade, título e corpo da notificação e realiza o envio para WhatsApp e futuros canais suportados pela Orkesio, sem dependências externas além dos módulos do próprio `go-sdk`.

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

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/notify/driver/orkesio
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/notify/driver/orkesio`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** apenas `github.com/promovaweb/go-sdk/infra/notify` e `github.com/promovaweb/go-sdk/connectors/orkesio`.

---

## Uso Básico

```go
package main

import (
	"context"
	"log"

	"github.com/promovaweb/go-sdk/connectors/orkesio"
	"github.com/promovaweb/go-sdk/infra/notify"
	notifyorkesio "github.com/promovaweb/go-sdk/infra/notify/driver/orkesio"
)

func main() {
	client, err := orkesio.NewClient(
		orkesio.WithBaseURL("https://sua-instancia.orkesio.dev"),
		orkesio.WithToken(orkesio.NewSecret("seu-token-da-inbox")),
		orkesio.WithInboxID("sua-inbox-id"),
	)
	if err != nil {
		log.Fatal(err)
	}

	ch, err := notifyorkesio.New(notifyorkesio.Config{
		Client:        client,
		DefaultNumber: "5511999990000",
	})
	if err != nil {
		log.Fatal(err)
	}

	router, err := notify.NewRouter(ch)
	if err != nil {
		log.Fatal(err)
	}

	_, err = router.Dispatch(
		context.Background(),
		notify.Recipient{
			ID:       "usr_01",
			TenantID: "acme",
			Phone:    "5511988887777",
		},
		notify.Notification{
			ID:       "ntf_01",
			Subject:  "Fatura confirmada",
			Body:     "Recebemos o pagamento da fatura #1042.",
			Severity: notify.SeveritySuccess,
			Channels: []string{"orkesio"},
		},
	)
	if err != nil {
		log.Fatal(err)
	}
}
```

---

## Resolução de Destinatário

Ao enviar uma notificação, o canal resolve o destino na seguinte ordem de prioridade:

1. `Notification.Metadata["phone"]`
2. `Notification.Metadata["number"]`
3. `Recipient.Phone`
4. `Recipient.Address[Name]`, `Recipient.Address["orkesio"]` ou `Recipient.Address["whatsapp"]`
5. `Config.DefaultNumber`

Se nenhum destinatário for encontrado, `Send` retorna `ErrMissingRecipient`.

---

## Segurança

- Os headers `token` e `inboxid` são gerenciados pelo `*orkesio.Client` com `orkesio.Secret`.
- Erros HTTP retornados pela API da Orkesio são sanitizados para impedir vazamento de tokens ou credenciais em logs e mensagens de erro.

---

## Arquitetura e Segurança

- **Isolamento de `go.mod`:** `infra/notify/driver/orkesio` possui dependências isoladas para que o módulo principal permaneça enxuto.
- **Credenciais e transporte:** segredos e tokens devem ser fornecidos via variáveis de ambiente ou `core/vault`, nunca versionados em código.
- **Erros e timeouts:** chamadas externas respeitam `context.Context` e clientes HTTP injetáveis para timeouts previsíveis e testes offline com `httptest.NewServer`.
- **Conformidade de contrato:** Canal WhatsApp Orkesio para `infra/notify`, intercambiável com implementações em memória nos testes unitários.

---

## Símbolos Exportados (Extraídos do Código)

- `type Config struct`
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
cd infra/notify/driver/orkesio && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---


---

## Guia de Integração e Boas Práticas

O módulo `infra/notify/driver/orkesio` (`github.com/promovaweb/go-sdk/infra/notify/driver/orkesio`) segue os padrões do Promovaweb Go SDK para facilitar adoção incremental, testes offline e baixo acoplamento entre camadas.

### Operação em Produção

- **Propagação de contexto:** passe sempre um `context.Context` com timeout ou cancelamento explícito nas chamadas de I/O, rede ou subprocessos.
- **Isolamento de credenciais:** carregue tokens, chaves e DSNs de variáveis de ambiente ou cofre de segredos; nunca versione credenciais no repositório.
- **Validação na inicialização:** valide configurações e dependências logo no bootstrap da aplicação para falhar rápido antes de aceitar tráfego.
- **Observabilidade:** registre erros com `fmt.Errorf("...: %w", err)` preservando erros sentinela para checagens com `errors.Is` e `errors.As`.
- **Testes determinísticos:** execute `go vet ./...` e `go test -race ./...` em CI sem depender de serviços externos.

### Resumo de Símbolos Exportados (Extraído do Código)

- **Tipos e interfaces:** `Config`, `Channel`.
- **Construtores e funções:** `New`.
- **Métodos principais:** `Name`, `Send`.

### Checklist de Adoção

1. Adicione o módulo com `go get github.com/promovaweb/go-sdk/infra/notify/driver/orkesio`.
2. Defina limites de timeout e retry compatíveis com o SLA do serviço consumidor.
3. Confirme que não há migrations SQL pendentes para este módulo.
4. Cubra o caminho feliz e o tratamento de erros com testes offline usando `GOWORK=off go test -race ./...`.

### Comandos Úteis de Verificação

```bash
cd infra/notify/driver/orkesio && GOWORK=off go vet ./...
cd infra/notify/driver/orkesio && GOWORK=off go test -race -count=1 ./...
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
