package herdrcore

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
)

// MaxFileBytes is the maximum raw file payload size accepted by file.write
// (8 MiB, as defined by the herdr-core OpenRPC contract).
const MaxFileBytes = 8 << 20

// FilesService exposes file read, write, and exact text edit operations
// (`file.*`) on the local core or a named peer machine.
type FilesService struct {
	// client is the owning SDK client.
	client *Client
}

// FileReadOptions configures [FilesService.Read] (`file.read`).
type FileReadOptions struct {
	// Cwd sets the base directory for a relative path (defaults to the core's
	// working directory, or the remote machine's home when On is set).
	Cwd *string
	// Offset is the 1-indexed first line to return. Nil omits the field.
	Offset *uint64
	// Limit bounds the number of lines returned (up to 8 MiB). Nil returns all.
	Limit *uint64
	// On selects a named peer machine instead of the local core.
	On *string
}

// fileReadRequest is the wire payload for `file.read`.
type fileReadRequest struct {
	// Path is the target file path (absolute or relative to Cwd).
	Path string `json:"path"`
	// Cwd is the optional base directory for relative paths.
	Cwd *string `json:"cwd,omitempty"`
	// Offset is the optional 1-indexed starting line.
	Offset *uint64 `json:"offset,omitempty"`
	// Limit is the optional maximum number of lines.
	Limit *uint64 `json:"limit,omitempty"`
	// On selects a peer machine.
	On *string `json:"on,omitempty"`
}

// FileReadResult is returned by [FilesService.Read] (`file.read`).
type FileReadResult struct {
	// Text contains the requested lines as stored in the file, preserving line endings.
	Text string `json:"text"`
	// First is the 1-indexed first line returned (when Last < First, no lines were returned).
	First uint64 `json:"first"`
	// Last is the 1-indexed last line returned.
	Last uint64 `json:"last"`
	// Lines is the total number of lines in the file.
	Lines uint64 `json:"lines"`
}

// LogValue redacts file text so file contents never appear in slog output.
func (r FileReadResult) LogValue() slog.Value {
	return slog.GroupValue(
		slog.Uint64("first", r.First),
		slog.Uint64("last", r.Last),
		slog.Uint64("lines", r.Lines),
		slog.Int("text_bytes", len(r.Text)),
	)
}

// String redacts file text so file contents never appear in formatted output.
func (r FileReadResult) String() string {
	return fmt.Sprintf("FileReadResult{first:%d, last:%d, lines:%d, text_bytes:%d}", r.First, r.Last, r.Lines, len(r.Text))
}

// GoString redacts file text so %#v never exposes file contents.
func (r FileReadResult) GoString() string {
	return fmt.Sprintf("herdrcore.FileReadResult{First:%d, Last:%d, Lines:%d, Text:<redacted %d bytes>}", r.First, r.Last, r.Lines, len(r.Text))
}

// FileWriteOptions configures [FilesService.Write] (`file.write`).
type FileWriteOptions struct {
	// Cwd sets the base directory for a relative path.
	Cwd *string
	// On selects a named peer machine instead of the local core.
	On *string
}

// fileWriteRequest is the wire payload for `file.write`.
type fileWriteRequest struct {
	// Path is the target file path.
	Path string `json:"path"`
	// Data is the base64-encoded file contents (at most 8 MiB raw).
	Data string `json:"data"`
	// Cwd is the optional base directory for relative paths.
	Cwd *string `json:"cwd,omitempty"`
	// On selects a peer machine.
	On *string `json:"on,omitempty"`
}

// FileEdit describes one exact text replacement for [FilesService.Edit].
// Old must appear exactly once in the file; edits must not overlap.
type FileEdit struct {
	// Old is the exact text to locate and replace.
	Old string `json:"old"`
	// New is the replacement text.
	New string `json:"new"`
}

// LogValue redacts edit text so file contents never appear in slog output.
func (e FileEdit) LogValue() slog.Value {
	return slog.GroupValue(
		slog.Int("old_bytes", len(e.Old)),
		slog.Int("new_bytes", len(e.New)),
	)
}

// String redacts edit text so file contents never appear in formatted output.
func (e FileEdit) String() string {
	return fmt.Sprintf("FileEdit{old_bytes:%d, new_bytes:%d}", len(e.Old), len(e.New))
}

// GoString redacts edit text so %#v never exposes file contents.
func (e FileEdit) GoString() string {
	return fmt.Sprintf("herdrcore.FileEdit{Old:<redacted %d bytes>, New:<redacted %d bytes>}", len(e.Old), len(e.New))
}

// FileEditOptions configures [FilesService.Edit] (`file.edit`).
type FileEditOptions struct {
	// Cwd sets the base directory for a relative path.
	Cwd *string
	// On selects a named peer machine instead of the local core.
	On *string
}

// fileEditRequest is the wire payload for `file.edit`.
type fileEditRequest struct {
	// Path is the target text file path.
	Path string `json:"path"`
	// Edits lists the non-overlapping replacements applied atomically.
	Edits []FileEdit `json:"edits"`
	// Cwd is the optional base directory for relative paths.
	Cwd *string `json:"cwd,omitempty"`
	// On selects a peer machine.
	On *string `json:"on,omitempty"`
}

// FileResult is returned by [FilesService.Write] (`file.write`) and
// [FilesService.Edit] (`file.edit`).
type FileResult struct {
	// Path is the resolved absolute path of the written file.
	Path string `json:"path"`
	// Bytes is the total byte length written.
	Bytes uint64 `json:"bytes"`
}

// Read reads a text file on the local core or a peer machine (`file.read`).
// Binary files are rejected by the core with [ErrNotText].
func (s *FilesService) Read(ctx context.Context, path string, opts *FileReadOptions) (FileReadResult, error) {
	if path == "" {
		return FileReadResult{}, fmt.Errorf("%w: file path must not be empty", ErrInvalidParams)
	}
	req := fileReadRequest{Path: path}
	if opts != nil {
		req.Cwd = opts.Cwd
		req.Offset = opts.Offset
		req.Limit = opts.Limit
		req.On = opts.On
	}
	var out FileReadResult
	if err := s.client.callWithOptions(ctx, "file.read", req, &out, callOptions{
		validateResponse: func(raw json.RawMessage) error {
			if err := requireJSONKey(raw, "text"); err != nil {
				return err
			}
			return requireJSONKey(raw, "lines")
		},
	}); err != nil {
		return FileReadResult{}, err
	}
	return out, nil
}

// Write atomically writes binary or text bytes to a file on the local core or
// a peer machine, creating missing parent directories (`file.write`). Existing
// files keep their mode and symlinks are followed. Data is capped at
// [MaxFileBytes] (8 MiB raw) and is never logged or included in errors. This
// call is mutating and is never retried automatically.
func (s *FilesService) Write(ctx context.Context, path string, data []byte, opts *FileWriteOptions) (FileResult, error) {
	if path == "" {
		return FileResult{}, fmt.Errorf("%w: file path must not be empty", ErrInvalidParams)
	}
	if len(data) > MaxFileBytes {
		return FileResult{}, fmt.Errorf("%w: file size %d exceeds maximum %d bytes", ErrInvalidParams, len(data), MaxFileBytes)
	}
	req := fileWriteRequest{
		Path: path,
		Data: base64.StdEncoding.EncodeToString(data),
	}
	if opts != nil {
		req.Cwd = opts.Cwd
		req.On = opts.On
	}
	var out FileResult
	if err := s.client.callWithOptions(ctx, "file.write", req, &out, callOptions{
		mutating: true,
		validateResponse: func(_ json.RawMessage) error {
			if out.Path == "" {
				return errors.New("missing path in file.write result")
			}
			return nil
		},
	}); err != nil {
		return FileResult{}, err
	}
	return out, nil
}

// Edit applies exact, non-overlapping text replacements to a file atomically
// (`file.edit`): all edits succeed or none are written. Fails with
// [ErrEditFailed] when an Old string does not match uniquely or overlaps, and
// [ErrNotText] for binary files. This call is mutating and is never retried
// automatically.
func (s *FilesService) Edit(ctx context.Context, path string, edits []FileEdit, opts *FileEditOptions) (FileResult, error) {
	if path == "" {
		return FileResult{}, fmt.Errorf("%w: file path must not be empty", ErrInvalidParams)
	}
	if len(edits) == 0 {
		return FileResult{}, fmt.Errorf("%w: edits must not be empty", ErrInvalidParams)
	}
	for i, edit := range edits {
		if edit.Old == "" {
			return FileResult{}, fmt.Errorf("%w: edit[%d].Old must not be empty", ErrInvalidParams, i)
		}
	}
	req := fileEditRequest{
		Path:  path,
		Edits: edits,
	}
	if opts != nil {
		req.Cwd = opts.Cwd
		req.On = opts.On
	}
	var out FileResult
	if err := s.client.callWithOptions(ctx, "file.edit", req, &out, callOptions{
		mutating: true,
		validateResponse: func(_ json.RawMessage) error {
			if out.Path == "" {
				return errors.New("missing path in file.edit result")
			}
			return nil
		},
	}); err != nil {
		return FileResult{}, err
	}
	return out, nil
}
