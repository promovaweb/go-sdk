package tempdir

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

const (
	defaultTTL        = 1 * time.Hour
	scopeMetadataFile = ".scope.json"
)

// Config define os parâmetros de funcionamento do Manager.
type Config struct {
	Root          string
	DefaultTTL    time.Duration
	MaxTotalBytes int64
	MaxScopeBytes int64
	CloseOnCancel bool
	Clock         func() time.Time
	PIDChecker    func(int) bool
}

// ManagerOption configura uma instância de Manager.
type ManagerOption func(*Config)

// WithRoot define o diretório raiz onde os escopos temporários serão criados.
func WithRoot(dir string) ManagerOption {
	return func(c *Config) {
		c.Root = dir
	}
}

// WithDefaultTTL define o tempo de vida padrão de cada escopo.
func WithDefaultTTL(d time.Duration) ManagerOption {
	return func(c *Config) {
		c.DefaultTTL = d
	}
}

// WithMaxTotalBytes define o limite máximo de bytes somados em todos os escopos do Manager.
// Zero ou negativo desabilita o limite.
func WithMaxTotalBytes(n int64) ManagerOption {
	return func(c *Config) {
		c.MaxTotalBytes = n
	}
}

// WithMaxScopeBytes define o limite máximo de bytes por escopo individual.
// Zero ou negativo desabilita o limite.
func WithMaxScopeBytes(n int64) ManagerOption {
	return func(c *Config) {
		c.MaxScopeBytes = n
	}
}

// WithCloseOnCancel define se escopos criados com um context cancelável devem ser
// fechados automaticamente quando o context for cancelado.
func WithCloseOnCancel(enabled bool) ManagerOption {
	return func(c *Config) {
		c.CloseOnCancel = enabled
	}
}

// WithClock injeta uma função de relógio para testes determinísticos.
func WithClock(fn func() time.Time) ManagerOption {
	return func(c *Config) {
		c.Clock = fn
	}
}

// WithPIDChecker injeta uma função para verificar se um PID ainda está ativo.
func WithPIDChecker(fn func(int) bool) ManagerOption {
	return func(c *Config) {
		c.PIDChecker = fn
	}
}

// ScopeConfig define opções específicas para a criação de um Scope.
type ScopeConfig struct {
	Label         string
	TTL           time.Duration
	MaxScopeBytes int64
	CloseOnCancel *bool
}

// ScopeOption configura a criação de um Scope individual.
type ScopeOption func(*ScopeConfig)

// WithLabel define um rótulo descritivo para o escopo.
func WithLabel(label string) ScopeOption {
	return func(c *ScopeConfig) {
		c.Label = label
	}
}

// WithTTL sobrescreve o DefaultTTL do Manager para um escopo específico.
func WithTTL(d time.Duration) ScopeOption {
	return func(c *ScopeConfig) {
		c.TTL = d
	}
}

// WithScopeMaxBytes sobrescreve MaxScopeBytes para um escopo específico.
func WithScopeMaxBytes(n int64) ScopeOption {
	return func(c *ScopeConfig) {
		c.MaxScopeBytes = n
	}
}

// WithScopeCloseOnCancel sobrescreve CloseOnCancel para um escopo específico.
func WithScopeCloseOnCancel(enabled bool) ScopeOption {
	return func(c *ScopeConfig) {
		c.CloseOnCancel = &enabled
	}
}

// ScopeInfo representa informações resumidas de um escopo existente em disco.
type ScopeInfo struct {
	ID        string    `json:"id"`
	Dir       string    `json:"dir"`
	Label     string    `json:"label"`
	PID       int       `json:"pid"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
	SizeBytes int64     `json:"size_bytes"`
}

// SweepReport resume o resultado de uma execução de Manager.Sweep.
type SweepReport struct {
	Scanned        int
	Removed        int
	Expired        int
	Orphaned       int
	ReclaimedBytes int64
	Errors         []error
}

// Stats apresenta métricas acumuladas do Manager.
type Stats struct {
	ActiveScopes   int
	CreatedTotal   int64
	ClosedTotal    int64
	SweepsTotal    int64
	SweptTotal     int64
	ReclaimedBytes int64
}

type scopeMeta struct {
	ID        string    `json:"id"`
	PID       int       `json:"pid"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
	Label     string    `json:"label,omitempty"`
}

// Manager gerencia o ciclo de vida, cotas e limpeza de diretórios temporários.
type Manager struct {
	cfg Config

	mu             sync.Mutex
	activeDirs     map[string]struct{} // id -> struct{} (não retém *Scope para não impedir GC)
	createdTotal   atomic.Int64
	closedTotal    atomic.Int64
	sweepsTotal    atomic.Int64
	sweptTotal     atomic.Int64
	reclaimedBytes atomic.Int64
}

// NewManager cria e valida um Manager com as opções fornecidas.
func NewManager(opts ...ManagerOption) (*Manager, error) {
	cfg := Config{
		DefaultTTL:    defaultTTL,
		CloseOnCancel: true,
		Clock:         time.Now,
		PIDChecker:    defaultPIDAlive,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	if cfg.Root == "" {
		cfg.Root = filepath.Join(os.TempDir(), "go-sdk-tempdir")
	}
	if cfg.DefaultTTL <= 0 {
		return nil, fmt.Errorf("%w: DefaultTTL must be positive", ErrInvalidConfig)
	}
	if cfg.MaxTotalBytes < 0 {
		return nil, fmt.Errorf("%w: MaxTotalBytes cannot be negative", ErrInvalidConfig)
	}
	if cfg.MaxScopeBytes < 0 {
		return nil, fmt.Errorf("%w: MaxScopeBytes cannot be negative", ErrInvalidConfig)
	}
	if cfg.Clock == nil {
		cfg.Clock = time.Now
	}
	if cfg.PIDChecker == nil {
		cfg.PIDChecker = defaultPIDAlive
	}

	absRoot, err := filepath.Abs(cfg.Root)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidConfig, err)
	}
	cfg.Root = absRoot

	if err := os.MkdirAll(cfg.Root, 0o700); err != nil {
		return nil, fmt.Errorf("tempdir: create root dir: %w", err)
	}

	return &Manager{
		cfg:        cfg,
		activeDirs: make(map[string]struct{}),
	}, nil
}

// NewScope cria um novo diretório temporário isolado, grava os metadados .scope.json
// e registra as camadas de limpeza (CloseOnCancel e runtime.AddCleanup).
func (m *Manager) NewScope(ctx context.Context, opts ...ScopeOption) (*Scope, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	sc := ScopeConfig{
		TTL:           m.cfg.DefaultTTL,
		MaxScopeBytes: m.cfg.MaxScopeBytes,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&sc)
		}
	}
	if sc.TTL <= 0 {
		return nil, fmt.Errorf("%w: scope TTL must be positive", ErrInvalidConfig)
	}
	if sc.MaxScopeBytes < 0 {
		return nil, fmt.Errorf("%w: scope MaxScopeBytes cannot be negative", ErrInvalidConfig)
	}

	closeOnCancel := m.cfg.CloseOnCancel
	if sc.CloseOnCancel != nil {
		closeOnCancel = *sc.CloseOnCancel
	}

	id, err := newScopeID()
	if err != nil {
		return nil, fmt.Errorf("tempdir: generate scope id: %w", err)
	}

	dir := filepath.Join(m.cfg.Root, id)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("tempdir: create scope dir: %w", err)
	}

	now := m.cfg.Clock().UTC()
	expiresAt := now.Add(sc.TTL)
	meta := scopeMeta{
		ID:        id,
		PID:       os.Getpid(),
		CreatedAt: now,
		ExpiresAt: expiresAt,
		Label:     sc.Label,
	}

	if err := writeScopeMeta(dir, meta); err != nil {
		_ = os.RemoveAll(dir)
		return nil, fmt.Errorf("tempdir: write metadata: %w", err)
	}

	scope := &Scope{
		ID:            id,
		Dir:           dir,
		Label:         sc.Label,
		ExpiresAt:     expiresAt,
		mgr:           m,
		maxScopeBytes: sc.MaxScopeBytes,
		doneCh:        make(chan struct{}),
	}

	// Camada 3: runtime.AddCleanup (Go 1.27) sem reter referência a *Scope.
	scope.cleanup = runtime.AddCleanup(scope, cleanupDir, dir)

	m.mu.Lock()
	m.activeDirs[id] = struct{}{}
	m.mu.Unlock()
	m.createdTotal.Add(1)

	// Camada 2: fechamento automático no cancelamento do context.
	if closeOnCancel && ctx.Done() != nil {
		go func(s *Scope, c context.Context) {
			select {
			case <-c.Done():
				_ = s.Close()
			case <-s.doneCh:
			}
		}(scope, ctx)
	}

	return scope, nil
}

// WithScope cria um escopo, executa fn e garante a limpeza do diretório ao final,
// inclusive capturando eventuais panics e convertendo-os em erro.
func (m *Manager) WithScope(ctx context.Context, fn func(*Scope) error, opts ...ScopeOption) (retErr error) {
	if fn == nil {
		return fmt.Errorf("%w: fn cannot be nil", ErrInvalidConfig)
	}

	scope, err := m.NewScope(ctx, opts...)
	if err != nil {
		return err
	}

	defer func() {
		if r := recover(); r != nil {
			panicErr := fmt.Errorf("tempdir: panic in scope %s: %v", scope.ID, r)
			if closeErr := scope.Close(); closeErr != nil {
				retErr = errors.Join(panicErr, closeErr)
				return
			}
			retErr = panicErr
			return
		}
		if closeErr := scope.Close(); closeErr != nil && retErr == nil {
			retErr = closeErr
		}
	}()

	return fn(scope)
}

// Sweep varre o diretório raiz e remove escopos cujo TTL expirou ou cujo PID
// de origem não está mais ativo.
func (m *Manager) Sweep(ctx context.Context) (SweepReport, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	var report SweepReport
	entries, err := os.ReadDir(m.cfg.Root)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			m.sweepsTotal.Add(1)
			return report, nil
		}
		return report, fmt.Errorf("tempdir: read root dir: %w", err)
	}

	now := m.cfg.Clock().UTC()

	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return report, err
		}
		if !entry.IsDir() {
			continue
		}

		dir := filepath.Join(m.cfg.Root, entry.Name())
		meta, err := readScopeMeta(dir)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			report.Errors = append(report.Errors, fmt.Errorf("tempdir: read meta %s: %w", entry.Name(), err))
			continue
		}

		report.Scanned++
		expired := !meta.ExpiresAt.IsZero() && now.After(meta.ExpiresAt)
		orphaned := meta.PID > 0 && !m.cfg.PIDChecker(meta.PID)

		if !expired && !orphaned {
			continue
		}

		size, _ := dirSizeBytes(dir)
		if err := os.RemoveAll(dir); err != nil {
			report.Errors = append(report.Errors, fmt.Errorf("tempdir: remove %s: %w", entry.Name(), err))
			continue
		}

		report.Removed++
		if expired {
			report.Expired++
		}
		if orphaned {
			report.Orphaned++
		}
		report.ReclaimedBytes += size

		m.mu.Lock()
		delete(m.activeDirs, entry.Name())
		m.mu.Unlock()
	}

	m.sweepsTotal.Add(1)
	if report.Removed > 0 {
		m.sweptTotal.Add(int64(report.Removed))
	}
	if report.ReclaimedBytes > 0 {
		m.reclaimedBytes.Add(report.ReclaimedBytes)
	}

	return report, nil
}

// StartReaper inicia uma goroutine em background que executa Sweep periodicamente
// até que ctx seja cancelado ou a função stop retornada seja chamada.
func (m *Manager) StartReaper(ctx context.Context, interval time.Duration) (stop func()) {
	if ctx == nil {
		ctx = context.Background()
	}
	if interval <= 0 {
		interval = time.Minute
	}

	reaperCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})

	go func() {
		defer close(done)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-reaperCtx.Done():
				return
			case <-ticker.C:
				_, _ = m.Sweep(reaperCtx)
			}
		}
	}()

	var once sync.Once
	return func() {
		once.Do(func() {
			cancel()
			<-done
		})
	}
}

// ListScopes lista os escopos presentes no diretório raiz com seus metadados e tamanho atual.
func (m *Manager) ListScopes() ([]ScopeInfo, error) {
	entries, err := os.ReadDir(m.cfg.Root)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("tempdir: list scopes: %w", err)
	}

	scopes := make([]ScopeInfo, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dir := filepath.Join(m.cfg.Root, entry.Name())
		meta, err := readScopeMeta(dir)
		if err != nil {
			continue
		}
		size, _ := dirSizeBytes(dir)
		id := meta.ID
		if id == "" {
			id = entry.Name()
		}
		scopes = append(scopes, ScopeInfo{
			ID:        id,
			Dir:       dir,
			Label:     meta.Label,
			PID:       meta.PID,
			CreatedAt: meta.CreatedAt,
			ExpiresAt: meta.ExpiresAt,
			SizeBytes: size,
		})
	}

	sort.Slice(scopes, func(i, j int) bool {
		return scopes[i].CreatedAt.Before(scopes[j].CreatedAt)
	})

	return scopes, nil
}

// Stats retorna um snapshot das métricas acumuladas pelo Manager.
func (m *Manager) Stats() Stats {
	m.mu.Lock()
	active := len(m.activeDirs)
	m.mu.Unlock()

	return Stats{
		ActiveScopes:   active,
		CreatedTotal:   m.createdTotal.Load(),
		ClosedTotal:    m.closedTotal.Load(),
		SweepsTotal:    m.sweepsTotal.Load(),
		SweptTotal:     m.sweptTotal.Load(),
		ReclaimedBytes: m.reclaimedBytes.Load(),
	}
}

func (m *Manager) markClosed(id string) {
	m.mu.Lock()
	delete(m.activeDirs, id)
	m.mu.Unlock()
	m.closedTotal.Add(1)
}

func (m *Manager) totalBytesLocked() (int64, error) {
	return dirSizeBytes(m.cfg.Root)
}

func newScopeID() (string, error) {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return "scope-" + hex.EncodeToString(b[:]), nil
}

func writeScopeMeta(dir string, meta scopeMeta) error {
	data, err := json.Marshal(meta)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, scopeMetadataFile), data, 0o600)
}

func readScopeMeta(dir string) (scopeMeta, error) {
	data, err := os.ReadFile(filepath.Join(dir, scopeMetadataFile))
	if err != nil {
		return scopeMeta{}, err
	}
	var meta scopeMeta
	if err := json.Unmarshal(data, &meta); err != nil {
		return scopeMeta{}, err
	}
	return meta, nil
}

func dirSizeBytes(root string) (int64, error) {
	var total int64
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return nil
			}
			return err
		}
		if d.IsDir() || d.Name() == scopeMetadataFile {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return nil
			}
			return err
		}
		total += info.Size()
		return nil
	})
	if errors.Is(err, os.ErrNotExist) {
		return 0, nil
	}
	return total, err
}

func defaultPIDAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	err := syscall.Kill(pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}

func cleanupDir(dir string) {
	_ = os.RemoveAll(dir)
}
