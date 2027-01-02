package memory

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/promovaweb/go-sdk/ai"
)

// Extractor extrai itens de memoria automaticamente a partir de mensagens de uma sessao.
type Extractor interface {
	Extract(ctx context.Context, subject Subject, messages []ai.Message) ([]MemoryItem, error)
}

// LLMExtractor implementa Extractor utilizando ai.StructuredOutput sobre um ai.Provider.
type LLMExtractor struct {
	provider ai.Provider
	model    string
}

// NewLLMExtractor cria um LLMExtractor sobre o ai.Provider informado.
func NewLLMExtractor(provider ai.Provider, model string) *LLMExtractor {
	return &LLMExtractor{
		provider: provider,
		model:    model,
	}
}

type extractedPayload struct {
	Items []extractedItem `json:"items"`
}

type extractedItem struct {
	Kind       string   `json:"kind"`
	Key        string   `json:"key,omitempty"`
	Content    string   `json:"content"`
	Confidence float64  `json:"confidence,omitempty"`
	Tags       []string `json:"tags,omitempty"`
}

var extractorJSONSchema = json.RawMessage(`{
	"type": "object",
	"properties": {
		"items": {
			"type": "array",
			"items": {
				"type": "object",
				"properties": {
					"kind": {"type": "string", "enum": ["fact", "preference", "episodic", "correction"]},
					"key": {"type": "string"},
					"content": {"type": "string"},
					"confidence": {"type": "number"},
					"tags": {"type": "array", "items": {"type": "string"}}
				},
				"required": ["kind", "content"]
			}
		}
	},
	"required": ["items"]
}`)

// Extract analisa as mensagens da sessao usando ai.StructuredOutput e converte
// o resultado em []MemoryItem associado ao sujeito informado.
func (e *LLMExtractor) Extract(ctx context.Context, subject Subject, messages []ai.Message) ([]MemoryItem, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if e == nil || e.provider == nil {
		return nil, ai.ErrNilProvider
	}
	if err := subject.Validate(); err != nil {
		return nil, err
	}
	if len(messages) == 0 {
		return []MemoryItem{}, nil
	}

	var transcript strings.Builder
	for _, msg := range messages {
		fmt.Fprintf(&transcript, "%s: %s\n", msg.Role, msg.Text())
	}

	req := ai.ChatRequest{
		Model: e.model,
		Messages: []ai.Message{
			ai.SystemMessage("Extraia fatos, preferências e episódios duráveis sobre o sujeito em JSON no formato {\"items\":[{\"kind\":\"fact|preference|episodic|correction\",\"key\":\"...\",\"content\":\"...\",\"confidence\":0.9,\"tags\":[\"...\"]}]}."),
			ai.UserMessage(fmt.Sprintf("Sujeito: %s/%s\nConversa:\n%s", subject.Kind, subject.ID, transcript.String())),
		},
		JSONSchema: extractorJSONSchema,
	}

	payload, _, err := ai.StructuredOutput[extractedPayload](ctx, e.provider, req)
	if err != nil {
		return nil, fmt.Errorf("memory: extract structured output: %w", err)
	}

	items := make([]MemoryItem, 0, len(payload.Items))
	for _, raw := range payload.Items {
		kind := MemoryKind(raw.Kind)
		if !kind.Valid() || strings.TrimSpace(raw.Content) == "" {
			continue
		}
		conf := raw.Confidence
		if conf <= 0 || conf > 1 {
			conf = 0.8
		}
		items = append(items, MemoryItem{
			SubjectKind: subject.Kind,
			SubjectID:   subject.ID,
			Kind:        kind,
			Key:         raw.Key,
			Content:     strings.TrimSpace(raw.Content),
			Confidence:  conf,
			Tags:        raw.Tags,
		})
	}
	return items, nil
}
