package sharelinks

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"time"
)

// Scope define o nível de permissão concedido por um ShareLink.
type Scope string

const (
	ScopeRead     Scope = "read"
	ScopeComment  Scope = "comment"
	ScopeAccept   Scope = "accept"
	ScopeDownload Scope = "download"
)

// Valid informa se o escopo pertence ao conjunto suportado.
func (s Scope) Valid() bool {
	switch s {
	case ScopeRead, ScopeComment, ScopeAccept, ScopeDownload:
		return true
	default:
		return false
	}
}

// Erros sentinela do módulo core/sharelinks.
var (
	ErrNotFound         = errors.New("sharelinks: link não encontrado")
	ErrRevoked          = errors.New("sharelinks: link revogado")
	ErrExpired          = errors.New("sharelinks: link expirado")
	ErrMaxViewsReached  = errors.New("sharelinks: limite máximo de visualizações atingido")
	ErrPasswordRequired = errors.New("sharelinks: senha obrigatória para acessar este link")
	ErrInvalidPassword  = errors.New("sharelinks: senha inválida")
	ErrScopeMismatch    = errors.New("sharelinks: escopo do link insuficiente para esta operação")
	ErrInvalidInput     = errors.New("sharelinks: entrada inválida")
	ErrNilDB            = errors.New("sharelinks: conexão *sql.DB é nula")
)

// ShareLink representa um link público compartilhável com escopo e controles.
type ShareLink struct {
	ID           string            `json:"id"`
	TenantID     string            `json:"tenant_id"`
	TokenHash    string            `json:"token_hash"`
	ResourceType string            `json:"resource_type"`
	ResourceID   string            `json:"resource_id"`
	Scope        Scope             `json:"scope"`
	PasswordHash string            `json:"-"`
	MaxViews     int64             `json:"max_views"`
	ViewCount    int64             `json:"view_count"`
	ExpiresAt    *time.Time        `json:"expires_at,omitempty"`
	RevokedAt    *time.Time        `json:"revoked_at,omitempty"`
	CreatedBy    string            `json:"created_by,omitempty"`
	Metadata     map[string]string `json:"metadata,omitempty"`
	CreatedAt    time.Time         `json:"created_at"`
}

// AccessLog registra uma tentativa de acesso (permitida ou negada) a um ShareLink.
type AccessLog struct {
	ID         string    `json:"id"`
	TenantID   string    `json:"tenant_id"`
	LinkID     string    `json:"link_id"`
	IP         string    `json:"ip,omitempty"`
	UserAgent  string    `json:"user_agent,omitempty"`
	Allowed    bool      `json:"allowed"`
	Reason     string    `json:"reason,omitempty"`
	AccessedAt time.Time `json:"accessed_at"`
}

// CreateInput reúne os parâmetros para criação de um novo ShareLink.
type CreateInput struct {
	ResourceType string            `json:"resource_type"`
	ResourceID   string            `json:"resource_id"`
	Scope        Scope             `json:"scope"`
	Password     string            `json:"-"`
	MaxViews     int64             `json:"max_views"`
	ExpiresAt    *time.Time        `json:"expires_at,omitempty"`
	Metadata     map[string]string `json:"metadata,omitempty"`
}

// ResolveInput reúne os metadados da tentativa de resolução pública do link.
type ResolveInput struct {
	Password  string `json:"-"`
	IP        string `json:"ip,omitempty"`
	UserAgent string `json:"user_agent,omitempty"`
}

// CloneMetadata devolve uma cópia defensiva do mapa de metadados.
func CloneMetadata(src map[string]string) map[string]string {
	if len(src) == 0 {
		return nil
	}
	dst := make(map[string]string, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

// CloneTime devolve uma cópia defensiva de um ponteiro de time.Time.
func CloneTime(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	v := t.UTC()
	return &v
}

// HashToken calcula o SHA-256 hexadecimal do token opaco.
func HashToken(plainToken string) string {
	sum := sha256.Sum256([]byte(plainToken))
	return hex.EncodeToString(sum[:])
}

// VerifyTokenHash compara um token em texto puro com um hash hexadecimal em tempo constante.
func VerifyTokenHash(plainToken, expectedHash string) bool {
	if plainToken == "" || expectedHash == "" {
		return false
	}
	got := HashToken(plainToken)
	return subtle.ConstantTimeCompare([]byte(got), []byte(expectedHash)) == 1
}

// HashPassword gera um hash SHA-256 salted no formato "<salt_hex>:<hash_hex>".
func HashPassword(password string) (string, error) {
	if password == "" {
		return "", nil
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	saltHex := hex.EncodeToString(salt)
	sum := sha256.Sum256([]byte(saltHex + ":" + password))
	return saltHex + ":" + hex.EncodeToString(sum[:]), nil
}

// VerifyPassword valida a senha em tempo constante contra o hash salted.
func VerifyPassword(password, storedHash string) bool {
	if storedHash == "" {
		return true
	}
	if password == "" {
		return false
	}
	saltHex, expectedHex, ok := strings.Cut(storedHash, ":")
	if !ok || saltHex == "" || expectedHex == "" {
		return false
	}
	sum := sha256.Sum256([]byte(saltHex + ":" + password))
	gotHex := hex.EncodeToString(sum[:])
	return subtle.ConstantTimeCompare([]byte(gotHex), []byte(expectedHex)) == 1
}

func generateOpaqueToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func generateID(prefix string) (string, error) {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return prefix + "_" + hex.EncodeToString(b), nil
}
