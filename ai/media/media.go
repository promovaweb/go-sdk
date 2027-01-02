// Package media fornece contratos agnosticos e implementacao OpenAI-compativel
// em biblioteca padrao pura para geracao e edicao de imagens, analise de visao,
// transcricao de audio e sintese de voz (Text-to-Speech).
package media

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"

	"github.com/promovaweb/go-sdk/ai"
)

// Erros sentinela retornados pelo pacote media.
var (
	ErrInvalidRequest = errors.New("media: invalid request")
	ErrEmptyAPIKey    = errors.New("media: api key is required")
	ErrEmptyPrompt    = errors.New("media: prompt is required")
	ErrEmptyImage     = errors.New("media: image is required")
	ErrEmptyAudio     = errors.New("media: audio is required")
	ErrEmptyText      = errors.New("media: input text is required")
)

// ImageGenerator define operacoes de geracao e edicao de imagens por IA.
type ImageGenerator interface {
	Generate(ctx context.Context, req ImageRequest) (ImageResult, error)
	Edit(ctx context.Context, req ImageEditRequest) (ImageResult, error)
}

// VisionAnalyzer analisa imagens a partir de bytes ou URL com um prompt textual.
type VisionAnalyzer interface {
	Analyze(ctx context.Context, req VisionRequest) (VisionResult, error)
}

// AudioTranscriber transcreve arquivos de audio em texto e segmentos temporais.
type AudioTranscriber interface {
	Transcribe(ctx context.Context, req TranscribeRequest) (TranscribeResult, error)
}

// SpeechSynthesizer converte texto em audio sintetizado (Text-to-Speech).
type SpeechSynthesizer interface {
	Synthesize(ctx context.Context, req SpeechRequest) (SpeechResult, error)
}

// ImageRequest descreve uma solicitacao de geracao de imagem.
type ImageRequest struct {
	Model          string            `json:"model,omitempty"`
	Prompt         string            `json:"prompt"`
	Size           string            `json:"size,omitempty"`
	Quality        string            `json:"quality,omitempty"`
	Style          string            `json:"style,omitempty"`
	ResponseFormat string            `json:"response_format,omitempty"`
	Metadata       map[string]string `json:"metadata,omitempty"`
}

// Clone retorna uma copia defensiva da requisicao.
func (r ImageRequest) Clone() ImageRequest {
	r.Metadata = maps.Clone(r.Metadata)
	return r
}

// ImageEditRequest descreve uma solicitacao de edicao de imagem existente.
type ImageEditRequest struct {
	Model          string            `json:"model,omitempty"`
	Prompt         string            `json:"prompt"`
	Image          []byte            `json:"image,omitempty"`
	ImageFilename  string            `json:"image_filename,omitempty"`
	Mask           []byte            `json:"mask,omitempty"`
	MaskFilename   string            `json:"mask_filename,omitempty"`
	Size           string            `json:"size,omitempty"`
	ResponseFormat string            `json:"response_format,omitempty"`
	Metadata       map[string]string `json:"metadata,omitempty"`
}

// Clone retorna uma copia defensiva da requisicao de edicao.
func (r ImageEditRequest) Clone() ImageEditRequest {
	r.Image = bytes.Clone(r.Image)
	r.Mask = bytes.Clone(r.Mask)
	r.Metadata = maps.Clone(r.Metadata)
	return r
}

// ImageResult representa uma imagem gerada ou editada.
type ImageResult struct {
	Bytes         []byte `json:"bytes,omitempty"`
	URL           string `json:"url,omitempty"`
	RevisedPrompt string `json:"revised_prompt,omitempty"`
	MimeType      string `json:"mime_type,omitempty"`
	Width         int    `json:"width,omitempty"`
	Height        int    `json:"height,omitempty"`
}

// Clone retorna uma copia defensiva do resultado de imagem.
func (r ImageResult) Clone() ImageResult {
	r.Bytes = bytes.Clone(r.Bytes)
	return r
}

// VisionRequest descreve uma solicitacao de analise visual de imagem.
type VisionRequest struct {
	Model      string            `json:"model,omitempty"`
	Prompt     string            `json:"prompt"`
	ImageBytes []byte            `json:"image_bytes,omitempty"`
	ImageURL   string            `json:"image_url,omitempty"`
	MimeType   string            `json:"mime_type,omitempty"`
	Detail     string            `json:"detail,omitempty"`
	MaxTokens  int               `json:"max_tokens,omitempty"`
	Metadata   map[string]string `json:"metadata,omitempty"`
}

// Clone retorna uma copia defensiva da requisicao de visao.
func (r VisionRequest) Clone() VisionRequest {
	r.ImageBytes = bytes.Clone(r.ImageBytes)
	r.Metadata = maps.Clone(r.Metadata)
	return r
}

// VisionResult contem a resposta textual e o uso de tokens da analise visual.
type VisionResult struct {
	Text  string   `json:"text"`
	Model string   `json:"model,omitempty"`
	Usage ai.Usage `json:"usage"`
}

// TranscribeRequest descreve uma solicitacao de transcricao de audio.
type TranscribeRequest struct {
	Model          string            `json:"model,omitempty"`
	Audio          []byte            `json:"audio,omitempty"`
	Filename       string            `json:"filename,omitempty"`
	Language       string            `json:"language,omitempty"`
	Prompt         string            `json:"prompt,omitempty"`
	ResponseFormat string            `json:"response_format,omitempty"`
	Temperature    *float64          `json:"temperature,omitempty"`
	Metadata       map[string]string `json:"metadata,omitempty"`
}

// Clone retorna uma copia defensiva da requisicao de transcricao.
func (r TranscribeRequest) Clone() TranscribeRequest {
	r.Audio = bytes.Clone(r.Audio)
	if r.Temperature != nil {
		t := *r.Temperature
		r.Temperature = &t
	}
	r.Metadata = maps.Clone(r.Metadata)
	return r
}

// TranscribeSegment representa um trecho temporizado da transcricao.
type TranscribeSegment struct {
	ID    int     `json:"id,omitempty"`
	Start float64 `json:"start"`
	End   float64 `json:"end"`
	Text  string  `json:"text"`
}

// TranscribeResult contem o texto transcrito, idioma, duracao e segmentos.
type TranscribeResult struct {
	Text            string              `json:"text"`
	Language        string              `json:"language,omitempty"`
	DurationSeconds float64             `json:"duration_seconds,omitempty"`
	Segments        []TranscribeSegment `json:"segments,omitempty"`
}

// Clone retorna uma copia defensiva do resultado de transcricao.
func (r TranscribeResult) Clone() TranscribeResult {
	r.Segments = slices.Clone(r.Segments)
	return r
}

// SpeechRequest descreve uma solicitacao de sintese de voz (Text-to-Speech).
type SpeechRequest struct {
	Model          string            `json:"model,omitempty"`
	Input          string            `json:"input"`
	Voice          string            `json:"voice,omitempty"`
	ResponseFormat string            `json:"response_format,omitempty"`
	Speed          *float64          `json:"speed,omitempty"`
	Metadata       map[string]string `json:"metadata,omitempty"`
}

// Clone retorna uma copia defensiva da requisicao de sintese de voz.
func (r SpeechRequest) Clone() SpeechRequest {
	if r.Speed != nil {
		s := *r.Speed
		r.Speed = &s
	}
	r.Metadata = maps.Clone(r.Metadata)
	return r
}

// SpeechResult contem o audio sintetizado e o seu MIME type.
type SpeechResult struct {
	Bytes    []byte `json:"bytes,omitempty"`
	MimeType string `json:"mime_type,omitempty"`
}

// Clone retorna uma copia defensiva do resultado de sintese de voz.
func (r SpeechResult) Clone() SpeechResult {
	r.Bytes = bytes.Clone(r.Bytes)
	return r
}

// APIError representa um erro retornado por uma API de midia ou de transporte,
// com redacao automatica de credenciais sensiveis.
type APIError struct {
	StatusCode int
	Type       string
	Code       string
	Param      string
	Message    string
	RequestID  string
	Err        error
}

// Error implementa a interface error.
func (e *APIError) Error() string {
	if e == nil {
		return ""
	}
	var parts []string
	if e.StatusCode > 0 {
		parts = append(parts, fmt.Sprintf("status=%d", e.StatusCode))
	}
	if e.Code != "" {
		parts = append(parts, fmt.Sprintf("code=%s", e.Code))
	} else if e.Type != "" {
		parts = append(parts, fmt.Sprintf("type=%s", e.Type))
	}
	if e.RequestID != "" {
		parts = append(parts, fmt.Sprintf("request_id=%s", e.RequestID))
	}
	msg := e.Message
	if msg == "" && e.Err != nil {
		msg = e.Err.Error()
	}
	if len(parts) == 0 {
		return fmt.Sprintf("media: %s", msg)
	}
	prefix := "media:"
	for _, p := range parts {
		prefix += " " + p
	}
	if msg == "" {
		return prefix
	}
	return fmt.Sprintf("%s: %s", prefix, msg)
}

// Unwrap retorna o erro subjacente para uso com errors.Is e errors.As.
func (e *APIError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// Retryable indica se o erro e transitorio (HTTP 429 ou 5xx).
func (e *APIError) Retryable() bool {
	if e == nil {
		return false
	}
	return e.StatusCode == http.StatusTooManyRequests || e.StatusCode >= 500
}
