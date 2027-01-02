package agents

import (
	"bytes"
	"context"
	"fmt"
	"strings"

	"github.com/promovaweb/go-sdk/ai"
)

// AttachmentKind identifica o tipo de anexo multimodal enviado na entrada.
type AttachmentKind string

const (
	AttachmentImage AttachmentKind = "image"
	AttachmentAudio AttachmentKind = "audio"
	AttachmentPDF   AttachmentKind = "pdf"
	AttachmentFile  AttachmentKind = "file"
)

// InputAttachment representa um anexo multimodal (imagem, audio, PDF ou arquivo)
// enviado junto ao RunRequest antes de chamar o modelo.
type InputAttachment struct {
	Kind     AttachmentKind `json:"kind"`
	Name     string         `json:"name,omitempty"`
	MIMEType string         `json:"mime_type,omitempty"`
	URL      string         `json:"url,omitempty"`
	Data     []byte         `json:"data,omitempty"`
}

// Clone retorna uma copia defensiva do anexo.
func (a InputAttachment) Clone() InputAttachment {
	a.Data = bytes.Clone(a.Data)
	return a
}

// AttachmentProcessor converte um InputAttachment em uma ou mais ai.Part
// (por exemplo: transcricao de audio para ai.TextPart, extracao de texto de PDF
// para ai.TextPart, ou encaminhamento de imagem via ai.ImageURLPart).
type AttachmentProcessor interface {
	Process(ctx context.Context, att InputAttachment) ([]ai.Part, error)
}

// AttachmentProcessorFunc adapta uma funcao comum para a interface AttachmentProcessor.
type AttachmentProcessorFunc func(ctx context.Context, att InputAttachment) ([]ai.Part, error)

// Process executa a funcao adaptada.
func (fn AttachmentProcessorFunc) Process(ctx context.Context, att InputAttachment) ([]ai.Part, error) {
	return fn(ctx, att)
}

// DefaultAttachmentProcessor fornece processamento padrao seguro para anexos:
// imagens com URL viram ai.ImageURLPart; audios com Data viram ai.AudioPart;
// arquivos/PDFs com Data textual viram ai.TextPart.
type DefaultAttachmentProcessor struct{}

// Process converte o anexo em partes multimodais padrao do pacote ai.
func (DefaultAttachmentProcessor) Process(ctx context.Context, att InputAttachment) ([]ai.Part, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	switch att.Kind {
	case AttachmentImage:
		if att.URL != "" {
			return []ai.Part{ai.ImageURLPart(att.URL)}, nil
		}
		return []ai.Part{ai.Part{
			Type:     ai.PartImageURL,
			MIMEType: att.MIMEType,
			Data:     bytes.Clone(att.Data),
		}}, nil
	case AttachmentAudio:
		if len(att.Data) > 0 {
			return []ai.Part{ai.AudioPart(att.MIMEType, att.Data)}, nil
		}
		if att.URL != "" {
			return []ai.Part{ai.TextPart(fmt.Sprintf("[audio: %s]", att.URL))}, nil
		}
		return nil, nil
	case AttachmentPDF, AttachmentFile:
		label := att.Name
		if label == "" {
			label = string(att.Kind)
		}
		if len(att.Data) > 0 {
			return []ai.Part{ai.TextPart(fmt.Sprintf("[%s: %s]\n%s", att.Kind, label, strings.TrimSpace(string(att.Data))))}, nil
		}
		if att.URL != "" {
			return []ai.Part{ai.TextPart(fmt.Sprintf("[%s: %s (%s)]", att.Kind, label, att.URL))}, nil
		}
		return nil, nil
	default:
		if att.URL != "" {
			return []ai.Part{ai.TextPart(fmt.Sprintf("[attachment: %s]", att.URL))}, nil
		}
		return nil, nil
	}
}

func buildUserMessage(ctx context.Context, input string, attachments []InputAttachment, processor AttachmentProcessor) (ai.Message, error) {
	if len(attachments) == 0 {
		return ai.UserMessage(input), nil
	}
	if processor == nil {
		processor = DefaultAttachmentProcessor{}
	}

	parts := make([]ai.Part, 0, len(attachments)+1)
	if input != "" {
		parts = append(parts, ai.TextPart(input))
	}
	for _, att := range attachments {
		processed, err := processor.Process(ctx, att.Clone())
		if err != nil {
			return ai.Message{}, fmt.Errorf("agents: process attachment %q: %w", att.Name, err)
		}
		for _, p := range processed {
			parts = append(parts, p.Clone())
		}
	}

	return ai.Message{
		Role:  ai.RoleUser,
		Parts: parts,
	}, nil
}
