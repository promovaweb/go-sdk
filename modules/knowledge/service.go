package knowledge

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/events"
)

const (
	TopicBaseCreated      = "knowledge.base.created"
	TopicBaseDeleted      = "knowledge.base.deleted"
	TopicDocumentIndexed  = "knowledge.document.indexed"
	TopicDocumentDeleted  = "knowledge.document.deleted"
	TopicQueryExecuted    = "knowledge.query.executed"
	TopicQueryRated       = "knowledge.query.rated"
)

// Option configura dependências opcionais do Service.
type Option func(*Service)

// WithAccessChecker injeta uma política customizada de autorização por KnowledgeBase.
func WithAccessChecker(fn AccessCheckerFunc) Option {
	return func(s *Service) {
		s.accessChecker = fn
	}
}

// WithUsageRecorder injeta um consumidor de logs de uso (ex.: modules/billing).
func WithUsageRecorder(fn UsageRecorderFunc) Option {
	return func(s *Service) {
		s.usageRecorder = fn
	}
}

// WithEventBus injeta um *events.Bus para publicação de eventos de domínio.
func WithEventBus(bus *events.Bus) Option {
	return func(s *Service) {
		s.bus = bus
	}
}

// WithClock injeta uma função de relógio para timestamps determinísticos.
func WithClock(clock func() time.Time) Option {
	return func(s *Service) {
		if clock != nil {
			s.clock = clock
		}
	}
}

// WithIDGenerator injeta um gerador de identificadores customizado.
func WithIDGenerator(fn func(prefix string) string) Option {
	return func(s *Service) {
		if fn != nil {
			s.idGen = fn
		}
	}
}

// Service orquestra bases de conhecimento, documentos, controle de acesso, consultas RAG e telemetria.
type Service struct {
	store         Store
	backend       SearchBackend
	accessChecker AccessCheckerFunc
	usageRecorder UsageRecorderFunc
	bus           *events.Bus
	clock         func() time.Time
	idGen         func(prefix string) string
}

// NewService cria um Service pronto para uso concorrente.
func NewService(store Store, backend SearchBackend, opts ...Option) *Service {
	if store == nil {
		store = NewMemoryStore()
	}
	if backend == nil {
		backend = NewMemoryBackend()
	}
	s := &Service{
		store:   store,
		backend: backend,
		clock:   func() time.Time { return time.Now().UTC() },
		idGen:   defaultIDGenerator,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

// CreateBase cria uma nova KnowledgeBase e inicializa seu store remoto no SearchBackend.
func (s *Service) CreateBase(ctx context.Context, input CreateBaseInput) (KnowledgeBase, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return KnowledgeBase{}, err
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return KnowledgeBase{}, fmt.Errorf("%w: name is required", ErrInvalidInput)
	}
	vis := input.Visibility
	if vis == "" {
		vis = VisibilityInternal
	}
	if !vis.Valid() {
		return KnowledgeBase{}, fmt.Errorf("%w: invalid visibility %q", ErrInvalidInput, vis)
	}

	extStoreID, err := s.backend.CreateRemoteStore(ctx, name)
	if err != nil {
		return KnowledgeBase{}, err
	}

	id := strings.TrimSpace(input.ID)
	if id == "" {
		id = s.idGen("kb")
	}
	now := s.clock().UTC()
	base := KnowledgeBase{
		ID:              id,
		TenantID:        tenantID,
		Name:            name,
		Description:     strings.TrimSpace(input.Description),
		Visibility:      vis,
		AccountID:       strings.TrimSpace(input.AccountID),
		AllowedRoles:    slices.Clone(input.AllowedRoles),
		ExternalStoreID: extStoreID,
		DocumentCount:   0,
		Active:          true,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := s.store.SaveBase(ctx, base); err != nil {
		_ = s.backend.DeleteRemoteStore(ctx, extStoreID)
		return KnowledgeBase{}, err
	}
	s.publish(ctx, TopicBaseCreated, base)
	return base, nil
}

// GetBase retorna uma KnowledgeBase pelo ID dentro do tenant atual.
func (s *Service) GetBase(ctx context.Context, id string) (KnowledgeBase, error) {
	if _, err := tenant.Require(ctx); err != nil {
		return KnowledgeBase{}, err
	}
	if strings.TrimSpace(id) == "" {
		return KnowledgeBase{}, fmt.Errorf("%w: base id is required", ErrInvalidInput)
	}
	return s.store.GetBase(ctx, id)
}

// ListBases lista as bases do tenant aplicando filtros opcionais.
func (s *Service) ListBases(ctx context.Context, filter BaseFilter) ([]KnowledgeBase, error) {
	if _, err := tenant.Require(ctx); err != nil {
		return nil, err
	}
	return s.store.ListBases(ctx, filter)
}

// DeleteBase remove a base localmente e exclui o store remoto no SearchBackend.
func (s *Service) DeleteBase(ctx context.Context, id string) error {
	if _, err := tenant.Require(ctx); err != nil {
		return err
	}
	base, err := s.store.GetBase(ctx, id)
	if err != nil {
		return err
	}
	if base.ExternalStoreID != "" {
		if err := s.backend.DeleteRemoteStore(ctx, base.ExternalStoreID); err != nil {
			return err
		}
	}
	if err := s.store.DeleteBase(ctx, id); err != nil {
		return err
	}
	s.publish(ctx, TopicBaseDeleted, map[string]string{"base_id": id})
	return nil
}

// UploadDocument calcula SHA-256 para deduplicação, incrementa Version para o mesmo filename,
// indexa o arquivo no SearchBackend e atualiza a contagem da base.
func (s *Service) UploadDocument(ctx context.Context, input UploadDocumentInput) (Document, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Document{}, err
	}
	if strings.TrimSpace(input.BaseID) == "" {
		return Document{}, fmt.Errorf("%w: base_id is required", ErrInvalidInput)
	}
	base, err := s.store.GetBase(ctx, input.BaseID)
	if err != nil {
		return Document{}, err
	}
	if !base.Active {
		return Document{}, ErrBaseInactive
	}

	var data []byte
	if input.Content != nil {
		data, err = io.ReadAll(input.Content)
		if err != nil {
			return Document{}, fmt.Errorf("knowledge: read content: %w", err)
		}
	} else {
		data = input.Data
	}
	if len(data) == 0 {
		return Document{}, fmt.Errorf("%w: document content is empty", ErrInvalidInput)
	}

	sum := sha256.Sum256(data)
	shaHex := hex.EncodeToString(sum[:])

	// Deduplicação por base + SHA-256: evita reenvio ao SearchBackend.
	if existing, found, err := s.store.FindDocumentBySHA256(ctx, base.ID, shaHex); err != nil {
		return Document{}, err
	} else if found {
		return existing, nil
	}

	filename := strings.TrimSpace(input.Filename)
	if filename == "" {
		filename = "document-" + shaHex[:12]
	}
	title := strings.TrimSpace(input.Title)
	if title == "" {
		title = filename
	}
	mimeType := strings.TrimSpace(input.MIMEType)
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}

	// Versionamento automático quando já existe documento com mesmo filename na base.
	version := 1
	existingDocs, err := s.store.ListDocuments(ctx, base.ID, DocumentFilter{})
	if err != nil {
		return Document{}, err
	}
	for _, d := range existingDocs {
		if d.Filename == filename && d.Version >= version {
			version = d.Version + 1
		}
	}

	docID := strings.TrimSpace(input.ID)
	if docID == "" {
		docID = s.idGen("doc")
	}
	var uploadedBy string
	if actor, ok := identity.FromContext(ctx); ok && actor.IsAuthenticated() {
		uploadedBy = actor.ID
	}

	extDocID, err := s.backend.IndexDocument(ctx, IndexDocumentRequest{
		DocumentID:      docID,
		ExternalStoreID: base.ExternalStoreID,
		Title:           title,
		Filename:        filename,
		MIMEType:        mimeType,
		Data:            data,
		Metadata:        maps.Clone(input.Metadata),
	})
	if err != nil {
		return Document{}, err
	}

	now := s.clock().UTC()
	doc := Document{
		ID:            docID,
		TenantID:      tenantID,
		BaseID:        base.ID,
		ExternalDocID: extDocID,
		Title:         title,
		Filename:      filename,
		MIMEType:      mimeType,
		SHA256:        shaHex,
		ByteSize:      int64(len(data)),
		Version:       version,
		Status:        StatusIndexed,
		Tags:          slices.Clone(input.Tags),
		Metadata:      maps.Clone(input.Metadata),
		UploadedBy:    uploadedBy,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := s.store.SaveDocument(ctx, doc); err != nil {
		return Document{}, err
	}

	base.DocumentCount++
	base.UpdatedAt = now
	if err := s.store.SaveBase(ctx, base); err != nil {
		return Document{}, err
	}

	s.publish(ctx, TopicDocumentIndexed, doc)
	return doc, nil
}

// ListDocuments lista documentos de uma base dentro do tenant atual.
func (s *Service) ListDocuments(ctx context.Context, baseID string, filter DocumentFilter) ([]Document, error) {
	if _, err := tenant.Require(ctx); err != nil {
		return nil, err
	}
	return s.store.ListDocuments(ctx, baseID, filter)
}

// DeleteDocument remove um documento do SearchBackend e do Store, atualizando DocumentCount.
func (s *Service) DeleteDocument(ctx context.Context, baseID, docID string) error {
	if _, err := tenant.Require(ctx); err != nil {
		return err
	}
	doc, err := s.store.GetDocument(ctx, baseID, docID)
	if err != nil {
		return err
	}
	if doc.ExternalDocID != "" {
		if err := s.backend.DeleteDocument(ctx, doc.ExternalDocID); err != nil {
			return err
		}
	}
	if err := s.store.DeleteDocument(ctx, baseID, docID); err != nil {
		return err
	}
	if base, err := s.store.GetBase(ctx, baseID); err == nil {
		if base.DocumentCount > 0 {
			base.DocumentCount--
		}
		base.UpdatedAt = s.clock().UTC()
		_ = s.store.SaveBase(ctx, base)
	}
	s.publish(ctx, TopicDocumentDeleted, map[string]string{"base_id": baseID, "document_id": docID})
	return nil
}

// Query verifica permissão de acesso em cada base, executa a busca no SearchBackend,
// persiste QueryLog e invoca UsageRecorder (quando configurado).
func (s *Service) Query(ctx context.Context, req QueryRequest) (QueryResult, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return QueryResult{}, err
	}
	question := strings.TrimSpace(req.Question)
	if question == "" {
		return QueryResult{}, fmt.Errorf("%w: question is required", ErrInvalidInput)
	}

	actor, _ := identity.FromContext(ctx)
	var targetBases []KnowledgeBase

	if len(req.BaseIDs) > 0 {
		for _, baseID := range req.BaseIDs {
			base, err := s.store.GetBase(ctx, baseID)
			if err != nil {
				return QueryResult{}, err
			}
			if !base.Active {
				return QueryResult{}, ErrBaseInactive
			}
			if err := s.checkAccess(ctx, actor, base); err != nil {
				return QueryResult{}, err
			}
			targetBases = append(targetBases, base)
		}
	} else {
		all, err := s.store.ListBases(ctx, BaseFilter{ActiveOnly: true})
		if err != nil {
			return QueryResult{}, err
		}
		for _, base := range all {
			if s.checkAccess(ctx, actor, base) == nil {
				targetBases = append(targetBases, base)
			}
		}
		if len(targetBases) == 0 {
			return QueryResult{}, ErrNoAccessibleBases
		}
	}

	storeIDs := make([]string, 0, len(targetBases))
	for _, b := range targetBases {
		if b.ExternalStoreID != "" {
			storeIDs = append(storeIDs, b.ExternalStoreID)
		}
	}

	started := time.Now()
	resp, err := s.backend.Query(ctx, BackendQueryRequest{
		ExternalStoreIDs: storeIDs,
		Question:         question,
		TopK:             req.TopK,
	})
	if err != nil {
		return QueryResult{}, err
	}
	latencyMs := time.Since(started).Milliseconds()

	primaryBaseID := targetBases[0].ID
	logID := s.idGen("qlog")
	qlog := QueryLog{
		ID:             logID,
		TenantID:       tenantID,
		BaseID:         primaryBaseID,
		ActorID:        actor.ID,
		AgentID:        strings.TrimSpace(req.AgentID),
		Question:       question,
		Answer:         resp.Answer,
		Citations:      slices.Clone(resp.Citations),
		TokensUsed:     resp.TokensUsed,
		LatencyMs:      latencyMs,
		CostMicroCents: resp.CostMicroCents,
		CreatedAt:      s.clock().UTC(),
	}
	if err := s.store.SaveQueryLog(ctx, qlog); err != nil {
		return QueryResult{}, err
	}
	if s.usageRecorder != nil {
		if err := s.usageRecorder(ctx, qlog.Clone()); err != nil {
			return QueryResult{}, err
		}
	}

	s.publish(ctx, TopicQueryExecuted, qlog)

	return QueryResult{
		QueryLogID:     logID,
		Answer:         resp.Answer,
		Citations:      slices.Clone(resp.Citations),
		TokensUsed:     resp.TokensUsed,
		LatencyMs:      latencyMs,
		CostMicroCents: resp.CostMicroCents,
	}, nil
}

// RateQuery registra o feedback de utilidade (helpful) de uma consulta executada.
func (s *Service) RateQuery(ctx context.Context, queryLogID string, helpful bool) error {
	if _, err := tenant.Require(ctx); err != nil {
		return err
	}
	if strings.TrimSpace(queryLogID) == "" {
		return fmt.Errorf("%w: query_log_id is required", ErrInvalidInput)
	}
	if err := s.store.UpdateQueryLogHelpful(ctx, queryLogID, helpful); err != nil {
		return err
	}
	s.publish(ctx, TopicQueryRated, map[string]any{
		"query_log_id": queryLogID,
		"helpful":      helpful,
	})
	return nil
}

// ListQueryLogs lista os logs de consulta do tenant atual.
func (s *Service) ListQueryLogs(ctx context.Context, filter QueryLogFilter) ([]QueryLog, error) {
	if _, err := tenant.Require(ctx); err != nil {
		return nil, err
	}
	return s.store.ListQueryLogs(ctx, filter)
}

// GetUsageStats agrega métricas de consumo e feedback das consultas do tenant.
func (s *Service) GetUsageStats(ctx context.Context, filter QueryLogFilter) (UsageStats, error) {
	logs, err := s.ListQueryLogs(ctx, filter)
	if err != nil {
		return UsageStats{}, err
	}
	stats := UsageStats{
		ByBase:  make(map[string]int64),
		ByAgent: make(map[string]int64),
	}
	var totalLatency int64
	for _, l := range logs {
		stats.TotalQueries++
		stats.TotalTokens += l.TokensUsed
		stats.TotalCostMicroCents += l.CostMicroCents
		totalLatency += l.LatencyMs
		if l.Helpful != nil {
			if *l.Helpful {
				stats.HelpfulCount++
			} else {
				stats.UnhelpfulCount++
			}
		}
		if l.BaseID != "" {
			stats.ByBase[l.BaseID]++
		}
		if l.AgentID != "" {
			stats.ByAgent[l.AgentID]++
		}
	}
	if stats.TotalQueries > 0 {
		stats.AvgLatencyMs = totalLatency / stats.TotalQueries
	}
	return stats, nil
}

func (s *Service) checkAccess(ctx context.Context, actor identity.Actor, base KnowledgeBase) error {
	switch base.Visibility {
	case VisibilityPublic:
		// Qualquer ator (inclusive anônimo) pode consultar, salvo se AccessChecker negar.
	case VisibilityInternal:
		if !actor.IsAuthenticated() {
			return ErrAccessDenied
		}
		if len(base.AllowedRoles) > 0 && !actor.HasAnyRole(base.AllowedRoles...) {
			return ErrAccessDenied
		}
	case VisibilityAccount:
		if !actor.IsAuthenticated() {
			return ErrAccessDenied
		}
		if base.AccountID != "" {
			if accID := actor.Metadata["account_id"]; accID != "" && accID != base.AccountID {
				return ErrAccessDenied
			}
		}
		if len(base.AllowedRoles) > 0 && !actor.HasAnyRole(base.AllowedRoles...) {
			return ErrAccessDenied
		}
	case VisibilityRestricted:
		if !actor.IsAuthenticated() {
			return ErrAccessDenied
		}
		if len(base.AllowedRoles) > 0 {
			if !actor.HasAnyRole(base.AllowedRoles...) {
				return ErrAccessDenied
			}
		} else if s.accessChecker == nil {
			return ErrAccessDenied
		}
	default:
		return ErrAccessDenied
	}

	if s.accessChecker != nil {
		if err := s.accessChecker(ctx, actor, base.Clone()); err != nil {
			return fmt.Errorf("%w: %w", ErrAccessDenied, err)
		}
	}
	return nil
}

func (s *Service) publish(ctx context.Context, topic string, payload any) {
	if s.bus == nil {
		return
	}
	_, _ = s.bus.Publish(ctx, topic, payload)
}

func defaultIDGenerator(prefix string) string {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano())
	}
	return prefix + "-" + hex.EncodeToString(b[:])
}
