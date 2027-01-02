# Referência Completa de API — `github.com/promovaweb/go-sdk/modules/shortlinks`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 23 tipo(s), 20 função(ões), 41 método(s), 2 constante(s), 14 variável(is)

## Pacote `shortlinks`

```go
import "github.com/promovaweb/go-sdk/modules/shortlinks"
```

Package shortlinks fornece gestão multi-tenant fail-closed de links curtos,
tags UTM, redirecionamento inteligente (testes A/B, device targeting e regras
customizáveis), agendamento, expiração, limite de cliques, proteção por senha,
link tracking individualizado por contato ou visitante anônimo, analytics
consolidados e geração nativa de QR Code (SVG e PNG) exclusivamente com a
biblioteca padrão do Go.

### Constantes

- `TopicClicked` = `"shortlinks.clicked"`: Tópicos de eventos publicados no runtime/events.Bus.
- `TopicContactClicked` = `"shortlinks.contact.clicked"`: Tópicos de eventos publicados no runtime/events.Bus.

### Variáveis e Erros

- `ErrExpired`: Erros sentinela do módulo modules/shortlinks.
- `ErrInactive`: Erros sentinela do módulo modules/shortlinks.
- `ErrInvalidInput`: Erros sentinela do módulo modules/shortlinks.
- `ErrInvalidPassword`: Erros sentinela do módulo modules/shortlinks.
- `ErrInvalidURL`: Erros sentinela do módulo modules/shortlinks.
- `ErrMaxClicksReached`: Erros sentinela do módulo modules/shortlinks.
- `ErrNilDB`: Erros sentinela do módulo modules/shortlinks.
- `ErrNotFound`: Erros sentinela do módulo modules/shortlinks.
- `ErrNotStarted`: Erros sentinela do módulo modules/shortlinks.
- `ErrPasswordRequired`: Erros sentinela do módulo modules/shortlinks.
- `ErrQRContentEmpty`: Erros específicos de geração de QR Code.
- `ErrQRContentTooLong`: Erros específicos de geração de QR Code.
- `ErrQRInvalidColor`: Erros específicos de geração de QR Code.
- `ErrSlugExists`: Erros sentinela do módulo modules/shortlinks.

### Funções

```go
func HashIP(ip string) string
```

- **Parâmetros:** `ip string`
- **Retornos:** `string`

HashIP calcula um digest SHA-256 hexadecimal irreversível para conformidade LGPD.

```go
func HashPassword(password string) (string, error)
```

- **Parâmetros:** `password string`
- **Retornos:** `string`, `error`

HashPassword gera um hash SHA-256 com salt aleatório no formato "<salt_hex>:<hash_hex>".

```go
func IsValidRedirectStatus(code int) bool
```

- **Parâmetros:** `code int`
- **Retornos:** `bool`

IsValidRedirectStatus informa se o código HTTP é um status de redirect suportado (301, 302, 307, 308).

```go
func Migrations() fs.FS
```

- **Retornos:** `fs.FS`

Migrations retorna o sistema de arquivos embarcado com as migrações SQL do
módulo modules/shortlinks, compatível com infra/db.Migrator.

```go
func NormalizeDomain(domain string) string
```

- **Parâmetros:** `domain string`
- **Retornos:** `string`

NormalizeDomain padroniza um domínio opcional em letras minúsculas sem esquema ou barra final.

```go
func ParseUserAgent(ua string) (device, osName, browser string)
```

- **Parâmetros:** `ua string`
- **Retornos:** `device string`, `osName string`, `browser string`

ParseUserAgent extrai Device ("ios", "android", "mobile", "tablet", "desktop", "bot"),
OS e Browser a partir da string User-Agent usando apenas stdlib.

```go
func RenderQRCodePNG(content string, opts QROptions) ([]byte, error)
```

- **Parâmetros:** `content string`, `opts QROptions`
- **Retornos:** `[]byte`, `error`

RenderQRCodePNG codifica content em um QR Code padrão ISO/IEC 18004 (Byte mode,
versões 1..10) e devolve os bytes de uma imagem PNG válida.

```go
func RenderQRCodeSVG(content string, opts QROptions) (string, error)
```

- **Parâmetros:** `content string`, `opts QROptions`
- **Retornos:** `string`, `error`

RenderQRCodeSVG codifica content em um QR Code padrão ISO/IEC 18004 (Byte mode,
versões 1..10) e devolve um documento SVG vetorial limpo e compacto.

```go
func ValidateHTTPURL(rawURL string) error
```

- **Parâmetros:** `rawURL string`
- **Retornos:** `error`

ValidateHTTPURL valida se rawURL é uma URL absoluta http ou https com host válido.

```go
func VerifyPassword(password, storedHash string) bool
```

- **Parâmetros:** `password string`, `storedHash string`
- **Retornos:** `bool`

VerifyPassword compara uma senha em texto puro com o hash armazenado em tempo constante.

### Tipos

#### `type ClickEvent` (struct)

```go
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
```

ClickEvent registra todos os metadados de um clique identificado ou anônimo.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `ShortLinkID` (`string`) — tag ``json:"short_link_id"``
- `ContactLinkID` (`string`) — tag ``json:"contact_link_id,omitempty"``
- `ContactID` (`string`) — tag ``json:"contact_id,omitempty"``
- `VisitorID` (`string`) — tag ``json:"visitor_id"``
- `Channel` (`string`) — tag ``json:"channel,omitempty"``
- `CampaignID` (`string`) — tag ``json:"campaign_id,omitempty"``
- `ClickedAt` (`time.Time`) — tag ``json:"clicked_at"``
- `IPHash` (`string`) — tag ``json:"ip_hash,omitempty"``
- `UserAgent` (`string`) — tag ``json:"user_agent,omitempty"``
- `Device` (`string`) — tag ``json:"device"``
- `OS` (`string`) — tag ``json:"os"``
- `Browser` (`string`) — tag ``json:"browser"``
- `Referrer` (`string`) — tag ``json:"referrer,omitempty"``
- `VariantKey` (`string`) — tag ``json:"variant_key,omitempty"``
- `UTMs` (`UTMParams`) — tag ``json:"utms,omitempty"``
- `CustomMetadata` (`map[string]string`) — tag ``json:"custom_metadata,omitempty"``

#### `type ContactLink` (struct)

```go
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
```

ContactLink representa um vínculo individualizado de rastreamento emitido
para um contato específico (via query string ?tk=<token>).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `ShortLinkID` (`string`) — tag ``json:"short_link_id"``
- `Token` (`string`) — tag ``json:"token"``
- `ContactID` (`string`) — tag ``json:"contact_id"``
- `Channel` (`string`) — tag ``json:"channel,omitempty"``
- `CampaignID` (`string`) — tag ``json:"campaign_id,omitempty"``
- `CustomMetadata` (`map[string]string`) — tag ``json:"custom_metadata,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``

#### `type ContactLinkInput` (struct)

```go
type ContactLinkInput struct {
	ContactID      string            `json:"contact_id"`
	Channel        string            `json:"channel,omitempty"`
	CampaignID     string            `json:"campaign_id,omitempty"`
	CustomMetadata map[string]string `json:"custom_metadata,omitempty"`
}
```

ContactLinkInput reúne os dados para emitir uma URL rastreável por contato.

**Campos:**

- `ContactID` (`string`) — tag ``json:"contact_id"``
- `Channel` (`string`) — tag ``json:"channel,omitempty"``
- `CampaignID` (`string`) — tag ``json:"campaign_id,omitempty"``
- `CustomMetadata` (`map[string]string`) — tag ``json:"custom_metadata,omitempty"``

#### `type CreateInput` (struct)

```go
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
```

CreateInput reúne os parâmetros para criação de um novo ShortLink.

**Campos:**

- `Domain` (`string`) — tag ``json:"domain,omitempty"``
- `Slug` (`string`) — tag ``json:"slug,omitempty"``
- `DestinationURL` (`string`) — tag ``json:"destination_url"``
- `StatusCode` (`int`) — tag ``json:"status_code,omitempty"``
- `Title` (`string`) — tag ``json:"title,omitempty"``
- `Tags` (`[]string`) — tag ``json:"tags,omitempty"``
- `Active` (`*bool`) — tag ``json:"active,omitempty"``
- `UTMs` (`UTMParams`) — tag ``json:"utms,omitempty"``
- `PreserveQueryParams` (`bool`) — tag ``json:"preserve_query_params"``
- `StartsAt` (`*time.Time`) — tag ``json:"starts_at,omitempty"``
- `ExpiresAt` (`*time.Time`) — tag ``json:"expires_at,omitempty"``
- `ExpiredURL` (`string`) — tag ``json:"expired_url,omitempty"``
- `MaxClicks` (`int64`) — tag ``json:"max_clicks,omitempty"``
- `Password` (`string`) — tag ``json:"-"``
- `Variants` (`[]DestinationVariant`) — tag ``json:"variants,omitempty"``
- `DeviceTargets` (`DeviceTargets`) — tag ``json:"device_targets,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``

#### `type DestinationVariant` (struct)

```go
type DestinationVariant struct {
	Key    string `json:"key"`
	URL    string `json:"url"`
	Weight int    `json:"weight"`
}
```

DestinationVariant define uma variante de destino com peso para testes A/B.

**Campos:**

- `Key` (`string`) — tag ``json:"key"``
- `URL` (`string`) — tag ``json:"url"``
- `Weight` (`int`) — tag ``json:"weight"``

#### `type DeviceTargets` (struct)

```go
type DeviceTargets struct {
	IOS     string `json:"ios,omitempty"`
	Android string `json:"android,omitempty"`
	Desktop string `json:"desktop,omitempty"`
}
```

DeviceTargets define URLs de destino específicas por categoria de dispositivo.

**Campos:**

- `IOS` (`string`) — tag ``json:"ios,omitempty"``
- `Android` (`string`) — tag ``json:"android,omitempty"``
- `Desktop` (`string`) — tag ``json:"desktop,omitempty"``

#### `type HandlerOption` (named)

```go
type HandlerOption func(*handlerConfig)
```

HandlerOption customiza a extração de slug e domínio nos handlers HTTP.

**Construtores:**

```go
func WithDomainExtractor(fn func(*http.Request) string) HandlerOption
```

- **Parâmetros:** `fn func(*http.Request) string`
- **Retornos:** `HandlerOption`

WithDomainExtractor sobrescreve a função que extrai o domínio do request HTTP.

```go
func WithSlugExtractor(fn func(*http.Request) string) HandlerOption
```

- **Parâmetros:** `fn func(*http.Request) string`
- **Retornos:** `HandlerOption`

WithSlugExtractor sobrescreve a função que extrai o slug da URL do request HTTP.

#### `type LinkStats` (struct)

```go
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
```

LinkStats agrega as métricas analíticas de cliques de um ShortLink.

**Campos:**

- `TotalClicks` (`int64`) — tag ``json:"total_clicks"``
- `UniqueVisitors` (`int64`) — tag ``json:"unique_visitors"``
- `IdentifiedClicks` (`int64`) — tag ``json:"identified_clicks"``
- `AnonymousClicks` (`int64`) — tag ``json:"anonymous_clicks"``
- `ByDay` (`map[string]int64`) — tag ``json:"by_day"``
- `ByDevice` (`map[string]int64`) — tag ``json:"by_device"``
- `ByReferrer` (`map[string]int64`) — tag ``json:"by_referrer"``
- `ByChannel` (`map[string]int64`) — tag ``json:"by_channel"``
- `ByVariant` (`map[string]int64`) — tag ``json:"by_variant"``

#### `type ListFilter` (struct)

```go
type ListFilter struct {
	Domain string `json:"domain,omitempty"`
	Tag    string `json:"tag,omitempty"`
	Active *bool  `json:"active,omitempty"`
	Query  string `json:"query,omitempty"`
	Limit  int    `json:"limit,omitempty"`
	Offset int    `json:"offset,omitempty"`
}
```

ListFilter filtra a listagem administrativa de links curtos de um tenant.

**Campos:**

- `Domain` (`string`) — tag ``json:"domain,omitempty"``
- `Tag` (`string`) — tag ``json:"tag,omitempty"``
- `Active` (`*bool`) — tag ``json:"active,omitempty"``
- `Query` (`string`) — tag ``json:"query,omitempty"``
- `Limit` (`int`) — tag ``json:"limit,omitempty"``
- `Offset` (`int`) — tag ``json:"offset,omitempty"``

#### `type MemoryStore` (struct)

```go
type MemoryStore struct {
	mu           sync.RWMutex
	links        map[string]ShortLink
	bySlug       map[slugKey]string
	contactLinks map[string]ContactLink
	byToken      map[tokenKey]string
	clicks       []ClickEvent
}
```

MemoryStore é uma implementação thread-safe em memória de Store para testes
rápidos, prototipação e ambientes sem banco externo.

**Construtores:**

```go
func NewMemoryStore() *MemoryStore
```

- **Retornos:** `*MemoryStore`

NewMemoryStore cria uma nova instância vazia de MemoryStore.

**Métodos:**

```go
func (m *MemoryStore) CreateContactLink(_ context.Context, cl ContactLink) error
```

- **Parâmetros:** `_ context.Context`, `cl ContactLink`
- **Retornos:** `error`

CreateContactLink grava um novo vínculo rastreável por contato.

```go
func (m *MemoryStore) CreateLink(_ context.Context, link ShortLink) error
```

- **Parâmetros:** `_ context.Context`, `link ShortLink`
- **Retornos:** `error`

CreateLink persiste um novo ShortLink garantindo unicidade por (tenantID, domain, slug).

```go
func (m *MemoryStore) DeleteLink(_ context.Context, tenantID, id string) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `error`

DeleteLink remove um ShortLink do tenant informado.

```go
func (m *MemoryStore) GetContactLinkByToken(_ context.Context, tenantID, shortLinkID, token string) (ContactLink, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `shortLinkID string`, `token string`
- **Retornos:** `ContactLink`, `error`

GetContactLinkByToken localiza um ContactLink pelo token de rastreamento no link e tenant informados.

```go
func (m *MemoryStore) GetLink(_ context.Context, tenantID, id string) (ShortLink, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `ShortLink`, `error`

GetLink busca um ShortLink pelo ID no tenant informado.

```go
func (m *MemoryStore) GetLinkBySlug(_ context.Context, tenantID, domain, slug string) (ShortLink, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `domain string`, `slug string`
- **Retornos:** `ShortLink`, `error`

GetLinkBySlug busca um ShortLink por (tenantID, domain, slug).

```go
func (m *MemoryStore) IncrementClickCount(_ context.Context, tenantID, linkID string, maxClicks int64) (ShortLink, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `linkID string`, `maxClicks int64`
- **Retornos:** `ShortLink`, `error`

IncrementClickCount incrementa ClickCount atomicamente, respeitando maxClicks quando > 0.

```go
func (m *MemoryStore) ListContactClicks(_ context.Context, tenantID, contactID string, limit int) ([]ClickEvent, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `contactID string`, `limit int`
- **Retornos:** `[]ClickEvent`, `error`

ListContactClicks retorna os cliques identificados de um ContactID ordenados do mais recente ao mais antigo.

```go
func (m *MemoryStore) ListLinkClicks(_ context.Context, tenantID, linkID string, from, to *time.Time) ([]ClickEvent, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `linkID string`, `from *time.Time`, `to *time.Time`
- **Retornos:** `[]ClickEvent`, `error`

ListLinkClicks retorna os cliques de um ShortLink dentro da janela [from, to] opcional.

```go
func (m *MemoryStore) ListLinks(_ context.Context, tenantID string, filter ListFilter) ([]ShortLink, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `filter ListFilter`
- **Retornos:** `[]ShortLink`, `error`

ListLinks lista os ShortLinks de um tenant aplicando filtros opcionais.

```go
func (m *MemoryStore) RecordClick(_ context.Context, click ClickEvent) error
```

- **Parâmetros:** `_ context.Context`, `click ClickEvent`
- **Retornos:** `error`

RecordClick adiciona um ClickEvent ao histórico de cliques.

```go
func (m *MemoryStore) SlugExists(_ context.Context, tenantID, domain, slug, excludeID string) (bool, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `domain string`, `slug string`, `excludeID string`
- **Retornos:** `bool`, `error`

SlugExists verifica se (tenantID, domain, slug) já está ocupado por outro link diferente de excludeID.

```go
func (m *MemoryStore) UpdateLink(_ context.Context, link ShortLink) error
```

- **Parâmetros:** `_ context.Context`, `link ShortLink`
- **Retornos:** `error`

UpdateLink atualiza um ShortLink existente preservando o índice único de slug.

#### `type Option` (named)

```go
type Option func(*Service)
```

Option configura uma instância de Service.

**Construtores:**

```go
func WithBaseURL(baseURL string) Option
```

- **Parâmetros:** `baseURL string`
- **Retornos:** `Option`

WithBaseURL define a URL base padrão usada para compor URLs curtas completas
(ex.: "https://go.promovaweb.com") quando o ShortLink não possui Domain próprio.

```go
func WithClock(clock func() time.Time) Option
```

- **Parâmetros:** `clock func() time.Time`
- **Retornos:** `Option`

WithClock permite injetar um relógio customizado para testes determinísticos.

```go
func WithEventBus(bus *events.Bus) Option
```

- **Parâmetros:** `bus *events.Bus`
- **Retornos:** `Option`

WithEventBus conecta um barramento runtime/events para emissão de
shortlinks.clicked e shortlinks.contact.clicked.

```go
func WithRedirectRule(rule RedirectRuleFunc) Option
```

- **Parâmetros:** `rule RedirectRuleFunc`
- **Retornos:** `Option`

WithRedirectRule registra uma regra customizada avaliada com precedência máxima
durante a resolução do destino do ShortLink.

#### `type QRLevel` (named)

```go
type QRLevel int
```

QRLevel define o nível de correção de erro Reed-Solomon do QR Code (ISO/IEC 18004).

**Métodos:**

```go
func (l QRLevel) Valid() bool
```

- **Retornos:** `bool`

Valid informa se o nível de correção de erro é válido.

#### `type QROptions` (struct)

```go
type QROptions struct {
	// Size define a largura e altura desejadas em pixels (padrão 256).
	Size int `json:"size,omitempty"`
	// Margin define a quiet zone em número de módulos ao redor do símbolo (padrão 4).
	Margin int `json:"margin,omitempty"`
	// Level define o nível de correção de erro (padrão QRLevelM quando não especificado;
	// para usar QRLevelL explicitamente, passe Level: QRLevelL com UseLevelL ou apenas QRLevelL).
	Level QRLevel `json:"level,omitempty"`
	// FgColor define a cor dos módulos escuros em hexadecimal (#RRGGBB ou #RGB, padrão "#000000").
	FgColor string `json:"fg_color,omitempty"`
	// BgColor define a cor do fundo em hexadecimal (#RRGGBB ou #RGB, padrão "#FFFFFF").
	BgColor string `json:"bg_color,omitempty"`
}
```

QROptions configura a renderização vetorial (SVG) ou rasterizada (PNG) de um QR Code.

**Campos:**

- `Size` (`int`) — tag ``json:"size,omitempty"``: Size define a largura e altura desejadas em pixels (padrão 256).
- `Margin` (`int`) — tag ``json:"margin,omitempty"``: Margin define a quiet zone em número de módulos ao redor do símbolo (padrão 4).
- `Level` (`QRLevel`) — tag ``json:"level,omitempty"``: Level define o nível de correção de erro (padrão QRLevelM quando não especificado;
- `FgColor` (`string`) — tag ``json:"fg_color,omitempty"``: FgColor define a cor dos módulos escuros em hexadecimal (#RRGGBB ou #RGB, padrão "#000000").
- `BgColor` (`string`) — tag ``json:"bg_color,omitempty"``: BgColor define a cor do fundo em hexadecimal (#RRGGBB ou #RGB, padrão "#FFFFFF").

#### `type RedirectRuleFunc` (named)

```go
type RedirectRuleFunc func(ctx context.Context, link ShortLink, req ResolveRequest) (overrideURL string, overrideStatus int, ok bool)
```

RedirectRuleFunc permite sobrescrever dinamicamente a URL e o status HTTP de
destino antes das regras padrão de DeviceTargets, Variants A/B e DestinationURL.

#### `type ResolveRequest` (struct)

```go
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
```

ResolveRequest transporta o contexto da requisição de redirecionamento.

**Campos:**

- `TrackingToken` (`string`) — tag ``json:"tracking_token,omitempty"``
- `VisitorID` (`string`) — tag ``json:"visitor_id,omitempty"``
- `Password` (`string`) — tag ``json:"-"``
- `IP` (`string`) — tag ``json:"ip,omitempty"``
- `UserAgent` (`string`) — tag ``json:"user_agent,omitempty"``
- `Referrer` (`string`) — tag ``json:"referrer,omitempty"``
- `Channel` (`string`) — tag ``json:"channel,omitempty"``
- `QueryParams` (`url.Values`) — tag ``json:"query_params,omitempty"``
- `Headers` (`map[string]string`) — tag ``json:"headers,omitempty"``

#### `type ResolveResult` (struct)

```go
type ResolveResult struct {
	TargetURL  string     `json:"target_url"`
	StatusCode int        `json:"status_code"`
	Link       ShortLink  `json:"link"`
	Click      ClickEvent `json:"click,omitempty"`
	Expired    bool       `json:"expired,omitempty"`
}
```

ResolveResult descreve o destino final calculado por Service.Resolve.

**Campos:**

- `TargetURL` (`string`) — tag ``json:"target_url"``
- `StatusCode` (`int`) — tag ``json:"status_code"``
- `Link` (`ShortLink`) — tag ``json:"link"``
- `Click` (`ClickEvent`) — tag ``json:"click,omitempty"``
- `Expired` (`bool`) — tag ``json:"expired,omitempty"``

#### `type SQLStore` (struct)

```go
type SQLStore struct {
	db       *sql.DB
	postgres bool
}
```

SQLStore implementa Store sobre *sql.DB (zero CGO), compatível com SQLite,
MySQL e PostgreSQL.

**Construtores:**

```go
func NewSQLStore(db *sql.DB, opts ...SQLStoreOption) (*SQLStore, error)
```

- **Parâmetros:** `db *sql.DB`, `opts ...SQLStoreOption`
- **Retornos:** `*SQLStore`, `error`

NewSQLStore cria um SQLStore a partir de uma conexão *sql.DB válida.

**Métodos:**

```go
func (s *SQLStore) CreateContactLink(ctx context.Context, cl ContactLink) error
```

- **Parâmetros:** `ctx context.Context`, `cl ContactLink`
- **Retornos:** `error`

CreateContactLink grava um registro na tabela shortlink_contact_links.

```go
func (s *SQLStore) CreateLink(ctx context.Context, link ShortLink) error
```

- **Parâmetros:** `ctx context.Context`, `link ShortLink`
- **Retornos:** `error`

CreateLink insere um novo ShortLink na tabela shortlinks.

```go
func (s *SQLStore) DeleteLink(ctx context.Context, tenantID, id string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `error`

DeleteLink exclui um ShortLink pertencente ao tenant informado.

```go
func (s *SQLStore) GetContactLinkByToken(ctx context.Context, tenantID, shortLinkID, token string) (ContactLink, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `shortLinkID string`, `token string`
- **Retornos:** `ContactLink`, `error`

GetContactLinkByToken recupera um ContactLink pelo token emitido para o ShortLink.

```go
func (s *SQLStore) GetLink(ctx context.Context, tenantID, id string) (ShortLink, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `ShortLink`, `error`

GetLink busca um ShortLink pelo ID dentro do tenant informado.

```go
func (s *SQLStore) GetLinkBySlug(ctx context.Context, tenantID, domain, slug string) (ShortLink, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `domain string`, `slug string`
- **Retornos:** `ShortLink`, `error`

GetLinkBySlug busca um ShortLink por (tenant_id, domain, slug).

```go
func (s *SQLStore) IncrementClickCount(ctx context.Context, tenantID, linkID string, maxClicks int64) (ShortLink, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `linkID string`, `maxClicks int64`
- **Retornos:** `ShortLink`, `error`

IncrementClickCount incrementa click_count atomicamente respeitando maxClicks.

```go
func (s *SQLStore) ListContactClicks(ctx context.Context, tenantID, contactID string, limit int) ([]ClickEvent, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `contactID string`, `limit int`
- **Retornos:** `[]ClickEvent`, `error`

ListContactClicks retorna os cliques identificados de um contato no tenant.

```go
func (s *SQLStore) ListLinkClicks(ctx context.Context, tenantID, linkID string, from, to *time.Time) ([]ClickEvent, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `linkID string`, `from *time.Time`, `to *time.Time`
- **Retornos:** `[]ClickEvent`, `error`

ListLinkClicks retorna todos os cliques de um ShortLink na janela [from, to].

```go
func (s *SQLStore) ListLinks(ctx context.Context, tenantID string, filter ListFilter) ([]ShortLink, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `filter ListFilter`
- **Retornos:** `[]ShortLink`, `error`

ListLinks lista os ShortLinks de um tenant com suporte a filtros.

```go
func (s *SQLStore) RecordClick(ctx context.Context, click ClickEvent) error
```

- **Parâmetros:** `ctx context.Context`, `click ClickEvent`
- **Retornos:** `error`

RecordClick persiste um ClickEvent na tabela shortlink_clicks.

```go
func (s *SQLStore) SlugExists(ctx context.Context, tenantID, domain, slug, excludeID string) (bool, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `domain string`, `slug string`, `excludeID string`
- **Retornos:** `bool`, `error`

SlugExists verifica se (tenant_id, domain, slug) já existe na tabela shortlinks.

```go
func (s *SQLStore) UpdateLink(ctx context.Context, link ShortLink) error
```

- **Parâmetros:** `ctx context.Context`, `link ShortLink`
- **Retornos:** `error`

UpdateLink atualiza os campos mutáveis de um ShortLink existente no tenant.

#### `type SQLStoreOption` (named)

```go
type SQLStoreOption func(*SQLStore)
```

SQLStoreOption configura o comportamento do SQLStore.

**Construtores:**

```go
func WithPostgresPlaceholders() SQLStoreOption
```

- **Retornos:** `SQLStoreOption`

WithPostgresPlaceholders habilita placeholders posicionais '$1, $2, ...' para PostgreSQL.

#### `type Service` (struct)

```go
type Service struct {
	store        Store
	bus          *events.Bus
	now          func() time.Time
	redirectRule RedirectRuleFunc
	baseURL      string
	slugGen      *slug.Generator
}
```

Service orquestra gestão multi-tenant fail-closed de links curtos, emissão de
links rastreáveis por contato, resolução inteligente e analytics de cliques.

**Construtores:**

```go
func NewService(store Store, opts ...Option) *Service
```

- **Parâmetros:** `store Store`, `opts ...Option`
- **Retornos:** `*Service`

NewService cria um Service sobre a implementação de Store informada.

**Métodos:**

```go
func (s *Service) Create(ctx context.Context, in CreateInput) (ShortLink, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateInput`
- **Retornos:** `ShortLink`, `error`

Create valida e persiste um novo ShortLink no tenant do contexto.
Quando in.Slug está vazio, gera automaticamente um código curto único via core/slug.

```go
func (s *Service) Delete(ctx context.Context, id string) error
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `error`

Delete remove um ShortLink pertencente ao tenant atual.

```go
func (s *Service) FormatURL(link ShortLink) string
```

- **Parâmetros:** `link ShortLink`
- **Retornos:** `string`

FormatURL constrói a URL curta pública de um ShortLink usando seu Domain próprio
(quando configurado) ou o BaseURL do Service.

```go
func (s *Service) Get(ctx context.Context, id string) (ShortLink, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `ShortLink`, `error`

Get busca um ShortLink pelo ID no tenant atual.

```go
func (s *Service) GetBySlug(ctx context.Context, domain, linkSlug string) (ShortLink, error)
```

- **Parâmetros:** `ctx context.Context`, `domain string`, `linkSlug string`
- **Retornos:** `ShortLink`, `error`

GetBySlug busca um ShortLink por (domain, slug) no tenant atual.

```go
func (s *Service) GetLinkStats(ctx context.Context, linkID string, from, to *time.Time) (LinkStats, error)
```

- **Parâmetros:** `ctx context.Context`, `linkID string`, `from *time.Time`, `to *time.Time`
- **Retornos:** `LinkStats`, `error`

GetLinkStats agrega as métricas analíticas de cliques de um ShortLink na janela [from, to].

```go
func (s *Service) IssueContactLink(ctx context.Context, linkID string, input ContactLinkInput) (ContactLink, string, error)
```

- **Parâmetros:** `ctx context.Context`, `linkID string`, `input ContactLinkInput`
- **Retornos:** `ContactLink`, `string`, `error`

IssueContactLink emite uma URL rastreável exclusiva (?tk=<token>) vinculando
o ShortLink informado a um ContactID, canal e campanha.

```go
func (s *Service) List(ctx context.Context, filter ListFilter) ([]ShortLink, error)
```

- **Parâmetros:** `ctx context.Context`, `filter ListFilter`
- **Retornos:** `[]ShortLink`, `error`

List retorna os ShortLinks do tenant atual aplicando filtros opcionais.

```go
func (s *Service) ListContactClicks(ctx context.Context, contactID string, limit int) ([]ClickEvent, error)
```

- **Parâmetros:** `ctx context.Context`, `contactID string`, `limit int`
- **Retornos:** `[]ClickEvent`, `error`

ListContactClicks retorna o histórico de cliques identificados de um contato no tenant atual.

```go
func (s *Service) QRCodeHandler(opts ...HandlerOption) http.Handler
```

- **Parâmetros:** `opts ...HandlerOption`
- **Retornos:** `http.Handler`

QRCodeHandler retorna um http.Handler que renderiza o QR Code da URL curta
de um ShortLink em SVG (?format=svg, padrão) ou PNG (?format=png).
Aceita também ?size=256, ?margin=4, ?level=L|M|Q|H, ?fg=#000000, ?bg=#FFFFFF e ?tk=<token>.

```go
func (s *Service) RedirectHandler(opts ...HandlerOption) http.Handler
```

- **Parâmetros:** `opts ...HandlerOption`
- **Retornos:** `http.Handler`

RedirectHandler retorna um http.Handler pronto para net/http, runtime/router e runtime/server.
Responde HTTP 301/302/307/308 no sucesso, HTTP 410 Gone quando expirado/inativo/limite atingido
sem ExpiredURL, HTTP 401 quando senha é exigida, HTTP 403 quando senha é inválida e HTTP 404
quando o link não existe ou ainda não iniciou.

```go
func (s *Service) Resolve(ctx context.Context, domain, linkSlug string, req ResolveRequest) (ResolveResult, error)
```

- **Parâmetros:** `ctx context.Context`, `domain string`, `linkSlug string`, `req ResolveRequest`
- **Retornos:** `ResolveResult`, `error`

Resolve executa todo o pipeline de redirecionamento inteligente e tracking de um link curto:
valida ativo, StartsAt, ExpiresAt (redirecionando para ExpiredURL ou retornando ErrExpired),
senha e MaxClicks; aplica RedirectRuleFunc > DeviceTargets > Variants A/B > DestinationURL;
compõe UTMs + PreserveQueryParams; identifica ContactLink via ?tk=; registra ClickEvent com
IPHash SHA-256 (LGPD) e emite shortlinks.clicked / shortlinks.contact.clicked no runtime/events.

```go
func (s *Service) Update(ctx context.Context, id string, in UpdateInput) (ShortLink, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `in UpdateInput`
- **Retornos:** `ShortLink`, `error`

Update atualiza campos selecionados de um ShortLink existente no tenant atual.

#### `type ShortLink` (struct)

```go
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
```

ShortLink representa um link curto gerenciado dentro de um tenant.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Domain` (`string`) — tag ``json:"domain,omitempty"``
- `Slug` (`string`) — tag ``json:"slug"``
- `DestinationURL` (`string`) — tag ``json:"destination_url"``
- `StatusCode` (`int`) — tag ``json:"status_code"``
- `Title` (`string`) — tag ``json:"title,omitempty"``
- `Tags` (`[]string`) — tag ``json:"tags,omitempty"``
- `Active` (`bool`) — tag ``json:"active"``
- `UTMs` (`UTMParams`) — tag ``json:"utms,omitempty"``
- `PreserveQueryParams` (`bool`) — tag ``json:"preserve_query_params"``
- `StartsAt` (`*time.Time`) — tag ``json:"starts_at,omitempty"``
- `ExpiresAt` (`*time.Time`) — tag ``json:"expires_at,omitempty"``
- `ExpiredURL` (`string`) — tag ``json:"expired_url,omitempty"``
- `MaxClicks` (`int64`) — tag ``json:"max_clicks"``
- `ClickCount` (`int64`) — tag ``json:"click_count"``
- `PasswordHash` (`string`) — tag ``json:"-"``
- `Variants` (`[]DestinationVariant`) — tag ``json:"variants,omitempty"``
- `DeviceTargets` (`DeviceTargets`) — tag ``json:"device_targets,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``
- `CreatedBy` (`string`) — tag ``json:"created_by,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

#### `type Store` (interface)

```go
type Store interface {
	CreateLink(ctx context.Context, link ShortLink) error
	GetLink(ctx context.Context, tenantID, id string) (ShortLink, error)
	GetLinkBySlug(ctx context.Context, tenantID, domain, slug string) (ShortLink, error)
	SlugExists(ctx context.Context, tenantID, domain, slug, excludeID string) (bool, error)
	UpdateLink(ctx context.Context, link ShortLink) error
	DeleteLink(ctx context.Context, tenantID, id string) error
	ListLinks(ctx context.Context, tenantID string, filter ListFilter) ([]ShortLink, error)
	IncrementClickCount(ctx context.Context, tenantID, linkID string, maxClicks int64) (ShortLink, error)

	CreateContactLink(ctx context.Context, cl ContactLink) error
	GetContactLinkByToken(ctx context.Context, tenantID, shortLinkID, token string) (ContactLink, error)

	RecordClick(ctx context.Context, click ClickEvent) error
	ListLinkClicks(ctx context.Context, tenantID, linkID string, from, to *time.Time) ([]ClickEvent, error)
	ListContactClicks(ctx context.Context, tenantID, contactID string, limit int) ([]ClickEvent, error)
}
```

Store define o contrato de persistência multi-tenant para links curtos,
vínculos de contato e eventos de clique.

**Métodos da interface:**

- `CreateLink` (`func(ctx context.Context, link ShortLink) error`)
- `GetLink` (`func(ctx context.Context, tenantID, id string) (ShortLink, error)`)
- `GetLinkBySlug` (`func(ctx context.Context, tenantID, domain, slug string) (ShortLink, error)`)
- `SlugExists` (`func(ctx context.Context, tenantID, domain, slug, excludeID string) (bool, error)`)
- `UpdateLink` (`func(ctx context.Context, link ShortLink) error`)
- `DeleteLink` (`func(ctx context.Context, tenantID, id string) error`)
- `ListLinks` (`func(ctx context.Context, tenantID string, filter ListFilter) ([]ShortLink, error)`)
- `IncrementClickCount` (`func(ctx context.Context, tenantID, linkID string, maxClicks int64) (ShortLink, error)`)
- `CreateContactLink` (`func(ctx context.Context, cl ContactLink) error`)
- `GetContactLinkByToken` (`func(ctx context.Context, tenantID, shortLinkID, token string) (ContactLink, error)`)
- `RecordClick` (`func(ctx context.Context, click ClickEvent) error`)
- `ListLinkClicks` (`func(ctx context.Context, tenantID, linkID string, from, to *time.Time) ([]ClickEvent, error)`)
- `ListContactClicks` (`func(ctx context.Context, tenantID, contactID string, limit int) ([]ClickEvent, error)`)

#### `type UTMParams` (struct)

```go
type UTMParams struct {
	Source   string `json:"source,omitempty"`
	Medium   string `json:"medium,omitempty"`
	Campaign string `json:"campaign,omitempty"`
	Term     string `json:"term,omitempty"`
	Content  string `json:"content,omitempty"`
}
```

UTMParams representa os parâmetros de campanha UTM anexados automaticamente
à URL de destino na resolução do link curto.

**Campos:**

- `Source` (`string`) — tag ``json:"source,omitempty"``
- `Medium` (`string`) — tag ``json:"medium,omitempty"``
- `Campaign` (`string`) — tag ``json:"campaign,omitempty"``
- `Term` (`string`) — tag ``json:"term,omitempty"``
- `Content` (`string`) — tag ``json:"content,omitempty"``

**Métodos:**

```go
func (u UTMParams) IsEmpty() bool
```

- **Retornos:** `bool`

IsEmpty informa se nenhum parâmetro UTM foi definido.

#### `type UpdateInput` (struct)

```go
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
```

UpdateInput reúne os campos mutáveis de um ShortLink existente.

**Campos:**

- `Domain` (`*string`) — tag ``json:"domain,omitempty"``
- `Slug` (`*string`) — tag ``json:"slug,omitempty"``
- `DestinationURL` (`*string`) — tag ``json:"destination_url,omitempty"``
- `StatusCode` (`*int`) — tag ``json:"status_code,omitempty"``
- `Title` (`*string`) — tag ``json:"title,omitempty"``
- `Tags` (`*[]string`) — tag ``json:"tags,omitempty"``
- `Active` (`*bool`) — tag ``json:"active,omitempty"``
- `UTMs` (`*UTMParams`) — tag ``json:"utms,omitempty"``
- `PreserveQueryParams` (`*bool`) — tag ``json:"preserve_query_params,omitempty"``
- `StartsAt` (`*time.Time`) — tag ``json:"starts_at,omitempty"``
- `ClearStartsAt` (`bool`) — tag ``json:"clear_starts_at,omitempty"``
- `ExpiresAt` (`*time.Time`) — tag ``json:"expires_at,omitempty"``
- `ClearExpiresAt` (`bool`) — tag ``json:"clear_expires_at,omitempty"``
- `ExpiredURL` (`*string`) — tag ``json:"expired_url,omitempty"``
- `MaxClicks` (`*int64`) — tag ``json:"max_clicks,omitempty"``
- `Password` (`*string`) — tag ``json:"-"``
- `Variants` (`*[]DestinationVariant`) — tag ``json:"variants,omitempty"``
- `DeviceTargets` (`*DeviceTargets`) — tag ``json:"device_targets,omitempty"``
- `Metadata` (`*map[string]string`) — tag ``json:"metadata,omitempty"``

