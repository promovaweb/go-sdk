package backup

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// Entry represents a single file collected from a Source.
type Entry struct {
	Path    string
	Data    []byte
	ModTime time.Time
	Mode    int64
}

// Source produces entries to include in a snapshot archive.
type Source interface {
	Collect(ctx context.Context) ([]Entry, error)
}

// DirSource recursively collects regular files from a local directory.
type DirSource struct {
	Dir     string
	Prefix  string
	Exclude []string
}

// Collect walks Dir and returns all regular files not matched by Exclude.
func (s DirSource) Collect(ctx context.Context) ([]Entry, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(s.Dir) == "" {
		return nil, errors.New("backup: DirSource.Dir must not be empty")
	}

	root := filepath.Clean(s.Dir)
	var entries []Entry
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if d.IsDir() {
			rel, err := filepath.Rel(root, p)
			if err == nil && rel != "." && shouldExclude(filepath.ToSlash(rel)+"/", d.Name(), s.Exclude) {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}

		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		slashRel := filepath.ToSlash(rel)
		if shouldExclude(slashRel, d.Name(), s.Exclude) {
			return nil
		}

		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}

		entryPath := slashRel
		if s.Prefix != "" {
			entryPath = path.Join(strings.Trim(s.Prefix, "/"), slashRel)
		}
		cleaned, err := cleanArchivePath(entryPath)
		if err != nil {
			return err
		}

		entries = append(entries, Entry{
			Path:    cleaned,
			Data:    data,
			ModTime: info.ModTime().UTC(),
			Mode:    int64(info.Mode().Perm()),
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return entries, nil
}

func shouldExclude(slashRel, baseName string, patterns []string) bool {
	for _, pat := range patterns {
		if pat == "" {
			continue
		}
		norm := strings.ReplaceAll(pat, "\\", "/")
		if strings.HasSuffix(norm, "/") {
			if strings.HasPrefix(slashRel, norm) || strings.HasPrefix(slashRel+"/", norm) {
				return true
			}
			continue
		}
		if matched, err := path.Match(norm, slashRel); err == nil && matched {
			return true
		}
		if matched, err := path.Match(norm, baseName); err == nil && matched {
			return true
		}
	}
	return false
}

// BytesSource collects an in-memory byte slice as a single snapshot entry.
type BytesSource struct {
	Path    string
	Data    []byte
	ModTime time.Time
	Mode    int64
}

// Collect returns a single entry containing a copy of Data.
func (s BytesSource) Collect(ctx context.Context) ([]Entry, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	cleaned, err := cleanArchivePath(s.Path)
	if err != nil {
		return nil, err
	}
	mode := s.Mode
	if mode == 0 {
		mode = 0o600
	}
	return []Entry{
		{
			Path:    cleaned,
			Data:    bytes.Clone(s.Data),
			ModTime: s.ModTime.UTC(),
			Mode:    mode,
		},
	}, nil
}

// ReaderSource collects data from an io.Reader as a single snapshot entry.
type ReaderSource struct {
	Path    string
	Reader  io.Reader
	ModTime time.Time
	Mode    int64
}

// Collect reads all bytes from Reader into a single snapshot entry.
func (s ReaderSource) Collect(ctx context.Context) ([]Entry, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if s.Reader == nil {
		return nil, errors.New("backup: ReaderSource.Reader must not be nil")
	}
	cleaned, err := cleanArchivePath(s.Path)
	if err != nil {
		return nil, err
	}
	data, err := io.ReadAll(s.Reader)
	if err != nil {
		return nil, err
	}
	mode := s.Mode
	if mode == 0 {
		mode = 0o600
	}
	return []Entry{
		{
			Path:    cleaned,
			Data:    data,
			ModTime: s.ModTime.UTC(),
			Mode:    mode,
		},
	}, nil
}

// SQLDumpSource invokes a callback to stream a SQL dump or SQLite snapshot into the archive.
type SQLDumpSource struct {
	Path    string
	Dump    func(ctx context.Context, w io.Writer) error
	ModTime time.Time
	Mode    int64
}

// Collect calls Dump and captures its output as a single snapshot entry.
func (s SQLDumpSource) Collect(ctx context.Context) ([]Entry, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if s.Dump == nil {
		return nil, errors.New("backup: SQLDumpSource.Dump must not be nil")
	}
	cleaned, err := cleanArchivePath(s.Path)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := s.Dump(ctx, &buf); err != nil {
		return nil, err
	}
	mode := s.Mode
	if mode == 0 {
		mode = 0o600
	}
	return []Entry{
		{
			Path:    cleaned,
			Data:    buf.Bytes(),
			ModTime: s.ModTime.UTC(),
			Mode:    mode,
		},
	}, nil
}
