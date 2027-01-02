package supabase

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

var (
	// ErrMissingProjectRef indica que ProjectRef não foi informado no modo direto.
	ErrMissingProjectRef = errors.New("supabase: project ref is required")
	// ErrMissingPoolerHost indica que PoolerHost não foi informado nos modos Supavisor Pooler.
	ErrMissingPoolerHost = errors.New("supabase: pooler host is required")
	// ErrMissingPassword indica que Password não foi informada em PostgresConfig.
	ErrMissingPassword = errors.New("supabase: password is required")
	// ErrInvalidMode indica um modo de conexão Postgres inválido.
	ErrInvalidMode = errors.New("supabase: invalid connection mode")
	// ErrMissingDriverName indica que driverName está vazio em OpenPostgres.
	ErrMissingDriverName = errors.New("supabase: driver name is required")
	// ErrMissingProjectURL indica que nem ProjectURL nem ProjectRef foram informados em APIConfig.
	ErrMissingProjectURL = errors.New("supabase: project url or project ref is required")
	// ErrInvalidProjectURL indica que ProjectURL não é uma URL HTTP/HTTPS válida.
	ErrInvalidProjectURL = errors.New("supabase: invalid project url")
	// ErrMissingAPIKey indica que APIKey não foi informada em APIConfig.
	ErrMissingAPIKey = errors.New("supabase: api key is required")
	// ErrMissingTable indica que o nome da tabela está vazio.
	ErrMissingTable = errors.New("supabase: table name is required")
	// ErrMissingFunction indica que o nome da função RPC está vazio.
	ErrMissingFunction = errors.New("supabase: rpc function name is required")
	// ErrMissingFilters indica que Update ou Delete foi chamado sem filtros (proteção fail-closed).
	ErrMissingFilters = errors.New("supabase: at least one filter is required")
)

const redactedPlaceholder = "REDACTED"

// APIError representa um erro retornado pela Data API / PostgREST do Supabase,
// com redação automática de segredos (APIKey e BearerToken).
type APIError struct {
	StatusCode int
	Code       string
	Message    string
	Details    string
	Hint       string
	Body       string
}

// Error implementa a interface error.
func (e *APIError) Error() string {
	if e == nil {
		return "<nil>"
	}
	parts := []string{fmt.Sprintf("supabase api error (status %d)", e.StatusCode)}
	if e.Code != "" {
		parts = append(parts, fmt.Sprintf("code=%s", e.Code))
	}
	if e.Message != "" {
		parts = append(parts, e.Message)
	} else if e.Body != "" {
		parts = append(parts, e.Body)
	}
	if e.Details != "" {
		parts = append(parts, fmt.Sprintf("details=%s", e.Details))
	}
	if e.Hint != "" {
		parts = append(parts, fmt.Sprintf("hint=%s", e.Hint))
	}
	return strings.Join(parts, ": ")
}

func redactSecrets(input string, secrets ...string) string {
	if input == "" {
		return ""
	}
	out := input
	for _, secret := range secrets {
		if secret == "" {
			continue
		}
		out = strings.ReplaceAll(out, secret, redactedPlaceholder)
		if escaped := url.QueryEscape(secret); escaped != secret {
			out = strings.ReplaceAll(out, escaped, redactedPlaceholder)
		}
		if escaped := url.PathEscape(secret); escaped != secret {
			out = strings.ReplaceAll(out, escaped, redactedPlaceholder)
		}
	}
	return out
}
