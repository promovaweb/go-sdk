// Package i18n fornece catálogos JSON de tradução, fallback de locale,
// interpolação segura, pluralização (zero/one/other), propagação via
// context.Context, middleware net/http (incluindo parser RFC 9110 de
// Accept-Language) e formatação localizada de moeda (int64, sem float64) e data.
//
// O módulo utiliza exclusivamente a biblioteca padrão do Go (zero dependências
// externas, zero replace).
package i18n
