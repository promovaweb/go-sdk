# Módulo `ai/media`

O módulo `github.com/promovaweb/go-sdk/ai/media` (pacote `media`) fornece contratos agnósticos e um cliente OpenAI-compatível em biblioteca padrão pura para processamento de imagens com IA, análise visual, transcrição de áudio e síntese de voz (Text-to-Speech).

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/ai/media
```

- **Import path:** `github.com/promovaweb/go-sdk/ai/media`
- **Go:** `1.27+`
- **Dependências:** `github.com/promovaweb/go-sdk/ai` e biblioteca padrão do Go.

---

## Contratos e Tipos

- **`ImageGenerator`**: `Generate(ctx, ImageRequest) (ImageResult, error)` e `Edit(ctx, ImageEditRequest) (ImageResult, error)`. `ImageResult` expõe `Bytes`, `URL`, `RevisedPrompt`, `MimeType`, `Width` e `Height`.
- **`VisionAnalyzer`**: `Analyze(ctx, VisionRequest) (VisionResult, error)`, retornando texto, modelo e `ai.Usage`.
- **`AudioTranscriber`**: `Transcribe(ctx, TranscribeRequest) (TranscribeResult, error)`, retornando `Text`, `Language`, `DurationSeconds` e `Segments` (`Start`, `End`, `Text`).
- **`SpeechSynthesizer`**: `Synthesize(ctx, SpeechRequest) (SpeechResult, error)`, retornando `Bytes` e `MimeType`.

---

## Configuração do `OpenAIClient`

`media.NewOpenAIClient(cfg, opts...)` cria um `*media.OpenAIClient` seguro para uso concorrente:

- **`Config.APIKey`**: chave da API (obrigatória; armazenada como `ai.Secret`).
- **`Config.BaseURL`**: endpoint base opcional (padrão `https://api.openai.com/v1`), útil para proxies ou provedores compatíveis.
- **`Config.Organization`**: cabeçalho `OpenAI-Organization` opcional.
- **`DefaultImageModel` / `DefaultVisionModel` / `DefaultTranscribeModel` / `DefaultSpeechModel`**: modelos padrão opcionais.
- **`WithHTTPClient(*http.Client)`**: opção para injetar um cliente HTTP customizado.

### Endpoints Utilizados

- `POST /images/generations` e `POST /images/edits` (`multipart/form-data`);
- `POST /chat/completions` com `image_url` (data URI base64 ou URL) para visão;
- `POST /audio/transcriptions` (`multipart/form-data` com `response_format=verbose_json` por padrão para retornar segmentos);
- `POST /audio/speech` para Text-to-Speech.

---

## Testes Offline e Segurança

- **`MockClient`**: implementação thread-safe em memória das quatro interfaces, com configuração fluente (`WithImageResult`, `WithVisionResult`, `WithTranscribeResult`, `WithSpeechResult`, callbacks customizados) e registro de chamadas para testes unitários.
- **`*APIError`**: expõe `StatusCode`, `Type`, `Code`, `Param`, `RequestID`, `Unwrap()` e `Retryable()` (HTTP 429 e 5xx), com redação automática de `APIKey` via `ai.RedactSecrets`.

```bash
cd ai/media && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```
