package shortlinks

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/slug"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/events"
)

// Option configura uma instância de Service.
type Option func(*Service)

// WithEventBus conecta um barramento runtime/events para emissão de
// shortlinks.clicked e shortlinks.contact.clicked.
func WithEventBus(bus *events.Bus) Option {
	return func(s *Service) {
		s.bus = bus
	}
}

// WithClock permite injetar um relógio customizado para testes determinísticos.
func WithClock(clock func() time.Time) Option {
	return func(s *Service) {
		if clock != nil {
			s.now = clock
		}
	}
}

// WithRedirectRule registra uma regra customizada avaliada com precedência máxima
// durante a resolução do destino do ShortLink.
func WithRedirectRule(rule RedirectRuleFunc) Option {
	return func(s *Service) {
		s.redirectRule = rule
	}
}

// WithBaseURL define a URL base padrão usada para compor URLs curtas completas
// (ex.: "https://go.promovaweb.com") quando o ShortLink não possui Domain próprio.
func WithBaseURL(baseURL string) Option {
	return func(s *Service) {
		trimmed := strings.TrimRight(strings.TrimSpace(baseURL), "/")
		if trimmed != "" {
			s.baseURL = trimmed
		}
	}
}

// Service orquestra gestão multi-tenant fail-closed de links curtos, emissão de
// links rastreáveis por contato, resolução inteligente e analytics de cliques.
type Service struct {
	store        Store
	bus          *events.Bus
	now          func() time.Time
	redirectRule RedirectRuleFunc
	baseURL      string
	slugGen      *slug.Generator
}

// NewService cria um Service sobre a implementação de Store informada.
func NewService(store Store, opts ...Option) *Service {
	if store == nil {
		store = NewMemoryStore()
	}
	s := &Service{
		store:   store,
		now:     func() time.Time { return time.Now().UTC() },
		baseURL: "https://s.local",
		slugGen: slug.NewGenerator(
			slug.WithMode(slug.ModeRandom),
			slug.WithRandomLength(7),
			slug.WithCollisionStrategy(slug.CollisionRandomSuffix),
		),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

// FormatURL constrói a URL curta pública de um ShortLink usando seu Domain próprio
// (quando configurado) ou o BaseURL do Service.
func (s *Service) FormatURL(link ShortLink) string {
	base := s.baseURL
	if link.Domain != "" {
		base = "https://" + link.Domain
	}
	return strings.TrimRight(base, "/") + "/" + link.Slug
}

// Create valida e persiste um novo ShortLink no tenant do contexto.
// Quando in.Slug está vazio, gera automaticamente um código curto único via core/slug.
func (s *Service) Create(ctx context.Context, in CreateInput) (ShortLink, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return ShortLink{}, err
	}
	if err := ValidateHTTPURL(in.DestinationURL); err != nil {
		return ShortLink{}, err
	}
	if in.ExpiredURL != "" {
		if err := ValidateHTTPURL(in.ExpiredURL); err != nil {
			return ShortLink{}, err
		}
	}
	if err := validateVariantsAndDeviceTargets(in.Variants, in.DeviceTargets); err != nil {
		return ShortLink{}, err
	}
	if in.MaxClicks < 0 {
		return ShortLink{}, ErrInvalidInput
	}
	if in.StartsAt != nil && in.ExpiresAt != nil && !in.StartsAt.Before(*in.ExpiresAt) {
		return ShortLink{}, ErrInvalidInput
	}

	statusCode := in.StatusCode
	if statusCode == 0 {
		statusCode = http.StatusFound
	}
	if !IsValidRedirectStatus(statusCode) {
		return ShortLink{}, ErrInvalidInput
	}

	domain := NormalizeDomain(in.Domain)
	linkSlug := strings.TrimSpace(in.Slug)
	if linkSlug == "" {
		checker := slug.CheckerFunc(func(c context.Context, candidate string) (bool, error) {
			return s.store.SlugExists(c, tenantID, domain, candidate, "")
		})
		generated, err := s.slugGen.GenerateUnique(ctx, "", checker)
		if err != nil {
			return ShortLink{}, err
		}
		linkSlug = generated
	} else {
		linkSlug = slug.Slugify(linkSlug, slug.WithLowercase(false), slug.WithoutDefaultReserved())
		if err := slug.Validate(linkSlug, slug.WithLowercase(false), slug.WithoutDefaultReserved()); err != nil {
			return ShortLink{}, fmt.Errorf("%w: %v", ErrInvalidInput, err)
		}
		exists, err := s.store.SlugExists(ctx, tenantID, domain, linkSlug, "")
		if err != nil {
			return ShortLink{}, err
		}
		if exists {
			return ShortLink{}, ErrSlugExists
		}
	}

	pwHash, err := HashPassword(in.Password)
	if err != nil {
		return ShortLink{}, err
	}

	active := true
	if in.Active != nil {
		active = *in.Active
	}

	var createdBy string
	if actor, ok := identity.FromContext(ctx); ok && actor.ID != "" {
		createdBy = actor.ID
	}

	id, err := generateID("slk")
	if err != nil {
		return ShortLink{}, err
	}
	now := s.now()

	link := ShortLink{
		ID:                  id,
		TenantID:            tenantID,
		Domain:              domain,
		Slug:                linkSlug,
		DestinationURL:      strings.TrimSpace(in.DestinationURL),
		StatusCode:          statusCode,
		Title:               strings.TrimSpace(in.Title),
		Tags:                cloneStrings(in.Tags),
		Active:              active,
		UTMs:                in.UTMs,
		PreserveQueryParams: in.PreserveQueryParams,
		StartsAt:            cloneTimePtr(in.StartsAt),
		ExpiresAt:           cloneTimePtr(in.ExpiresAt),
		ExpiredURL:          strings.TrimSpace(in.ExpiredURL),
		MaxClicks:           in.MaxClicks,
		ClickCount:          0,
		PasswordHash:        pwHash,
		Variants:            cloneVariants(in.Variants),
		DeviceTargets:       in.DeviceTargets,
		Metadata:            cloneMap(in.Metadata),
		CreatedBy:           createdBy,
		CreatedAt:           now,
		UpdatedAt:           now,
	}

	if err := s.store.CreateLink(ctx, link); err != nil {
		return ShortLink{}, err
	}
	return cloneShortLink(link), nil
}

// Get busca um ShortLink pelo ID no tenant atual.
func (s *Service) Get(ctx context.Context, id string) (ShortLink, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return ShortLink{}, err
	}
	if strings.TrimSpace(id) == "" {
		return ShortLink{}, ErrInvalidInput
	}
	return s.store.GetLink(ctx, tenantID, id)
}

// GetBySlug busca um ShortLink por (domain, slug) no tenant atual.
func (s *Service) GetBySlug(ctx context.Context, domain, linkSlug string) (ShortLink, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return ShortLink{}, err
	}
	if strings.TrimSpace(linkSlug) == "" {
		return ShortLink{}, ErrInvalidInput
	}
	return s.store.GetLinkBySlug(ctx, tenantID, NormalizeDomain(domain), strings.TrimSpace(linkSlug))
}

// Update atualiza campos selecionados de um ShortLink existente no tenant atual.
func (s *Service) Update(ctx context.Context, id string, in UpdateInput) (ShortLink, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return ShortLink{}, err
	}
	if strings.TrimSpace(id) == "" {
		return ShortLink{}, ErrInvalidInput
	}

	current, err := s.store.GetLink(ctx, tenantID, id)
	if err != nil {
		return ShortLink{}, err
	}

	if in.Domain != nil {
		current.Domain = NormalizeDomain(*in.Domain)
	}
	if in.Slug != nil {
		cleaned := slug.Slugify(strings.TrimSpace(*in.Slug), slug.WithLowercase(false), slug.WithoutDefaultReserved())
		if err := slug.Validate(cleaned, slug.WithLowercase(false), slug.WithoutDefaultReserved()); err != nil {
			return ShortLink{}, fmt.Errorf("%w: %v", ErrInvalidInput, err)
		}
		current.Slug = cleaned
	}
	if in.Domain != nil || in.Slug != nil {
		exists, err := s.store.SlugExists(ctx, tenantID, current.Domain, current.Slug, current.ID)
		if err != nil {
			return ShortLink{}, err
		}
		if exists {
			return ShortLink{}, ErrSlugExists
		}
	}
	if in.DestinationURL != nil {
		if err := ValidateHTTPURL(*in.DestinationURL); err != nil {
			return ShortLink{}, err
		}
		current.DestinationURL = strings.TrimSpace(*in.DestinationURL)
	}
	if in.StatusCode != nil {
		if !IsValidRedirectStatus(*in.StatusCode) {
			return ShortLink{}, ErrInvalidInput
		}
		current.StatusCode = *in.StatusCode
	}
	if in.Title != nil {
		current.Title = strings.TrimSpace(*in.Title)
	}
	if in.Tags != nil {
		current.Tags = cloneStrings(*in.Tags)
	}
	if in.Active != nil {
		current.Active = *in.Active
	}
	if in.UTMs != nil {
		current.UTMs = *in.UTMs
	}
	if in.PreserveQueryParams != nil {
		current.PreserveQueryParams = *in.PreserveQueryParams
	}
	if in.ClearStartsAt {
		current.StartsAt = nil
	} else if in.StartsAt != nil {
		current.StartsAt = cloneTimePtr(in.StartsAt)
	}
	if in.ClearExpiresAt {
		current.ExpiresAt = nil
	} else if in.ExpiresAt != nil {
		current.ExpiresAt = cloneTimePtr(in.ExpiresAt)
	}
	if current.StartsAt != nil && current.ExpiresAt != nil && !current.StartsAt.Before(*current.ExpiresAt) {
		return ShortLink{}, ErrInvalidInput
	}
	if in.ExpiredURL != nil {
		expURL := strings.TrimSpace(*in.ExpiredURL)
		if expURL != "" {
			if err := ValidateHTTPURL(expURL); err != nil {
				return ShortLink{}, err
			}
		}
		current.ExpiredURL = expURL
	}
	if in.MaxClicks != nil {
		if *in.MaxClicks < 0 {
			return ShortLink{}, ErrInvalidInput
		}
		current.MaxClicks = *in.MaxClicks
	}
	if in.Password != nil {
		pwHash, err := HashPassword(*in.Password)
		if err != nil {
			return ShortLink{}, err
		}
		current.PasswordHash = pwHash
	}
	if in.Variants != nil {
		current.Variants = cloneVariants(*in.Variants)
	}
	if in.DeviceTargets != nil {
		current.DeviceTargets = *in.DeviceTargets
	}
	if err := validateVariantsAndDeviceTargets(current.Variants, current.DeviceTargets); err != nil {
		return ShortLink{}, err
	}
	if in.Metadata != nil {
		current.Metadata = cloneMap(*in.Metadata)
	}

	current.UpdatedAt = s.now()
	if err := s.store.UpdateLink(ctx, current); err != nil {
		return ShortLink{}, err
	}
	return s.store.GetLink(ctx, tenantID, current.ID)
}

// Delete remove um ShortLink pertencente ao tenant atual.
func (s *Service) Delete(ctx context.Context, id string) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	if strings.TrimSpace(id) == "" {
		return ErrInvalidInput
	}
	return s.store.DeleteLink(ctx, tenantID, id)
}

// List retorna os ShortLinks do tenant atual aplicando filtros opcionais.
func (s *Service) List(ctx context.Context, filter ListFilter) ([]ShortLink, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	return s.store.ListLinks(ctx, tenantID, filter)
}

// IssueContactLink emite uma URL rastreável exclusiva (?tk=<token>) vinculando
// o ShortLink informado a um ContactID, canal e campanha.
func (s *Service) IssueContactLink(ctx context.Context, linkID string, input ContactLinkInput) (ContactLink, string, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return ContactLink{}, "", err
	}
	if strings.TrimSpace(linkID) == "" || strings.TrimSpace(input.ContactID) == "" {
		return ContactLink{}, "", ErrInvalidInput
	}

	link, err := s.store.GetLink(ctx, tenantID, linkID)
	if err != nil {
		return ContactLink{}, "", err
	}

	id, err := generateID("clk")
	if err != nil {
		return ContactLink{}, "", err
	}
	token, err := generateTrackingToken()
	if err != nil {
		return ContactLink{}, "", err
	}

	cl := ContactLink{
		ID:             id,
		TenantID:       tenantID,
		ShortLinkID:    link.ID,
		Token:          token,
		ContactID:      strings.TrimSpace(input.ContactID),
		Channel:        strings.TrimSpace(input.Channel),
		CampaignID:     strings.TrimSpace(input.CampaignID),
		CustomMetadata: cloneMap(input.CustomMetadata),
		CreatedAt:      s.now(),
	}
	if err := s.store.CreateContactLink(ctx, cl); err != nil {
		return ContactLink{}, "", err
	}

	trackedURL := s.FormatURL(link) + "?tk=" + url.QueryEscape(token)
	return cloneContactLink(cl), trackedURL, nil
}

// Resolve executa todo o pipeline de redirecionamento inteligente e tracking de um link curto:
// valida ativo, StartsAt, ExpiresAt (redirecionando para ExpiredURL ou retornando ErrExpired),
// senha e MaxClicks; aplica RedirectRuleFunc > DeviceTargets > Variants A/B > DestinationURL;
// compõe UTMs + PreserveQueryParams; identifica ContactLink via ?tk=; registra ClickEvent com
// IPHash SHA-256 (LGPD) e emite shortlinks.clicked / shortlinks.contact.clicked no runtime/events.
func (s *Service) Resolve(ctx context.Context, domain, linkSlug string, req ResolveRequest) (ResolveResult, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return ResolveResult{}, err
	}
	cleanSlug := strings.TrimSpace(linkSlug)
	if cleanSlug == "" {
		return ResolveResult{}, ErrInvalidInput
	}

	normDomain := NormalizeDomain(domain)
	link, err := s.store.GetLinkBySlug(ctx, tenantID, normDomain, cleanSlug)
	if err != nil && normDomain != "" && errors.Is(err, ErrNotFound) {
		// Fallback para links sem domínio específico registrado no tenant
		link, err = s.store.GetLinkBySlug(ctx, tenantID, "", cleanSlug)
	}
	if err != nil {
		return ResolveResult{}, err
	}

	if !link.Active {
		return ResolveResult{}, ErrInactive
	}

	now := s.now()
	if link.StartsAt != nil && now.Before(*link.StartsAt) {
		return ResolveResult{}, ErrNotStarted
	}
	if link.ExpiresAt != nil && !now.Before(*link.ExpiresAt) {
		if link.ExpiredURL != "" {
			return ResolveResult{
				TargetURL:  link.ExpiredURL,
				StatusCode: http.StatusFound,
				Link:       link,
				Expired:    true,
			}, nil
		}
		return ResolveResult{}, ErrExpired
	}

	if link.PasswordHash != "" {
		if req.Password == "" {
			return ResolveResult{}, ErrPasswordRequired
		}
		if !VerifyPassword(req.Password, link.PasswordHash) {
			return ResolveResult{}, ErrInvalidPassword
		}
	}

	updatedLink, err := s.store.IncrementClickCount(ctx, tenantID, link.ID, link.MaxClicks)
	if err != nil {
		if errors.Is(err, ErrMaxClicksReached) && link.ExpiredURL != "" {
			return ResolveResult{
				TargetURL:  link.ExpiredURL,
				StatusCode: http.StatusFound,
				Link:       link,
				Expired:    true,
			}, nil
		}
		return ResolveResult{}, err
	}
	link = updatedLink

	device, osName, browser := ParseUserAgent(req.UserAgent)

	// Precedência: RedirectRuleFunc > DeviceTargets > Variants A/B > DestinationURL
	targetBase := link.DestinationURL
	statusCode := link.StatusCode
	if !IsValidRedirectStatus(statusCode) {
		statusCode = http.StatusFound
	}
	var variantKey string

	ruleMatched := false
	if s.redirectRule != nil {
		if overrideURL, overrideStatus, ok := s.redirectRule(ctx, link, req); ok && strings.TrimSpace(overrideURL) != "" {
			if ValidateHTTPURL(overrideURL) == nil {
				targetBase = strings.TrimSpace(overrideURL)
				if IsValidRedirectStatus(overrideStatus) {
					statusCode = overrideStatus
				}
				ruleMatched = true
			}
		}
	}

	if !ruleMatched {
		if devURL := selectDeviceTarget(link.DeviceTargets, device); devURL != "" {
			targetBase = devURL
		} else if len(link.Variants) > 0 {
			selectedURL, selectedKey := selectWeightedVariant(link.Variants)
			if selectedURL != "" {
				targetBase = selectedURL
				variantKey = selectedKey
			}
		}
	}

	finalURL, err := composeTargetURL(targetBase, link.UTMs, link.PreserveQueryParams, req.QueryParams)
	if err != nil {
		return ResolveResult{}, err
	}

	// Resolução de tracking token (?tk=) para identificar ContactLink
	trackingToken := strings.TrimSpace(req.TrackingToken)
	if trackingToken == "" && req.QueryParams != nil {
		trackingToken = strings.TrimSpace(req.QueryParams.Get("tk"))
	}

	var contactLinkID, contactID, campaignID string
	channel := strings.TrimSpace(req.Channel)
	var customMeta map[string]string

	if trackingToken != "" {
		if cl, err := s.store.GetContactLinkByToken(ctx, tenantID, link.ID, trackingToken); err == nil {
			contactLinkID = cl.ID
			contactID = cl.ContactID
			campaignID = cl.CampaignID
			if cl.Channel != "" {
				channel = cl.Channel
			}
			customMeta = cloneMap(cl.CustomMetadata)
		}
	}

	ipHash := HashIP(req.IP)
	visitorID := strings.TrimSpace(req.VisitorID)
	if visitorID == "" {
		if contactID != "" {
			visitorID = "contact:" + contactID
		} else {
			visitorID = computeAnonymousVisitorID(ipHash, req.UserAgent)
		}
	}

	clickID, err := generateID("cev")
	if err != nil {
		return ResolveResult{}, err
	}

	click := ClickEvent{
		ID:             clickID,
		TenantID:       tenantID,
		ShortLinkID:    link.ID,
		ContactLinkID:  contactLinkID,
		ContactID:      contactID,
		VisitorID:      visitorID,
		Channel:        channel,
		CampaignID:     campaignID,
		ClickedAt:      now,
		IPHash:         ipHash,
		UserAgent:      req.UserAgent,
		Device:         device,
		OS:             osName,
		Browser:        browser,
		Referrer:       strings.TrimSpace(req.Referrer),
		VariantKey:     variantKey,
		UTMs:           link.UTMs,
		CustomMetadata: customMeta,
	}

	if err := s.store.RecordClick(ctx, click); err != nil {
		return ResolveResult{}, err
	}

	if s.bus != nil {
		_, _ = s.bus.Publish(ctx, TopicClicked, click)
		if contactID != "" {
			_, _ = s.bus.Publish(ctx, TopicContactClicked, click)
		}
	}

	return ResolveResult{
		TargetURL:  finalURL,
		StatusCode: statusCode,
		Link:       link,
		Click:      click,
	}, nil
}

// GetLinkStats agrega as métricas analíticas de cliques de um ShortLink na janela [from, to].
func (s *Service) GetLinkStats(ctx context.Context, linkID string, from, to *time.Time) (LinkStats, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return LinkStats{}, err
	}
	if strings.TrimSpace(linkID) == "" {
		return LinkStats{}, ErrInvalidInput
	}
	if _, err := s.store.GetLink(ctx, tenantID, linkID); err != nil {
		return LinkStats{}, err
	}

	clicks, err := s.store.ListLinkClicks(ctx, tenantID, linkID, from, to)
	if err != nil {
		return LinkStats{}, err
	}

	stats := LinkStats{
		ByDay:      make(map[string]int64),
		ByDevice:   make(map[string]int64),
		ByReferrer: make(map[string]int64),
		ByChannel:  make(map[string]int64),
		ByVariant:  make(map[string]int64),
	}
	uniqueVisitors := make(map[string]struct{})

	for _, c := range clicks {
		stats.TotalClicks++
		if c.ContactID != "" {
			stats.IdentifiedClicks++
		} else {
			stats.AnonymousClicks++
		}
		if c.VisitorID != "" {
			uniqueVisitors[c.VisitorID] = struct{}{}
		}
		dayKey := c.ClickedAt.UTC().Format("2006-01-02")
		stats.ByDay[dayKey]++

		dev := c.Device
		if dev == "" {
			dev = "unknown"
		}
		stats.ByDevice[dev]++

		ref := normalizeReferrerHost(c.Referrer)
		stats.ByReferrer[ref]++

		ch := c.Channel
		if ch == "" {
			ch = "direct"
		}
		stats.ByChannel[ch]++

		if c.VariantKey != "" {
			stats.ByVariant[c.VariantKey]++
		}
	}
	stats.UniqueVisitors = int64(len(uniqueVisitors))
	return stats, nil
}

// ListContactClicks retorna o histórico de cliques identificados de um contato no tenant atual.
func (s *Service) ListContactClicks(ctx context.Context, contactID string, limit int) ([]ClickEvent, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(contactID) == "" {
		return nil, ErrInvalidInput
	}
	return s.store.ListContactClicks(ctx, tenantID, strings.TrimSpace(contactID), limit)
}

func validateVariantsAndDeviceTargets(variants []DestinationVariant, dt DeviceTargets) error {
	for _, v := range variants {
		if strings.TrimSpace(v.Key) == "" || v.Weight <= 0 {
			return ErrInvalidInput
		}
		if err := ValidateHTTPURL(v.URL); err != nil {
			return err
		}
	}
	if dt.IOS != "" {
		if err := ValidateHTTPURL(dt.IOS); err != nil {
			return err
		}
	}
	if dt.Android != "" {
		if err := ValidateHTTPURL(dt.Android); err != nil {
			return err
		}
	}
	if dt.Desktop != "" {
		if err := ValidateHTTPURL(dt.Desktop); err != nil {
			return err
		}
	}
	return nil
}

func selectDeviceTarget(dt DeviceTargets, device string) string {
	switch device {
	case "ios":
		return dt.IOS
	case "android":
		return dt.Android
	case "desktop":
		return dt.Desktop
	default:
		return ""
	}
}

func selectWeightedVariant(variants []DestinationVariant) (string, string) {
	totalWeight := 0
	for _, v := range variants {
		if v.Weight > 0 {
			totalWeight += v.Weight
		}
	}
	if totalWeight <= 0 {
		return "", ""
	}
	var b [8]byte
	_, _ = rand.Read(b[:])
	pick := int(binary.LittleEndian.Uint64(b[:]) % uint64(totalWeight))
	acc := 0
	for _, v := range variants {
		if v.Weight <= 0 {
			continue
		}
		acc += v.Weight
		if pick < acc {
			return v.URL, v.Key
		}
	}
	last := variants[len(variants)-1]
	return last.URL, last.Key
}

func composeTargetURL(base string, utms UTMParams, preserve bool, incoming url.Values) (string, error) {
	u, err := url.Parse(base)
	if err != nil {
		return "", ErrInvalidURL
	}
	q := u.Query()

	if preserve && len(incoming) > 0 {
		for k, vals := range incoming {
			// Nunca vaza parâmetros internos de controle de shortlinks para o destino final
			if k == "tk" || k == "password" || k == "pwd" {
				continue
			}
			if _, exists := q[k]; !exists {
				for _, val := range vals {
					q.Add(k, val)
				}
			}
		}
	}

	if utms.Source != "" {
		q.Set("utm_source", utms.Source)
	}
	if utms.Medium != "" {
		q.Set("utm_medium", utms.Medium)
	}
	if utms.Campaign != "" {
		q.Set("utm_campaign", utms.Campaign)
	}
	if utms.Term != "" {
		q.Set("utm_term", utms.Term)
	}
	if utms.Content != "" {
		q.Set("utm_content", utms.Content)
	}

	u.RawQuery = q.Encode()
	return u.String(), nil
}

func computeAnonymousVisitorID(ipHash, ua string) string {
	sum := sha256.Sum256([]byte("visitor:" + ipHash + ":" + strings.TrimSpace(ua)))
	return "anon_" + hex.EncodeToString(sum[:8])
}

func normalizeReferrerHost(ref string) string {
	trimmed := strings.TrimSpace(ref)
	if trimmed == "" {
		return "direct"
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Host == "" {
		return trimmed
	}
	return strings.ToLower(u.Hostname())
}
