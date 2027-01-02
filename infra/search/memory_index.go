package search

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"sync"
	"time"
)

// MemoryIndex is a thread-safe, pure-stdlib in-memory BM25 full-text search index
// partitioned strictly by TenantID.
type MemoryIndex struct {
	mu      sync.RWMutex
	tenants map[string]map[string]indexedDoc
}

// NewMemoryIndex creates a ready-to-use thread-safe in-memory search index.
func NewMemoryIndex() *MemoryIndex {
	return &MemoryIndex{
		tenants: make(map[string]map[string]indexedDoc),
	}
}

// Upsert inserts or replaces a document within its tenant partition.
// If another document already exists for the same (TenantID, EntityType, EntityID)
// under a different ID, it is replaced cleanly to prevent duplicate entity entries.
func (m *MemoryIndex) Upsert(_ context.Context, doc Document) error {
	normalized, err := normalizeDocument(doc, time.Now().UTC())
	if err != nil {
		return err
	}
	entry := buildIndexedDoc(normalized)

	m.mu.Lock()
	defer m.mu.Unlock()

	bucket := m.tenants[normalized.TenantID]
	if bucket == nil {
		bucket = make(map[string]indexedDoc)
		m.tenants[normalized.TenantID] = bucket
	}

	for existingID, existing := range bucket {
		if existingID != normalized.ID &&
			existing.doc.EntityType == normalized.EntityType &&
			existing.doc.EntityID == normalized.EntityID {
			delete(bucket, existingID)
		}
	}
	bucket[normalized.ID] = entry
	return nil
}

// Delete removes a document by tenantID and document ID.
func (m *MemoryIndex) Delete(_ context.Context, tenantID, id string) error {
	tenantID = strings.TrimSpace(tenantID)
	id = strings.TrimSpace(id)
	if tenantID == "" || id == "" {
		return ErrNotFound
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	bucket := m.tenants[tenantID]
	if bucket == nil {
		return ErrNotFound
	}
	if _, ok := bucket[id]; !ok {
		return ErrNotFound
	}
	delete(bucket, id)
	if len(bucket) == 0 {
		delete(m.tenants, tenantID)
	}
	return nil
}

// DeleteByEntity removes any document matching (tenantID, entityType, entityID).
// It is idempotent when no document exists for that entity.
func (m *MemoryIndex) DeleteByEntity(_ context.Context, tenantID, entityType, entityID string) error {
	tenantID = strings.TrimSpace(tenantID)
	entityType = strings.TrimSpace(entityType)
	entityID = strings.TrimSpace(entityID)
	if tenantID == "" || entityType == "" || entityID == "" {
		return nil
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	bucket := m.tenants[tenantID]
	if bucket == nil {
		return nil
	}
	for id, entry := range bucket {
		if entry.doc.EntityType == entityType && entry.doc.EntityID == entityID {
			delete(bucket, id)
		}
	}
	if len(bucket) == 0 {
		delete(m.tenants, tenantID)
	}
	return nil
}

// Search executes a tenant-scoped BM25 query with PT-BR normalization, prefix
// autocomplete, optional Levenshtein<=1 fuzzy matching, XSS-safe highlighting,
// entity-type facets, and role/ACL filtering.
func (m *MemoryIndex) Search(ctx context.Context, tenantID string, query Query) (SearchResult, error) {
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return SearchResult{Hits: []Hit{}, Facets: map[string]int{}}, nil
	}

	m.mu.RLock()
	bucket := m.tenants[tenantID]
	snapshot := make([]indexedDoc, 0, len(bucket))
	for _, entry := range bucket {
		snapshot = append(snapshot, entry)
	}
	m.mu.RUnlock()

	return evaluateSearch(ctx, snapshot, query), nil
}

// deduplicateTokens keeps unique query tokens in original order.
func deduplicateTokens(tokens []string) []string {
	if len(tokens) <= 1 {
		return tokens
	}
	out := make([]string, 0, len(tokens))
	for _, t := range tokens {
		if !slices.Contains(out, t) {
			out = append(out, t)
		}
	}
	return out
}

func matchesTagFilter(docTags []string, requiredTags []string) bool {
	if len(requiredTags) == 0 {
		return true
	}
	for _, req := range requiredTags {
		reqNorm := NormalizeText(req)
		if reqNorm == "" {
			continue
		}
		found := false
		for _, dt := range docTags {
			if NormalizeText(dt) == reqNorm {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func matchesEntityTypes(entityType string, allowedTypes []string) bool {
	if len(allowedTypes) == 0 {
		return true
	}
	for _, et := range allowedTypes {
		if strings.EqualFold(strings.TrimSpace(et), entityType) {
			return true
		}
	}
	return false
}

// evaluateSearch runs BM25 scoring, ACL filtering, facet counting, highlighting,
// sorting, and pagination over a slice of indexed documents for a single tenant.
func evaluateSearch(ctx context.Context, corpus []indexedDoc, query Query) SearchResult {
	res := SearchResult{
		Hits:   []Hit{},
		Facets: make(map[string]int),
	}
	if len(corpus) == 0 {
		return res
	}

	queryTokens := deduplicateTokens(Tokenize(query.Text))
	stats := computeCorpusStats(corpus)

	// Compute document frequency (DF) across the tenant's corpus for each query token.
	df := make(map[string]int, len(queryTokens))
	for _, qTok := range queryTokens {
		count := 0
		for _, d := range corpus {
			if docMatchesQueryToken(d, qTok, query.Fuzzy) {
				count++
			}
		}
		df[qTok] = count
	}

	var matchedHits []Hit
	for _, d := range corpus {
		// 1. Security first: never expose or count documents unauthorized for the caller in facets or hits!
		if !isDocAllowed(ctx, query, d.doc) {
			continue
		}
		// 2. Tag filter
		if !matchesTagFilter(d.doc.Tags, query.Tags) {
			continue
		}
		// 3. Full-text BM25 match
		score, ok := scoreBM25(d, queryTokens, df, stats, query.Fuzzy)
		if !ok {
			continue
		}

		// Facets reflect authorized documents matching text & tags across entity types
		// (or restricted to EntityTypes when filtered).
		if !matchesEntityTypes(d.doc.EntityType, query.EntityTypes) {
			continue
		}
		res.Facets[d.doc.EntityType]++

		hit := Hit{
			Document: d.doc.Clone(),
			Score:    score,
		}
		matchedHits = append(matchedHits, hit)
	}

	// Sort deterministically: highest Score first, then most recent UpdatedAt, then ascending ID.
	slices.SortFunc(matchedHits, func(a, b Hit) int {
		if a.Score != b.Score {
			if a.Score > b.Score {
				return -1
			}
			return 1
		}
		if !a.Document.UpdatedAt.Equal(b.Document.UpdatedAt) {
			if a.Document.UpdatedAt.After(b.Document.UpdatedAt) {
				return -1
			}
			return 1
		}
		return cmp.Compare(a.Document.ID, b.Document.ID)
	})

	res.Total = len(matchedHits)

	limit := query.Limit
	if limit <= 0 {
		limit = DefaultSearchLimit
	}
	offset := query.Offset
	if offset < 0 {
		offset = 0
	}
	if offset >= len(matchedHits) {
		return res
	}
	end := offset + limit
	if end > len(matchedHits) {
		end = len(matchedHits)
	}

	page := matchedHits[offset:end]
	if query.Highlight {
		for i := range page {
			page[i].TitleHighlight = HighlightText(page[i].Document.Title, queryTokens, query.Fuzzy)
			page[i].SnippetHighlight = HighlightSnippet(page[i].Document.Body, queryTokens, query.Fuzzy, defaultSnippetMaxRunes)
		}
	}
	res.Hits = page
	return res
}
