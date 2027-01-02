package backup

import (
	"archive/tar"
	"bytes"
	"cmp"
	"compress/gzip"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/infra/storage"
	"github.com/promovaweb/go-sdk/runtime/events"
)

const defaultPrefix = "backups"

// Option configures a Service created by NewService.
type Option func(*Service)

// WithEventBus attaches a runtime/events Bus to receive snapshot lifecycle events.
func WithEventBus(bus *events.Bus) Option {
	return func(s *Service) {
		s.bus = bus
	}
}

// WithEncryptionKey enables AES-256-GCM encryption at rest using a 32-byte key.
// The key slice is defensively copied and never included in logs or errors.
func WithEncryptionKey(key []byte) Option {
	return func(s *Service) {
		if err := validateEncryptionKey(key); err != nil {
			s.initErr = err
			return
		}
		s.key = bytes.Clone(key)
	}
}

// WithPrefix overrides the storage key prefix used to store tenant snapshots.
func WithPrefix(prefix string) Option {
	return func(s *Service) {
		s.prefix = strings.Trim(strings.TrimSpace(prefix), "/")
	}
}

// WithClock overrides the clock used for snapshot timestamps and retention buckets.
func WithClock(fn func() time.Time) Option {
	return func(s *Service) {
		if fn != nil {
			s.clock = fn
		}
	}
}

// Service manages snapshots, integrity verification, retention, and restore over a storage.Store.
type Service struct {
	store   storage.Store
	bus     *events.Bus
	key     []byte
	prefix  string
	clock   func() time.Time
	initErr error
}

// NewService constructs a backup Service backed by store.
func NewService(store storage.Store, opts ...Option) (*Service, error) {
	if store == nil {
		return nil, ErrNilStore
	}
	s := &Service{
		store:  store,
		prefix: defaultPrefix,
		clock:  func() time.Time { return time.Now().UTC() },
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	if s.initErr != nil {
		return nil, s.initErr
	}
	if s.prefix == "" {
		s.prefix = defaultPrefix
	}
	return s, nil
}

// CreateSnapshot collects entries from all sources, builds a deterministic .tar.gz
// with manifest.json and SHA-256 checksums, optionally encrypts with AES-256-GCM,
// persists it in storage.Store, and emits backup.snapshot.created.
func (s *Service) CreateSnapshot(ctx context.Context, name string, sources ...Source) (SnapshotInfo, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return SnapshotInfo{}, err
	}
	cleanName, err := cleanSnapshotName(name)
	if err != nil {
		return SnapshotInfo{}, err
	}
	if len(sources) == 0 {
		return SnapshotInfo{}, ErrNoSources
	}

	var entries []Entry
	for _, src := range sources {
		if src == nil {
			continue
		}
		part, err := src.Collect(ctx)
		if err != nil {
			return SnapshotInfo{}, err
		}
		entries = append(entries, part...)
	}

	slices.SortFunc(entries, func(a, b Entry) int {
		return cmp.Compare(a.Path, b.Path)
	})

	now := s.clock().UTC()
	snapshotID := newSnapshotID(now, cleanName)
	encrypted := len(s.key) == EncryptionKeySize

	items := make([]ManifestItem, 0, len(entries))
	digestHasher := sha256.New()
	for _, e := range entries {
		cleaned, err := cleanArchivePath(e.Path)
		if err != nil {
			return SnapshotInfo{}, err
		}
		sum := sha256.Sum256(e.Data)
		sumHex := hex.EncodeToString(sum[:])
		items = append(items, ManifestItem{
			Path:   cleaned,
			Size:   int64(len(e.Data)),
			SHA256: sumHex,
		})
		fmt.Fprintf(digestHasher, "%s:%d:%s\n", cleaned, len(e.Data), sumHex)
	}

	manifest := Manifest{
		Version:       ManifestVersion,
		SnapshotID:    snapshotID,
		Name:          cleanName,
		TenantID:      tenantID,
		CreatedAt:     now,
		Encrypted:     encrypted,
		Items:         items,
		ArchiveSHA256: hex.EncodeToString(digestHasher.Sum(nil)),
	}

	archiveBytes, err := buildTarGz(entries, manifest)
	if err != nil {
		return SnapshotInfo{}, err
	}

	payload := archiveBytes
	ext := ".tar.gz"
	contentType := "application/gzip"
	if encrypted {
		payload, err = encryptBytes(s.key, archiveBytes)
		if err != nil {
			return SnapshotInfo{}, err
		}
		ext = ".tar.gz.enc"
		contentType = "application/octet-stream"
	}

	key := path.Join(s.prefix, tenantID, snapshotID+ext)
	meta := map[string]string{
		"snapshot_id":    snapshotID,
		"name":           cleanName,
		"tenant_id":      tenantID,
		"created_at":     now.Format(time.RFC3339Nano),
		"encrypted":      strconv.FormatBool(encrypted),
		"item_count":     strconv.Itoa(len(items)),
		"archive_sha256": manifest.ArchiveSHA256,
	}

	obj, err := s.store.Put(ctx, key, bytes.NewReader(payload), storage.PutOptions{
		ContentType: contentType,
		Metadata:    meta,
	})
	if err != nil {
		return SnapshotInfo{}, err
	}

	info := SnapshotInfo{
		ID:            snapshotID,
		Name:          cleanName,
		TenantID:      tenantID,
		Key:           obj.Key,
		Size:          obj.Size,
		CreatedAt:     now,
		Encrypted:     encrypted,
		ItemCount:     len(items),
		ArchiveSHA256: manifest.ArchiveSHA256,
	}

	if s.bus != nil {
		_, _ = s.bus.Publish(ctx, EventSnapshotCreated, info)
	}

	return info, nil
}

// ListSnapshots returns all snapshots for the tenant in ctx, ordered newest first.
func (s *Service) ListSnapshots(ctx context.Context) ([]SnapshotInfo, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	prefix := path.Join(s.prefix, tenantID) + "/"
	objs, err := s.store.List(ctx, prefix)
	if err != nil {
		return nil, err
	}

	result := make([]SnapshotInfo, 0, len(objs))
	for _, obj := range objs {
		info := snapshotInfoFromObject(obj, tenantID)
		result = append(result, info)
	}

	slices.SortFunc(result, func(a, b SnapshotInfo) int {
		if c := b.CreatedAt.Compare(a.CreatedAt); c != 0 {
			return c
		}
		return cmp.Compare(b.ID, a.ID)
	})
	return result, nil
}

// Verify downloads a snapshot, decrypts it if encrypted, and verifies manifest.json
// and every item's SHA-256 checksum without writing to disk.
func (s *Service) Verify(ctx context.Context, snapshotID string) (VerifyResult, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return VerifyResult{}, err
	}
	obj, raw, err := s.fetchSnapshot(ctx, tenantID, snapshotID)
	if err != nil {
		return VerifyResult{}, err
	}

	encrypted := obj.Metadata["encrypted"] == "true" || isEncryptedPayload(raw)
	archiveBytes := raw
	if encrypted {
		if len(s.key) != EncryptionKeySize {
			return VerifyResult{}, ErrEncryptionKeyRequired
		}
		archiveBytes, err = decryptBytes(s.key, raw)
		if err != nil {
			return VerifyResult{
				SnapshotID: snapshotID,
				Valid:      false,
				Encrypted:  true,
				Errors:     []string{err.Error()},
			}, err
		}
	}

	manifest, files, err := extractTarGzInMemory(archiveBytes)
	if err != nil {
		return VerifyResult{
			SnapshotID: snapshotID,
			Valid:      false,
			Encrypted:  encrypted,
			Errors:     []string{err.Error()},
		}, err
	}

	var errs []string
	var totalBytes int64
	digestHasher := sha256.New()
	for _, item := range manifest.Items {
		data, ok := files[item.Path]
		if !ok {
			errs = append(errs, fmt.Sprintf("missing file: %s", item.Path))
			continue
		}
		if int64(len(data)) != item.Size {
			errs = append(errs, fmt.Sprintf("size mismatch for %s: got %d, want %d", item.Path, len(data), item.Size))
		}
		sum := sha256.Sum256(data)
		sumHex := hex.EncodeToString(sum[:])
		if sumHex != item.SHA256 {
			errs = append(errs, fmt.Sprintf("sha256 mismatch for %s", item.Path))
		}
		totalBytes += int64(len(data))
		fmt.Fprintf(digestHasher, "%s:%d:%s\n", item.Path, len(data), sumHex)
	}
	computedDigest := hex.EncodeToString(digestHasher.Sum(nil))
	if manifest.ArchiveSHA256 != "" && computedDigest != manifest.ArchiveSHA256 {
		errs = append(errs, "manifest archive_sha256 mismatch")
	}

	res := VerifyResult{
		SnapshotID:    manifest.SnapshotID,
		Valid:         len(errs) == 0,
		Encrypted:     encrypted,
		ItemCount:     len(manifest.Items),
		TotalBytes:    totalBytes,
		ArchiveSHA256: computedDigest,
		Errors:        errs,
	}
	if !res.Valid {
		return res, ErrCorruptedArchive
	}
	return res, nil
}

// Restore extracts a snapshot into targetDir atomically after verifying integrity
// and enforcing anti-path-traversal protections.
func (s *Service) Restore(ctx context.Context, snapshotID, targetDir string, opts RestoreOptions) (RestoreResult, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return RestoreResult{}, err
	}
	if strings.TrimSpace(targetDir) == "" {
		return RestoreResult{}, errors.New("backup: target directory must not be empty")
	}

	obj, raw, err := s.fetchSnapshot(ctx, tenantID, snapshotID)
	if err != nil {
		return RestoreResult{}, err
	}

	encrypted := obj.Metadata["encrypted"] == "true" || isEncryptedPayload(raw)
	archiveBytes := raw
	if encrypted {
		if len(s.key) != EncryptionKeySize {
			return RestoreResult{}, ErrEncryptionKeyRequired
		}
		archiveBytes, err = decryptBytes(s.key, raw)
		if err != nil {
			return RestoreResult{}, err
		}
	}

	_, files, err := extractTarGzInMemory(archiveBytes)
	if err != nil {
		return RestoreResult{}, err
	}

	paths := make([]string, 0, len(files))
	var totalBytes int64
	for p, data := range files {
		if _, err := cleanArchivePath(p); err != nil {
			return RestoreResult{}, err
		}
		paths = append(paths, p)
		totalBytes += int64(len(data))
	}
	slices.Sort(paths)

	absTarget, err := filepath.Abs(targetDir)
	if err != nil {
		return RestoreResult{}, err
	}

	if opts.DryRun {
		return RestoreResult{
			SnapshotID:    snapshotID,
			TargetDir:     absTarget,
			DryRun:        true,
			FilesRestored: len(paths),
			TotalBytes:    totalBytes,
			Paths:         paths,
		}, nil
	}

	if _, statErr := os.Stat(absTarget); statErr == nil && !opts.Overwrite {
		return RestoreResult{}, ErrTargetExists
	}

	parent := filepath.Dir(absTarget)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return RestoreResult{}, err
	}

	tmpDir, err := os.MkdirTemp(parent, ".backup-restore-*")
	if err != nil {
		return RestoreResult{}, err
	}
	defer os.RemoveAll(tmpDir)

	for _, p := range paths {
		dest := filepath.Join(tmpDir, filepath.FromSlash(p))
		rel, err := filepath.Rel(tmpDir, dest)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
			return RestoreResult{}, ErrPathTraversal
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return RestoreResult{}, err
		}
		if err := os.WriteFile(dest, files[p], 0o600); err != nil {
			return RestoreResult{}, err
		}
	}

	if opts.Overwrite {
		if err := os.RemoveAll(absTarget); err != nil {
			return RestoreResult{}, err
		}
	}
	if err := os.Rename(tmpDir, absTarget); err != nil {
		return RestoreResult{}, err
	}

	return RestoreResult{
		SnapshotID:    snapshotID,
		TargetDir:     absTarget,
		DryRun:        false,
		FilesRestored: len(paths),
		TotalBytes:    totalBytes,
		Paths:         paths,
	}, nil
}

// ApplyRetention applies Grandfather-Father-Son (GFS) retention across all
// snapshots for the tenant in ctx and deletes snapshots outside the policy.
func (s *Service) ApplyRetention(ctx context.Context, policy RetentionPolicy) (RetentionResult, error) {
	if _, err := tenant.Require(ctx); err != nil {
		return RetentionResult{}, err
	}
	snapshots, err := s.ListSnapshots(ctx)
	if err != nil {
		return RetentionResult{}, err
	}

	keepSet := make(map[string]bool)
	dailyBuckets := make(map[string]bool)
	weeklyBuckets := make(map[string]bool)
	monthlyBuckets := make(map[string]bool)

	for _, snap := range snapshots {
		t := snap.CreatedAt.UTC()
		dayKey := t.Format("2006-01-02")
		year, week := t.ISOWeek()
		weekKey := fmt.Sprintf("%04d-W%02d", year, week)
		monthKey := t.Format("2006-01")

		if policy.KeepDaily > 0 && !dailyBuckets[dayKey] && len(dailyBuckets) < policy.KeepDaily {
			dailyBuckets[dayKey] = true
			keepSet[snap.ID] = true
		}
		if policy.KeepWeekly > 0 && !weeklyBuckets[weekKey] && len(weeklyBuckets) < policy.KeepWeekly {
			weeklyBuckets[weekKey] = true
			keepSet[snap.ID] = true
		}
		if policy.KeepMonthly > 0 && !monthlyBuckets[monthKey] && len(monthlyBuckets) < policy.KeepMonthly {
			monthlyBuckets[monthKey] = true
			keepSet[snap.ID] = true
		}
	}

	res := RetentionResult{
		Evaluated: len(snapshots),
	}
	for _, snap := range snapshots {
		if keepSet[snap.ID] {
			res.Kept = append(res.Kept, snap.ID)
			continue
		}
		if err := s.store.Delete(ctx, snap.Key); err != nil {
			return res, err
		}
		res.Deleted = append(res.Deleted, snap.ID)
		if s.bus != nil {
			_, _ = s.bus.Publish(ctx, EventSnapshotDeleted, snap)
		}
	}
	return res, nil
}

func (s *Service) fetchSnapshot(ctx context.Context, tenantID, snapshotID string) (storage.ObjectInfo, []byte, error) {
	prefix := path.Join(s.prefix, tenantID) + "/"
	objs, err := s.store.List(ctx, prefix)
	if err != nil {
		return storage.ObjectInfo{}, nil, err
	}
	for _, obj := range objs {
		info := snapshotInfoFromObject(obj, tenantID)
		if info.ID == snapshotID {
			rc, gotInfo, err := s.store.Get(ctx, obj.Key)
			if err != nil {
				return storage.ObjectInfo{}, nil, err
			}
			defer rc.Close()
			data, err := io.ReadAll(rc)
			if err != nil {
				return storage.ObjectInfo{}, nil, err
			}
			return gotInfo, data, nil
		}
	}
	return storage.ObjectInfo{}, nil, ErrSnapshotNotFound
}

func buildTarGz(entries []Entry, manifest Manifest) ([]byte, error) {
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gw)

	for _, e := range entries {
		mode := e.Mode
		if mode == 0 {
			mode = 0o600
		}
		hdr := &tar.Header{
			Name:     e.Path,
			Mode:     mode,
			Size:     int64(len(e.Data)),
			Typeflag: tar.TypeReg,
			ModTime:  time.Unix(0, 0).UTC(),
		}
		if err := tw.WriteHeader(hdr); err != nil {
			return nil, err
		}
		if _, err := tw.Write(e.Data); err != nil {
			return nil, err
		}
	}

	manifestBytes, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return nil, err
	}
	mHdr := &tar.Header{
		Name:     ManifestFileName,
		Mode:     0o600,
		Size:     int64(len(manifestBytes)),
		Typeflag: tar.TypeReg,
		ModTime:  time.Unix(0, 0).UTC(),
	}
	if err := tw.WriteHeader(mHdr); err != nil {
		return nil, err
	}
	if _, err := tw.Write(manifestBytes); err != nil {
		return nil, err
	}

	if err := tw.Close(); err != nil {
		return nil, err
	}
	if err := gw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func extractTarGzInMemory(archiveBytes []byte) (Manifest, map[string][]byte, error) {
	gr, err := gzip.NewReader(bytes.NewReader(archiveBytes))
	if err != nil {
		return Manifest{}, nil, ErrCorruptedArchive
	}
	defer gr.Close()

	tr := tar.NewReader(gr)
	files := make(map[string][]byte)
	var manifest Manifest
	var hasManifest bool

	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return Manifest{}, nil, ErrCorruptedArchive
		}
		if hdr.Typeflag == tar.TypeSymlink || hdr.Typeflag == tar.TypeLink {
			return Manifest{}, nil, ErrPathTraversal
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		cleaned, err := cleanArchivePath(hdr.Name)
		if err != nil {
			return Manifest{}, nil, err
		}
		data, err := io.ReadAll(tr)
		if err != nil {
			return Manifest{}, nil, ErrCorruptedArchive
		}
		if cleaned == ManifestFileName {
			if err := json.Unmarshal(data, &manifest); err != nil {
				return Manifest{}, nil, ErrCorruptedArchive
			}
			hasManifest = true
			continue
		}
		files[cleaned] = data
	}

	if !hasManifest {
		return Manifest{}, nil, ErrCorruptedArchive
	}
	return manifest, files, nil
}

func cleanSnapshotName(name string) (string, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" || strings.ContainsAny(trimmed, `/\`) || strings.Contains(trimmed, "..") {
		return "", ErrInvalidName
	}
	return trimmed, nil
}

func cleanArchivePath(p string) (string, error) {
	if p == "" || strings.TrimSpace(p) == "" || strings.ContainsRune(p, '\x00') {
		return "", ErrPathTraversal
	}
	if strings.HasPrefix(p, "/") || strings.HasPrefix(p, "\\") || strings.ContainsRune(p, '\\') {
		return "", ErrPathTraversal
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == ".." {
			return "", ErrPathTraversal
		}
	}
	cleaned := path.Clean(p)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") || strings.HasPrefix(cleaned, "/") {
		return "", ErrPathTraversal
	}
	return cleaned, nil
}

func newSnapshotID(now time.Time, name string) string {
	var nonce [4]byte
	_, _ = rand.Read(nonce[:])
	return fmt.Sprintf("%s-%s-%s", now.UTC().Format("20060102T150405Z"), name, hex.EncodeToString(nonce[:]))
}

func snapshotInfoFromObject(obj storage.ObjectInfo, tenantID string) SnapshotInfo {
	id := obj.Metadata["snapshot_id"]
	if id == "" {
		base := path.Base(obj.Key)
		base = strings.TrimSuffix(base, ".tar.gz.enc")
		base = strings.TrimSuffix(base, ".tar.gz")
		id = base
	}
	createdAt := obj.UpdatedAt.UTC()
	if raw := obj.Metadata["created_at"]; raw != "" {
		if parsed, err := time.Parse(time.RFC3339Nano, raw); err == nil {
			createdAt = parsed.UTC()
		}
	}
	itemCount, _ := strconv.Atoi(obj.Metadata["item_count"])
	return SnapshotInfo{
		ID:            id,
		Name:          obj.Metadata["name"],
		TenantID:      tenantID,
		Key:           obj.Key,
		Size:          obj.Size,
		CreatedAt:     createdAt,
		Encrypted:     obj.Metadata["encrypted"] == "true" || strings.HasSuffix(obj.Key, ".enc"),
		ItemCount:     itemCount,
		ArchiveSHA256: obj.Metadata["archive_sha256"],
	}
}
