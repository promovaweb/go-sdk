package tempdir

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

// Scope representa um diretório temporário isolado gerenciado por um Manager.
type Scope struct {
	ID        string
	Dir       string
	Label     string
	ExpiresAt time.Time

	mgr           *Manager
	maxScopeBytes int64
	cleanup       runtime.Cleanup
	doneCh        chan struct{}

	mu     sync.RWMutex
	closed bool
}

// Path resolve um caminho relativo dentro do diretório do escopo,
// bloqueando tentativas de path traversal (como "../escape" ou caminhos absolutos).
func (s *Scope) Path(rel string) (string, error) {
	s.mu.RLock()
	closed := s.closed
	s.mu.RUnlock()
	if closed {
		return "", ErrScopeClosed
	}

	return s.resolvePath(rel)
}

func (s *Scope) resolvePath(rel string) (string, error) {
	if strings.ContainsRune(rel, 0) {
		return "", fmt.Errorf("%w: null byte in path", ErrPathTraversal)
	}
	if filepath.IsAbs(rel) {
		return "", fmt.Errorf("%w: absolute path not allowed: %q", ErrPathTraversal, rel)
	}

	cleaned := filepath.Clean(rel)
	target := filepath.Join(s.Dir, cleaned)

	relToBase, err := filepath.Rel(s.Dir, target)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrPathTraversal, err)
	}
	if relToBase == ".." || strings.HasPrefix(relToBase, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("%w: %q escapes scope directory", ErrPathTraversal, rel)
	}

	return target, nil
}

// WriteFile grava dados em um arquivo relativo ao escopo, criando diretórios
// intermediários se necessário e validando as cotas MaxScopeBytes e MaxTotalBytes.
func (s *Scope) WriteFile(rel string, data []byte, perm fs.FileMode) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return ErrScopeClosed
	}

	target, err := s.resolvePath(rel)
	if err != nil {
		return err
	}

	s.mgr.mu.Lock()
	defer s.mgr.mu.Unlock()

	var existingSize int64
	if info, statErr := os.Stat(target); statErr == nil && !info.IsDir() {
		existingSize = info.Size()
	}
	delta := int64(len(data)) - existingSize

	if s.maxScopeBytes > 0 {
		scopeSize, err := dirSizeBytes(s.Dir)
		if err != nil {
			return err
		}
		if scopeSize+delta > s.maxScopeBytes {
			return fmt.Errorf("%w: scope limit %d bytes", ErrQuotaExceeded, s.maxScopeBytes)
		}
	}

	if s.mgr.cfg.MaxTotalBytes > 0 {
		totalSize, err := s.mgr.totalBytesLocked()
		if err != nil {
			return err
		}
		if totalSize+delta > s.mgr.cfg.MaxTotalBytes {
			return fmt.Errorf("%w: total limit %d bytes", ErrQuotaExceeded, s.mgr.cfg.MaxTotalBytes)
		}
	}

	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return err
	}

	return os.WriteFile(target, data, perm)
}

// CreateFile cria ou trunca um arquivo relativo ao escopo, criando diretórios
// intermediários se necessário.
func (s *Scope) CreateFile(rel string) (*os.File, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed {
		return nil, ErrScopeClosed
	}

	target, err := s.resolvePath(rel)
	if err != nil {
		return nil, err
	}

	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return nil, err
	}

	return os.Create(target)
}

// Mkdir cria um subdiretório relativo ao escopo (incluindo pais intermediários).
func (s *Scope) Mkdir(rel string) error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed {
		return ErrScopeClosed
	}

	target, err := s.resolvePath(rel)
	if err != nil {
		return err
	}

	return os.MkdirAll(target, 0o700)
}

// SizeBytes retorna o tamanho total em bytes dos arquivos do usuário no escopo
// (excluindo o arquivo interno .scope.json).
func (s *Scope) SizeBytes() (int64, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed {
		return 0, ErrScopeClosed
	}

	return dirSizeBytes(s.Dir)
}

// Files retorna a lista ordenada de caminhos relativos dos arquivos no escopo
// (excluindo o arquivo interno .scope.json).
func (s *Scope) Files() ([]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed {
		return nil, ErrScopeClosed
	}

	var files []string
	err := filepath.WalkDir(s.Dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return nil
			}
			return err
		}
		if d.IsDir() || d.Name() == scopeMetadataFile {
			return nil
		}
		rel, err := filepath.Rel(s.Dir, path)
		if err != nil {
			return err
		}
		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		return nil, err
	}

	sort.Strings(files)
	return files, nil
}

// Close remove o diretório do escopo do disco, cancela o cleanup de GC e libera
// recursos associados. É seguro e idempotente para chamadas concorrentes ou repetidas.
func (s *Scope) Close() error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	s.cleanup.Stop()
	close(s.doneCh)
	s.mu.Unlock()

	err := os.RemoveAll(s.Dir)
	s.mgr.markClosed(s.ID)
	return err
}
