// Package local provides a local filesystem implementation of storage.Store
// with strict path traversal protection, atomic writes, automatic directory
// creation, and extension-based Content-Type detection.
package local

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"maps"
	"mime"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/promovaweb/go-sdk/infra/storage"
)

const tempFilePrefix = ".gosdk-tmp-"

// ErrInvalidRoot indicates that the root directory provided to New is empty or invalid.
var ErrInvalidRoot = errors.New("storage/local: invalid root directory")

// Store implements storage.Store backed by a local filesystem directory.
type Store struct {
	mu   sync.RWMutex
	root string
}

var _ storage.Store = (*Store)(nil)

// New creates a new local filesystem Store rooted at rootDir.
// The root directory is created automatically if it does not exist.
func New(rootDir string) (*Store, error) {
	if strings.TrimSpace(rootDir) == "" {
		return nil, ErrInvalidRoot
	}
	if err := os.MkdirAll(rootDir, 0o750); err != nil {
		return nil, err
	}
	absRoot, err := filepath.Abs(rootDir)
	if err != nil {
		return nil, err
	}
	resolvedRoot, err := filepath.EvalSymlinks(absRoot)
	if err != nil {
		return nil, err
	}
	fi, err := os.Stat(resolvedRoot)
	if err != nil {
		return nil, err
	}
	if !fi.IsDir() {
		return nil, ErrInvalidRoot
	}
	return &Store{root: resolvedRoot}, nil
}

// Root returns the canonical absolute path of the store root directory.
func (s *Store) Root() string {
	return s.root
}

// Put writes an object atomically to the local filesystem using a temporary
// file in the destination directory followed by os.Rename.
func (s *Store) Put(ctx context.Context, key string, r io.Reader, opts storage.PutOptions) (storage.ObjectInfo, error) {
	if err := ctx.Err(); err != nil {
		return storage.ObjectInfo{}, err
	}
	clean, err := storage.CleanKey(key)
	if err != nil {
		return storage.ObjectInfo{}, err
	}
	if r == nil {
		return storage.ObjectInfo{}, errors.New("storage/local: nil reader")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	targetPath, err := s.resolveSafePath(clean)
	if err != nil {
		return storage.ObjectInfo{}, err
	}

	dir := filepath.Dir(targetPath)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return storage.ObjectInfo{}, err
	}
	if err := s.ensureWithinRoot(dir); err != nil {
		return storage.ObjectInfo{}, err
	}

	// Reject overwriting an existing symlink at the target path.
	if fi, err := os.Lstat(targetPath); err == nil {
		if fi.Mode()&os.ModeSymlink != 0 {
			return storage.ObjectInfo{}, storage.ErrPathTraversal
		}
		if fi.IsDir() {
			return storage.ObjectInfo{}, storage.ErrInvalidKey
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return storage.ObjectInfo{}, err
	}

	tmpFile, err := os.CreateTemp(dir, tempFilePrefix+"*")
	if err != nil {
		return storage.ObjectInfo{}, err
	}
	tmpName := tmpFile.Name()
	cleanupTmp := func() {
		_ = tmpFile.Close()
		_ = os.Remove(tmpName)
	}

	hasher := sha256.New()
	dst := io.MultiWriter(tmpFile, hasher)

	var written int64
	if opts.MaxBytes > 0 {
		written, err = io.Copy(dst, io.LimitReader(r, opts.MaxBytes+1))
		if err != nil {
			cleanupTmp()
			return storage.ObjectInfo{}, err
		}
		if written > opts.MaxBytes {
			cleanupTmp()
			return storage.ObjectInfo{}, storage.ErrTooLarge
		}
	} else {
		written, err = io.Copy(dst, r)
		if err != nil {
			cleanupTmp()
			return storage.ObjectInfo{}, err
		}
	}

	if err := tmpFile.Sync(); err != nil {
		cleanupTmp()
		return storage.ObjectInfo{}, err
	}
	if err := tmpFile.Close(); err != nil {
		_ = os.Remove(tmpName)
		return storage.ObjectInfo{}, err
	}
	if err := os.Rename(tmpName, targetPath); err != nil {
		_ = os.Remove(tmpName)
		return storage.ObjectInfo{}, err
	}

	fi, err := os.Stat(targetPath)
	if err != nil {
		return storage.ObjectInfo{}, err
	}

	contentType := opts.ContentType
	if contentType == "" {
		contentType = detectContentType(clean)
	}

	return storage.ObjectInfo{
		Key:         clean,
		Size:        written,
		ContentType: contentType,
		ETag:        hex.EncodeToString(hasher.Sum(nil)),
		Metadata:    maps.Clone(opts.Metadata),
		UpdatedAt:   fi.ModTime().UTC(),
	}, nil
}

// Get opens an object for reading and returns its stream and metadata.
func (s *Store) Get(ctx context.Context, key string) (io.ReadCloser, storage.ObjectInfo, error) {
	if err := ctx.Err(); err != nil {
		return nil, storage.ObjectInfo{}, err
	}
	clean, err := storage.CleanKey(key)
	if err != nil {
		return nil, storage.ObjectInfo{}, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	targetPath, err := s.resolveSafePath(clean)
	if err != nil {
		return nil, storage.ObjectInfo{}, err
	}

	fi, err := os.Lstat(targetPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, storage.ObjectInfo{}, storage.ErrNotFound
		}
		return nil, storage.ObjectInfo{}, err
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		if err := s.ensureWithinRoot(targetPath); err != nil {
			return nil, storage.ObjectInfo{}, err
		}
		fi, err = os.Stat(targetPath)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return nil, storage.ObjectInfo{}, storage.ErrNotFound
			}
			return nil, storage.ObjectInfo{}, err
		}
	}
	if fi.IsDir() {
		return nil, storage.ObjectInfo{}, storage.ErrNotFound
	}

	f, err := os.Open(targetPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, storage.ObjectInfo{}, storage.ErrNotFound
		}
		return nil, storage.ObjectInfo{}, err
	}

	etag, err := hashFileAndRewind(f)
	if err != nil {
		_ = f.Close()
		return nil, storage.ObjectInfo{}, err
	}

	info := storage.ObjectInfo{
		Key:         clean,
		Size:        fi.Size(),
		ContentType: detectContentType(clean),
		ETag:        etag,
		UpdatedAt:   fi.ModTime().UTC(),
	}
	return f, info, nil
}

// Stat returns metadata for an object without returning its content stream.
func (s *Store) Stat(ctx context.Context, key string) (storage.ObjectInfo, error) {
	if err := ctx.Err(); err != nil {
		return storage.ObjectInfo{}, err
	}
	clean, err := storage.CleanKey(key)
	if err != nil {
		return storage.ObjectInfo{}, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	targetPath, err := s.resolveSafePath(clean)
	if err != nil {
		return storage.ObjectInfo{}, err
	}

	return s.statFile(clean, targetPath)
}

// Exists reports whether an object exists at the given key.
func (s *Store) Exists(ctx context.Context, key string) (bool, error) {
	_, err := s.Stat(ctx, key)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, storage.ErrNotFound) {
		return false, nil
	}
	return false, err
}

// Delete removes an object from the local filesystem.
func (s *Store) Delete(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	clean, err := storage.CleanKey(key)
	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	targetPath, err := s.resolveSafePath(clean)
	if err != nil {
		return err
	}

	fi, err := os.Lstat(targetPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return storage.ErrNotFound
		}
		return err
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		if err := s.ensureWithinRoot(targetPath); err != nil {
			return err
		}
	}
	if fi.IsDir() {
		return storage.ErrNotFound
	}

	if err := os.Remove(targetPath); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return storage.ErrNotFound
		}
		return err
	}
	return nil
}

// List returns metadata for all objects whose key starts with prefix, sorted by key.
func (s *Store) List(ctx context.Context, prefix string) ([]storage.ObjectInfo, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	clean, err := cleanPrefix(prefix)
	if err != nil {
		return nil, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]storage.ObjectInfo, 0)
	err = filepath.WalkDir(s.root, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if p == s.root {
			return nil
		}

		// Skip temporary files created during atomic writes.
		if strings.HasPrefix(d.Name(), tempFilePrefix) {
			return nil
		}

		// Never follow symlinks escaping the root directory.
		if d.Type()&os.ModeSymlink != 0 {
			if err := s.ensureWithinRoot(p); err != nil {
				return nil
			}
			fi, err := os.Stat(p)
			if err != nil || fi.IsDir() {
				return nil
			}
		}

		if d.IsDir() {
			return nil
		}

		rel, err := filepath.Rel(s.root, p)
		if err != nil {
			return err
		}
		key := filepath.ToSlash(rel)
		if clean != "" && !strings.HasPrefix(key, clean) {
			return nil
		}

		info, err := s.statFile(key, p)
		if err != nil {
			if errors.Is(err, storage.ErrNotFound) {
				return nil
			}
			return err
		}
		result = append(result, info)
		return nil
	})
	if err != nil {
		return nil, err
	}

	slices.SortFunc(result, func(a, b storage.ObjectInfo) int {
		return cmp.Compare(a.Key, b.Key)
	})
	return result, nil
}

func (s *Store) statFile(cleanKey, targetPath string) (storage.ObjectInfo, error) {
	fi, err := os.Lstat(targetPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return storage.ObjectInfo{}, storage.ErrNotFound
		}
		return storage.ObjectInfo{}, err
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		if err := s.ensureWithinRoot(targetPath); err != nil {
			return storage.ObjectInfo{}, err
		}
		fi, err = os.Stat(targetPath)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return storage.ObjectInfo{}, storage.ErrNotFound
			}
			return storage.ObjectInfo{}, err
		}
	}
	if fi.IsDir() {
		return storage.ObjectInfo{}, storage.ErrNotFound
	}

	etag, err := hashFilePath(targetPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return storage.ObjectInfo{}, storage.ErrNotFound
		}
		return storage.ObjectInfo{}, err
	}

	return storage.ObjectInfo{
		Key:         cleanKey,
		Size:        fi.Size(),
		ContentType: detectContentType(cleanKey),
		ETag:        etag,
		UpdatedAt:   fi.ModTime().UTC(),
	}, nil
}

// resolveSafePath joins cleanKey under s.root and verifies that neither the
// lexical path nor any existing symlink along the path escapes s.root.
func (s *Store) resolveSafePath(cleanKey string) (string, error) {
	fullPath := filepath.Join(s.root, filepath.FromSlash(cleanKey))
	if !isSubpath(s.root, fullPath) {
		return "", storage.ErrPathTraversal
	}

	// Walk up from fullPath to find the deepest existing ancestor and verify
	// that resolving symlinks stays within s.root.
	cur := fullPath
	for {
		_, err := os.Lstat(cur)
		if err == nil {
			if err := s.ensureWithinRoot(cur); err != nil {
				return "", err
			}
			break
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
		cur = parent
		if cur == s.root {
			break
		}
	}

	return fullPath, nil
}

func (s *Store) ensureWithinRoot(p string) error {
	resolved, err := filepath.EvalSymlinks(p)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return storage.ErrPathTraversal
		}
		return err
	}
	if !isSubpath(s.root, resolved) {
		return storage.ErrPathTraversal
	}
	return nil
}

func isSubpath(root, target string) bool {
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return false
	}
	if rel == "." {
		return true
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return false
	}
	return !filepath.IsAbs(rel)
}

func cleanPrefix(prefix string) (string, error) {
	if prefix == "" {
		return "", nil
	}
	trailingSlash := strings.HasSuffix(prefix, "/")
	cleaned, err := storage.CleanKey(prefix)
	if err != nil {
		return "", err
	}
	if trailingSlash {
		return cleaned + "/", nil
	}
	return cleaned, nil
}

func detectContentType(key string) string {
	ext := path.Ext(key)
	if ext != "" {
		if ct := mime.TypeByExtension(ext); ct != "" {
			return ct
		}
	}
	return "application/octet-stream"
}

func hashFilePath(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func hashFileAndRewind(f *os.File) (string, error) {
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
