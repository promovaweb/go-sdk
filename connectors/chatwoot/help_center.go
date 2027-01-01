package chatwoot

import (
	"context"
	"encoding/json"
	"net/http"
)

// HelpCenterService handles Application API Help Center portal, category, and
// article endpoints (/api/v1/accounts/{account_id}/portals).
type HelpCenterService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}

// PortalLocale represents one enabled locale summary inside [PortalConfig].
type PortalLocale struct {
	// Code is the locale language code (for example, "en" or "pt_BR").
	Code string `json:"code,omitempty"`
	// ArticlesCount is the number of articles in this locale.
	ArticlesCount int `json:"articles_count,omitempty"`
	// CategoriesCount is the number of categories in this locale.
	CategoriesCount int `json:"categories_count,omitempty"`
}

// PortalConfig holds locale configuration on a [Portal].
type PortalConfig struct {
	// AllowedLocales lists enabled locales and their article/category counts.
	AllowedLocales []PortalLocale `json:"allowed_locales,omitempty"`
}

// PortalLogo holds logo attachment metadata on a [Portal].
type PortalLogo struct {
	// ID is the logo attachment identifier.
	ID int64 `json:"id,omitempty"`
	// AccountID is the owning account identifier.
	AccountID int64 `json:"account_id,omitempty"`
	// PortalID is the owning portal identifier.
	PortalID int64 `json:"portal_id,omitempty"`
	// BlobID is the ActiveStorage blob identifier.
	BlobID int64 `json:"blob_id,omitempty"`
	// Filename is the original logo file name.
	Filename string `json:"filename,omitempty"`
	// FileType is the MIME content type of the logo.
	FileType string `json:"file_type,omitempty"`
	// FileURL is the downloadable logo URL.
	FileURL string `json:"file_url,omitempty"`
}

// PortalMeta holds article and category counters on a [Portal].
type PortalMeta struct {
	// AllArticlesCount is the total number of articles in the portal.
	AllArticlesCount int `json:"all_articles_count,omitempty"`
	// ArchivedArticlesCount is the number of archived articles.
	ArchivedArticlesCount *int `json:"archived_articles_count,omitempty"`
	// CategoriesCount is the total number of categories in the portal.
	CategoriesCount int `json:"categories_count,omitempty"`
	// DefaultLocale is the default locale code for the portal.
	DefaultLocale string `json:"default_locale,omitempty"`
	// DraftArticlesCount is the number of draft articles.
	DraftArticlesCount *int `json:"draft_articles_count,omitempty"`
	// PublishedCount is the number of published articles.
	PublishedCount *int `json:"published_count,omitempty"`
}

// Portal represents a Chatwoot Help Center portal.
type Portal struct {
	// ID is the portal identifier.
	ID int64 `json:"id"`
	// AccountID is the owning account identifier.
	AccountID int64 `json:"account_id,omitempty"`
	// Name is the portal display name.
	Name string `json:"name"`
	// Slug is the URL slug used in portal paths.
	Slug string `json:"slug"`
	// Archived reports whether the portal is archived.
	Archived bool `json:"archived,omitempty"`
	// Color is the primary portal hex color.
	Color string `json:"color,omitempty"`
	// CustomDomain is the optional custom domain for the portal.
	CustomDomain string `json:"custom_domain,omitempty"`
	// HeaderText is the portal header text.
	HeaderText string `json:"header_text,omitempty"`
	// HomepageLink is the link back to the main website.
	HomepageLink string `json:"homepage_link,omitempty"`
	// PageTitle is the HTML page title.
	PageTitle string `json:"page_title,omitempty"`
	// Logo holds portal logo metadata when present.
	Logo *PortalLogo `json:"logo,omitempty"`
	// Inbox holds the linked inbox metadata when present.
	Inbox *Inbox `json:"inbox,omitempty"`
	// Meta holds portal counters and default locale metadata.
	Meta *PortalMeta `json:"meta,omitempty"`
	// Config holds portal locale configuration metadata.
	Config *PortalConfig `json:"config,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [Portal] fields and preserves unknown JSON keys in Extra.
func (p *Portal) UnmarshalJSON(data []byte) error {
	type alias Portal
	return unmarshalWithExtra(data, (*alias)(p), &p.Extra)
}

// MarshalJSON encodes known [Portal] fields merged with unknown fields preserved in Extra.
func (p Portal) MarshalJSON() ([]byte, error) {
	type alias Portal
	return marshalWithExtra(alias(p), p.Extra)
}

// PortalCreate holds input fields for [HelpCenterService.CreatePortal].
type PortalCreate struct {
	// Name is the portal display name.
	Name string `json:"name"`
	// Slug is the URL slug for the portal.
	Slug string `json:"slug"`
	// Color is the optional hex color.
	Color *string `json:"color,omitempty"`
	// CustomDomain is the optional custom domain.
	CustomDomain *string `json:"custom_domain,omitempty"`
	// HeaderText is the optional header text.
	HeaderText *string `json:"header_text,omitempty"`
	// HomepageLink is the optional website link.
	HomepageLink *string `json:"homepage_link,omitempty"`
	// PageTitle is the optional page title.
	PageTitle *string `json:"page_title,omitempty"`
	// Archived marks the portal as archived when true.
	Archived *bool `json:"archived,omitempty"`
	// Config holds optional portal locale and display configuration.
	Config map[string]any `json:"config,omitempty"`
}

// PortalUpdate holds partial update fields for [HelpCenterService.UpdatePortal].
type PortalUpdate struct {
	// Name updates the portal name.
	Name *string `json:"name,omitempty"`
	// Slug updates the portal URL slug.
	Slug *string `json:"slug,omitempty"`
	// Color updates the portal hex color.
	Color *string `json:"color,omitempty"`
	// CustomDomain updates the custom domain.
	CustomDomain *string `json:"custom_domain,omitempty"`
	// HeaderText updates the header text.
	HeaderText *string `json:"header_text,omitempty"`
	// HomepageLink updates the homepage link.
	HomepageLink *string `json:"homepage_link,omitempty"`
	// PageTitle updates the page title.
	PageTitle *string `json:"page_title,omitempty"`
	// Archived toggles archive status.
	Archived *bool `json:"archived,omitempty"`
	// Config updates optional portal locale and display configuration.
	Config map[string]any `json:"config,omitempty"`
}

// Article represents a Help Center article.
type Article struct {
	// ID is the article identifier.
	ID int64 `json:"id"`
	// AccountID is the owning account identifier.
	AccountID int64 `json:"account_id,omitempty"`
	// Title is the article title.
	Title string `json:"title"`
	// Slug is the article URL slug.
	Slug string `json:"slug,omitempty"`
	// Content is the article body content.
	Content string `json:"content,omitempty"`
	// Description is the article summary.
	Description string `json:"description,omitempty"`
	// Status is the publication state (for example, "draft", "published").
	Status string `json:"status,omitempty"`
	// Position is the article display ordering position.
	Position int `json:"position,omitempty"`
	// CategoryID is the owning category identifier.
	CategoryID int64 `json:"category_id,omitempty"`
	// FolderID is the owning folder identifier when present.
	FolderID *int64 `json:"folder_id,omitempty"`
	// PortalID is the owning portal identifier.
	PortalID int64 `json:"portal_id,omitempty"`
	// AssociatedArticleID links translated or related articles.
	AssociatedArticleID *int64 `json:"associated_article_id,omitempty"`
	// AuthorID is the author agent identifier.
	AuthorID int64 `json:"author_id,omitempty"`
	// Views is the article view count.
	Views int64 `json:"views,omitempty"`
	// Meta holds raw SEO/article metadata.
	Meta json.RawMessage `json:"meta,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [Article] fields and preserves unknown JSON keys in Extra.
func (a *Article) UnmarshalJSON(data []byte) error {
	type alias Article
	return unmarshalWithExtra(data, (*alias)(a), &a.Extra)
}

// MarshalJSON encodes known [Article] fields merged with unknown fields preserved in Extra.
func (a Article) MarshalJSON() ([]byte, error) {
	type alias Article
	return marshalWithExtra(alias(a), a.Extra)
}

// ArticleCreate holds input fields for [HelpCenterService.CreateArticle].
type ArticleCreate struct {
	// Title is the article title.
	Title string `json:"title"`
	// Slug is the URL slug.
	Slug string `json:"slug"`
	// Content is the article body.
	Content string `json:"content"`
	// Description is an optional article summary.
	Description *string `json:"description,omitempty"`
	// Locale sets the article locale (for example, "en" or "pt_BR").
	Locale *string `json:"locale,omitempty"`
	// CategoryID links the article to a category.
	CategoryID *int64 `json:"category_id,omitempty"`
	// AssociatedArticleID links the article to a sibling locale article.
	AssociatedArticleID *int64 `json:"associated_article_id,omitempty"`
	// AuthorID sets the article author.
	AuthorID *int64 `json:"author_id,omitempty"`
	// Status sets the initial status (0=draft, 1=published, or string).
	Status any `json:"status,omitempty"`
	// Position sets the sort order.
	Position *int `json:"position,omitempty"`
	// Meta sets optional SEO metadata.
	Meta map[string]any `json:"meta,omitempty"`
}

// Category represents a Help Center category.
type Category struct {
	// ID is the category identifier.
	ID int64 `json:"id"`
	// AccountID is the owning account identifier.
	AccountID int64 `json:"account_id,omitempty"`
	// Name is the category name.
	Name string `json:"name"`
	// Slug is the URL slug.
	Slug string `json:"slug,omitempty"`
	// Description explains the category topic.
	Description string `json:"description,omitempty"`
	// Icon is the optional category emoji or icon identifier.
	Icon string `json:"icon,omitempty"`
	// Locale is the category locale (for example, "en" or "pt_BR").
	Locale string `json:"locale,omitempty"`
	// Position is the display ordering position.
	Position int `json:"position,omitempty"`
	// PortalID is the owning portal identifier.
	PortalID int64 `json:"portal_id,omitempty"`
	// ParentCategoryID is the parent category identifier for nested categories.
	ParentCategoryID *int64 `json:"parent_category_id,omitempty"`
	// AssociatedCategoryID links translated sibling categories.
	AssociatedCategoryID *int64 `json:"associated_category_id,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [Category] fields and preserves unknown JSON keys in Extra.
func (c *Category) UnmarshalJSON(data []byte) error {
	type alias Category
	return unmarshalWithExtra(data, (*alias)(c), &c.Extra)
}

// MarshalJSON encodes known [Category] fields merged with unknown fields preserved in Extra.
func (c Category) MarshalJSON() ([]byte, error) {
	type alias Category
	return marshalWithExtra(alias(c), c.Extra)
}

// CategoryCreate holds input fields for [HelpCenterService.CreateCategory].
type CategoryCreate struct {
	// Name is the category name.
	Name string `json:"name"`
	// Slug is the URL slug.
	Slug string `json:"slug"`
	// Description is an optional category description.
	Description *string `json:"description,omitempty"`
	// Icon sets an optional category icon.
	Icon *string `json:"icon,omitempty"`
	// Locale is the category locale.
	Locale *string `json:"locale,omitempty"`
	// Position sets the display order.
	Position *int `json:"position,omitempty"`
	// ParentCategoryID nests this category under a parent category.
	ParentCategoryID *int64 `json:"parent_category_id,omitempty"`
	// AssociatedCategoryID links this category to a sibling locale category.
	AssociatedCategoryID *int64 `json:"associated_category_id,omitempty"`
}

// ListPortals lists all Help Center portals in accountID
// (GET /api/v1/accounts/{account_id}/portals).
func (s *HelpCenterService) ListPortals(ctx context.Context, accountID int64) ([]Portal, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, nil, err
	}
	var env struct {
		// Payload holds the portals list.
		Payload []Portal `json:"payload"`
	}
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "portals"},
	}, &env)
	if err != nil {
		return nil, resp, err
	}
	return env.Payload, resp, nil
}

// CreatePortal creates a new Help Center portal
// (POST /api/v1/accounts/{account_id}/portals).
// This write operation is never retried automatically on failure.
func (s *HelpCenterService) CreatePortal(ctx context.Context, accountID int64, in PortalCreate) (Portal, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Portal{}, nil, err
	}
	var out Portal
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "portals"},
		body:         in,
	}, &out)
	if err != nil {
		return Portal{}, resp, err
	}
	return out, resp, nil
}

// GetPortal retrieves a portal by portalSlug
// (GET /api/v1/accounts/{account_id}/portals/{portal_slug}).
func (s *HelpCenterService) GetPortal(ctx context.Context, accountID int64, portalSlug string) (Portal, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Portal{}, nil, err
	}
	if err = requireNonEmpty("portal_slug", portalSlug); err != nil {
		return Portal{}, nil, err
	}
	var out Portal
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "portals", portalSlug},
	}, &out)
	if err != nil {
		return Portal{}, resp, err
	}
	return out, resp, nil
}

// UpdatePortal modifies a portal by portalSlug
// (PATCH /api/v1/accounts/{account_id}/portals/{portal_slug}).
// This write operation is never retried automatically on failure.
func (s *HelpCenterService) UpdatePortal(ctx context.Context, accountID int64, portalSlug string, in PortalUpdate) (Portal, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Portal{}, nil, err
	}
	if err = requireNonEmpty("portal_slug", portalSlug); err != nil {
		return Portal{}, nil, err
	}
	var out Portal
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "portals", portalSlug},
		body:         in,
	}, &out)
	if err != nil {
		return Portal{}, resp, err
	}
	return out, resp, nil
}

// CreateArticle adds a new article to portalSlug
// (POST /api/v1/accounts/{account_id}/portals/{portal_slug}/articles).
// This write operation is never retried automatically on failure.
func (s *HelpCenterService) CreateArticle(ctx context.Context, accountID int64, portalSlug string, in ArticleCreate) (Article, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Article{}, nil, err
	}
	if err = requireNonEmpty("portal_slug", portalSlug); err != nil {
		return Article{}, nil, err
	}
	var env struct {
		// Payload holds the created article.
		Payload Article `json:"payload"`
	}
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "portals", portalSlug, "articles"},
		body:         in,
	}, &env)
	if err != nil {
		return Article{}, resp, err
	}
	return env.Payload, resp, nil
}

// CreateCategory adds a new category to portalSlug
// (POST /api/v1/accounts/{account_id}/portals/{portal_slug}/categories).
// This write operation is never retried automatically on failure.
func (s *HelpCenterService) CreateCategory(ctx context.Context, accountID int64, portalSlug string, in CategoryCreate) (Category, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Category{}, nil, err
	}
	if err = requireNonEmpty("portal_slug", portalSlug); err != nil {
		return Category{}, nil, err
	}
	var env struct {
		// Payload holds the created category.
		Payload Category `json:"payload"`
	}
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "portals", portalSlug, "categories"},
		body:         in,
	}, &env)
	if err != nil {
		return Category{}, resp, err
	}
	return env.Payload, resp, nil
}
