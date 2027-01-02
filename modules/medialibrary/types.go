package medialibrary

import (
	"context"
	"errors"
	"io"
	"maps"
	"slices"
	"strings"
	"time"
)

var (
	// ErrNotFound indicates that the requested media item does not exist in the tenant scope.
	ErrNotFound = errors.New("medialibrary: media item not found")
	// ErrInvalidInput indicates that one or more input parameters are missing or invalid.
	ErrInvalidInput = errors.New("medialibrary: invalid input")
	// ErrStorageQuotaExceeded indicates that the operation would exceed the owner's storage quota.
	ErrStorageQuotaExceeded = errors.New("medialibrary: storage quota exceeded")
	// ErrFileTooLarge indicates that an uploaded payload exceeds the configured maximum file size.
	ErrFileTooLarge = errors.New("medialibrary: file exceeds maximum allowed size")
	// ErrSignedURLNotSupported indicates that the underlying storage backend does not implement storage.Signer.
	ErrSignedURLNotSupported = errors.New("medialibrary: storage backend does not support signed URLs")
	// ErrNilDB indicates that a nil *sql.DB was provided to NewSQLStore.
	ErrNilDB = errors.New("medialibrary: nil *sql.DB")
)

const (
	// TopicMediaUploaded is published when a new media item is uploaded or registered.
	TopicMediaUploaded = "media.uploaded"
	// TopicMediaDuplicated is published when an existing media item is duplicated.
	TopicMediaDuplicated = "media.duplicated"
	// TopicMediaDeleted is published when a media item is deleted from storage and metadata.
	TopicMediaDeleted = "media.deleted"
	// TopicMediaQuotaExceeded is published when a quota check rejects an upload, duplication, or variant.
	TopicMediaQuotaExceeded = "media.quota.exceeded"
)

// OwnerKind identifies the category of owner that holds storage quota.
type OwnerKind string

const (
	OwnerAccount OwnerKind = "account"
	OwnerUser    OwnerKind = "user"
	OwnerCustom  OwnerKind = "custom"
)

// Valid reports whether k is a supported OwnerKind.
func (k OwnerKind) Valid() bool {
	switch k {
	case OwnerAccount, OwnerUser, OwnerCustom:
		return true
	default:
		return false
	}
}

// Owner identifies the entity responsible for a media item and its storage quota.
type Owner struct {
	Kind OwnerKind `json:"kind"`
	ID   string    `json:"id"`
}

// IsZero reports whether both Kind and ID are empty.
func (o Owner) IsZero() bool {
	return o.Kind == "" && strings.TrimSpace(o.ID) == ""
}

// Validate checks that Owner has a valid Kind and non-empty ID.
func (o Owner) Validate() error {
	if !o.Kind.Valid() || strings.TrimSpace(o.ID) == "" {
		return ErrInvalidInput
	}
	return nil
}

// Target identifies a domain entity to which a media item can be attached.
type Target struct {
	Type string `json:"type"`
	ID   string `json:"id"`
}

// IsZero reports whether both Type and ID are empty.
func (t Target) IsZero() bool {
	return strings.TrimSpace(t.Type) == "" && strings.TrimSpace(t.ID) == ""
}

// Validate checks that Target has a non-empty Type and ID.
func (t Target) Validate() error {
	if strings.TrimSpace(t.Type) == "" || strings.TrimSpace(t.ID) == "" {
		return ErrInvalidInput
	}
	return nil
}

// MediaKind classifies a media item by its MIME type.
type MediaKind string

const (
	KindImage    MediaKind = "image"
	KindAudio    MediaKind = "audio"
	KindVideo    MediaKind = "video"
	KindDocument MediaKind = "document"
	KindOther    MediaKind = "other"
)

// Variant represents a derived asset (e.g. thumbnail, preview, webp) stored alongside a MediaItem.
type Variant struct {
	Name       string `json:"name"`
	StorageKey string `json:"storage_key"`
	MIMEType   string `json:"mime_type"`
	ByteSize   int64  `json:"byte_size"`
	Width      int    `json:"width,omitempty"`
	Height     int    `json:"height,omitempty"`
}

// MediaItem represents a stored media file and its associated metadata.
type MediaItem struct {
	ID           string            `json:"id"`
	TenantID     string            `json:"tenant_id"`
	Owner        Owner             `json:"owner"`
	Collection   string            `json:"collection,omitempty"`
	Filename     string            `json:"filename"`
	OriginalName string            `json:"original_name"`
	StorageKey   string            `json:"storage_key"`
	MIMEType     string            `json:"mime_type"`
	Kind         MediaKind         `json:"kind"`
	ByteSize     int64             `json:"byte_size"`
	SHA256       string            `json:"sha256"`
	Width        int               `json:"width,omitempty"`
	Height       int               `json:"height,omitempty"`
	DurationSec  int               `json:"duration_sec,omitempty"`
	Tags         []string          `json:"tags,omitempty"`
	Variants     []Variant         `json:"variants,omitempty"`
	Metadata     map[string]string `json:"metadata,omitempty"`
	UploadedBy   string            `json:"uploaded_by,omitempty"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
}

// TotalBytes returns the combined byte size of the primary file and all variants.
func (m MediaItem) TotalBytes() int64 {
	total := m.ByteSize
	for _, v := range m.Variants {
		total += v.ByteSize
	}
	return total
}

// Clone returns a defensive deep copy of the MediaItem.
func (m MediaItem) Clone() MediaItem {
	cp := m
	cp.Tags = slices.Clone(m.Tags)
	cp.Variants = slices.Clone(m.Variants)
	cp.Metadata = maps.Clone(m.Metadata)
	return cp
}

// UsageSummary aggregates storage usage for a given Owner within a tenant.
type UsageSummary struct {
	Owner        Owner               `json:"owner"`
	TotalBytes   int64               `json:"total_bytes"`
	FileCount    int64               `json:"file_count"`
	ByKind       map[MediaKind]int64 `json:"by_kind"`
	ByCollection map[string]int64    `json:"by_collection"`
}

// Filter defines query parameters for listing media items in a gallery.
type Filter struct {
	Owner      Owner     `json:"owner"`
	Collection string    `json:"collection,omitempty"`
	Kind       MediaKind `json:"kind,omitempty"`
	Tag        string    `json:"tag,omitempty"`
	Search     string    `json:"search,omitempty"`
	Target     Target    `json:"target"`
	Limit      int       `json:"limit,omitempty"`
	Offset     int       `json:"offset,omitempty"`
}

// UploadInput contains parameters for uploading or registering a media item.
type UploadInput struct {
	Owner       Owner
	Collection  string
	Filename    string
	MIMEType    string
	Content     io.Reader
	DurationSec int
	Tags        []string
	Metadata    map[string]string
	Targets     []Target
	UploadedBy  string
}

// AddVariantInput contains parameters for attaching a derived variant to an existing MediaItem.
type AddVariantInput struct {
	Name     string
	Filename string
	MIMEType string
	Content  io.Reader
	Width    int
	Height   int
}

// QuotaCheckerFunc validates whether owner may add addingBytes given currentBytes already used.
// Returning ErrStorageQuotaExceeded (or wrapping it) aborts the operation before writing to storage.
type QuotaCheckerFunc func(ctx context.Context, owner Owner, currentBytes, addingBytes int64) error
