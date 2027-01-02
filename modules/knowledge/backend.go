package knowledge

import (
	"context"
	"fmt"
	"maps"
	"sort"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/promovaweb/go-sdk/ai/filesearch/gemini"
	"github.com/promovaweb/go-sdk/core/tenant"
)

// IndexDocumentRequest representa o envio de um documento ao SearchBackend.
type IndexDocumentRequest struct {
	DocumentID      string
	ExternalStoreID string
	Title           string
	Filename        string
	MIMEType        string
	Data            []byte
	Metadata        map[string]string
}

// BackendQueryRequest define os parâmetros de consulta enviados ao SearchBackend.
type BackendQueryRequest struct {
	ExternalStoreIDs []string
	Question         string
	TopK             int
}

// BackendQueryResponse contém a resposta e citações retornadas pelo SearchBackend.
type BackendQueryResponse struct {
	Answer         string
	Citations      []Citation
	TokensUsed     int64
	CostMicroCents int64
}

// SearchBackend abstrai o motor de indexação e busca semântica (RAG).
type SearchBackend interface {
	CreateRemoteStore(ctx context.Context, displayName string) (string, error)
	DeleteRemoteStore(ctx context.Context, externalStoreID string) error
	IndexDocument(ctx context.Context, req IndexDocumentRequest) (string, error)
	DeleteDocument(ctx context.Context, externalDocID string) error
	Query(ctx context.Context, req BackendQueryRequest) (BackendQueryResponse, error)
}

// GeminiBackend implementa SearchBackend delegando diretamente para *gemini.Client
// (ai/filesearch/gemini).
type GeminiBackend struct {
	client *gemini.Client
	model  string
}

// GeminiBackendOption configura opções do GeminiBackend.
type GeminiBackendOption func(*GeminiBackend)

// WithGeminiModel sobrescreve o modelo utilizado nas consultas do GeminiBackend.
func WithGeminiModel(model string) GeminiBackendOption {
	return func(b *GeminiBackend) {
		b.model = strings.TrimSpace(model)
	}
}

// NewGeminiBackend cria um SearchBackend sobre *gemini.Client.
func NewGeminiBackend(client *gemini.Client, opts ...GeminiBackendOption) (*GeminiBackend, error) {
	if client == nil {
		return nil, fmt.Errorf("%w: gemini client is required", ErrInvalidInput)
	}
	b := &GeminiBackend{client: client}
	for _, opt := range opts {
		if opt != nil {
			opt(b)
		}
	}
	return b, nil
}

// CreateRemoteStore cria um File Search Store na Gemini API.
func (b *GeminiBackend) CreateRemoteStore(ctx context.Context, displayName string) (string, error) {
	store, err := b.client.CreateStore(ctx, displayName)
	if err != nil {
		return "", err
	}
	return store.Name, nil
}

// DeleteRemoteStore remove um File Search Store na Gemini API (force=true).
func (b *GeminiBackend) DeleteRemoteStore(ctx context.Context, externalStoreID string) error {
	if strings.TrimSpace(externalStoreID) == "" {
		return nil
	}
	return b.client.DeleteStore(ctx, externalStoreID, true)
}

// IndexDocument envia o conteúdo ao Gemini File Search Store e retorna o identificador do documento.
func (b *GeminiBackend) IndexDocument(ctx context.Context, req IndexDocumentRequest) (string, error) {
	displayName := strings.TrimSpace(req.Title)
	if displayName == "" {
		displayName = strings.TrimSpace(req.Filename)
	}
	res, err := b.client.UploadDocument(ctx, gemini.UploadRequest{
		ID:          req.DocumentID,
		StoreName:   req.ExternalStoreID,
		DisplayName: displayName,
		MIMEType:    req.MIMEType,
		Data:        req.Data,
		Metadata:    maps.Clone(req.Metadata),
	})
	if err != nil {
		return "", err
	}
	return res.Document.ID, nil
}

// DeleteDocument remove o documento do Gemini File Search e do seu MetadataStore.
func (b *GeminiBackend) DeleteDocument(ctx context.Context, externalDocID string) error {
	if strings.TrimSpace(externalDocID) == "" {
		return nil
	}
	return b.client.DeleteDocument(ctx, externalDocID)
}

// Query executa generateContent com file_search nos stores informados e converte citações e tokens.
func (b *GeminiBackend) Query(ctx context.Context, req BackendQueryRequest) (BackendQueryResponse, error) {
	resp, err := b.client.Query(ctx, gemini.QueryRequest{
		Model:      b.model,
		Prompt:     req.Question,
		StoreNames: req.ExternalStoreIDs,
	})
	if err != nil {
		return BackendQueryResponse{}, err
	}

	citations := make([]Citation, 0, len(resp.Citations))
	for _, c := range resp.Citations {
		docID := c.DocumentName
		if docID == "" {
			docID = c.URI
		}
		citations = append(citations, Citation{
			DocumentID: docID,
			Title:      c.Title,
			Snippet:    c.Text,
			Score:      c.Confidence,
		})
	}
	if req.TopK > 0 && len(citations) > req.TopK {
		citations = citations[:req.TopK]
	}

	return BackendQueryResponse{
		Answer:     resp.Text,
		Citations:  citations,
		TokensUsed: resp.Usage.TotalTokens,
	}, nil
}

type memoryIndexedDoc struct {
	id      string
	storeID string
	title   string
	content string
}

// MemoryBackend implementa SearchBackend em memória de forma thread-safe para testes 100% offline.
type MemoryBackend struct {
	mu     sync.RWMutex
	seq    atomic.Uint64
	stores map[string]map[string]string             // tenantID -> storeID -> displayName
	docs   map[string]map[string]memoryIndexedDoc   // tenantID -> externalDocID -> doc
}

// NewMemoryBackend cria um SearchBackend em memória.
func NewMemoryBackend() *MemoryBackend {
	return &MemoryBackend{
		stores: make(map[string]map[string]string),
		docs:   make(map[string]map[string]memoryIndexedDoc),
	}
}

// CreateRemoteStore cria um store remoto simulado no namespace do tenant.
func (m *MemoryBackend) CreateRemoteStore(ctx context.Context, displayName string) (string, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return "", err
	}
	id := fmt.Sprintf("fileSearchStores/mem-%d", m.seq.Add(1))

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.stores[tenantID] == nil {
		m.stores[tenantID] = make(map[string]string)
	}
	m.stores[tenantID][id] = displayName
	return id, nil
}

// DeleteRemoteStore remove o store simulado e seus documentos indexados no tenant.
func (m *MemoryBackend) DeleteRemoteStore(ctx context.Context, externalStoreID string) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if byTenant := m.stores[tenantID]; byTenant != nil {
		delete(byTenant, externalStoreID)
	}
	if byTenantDocs := m.docs[tenantID]; byTenantDocs != nil {
		for docID, doc := range byTenantDocs {
			if doc.storeID == externalStoreID {
				delete(byTenantDocs, docID)
			}
		}
	}
	return nil
}

// IndexDocument armazena o conteúdo do documento em memória para busca offline.
func (m *MemoryBackend) IndexDocument(ctx context.Context, req IndexDocumentRequest) (string, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return "", err
	}
	extID := req.DocumentID
	if strings.TrimSpace(extID) == "" {
		extID = fmt.Sprintf("memdoc-%d", m.seq.Add(1))
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = req.Filename
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.docs[tenantID] == nil {
		m.docs[tenantID] = make(map[string]memoryIndexedDoc)
	}
	m.docs[tenantID][extID] = memoryIndexedDoc{
		id:      extID,
		storeID: req.ExternalStoreID,
		title:   title,
		content: string(req.Data),
	}
	return extID, nil
}

// DeleteDocument remove o documento indexado do MemoryBackend.
func (m *MemoryBackend) DeleteDocument(ctx context.Context, externalDocID string) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if byTenant := m.docs[tenantID]; byTenant != nil {
		delete(byTenant, externalDocID)
	}
	return nil
}

// Query realiza busca por relevância lexical nos documentos dos stores informados.
func (m *MemoryBackend) Query(ctx context.Context, req BackendQueryRequest) (BackendQueryResponse, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return BackendQueryResponse{}, err
	}

	allowedStores := make(map[string]struct{}, len(req.ExternalStoreIDs))
	for _, s := range req.ExternalStoreIDs {
		allowedStores[s] = struct{}{}
	}
	terms := tokenizeTerms(req.Question)

	m.mu.RLock()
	byTenant := m.docs[tenantID]
	type scored struct {
		doc   memoryIndexedDoc
		score float64
	}
	var matches []scored
	for _, doc := range byTenant {
		if len(allowedStores) > 0 {
			if _, ok := allowedStores[doc.storeID]; !ok {
				continue
			}
		}
		haystack := strings.ToLower(doc.title + " " + doc.content)
		hits := 0
		for _, term := range terms {
			if strings.Contains(haystack, term) {
				hits++
			}
		}
		if hits > 0 {
			score := float64(hits) / float64(len(terms))
			matches = append(matches, scored{doc: doc, score: score})
		}
	}
	m.mu.RUnlock()

	sort.Slice(matches, func(i, j int) bool {
		if matches[i].score != matches[j].score {
			return matches[i].score > matches[j].score
		}
		return matches[i].doc.id < matches[j].doc.id
	})

	topK := req.TopK
	if topK <= 0 {
		topK = 5
	}
	if len(matches) > topK {
		matches = matches[:topK]
	}

	citations := make([]Citation, 0, len(matches))
	var snippets []string
	for _, match := range matches {
		snippet := strings.TrimSpace(match.doc.content)
		if len(snippet) > 160 {
			snippet = snippet[:160] + "..."
		}
		citations = append(citations, Citation{
			DocumentID: match.doc.id,
			Title:      match.doc.title,
			Snippet:    snippet,
			Score:      match.score,
		})
		snippets = append(snippets, snippet)
	}

	answer := "Nenhum trecho relevante encontrado na base de conhecimento."
	if len(snippets) > 0 {
		answer = strings.Join(snippets, "\n")
	}
	tokens := int64(len(strings.Fields(req.Question)) + len(strings.Fields(answer)) + 10)
	return BackendQueryResponse{
		Answer:     answer,
		Citations:  citations,
		TokensUsed: tokens,
	}, nil
}

func tokenizeTerms(q string) []string {
	fields := strings.Fields(strings.ToLower(q))
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		cleaned := strings.Trim(f, ".,;:!?\"'()[]{}")
		if len(cleaned) >= 2 {
			out = append(out, cleaned)
		}
	}
	if len(out) == 0 && strings.TrimSpace(q) != "" {
		out = append(out, strings.ToLower(strings.TrimSpace(q)))
	}
	return out
}
