package memory

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/ai"
	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

// Option configura o comportamento do Service.
type Option func(*Service)

// WithClock sobrescreve o relogio usado pelo Service para timestamps e expiracao.
func WithClock(clock func() time.Time) Option {
	return func(s *Service) {
		if clock != nil {
			s.clock = clock
		}
	}
}

// WithExtractor configura o extrator automatico usado em ExtractFromSession.
func WithExtractor(extractor Extractor) Option {
	return func(s *Service) {
		s.extractor = extractor
	}
}

// WithIDGenerator sobrescreve o gerador de IDs para novos itens e correcoes.
func WithIDGenerator(gen func() string) Option {
	return func(s *Service) {
		if gen != nil {
			s.idGen = gen
		}
	}
}

// Service orquestra a memoria em 3 camadas com isolamento multi-tenant
// fail-closed via tenant.Require(ctx).
type Service struct {
	store     Store
	clock     func() time.Time
	extractor Extractor
	idGen     func() string
}

// NewService cria um Service usando o Store informado (ou NewMemoryStore quando nil).
func NewService(store Store, opts ...Option) *Service {
	if store == nil {
		store = NewMemoryStore()
	}
	s := &Service{
		store: store,
		clock: func() time.Time { return time.Now().UTC() },
		idGen: defaultID,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

func defaultID() string {
	var buf [12]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return fmt.Sprintf("mem_%d", time.Now().UnixNano())
	}
	return "mem_" + hex.EncodeToString(buf[:])
}

func (s *Service) resolveActorMetadata(ctx context.Context, item *MemoryItem) {
	actor, ok := identity.FromContext(ctx)
	if !ok || !actor.IsAuthenticated() {
		return
	}
	if item.Metadata == nil {
		item.Metadata = make(map[string]string, 1)
	}
	if _, exists := item.Metadata["actor_id"]; !exists {
		item.Metadata["actor_id"] = actor.ID
	}
}

// Remember grava um item de memoria no tenant do contexto. Se Key nao for vazia
// e ja existir um item com o mesmo (Subject, Kind, Key), realiza upsert.
func (s *Service) Remember(ctx context.Context, item MemoryItem) (MemoryItem, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return MemoryItem{}, err
	}
	if err := item.Subject().Validate(); err != nil {
		return MemoryItem{}, err
	}
	if !item.Kind.Valid() {
		return MemoryItem{}, fmt.Errorf("%w: unknown kind %q", ErrInvalidMemory, item.Kind)
	}
	if strings.TrimSpace(item.Content) == "" {
		return MemoryItem{}, fmt.Errorf("%w: content is required", ErrInvalidMemory)
	}
	if item.Confidence < 0 || item.Confidence > 1 {
		return MemoryItem{}, fmt.Errorf("%w: confidence must be between 0 and 1", ErrInvalidMemory)
	}
	if item.Confidence == 0 {
		item.Confidence = 1.0
	}

	now := s.clock().UTC()
	item.TenantID = tenantID
	if strings.TrimSpace(item.ID) == "" {
		item.ID = s.idGen()
	}
	if item.CreatedAt.IsZero() {
		item.CreatedAt = now
	}
	item.UpdatedAt = now
	s.resolveActorMetadata(ctx, &item)

	return s.store.Save(ctx, item)
}

// Recall busca itens de memoria do tenant filtrando por sujeito, tipos, tags,
// termo textual e expiracao.
func (s *Service) Recall(ctx context.Context, filter RecallFilter) ([]MemoryItem, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	if filter.Subject != nil {
		if err := filter.Subject.Validate(); err != nil {
			return nil, err
		}
	}
	return s.store.List(ctx, tenantID, filter, s.clock().UTC())
}

// Update atualiza um item existente no tenant do contexto.
func (s *Service) Update(ctx context.Context, item MemoryItem) (MemoryItem, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return MemoryItem{}, err
	}
	if strings.TrimSpace(item.ID) == "" {
		return MemoryItem{}, fmt.Errorf("%w: id is required", ErrInvalidMemory)
	}
	if err := item.Subject().Validate(); err != nil {
		return MemoryItem{}, err
	}
	if !item.Kind.Valid() {
		return MemoryItem{}, fmt.Errorf("%w: unknown kind %q", ErrInvalidMemory, item.Kind)
	}
	if strings.TrimSpace(item.Content) == "" {
		return MemoryItem{}, fmt.Errorf("%w: content is required", ErrInvalidMemory)
	}
	if item.Confidence < 0 || item.Confidence > 1 {
		return MemoryItem{}, fmt.Errorf("%w: confidence must be between 0 and 1", ErrInvalidMemory)
	}

	item.TenantID = tenantID
	item.UpdatedAt = s.clock().UTC()
	return s.store.Update(ctx, item)
}

// Forget remove um item individual pelo ID no tenant do contexto.
func (s *Service) Forget(ctx context.Context, id string) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("%w: id is required", ErrInvalidMemory)
	}
	return s.store.Delete(ctx, tenantID, id)
}

// ForgetSubject remove todos os itens de memoria de um sujeito no tenant (LGPD).
func (s *Service) ForgetSubject(ctx context.Context, subject Subject) (int64, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return 0, err
	}
	if err := subject.Validate(); err != nil {
		return 0, err
	}
	return s.store.DeleteBySubject(ctx, tenantID, subject)
}

// PruneExpired remove itens expirados do tenant no instante atual.
func (s *Service) PruneExpired(ctx context.Context) (int64, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return 0, err
	}
	return s.store.PruneExpired(ctx, tenantID, s.clock().UTC())
}

// RecordCorrection registra uma licao aprendida apos correcao humana de um agente.
func (s *Service) RecordCorrection(ctx context.Context, agentID, input, wrongOutput, correctedOutput, rule string) (CorrectionRecord, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return CorrectionRecord{}, err
	}
	if strings.TrimSpace(agentID) == "" {
		return CorrectionRecord{}, fmt.Errorf("%w: agentID is required", ErrInvalidMemory)
	}
	if strings.TrimSpace(rule) == "" {
		return CorrectionRecord{}, fmt.Errorf("%w: rule is required", ErrInvalidMemory)
	}

	rec := CorrectionRecord{
		ID:              s.idGen(),
		TenantID:        tenantID,
		AgentID:         agentID,
		Input:           input,
		WrongOutput:     wrongOutput,
		CorrectedOutput: correctedOutput,
		Rule:            rule,
		CreatedAt:       s.clock().UTC(),
	}
	return s.store.SaveCorrection(ctx, rec)
}

// ListCorrections retorna as correcoes registradas para o tenant e agentID opcional.
func (s *Service) ListCorrections(ctx context.Context, agentID string, limit int) ([]CorrectionRecord, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	return s.store.ListCorrections(ctx, tenantID, agentID, limit)
}

// BuildContextPrompt monta um bloco em Markdown com fatos, preferencias e
// correcoes recentes pronto para injetar no system prompt de ai/agents.
func (s *Service) BuildContextPrompt(ctx context.Context, subject Subject, agentID string, limit int) (string, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return "", err
	}
	if err := subject.Validate(); err != nil {
		return "", err
	}

	items, err := s.store.List(ctx, tenantID, RecallFilter{
		Subject: &subject,
		Limit:   limit,
	}, s.clock().UTC())
	if err != nil {
		return "", err
	}

	var corrections []CorrectionRecord
	if agentID != "" {
		corrections, err = s.store.ListCorrections(ctx, tenantID, agentID, limit)
		if err != nil {
			return "", err
		}
	}

	if len(items) == 0 && len(corrections) == 0 {
		return "", nil
	}

	var facts, prefs, episodic []MemoryItem
	for _, it := range items {
		switch it.Kind {
		case KindPreference:
			prefs = append(prefs, it)
		case KindEpisodic, KindCorrection:
			episodic = append(episodic, it)
		default:
			facts = append(facts, it)
		}
	}

	var b strings.Builder
	b.WriteString("## Memória do Contexto\n")

	if len(facts) > 0 {
		b.WriteString("\n### Fatos\n")
		for _, f := range facts {
			if f.Key != "" {
				fmt.Fprintf(&b, "- **%s:** %s\n", f.Key, f.Content)
			} else {
				fmt.Fprintf(&b, "- %s\n", f.Content)
			}
		}
	}
	if len(prefs) > 0 {
		b.WriteString("\n### Preferências\n")
		for _, p := range prefs {
			if p.Key != "" {
				fmt.Fprintf(&b, "- **%s:** %s\n", p.Key, p.Content)
			} else {
				fmt.Fprintf(&b, "- %s\n", p.Content)
			}
		}
	}
	if len(episodic) > 0 {
		b.WriteString("\n### Episódios Recentes\n")
		for _, e := range episodic {
			fmt.Fprintf(&b, "- %s\n", e.Content)
		}
	}
	if len(corrections) > 0 {
		b.WriteString("\n### Lições Aprendidas (Correções)\n")
		for _, c := range corrections {
			fmt.Fprintf(&b, "- %s\n", c.Rule)
		}
	}

	return strings.TrimSpace(b.String()), nil
}

// ExtractFromSession executa o Extractor configurado sobre as mensagens de uma
// sessao, persiste os itens via Remember e devolve os itens salvos.
func (s *Service) ExtractFromSession(ctx context.Context, subject Subject, sessionID string, messages []ai.Message) ([]MemoryItem, error) {
	if _, err := tenant.Require(ctx); err != nil {
		return nil, err
	}
	if err := subject.Validate(); err != nil {
		return nil, err
	}
	if s.extractor == nil {
		return nil, fmt.Errorf("%w: no extractor configured", ErrInvalidMemory)
	}
	if len(messages) == 0 {
		return []MemoryItem{}, nil
	}

	extracted, err := s.extractor.Extract(ctx, subject, messages)
	if err != nil {
		return nil, err
	}

	saved := make([]MemoryItem, 0, len(extracted))
	for _, item := range extracted {
		item.SubjectKind = subject.Kind
		item.SubjectID = subject.ID
		if item.SourceSessionID == "" {
			item.SourceSessionID = sessionID
		}
		res, err := s.Remember(ctx, item)
		if err != nil {
			return saved, err
		}
		saved = append(saved, res)
	}
	return saved, nil
}
