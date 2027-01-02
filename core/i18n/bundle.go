package i18n

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"sort"
	"strings"
	"sync"
)

// Bundle armazena catálogos de mensagens por locale de forma thread-safe.
type Bundle struct {
	mu            sync.RWMutex
	defaultLocale string
	messages      map[string]map[string]string
}

// NewBundle cria um novo Bundle com o locale padrão normalizado.
// Se defaultLocale for vazio, utiliza "pt-BR".
func NewBundle(defaultLocale string) *Bundle {
	def := normalizeLocale(defaultLocale)
	if def == "" {
		def = "pt-BR"
	}
	return &Bundle{
		defaultLocale: def,
		messages:      make(map[string]map[string]string),
	}
}

// DefaultLocale retorna o locale padrão normalizado do bundle.
func (b *Bundle) DefaultLocale() string {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.defaultLocale
}

// LoadFS carrega arquivos <locale>.json encontrados no fs.FS informado.
// Arquivos JSON podem conter chaves planas ou objetos aninhados, que são
// achatados com ponto (ex.: "user.greeting").
func (b *Bundle) LoadFS(fsys fs.FS) error {
	if fsys == nil {
		return errors.New("i18n: fs.FS nil")
	}

	err := fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		if !strings.HasSuffix(strings.ToLower(d.Name()), ".json") {
			return nil
		}

		data, err := fs.ReadFile(fsys, path)
		if err != nil {
			return fmt.Errorf("i18n: falha ao ler %q: %w", path, err)
		}

		var raw map[string]any
		if err := json.Unmarshal(data, &raw); err != nil {
			return fmt.Errorf("i18n: json inválido em %q: %w", path, err)
		}

		locale := strings.TrimSuffix(d.Name(), ".json")
		if err := b.AddMessages(locale, raw); err != nil {
			return fmt.Errorf("i18n: falha ao adicionar mensagens de %q: %w", path, err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	return nil
}

// AddMessages adiciona ou mescla mensagens ao catálogo de um locale.
// Objetos aninhados (map[string]any) são achatados com separador ".".
func (b *Bundle) AddMessages(locale string, msgs map[string]any) error {
	loc := normalizeLocale(locale)
	if loc == "" {
		return errors.New("i18n: locale vazio")
	}

	flat := make(map[string]string, len(msgs))
	flattenMessages("", msgs, flat)

	b.mu.Lock()
	defer b.mu.Unlock()

	if b.messages[loc] == nil {
		b.messages[loc] = make(map[string]string, len(flat))
	}
	maps.Copy(b.messages[loc], flat)
	return nil
}

// Locales retorna a lista ordenada de locales carregados no bundle.
func (b *Bundle) Locales() []string {
	b.mu.RLock()
	defer b.mu.RUnlock()

	out := make([]string, 0, len(b.messages))
	for loc := range b.messages {
		out = append(out, loc)
	}
	sort.Strings(out)
	return out
}

// T traduz key usando o locale presente no context.Context (ou defaultLocale).
// Se params for fornecido, substitui placeholders {{var}} de forma segura.
func (b *Bundle) T(ctx context.Context, key string, params ...map[string]any) string {
	return b.TFor(LocaleFromContext(ctx), key, params...)
}

// TFor traduz key para o locale informado, aplicando a cadeia de fallback
// (ex.: pt-BR -> pt -> defaultLocale). Caso a chave não exista em nenhum
// catálogo, retorna a própria chave.
func (b *Bundle) TFor(locale, key string, params ...map[string]any) string {
	tpl, ok := b.lookup(locale, key)
	if !ok {
		return key
	}
	return interpolate(tpl, firstParams(params))
}

func (b *Bundle) lookup(locale, key string) (string, bool) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	for _, candidate := range b.fallbackChain(locale) {
		if catalog, ok := b.messages[candidate]; ok {
			if val, exists := catalog[key]; exists {
				return val, true
			}
		}
	}
	return "", false
}

func (b *Bundle) fallbackChain(locale string) []string {
	norm := normalizeLocale(locale)
	chain := make([]string, 0, 3)
	seen := make(map[string]struct{}, 3)

	add := func(l string) {
		if l == "" {
			return
		}
		if _, exists := seen[l]; !exists {
			seen[l] = struct{}{}
			chain = append(chain, l)
		}
	}

	if norm != "" {
		add(norm)
		if idx := strings.IndexByte(norm, '-'); idx > 0 {
			add(norm[:idx])
		}
	}
	add(b.defaultLocale)
	if idx := strings.IndexByte(b.defaultLocale, '-'); idx > 0 {
		add(b.defaultLocale[:idx])
	}
	return chain
}

func (b *Bundle) matchLocale(candidates ...string) string {
	b.mu.RLock()
	defer b.mu.RUnlock()

	for _, raw := range candidates {
		norm := normalizeLocale(raw)
		if norm == "" {
			continue
		}
		if _, ok := b.messages[norm]; ok {
			return norm
		}
		if idx := strings.IndexByte(norm, '-'); idx > 0 {
			base := norm[:idx]
			if _, ok := b.messages[base]; ok {
				return base
			}
			// Também tenta corresponder qualquer variante regional com o mesmo prefixo base.
			var matched []string
			for loaded := range b.messages {
				if strings.HasPrefix(loaded, base+"-") {
					matched = append(matched, loaded)
				}
			}
			if len(matched) > 0 {
				sort.Strings(matched)
				return matched[0]
			}
		}
	}
	return b.defaultLocale
}

func flattenMessages(prefix string, src map[string]any, dst map[string]string) {
	for k, v := range src {
		fullKey := k
		if prefix != "" {
			fullKey = prefix + "." + k
		}
		switch val := v.(type) {
		case string:
			dst[fullKey] = val
		case map[string]any:
			flattenMessages(fullKey, val, dst)
		default:
			dst[fullKey] = fmt.Sprint(val)
		}
	}
}

func normalizeLocale(raw string) string {
	s := strings.TrimSpace(strings.ReplaceAll(raw, "_", "-"))
	if s == "" {
		return ""
	}
	parts := strings.Split(s, "-")
	for i, p := range parts {
		if i == 0 {
			parts[i] = strings.ToLower(p)
		} else if len(p) == 2 {
			parts[i] = strings.ToUpper(p)
		} else {
			parts[i] = strings.ToLower(p)
		}
	}
	return strings.Join(parts, "-")
}

func firstParams(params []map[string]any) map[string]any {
	if len(params) == 0 {
		return nil
	}
	return params[0]
}

// interpolate substitui placeholders {{chave}} de forma segura, sem usar
// text/template (evitando injeção de código ou erro de sintaxe em runtime).
func interpolate(tpl string, params map[string]any) string {
	if len(params) == 0 || !strings.Contains(tpl, "{{") {
		return tpl
	}

	var out strings.Builder
	out.Grow(len(tpl))

	i := 0
	for i < len(tpl) {
		start := strings.Index(tpl[i:], "{{")
		if start < 0 {
			out.WriteString(tpl[i:])
			break
		}
		start += i
		end := strings.Index(tpl[start+2:], "}}")
		if end < 0 {
			out.WriteString(tpl[i:])
			break
		}
		end += start + 2

		out.WriteString(tpl[i:start])
		name := strings.TrimSpace(tpl[start+2 : end])
		if val, ok := params[name]; ok {
			out.WriteString(fmt.Sprint(val))
		} else {
			out.WriteString(tpl[start : end+2])
		}
		i = end + 2
	}
	return out.String()
}
