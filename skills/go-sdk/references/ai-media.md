# Usar `ai/media`

O módulo `github.com/promovaweb/go-sdk/ai/media` (pacote `media`) fornece contratos agnósticos e um cliente OpenAI-compatível em biblioteca padrão pura para geração/edição de imagens, análise visual, transcrição de áudio e síntese de voz (`go 1.27`, sem dependências externas além de `github.com/promovaweb/go-sdk/ai`).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/ai/media
```

## Interfaces e Tipos

- `ImageGenerator`: `Generate(ctx, ImageRequest) (ImageResult, error)` e `Edit(ctx, ImageEditRequest) (ImageResult, error)`. `ImageResult` traz `Bytes`, `URL`, `RevisedPrompt`, `MimeType`, `Width` e `Height`.
- `VisionAnalyzer`: `Analyze(ctx, VisionRequest) (VisionResult, error)` com `Text`, `Model` e `Usage` (`ai.Usage`).
- `AudioTranscriber`: `Transcribe(ctx, TranscribeRequest) (TranscribeResult, error)` com `Text`, `Language`, `DurationSeconds` e `Segments` (`Start`, `End`, `Text`).
- `SpeechSynthesizer`: `Synthesize(ctx, SpeechRequest) (SpeechResult, error)` com `Bytes` e `MimeType`.
- `*APIError`: erro estruturado com `StatusCode`, `Type`, `Code`, `RequestID`, `Unwrap()`, `Retryable()` e redação automática de `APIKey` via `ai.RedactSecrets`.

## Cliente OpenAI-compatível e Mock

- `NewOpenAIClient(Config{APIKey: ai.Secret(...), BaseURL: ...}, WithHTTPClient(...))`:
  - `Generate` -> `POST /images/generations`
  - `Edit` -> `POST /images/edits` (`multipart/form-data`)
  - `Analyze` -> `POST /chat/completions` com `image_url` (data URI base64 ou URL)
  - `Transcribe` -> `POST /audio/transcriptions` (`multipart/form-data`, `verbose_json` por padrão)
  - `Synthesize` -> `POST /audio/speech`
- `NewMockClient()`: implementação thread-safe em memória para testes offline, com `With*Result`, `With*Func`, `WithError`, `*Calls()` e `Reset()`.

## Verificação

```bash
cd ai/media && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```
