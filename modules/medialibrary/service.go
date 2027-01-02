package medialibrary

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"maps"
	"mime"
	"net/http"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/infra/storage"
	"github.com/promovaweb/go-sdk/runtime/events"
)

// Option configures a Service created with NewService.
type Option func(*Service)

// WithEventBus attaches an events.Bus for publishing medialibrary domain events.
func WithEventBus(bus *events.Bus) Option {
	return func(s *Service) {
		s.bus = bus
	}
}

// WithQuotaChecker configures a quota validation callback invoked before writing to storage.
func WithQuotaChecker(fn QuotaCheckerFunc) Option {
	return func(s *Service) {
		s.quotaChecker = fn
	}
}

// WithMaxFileBytes sets the maximum permitted size in bytes for a single uploaded file or variant.
func WithMaxFileBytes(maxBytes int64) Option {
	return func(s *Service) {
		if maxBytes > 0 {
			s.maxFileBytes = maxBytes
		}
	}
}

// WithClock overrides the clock used for timestamps.
func WithClock(fn func() time.Time) Option {
	return func(s *Service) {
		if fn != nil {
			s.clock = fn
		}
	}
}

// WithIDGenerator overrides the ID generator used for new media items.
func WithIDGenerator(fn func() string) Option {
	return func(s *Service) {
		if fn != nil {
			s.idGen = fn
		}
	}
}

// Service orchestrates fail-closed multi-tenant media uploads, variants, target
// associations, cascade deletes, signed URLs, and storage quota enforcement.
type Service struct {
	store        Store
	blobStore    storage.Store
	bus          *events.Bus
	quotaChecker QuotaCheckerFunc
	maxFileBytes int64
	clock        func() time.Time
	idGen        func() string
}

// NewService creates a new medialibrary Service backed by store (metadata) and
// blobStore (infra/storage.Store).
func NewService(store Store, blobStore storage.Store, opts ...Option) *Service {
	if store == nil {
		store = NewMemoryStore()
	}
	if blobStore == nil {
		blobStore = storage.NewMemoryStore()
	}
	s := &Service{
		store:     store,
		blobStore: blobStore,
		clock:     func() time.Time { return time.Now().UTC() },
		idGen:     defaultIDGenerator,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

// Upload stores a new media item in infra/storage and persists its metadata.
// It detects MIME type from magic bytes, computes SHA-256, extracts image dimensions
// when applicable, enforces max file size and storage quota before writing to storage,
// and publishes media.uploaded.
func (s *Service) Upload(ctx context.Context, input UploadInput) (MediaItem, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return MediaItem{}, err
	}
	return s.upload(ctx, tenantID, input)
}

// RegisterGenerated registers a programmatically or AI-generated media asset using the
// same validation, quota, and storage pipeline as Upload, defaulting Collection to
// "generated" and marking Metadata["source"] = "generated" when absent.
func (s *Service) RegisterGenerated(ctx context.Context, input UploadInput) (MediaItem, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return MediaItem{}, err
	}
	if strings.TrimSpace(input.Collection) == "" {
		input.Collection = "generated"
	}
	meta := maps.Clone(input.Metadata)
	if meta == nil {
		meta = make(map[string]string)
	}
	if _, ok := meta["source"]; !ok {
		meta["source"] = "generated"
	}
	input.Metadata = meta
	return s.upload(ctx, tenantID, input)
}

func (s *Service) upload(ctx context.Context, tenantID string, input UploadInput) (MediaItem, error) {
	if err := input.Owner.Validate(); err != nil {
		return MediaItem{}, err
	}
	filename := sanitizeFilename(input.Filename)
	if filename == "" || input.Content == nil {
		return MediaItem{}, ErrInvalidInput
	}
	for _, t := range input.Targets {
		if err := t.Validate(); err != nil {
			return MediaItem{}, err
		}
	}

	data, err := s.readPayload(input.Content)
	if err != nil {
		return MediaItem{}, err
	}
	size := int64(len(data))

	if err := s.checkQuota(ctx, tenantID, input.Owner, size); err != nil {
		return MediaItem{}, err
	}

	mimeType := detectMIME(data, filename, input.MIMEType)
	kind := classifyKind(mimeType)
	sum := sha256.Sum256(data)
	checksum := hex.EncodeToString(sum[:])

	var width, height int
	if kind == KindImage {
		if cfg, _, decErr := image.DecodeConfig(bytes.NewReader(data)); decErr == nil {
			width = cfg.Width
			height = cfg.Height
		}
	}

	id := s.idGen()
	storageKey := buildStorageKey(tenantID, input.Owner, id, filename)
	if _, err := s.blobStore.Put(ctx, storageKey, bytes.NewReader(data), storage.PutOptions{
		ContentType: mimeType,
		Metadata: map[string]string{
			"tenant_id":  tenantID,
			"media_id":   id,
			"owner_kind": string(input.Owner.Kind),
			"owner_id":   input.Owner.ID,
		},
	}); err != nil {
		return MediaItem{}, err
	}

	uploadedBy := strings.TrimSpace(input.UploadedBy)
	if uploadedBy == "" {
		if actor, ok := identity.FromContext(ctx); ok && actor.IsAuthenticated() {
			uploadedBy = actor.ID
		}
	}

	now := s.clock()
	item := MediaItem{
		ID:           id,
		TenantID:     tenantID,
		Owner:        input.Owner,
		Collection:   strings.TrimSpace(input.Collection),
		Filename:     filename,
		OriginalName: strings.TrimSpace(input.Filename),
		StorageKey:   storageKey,
		MIMEType:     mimeType,
		Kind:         kind,
		ByteSize:     size,
		SHA256:       checksum,
		Width:        width,
		Height:       height,
		DurationSec:  input.DurationSec,
		Tags:         normalizeTags(input.Tags),
		Metadata:     maps.Clone(input.Metadata),
		UploadedBy:   uploadedBy,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.store.SaveItem(ctx, item); err != nil {
		_ = s.blobStore.Delete(ctx, storageKey)
		return MediaItem{}, err
	}

	for _, t := range input.Targets {
		if err := s.store.AttachTarget(ctx, tenantID, item.ID, t); err != nil {
			return MediaItem{}, err
		}
	}

	s.publish(ctx, TopicMediaUploaded, item)
	return item.Clone(), nil
}

// Get retrieves a media item by ID within the current tenant.
func (s *Service) Get(ctx context.Context, id string) (MediaItem, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return MediaItem{}, err
	}
	if strings.TrimSpace(id) == "" {
		return MediaItem{}, ErrInvalidInput
	}
	return s.store.GetItem(ctx, tenantID, id)
}

// Open opens the stored media file for reading from infra/storage.
func (s *Service) Open(ctx context.Context, id string) (io.ReadCloser, MediaItem, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, MediaItem{}, err
	}
	item, err := s.store.GetItem(ctx, tenantID, id)
	if err != nil {
		return nil, MediaItem{}, err
	}
	rc, _, err := s.blobStore.Get(ctx, item.StorageKey)
	if err != nil {
		return nil, MediaItem{}, err
	}
	return rc, item, nil
}

// SignedURL generates a pre-signed URL for the media item when the underlying
// infra/storage.Store implements storage.Signer.
func (s *Service) SignedURL(ctx context.Context, id, method string, ttl time.Duration) (string, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return "", err
	}
	item, err := s.store.GetItem(ctx, tenantID, id)
	if err != nil {
		return "", err
	}
	signer, ok := s.blobStore.(storage.Signer)
	if !ok {
		return "", ErrSignedURLNotSupported
	}
	if strings.TrimSpace(method) == "" {
		method = http.MethodGet
	}
	return signer.SignedURL(ctx, item.StorageKey, method, ttl)
}

// List returns paginated media items matching filter within the current tenant.
func (s *Service) List(ctx context.Context, filter Filter) ([]MediaItem, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	return s.store.ListItems(ctx, tenantID, filter)
}

// Rename updates the display filename of an existing media item.
func (s *Service) Rename(ctx context.Context, id, newFilename string) (MediaItem, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return MediaItem{}, err
	}
	clean := sanitizeFilename(newFilename)
	if clean == "" {
		return MediaItem{}, ErrInvalidInput
	}
	item, err := s.store.GetItem(ctx, tenantID, id)
	if err != nil {
		return MediaItem{}, err
	}
	item.Filename = clean
	item.UpdatedAt = s.clock()
	if err := s.store.SaveItem(ctx, item); err != nil {
		return MediaItem{}, err
	}
	return item.Clone(), nil
}

// MoveToCollection moves an existing media item to another collection.
func (s *Service) MoveToCollection(ctx context.Context, id, collection string) (MediaItem, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return MediaItem{}, err
	}
	item, err := s.store.GetItem(ctx, tenantID, id)
	if err != nil {
		return MediaItem{}, err
	}
	item.Collection = strings.TrimSpace(collection)
	item.UpdatedAt = s.clock()
	if err := s.store.SaveItem(ctx, item); err != nil {
		return MediaItem{}, err
	}
	return item.Clone(), nil
}

// Duplicate clones an existing media item (including its storage object and variants),
// validates storage quota before writing, and publishes media.duplicated.
func (s *Service) Duplicate(ctx context.Context, id string) (MediaItem, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return MediaItem{}, err
	}
	orig, err := s.store.GetItem(ctx, tenantID, id)
	if err != nil {
		return MediaItem{}, err
	}

	addingBytes := orig.TotalBytes()
	if err := s.checkQuota(ctx, tenantID, orig.Owner, addingBytes); err != nil {
		return MediaItem{}, err
	}

	rc, _, err := s.blobStore.Get(ctx, orig.StorageKey)
	if err != nil {
		return MediaItem{}, err
	}
	primaryData, err := io.ReadAll(rc)
	_ = rc.Close()
	if err != nil {
		return MediaItem{}, err
	}

	newID := s.idGen()
	newKey := buildStorageKey(tenantID, orig.Owner, newID, orig.Filename)
	if _, err := s.blobStore.Put(ctx, newKey, bytes.NewReader(primaryData), storage.PutOptions{
		ContentType: orig.MIMEType,
	}); err != nil {
		return MediaItem{}, err
	}

	writtenKeys := []string{newKey}
	newVariants := make([]Variant, 0, len(orig.Variants))
	for _, v := range orig.Variants {
		vrc, _, verr := s.blobStore.Get(ctx, v.StorageKey)
		if verr != nil {
			s.cleanupKeys(ctx, writtenKeys)
			return MediaItem{}, verr
		}
		vdata, rerr := io.ReadAll(vrc)
		_ = vrc.Close()
		if rerr != nil {
			s.cleanupKeys(ctx, writtenKeys)
			return MediaItem{}, rerr
		}
		vKey := buildVariantKey(tenantID, orig.Owner, newID, v.Name, path.Base(v.StorageKey))
		if _, perr := s.blobStore.Put(ctx, vKey, bytes.NewReader(vdata), storage.PutOptions{
			ContentType: v.MIMEType,
		}); perr != nil {
			s.cleanupKeys(ctx, writtenKeys)
			return MediaItem{}, perr
		}
		writtenKeys = append(writtenKeys, vKey)
		vCopy := v
		vCopy.StorageKey = vKey
		newVariants = append(newVariants, vCopy)
	}

	now := s.clock()
	dup := orig.Clone()
	dup.ID = newID
	dup.StorageKey = newKey
	dup.Variants = newVariants
	dup.CreatedAt = now
	dup.UpdatedAt = now

	if err := s.store.SaveItem(ctx, dup); err != nil {
		s.cleanupKeys(ctx, writtenKeys)
		return MediaItem{}, err
	}

	s.publish(ctx, TopicMediaDuplicated, dup)
	return dup.Clone(), nil
}

// AddVariant stores a derived variant for an existing media item, validates storage
// quota before writing, and accounts for the variant's byte size in usage totals.
func (s *Service) AddVariant(ctx context.Context, mediaID string, input AddVariantInput) (MediaItem, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return MediaItem{}, err
	}
	name := sanitizeFilename(input.Name)
	if name == "" || input.Content == nil {
		return MediaItem{}, ErrInvalidInput
	}

	item, err := s.store.GetItem(ctx, tenantID, mediaID)
	if err != nil {
		return MediaItem{}, err
	}

	data, err := s.readPayload(input.Content)
	if err != nil {
		return MediaItem{}, err
	}
	size := int64(len(data))

	var oldKey string
	var oldSize int64
	replaceIdx := -1
	for i, v := range item.Variants {
		if v.Name == name {
			replaceIdx = i
			oldKey = v.StorageKey
			oldSize = v.ByteSize
			break
		}
	}

	delta := size - oldSize
	if delta > 0 {
		if err := s.checkQuota(ctx, tenantID, item.Owner, delta); err != nil {
			return MediaItem{}, err
		}
	}

	filename := sanitizeFilename(input.Filename)
	if filename == "" {
		filename = name + filepath.Ext(item.Filename)
	}
	mimeType := detectMIME(data, filename, input.MIMEType)
	width, height := input.Width, input.Height
	if (width == 0 || height == 0) && classifyKind(mimeType) == KindImage {
		if cfg, _, decErr := image.DecodeConfig(bytes.NewReader(data)); decErr == nil {
			width = cfg.Width
			height = cfg.Height
		}
	}

	variantKey := buildVariantKey(tenantID, item.Owner, item.ID, name, filename)
	if _, err := s.blobStore.Put(ctx, variantKey, bytes.NewReader(data), storage.PutOptions{
		ContentType: mimeType,
	}); err != nil {
		return MediaItem{}, err
	}

	variant := Variant{
		Name:       name,
		StorageKey: variantKey,
		MIMEType:   mimeType,
		ByteSize:   size,
		Width:      width,
		Height:     height,
	}

	if replaceIdx >= 0 {
		item.Variants[replaceIdx] = variant
	} else {
		item.Variants = append(item.Variants, variant)
	}
	item.UpdatedAt = s.clock()

	if err := s.store.SaveItem(ctx, item); err != nil {
		_ = s.blobStore.Delete(ctx, variantKey)
		return MediaItem{}, err
	}
	if oldKey != "" && oldKey != variantKey {
		_ = s.blobStore.Delete(ctx, oldKey)
	}
	return item.Clone(), nil
}

// Attach associates a media item with a domain Target.
func (s *Service) Attach(ctx context.Context, mediaID string, target Target) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	if strings.TrimSpace(mediaID) == "" {
		return ErrInvalidInput
	}
	if err := target.Validate(); err != nil {
		return err
	}
	return s.store.AttachTarget(ctx, tenantID, mediaID, target)
}

// Detach removes the association between a media item and a domain Target.
func (s *Service) Detach(ctx context.Context, mediaID string, target Target) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	if strings.TrimSpace(mediaID) == "" {
		return ErrInvalidInput
	}
	if err := target.Validate(); err != nil {
		return err
	}
	return s.store.DetachTarget(ctx, tenantID, mediaID, target)
}

// ListByTarget returns all media items attached to target within the current tenant.
func (s *Service) ListByTarget(ctx context.Context, target Target) ([]MediaItem, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	if err := target.Validate(); err != nil {
		return nil, err
	}
	return s.store.ListByTarget(ctx, tenantID, target)
}

// Delete removes a media item, its primary object, and all of its variants from
// storage and metadata, freeing the owner's storage quota and publishing media.deleted.
func (s *Service) Delete(ctx context.Context, mediaID string) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	item, err := s.store.GetItem(ctx, tenantID, mediaID)
	if err != nil {
		return err
	}
	return s.deleteItem(ctx, tenantID, item)
}

// DeleteByTarget detaches all media items associated with target and cascade-deletes
// (from storage and metadata, freeing quota) every item that has no remaining target
// associations. Items still attached to other targets are preserved.
// It returns the IDs of the media items that were deleted.
func (s *Service) DeleteByTarget(ctx context.Context, target Target) ([]string, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	if err := target.Validate(); err != nil {
		return nil, err
	}

	items, err := s.store.ListByTarget(ctx, tenantID, target)
	if err != nil {
		return nil, err
	}

	deletedIDs := make([]string, 0)
	for _, item := range items {
		if err := s.store.DetachTarget(ctx, tenantID, item.ID, target); err != nil {
			return deletedIDs, err
		}
		remaining, err := s.store.CountTargets(ctx, tenantID, item.ID)
		if err != nil {
			return deletedIDs, err
		}
		if remaining == 0 {
			if err := s.deleteItem(ctx, tenantID, item); err != nil {
				return deletedIDs, err
			}
			deletedIDs = append(deletedIDs, item.ID)
		}
	}
	return deletedIDs, nil
}

// GetUsage returns aggregated storage usage for owner within the current tenant.
func (s *Service) GetUsage(ctx context.Context, owner Owner) (UsageSummary, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return UsageSummary{}, err
	}
	if err := owner.Validate(); err != nil {
		return UsageSummary{}, err
	}
	return s.store.GetUsage(ctx, tenantID, owner)
}

func (s *Service) deleteItem(ctx context.Context, tenantID string, item MediaItem) error {
	if err := s.blobStore.Delete(ctx, item.StorageKey); err != nil && !errors.Is(err, storage.ErrNotFound) {
		return err
	}
	for _, v := range item.Variants {
		if err := s.blobStore.Delete(ctx, v.StorageKey); err != nil && !errors.Is(err, storage.ErrNotFound) {
			return err
		}
	}
	if err := s.store.DeleteItem(ctx, tenantID, item.ID); err != nil {
		return err
	}
	s.publish(ctx, TopicMediaDeleted, item)
	return nil
}

func (s *Service) checkQuota(ctx context.Context, tenantID string, owner Owner, addingBytes int64) error {
	if s.quotaChecker == nil {
		return nil
	}
	usage, err := s.store.GetUsage(ctx, tenantID, owner)
	if err != nil {
		return err
	}
	if err := s.quotaChecker(ctx, owner, usage.TotalBytes, addingBytes); err != nil {
		if errors.Is(err, ErrStorageQuotaExceeded) {
			s.publish(ctx, TopicMediaQuotaExceeded, map[string]any{
				"owner":         owner,
				"current_bytes": usage.TotalBytes,
				"adding_bytes":  addingBytes,
			})
		}
		return err
	}
	return nil
}

func (s *Service) readPayload(r io.Reader) ([]byte, error) {
	if s.maxFileBytes > 0 {
		limited := io.LimitReader(r, s.maxFileBytes+1)
		data, err := io.ReadAll(limited)
		if err != nil {
			return nil, err
		}
		if int64(len(data)) > s.maxFileBytes {
			return nil, ErrFileTooLarge
		}
		return data, nil
	}
	return io.ReadAll(r)
}

func (s *Service) cleanupKeys(ctx context.Context, keys []string) {
	for _, k := range keys {
		_ = s.blobStore.Delete(ctx, k)
	}
}

func (s *Service) publish(ctx context.Context, topic string, payload any) {
	if s.bus == nil {
		return
	}
	_, _ = s.bus.Publish(ctx, topic, payload)
}

func defaultIDGenerator() string {
	var buf [12]byte
	_, _ = rand.Read(buf[:])
	return "med_" + hex.EncodeToString(buf[:])
}

func buildStorageKey(tenantID string, owner Owner, mediaID, filename string) string {
	return path.Join(tenantID, string(owner.Kind), owner.ID, mediaID, filename)
}

func buildVariantKey(tenantID string, owner Owner, mediaID, variantName, filename string) string {
	return path.Join(tenantID, string(owner.Kind), owner.ID, mediaID, "variants", variantName+"-"+filename)
}

func sanitizeFilename(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	name = strings.ReplaceAll(name, "\\", "/")
	name = path.Base(name)
	if name == "." || name == "/" || name == ".." {
		return ""
	}
	return name
}

func detectMIME(data []byte, filename, declared string) string {
	detected := ""
	if len(data) > 0 {
		detected = http.DetectContentType(data)
		if idx := strings.Index(detected, ";"); idx >= 0 {
			detected = strings.TrimSpace(detected[:idx])
		}
	}

	if detected != "" && detected != "application/octet-stream" && detected != "text/plain" {
		return detected
	}
	if strings.TrimSpace(declared) != "" {
		return strings.TrimSpace(declared)
	}
	if ext := filepath.Ext(filename); ext != "" {
		if byExt := mime.TypeByExtension(ext); byExt != "" {
			if idx := strings.Index(byExt, ";"); idx >= 0 {
				byExt = strings.TrimSpace(byExt[:idx])
			}
			return byExt
		}
	}
	if detected != "" {
		return detected
	}
	return "application/octet-stream"
}

func classifyKind(mimeType string) MediaKind {
	mt := strings.ToLower(strings.TrimSpace(mimeType))
	switch {
	case strings.HasPrefix(mt, "image/"):
		return KindImage
	case strings.HasPrefix(mt, "audio/"):
		return KindAudio
	case strings.HasPrefix(mt, "video/"):
		return KindVideo
	case mt == "application/pdf",
		strings.HasPrefix(mt, "text/"),
		strings.Contains(mt, "document"),
		strings.Contains(mt, "spreadsheet"),
		strings.Contains(mt, "presentation"),
		mt == "application/msword",
		mt == "application/vnd.ms-excel":
		return KindDocument
	default:
		return KindOther
	}
}

func normalizeTags(tags []string) []string {
	if len(tags) == 0 {
		return nil
	}
	out := make([]string, 0, len(tags))
	for _, t := range tags {
		t = strings.TrimSpace(t)
		if t == "" || slices.Contains(out, t) {
			continue
		}
		out = append(out, t)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
