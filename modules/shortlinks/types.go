package shortlinks

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Tópicos de eventos publicados no runtime/events.Bus.
const (
	TopicClicked        = "shortlinks.clicked"
	TopicContactClicked = "shortlinks.contact.clicked"
)

// Erros sentinela do módulo modules/shortlinks.
var (
	ErrNotFound         = errors.New("shortlinks: link não encontrado")
	ErrSlugExists       = errors.New("shortlinks: slug já existe neste domínio e tenant")
	ErrInvalidURL       = errors.New("shortlinks: URL inválida (apenas http ou https são permitidos)")
	ErrInvalidInput     = errors.New("shortlinks: dados de entrada inválidos")
	ErrExpired          = errors.New("shortlinks: link expirado")
	ErrNotStarted       = errors.New("shortlinks: link agendado ainda não iniciou")
	ErrMaxClicksReached = errors.New("shortlinks: limite máximo de cliques atingido")
	ErrPasswordRequired = errors.New("shortlinks: senha obrigatória para acessar este link")
	ErrInvalidPassword  = errors.New("shortlinks: senha inválida")
	ErrInactive         = errors.New("shortlinks: link inativo")
	ErrNilDB            = errors.New("shortlinks: conexão *sql.DB é nula")
)

// UTMParams representa os parâmetros de campanha UTM anexados automaticamente
// à URL de destino na resolução do link curto.
type UTMParams struct {
	Source   string `json:"source,omitempty"`
	Medium   string `json:"medium,omitempty"`
	Campaign string `json:"campaign,omitempty"`
	Term     string `json:"term,omitempty"`
	Content  string `json:"content,omitempty"`
}

// IsEmpty informa se nenhum parâmetro UTM foi definido.
func (u UTMParams) IsEmpty() bool {
	return u.Source == "" && u.Medium == "" && u.Campaign == "" && u.Term == "" && u.Content == ""
}

// DestinationVariant define uma variante de destino com peso para testes A/B.
type DestinationVariant struct {
	Key    string `json:"key"`
	URL    string `json:"url"`
	Weight int    `json:"weight"`
}

// DeviceTargets define URLs de destino específicas por categoria de dispositivo.
type DeviceTargets struct {
	IOS     string `json:"ios,omitempty"`
	Android string `json:"android,omitempty"`
	Desktop string `json:"desktop,omitempty"`
}

// ShortLink representa um link curto gerenciado dentro de um tenant.
type ShortLink struct {
	ID                  string               `json:"id"`
	TenantID            string               `json:"tenant_id"`
	Domain              string               `json:"domain,omitempty"`
	Slug                string               `json:"slug"`
	DestinationURL      string               `json:"destination_url"`
	StatusCode          int                  `json:"status_code"`
	Title               string               `json:"title,omitempty"`
	Tags                []string             `json:"tags,omitempty"`
	Active              bool                 `json:"active"`
	UTMs                UTMParams            `json:"utms,omitempty"`
	PreserveQueryParams bool                 `json:"preserve_query_params"`
	StartsAt            *time.Time           `json:"starts_at,omitempty"`
	ExpiresAt           *time.Time           `json:"expires_at,omitempty"`
	ExpiredURL          string               `json:"expired_url,omitempty"`
	MaxClicks           int64                `json:"max_clicks"`
	ClickCount          int64                `json:"click_count"`
	PasswordHash        string               `json:"-"`
	Variants            []DestinationVariant `json:"variants,omitempty"`
	DeviceTargets       DeviceTargets        `json:"device_targets,omitempty"`
	Metadata            map[string]string    `json:"metadata,omitempty"`
	CreatedBy           string               `json:"created_by,omitempty"`
	CreatedAt           time.Time            `json:"created_at"`
	UpdatedAt           time.Time            `json:"updated_at"`
}

// CreateInput reúne os parâmetros para criação de um novo ShortLink.
type CreateInput struct {
	Domain              string               `json:"domain,omitempty"`
	Slug                string               `json:"slug,omitempty"`
	DestinationURL      string               `json:"destination_url"`
	StatusCode          int                  `json:"status_code,omitempty"`
	Title               string               `json:"title,omitempty"`
	Tags                []string             `json:"tags,omitempty"`
	Active              *bool                `json:"active,omitempty"`
	UTMs                UTMParams            `json:"utms,omitempty"`
	PreserveQueryParams bool                 `json:"preserve_query_params"`
	StartsAt            *time.Time           `json:"starts_at,omitempty"`
	ExpiresAt           *time.Time           `json:"expires_at,omitempty"`
	ExpiredURL          string               `json:"expired_url,omitempty"`
	MaxClicks           int64                `json:"max_clicks,omitempty"`
	Password            string               `json:"-"`
	Variants            []DestinationVariant `json:"variants,omitempty"`
	DeviceTargets       DeviceTargets        `json:"device_targets,omitempty"`
	Metadata            map[string]string    `json:"metadata,omitempty"`
}

// UpdateInput reúne os campos mutáveis de um ShortLink existente.
type UpdateInput struct {
	Domain              *string               `json:"domain,omitempty"`
	Slug                *string               `json:"slug,omitempty"`
	DestinationURL      *string               `json:"destination_url,omitempty"`
	StatusCode          *int                  `json:"status_code,omitempty"`
	Title               *string               `json:"title,omitempty"`
	Tags                *[]string             `json:"tags,omitempty"`
	Active              *bool                 `json:"active,omitempty"`
	UTMs                *UTMParams            `json:"utms,omitempty"`
	PreserveQueryParams *bool                 `json:"preserve_query_params,omitempty"`
	StartsAt            *time.Time            `json:"starts_at,omitempty"`
	ClearStartsAt       bool                  `json:"clear_starts_at,omitempty"`
	ExpiresAt           *time.Time            `json:"expires_at,omitempty"`
	ClearExpiresAt      bool                  `json:"clear_expires_at,omitempty"`
	ExpiredURL          *string               `json:"expired_url,omitempty"`
	MaxClicks           *int64                `json:"max_clicks,omitempty"`
	Password            *string               `json:"-"`
	Variants            *[]DestinationVariant `json:"variants,omitempty"`
	DeviceTargets       *DeviceTargets        `json:"device_targets,omitempty"`
	Metadata            *map[string]string    `json:"metadata,omitempty"`
}

// ListFilter filtra a listagem administrativa de links curtos de um tenant.
type ListFilter struct {
	Domain string `json:"domain,omitempty"`
	Tag    string `json:"tag,omitempty"`
	Active *bool  `json:"active,omitempty"`
	Query  string `json:"query,omitempty"`
	Limit  int    `json:"limit,omitempty"`
	Offset int    `json:"offset,omitempty"`
}

// ContactLink representa um vínculo individualizado de rastreamento emitido
// para um contato específico (via query string ?tk=<token>).
type ContactLink struct {
	ID             string            `json:"id"`
	TenantID       string            `json:"tenant_id"`
	ShortLinkID    string            `json:"short_link_id"`
	Token          string            `json:"token"`
	ContactID      string            `json:"contact_id"`
	Channel        string            `json:"channel,omitempty"`
	CampaignID     string            `json:"campaign_id,omitempty"`
	CustomMetadata map[string]string `json:"custom_metadata,omitempty"`
	CreatedAt      time.Time         `json:"created_at"`
}

// ContactLinkInput reúne os dados para emitir uma URL rastreável por contato.
type ContactLinkInput struct {
	ContactID      string            `json:"contact_id"`
	Channel        string            `json:"channel,omitempty"`
	CampaignID     string            `json:"campaign_id,omitempty"`
	CustomMetadata map[string]string `json:"custom_metadata,omitempty"`
}

// ClickEvent registra todos os metadados de um clique identificado ou anônimo.
type ClickEvent struct {
	ID             string            `json:"id"`
	TenantID       string            `json:"tenant_id"`
	ShortLinkID    string            `json:"short_link_id"`
	ContactLinkID  string            `json:"contact_link_id,omitempty"`
	ContactID      string            `json:"contact_id,omitempty"`
	VisitorID      string            `json:"visitor_id"`
	Channel        string            `json:"channel,omitempty"`
	CampaignID     string            `json:"campaign_id,omitempty"`
	ClickedAt      time.Time         `json:"clicked_at"`
	IPHash         string            `json:"ip_hash,omitempty"`
	UserAgent      string            `json:"user_agent,omitempty"`
	Device         string            `json:"device"`
	OS             string            `json:"os"`
	Browser        string            `json:"browser"`
	Referrer       string            `json:"referrer,omitempty"`
	VariantKey     string            `json:"variant_key,omitempty"`
	UTMs           UTMParams         `json:"utms,omitempty"`
	CustomMetadata map[string]string `json:"custom_metadata,omitempty"`
}

// LinkStats agrega as métricas analíticas de cliques de um ShortLink.
type LinkStats struct {
	TotalClicks      int64            `json:"total_clicks"`
	UniqueVisitors   int64            `json:"unique_visitors"`
	IdentifiedClicks int64            `json:"identified_clicks"`
	AnonymousClicks  int64            `json:"anonymous_clicks"`
	ByDay            map[string]int64 `json:"by_day"`
	ByDevice         map[string]int64 `json:"by_device"`
	ByReferrer       map[string]int64 `json:"by_referrer"`
	ByChannel        map[string]int64 `json:"by_channel"`
	ByVariant        map[string]int64 `json:"by_variant"`
}

// ResolveRequest transporta o contexto da requisição de redirecionamento.
type ResolveRequest struct {
	TrackingToken string            `json:"tracking_token,omitempty"`
	VisitorID     string            `json:"visitor_id,omitempty"`
	Password      string            `json:"-"`
	IP            string            `json:"ip,omitempty"`
	UserAgent     string            `json:"user_agent,omitempty"`
	Referrer      string            `json:"referrer,omitempty"`
	Channel       string            `json:"channel,omitempty"`
	QueryParams   url.Values        `json:"query_params,omitempty"`
	Headers       map[string]string `json:"headers,omitempty"`
}

// ResolveResult descreve o destino final calculado por Service.Resolve.
type ResolveResult struct {
	TargetURL  string     `json:"target_url"`
	StatusCode int        `json:"status_code"`
	Link       ShortLink  `json:"link"`
	Click      ClickEvent `json:"click,omitempty"`
	Expired    bool       `json:"expired,omitempty"`
}

// RedirectRuleFunc permite sobrescrever dinamicamente a URL e o status HTTP de
// destino antes das regras padrão de DeviceTargets, Variants A/B e DestinationURL.
type RedirectRuleFunc func(ctx context.Context, link ShortLink, req ResolveRequest) (overrideURL string, overrideStatus int, ok bool)

// IsValidRedirectStatus informa se o código HTTP é um status de redirect suportado (301, 302, 307, 308).
func IsValidRedirectStatus(code int) bool {
	switch code {
	case http.StatusMovedPermanently, http.StatusFound, http.StatusTemporaryRedirect, http.StatusPermanentRedirect:
		return true
	default:
		return false
	}
}

// ValidateHTTPURL valida se rawURL é uma URL absoluta http ou https com host válido.
func ValidateHTTPURL(rawURL string) error {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return ErrInvalidURL
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Host == "" {
		return ErrInvalidURL
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return ErrInvalidURL
	}
	return nil
}

// NormalizeDomain padroniza um domínio opcional em letras minúsculas sem esquema ou barra final.
func NormalizeDomain(domain string) string {
	d := strings.ToLower(strings.TrimSpace(domain))
	d = strings.TrimPrefix(d, "https://")
	d = strings.TrimPrefix(d, "http://")
	d = strings.TrimSuffix(d, "/")
	if idx := strings.IndexByte(d, ':'); idx > 0 {
		// Remove porta padrão caso venha do header Host em alguns cenários,
		// preservando portas não padrão apenas se necessário. Aqui mantemos host:port consistente
		// apenas quando informado explicitamente; se for :80 ou :443, removemos.
		port := d[idx:]
		if port == ":80" || port == ":443" {
			d = d[:idx]
		}
	}
	return d
}

// HashIP calcula um digest SHA-256 hexadecimal irreversível para conformidade LGPD.
func HashIP(ip string) string {
	trimmed := strings.TrimSpace(ip)
	if trimmed == "" {
		return ""
	}
	sum := sha256.Sum256([]byte("shortlinks-ip:" + trimmed))
	return hex.EncodeToString(sum[:])
}

// HashPassword gera um hash SHA-256 com salt aleatório no formato "<salt_hex>:<hash_hex>".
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

// VerifyPassword compara uma senha em texto puro com o hash armazenado em tempo constante.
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

// ParseUserAgent extrai Device ("ios", "android", "mobile", "tablet", "desktop", "bot"),
// OS e Browser a partir da string User-Agent usando apenas stdlib.
func ParseUserAgent(ua string) (device, osName, browser string) {
	lower := strings.ToLower(strings.TrimSpace(ua))
	if lower == "" {
		return "desktop", "unknown", "unknown"
	}

	// OS detection
	switch {
	case strings.Contains(lower, "iphone") || strings.Contains(lower, "ipad") || strings.Contains(lower, "ipod") || strings.Contains(lower, "cpu os"):
		osName = "iOS"
	case strings.Contains(lower, "android"):
		osName = "Android"
	case strings.Contains(lower, "windows"):
		osName = "Windows"
	case strings.Contains(lower, "mac os x") || strings.Contains(lower, "macintosh"):
		osName = "macOS"
	case strings.Contains(lower, "cros"):
		osName = "ChromeOS"
	case strings.Contains(lower, "linux"):
		osName = "Linux"
	default:
		osName = "Other"
	}

	// Device category detection (prioriza ios e android para compatibilidade direta com DeviceTargets)
	switch {
	case strings.Contains(lower, "bot") || strings.Contains(lower, "spider") || strings.Contains(lower, "crawler"):
		device = "bot"
	case osName == "iOS":
		device = "ios"
	case osName == "Android":
		device = "android"
	case strings.Contains(lower, "tablet"):
		device = "tablet"
	case strings.Contains(lower, "mobile"):
		device = "mobile"
	default:
		device = "desktop"
	}

	// Browser detection
	switch {
	case strings.Contains(lower, "edg/") || strings.Contains(lower, "edge/"):
		browser = "Edge"
	case strings.Contains(lower, "opr/") || strings.Contains(lower, "opera"):
		browser = "Opera"
	case strings.Contains(lower, "firefox/") || strings.Contains(lower, "fxios/"):
		browser = "Firefox"
	case strings.Contains(lower, "chrome/") || strings.Contains(lower, "crios/"):
		browser = "Chrome"
	case strings.Contains(lower, "safari/"):
		browser = "Safari"
	case strings.Contains(lower, "curl/"):
		browser = "curl"
	default:
		browser = "Other"
	}

	return device, osName, browser
}

func cloneMap(src map[string]string) map[string]string {
	if len(src) == 0 {
		return nil
	}
	dst := make(map[string]string, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func cloneStrings(src []string) []string {
	if len(src) == 0 {
		return nil
	}
	dst := make([]string, len(src))
	copy(dst, src)
	return dst
}

func cloneVariants(src []DestinationVariant) []DestinationVariant {
	if len(src) == 0 {
		return nil
	}
	dst := make([]DestinationVariant, len(src))
	copy(dst, src)
	return dst
}

func cloneTimePtr(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	v := t.UTC()
	return &v
}

func cloneShortLink(l ShortLink) ShortLink {
	l.Tags = cloneStrings(l.Tags)
	l.Variants = cloneVariants(l.Variants)
	l.Metadata = cloneMap(l.Metadata)
	l.StartsAt = cloneTimePtr(l.StartsAt)
	l.ExpiresAt = cloneTimePtr(l.ExpiresAt)
	return l
}

func cloneContactLink(cl ContactLink) ContactLink {
	cl.CustomMetadata = cloneMap(cl.CustomMetadata)
	return cl
}

func cloneClickEvent(ce ClickEvent) ClickEvent {
	ce.CustomMetadata = cloneMap(ce.CustomMetadata)
	return ce
}

func generateID(prefix string) (string, error) {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return prefix + "_" + hex.EncodeToString(b), nil
}

func generateTrackingToken() (string, error) {
	b := make([]byte, 15) // 20 chars base64url sem padding
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
