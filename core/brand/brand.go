package brand

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Brand representa o modelo canônico de identidade visual e verbal de uma marca.
type Brand struct {
	Name       string     `json:"name"`
	Tagline    string     `json:"tagline,omitempty"`
	Palette    Palette    `json:"palette"`
	Typography Typography `json:"typography,omitempty"`
	Logos      Logos      `json:"logos,omitempty"`
	Voice      Voice      `json:"voice,omitempty"`
}

// Palette define os tokens de cores da marca em formato hexadecimal (#RGB ou #RRGGBB).
type Palette struct {
	Primary    string            `json:"primary"`
	Secondary  string            `json:"secondary,omitempty"`
	Accent     string            `json:"accent,omitempty"`
	Background string            `json:"background"`
	Surface    string            `json:"surface,omitempty"`
	Text       string            `json:"text"`
	TextMuted  string            `json:"text_muted,omitempty"`
	Success    string            `json:"success,omitempty"`
	Warning    string            `json:"warning,omitempty"`
	Error      string            `json:"error,omitempty"`
	Custom     map[string]string `json:"custom,omitempty"`
}

// Typography define as famílias tipográficas e escala base da marca.
type Typography struct {
	HeadingFont string  `json:"heading_font,omitempty"`
	BodyFont    string  `json:"body_font,omitempty"`
	MonoFont    string  `json:"mono_font,omitempty"`
	BaseSize    string  `json:"base_size,omitempty"`
	Scale       float64 `json:"scale,omitempty"`
}

// Logos reúne os caminhos ou URLs dos ativos de logotipo da marca.
type Logos struct {
	Light  string `json:"light,omitempty"`
	Dark   string `json:"dark,omitempty"`
	Icon   string `json:"icon,omitempty"`
	Social string `json:"social,omitempty"`
}

// Voice descreve o tom de voz e diretrizes editoriais da marca.
type Voice struct {
	Tone       string   `json:"tone,omitempty"`
	Guidelines []string `json:"guidelines,omitempty"`
}

// ValidationError representa uma inconsistência encontrada na validação da marca.
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// Error formata o erro de validação com o nome do campo e a mensagem.
func (e ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

// Validate verifica campos obrigatórios, formato hexadecimal das cores e contraste mínimo WCAG AA
// entre texto e fundo (e entre texto e superfície, quando informada).
func (b Brand) Validate() []ValidationError {
	var errs []ValidationError

	if strings.TrimSpace(b.Name) == "" {
		errs = append(errs, ValidationError{
			Field:   "name",
			Message: "campo obrigatório não pode ser vazio",
		})
	}

	requiredColors := []struct {
		field string
		value string
	}{
		{"palette.primary", b.Palette.Primary},
		{"palette.background", b.Palette.Background},
		{"palette.text", b.Palette.Text},
	}

	parsed := make(map[string]RGB, 10+len(b.Palette.Custom))

	for _, c := range requiredColors {
		if strings.TrimSpace(c.value) == "" {
			errs = append(errs, ValidationError{
				Field:   c.field,
				Message: "campo obrigatório não pode ser vazio",
			})
			continue
		}
		rgb, err := ParseHexColor(c.value)
		if err != nil {
			errs = append(errs, ValidationError{
				Field:   c.field,
				Message: err.Error(),
			})
			continue
		}
		parsed[c.field] = rgb
	}

	optionalColors := []struct {
		field string
		value string
	}{
		{"palette.secondary", b.Palette.Secondary},
		{"palette.accent", b.Palette.Accent},
		{"palette.surface", b.Palette.Surface},
		{"palette.text_muted", b.Palette.TextMuted},
		{"palette.success", b.Palette.Success},
		{"palette.warning", b.Palette.Warning},
		{"palette.error", b.Palette.Error},
	}

	for _, c := range optionalColors {
		if strings.TrimSpace(c.value) == "" {
			continue
		}
		rgb, err := ParseHexColor(c.value)
		if err != nil {
			errs = append(errs, ValidationError{
				Field:   c.field,
				Message: err.Error(),
			})
			continue
		}
		parsed[c.field] = rgb
	}

	if len(b.Palette.Custom) > 0 {
		keys := make([]string, 0, len(b.Palette.Custom))
		for k := range b.Palette.Custom {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		for _, k := range keys {
			val := b.Palette.Custom[k]
			if strings.TrimSpace(val) == "" {
				continue
			}
			if _, err := ParseHexColor(val); err != nil {
				errs = append(errs, ValidationError{
					Field:   "palette.custom." + k,
					Message: err.Error(),
				})
			}
		}
	}

	if textRGB, okText := parsed["palette.text"]; okText {
		if bgRGB, okBG := parsed["palette.background"]; okBG {
			if !MeetsAA(textRGB, bgRGB, false) {
				ratio := ContrastRatio(textRGB, bgRGB)
				errs = append(errs, ValidationError{
					Field:   "palette.text",
					Message: fmt.Sprintf("contraste insuficiente com palette.background (%.2f:1, mínimo WCAG AA 4.50:1)", ratio),
				})
			}
		}
		if surfaceRGB, okSurface := parsed["palette.surface"]; okSurface {
			if !MeetsAA(textRGB, surfaceRGB, false) {
				ratio := ContrastRatio(textRGB, surfaceRGB)
				errs = append(errs, ValidationError{
					Field:   "palette.surface",
					Message: fmt.Sprintf("contraste insuficiente com palette.text (%.2f:1, mínimo WCAG AA 4.50:1)", ratio),
				})
			}
		}
	}

	return errs
}

// ExportCSS gera um bloco :root { --brand-... } determinístico com as variáveis ordenadas.
func (b Brand) ExportCSS() string {
	vars := make(map[string]string)

	setIfNotEmpty := func(name, val string) {
		val = strings.TrimSpace(val)
		if val != "" {
			vars[name] = val
		}
	}

	setIfNotEmpty("--brand-color-primary", b.Palette.Primary)
	setIfNotEmpty("--brand-color-secondary", b.Palette.Secondary)
	setIfNotEmpty("--brand-color-accent", b.Palette.Accent)
	setIfNotEmpty("--brand-color-background", b.Palette.Background)
	setIfNotEmpty("--brand-color-surface", b.Palette.Surface)
	setIfNotEmpty("--brand-color-text", b.Palette.Text)
	setIfNotEmpty("--brand-color-text-muted", b.Palette.TextMuted)
	setIfNotEmpty("--brand-color-success", b.Palette.Success)
	setIfNotEmpty("--brand-color-warning", b.Palette.Warning)
	setIfNotEmpty("--brand-color-error", b.Palette.Error)

	for k, v := range b.Palette.Custom {
		cleanKey := sanitizeCSSKey(k)
		if cleanKey != "" {
			setIfNotEmpty("--brand-color-"+cleanKey, v)
		}
	}

	setIfNotEmpty("--brand-font-heading", b.Typography.HeadingFont)
	setIfNotEmpty("--brand-font-body", b.Typography.BodyFont)
	setIfNotEmpty("--brand-font-mono", b.Typography.MonoFont)
	setIfNotEmpty("--brand-font-size-base", b.Typography.BaseSize)
	if b.Typography.Scale > 0 {
		vars["--brand-font-scale"] = strconv.FormatFloat(b.Typography.Scale, 'f', -1, 64)
	}

	keys := make([]string, 0, len(vars))
	for k := range vars {
		keys = append(keys, k)
	}
	slices.Sort(keys)

	var sb strings.Builder
	sb.WriteString(":root {\n")
	for _, k := range keys {
		sb.WriteString("  ")
		sb.WriteString(k)
		sb.WriteString(": ")
		sb.WriteString(vars[k])
		sb.WriteString(";\n")
	}
	sb.WriteString("}\n")
	return sb.String()
}

func sanitizeCSSKey(k string) string {
	k = strings.ToLower(strings.TrimSpace(k))
	var sb strings.Builder
	for i := 0; i < len(k); i++ {
		ch := k[i]
		switch {
		case (ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9'):
			sb.WriteByte(ch)
		case ch == '-' || ch == '_' || ch == ' ':
			sb.WriteByte('-')
		}
	}
	return strings.Trim(sb.String(), "-")
}

// ExportJSON serializa o modelo de marca em JSON indentado.
func (b Brand) ExportJSON() ([]byte, error) {
	return json.MarshalIndent(b, "", "  ")
}
