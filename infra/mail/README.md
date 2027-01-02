# `infra/mail` — Envio de E-mails Transacionais em Go Puro

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/mail.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/mail)

O pacote `mail` fornece uma abstração limpa e idiomática para envio de e-mails transacionais, geração de mensagens MIME, renderização de templates (`text/template` e `html/template`) e testes 100% offline, construído **exclusivamente com a biblioteca padrão do Go** (zero dependências externas).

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
go get github.com/promovaweb/go-sdk/infra/mail
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/mail`
- **Versão mínima do Go:** `go 1.27`
- **Dependências externas:** nenhuma (biblioteca padrão pura do Go).

---

## Arquitetura e Segurança

- **Bloqueio de Header Injection:** `Message.Validate()` rejeita `\r` ou `\n` em remetente, destinatários, assunto, cabeçalhos customizados e nomes de anexos (`ErrHeaderInjection`).
- **Validação RFC 5322:** endereços passam por `net/mail.ParseAddress`.
- **Cópia defensiva:** `Message.Clone()` isola slices e mapas antes do envio.
- **Testabilidade offline:** `MemoryMailer` captura mensagens em memória e `SMTPMailer` aceita `WithDialAndSend` para testes sem servidor SMTP real.

---

## Exemplos de Uso

### 1. Envio com `MemoryMailer`

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/infra/mail"
)

func main() {
	mailer := mail.NewMemoryMailer()
	res, err := mailer.Send(context.Background(), mail.Message{
		From:    "Acme <noreply@acme.com>",
		To:      []string{"Ana <ana@acme.com>"},
		Subject: "Bem-vinda à Acme",
		Text:    "Olá Ana, sua conta está ativa.",
		HTML:    "<p>Olá <strong>Ana</strong>, sua conta está ativa.</p>",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Message-ID:", res.MessageID)
}
```

### 2. Templates e `SMTPMailer`

```go
renderer := mail.NewTemplateRenderer()
_ = renderer.Register("reset-password",
	"Seu código é {{.Code}}.",
	"<p>Seu código é <strong>{{.Code}}</strong>.</p>",
)
msg, _ := renderer.RenderMessage("reset-password", map[string]string{"Code": "918273"}, mail.Message{
	From:    "Acme <noreply@acme.com>",
	To:      []string{"ana@acme.com"},
	Subject: "Recuperação de senha",
})
smtpMailer, _ := mail.NewSMTPMailer(mail.SMTPConfig{
	Host: "smtp.acme.com", Port: 587, Username: "apikey", Password: "secret",
})
_, _ = smtpMailer.Send(context.Background(), msg)
```

---

## Referência Completa da API

| Símbolo | Descrição |
| --- | --- |
| `Attachment` | `Filename`, `ContentType`, `Content []byte` |
| `Message` | `From`, `To`, `CC`, `BCC`, `ReplyTo`, `Subject`, `Text`, `HTML`, `Headers`, `Attachments` |
| `Result` | `MessageID`, `AcceptedAt` |
| `Mailer` | Interface `Send(ctx context.Context, msg Message) (Result, error)` |
| `SMTPConfig` | `Host`, `Port` (`587`), `Username`, `Password`, `Identity`, `TLSConfig`, `UseTLS`, `DialTimeout` |
| `BuildMIME(msg Message)` | Gera payload MIME (`text/plain`, `text/html`, `multipart/alternative` ou `multipart/mixed`) |
| `NewMemoryMailer()` | `Send`, `Messages`, `Last`, `Reset`, `SetError` |
| `NewSMTPMailer(cfg)` | Transport SMTP com `WithDialAndSend` |
| `NewTemplateRenderer()` | `Register`, `Render`, `RenderMessage` |

### Erros Sentinela

- `ErrMissingFrom`, `ErrMissingRecipients`, `ErrMissingSubject`, `ErrMissingBody`
- `ErrHeaderInjection`, `ErrInvalidAddress`, `ErrInvalidAttachment`, `ErrInvalidHeader`
- `ErrMissingSMTPHost`, `ErrTemplateNotFound`

---

## Migrations SQL

Este módulo não possui `Migrations() fs.FS`.

---

## Testes Offline

```bash
cd infra/mail && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---


---

## Guia de Integração e Boas Práticas

O módulo `infra/mail` (`github.com/promovaweb/go-sdk/infra/mail`) segue os padrões do Promovaweb Go SDK para facilitar adoção incremental, testes offline e baixo acoplamento entre camadas.

### Operação em Produção

- **Propagação de contexto:** passe sempre um `context.Context` com timeout ou cancelamento explícito nas chamadas de I/O, rede ou subprocessos.
- **Isolamento de credenciais:** carregue tokens, chaves e DSNs de variáveis de ambiente ou cofre de segredos; nunca versione credenciais no repositório.
- **Validação na inicialização:** valide configurações e dependências logo no bootstrap da aplicação para falhar rápido antes de aceitar tráfego.
- **Observabilidade:** registre erros com `fmt.Errorf("...: %w", err)` preservando erros sentinela para checagens com `errors.Is` e `errors.As`.
- **Testes determinísticos:** execute `go vet ./...` e `go test -race ./...` em CI sem depender de serviços externos.

### Resumo de Símbolos Exportados (Extraído do Código)

- **Tipos e interfaces:** `Attachment`, `Message`, `Result`, `Mailer`, `MemoryMailer`, `SMTPConfig`, `DialAndSendFunc`, `SMTPMailer`, `TemplateRenderer`.
- **Construtores e funções:** `NewMemoryMailer`, `BuildMIME`, `NewSMTPMailer`, `NewTemplateRenderer`.
- **Métodos principais:** `Validate`, `Clone`, `AllRecipients`, `Send`, `Messages`, `Last`, `Reset`, `SetError`, `WithDialAndSend`, `Register`, `Render`, `RenderMessage`.
- **Erros sentinela:** `ErrMissingSMTPHost`, `ErrTemplateNotFound`.

### Checklist de Adoção

1. Adicione o módulo com `go get github.com/promovaweb/go-sdk/infra/mail`.
2. Defina limites de timeout e retry compatíveis com o SLA do serviço consumidor.
3. Confirme que não há migrations SQL pendentes para este módulo.
4. Cubra o caminho feliz e o tratamento de erros com testes offline usando `GOWORK=off go test -race ./...`.

### Comandos Úteis de Verificação

```bash
cd infra/mail && GOWORK=off go vet ./...
cd infra/mail && GOWORK=off go test -race -count=1 ./...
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

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.
