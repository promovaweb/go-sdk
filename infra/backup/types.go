package backup

import (
	"errors"
	"time"
)

const (
	// ManifestVersion is the current schema version of manifest.json inside snapshots.
	ManifestVersion = 1

	// ManifestFileName is the reserved archive path for snapshot metadata.
	ManifestFileName = "manifest.json"

	// EventSnapshotCreated is published after a snapshot is persisted.
	EventSnapshotCreated = "backup.snapshot.created"

	// EventSnapshotDeleted is published after retention removes a snapshot.
	EventSnapshotDeleted = "backup.snapshot.deleted"

	// EncryptionKeySize is the required AES-256 key length in bytes.
	EncryptionKeySize = 32
)

var (
	// ErrNilStore indicates that NewService received a nil storage.Store.
	ErrNilStore = errors.New("backup: storage store must not be nil")
	// ErrInvalidKey indicates that an encryption key is not 32 bytes long.
	ErrInvalidKey = errors.New("backup: encryption key must be exactly 32 bytes")
	// ErrInvalidName indicates that a snapshot name is empty or contains unsafe characters.
	ErrInvalidName = errors.New("backup: invalid snapshot name")
	// ErrNoSources indicates that CreateSnapshot received no sources.
	ErrNoSources = errors.New("backup: at least one source is required")
	// ErrSnapshotNotFound indicates that the requested snapshot does not exist.
	ErrSnapshotNotFound = errors.New("backup: snapshot not found")
	// ErrCorruptedArchive indicates that an archive failed integrity or format checks.
	ErrCorruptedArchive = errors.New("backup: corrupted snapshot archive")
	// ErrDecryptionFailed indicates that AES-256-GCM decryption or authentication failed.
	ErrDecryptionFailed = errors.New("backup: snapshot decryption failed")
	// ErrEncryptionKeyRequired indicates that an encrypted snapshot cannot be read without a key.
	ErrEncryptionKeyRequired = errors.New("backup: encryption key required to read snapshot")
	// ErrPathTraversal indicates that an archive or source entry attempts path traversal.
	ErrPathTraversal = errors.New("backup: path traversal not allowed")
	// ErrTargetExists indicates that Restore was called on an existing targetDir without Overwrite.
	ErrTargetExists = errors.New("backup: restore target directory already exists")
)

// Manifest describes the contents and integrity metadata stored in manifest.json.
type Manifest struct {
	Version       int            `json:"version"`
	SnapshotID    string         `json:"snapshot_id"`
	Name          string         `json:"name"`
	TenantID      string         `json:"tenant_id"`
	CreatedAt     time.Time      `json:"created_at"`
	Encrypted     bool           `json:"encrypted"`
	Items         []ManifestItem `json:"items"`
	ArchiveSHA256 string         `json:"archive_sha256"`
}

// ManifestItem describes a single file entry inside a snapshot archive.
type ManifestItem struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

// SnapshotInfo summarizes a stored snapshot for listing and inspection.
type SnapshotInfo struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	TenantID      string    `json:"tenant_id"`
	Key           string    `json:"key"`
	Size          int64     `json:"size"`
	CreatedAt     time.Time `json:"created_at"`
	Encrypted     bool      `json:"encrypted"`
	ItemCount     int       `json:"item_count"`
	ArchiveSHA256 string    `json:"archive_sha256"`
}

// VerifyResult reports the outcome of a non-destructive integrity verification.
type VerifyResult struct {
	SnapshotID    string   `json:"snapshot_id"`
	Valid         bool     `json:"valid"`
	Encrypted     bool     `json:"encrypted"`
	ItemCount     int      `json:"item_count"`
	TotalBytes    int64    `json:"total_bytes"`
	ArchiveSHA256 string   `json:"archive_sha256"`
	Errors        []string `json:"errors,omitempty"`
}

// RestoreOptions controls Restore behavior.
type RestoreOptions struct {
	DryRun    bool
	Overwrite bool
}

// RestoreResult summarizes a Restore or DryRun operation.
type RestoreResult struct {
	SnapshotID    string   `json:"snapshot_id"`
	TargetDir     string   `json:"target_dir"`
	DryRun        bool     `json:"dry_run"`
	FilesRestored int      `json:"files_restored"`
	TotalBytes    int64    `json:"total_bytes"`
	Paths         []string `json:"paths"`
}

// RetentionPolicy defines Grandfather-Father-Son (GFS) retention counts.
type RetentionPolicy struct {
	KeepDaily   int
	KeepWeekly  int
	KeepMonthly int
}

// RetentionResult summarizes the snapshots kept and removed by ApplyRetention.
type RetentionResult struct {
	Evaluated int      `json:"evaluated"`
	Kept      []string `json:"kept"`
	Deleted   []string `json:"deleted"`
}
