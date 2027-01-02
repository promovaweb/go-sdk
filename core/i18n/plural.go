package i18n

import (
	"context"
	"maps"
)

// TN traduz uma chave pluralizada usando o locale do context.Context.
// Suporta as formas "<key>.zero", "<key>.one" e "<key>.other", injetando
// automaticamente {{count}} nos parâmetros de interpolação.
func (b *Bundle) TN(ctx context.Context, key string, count int64, params ...map[string]any) string {
	return b.TNFor(LocaleFromContext(ctx), key, count, params...)
}

// TNFor traduz uma chave pluralizada para o locale informado.
// Ordem de seleção:
//   - count == 0: tenta "<key>.zero", depois "<key>.other", depois "<key>".
//   - count == 1 ou count == -1: tenta "<key>.one", depois "<key>.other", depois "<key>".
//   - demais valores: tenta "<key>.other", depois "<key>".
func (b *Bundle) TNFor(locale, key string, count int64, params ...map[string]any) string {
	var candidates []string
	switch count {
	case 0:
		candidates = []string{key + ".zero", key + ".other", key}
	case 1, -1:
		candidates = []string{key + ".one", key + ".other", key}
	default:
		candidates = []string{key + ".other", key}
	}

	var tpl string
	found := false
	for _, k := range candidates {
		if val, ok := b.lookup(locale, k); ok {
			tpl = val
			found = true
			break
		}
	}
	if !found {
		return key
	}

	merged := make(map[string]any, 1)
	if len(params) > 0 && params[0] != nil {
		merged = make(map[string]any, len(params[0])+1)
		maps.Copy(merged, params[0])
	}
	if _, exists := merged["count"]; !exists {
		merged["count"] = count
	}
	return interpolate(tpl, merged)
}
