package datatables

import (
	"context"
	"slices"
	"strings"
	"sync"
)

// Store define o contrato de persistência multi-tenant para tabelas, colunas e linhas.
type Store interface {
	CreateTable(ctx context.Context, table Table) error
	GetTable(ctx context.Context, tenantID, tableID string) (Table, error)
	GetTableBySlug(ctx context.Context, tenantID, slug string) (Table, error)
	ListTables(ctx context.Context, tenantID string) ([]Table, error)
	UpdateTable(ctx context.Context, table Table) error
	DeleteTable(ctx context.Context, tenantID, tableID string) error

	InsertRow(ctx context.Context, row Row) error
	GetRow(ctx context.Context, tenantID, tableID, rowID string) (Row, error)
	UpdateRow(ctx context.Context, row Row) error
	DeleteRow(ctx context.Context, tenantID, tableID, rowID string) error
	ListRows(ctx context.Context, tenantID, tableID string) ([]Row, error)
}

// DialectQueryableStore é uma extensão opcional implementada por stores capazes
// de acelerar consultas simples via pushdown nativo de dialeto SQL com fallback seguro.
type DialectQueryableStore interface {
	QueryRowsWithDialect(ctx context.Context, tenantID, tableID string, q Query, dialect Dialect) (QueryResult, error)
}

// MemoryStore é uma implementação thread-safe em memória de Store para testes e execução local.
type MemoryStore struct {
	mu     sync.RWMutex
	tables map[string]map[string]Table          // tenantID -> tableID -> Table
	rows   map[string]map[string]map[string]Row // tenantID -> tableID -> rowID -> Row
	order  map[string]map[string][]string       // tenantID -> tableID -> []rowID (ordem de inserção)
}

// NewMemoryStore cria um MemoryStore vazio pronto para uso concorrente.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		tables: make(map[string]map[string]Table),
		rows:   make(map[string]map[string]map[string]Row),
		order:  make(map[string]map[string][]string),
	}
}

func (m *MemoryStore) CreateTable(_ context.Context, table Table) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	tMap := m.tables[table.TenantID]
	if tMap == nil {
		tMap = make(map[string]Table)
		m.tables[table.TenantID] = tMap
	}
	if _, exists := tMap[table.ID]; exists {
		return ErrAlreadyExists
	}
	for _, existing := range tMap {
		if existing.Slug == table.Slug {
			return ErrAlreadyExists
		}
	}
	tMap[table.ID] = table.Clone()
	return nil
}

func (m *MemoryStore) GetTable(_ context.Context, tenantID, tableID string) (Table, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	tMap := m.tables[tenantID]
	if tMap == nil {
		return Table{}, ErrNotFound
	}
	tbl, ok := tMap[tableID]
	if !ok {
		return Table{}, ErrNotFound
	}
	return tbl.Clone(), nil
}

func (m *MemoryStore) GetTableBySlug(_ context.Context, tenantID, slug string) (Table, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	tMap := m.tables[tenantID]
	for _, tbl := range tMap {
		if tbl.Slug == slug {
			return tbl.Clone(), nil
		}
	}
	return Table{}, ErrNotFound
}

func (m *MemoryStore) ListTables(_ context.Context, tenantID string) ([]Table, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	tMap := m.tables[tenantID]
	out := make([]Table, 0, len(tMap))
	for _, tbl := range tMap {
		out = append(out, tbl.Clone())
	}
	slices.SortFunc(out, func(a, b Table) int {
		if c := a.CreatedAt.Compare(b.CreatedAt); c != 0 {
			return c
		}
		return strings.Compare(a.Slug, b.Slug)
	})
	return out, nil
}

func (m *MemoryStore) UpdateTable(_ context.Context, table Table) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	tMap := m.tables[table.TenantID]
	if tMap == nil {
		return ErrNotFound
	}
	if _, ok := tMap[table.ID]; !ok {
		return ErrNotFound
	}
	for id, existing := range tMap {
		if id != table.ID && existing.Slug == table.Slug {
			return ErrAlreadyExists
		}
	}
	tMap[table.ID] = table.Clone()
	return nil
}

func (m *MemoryStore) DeleteTable(_ context.Context, tenantID, tableID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	tMap := m.tables[tenantID]
	if tMap == nil {
		return ErrNotFound
	}
	if _, ok := tMap[tableID]; !ok {
		return ErrNotFound
	}
	delete(tMap, tableID)
	if m.rows[tenantID] != nil {
		delete(m.rows[tenantID], tableID)
	}
	if m.order[tenantID] != nil {
		delete(m.order[tenantID], tableID)
	}
	return nil
}

func (m *MemoryStore) InsertRow(_ context.Context, row Row) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.rows[row.TenantID] == nil {
		m.rows[row.TenantID] = make(map[string]map[string]Row)
	}
	if m.rows[row.TenantID][row.TableID] == nil {
		m.rows[row.TenantID][row.TableID] = make(map[string]Row)
	}
	if m.order[row.TenantID] == nil {
		m.order[row.TenantID] = make(map[string][]string)
	}

	rMap := m.rows[row.TenantID][row.TableID]
	if _, exists := rMap[row.ID]; exists {
		return ErrAlreadyExists
	}
	rMap[row.ID] = row.Clone()
	m.order[row.TenantID][row.TableID] = append(m.order[row.TenantID][row.TableID], row.ID)
	return nil
}

func (m *MemoryStore) GetRow(_ context.Context, tenantID, tableID, rowID string) (Row, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	tRows := m.rows[tenantID]
	if tRows == nil {
		return Row{}, ErrNotFound
	}
	rMap := tRows[tableID]
	if rMap == nil {
		return Row{}, ErrNotFound
	}
	r, ok := rMap[rowID]
	if !ok {
		return Row{}, ErrNotFound
	}
	return r.Clone(), nil
}

func (m *MemoryStore) UpdateRow(_ context.Context, row Row) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	tRows := m.rows[row.TenantID]
	if tRows == nil {
		return ErrNotFound
	}
	rMap := tRows[row.TableID]
	if rMap == nil {
		return ErrNotFound
	}
	if _, ok := rMap[row.ID]; !ok {
		return ErrNotFound
	}
	rMap[row.ID] = row.Clone()
	return nil
}

func (m *MemoryStore) DeleteRow(_ context.Context, tenantID, tableID, rowID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	tRows := m.rows[tenantID]
	if tRows == nil {
		return ErrNotFound
	}
	rMap := tRows[tableID]
	if rMap == nil {
		return ErrNotFound
	}
	if _, ok := rMap[rowID]; !ok {
		return ErrNotFound
	}
	delete(rMap, rowID)
	if m.order[tenantID] != nil {
		ord := m.order[tenantID][tableID]
		idx := slices.Index(ord, rowID)
		if idx >= 0 {
			m.order[tenantID][tableID] = slices.Delete(ord, idx, idx+1)
		}
	}
	return nil
}

func (m *MemoryStore) ListRows(_ context.Context, tenantID, tableID string) ([]Row, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	tRows := m.rows[tenantID]
	if tRows == nil {
		return []Row{}, nil
	}
	rMap := tRows[tableID]
	if len(rMap) == 0 {
		return []Row{}, nil
	}
	ord := m.order[tenantID][tableID]
	out := make([]Row, 0, len(rMap))
	for _, id := range ord {
		if r, ok := rMap[id]; ok {
			out = append(out, r.Clone())
		}
	}
	return out, nil
}
