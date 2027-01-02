package search

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
)

// Visibility defines standard document visibility levels.
const (
	VisibilityPublic     = "public"
	VisibilityInternal   = "internal"
	VisibilityRestricted = "restricted"
	VisibilityPrivate    = "private"
)

// DefaultSearchLimit is used when Query.Limit is zero or negative.
const DefaultSearchLimit = 20

// Sentinel errors returned by Service and Index implementations.
var (
	// ErrNotFound indicates that the requested document does not exist in the tenant's index.
	ErrNotFound = errors.New("search: document not found")
	// ErrInvalidDocument indicates that a document failed validation (missing tenant, entity, title/body, etc.).
	ErrInvalidDocument = errors.New("search: invalid document")
	// ErrNilDB indicates that a nil *sql.DB handle was supplied to NewSQLIndex.
	ErrNilDB = errors.New("search: nil database handle")
)

// Document represents a polymorphic searchable record belonging to a tenant.
type Document struct {
	ID           string            `json:"id"`
	TenantID     string            `json:"tenant_id"`
	EntityType   string            `json:"entity_type"`
	EntityID     string            `json:"entity_id"`
	Title        string            `json:"title"`
	Body         string            `json:"body,omitempty"`
	Tags         []string          `json:"tags,omitempty"`
	Metadata     map[string]string `json:"metadata,omitempty"`
	AllowedRoles []string          `json:"allowed_roles,omitempty"`
	Visibility   string            `json:"visibility,omitempty"`
	UpdatedAt    time.Time         `json:"updated_at"`
}

// Clone returns a deep copy of Document safe against external slice/map mutation.
func (d Document) Clone() Document {
	cp := d
	if d.Tags != nil {
		cp.Tags = slices.Clone(d.Tags)
	}
	if d.Metadata != nil {
		cp.Metadata = maps.Clone(d.Metadata)
	}
	if d.AllowedRoles != nil {
		cp.AllowedRoles = slices.Clone(d.AllowedRoles)
	}
	return cp
}

// Query configures a full-text search operation within a tenant.
type Query struct {
	Text        string   `json:"text"`
	EntityTypes []string `json:"entity_types,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	ActorRoles  []string `json:"actor_roles,omitempty"`
	Limit       int      `json:"limit,omitempty"`
	Offset      int      `json:"offset,omitempty"`
	Highlight   bool     `json:"highlight,omitempty"`
	Fuzzy       bool     `json:"fuzzy,omitempty"`

	// actor and accessFilter are populated internally by Service when evaluating per-hit ACLs.
	actor        *identity.Actor
	accessFilter AccessFilter
}

// Hit represents a single ranked match returned by a search query.
type Hit struct {
	Document         Document `json:"document"`
	Score            float64  `json:"score"`
	TitleHighlight   string   `json:"title_highlight,omitempty"`
	SnippetHighlight string   `json:"snippet_highlight,omitempty"`
}

// SearchResult aggregates paginated search hits, total matching count, and entity-type facets.
type SearchResult struct {
	Hits   []Hit          `json:"hits"`
	Total  int            `json:"total"`
	Facets map[string]int `json:"facets"`
}

// AccessFilter evaluates custom fine-grained authorization rules (e.g., core/authz)
// before a candidate document is included in search hits or facet counts.
type AccessFilter func(ctx context.Context, actor *identity.Actor, doc Document) bool

// Index defines the storage and retrieval contract for a multi-tenant search engine.
type Index interface {
	// Upsert inserts or updates a document in the index.
	Upsert(ctx context.Context, doc Document) error
	// Delete removes a document by tenantID and document ID.
	Delete(ctx context.Context, tenantID, id string) error
	// DeleteByEntity removes any document matching (tenantID, entityType, entityID).
	DeleteByEntity(ctx context.Context, tenantID, entityType, entityID string) error
	// Search executes a full-text query scoped strictly to tenantID.
	Search(ctx context.Context, tenantID string, query Query) (SearchResult, error)
}

func normalizeDocument(doc Document, now time.Time) (Document, error) {
	doc.TenantID = strings.TrimSpace(doc.TenantID)
	doc.EntityType = strings.TrimSpace(doc.EntityType)
	doc.EntityID = strings.TrimSpace(doc.EntityID)
	doc.ID = strings.TrimSpace(doc.ID)
	doc.Title = strings.TrimSpace(doc.Title)
	doc.Visibility = strings.ToLower(strings.TrimSpace(doc.Visibility))

	if doc.TenantID == "" || doc.EntityType == "" || doc.EntityID == "" {
		return Document{}, ErrInvalidDocument
	}
	if doc.Title == "" && strings.TrimSpace(doc.Body) == "" {
		return Document{}, ErrInvalidDocument
	}
	if doc.ID == "" {
		doc.ID = doc.EntityType + ":" + doc.EntityID
	}
	if doc.Visibility == "" {
		if len(doc.AllowedRoles) > 0 {
			doc.Visibility = VisibilityRestricted
		} else {
			doc.Visibility = VisibilityInternal
		}
	}
	if doc.UpdatedAt.IsZero() {
		doc.UpdatedAt = now.UTC()
	} else {
		doc.UpdatedAt = doc.UpdatedAt.UTC()
	}

	if len(doc.Tags) > 0 {
		cleaned := make([]string, 0, len(doc.Tags))
		for _, t := range doc.Tags {
			if v := strings.TrimSpace(t); v != "" && !slices.Contains(cleaned, v) {
				cleaned = append(cleaned, v)
			}
		}
		doc.Tags = cleaned
	}
	if len(doc.AllowedRoles) > 0 {
		roles := make([]string, 0, len(doc.AllowedRoles))
		for _, r := range doc.AllowedRoles {
			if v := strings.TrimSpace(r); v != "" && !slices.Contains(roles, v) {
				roles = append(roles, v)
			}
		}
		doc.AllowedRoles = roles
	}
	if len(doc.Metadata) > 0 {
		doc.Metadata = maps.Clone(doc.Metadata)
	}
	return doc, nil
}

// isDocAllowed checks AllowedRoles, Visibility, and any configured AccessFilter.
func isDocAllowed(ctx context.Context, q Query, doc Document) bool {
	if len(doc.AllowedRoles) > 0 {
		allowed := false
		for _, reqRole := range doc.AllowedRoles {
			for _, actorRole := range q.ActorRoles {
				if strings.EqualFold(strings.TrimSpace(reqRole), strings.TrimSpace(actorRole)) {
					allowed = true
					break
				}
			}
			if allowed {
				break
			}
		}
		if !allowed {
			return false
		}
	}

	if strings.EqualFold(doc.Visibility, VisibilityPrivate) && len(doc.AllowedRoles) == 0 && q.accessFilter == nil {
		// Private documents with neither AllowedRoles nor an explicit AccessFilter
		// are only visible when owner_id metadata matches an authenticated actor.
		if ownerID := strings.TrimSpace(doc.Metadata["owner_id"]); ownerID != "" {
			if q.actor == nil || q.actor.ID != ownerID {
				return false
			}
		} else if q.actor == nil || !q.actor.IsAuthenticated() {
			return false
		}
	}

	if q.accessFilter != nil {
		if !q.accessFilter(ctx, q.actor, doc.Clone()) {
			return false
		}
	}
	return true
}
