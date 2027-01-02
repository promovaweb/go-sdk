# `ai/media`: Imagens com IA, Visão, Transcrição e Voz

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/ai/media.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/ai/media)

O módulo `github.com/promovaweb/go-sdk/ai/media` (pacote `media`) fornece contratos agnósticos de provedor e uma implementação compatível com a API OpenAI, escrita exclusivamente com a biblioteca padrão do Go (sem dependências externas), para:

- **Geração e edição de imagens** (`ImageGenerator`: `Generate` e `Edit`);
- **Análise visual de imagens** (`VisionAnalyzer`: `Analyze`);
- **Transcrição de áudio com segmentos temporais** (`AudioTranscriber`: `Transcribe`);
- **Síntese de voz / Text-to-Speech** (`SpeechSynthesizer`: `Synthesize`);
- **Testes offline** com `MockClient` *thread-safe*.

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
go get github.com/promovaweb/go-sdk/ai/media
```

- **Módulo:** `github.com/promovaweb/go-sdk/ai/media`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `github.com/promovaweb/go-sdk/ai` e biblioteca padrão do Go (zero dependências externas).

---

## Arquitetura e Segurança

- **Contratos agnósticos:** cada capacidade (`ImageGenerator`, `VisionAnalyzer`, `AudioTranscriber`, `SpeechSynthesizer`) é uma interface pequena, permitindo trocar provedores ou injetar `MockClient` sem alterar regras de negócio.
- **Redação de segredos:** a `APIKey` é redigida automaticamente via `ai.RedactSecrets` antes de compor mensagens de erro em `*media.APIError`.
- **Retry seguro:** `*media.APIError.Retryable()` identifica falhas transitórias (HTTP `429` e `5xx`) para políticas de backoff.

---

## Exemplos de Uso

### 1. Configurar `OpenAIClient` e Gerar Imagem

```go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/promovaweb/go-sdk/ai"
	"github.com/promovaweb/go-sdk/ai/media"
)

func main() {
	client, err := media.NewOpenAIClient(media.Config{
		APIKey: ai.Secret(os.Getenv("OPENAI_API_KEY")),
		// BaseURL opcional (padrão: https://api.openai.com/v1)
	})
	if err != nil {
		panic(err)
	}

	img, err := client.Generate(context.Background(), media.ImageRequest{
		Prompt: "Ilustração minimalista de um farol ao amanhecer",
		Size:   "1024x1024",
	})
	if err != nil {
		panic(err)
	}

	fmt.Printf("Imagem: %dx%d (%s, %d bytes)\n", img.Width, img.Height, img.MimeType, len(img.Bytes))
}
```

### 2. Análise Visual (`VisionAnalyzer`) e Transcrição (`AudioTranscriber`)

```go
vis, err := client.Analyze(ctx, media.VisionRequest{
	Prompt:     "Resuma os principais elementos da imagem.",
	ImageBytes: pngBytes,
	MimeType:   "image/png",
})

tr, err := client.Transcribe(ctx, media.TranscribeRequest{
	Model:    "gpt-4o-transcribe",
	Audio:    mp3Bytes,
	Filename: "reuniao.mp3",
	Language: "pt",
})
fmt.Println(vis.Text, tr.Text, len(tr.Segments))
```

### 3. Testes Offline com `MockClient`

```go
mock := media.NewMockClient().
	WithTranscribeResult(media.TranscribeResult{
		Text:            "Resumo gravado em áudio.",
		Language:        "pt",
		DurationSeconds: 3.2,
		Segments: []media.TranscribeSegment{
			{Start: 0.0, End: 3.2, Text: "Resumo gravado em áudio."},
		},
	})

res, err := mock.Transcribe(context.Background(), media.TranscribeRequest{
	Audio: []byte("fake-audio"),
})
fmt.Println(err, res.Text)
```

---

## Referência Completa da API

### Interfaces e Métodos

| Interface | Métodos |
| --- | --- |
| `ImageGenerator` | `Generate(ctx, ImageRequest) (ImageResult, error)`, `Edit(ctx, ImageEditRequest) (ImageResult, error)` |
| `VisionAnalyzer` | `Analyze(ctx, VisionRequest) (VisionResult, error)` |
| `AudioTranscriber` | `Transcribe(ctx, TranscribeRequest) (TranscribeResult, error)` |
| `SpeechSynthesizer` | `Synthesize(ctx, SpeechRequest) (SpeechResult, error)` |

### Endpoints no `OpenAIClient`

- `POST /images/generations` (JSON) e `POST /images/edits` (`multipart/form-data`).
- `POST /chat/completions` com `image_url` (URL direta ou data URI base64).
- `POST /audio/transcriptions` (`multipart/form-data`, padrão `verbose_json` para segmentos).
- `POST /audio/speech` (JSON retornando bytes de áudio e `MimeType`).

### Erros

- **`*media.APIError`**: `StatusCode`, `Type`, `Code`, `Param`, `RequestID`, `Unwrap()` e `Retryable()`.

---

## Migrations SQL

Este módulo não possui `Migrations() fs.FS`.

---

## Testes Offline

```bash
cd ai/media && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---


---

## Guia de Integração e Boas Práticas

O módulo `ai/media` (`github.com/promovaweb/go-sdk/ai/media`) segue os padrões do Promovaweb Go SDK para facilitar adoção incremental, testes offline e baixo acoplamento entre camadas.

### Operação em Produção

- **Propagação de contexto:** passe sempre um `context.Context` com timeout ou cancelamento explícito nas chamadas de I/O, rede ou subprocessos.
- **Isolamento de credenciais:** carregue tokens, chaves e DSNs de variáveis de ambiente ou cofre de segredos; nunca versione credenciais no repositório.
- **Validação na inicialização:** valide configurações e dependências logo no bootstrap da aplicação para falhar rápido antes de aceitar tráfego.
- **Observabilidade:** registre erros com `fmt.Errorf("...: %w", err)` preservando erros sentinela para checagens com `errors.Is` e `errors.As`.
- **Testes determinísticos:** execute `go vet ./...` e `go test -race ./...` em CI sem depender de serviços externos.

### Resumo de Símbolos Exportados (Extraído do Código)

- **Tipos e interfaces:** `ImageGenerator`, `VisionAnalyzer`, `AudioTranscriber`, `SpeechSynthesizer`, `ImageRequest`, `ImageEditRequest`, `ImageResult`, `VisionRequest`, `VisionResult`, `TranscribeRequest`, `TranscribeSegment`, `TranscribeResult`, `SpeechRequest`, `SpeechResult`, `APIError`, `MockClient`, `Config`, `Option`.
- **Opções `With*`:** `WithHTTPClient`.
- **Construtores e funções:** `NewMockClient`, `NewOpenAIClient`.
- **Métodos principais:** `Clone`, `Error`, `Unwrap`, `Retryable`, `WithImageResult`, `WithImageEditResult`, `WithVisionResult`, `WithTranscribeResult`, `WithSpeechResult`, `WithError`, `WithGenerateFunc`, `WithEditFunc`, `WithAnalyzeFunc`, `WithTranscribeFunc`, `WithSynthesizeFunc`, `Generate`.

### Checklist de Adoção

1. Adicione o módulo com `go get github.com/promovaweb/go-sdk/ai/media`.
2. Defina limites de timeout e retry compatíveis com o SLA do serviço consumidor.
3. Confirme que não há migrations SQL pendentes para este módulo.
4. Cubra o caminho feliz e o tratamento de erros com testes offline usando `GOWORK=off go test -race ./...`.

### Comandos Úteis de Verificação

```bash
cd ai/media && GOWORK=off go vet ./...
cd ai/media && GOWORK=off go test -race -count=1 ./...
```

### Compatibilidade com Outros Módulos do SDK

- Integra-se naturalmente com `core/doctor` para verificações de saúde no startup.
- Pode ser combinado com `runtime/events` e `infra/notify` para alertas e auditoria de falhas operacionais.
- Mantém compatibilidade com execução isolada (`GOWORK=off`) e em workspace Go (`go.work`).

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.
