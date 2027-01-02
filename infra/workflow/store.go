package workflow

import (
	"context"
	"slices"
	"sync"
)

// StateStore persists and retrieves workflow execution reports.
type StateStore interface {
	// Save stores or updates an ExecutionReport.
	Save(ctx context.Context, report ExecutionReport) error
	// Get retrieves an ExecutionReport by execution ID, returning ErrNotFound if absent.
	Get(ctx context.Context, id string) (ExecutionReport, error)
}

// MemoryStateStore is an in-memory, concurrency-safe implementation of StateStore.
type MemoryStateStore struct {
	mu      sync.RWMutex
	reports map[string]ExecutionReport
}

// NewMemoryStateStore creates an empty MemoryStateStore.
func NewMemoryStateStore() *MemoryStateStore {
	return &MemoryStateStore{
		reports: make(map[string]ExecutionReport),
	}
}

// Save stores a defensive copy of report indexed by report.ID.
func (m *MemoryStateStore) Save(ctx context.Context, report ExecutionReport) error {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	cp := cloneReport(report)
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.reports == nil {
		m.reports = make(map[string]ExecutionReport)
	}
	m.reports[cp.ID] = cp
	return nil
}

// Get returns a defensive copy of the stored report for id, or ErrNotFound.
func (m *MemoryStateStore) Get(ctx context.Context, id string) (ExecutionReport, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return ExecutionReport{}, err
		}
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	report, ok := m.reports[id]
	if !ok {
		return ExecutionReport{}, ErrNotFound
	}
	return cloneReport(report), nil
}

func cloneReport(r ExecutionReport) ExecutionReport {
	r.Steps = slices.Clone(r.Steps)
	return r
}
