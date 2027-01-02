# `ai/media` — Imagem, Visão, Transcrição e Síntese de Voz (TTS)

## Visão Geral e Casos de Uso

O pacote `ai/media` define contratos agnósticos para mídia com IA — `ImageGenerator`, `VisionAnalyzer`, `AudioTranscriber` e `SpeechSynthesizer` — junto com implementação OpenAI-compatível (`openai.go`) e mock offline (`mock.go`). É **stdlib pura**.

- **Termfy Go**: transcreve áudios locais, gera imagens e sintetiza voz em automações de CLI.
- **Full-Stack Go**: analisa imagens enviadas por usuários (`VisionRequest`) contabilizando `ai.Usage` em inteiros.
- **Laravel Go**: mantém domínio desacoplado do provedor usando interfaces pequenas e específicas.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/ai/media
```

Dependência interna: `github.com/promovaweb/go-sdk/ai`.

## Arquitetura e Segurança

- **Validação estrita de entrada**: erros sentinela explícitos (`ErrEmptyAPIKey`, `ErrEmptyPrompt`, `ErrEmptyImage`, `ErrEmptyAudio`, `ErrEmptyText`).
- **Cópias defensivas**: `ImageRequest.Clone()`, `ImageEditRequest.Clone()`, `ImageResult.Clone()`, `VisionRequest.Clone()`, `TranscribeRequest.Clone()` e `TranscribeResult.Clone()` protegem slices de bytes e metadados contra mutação acidental.

## Exemplos Completos de Código em Go

### Exemplo 1: Usar interfaces agnósticas de mídia

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/ai/media"
)

func generateBanner(ctx context.Context, gen media.ImageGenerator) (media.ImageResult, error) {
	return gen.Generate(ctx, media.ImageRequest{
		Prompt: "Banner minimalista azul marinho com tipografia limpa",
		Size:   "1024x1024",
	})
}

func main() {
	fmt.Println("interface ImageGenerator pronta para uso com OpenAI ou Mock")
}
```

## Referência Completa da API

### Erros sentinela

- `ErrInvalidRequest`, `ErrEmptyAPIKey`, `ErrEmptyPrompt`, `ErrEmptyImage`, `ErrEmptyAudio`, `ErrEmptyText`.

### Interfaces

- `ImageGenerator`: `Generate(ctx, ImageRequest) (ImageResult, error)`, `Edit(ctx, ImageEditRequest) (ImageResult, error)`.
- `VisionAnalyzer`: `Analyze(ctx, VisionRequest) (VisionResult, error)`.
- `AudioTranscriber`: `Transcribe(ctx, TranscribeRequest) (TranscribeResult, error)`.
- `SpeechSynthesizer`: `Synthesize(ctx, SpeechRequest) (SpeechResult, error)`.

### Tipos principais

- `ImageRequest`, `ImageEditRequest`, `ImageResult`.
- `VisionRequest`, `VisionResult` (`{Text, Model, Usage ai.Usage}`).
- `TranscribeRequest`, `TranscribeSegment`, `TranscribeResult`.
- `SpeechRequest`, `SpeechResult`.

## Testes Offline

```bash
cd ai && go test -race ./media/...
```

- Use os mocks de `ai/media/mock.go` para testar fluxos de imagem, visão, transcrição e TTS sem chamadas HTTP externas.
