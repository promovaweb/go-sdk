package datatables

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/events"
)

// ServiceOption configura o comportamento de Service.
type ServiceOption func(*Service)

// WithEventBus conecta um barramento runtime/events.Bus para publicação de eventos
// de ciclo de vida de tabelas, colunas e linhas.
func WithEventBus(bus *events.Bus) ServiceOption {
	return func(s *Service) {
		s.bus = bus
	}
}

// WithClock substitui o relógio UTC usado para carimbar CreatedAt e UpdatedAt.
func WithClock(fn func() time.Time) ServiceOption {
	return func(s *Service) {
		if fn != nil {
			s.clock = fn
		}
	}
}

// WithDialect define o dialeto SQL usado para pushdown opcional em SQLStore,
// preservando fallback automático para o motor Go universal.
func WithDialect(d Dialect) ServiceOption {
	return func(s *Service) {
		if d.Valid() {
			s.dialect = d
		}
	}
}

// Service orquestra tabelas dinâmicas (ModeStructured e ModeDocument) com isolamento
// multi-tenant fail-closed via core/tenant, rastreamento de ator via core/identity
// e publicação de eventos via runtime/events.
type Service struct {
	store   Store
	bus     *events.Bus
	clock   func() time.Time
	dialect Dialect

	seq atomic.Uint64
	mu  sync.Mutex // serializa mutações de schema e verificações de unicidade/upsert concorrentes
}

// NewService cria um novo Service sobre o Store informado.
func NewService(store Store, opts ...ServiceOption) *Service {
	if store == nil {
		store = NewMemoryStore()
	}
	s := &Service{
		store:   store,
		clock:   func() time.Time { return time.Now().UTC() },
		dialect: DialectGeneric,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

// Dialect retorna o dialeto SQL configurado no serviço.
func (s *Service) Dialect() Dialect {
	return s.dialect
}

func (s *Service) nextID(prefix string) string {
	var rnd [6]byte
	_, _ = rand.Read(rnd[:])
	n := s.seq.Add(1)
	return fmt.Sprintf("%s_%d_%s", prefix, n, hex.EncodeToString(rnd[:]))
}

func actorIDFromContext(ctx context.Context) string {
	actor, ok := identity.FromContext(ctx)
	if !ok {
		return ""
	}
	return actor.ID
}

func (s *Service) publishEvent(ctx context.Context, topic string, payload any) {
	if s.bus == nil {
		return
	}
	var opts []events.PublishOption
	if actorID := actorIDFromContext(ctx); actorID != "" {
		opts = append(opts, events.WithMetadata(map[string]string{"actor_id": actorID}))
	}
	_, _ = s.bus.Publish(ctx, topic, payload, opts...)
}

// CreateTable cria uma nova tabela dinâmica (ModeStructured ou ModeDocument) no tenant do contexto.
func (s *Service) CreateTable(ctx context.Context, input Table) (Table, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Table{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.clock().UTC()
	tbl := input.Clone()
	tbl.TenantID = tenantID
	tbl.Name = strings.TrimSpace(tbl.Name)
	if tbl.Slug == "" {
		tbl.Slug = normalizeSlug(tbl.Name)
	} else {
		tbl.Slug = normalizeSlug(tbl.Slug)
	}
	if tbl.Name == "" {
		tbl.Name = tbl.Slug
	}
	if tbl.Slug == "" || tbl.Name == "" {
		return Table{}, fmt.Errorf("%w: table name and slug are required", ErrValidation)
	}
	if tbl.Mode == "" {
		tbl.Mode = ModeStructured
	}
	if !tbl.Mode.Valid() {
		return Table{}, fmt.Errorf("%w: invalid table mode %q", ErrValidation, tbl.Mode)
	}
	if tbl.ID == "" {
		tbl.ID = s.nextID("tbl")
	}
	if actorID := actorIDFromContext(ctx); actorID != "" && tbl.CreatedBy == "" {
		tbl.CreatedBy = actorID
	}
	tbl.CreatedAt = now
	tbl.UpdatedAt = now

	if _, err := s.store.GetTableBySlug(ctx, tenantID, tbl.Slug); err == nil {
		return Table{}, fmt.Errorf("%w: table slug %q already exists", ErrAlreadyExists, tbl.Slug)
	}

	seenKeys := make(map[string]struct{}, len(tbl.Columns))
	for i := range tbl.Columns {
		col := &tbl.Columns[i]
		if err := validateColumnDefinition(col); err != nil {
			return Table{}, err
		}
		if _, dup := seenKeys[col.Key]; dup {
			return Table{}, fmt.Errorf("%w: duplicate column key %q", ErrAlreadyExists, col.Key)
		}
		seenKeys[col.Key] = struct{}{}
		if col.Type == ColumnRelation {
			if _, err := s.store.GetTable(ctx, tenantID, col.RelationTableID); err != nil {
				return Table{}, fmt.Errorf("%w: relation target table %q not found", ErrValidation, col.RelationTableID)
			}
		}
		if col.ID == "" {
			col.ID = s.nextID("col")
		}
		col.TenantID = tenantID
		col.TableID = tbl.ID
		col.Position = i
		col.CreatedAt = now
		col.UpdatedAt = now
	}

	if err := s.store.CreateTable(ctx, tbl); err != nil {
		return Table{}, err
	}

	s.publishEvent(ctx, TopicTableCreated, tbl)
	return tbl.Clone(), nil
}

// GetTable retorna uma tabela dinâmica pelo ID no tenant do contexto.
func (s *Service) GetTable(ctx context.Context, tableID string) (Table, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Table{}, err
	}
	if strings.TrimSpace(tableID) == "" {
		return Table{}, ErrNotFound
	}
	return s.store.GetTable(ctx, tenantID, tableID)
}

// GetTableBySlug retorna uma tabela dinâmica pelo Slug no tenant do contexto.
func (s *Service) GetTableBySlug(ctx context.Context, slug string) (Table, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Table{}, err
	}
	norm := normalizeSlug(slug)
	if norm == "" {
		return Table{}, ErrNotFound
	}
	return s.store.GetTableBySlug(ctx, tenantID, norm)
}

// ListTables lista todas as tabelas dinâmicas do tenant atual ordenadas por criação.
func (s *Service) ListTables(ctx context.Context) ([]Table, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	return s.store.ListTables(ctx, tenantID)
}

// DeleteTable exclui a tabela e todas as suas linhas no tenant atual.
func (s *Service) DeleteTable(ctx context.Context, tableID string) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	tbl, err := s.store.GetTable(ctx, tenantID, tableID)
	if err != nil {
		return err
	}
	if err := s.store.DeleteTable(ctx, tenantID, tableID); err != nil {
		return err
	}
	s.publishEvent(ctx, TopicTableDeleted, map[string]any{
		"table_id": tbl.ID,
		"slug":     tbl.Slug,
	})
	return nil
}

// AddColumn adiciona uma nova coluna ao vivo a uma tabela existente.
// Caso a coluna possua DefaultValue e já existam linhas sem o campo, preenche o valor padrão nas linhas existentes.
// Caso a coluna seja Required sem DefaultValue e já existam linhas na tabela, retorna ErrValidation.
func (s *Service) AddColumn(ctx context.Context, tableID string, col Column) (Table, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Table{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	tbl, err := s.store.GetTable(ctx, tenantID, tableID)
	if err != nil {
		return Table{}, err
	}

	newCol := col.Clone()
	if err := validateColumnDefinition(&newCol); err != nil {
		return Table{}, err
	}
	for _, existing := range tbl.Columns {
		if existing.Key == newCol.Key {
			return Table{}, fmt.Errorf("%w: column %q already exists in table %q", ErrAlreadyExists, newCol.Key, tbl.Slug)
		}
	}
	if newCol.Type == ColumnRelation {
		if _, err := s.store.GetTable(ctx, tenantID, newCol.RelationTableID); err != nil {
			return Table{}, fmt.Errorf("%w: relation target table %q not found", ErrValidation, newCol.RelationTableID)
		}
	}

	rows, err := s.store.ListRows(ctx, tenantID, tbl.ID)
	if err != nil {
		return Table{}, err
	}
	if newCol.Required && newCol.DefaultValue == nil && len(rows) > 0 {
		for _, r := range rows {
			if v, ok := r.Data[newCol.Key]; !ok || v == nil {
				return Table{}, fmt.Errorf("%w: cannot add required column %q without default_value when rows exist", ErrValidation, newCol.Key)
			}
		}
	}
	if newCol.Unique && newCol.DefaultValue != nil && len(rows) > 1 {
		return Table{}, fmt.Errorf("%w: cannot backfill unique column %q with constant default_value across multiple rows", ErrUniqueViolation, newCol.Key)
	}

	now := s.clock().UTC()
	if newCol.ID == "" {
		newCol.ID = s.nextID("col")
	}
	newCol.TenantID = tenantID
	newCol.TableID = tbl.ID
	newCol.Position = len(tbl.Columns)
	newCol.CreatedAt = now
	newCol.UpdatedAt = now

	tbl.Columns = append(tbl.Columns, newCol)
	tbl.UpdatedAt = now
	if err := s.store.UpdateTable(ctx, tbl); err != nil {
		return Table{}, err
	}

	if newCol.DefaultValue != nil {
		for _, r := range rows {
			if v, exists := r.Data[newCol.Key]; !exists || v == nil {
				r.Data[newCol.Key] = cloneAny(newCol.DefaultValue)
				r.UpdatedAt = now
				if err := s.store.UpdateRow(ctx, r); err != nil {
					return Table{}, err
				}
			}
		}
	}

	s.publishEvent(ctx, TopicTableColumnAdded, map[string]any{
		"table_id": tbl.ID,
		"column":   newCol,
	})
	s.publishEvent(ctx, TopicTableUpdated, tbl)
	return tbl.Clone(), nil
}

// UpdateColumn atualiza metadados, opções, obrigatoriedade ou tipo de uma coluna existente (identificada por columnKey).
func (s *Service) UpdateColumn(ctx context.Context, tableID, columnKey string, updated Column) (Table, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Table{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	tbl, err := s.store.GetTable(ctx, tenantID, tableID)
	if err != nil {
		return Table{}, err
	}

	targetIdx := -1
	for i, c := range tbl.Columns {
		if c.Key == columnKey || c.ID == columnKey {
			targetIdx = i
			break
		}
	}
	if targetIdx < 0 {
		return Table{}, ErrNotFound
	}

	prev := tbl.Columns[targetIdx]
	next := updated.Clone()
	if strings.TrimSpace(next.Key) == "" {
		next.Key = prev.Key
	}
	if next.Type == "" {
		next.Type = prev.Type
	}
	if err := validateColumnDefinition(&next); err != nil {
		return Table{}, err
	}
	for i, c := range tbl.Columns {
		if i != targetIdx && c.Key == next.Key {
			return Table{}, fmt.Errorf("%w: column key %q already exists", ErrAlreadyExists, next.Key)
		}
	}
	if next.Type == ColumnRelation {
		if _, err := s.store.GetTable(ctx, tenantID, next.RelationTableID); err != nil {
			return Table{}, fmt.Errorf("%w: relation target table %q not found", ErrValidation, next.RelationTableID)
		}
	}

	now := s.clock().UTC()
	next.ID = prev.ID
	next.TenantID = tenantID
	next.TableID = tbl.ID
	next.Position = prev.Position
	next.CreatedAt = prev.CreatedAt
	next.UpdatedAt = now

	// Valida e migra chave/valores nas linhas existentes se necessário.
	rows, err := s.store.ListRows(ctx, tenantID, tbl.ID)
	if err != nil {
		return Table{}, err
	}
	seenUnique := make(map[string]struct{})
	migratedRows := make([]Row, 0, len(rows))
	for _, r := range rows {
		rc := r.Clone()
		val, exists := rc.Data[prev.Key]
		if prev.Key != next.Key && exists {
			delete(rc.Data, prev.Key)
			rc.Data[next.Key] = val
		}
		if (!exists || val == nil) && next.DefaultValue != nil {
			val = cloneAny(next.DefaultValue)
			rc.Data[next.Key] = val
			exists = true
		}
		if next.Required && (!exists || isEmptyRequiredValue(val)) {
			return Table{}, fmt.Errorf("%w: existing row %q violates required column %q", ErrValidation, rc.ID, next.Key)
		}
		if exists && val != nil {
			coerced, err := coerceColumnValue(next, val)
			if err != nil {
				return Table{}, err
			}
			rc.Data[next.Key] = coerced
			if next.Unique && coerced != nil {
				uk := stringifyScalar(coerced)
				if _, dup := seenUnique[uk]; dup {
					return Table{}, fmt.Errorf("%w: duplicate value %q in unique column %q", ErrUniqueViolation, uk, next.Key)
				}
				seenUnique[uk] = struct{}{}
			}
		}
		migratedRows = append(migratedRows, rc)
	}

	tbl.Columns[targetIdx] = next
	tbl.UpdatedAt = now
	if err := s.store.UpdateTable(ctx, tbl); err != nil {
		return Table{}, err
	}
	for _, mr := range migratedRows {
		mr.UpdatedAt = now
		if err := s.store.UpdateRow(ctx, mr); err != nil {
			return Table{}, err
		}
	}

	s.publishEvent(ctx, TopicTableColumnUpdated, map[string]any{
		"table_id": tbl.ID,
		"column":   next,
	})
	s.publishEvent(ctx, TopicTableUpdated, tbl)
	return tbl.Clone(), nil
}

// RemoveColumn remove uma coluna existente (por Key ou ID) da tabela.
func (s *Service) RemoveColumn(ctx context.Context, tableID, columnKey string) (Table, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Table{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	tbl, err := s.store.GetTable(ctx, tenantID, tableID)
	if err != nil {
		return Table{}, err
	}

	targetIdx := -1
	var removedKey string
	for i, c := range tbl.Columns {
		if c.Key == columnKey || c.ID == columnKey {
			targetIdx = i
			removedKey = c.Key
			break
		}
	}
	if targetIdx < 0 {
		return Table{}, ErrNotFound
	}

	now := s.clock().UTC()
	tbl.Columns = slices.Delete(tbl.Columns, targetIdx, targetIdx+1)
	for i := range tbl.Columns {
		tbl.Columns[i].Position = i
		tbl.Columns[i].UpdatedAt = now
	}
	tbl.UpdatedAt = now

	if err := s.store.UpdateTable(ctx, tbl); err != nil {
		return Table{}, err
	}

	rows, err := s.store.ListRows(ctx, tenantID, tbl.ID)
	if err == nil {
		for _, r := range rows {
			if _, has := r.Data[removedKey]; has {
				delete(r.Data, removedKey)
				r.UpdatedAt = now
				_ = s.store.UpdateRow(ctx, r)
			}
		}
	}

	s.publishEvent(ctx, TopicTableColumnRemoved, map[string]any{
		"table_id":   tbl.ID,
		"column_key": removedKey,
	})
	s.publishEvent(ctx, TopicTableUpdated, tbl)
	return tbl.Clone(), nil
}

// ReorderColumns redefine a ordem das colunas da tabela conforme a lista de chaves (ou IDs) informada.
func (s *Service) ReorderColumns(ctx context.Context, tableID string, keys []string) (Table, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Table{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	tbl, err := s.store.GetTable(ctx, tenantID, tableID)
	if err != nil {
		return Table{}, err
	}
	if len(keys) != len(tbl.Columns) {
		return Table{}, fmt.Errorf("%w: expected %d column keys for reorder, got %d", ErrValidation, len(tbl.Columns), len(keys))
	}

	byKey := make(map[string]Column, len(tbl.Columns)*2)
	for _, c := range tbl.Columns {
		byKey[c.Key] = c
		byKey[c.ID] = c
	}

	now := s.clock().UTC()
	reordered := make([]Column, 0, len(keys))
	seen := make(map[string]struct{}, len(keys))
	for pos, k := range keys {
		col, ok := byKey[k]
		if !ok {
			return Table{}, fmt.Errorf("%w: unknown column %q in reorder", ErrValidation, k)
		}
		if _, dup := seen[col.Key]; dup {
			return Table{}, fmt.Errorf("%w: duplicate column %q in reorder", ErrValidation, col.Key)
		}
		seen[col.Key] = struct{}{}
		col.Position = pos
		col.UpdatedAt = now
		reordered = append(reordered, col)
	}

	tbl.Columns = reordered
	tbl.UpdatedAt = now
	if err := s.store.UpdateTable(ctx, tbl); err != nil {
		return Table{}, err
	}

	s.publishEvent(ctx, TopicTableColumnOrder, map[string]any{
		"table_id": tbl.ID,
		"keys":     keys,
	})
	s.publishEvent(ctx, TopicTableUpdated, tbl)
	return tbl.Clone(), nil
}

// InferColumns inspeciona os documentos existentes na tabela e sugere um conjunto
// de colunas estruturadas tipadas (útil para inspecionar coleções ModeDocument ou promovê-las).
func (s *Service) InferColumns(ctx context.Context, tableID string) ([]Column, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	tbl, err := s.store.GetTable(ctx, tenantID, tableID)
	if err != nil {
		return nil, err
	}
	rows, err := s.store.ListRows(ctx, tenantID, tbl.ID)
	if err != nil {
		return nil, err
	}
	inferred := inferColumnsFromRows(rows)
	now := s.clock().UTC()
	for i := range inferred {
		inferred[i].TenantID = tenantID
		inferred[i].TableID = tbl.ID
		inferred[i].CreatedAt = now
		inferred[i].UpdatedAt = now
	}
	return inferred, nil
}

// InsertRow valida e insere uma nova linha na tabela.
func (s *Service) InsertRow(ctx context.Context, tableID string, data map[string]any) (Row, error) {
	rows, err := s.InsertRows(ctx, tableID, []map[string]any{data})
	if err != nil {
		return Row{}, err
	}
	return rows[0], nil
}

// InsertRows valida e insere um lote atômico de linhas na tabela.
// Se qualquer linha do lote violar validação ou unicidade (incluindo duplicatas dentro do próprio lote),
// nenhuma linha é persistida.
func (s *Service) InsertRows(ctx context.Context, tableID string, batch []map[string]any) ([]Row, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	if len(batch) == 0 {
		return []Row{}, nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	tbl, err := s.store.GetTable(ctx, tenantID, tableID)
	if err != nil {
		return nil, err
	}
	existingRows, err := s.store.ListRows(ctx, tenantID, tbl.ID)
	if err != nil {
		return nil, err
	}

	now := s.clock().UTC()
	actorID := actorIDFromContext(ctx)
	virtualRows := slices.Clone(existingRows)
	toInsert := make([]Row, 0, len(batch))

	for _, rawData := range batch {
		normalized, err := s.prepareAndValidateRowData(ctx, tenantID, tbl, rawData, "", virtualRows)
		if err != nil {
			return nil, err
		}
		row := Row{
			ID:        s.nextID("row"),
			TenantID:  tenantID,
			TableID:   tbl.ID,
			Data:      normalized,
			CreatedBy: actorID,
			UpdatedBy: actorID,
			CreatedAt: now,
			UpdatedAt: now,
		}
		virtualRows = append(virtualRows, row)
		toInsert = append(toInsert, row)
	}

	for _, row := range toInsert {
		if err := s.store.InsertRow(ctx, row); err != nil {
			return nil, err
		}
		s.publishEvent(ctx, TopicRowCreated, row)
	}

	out := make([]Row, len(toInsert))
	for i, r := range toInsert {
		out[i] = r.Clone()
	}
	return out, nil
}

// GetRow busca uma linha pelo seu ID dentro da tabela do tenant atual.
func (s *Service) GetRow(ctx context.Context, tableID, rowID string) (Row, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Row{}, err
	}
	if _, err := s.store.GetTable(ctx, tenantID, tableID); err != nil {
		return Row{}, err
	}
	return s.store.GetRow(ctx, tenantID, tableID, rowID)
}

// UpdateRow substitui integralmente os dados de uma linha existente, aplicando validação e unicidade.
func (s *Service) UpdateRow(ctx context.Context, tableID, rowID string, data map[string]any) (Row, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Row{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	tbl, err := s.store.GetTable(ctx, tenantID, tableID)
	if err != nil {
		return Row{}, err
	}
	current, err := s.store.GetRow(ctx, tenantID, tbl.ID, rowID)
	if err != nil {
		return Row{}, err
	}
	existingRows, err := s.store.ListRows(ctx, tenantID, tbl.ID)
	if err != nil {
		return Row{}, err
	}

	normalized, err := s.prepareAndValidateRowData(ctx, tenantID, tbl, data, current.ID, existingRows)
	if err != nil {
		return Row{}, err
	}

	now := s.clock().UTC()
	current.Data = normalized
	if actorID := actorIDFromContext(ctx); actorID != "" {
		current.UpdatedBy = actorID
	}
	current.UpdatedAt = now

	if err := s.store.UpdateRow(ctx, current); err != nil {
		return Row{}, err
	}
	s.publishEvent(ctx, TopicRowUpdated, current)
	return current.Clone(), nil
}

// PatchRow aplica JSON Merge Patch (RFC 7396) sobre os dados atuais da linha e valida o documento resultante.
func (s *Service) PatchRow(ctx context.Context, tableID, rowID string, patch map[string]any) (Row, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Row{}, err
	}
	if patch == nil {
		return Row{}, fmt.Errorf("%w: patch must not be nil", ErrValidation)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	tbl, err := s.store.GetTable(ctx, tenantID, tableID)
	if err != nil {
		return Row{}, err
	}
	current, err := s.store.GetRow(ctx, tenantID, tbl.ID, rowID)
	if err != nil {
		return Row{}, err
	}
	existingRows, err := s.store.ListRows(ctx, tenantID, tbl.ID)
	if err != nil {
		return Row{}, err
	}

	merged := ApplyMergePatch(current.Data, patch)
	normalized, err := s.prepareAndValidateRowDataWithDefaults(ctx, tenantID, tbl, merged, current.ID, existingRows, false)
	if err != nil {
		return Row{}, err
	}

	now := s.clock().UTC()
	current.Data = normalized
	if actorID := actorIDFromContext(ctx); actorID != "" {
		current.UpdatedBy = actorID
	}
	current.UpdatedAt = now

	if err := s.store.UpdateRow(ctx, current); err != nil {
		return Row{}, err
	}
	s.publishEvent(ctx, TopicRowUpdated, current)
	return current.Clone(), nil
}

// UpsertRow localiza uma linha pelo campo ou caminho dot-notation matchField;
// se já existir, mescla via JSON Merge Patch e atualiza; caso contrário, insere uma nova linha.
func (s *Service) UpsertRow(ctx context.Context, tableID, matchField string, data map[string]any) (UpsertResult, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return UpsertResult{}, err
	}
	mf := strings.TrimSpace(matchField)
	if mf == "" {
		return UpsertResult{}, fmt.Errorf("%w: matchField must not be empty", ErrValidation)
	}
	if data == nil {
		return UpsertResult{}, fmt.Errorf("%w: data must not be nil", ErrValidation)
	}
	matchVal, ok := ResolvePath(data, mf)
	if !ok || matchVal == nil || (stringifyScalar(matchVal) == "") {
		return UpsertResult{}, fmt.Errorf("%w: matchField %q missing or empty in data", ErrValidation, mf)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	tbl, err := s.store.GetTable(ctx, tenantID, tableID)
	if err != nil {
		return UpsertResult{}, err
	}
	// Se for ModeStructured e matchField corresponder a uma coluna, normalizamos o valor de busca primeiro.
	normalizedMatchVal := matchVal
	if tbl.Mode == ModeStructured {
		for _, col := range tbl.Columns {
			if col.Key == mf {
				coerced, err := coerceColumnValue(col, matchVal)
				if err != nil {
					return UpsertResult{}, err
				}
				normalizedMatchVal = coerced
				break
			}
		}
	}

	existingRows, err := s.store.ListRows(ctx, tenantID, tbl.ID)
	if err != nil {
		return UpsertResult{}, err
	}

	var matchedRow *Row
	for i := range existingRows {
		if candidateVal, exists := resolveRowField(existingRows[i], mf); exists && valuesEqual(candidateVal, normalizedMatchVal) {
			matchedRow = &existingRows[i]
			break
		}
	}

	now := s.clock().UTC()
	actorID := actorIDFromContext(ctx)

	if matchedRow != nil {
		merged := ApplyMergePatch(matchedRow.Data, data)
		normalized, err := s.prepareAndValidateRowDataWithDefaults(ctx, tenantID, tbl, merged, matchedRow.ID, existingRows, false)
		if err != nil {
			return UpsertResult{}, err
		}
		updated := matchedRow.Clone()
		updated.Data = normalized
		if actorID != "" {
			updated.UpdatedBy = actorID
		}
		updated.UpdatedAt = now
		if err := s.store.UpdateRow(ctx, updated); err != nil {
			return UpsertResult{}, err
		}
		s.publishEvent(ctx, TopicRowUpdated, updated)
		return UpsertResult{Row: updated.Clone(), Created: false}, nil
	}

	normalized, err := s.prepareAndValidateRowData(ctx, tenantID, tbl, data, "", existingRows)
	if err != nil {
		return UpsertResult{}, err
	}
	created := Row{
		ID:        s.nextID("row"),
		TenantID:  tenantID,
		TableID:   tbl.ID,
		Data:      normalized,
		CreatedBy: actorID,
		UpdatedBy: actorID,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.store.InsertRow(ctx, created); err != nil {
		return UpsertResult{}, err
	}
	s.publishEvent(ctx, TopicRowCreated, created)
	return UpsertResult{Row: created.Clone(), Created: true}, nil
}

// DeleteRow remove uma linha pelo ID e emite datatables.row.deleted.
func (s *Service) DeleteRow(ctx context.Context, tableID, rowID string) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, err := s.store.GetTable(ctx, tenantID, tableID); err != nil {
		return err
	}
	row, err := s.store.GetRow(ctx, tenantID, tableID, rowID)
	if err != nil {
		return err
	}
	if err := s.store.DeleteRow(ctx, tenantID, tableID, rowID); err != nil {
		return err
	}
	s.publishEvent(ctx, TopicRowDeleted, map[string]any{
		"table_id": tableID,
		"row_id":   row.ID,
	})
	return nil
}

// DeleteRows remove todas as linhas da tabela que satisfazem o filtro informado e retorna a quantidade excluída.
func (s *Service) DeleteRows(ctx context.Context, tableID string, filter Filter) (int, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return 0, err
	}
	if err := validateFilter(filter); err != nil {
		return 0, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, err := s.store.GetTable(ctx, tenantID, tableID); err != nil {
		return 0, err
	}
	rows, err := s.store.ListRows(ctx, tenantID, tableID)
	if err != nil {
		return 0, err
	}

	deleted := 0
	for _, r := range rows {
		if !evalFilter(r, filter) {
			continue
		}
		if err := s.store.DeleteRow(ctx, tenantID, tableID, r.ID); err != nil {
			return deleted, err
		}
		deleted++
		s.publishEvent(ctx, TopicRowDeleted, map[string]any{
			"table_id": tableID,
			"row_id":   r.ID,
		})
	}
	return deleted, nil
}

// QueryRows consulta linhas aplicando filtros compostos (AND/OR), dot-notation, busca textual,
// ordenação multi-campo e paginação. Quando um dialeto SQL está ativo (WithDialect) e o Store
// implementa DialectQueryableStore, aplica pushdown SQL com fallback automático para o motor Go.
func (s *Service) QueryRows(ctx context.Context, tableID string, q Query) (QueryResult, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return QueryResult{}, err
	}
	if err := ValidateQuery(q); err != nil {
		return QueryResult{}, err
	}
	if _, err := s.store.GetTable(ctx, tenantID, tableID); err != nil {
		return QueryResult{}, err
	}

	if dqs, ok := s.store.(DialectQueryableStore); ok {
		return dqs.QueryRowsWithDialect(ctx, tenantID, tableID, q, s.dialect)
	}

	rows, err := s.store.ListRows(ctx, tenantID, tableID)
	if err != nil {
		return QueryResult{}, err
	}
	return ExecuteQuery(rows, q)
}

// Aggregate calcula métricas (count, sum, avg, min, max) com filtros e GroupBy (inclusive por caminhos JSON).
func (s *Service) Aggregate(ctx context.Context, tableID string, aq AggregateQuery) (AggregateResult, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return AggregateResult{}, err
	}
	if _, err := s.store.GetTable(ctx, tenantID, tableID); err != nil {
		return AggregateResult{}, err
	}
	rows, err := s.store.ListRows(ctx, tenantID, tableID)
	if err != nil {
		return AggregateResult{}, err
	}
	return ExecuteAggregate(rows, aq)
}

func (s *Service) prepareAndValidateRowData(
	ctx context.Context,
	tenantID string,
	tbl Table,
	rawData map[string]any,
	excludeRowID string,
	existingRows []Row,
) (map[string]any, error) {
	return s.prepareAndValidateRowDataWithDefaults(ctx, tenantID, tbl, rawData, excludeRowID, existingRows, true)
}

func (s *Service) prepareAndValidateRowDataWithDefaults(
	ctx context.Context,
	tenantID string,
	tbl Table,
	rawData map[string]any,
	excludeRowID string,
	existingRows []Row,
	applyDefaults bool,
) (map[string]any, error) {
	if rawData == nil {
		return nil, fmt.Errorf("%w: row data must not be nil", ErrValidation)
	}

	if tbl.Mode == ModeDocument {
		cloned := cloneMap(rawData)
		if err := validateJSONSchemaSubset(tbl.JSONSchema, cloned); err != nil {
			return nil, err
		}
		// Caso uma tabela ModeDocument também tenha colunas com Unique configuradas opcionalmente:
		for _, col := range tbl.Columns {
			if col.Unique {
				if v, ok := cloned[col.Key]; ok && v != nil {
					if err := checkUniqueAcrossRows(col.Key, v, excludeRowID, existingRows); err != nil {
						return nil, err
					}
				}
			}
		}
		return cloned, nil
	}

	// ModeStructured
	colMap := make(map[string]Column, len(tbl.Columns))
	for _, c := range tbl.Columns {
		colMap[c.Key] = c
	}
	for k := range rawData {
		if _, declared := colMap[k]; !declared {
			return nil, fmt.Errorf("%w: unknown column %q in structured table %q", ErrValidation, k, tbl.Slug)
		}
	}

	normalized := make(map[string]any, len(tbl.Columns))
	for _, col := range tbl.Columns {
		val, exists := rawData[col.Key]
		if (!exists || val == nil) && applyDefaults && col.DefaultValue != nil {
			val = cloneAny(col.DefaultValue)
			exists = true
		}
		if !exists || val == nil {
			if col.Required {
				return nil, fmt.Errorf("%w: column %q is required", ErrValidation, col.Key)
			}
			continue
		}

		coerced, err := coerceColumnValue(col, val)
		if err != nil {
			return nil, err
		}
		if coerced == nil || isEmptyRequiredValue(coerced) {
			if col.Required {
				return nil, fmt.Errorf("%w: column %q cannot be empty", ErrValidation, col.Key)
			}
			if coerced == nil {
				continue
			}
		}

		if col.Type == ColumnRelation && coerced != nil {
			targetRowID, _ := coerced.(string)
			if targetRowID != "" {
				if _, err := s.store.GetRow(ctx, tenantID, col.RelationTableID, targetRowID); err != nil {
					return nil, fmt.Errorf("%w: relation column %q target row %q not found in table %q", ErrValidation, col.Key, targetRowID, col.RelationTableID)
				}
			}
		}

		if col.Unique && coerced != nil {
			if err := checkUniqueAcrossRows(col.Key, coerced, excludeRowID, existingRows); err != nil {
				return nil, err
			}
		}

		normalized[col.Key] = coerced
	}

	if len(tbl.JSONSchema) > 0 {
		if err := validateJSONSchemaSubset(tbl.JSONSchema, normalized); err != nil {
			return nil, err
		}
	}

	return normalized, nil
}

func isEmptyRequiredValue(v any) bool {
	switch val := v.(type) {
	case nil:
		return true
	case string:
		return strings.TrimSpace(val) == ""
	case []string:
		return len(val) == 0
	case []any:
		return len(val) == 0
	default:
		return false
	}
}

func checkUniqueAcrossRows(colKey string, value any, excludeRowID string, existingRows []Row) error {
	for _, r := range existingRows {
		if excludeRowID != "" && r.ID == excludeRowID {
			continue
		}
		existingVal, ok := r.Data[colKey]
		if !ok || existingVal == nil {
			continue
		}
		if valuesEqual(existingVal, value) {
			return fmt.Errorf("%w: duplicate value %v for unique column %q", ErrUniqueViolation, value, colKey)
		}
	}
	return nil
}
