package media

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/ai"
)

const (
	// DefaultBaseURL e o endpoint padrao compativel com a API OpenAI.
	DefaultBaseURL = "https://api.openai.com/v1"

	defaultImageModel      = "gpt-image-1"
	defaultVisionModel     = "gpt-4o-mini"
	defaultTranscribeModel = "whisper-1"
	defaultSpeechModel     = "tts-1"
	defaultSpeechVoice     = "alloy"
	defaultSpeechFormat    = "mp3"
	defaultHTTPTimeout     = 120 * time.Second
)

// Config define a configuracao do OpenAIClient.
type Config struct {
	APIKey                 ai.Secret
	BaseURL                string
	Organization           string
	DefaultImageModel      string
	DefaultVisionModel     string
	DefaultTranscribeModel string
	DefaultSpeechModel     string
}

// Option configura opcoes adicionais do OpenAIClient.
type Option func(*OpenAIClient)

// WithHTTPClient injeta um *http.Client customizado no OpenAIClient.
func WithHTTPClient(client *http.Client) Option {
	return func(c *OpenAIClient) {
		if client != nil {
			c.httpClient = client
		}
	}
}

// OpenAIClient implementa ImageGenerator, VisionAnalyzer, AudioTranscriber e
// SpeechSynthesizer usando apenas a biblioteca padrao do Go.
type OpenAIClient struct {
	apiKey                 ai.Secret
	baseURL                string
	organization           string
	defaultImageModel      string
	defaultVisionModel     string
	defaultTranscribeModel string
	defaultSpeechModel     string
	httpClient             *http.Client
}

var (
	_ ImageGenerator    = (*OpenAIClient)(nil)
	_ VisionAnalyzer    = (*OpenAIClient)(nil)
	_ AudioTranscriber  = (*OpenAIClient)(nil)
	_ SpeechSynthesizer = (*OpenAIClient)(nil)
)

// NewOpenAIClient cria um cliente pronto para uso concorrente.
func NewOpenAIClient(cfg Config, opts ...Option) (*OpenAIClient, error) {
	if strings.TrimSpace(cfg.APIKey.Value()) == "" {
		return nil, ErrEmptyAPIKey
	}

	baseURL := strings.TrimSpace(cfg.BaseURL)
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	baseURL = strings.TrimRight(baseURL, "/")

	c := &OpenAIClient{
		apiKey:                 cfg.APIKey,
		baseURL:                baseURL,
		organization:           strings.TrimSpace(cfg.Organization),
		defaultImageModel:      firstNonEmpty(cfg.DefaultImageModel, defaultImageModel),
		defaultVisionModel:     firstNonEmpty(cfg.DefaultVisionModel, defaultVisionModel),
		defaultTranscribeModel: firstNonEmpty(cfg.DefaultTranscribeModel, defaultTranscribeModel),
		defaultSpeechModel:     firstNonEmpty(cfg.DefaultSpeechModel, defaultSpeechModel),
		httpClient:             &http.Client{Timeout: defaultHTTPTimeout},
	}

	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}

	return c, nil
}

// Generate gera uma imagem via POST /images/generations.
func (c *OpenAIClient) Generate(ctx context.Context, req ImageRequest) (ImageResult, error) {
	if strings.TrimSpace(req.Prompt) == "" {
		return ImageResult{}, fmt.Errorf("%w: %w", ErrInvalidRequest, ErrEmptyPrompt)
	}

	payload := struct {
		Model          string `json:"model"`
		Prompt         string `json:"prompt"`
		Size           string `json:"size,omitempty"`
		Quality        string `json:"quality,omitempty"`
		Style          string `json:"style,omitempty"`
		ResponseFormat string `json:"response_format,omitempty"`
	}{
		Model:          firstNonEmpty(req.Model, c.defaultImageModel),
		Prompt:         req.Prompt,
		Size:           req.Size,
		Quality:        req.Quality,
		Style:          req.Style,
		ResponseFormat: req.ResponseFormat,
	}

	body, err := c.doJSON(ctx, http.MethodPost, "/images/generations", payload)
	if err != nil {
		return ImageResult{}, err
	}

	return parseImageResponse(body)
}

// Edit edita uma imagem existente via POST /images/edits (multipart/form-data).
func (c *OpenAIClient) Edit(ctx context.Context, req ImageEditRequest) (ImageResult, error) {
	if strings.TrimSpace(req.Prompt) == "" {
		return ImageResult{}, fmt.Errorf("%w: %w", ErrInvalidRequest, ErrEmptyPrompt)
	}
	if len(req.Image) == 0 {
		return ImageResult{}, fmt.Errorf("%w: %w", ErrInvalidRequest, ErrEmptyImage)
	}

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)

	imgName := firstNonEmpty(req.ImageFilename, "image.png")
	imgPart, err := mw.CreateFormFile("image", imgName)
	if err != nil {
		return ImageResult{}, c.wrapError(0, "", err)
	}
	if _, err := imgPart.Write(req.Image); err != nil {
		return ImageResult{}, c.wrapError(0, "", err)
	}

	if len(req.Mask) > 0 {
		maskName := firstNonEmpty(req.MaskFilename, "mask.png")
		maskPart, err := mw.CreateFormFile("mask", maskName)
		if err != nil {
			return ImageResult{}, c.wrapError(0, "", err)
		}
		if _, err := maskPart.Write(req.Mask); err != nil {
			return ImageResult{}, c.wrapError(0, "", err)
		}
	}

	fields := map[string]string{
		"model":           firstNonEmpty(req.Model, c.defaultImageModel),
		"prompt":          req.Prompt,
		"size":            req.Size,
		"response_format": req.ResponseFormat,
	}
	for k, v := range fields {
		if v == "" {
			continue
		}
		if err := mw.WriteField(k, v); err != nil {
			return ImageResult{}, c.wrapError(0, "", err)
		}
	}

	if err := mw.Close(); err != nil {
		return ImageResult{}, c.wrapError(0, "", err)
	}

	body, _, err := c.doRaw(ctx, http.MethodPost, "/images/edits", mw.FormDataContentType(), &buf)
	if err != nil {
		return ImageResult{}, err
	}

	return parseImageResponse(body)
}

// Analyze envia uma imagem (bytes como data URI base64 ou URL) para POST /chat/completions.
func (c *OpenAIClient) Analyze(ctx context.Context, req VisionRequest) (VisionResult, error) {
	if strings.TrimSpace(req.Prompt) == "" {
		return VisionResult{}, fmt.Errorf("%w: %w", ErrInvalidRequest, ErrEmptyPrompt)
	}
	if len(req.ImageBytes) == 0 && strings.TrimSpace(req.ImageURL) == "" {
		return VisionResult{}, fmt.Errorf("%w: %w", ErrInvalidRequest, ErrEmptyImage)
	}

	imageURL := strings.TrimSpace(req.ImageURL)
	if len(req.ImageBytes) > 0 {
		mimeType := strings.TrimSpace(req.MimeType)
		if mimeType == "" {
			mimeType = http.DetectContentType(req.ImageBytes)
		}
		imageURL = fmt.Sprintf("data:%s;base64,%s", mimeType, base64.StdEncoding.EncodeToString(req.ImageBytes))
	}

	type imageURLObj struct {
		URL    string `json:"url"`
		Detail string `json:"detail,omitempty"`
	}
	type contentPart struct {
		Type     string       `json:"type"`
		Text     string       `json:"text,omitempty"`
		ImageURL *imageURLObj `json:"image_url,omitempty"`
	}
	type message struct {
		Role    string        `json:"role"`
		Content []contentPart `json:"content"`
	}
	payload := struct {
		Model     string    `json:"model"`
		Messages  []message `json:"messages"`
		MaxTokens int       `json:"max_tokens,omitempty"`
	}{
		Model: firstNonEmpty(req.Model, c.defaultVisionModel),
		Messages: []message{
			{
				Role: "user",
				Content: []contentPart{
					{Type: "text", Text: req.Prompt},
					{
						Type: "image_url",
						ImageURL: &imageURLObj{
							URL:    imageURL,
							Detail: req.Detail,
						},
					},
				},
			},
		},
		MaxTokens: req.MaxTokens,
	}

	body, err := c.doJSON(ctx, http.MethodPost, "/chat/completions", payload)
	if err != nil {
		return VisionResult{}, err
	}

	var parsed struct {
		Model   string `json:"model"`
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int64 `json:"prompt_tokens"`
			CompletionTokens int64 `json:"completion_tokens"`
			TotalTokens      int64 `json:"total_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return VisionResult{}, c.wrapError(0, "invalid vision response json", err)
	}

	var text string
	if len(parsed.Choices) > 0 {
		text = parsed.Choices[0].Message.Content
	}

	return VisionResult{
		Text:  text,
		Model: parsed.Model,
		Usage: ai.Usage{
			InputTokens:  parsed.Usage.PromptTokens,
			OutputTokens: parsed.Usage.CompletionTokens,
			TotalTokens:  parsed.Usage.TotalTokens,
		},
	}, nil
}

// Transcribe transcreve audio via POST /audio/transcriptions (multipart/form-data).
func (c *OpenAIClient) Transcribe(ctx context.Context, req TranscribeRequest) (TranscribeResult, error) {
	if len(req.Audio) == 0 {
		return TranscribeResult{}, fmt.Errorf("%w: %w", ErrInvalidRequest, ErrEmptyAudio)
	}

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)

	filename := firstNonEmpty(req.Filename, "audio.mp3")
	filePart, err := mw.CreateFormFile("file", filename)
	if err != nil {
		return TranscribeResult{}, c.wrapError(0, "", err)
	}
	if _, err := filePart.Write(req.Audio); err != nil {
		return TranscribeResult{}, c.wrapError(0, "", err)
	}

	responseFormat := firstNonEmpty(req.ResponseFormat, "verbose_json")
	fields := map[string]string{
		"model":           firstNonEmpty(req.Model, c.defaultTranscribeModel),
		"language":        req.Language,
		"prompt":          req.Prompt,
		"response_format": responseFormat,
	}
	if req.Temperature != nil {
		fields["temperature"] = strconv.FormatFloat(*req.Temperature, 'f', -1, 64)
	}
	for k, v := range fields {
		if v == "" {
			continue
		}
		if err := mw.WriteField(k, v); err != nil {
			return TranscribeResult{}, c.wrapError(0, "", err)
		}
	}

	if err := mw.Close(); err != nil {
		return TranscribeResult{}, c.wrapError(0, "", err)
	}

	body, _, err := c.doRaw(ctx, http.MethodPost, "/audio/transcriptions", mw.FormDataContentType(), &buf)
	if err != nil {
		return TranscribeResult{}, err
	}

	if responseFormat == "text" || responseFormat == "srt" || responseFormat == "vtt" {
		return TranscribeResult{Text: strings.TrimSpace(string(body))}, nil
	}

	var parsed struct {
		Text     string              `json:"text"`
		Language string              `json:"language"`
		Duration float64             `json:"duration"`
		Segments []TranscribeSegment `json:"segments"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return TranscribeResult{}, c.wrapError(0, "invalid transcription response json", err)
	}

	return TranscribeResult{
		Text:            parsed.Text,
		Language:        parsed.Language,
		DurationSeconds: parsed.Duration,
		Segments:        parsed.Segments,
	}, nil
}

// Synthesize converte texto em audio via POST /audio/speech.
func (c *OpenAIClient) Synthesize(ctx context.Context, req SpeechRequest) (SpeechResult, error) {
	if strings.TrimSpace(req.Input) == "" {
		return SpeechResult{}, fmt.Errorf("%w: %w", ErrInvalidRequest, ErrEmptyText)
	}

	format := firstNonEmpty(req.ResponseFormat, defaultSpeechFormat)
	payload := struct {
		Model          string   `json:"model"`
		Input          string   `json:"input"`
		Voice          string   `json:"voice"`
		ResponseFormat string   `json:"response_format,omitempty"`
		Speed          *float64 `json:"speed,omitempty"`
	}{
		Model:          firstNonEmpty(req.Model, c.defaultSpeechModel),
		Input:          req.Input,
		Voice:          firstNonEmpty(req.Voice, defaultSpeechVoice),
		ResponseFormat: format,
		Speed:          req.Speed,
	}

	raw, err := json.Marshal(payload)
	if err != nil {
		return SpeechResult{}, c.wrapError(0, "marshal speech request", err)
	}

	body, header, err := c.doRaw(ctx, http.MethodPost, "/audio/speech", "application/json", bytes.NewReader(raw))
	if err != nil {
		return SpeechResult{}, err
	}

	mimeType := strings.TrimSpace(header.Get("Content-Type"))
	if mediaType, _, parseErr := mime.ParseMediaType(mimeType); parseErr == nil && mediaType != "" {
		mimeType = mediaType
	}
	if mimeType == "" || mimeType == "application/octet-stream" {
		mimeType = speechFormatToMIME(format)
	}

	return SpeechResult{
		Bytes:    body,
		MimeType: mimeType,
	}, nil
}

func (c *OpenAIClient) doJSON(ctx context.Context, method, path string, payload any) ([]byte, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, c.wrapError(0, "marshal request", err)
	}
	body, _, err := c.doRaw(ctx, method, path, "application/json", bytes.NewReader(raw))
	return body, err
}

func (c *OpenAIClient) doRaw(ctx context.Context, method, path, contentType string, body io.Reader) ([]byte, http.Header, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return nil, nil, c.wrapError(0, "create request", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey.Value())
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if c.organization != "" {
		req.Header.Set("OpenAI-Organization", c.organization)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, nil, c.wrapError(0, "", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, c.wrapError(resp.StatusCode, "read response", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, nil, c.parseAPIError(resp.StatusCode, resp.Header.Get("X-Request-Id"), respBody)
	}

	return respBody, resp.Header, nil
}

func (c *OpenAIClient) parseAPIError(statusCode int, requestID string, body []byte) *APIError {
	var envelope struct {
		Error struct {
			Message string `json:"message"`
			Type    string `json:"type"`
			Param   string `json:"param"`
			Code    any    `json:"code"`
		} `json:"error"`
	}

	apiErr := &APIError{
		StatusCode: statusCode,
		RequestID:  requestID,
	}

	if err := json.Unmarshal(body, &envelope); err == nil && envelope.Error.Message != "" {
		apiErr.Message = c.redact(envelope.Error.Message)
		apiErr.Type = envelope.Error.Type
		apiErr.Param = envelope.Error.Param
		if envelope.Error.Code != nil {
			apiErr.Code = fmt.Sprint(envelope.Error.Code)
		}
		return apiErr
	}

	msg := strings.TrimSpace(string(body))
	if msg == "" {
		msg = http.StatusText(statusCode)
	}
	apiErr.Message = c.redact(msg)
	return apiErr
}

func (c *OpenAIClient) wrapError(statusCode int, message string, err error) *APIError {
	var redactedErr error
	if err != nil {
		redactedText := c.redact(err.Error())
		if redactedText != err.Error() {
			redactedErr = errors.New(redactedText)
		} else {
			redactedErr = err
		}
	}
	return &APIError{
		StatusCode: statusCode,
		Message:    c.redact(message),
		Err:        redactedErr,
	}
}

func (c *OpenAIClient) redact(text string) string {
	if text == "" {
		return ""
	}
	return ai.RedactSecrets(text, c.apiKey)
}

func parseImageResponse(body []byte) (ImageResult, error) {
	var parsed struct {
		Data []struct {
			B64JSON       string `json:"b64_json"`
			URL           string `json:"url"`
			RevisedPrompt string `json:"revised_prompt"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return ImageResult{}, &APIError{Message: "invalid image response json", Err: err}
	}
	if len(parsed.Data) == 0 {
		return ImageResult{}, &APIError{Message: "empty image response data"}
	}

	item := parsed.Data[0]
	res := ImageResult{
		URL:           item.URL,
		RevisedPrompt: item.RevisedPrompt,
	}

	if item.B64JSON != "" {
		raw, err := base64.StdEncoding.DecodeString(item.B64JSON)
		if err != nil {
			return ImageResult{}, &APIError{Message: "decode base64 image", Err: err}
		}
		res.Bytes = raw
		res.MimeType = http.DetectContentType(raw)
		if cfg, _, err := image.DecodeConfig(bytes.NewReader(raw)); err == nil {
			res.Width = cfg.Width
			res.Height = cfg.Height
		}
	} else if item.URL != "" {
		if ext := filepath.Ext(item.URL); ext != "" {
			if mt := mime.TypeByExtension(ext); mt != "" {
				res.MimeType = mt
			}
		}
	}

	return res, nil
}

func speechFormatToMIME(format string) string {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "mp3":
		return "audio/mpeg"
	case "opus":
		return "audio/opus"
	case "aac":
		return "audio/aac"
	case "flac":
		return "audio/flac"
	case "wav":
		return "audio/wav"
	case "pcm":
		return "audio/pcm"
	default:
		return "application/octet-stream"
	}
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
