package scaffold

import (
	"strings"
	"text/template"
	"unicode"
)

// DefaultFuncMap retorna o mapa de funções embutidas disponíveis em templates
// de conteúdo e de caminhos de arquivo.
func DefaultFuncMap() template.FuncMap {
	return template.FuncMap{
		"lower":  Lower,
		"upper":  Upper,
		"slug":   Slug,
		"camel":  Camel,
		"pascal": Pascal,
		"snake":  Snake,
	}
}

// Lower converte a string para minúsculas.
func Lower(s string) string {
	return strings.ToLower(s)
}

// Upper converte a string para maiúsculas.
func Upper(s string) string {
	return strings.ToUpper(s)
}

// Slug converte a string para formato kebab-case em minúsculas.
func Slug(s string) string {
	words := splitWords(s)
	for i, w := range words {
		words[i] = strings.ToLower(w)
	}
	return strings.Join(words, "-")
}

// Snake converte a string para formato snake_case em minúsculas.
func Snake(s string) string {
	words := splitWords(s)
	for i, w := range words {
		words[i] = strings.ToLower(w)
	}
	return strings.Join(words, "_")
}

// Pascal converte a string para formato PascalCase.
func Pascal(s string) string {
	words := splitWords(s)
	var b strings.Builder
	for _, w := range words {
		b.WriteString(capitalizeWord(w))
	}
	return b.String()
}

// Camel converte a string para formato camelCase.
func Camel(s string) string {
	words := splitWords(s)
	if len(words) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(strings.ToLower(words[0]))
	for _, w := range words[1:] {
		b.WriteString(capitalizeWord(w))
	}
	return b.String()
}

func capitalizeWord(w string) string {
	runes := []rune(strings.ToLower(w))
	if len(runes) == 0 {
		return ""
	}
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

func splitWords(s string) []string {
	runes := []rune(strings.TrimSpace(s))
	if len(runes) == 0 {
		return nil
	}

	var words []string
	var cur []rune

	flush := func() {
		if len(cur) > 0 {
			words = append(words, string(cur))
			cur = cur[:0]
		}
	}

	for i, r := range runes {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			flush()
			continue
		}

		if len(cur) > 0 {
			prev := runes[i-1]
			if unicode.IsLower(prev) && unicode.IsUpper(r) {
				flush()
			} else if unicode.IsUpper(prev) && unicode.IsUpper(r) && i+1 < len(runes) && unicode.IsLower(runes[i+1]) {
				flush()
			}
		}

		cur = append(cur, r)
	}
	flush()

	return words
}
