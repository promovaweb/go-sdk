package mail

import (
	"bytes"
	"errors"
	"fmt"
	htmltemplate "html/template"
	"strings"
	"sync"
	texttemplate "text/template"
)

// ErrTemplateNotFound is returned when a requested template name is not registered.
var ErrTemplateNotFound = errors.New("mail: template not found")

type templatePair struct {
	text *texttemplate.Template
	html *htmltemplate.Template
}

// TemplateRenderer renders named text/template and html/template email bodies.
type TemplateRenderer struct {
	mu        sync.RWMutex
	templates map[string]templatePair
}

// NewTemplateRenderer creates an empty TemplateRenderer.
func NewTemplateRenderer() *TemplateRenderer {
	return &TemplateRenderer{
		templates: make(map[string]templatePair),
	}
}

// Register parses and stores optional text and HTML templates under name.
func (r *TemplateRenderer) Register(name, textTmpl, htmlTmpl string) error {
	if strings.TrimSpace(name) == "" {
		return errors.New("mail: template name is required")
	}

	var pair templatePair
	if textTmpl != "" {
		t, err := texttemplate.New(name).Parse(textTmpl)
		if err != nil {
			return fmt.Errorf("mail: parse text template %q: %w", name, err)
		}
		pair.text = t
	}
	if htmlTmpl != "" {
		h, err := htmltemplate.New(name).Parse(htmlTmpl)
		if err != nil {
			return fmt.Errorf("mail: parse html template %q: %w", name, err)
		}
		pair.html = h
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	r.templates[name] = pair
	return nil
}

// Render executes the registered text and/or HTML templates for name using data.
func (r *TemplateRenderer) Render(name string, data any) (text, html string, err error) {
	r.mu.RLock()
	pair, ok := r.templates[name]
	r.mu.RUnlock()

	if !ok {
		return "", "", fmt.Errorf("%w: %q", ErrTemplateNotFound, name)
	}

	if pair.text != nil {
		var buf bytes.Buffer
		if err := pair.text.Execute(&buf, data); err != nil {
			return "", "", fmt.Errorf("mail: execute text template %q: %w", name, err)
		}
		text = buf.String()
	}

	if pair.html != nil {
		var buf bytes.Buffer
		if err := pair.html.Execute(&buf, data); err != nil {
			return "", "", fmt.Errorf("mail: execute html template %q: %w", name, err)
		}
		html = buf.String()
	}

	return text, html, nil
}

// RenderMessage renders the named template with data and returns a copy of base
// populated with the rendered Text and HTML bodies.
func (r *TemplateRenderer) RenderMessage(name string, data any, base Message) (Message, error) {
	text, html, err := r.Render(name, data)
	if err != nil {
		return Message{}, err
	}
	out := base.Clone()
	if text != "" {
		out.Text = text
	}
	if html != "" {
		out.HTML = html
	}
	return out, nil
}
