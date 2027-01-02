# `ai/media` — Imagem, Visão, Transcrição e Síntese de Voz (TTS)

Contratos agnósticos e cliente OpenAI-compatível em biblioteca padrão pura (`stdlib`) para geração/edição de imagens, análise visual, transcrição de áudio e síntese de voz (TTS). Depende apenas de `github.com/promovaweb/go-sdk/ai`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/ai/media
```

## Quando usar e integrações

- **Quando usar**: gerar banners/imagens, editar imagens com máscara, analisar capturas/documentos com modelos de visão, transcrever áudio com timestamps ou sintetizar fala mantendo o domínio desacoplado do provedor.
- **Integrações recomendadas**:
  - `ai` para `ai.Secret` (redação de chaves), `ai.Usage` (contabilidade inteira) e `ai.RedactSecrets`.
  - `infra/tools` quando precisar de processamento local offline (`whisper`, `cwebp`, `avifenc`).
  - `infra/tempdir` para armazenar arquivos temporários de áudio/imagem com limpeza automática.

## Exemplo completo de uso

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/promovaweb/go-sdk/ai"
	"github.com/promovaweb/go-sdk/ai/media"
)

func main() {
	client, err := media.NewOpenAIClient(media.Config{
		APIKey:  ai.Secret(os.Getenv("OPENAI_API_KEY")),
		BaseURL: media.DefaultBaseURL,
	})
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	img, err := client.Generate(ctx, media.ImageRequest{
		Prompt: "Banner minimalista azul marinho com tipografia limpa",
		Size:   "1024x1024",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("imagem gerada: %d bytes (%dx%d)\n", len(img.Bytes), img.Width, img.Height)

	vis, err := client.Analyze(ctx, media.VisionRequest{
		Prompt:     "Descreva os elementos principais da imagem.",
		ImageBytes: img.Bytes,
		MimeType:   "image/png",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("visão: %s (tokens=%d)\n", vis.Text, vis.Usage.TotalTokens)

	speech, err := client.Synthesize(ctx, media.SpeechRequest{
		Text: "Imagem gerada e analisada com sucesso.",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("áudio TTS: %d bytes (%s)\n", len(speech.Bytes), speech.MimeType)
}
```

## Referência da API

### Erros sentinela

- `ErrInvalidRequest` — requisição inválida (frequentemente combinada via `%w`).
- `ErrEmptyAPIKey` — `Config.APIKey` vazio.
- `ErrEmptyPrompt` — prompt vazio em geração/edição de imagem ou visão.
- `ErrEmptyImage` — imagem ausente em edição ou análise visual.
- `ErrEmptyAudio` — áudio ausente em transcrição.
- `ErrEmptyText` — texto vazio em síntese de voz.

### Interfaces e contratos

- `ImageGenerator`: `Generate(ctx, ImageRequest) (ImageResult, error)` e `Edit(ctx, ImageEditRequest) (ImageResult, error)`.
- `VisionAnalyzer`: `Analyze(ctx, VisionRequest) (VisionResult, error)` (retorna `Text`, `Model`, `Usage ai.Usage`).
- `AudioTranscriber`: `Transcribe(ctx, TranscribeRequest) (TranscribeResult, error)` (retorna `Text`, `Language`, `DurationSeconds`, `Segments`).
- `SpeechSynthesizer`: `Synthesize(ctx, SpeechRequest) (SpeechResult, error)` (retorna `Bytes`, `MimeType`).

### Cliente OpenAI-compatível e Mock

- `DefaultBaseURL = "https://api.openai.com/v1"`.
- `Config`: `APIKey ai.Secret`, `BaseURL`, `Organization`, `DefaultImageModel` (`gpt-image-1`), `DefaultVisionModel` (`gpt-4o-mini`), `DefaultTranscribeModel` (`whisper-1`), `DefaultSpeechModel` (`tts-1`).
- `NewOpenAIClient(cfg Config, opts ...Option) (*OpenAIClient, error)` com `WithHTTPClient(client *http.Client)`.
- Endpoints mapeados:
  - `Generate` -> `POST /images/generations`
  - `Edit` -> `POST /images/edits` (`multipart/form-data`)
  - `Analyze` -> `POST /chat/completions` (`image_url`)
  - `Transcribe` -> `POST /audio/transcriptions` (`multipart/form-data`)
  - `Synthesize` -> `POST /audio/speech`
- `NewMockClient()` — implementação thread-safe em memória para testes offline (`With*Result`, `With*Func`, `WithError`, `*Calls()`, `Reset()`).

### Segurança

- `*APIError` inclui `StatusCode`, `Type`, `Code`, `RequestID`, `Unwrap()`, `Retryable()` e redige automaticamente a `APIKey` via `ai.RedactSecrets`.
- Métodos `Clone()` nas structs de requisição/resultado protegem slices e metadados contra mutação concorrente.

## Links

- README: https://github.com/promovaweb/go-sdk/blob/main/ai/media/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/ai-media.md
