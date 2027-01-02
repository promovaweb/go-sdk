package contacts

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

var (
	// ErrNotFound indica que o contato não foi encontrado no tenant informado.
	ErrNotFound = errors.New("contacts: contato não encontrado")
	// ErrInvalidContactID indica que o identificador do contato é vazio.
	ErrInvalidContactID = errors.New("contacts: identificador do contato inválido")
	// ErrInvalidContact indica que o contato não possui dados mínimos de identificação.
	ErrInvalidContact = errors.New("contacts: informe ao menos nome, e-mail, telefone ou handle")
	// ErrInvalidEmail indica que o endereço de e-mail informado é inválido.
	ErrInvalidEmail = errors.New("contacts: e-mail inválido")
	// ErrInvalidPhone indica que o telefone informado é inválido.
	ErrInvalidPhone = errors.New("contacts: telefone inválido")
	// ErrInvalidHandle indica que o handle informado é inválido.
	ErrInvalidHandle = errors.New("contacts: handle inválido")
	// ErrDuplicateEmail indica que já existe outro contato com o mesmo e-mail no tenant.
	ErrDuplicateEmail = errors.New("contacts: e-mail já cadastrado no tenant")
	// ErrDuplicatePhone indica que já existe outro contato com o mesmo telefone no tenant.
	ErrDuplicatePhone = errors.New("contacts: telefone já cadastrado no tenant")
	// ErrSameContact indica tentativa de mesclar um contato com ele mesmo.
	ErrSameContact = errors.New("contacts: não é possível mesclar o contato consigo mesmo")
)

// Contact representa um contato isolado por tenant.
type Contact struct {
	ID           string
	TenantID     string
	Name         string
	Email        string
	Phone        string
	Handle       string
	Company      string
	Role         string
	OwnerID      string
	Tags         []string
	CustomFields map[string]string
	Notes        string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// Clone retorna uma cópia profunda do contato para evitar mutações concorrentes.
func (c Contact) Clone() Contact {
	out := c
	if c.Tags != nil {
		out.Tags = slices.Clone(c.Tags)
	}
	if c.CustomFields != nil {
		out.CustomFields = maps.Clone(c.CustomFields)
	}
	return out
}

// Filter define critérios de busca e paginação para listagem de contatos.
type Filter struct {
	Query   string
	OwnerID string
	Tag     string
	Limit   int
	Offset  int
}

// Store define o contrato de persistência multi-tenant de contatos.
type Store interface {
	Create(ctx context.Context, contact Contact) (Contact, error)
	Get(ctx context.Context, tenantID, id string) (Contact, error)
	FindByEmail(ctx context.Context, tenantID, email string) (Contact, error)
	FindByPhone(ctx context.Context, tenantID, phone string) (Contact, error)
	FindByHandle(ctx context.Context, tenantID, handle string) (Contact, error)
	Update(ctx context.Context, contact Contact) (Contact, error)
	Delete(ctx context.Context, tenantID, id string) error
	List(ctx context.Context, tenantID string, filter Filter) ([]Contact, error)
}

// Option configura o comportamento de Service.
type Option func(*Service)

// WithClock define o relógio usado para preencher CreatedAt e UpdatedAt.
func WithClock(clock func() time.Time) Option {
	return func(s *Service) {
		if clock != nil {
			s.clock = clock
		}
	}
}

// WithIDGenerator define o gerador de IDs usado quando Create recebe ID vazio.
func WithIDGenerator(gen func() string) Option {
	return func(s *Service) {
		if gen != nil {
			s.idGen = gen
		}
	}
}

// Service encapsula as regras de negócio multi-tenant de gestão de contatos.
type Service struct {
	store Store
	clock func() time.Time
	idGen func() string
}

// NewService cria um novo Service. Se store for nil, usa NewMemoryStore().
func NewService(store Store, opts ...Option) *Service {
	if store == nil {
		store = NewMemoryStore()
	}
	s := &Service{
		store: store,
		clock: func() time.Time { return time.Now().UTC() },
		idGen: defaultIDGenerator,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

// NormalizeEmail remove espaços nas extremidades e converte o e-mail para minúsculas.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// NormalizePhone mantém apenas dígitos e preserva o prefixo '+' quando presente no início.
func NormalizePhone(phone string) string {
	trimmed := strings.TrimSpace(phone)
	if trimmed == "" {
		return ""
	}
	hasPlus := strings.HasPrefix(trimmed, "+")
	var b strings.Builder
	b.Grow(len(trimmed))
	if hasPlus {
		b.WriteByte('+')
	}
	digits := 0
	for i := 0; i < len(trimmed); i++ {
		ch := trimmed[i]
		if ch >= '0' && ch <= '9' {
			b.WriteByte(ch)
			digits++
		}
	}
	if digits == 0 {
		return ""
	}
	return b.String()
}

// NormalizeHandle normaliza handles (ex: "@usuario") em minúsculas com prefixo '@'.
func NormalizeHandle(handle string) string {
	trimmed := strings.TrimSpace(handle)
	if trimmed == "" {
		return ""
	}
	trimmed = strings.TrimPrefix(trimmed, "@")
	trimmed = strings.TrimSpace(trimmed)
	if trimmed == "" {
		return ""
	}
	return "@" + strings.ToLower(trimmed)
}

// NormalizeTags remove espaços, descarta itens vazios e deduplica preservando a ordem.
func NormalizeTags(tags []string) []string {
	if len(tags) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(tags))
	out := make([]string, 0, len(tags))
	for _, raw := range tags {
		tag := strings.TrimSpace(raw)
		if tag == "" {
			continue
		}
		key := strings.ToLower(tag)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, tag)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// Create cria um novo contato no tenant do contexto.
func (s *Service) Create(ctx context.Context, contact Contact) (Contact, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return Contact{}, err
	}

	c, err := prepareContact(ctx, tenantID, contact)
	if err != nil {
		return Contact{}, err
	}

	if c.ID == "" {
		c.ID = s.idGen()
	}
	now := s.clock().UTC()
	c.CreatedAt = now
	c.UpdatedAt = now

	return s.store.Create(ctx, c)
}

// Get retorna um contato pelo ID dentro do tenant do contexto.
func (s *Service) Get(ctx context.Context, id string) (Contact, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return Contact{}, err
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return Contact{}, ErrInvalidContactID
	}
	return s.store.Get(ctx, tenantID, id)
}

// FindByEmail busca um contato pelo e-mail normalizado no tenant do contexto.
func (s *Service) FindByEmail(ctx context.Context, email string) (Contact, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return Contact{}, err
	}
	normalized := NormalizeEmail(email)
	if !isValidEmail(normalized) {
		return Contact{}, ErrInvalidEmail
	}
	return s.store.FindByEmail(ctx, tenantID, normalized)
}

// FindByPhone busca um contato pelo telefone normalizado no tenant do contexto.
func (s *Service) FindByPhone(ctx context.Context, phone string) (Contact, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return Contact{}, err
	}
	normalized := NormalizePhone(phone)
	if normalized == "" {
		return Contact{}, ErrInvalidPhone
	}
	return s.store.FindByPhone(ctx, tenantID, normalized)
}

// FindByHandle busca um contato pelo handle normalizado no tenant do contexto.
func (s *Service) FindByHandle(ctx context.Context, handle string) (Contact, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return Contact{}, err
	}
	normalized := NormalizeHandle(handle)
	if normalized == "" {
		return Contact{}, ErrInvalidHandle
	}
	return s.store.FindByHandle(ctx, tenantID, normalized)
}

// Update atualiza um contato existente no tenant do contexto preservando CreatedAt.
func (s *Service) Update(ctx context.Context, contact Contact) (Contact, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return Contact{}, err
	}
	id := strings.TrimSpace(contact.ID)
	if id == "" {
		return Contact{}, ErrInvalidContactID
	}

	existing, err := s.store.Get(ctx, tenantID, id)
	if err != nil {
		return Contact{}, err
	}

	c, err := prepareContact(ctx, tenantID, contact)
	if err != nil {
		return Contact{}, err
	}
	c.ID = existing.ID
	c.CreatedAt = existing.CreatedAt
	c.UpdatedAt = s.clock().UTC()

	return s.store.Update(ctx, c)
}

// Delete remove um contato pelo ID dentro do tenant do contexto.
func (s *Service) Delete(ctx context.Context, id string) error {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return err
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return ErrInvalidContactID
	}
	return s.store.Delete(ctx, tenantID, id)
}

// List retorna os contatos do tenant do contexto aplicando os filtros informados.
func (s *Service) List(ctx context.Context, filter Filter) ([]Contact, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return nil, err
	}
	return s.store.List(ctx, tenantID, filter)
}

// UpsertByEmail cria ou atualiza um contato deduplicando pelo e-mail no tenant do contexto.
// Retorna o contato resultante e true quando um novo registro foi criado.
func (s *Service) UpsertByEmail(ctx context.Context, contact Contact) (Contact, bool, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return Contact{}, false, err
	}
	email := NormalizeEmail(contact.Email)
	if !isValidEmail(email) {
		return Contact{}, false, ErrInvalidEmail
	}

	existing, err := s.store.FindByEmail(ctx, tenantID, email)
	if errors.Is(err, ErrNotFound) {
		created, createErr := s.Create(ctx, contact)
		return created, createErr == nil, createErr
	}
	if err != nil {
		return Contact{}, false, err
	}

	merged := applyUpsertPatch(existing, contact)
	updated, err := s.Update(ctx, merged)
	return updated, false, err
}

// UpsertByPhone cria ou atualiza um contato deduplicando pelo telefone no tenant do contexto.
// Retorna o contato resultante e true quando um novo registro foi criado.
func (s *Service) UpsertByPhone(ctx context.Context, contact Contact) (Contact, bool, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return Contact{}, false, err
	}
	phone := NormalizePhone(contact.Phone)
	if phone == "" {
		return Contact{}, false, ErrInvalidPhone
	}

	existing, err := s.store.FindByPhone(ctx, tenantID, phone)
	if errors.Is(err, ErrNotFound) {
		created, createErr := s.Create(ctx, contact)
		return created, createErr == nil, createErr
	}
	if err != nil {
		return Contact{}, false, err
	}

	merged := applyUpsertPatch(existing, contact)
	updated, err := s.Update(ctx, merged)
	return updated, false, err
}

// Merge mescla os dados do contato duplicado no contato principal e remove o duplicado.
// Campos já preenchidos no principal têm precedência; tags e custom fields são combinados.
func (s *Service) Merge(ctx context.Context, primaryID, duplicateID string) (Contact, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return Contact{}, err
	}
	primaryID = strings.TrimSpace(primaryID)
	duplicateID = strings.TrimSpace(duplicateID)
	if primaryID == "" || duplicateID == "" {
		return Contact{}, ErrInvalidContactID
	}
	if primaryID == duplicateID {
		return Contact{}, ErrSameContact
	}

	primary, err := s.store.Get(ctx, tenantID, primaryID)
	if err != nil {
		return Contact{}, err
	}
	duplicate, err := s.store.Get(ctx, tenantID, duplicateID)
	if err != nil {
		return Contact{}, err
	}

	merged := primary.Clone()
	if merged.Name == "" {
		merged.Name = duplicate.Name
	}
	if merged.Email == "" {
		merged.Email = duplicate.Email
	}
	if merged.Phone == "" {
		merged.Phone = duplicate.Phone
	}
	if merged.Handle == "" {
		merged.Handle = duplicate.Handle
	}
	if merged.Company == "" {
		merged.Company = duplicate.Company
	}
	if merged.Role == "" {
		merged.Role = duplicate.Role
	}
	if merged.OwnerID == "" {
		merged.OwnerID = duplicate.OwnerID
	}
	if duplicate.Notes != "" {
		if merged.Notes == "" {
			merged.Notes = duplicate.Notes
		} else if merged.Notes != duplicate.Notes {
			merged.Notes = merged.Notes + "\n" + duplicate.Notes
		}
	}

	combinedTags := make([]string, 0, len(merged.Tags)+len(duplicate.Tags))
	combinedTags = append(combinedTags, merged.Tags...)
	combinedTags = append(combinedTags, duplicate.Tags...)
	merged.Tags = NormalizeTags(combinedTags)

	if len(duplicate.CustomFields) > 0 {
		if merged.CustomFields == nil {
			merged.CustomFields = make(map[string]string, len(duplicate.CustomFields))
		}
		for k, v := range duplicate.CustomFields {
			if _, exists := merged.CustomFields[k]; !exists && v != "" {
				merged.CustomFields[k] = v
			}
		}
	}

	// Remove o duplicado antes de atualizar o principal para liberar eventuais
	// índices únicos de e-mail ou telefone herdados do registro duplicado.
	if err := s.store.Delete(ctx, tenantID, duplicate.ID); err != nil {
		return Contact{}, err
	}

	merged.UpdatedAt = s.clock().UTC()
	return s.store.Update(ctx, merged)
}

func applyUpsertPatch(existing, incoming Contact) Contact {
	out := existing.Clone()
	if v := strings.TrimSpace(incoming.Name); v != "" {
		out.Name = v
	}
	if v := NormalizeEmail(incoming.Email); v != "" {
		out.Email = v
	}
	if v := NormalizePhone(incoming.Phone); v != "" {
		out.Phone = v
	}
	if v := NormalizeHandle(incoming.Handle); v != "" {
		out.Handle = v
	}
	if v := strings.TrimSpace(incoming.Company); v != "" {
		out.Company = v
	}
	if v := strings.TrimSpace(incoming.Role); v != "" {
		out.Role = v
	}
	if v := strings.TrimSpace(incoming.OwnerID); v != "" {
		out.OwnerID = v
	}
	if v := strings.TrimSpace(incoming.Notes); v != "" {
		out.Notes = v
	}
	if len(incoming.Tags) > 0 {
		combined := make([]string, 0, len(out.Tags)+len(incoming.Tags))
		combined = append(combined, out.Tags...)
		combined = append(combined, incoming.Tags...)
		out.Tags = NormalizeTags(combined)
	}
	if len(incoming.CustomFields) > 0 {
		if out.CustomFields == nil {
			out.CustomFields = make(map[string]string, len(incoming.CustomFields))
		}
		for k, v := range incoming.CustomFields {
			key := strings.TrimSpace(k)
			if key != "" {
				out.CustomFields[key] = strings.TrimSpace(v)
			}
		}
	}
	return out
}

func requireTenant(ctx context.Context) (string, error) {
	id, ok := tenant.FromContext(ctx)
	if !ok || strings.TrimSpace(id) == "" {
		return "", tenant.ErrMissingTenant
	}
	return id, nil
}

func prepareContact(ctx context.Context, tenantID string, in Contact) (Contact, error) {
	c := in.Clone()
	c.ID = strings.TrimSpace(c.ID)
	c.TenantID = tenantID
	c.Name = strings.TrimSpace(c.Name)
	c.Email = NormalizeEmail(c.Email)
	c.Phone = NormalizePhone(c.Phone)
	c.Handle = NormalizeHandle(c.Handle)
	c.Company = strings.TrimSpace(c.Company)
	c.Role = strings.TrimSpace(c.Role)
	c.OwnerID = strings.TrimSpace(c.OwnerID)
	c.Notes = strings.TrimSpace(c.Notes)
	c.Tags = NormalizeTags(c.Tags)

	if c.OwnerID == "" {
		if actor, ok := identity.FromContext(ctx); ok && actor.ID != "" {
			c.OwnerID = actor.ID
		}
	}

	if len(c.CustomFields) > 0 {
		cleaned := make(map[string]string, len(c.CustomFields))
		for k, v := range c.CustomFields {
			key := strings.TrimSpace(k)
			if key != "" {
				cleaned[key] = strings.TrimSpace(v)
			}
		}
		if len(cleaned) > 0 {
			c.CustomFields = cleaned
		} else {
			c.CustomFields = nil
		}
	}

	if strings.TrimSpace(in.Email) != "" && !isValidEmail(c.Email) {
		return Contact{}, ErrInvalidEmail
	}
	if strings.TrimSpace(in.Phone) != "" && c.Phone == "" {
		return Contact{}, ErrInvalidPhone
	}
	if c.Name == "" && c.Email == "" && c.Phone == "" && c.Handle == "" {
		return Contact{}, ErrInvalidContact
	}

	return c, nil
}

func isValidEmail(email string) bool {
	if email == "" || strings.ContainsAny(email, " \t\r\n") {
		return false
	}
	at := strings.IndexByte(email, '@')
	if at <= 0 || at == len(email)-1 {
		return false
	}
	if strings.IndexByte(email[at+1:], '@') >= 0 {
		return false
	}
	domain := email[at+1:]
	dot := strings.IndexByte(domain, '.')
	return dot > 0 && dot < len(domain)-1
}

func defaultIDGenerator() string {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("cnt_%d", time.Now().UTC().UnixNano())
	}
	return "cnt_" + hex.EncodeToString(b[:])
}
