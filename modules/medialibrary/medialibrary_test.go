package medialibrary_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"io/fs"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/infra/storage"
	"github.com/promovaweb/go-sdk/modules/medialibrary"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func makePNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: 10, G: 120, B: 220, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

type signingMemoryStore struct {
	*storage.MemoryStore
}

func (s *signingMemoryStore) SignedURL(ctx context.Context, key string, method string, ttl time.Duration) (string, error) {
	return fmt.Sprintf("https://signed.example/%s?method=%s&ttl=%d", key, method, int(ttl.Seconds())), nil
}

func TestUploadAndRegisterGenerated_MagicBytesSHA256AndDimensions(t *testing.T) {
	ctx := tenant.MustWithTenant(context.Background(), "tenant-a")
	ctx = identity.WithActor(ctx, identity.Actor{ID: "usr_42", Type: identity.TypeUser})

	bus := events.NewBus()
	defer bus.Close()
	sub, err := bus.Subscribe(ctx, "media.*")
	if err != nil {
		t.Fatalf("subscribe: %v", err)
	}
	defer sub.Close()

	blob := storage.NewMemoryStore()
	svc := medialibrary.NewService(medialibrary.NewMemoryStore(), blob, medialibrary.WithEventBus(bus))

	pngBytes := makePNG(t, 64, 32)
	sum := sha256.Sum256(pngBytes)
	wantSHA := hex.EncodeToString(sum[:])

	item, err := svc.Upload(ctx, medialibrary.UploadInput{
		Owner:      medialibrary.Owner{Kind: medialibrary.OwnerAccount, ID: "acc_1"},
		Collection: "banners",
		Filename:   "hero.bin", // wrong extension on purpose to verify magic bytes detection
		Content:    bytes.NewReader(pngBytes),
		Tags:       []string{"hero", "homepage", "hero"},
		Metadata:   map[string]string{"alt": "Hero Banner"},
	})
	if err != nil {
		t.Fatalf("Upload: %v", err)
	}

	if item.MIMEType != "image/png" {
		t.Fatalf("got MIME %q, want image/png", item.MIMEType)
	}
	if item.Kind != medialibrary.KindImage {
		t.Fatalf("got Kind %q, want image", item.Kind)
	}
	if item.SHA256 != wantSHA {
		t.Fatalf("got SHA256 %q, want %q", item.SHA256, wantSHA)
	}
	if item.Width != 64 || item.Height != 32 {
		t.Fatalf("got dimensions %dx%d, want 64x32", item.Width, item.Height)
	}
	if item.ByteSize != int64(len(pngBytes)) {
		t.Fatalf("got ByteSize %d, want %d", item.ByteSize, len(pngBytes))
	}
	if item.UploadedBy != "usr_42" {
		t.Fatalf("got UploadedBy %q, want usr_42", item.UploadedBy)
	}
	if len(item.Tags) != 2 {
		t.Fatalf("expected deduplicated tags, got %v", item.Tags)
	}

	// Open and verify content
	rc, opened, err := svc.Open(ctx, item.ID)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	gotBytes, err := io.ReadAll(rc)
	_ = rc.Close()
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	if !bytes.Equal(gotBytes, pngBytes) || opened.ID != item.ID {
		t.Fatalf("downloaded bytes mismatch")
	}

	// Verify event published
	select {
	case ev := <-sub.Events():
		if ev.Topic != medialibrary.TopicMediaUploaded {
			t.Fatalf("got topic %q, want %q", ev.Topic, medialibrary.TopicMediaUploaded)
		}
	case <-time.After(time.Second):
		t.Fatal("expected media.uploaded event")
	}

	// RegisterGenerated defaults collection to "generated" and metadata["source"] = "generated"
	genItem, err := svc.RegisterGenerated(ctx, medialibrary.UploadInput{
		Owner:    medialibrary.Owner{Kind: medialibrary.OwnerUser, ID: "usr_42"},
		Filename: "ai-cover.png",
		Content:  bytes.NewReader(pngBytes),
	})
	if err != nil {
		t.Fatalf("RegisterGenerated: %v", err)
	}
	if genItem.Collection != "generated" {
		t.Fatalf("got Collection %q, want generated", genItem.Collection)
	}
	if genItem.Metadata["source"] != "generated" {
		t.Fatalf("got Metadata[source]=%q, want generated", genItem.Metadata["source"])
	}
}

func TestOwnerIsolationAndUsage(t *testing.T) {
	ctx := tenant.MustWithTenant(context.Background(), "tenant-a")
	svc := medialibrary.NewService(medialibrary.NewMemoryStore(), storage.NewMemoryStore())

	accOwner := medialibrary.Owner{Kind: medialibrary.OwnerAccount, ID: "acc_1"}
	usrOwner := medialibrary.Owner{Kind: medialibrary.OwnerUser, ID: "usr_1"}

	pngBytes := makePNG(t, 16, 16)
	docBytes := []byte("%PDF-1.4 fake pdf content for testing")

	if _, err := svc.Upload(ctx, medialibrary.UploadInput{
		Owner:      accOwner,
		Collection: "branding",
		Filename:   "logo.png",
		Content:    bytes.NewReader(pngBytes),
	}); err != nil {
		t.Fatalf("upload 1: %v", err)
	}
	if _, err := svc.Upload(ctx, medialibrary.UploadInput{
		Owner:      accOwner,
		Collection: "contracts",
		Filename:   "contract.pdf",
		Content:    bytes.NewReader(docBytes),
	}); err != nil {
		t.Fatalf("upload 2: %v", err)
	}
	if _, err := svc.Upload(ctx, medialibrary.UploadInput{
		Owner:      usrOwner,
		Collection: "avatars",
		Filename:   "avatar.png",
		Content:    bytes.NewReader(pngBytes),
	}); err != nil {
		t.Fatalf("upload 3: %v", err)
	}

	accUsage, err := svc.GetUsage(ctx, accOwner)
	if err != nil {
		t.Fatalf("GetUsage account: %v", err)
	}
	if accUsage.FileCount != 2 {
		t.Fatalf("got account FileCount %d, want 2", accUsage.FileCount)
	}
	wantAccBytes := int64(len(pngBytes) + len(docBytes))
	if accUsage.TotalBytes != wantAccBytes {
		t.Fatalf("got account TotalBytes %d, want %d", accUsage.TotalBytes, wantAccBytes)
	}
	if accUsage.ByKind[medialibrary.KindImage] != int64(len(pngBytes)) {
		t.Fatalf("unexpected ByKind[image]: %d", accUsage.ByKind[medialibrary.KindImage])
	}
	if accUsage.ByKind[medialibrary.KindDocument] != int64(len(docBytes)) {
		t.Fatalf("unexpected ByKind[document]: %d", accUsage.ByKind[medialibrary.KindDocument])
	}
	if accUsage.ByCollection["branding"] != int64(len(pngBytes)) || accUsage.ByCollection["contracts"] != int64(len(docBytes)) {
		t.Fatalf("unexpected ByCollection: %+v", accUsage.ByCollection)
	}

	usrUsage, err := svc.GetUsage(ctx, usrOwner)
	if err != nil {
		t.Fatalf("GetUsage user: %v", err)
	}
	if usrUsage.FileCount != 1 || usrUsage.TotalBytes != int64(len(pngBytes)) {
		t.Fatalf("unexpected user usage: %+v", usrUsage)
	}
}

func TestQuotaChecker_BlocksBeforeStorageWriteAndFreesOnDelete(t *testing.T) {
	ctx := tenant.MustWithTenant(context.Background(), "tenant-a")
	bus := events.NewBus()
	defer bus.Close()
	sub, err := bus.Subscribe(ctx, medialibrary.TopicMediaQuotaExceeded)
	if err != nil {
		t.Fatalf("subscribe: %v", err)
	}
	defer sub.Close()

	blob := storage.NewMemoryStore()
	const maxQuota int64 = 100

	svc := medialibrary.NewService(
		medialibrary.NewMemoryStore(),
		blob,
		medialibrary.WithEventBus(bus),
		medialibrary.WithQuotaChecker(func(ctx context.Context, owner medialibrary.Owner, currentBytes, addingBytes int64) error {
			if currentBytes+addingBytes > maxQuota {
				return medialibrary.ErrStorageQuotaExceeded
			}
			return nil
		}),
	)

	owner := medialibrary.Owner{Kind: medialibrary.OwnerAccount, ID: "acc_quota"}
	item1, err := svc.Upload(ctx, medialibrary.UploadInput{
		Owner:    owner,
		Filename: "a.txt",
		Content:  bytes.NewReader(bytes.Repeat([]byte("a"), 60)),
	})
	if err != nil {
		t.Fatalf("upload 1: %v", err)
	}

	// Second upload (50 bytes) would exceed 100 bytes -> must fail BEFORE writing to bucket
	_, err = svc.Upload(ctx, medialibrary.UploadInput{
		Owner:    owner,
		Filename: "b.txt",
		Content:  bytes.NewReader(bytes.Repeat([]byte("b"), 50)),
	})
	if !errors.Is(err, medialibrary.ErrStorageQuotaExceeded) {
		t.Fatalf("expected ErrStorageQuotaExceeded, got %v", err)
	}

	// Ensure only 1 object exists in blob store
	objs, err := blob.List(ctx, "")
	if err != nil {
		t.Fatalf("blob.List: %v", err)
	}
	if len(objs) != 1 {
		t.Fatalf("expected 1 object in storage (quota must block before write), got %d", len(objs))
	}

	// Ensure media.quota.exceeded event was published
	select {
	case ev := <-sub.Events():
		if ev.Topic != medialibrary.TopicMediaQuotaExceeded {
			t.Fatalf("unexpected topic %q", ev.Topic)
		}
	case <-time.After(time.Second):
		t.Fatal("expected media.quota.exceeded event")
	}

	// Delete first item -> frees 60 bytes -> second upload must now succeed
	if err := svc.Delete(ctx, item1.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	usage, err := svc.GetUsage(ctx, owner)
	if err != nil {
		t.Fatalf("GetUsage: %v", err)
	}
	if usage.TotalBytes != 0 || usage.FileCount != 0 {
		t.Fatalf("expected 0 usage after delete, got %+v", usage)
	}

	if _, err := svc.Upload(ctx, medialibrary.UploadInput{
		Owner:    owner,
		Filename: "b.txt",
		Content:  bytes.NewReader(bytes.Repeat([]byte("b"), 50)),
	}); err != nil {
		t.Fatalf("upload after delete should succeed, got %v", err)
	}
}

func TestAttachDetachAndDeleteByTargetCascade(t *testing.T) {
	ctx := tenant.MustWithTenant(context.Background(), "tenant-a")
	blob := storage.NewMemoryStore()
	svc := medialibrary.NewService(medialibrary.NewMemoryStore(), blob)

	owner := medialibrary.Owner{Kind: medialibrary.OwnerAccount, ID: "acc_1"}
	targetPost1 := medialibrary.Target{Type: "post", ID: "post_1"}
	targetPost2 := medialibrary.Target{Type: "post", ID: "post_2"}

	exclusive, err := svc.Upload(ctx, medialibrary.UploadInput{
		Owner:    owner,
		Filename: "exclusive.txt",
		Content:  bytes.NewReader([]byte("exclusive content")),
		Targets:  []medialibrary.Target{targetPost1},
	})
	if err != nil {
		t.Fatalf("upload exclusive: %v", err)
	}

	shared, err := svc.Upload(ctx, medialibrary.UploadInput{
		Owner:    owner,
		Filename: "shared.txt",
		Content:  bytes.NewReader([]byte("shared content")),
		Targets:  []medialibrary.Target{targetPost1},
	})
	if err != nil {
		t.Fatalf("upload shared: %v", err)
	}
	if err := svc.Attach(ctx, shared.ID, targetPost2); err != nil {
		t.Fatalf("Attach: %v", err)
	}

	byPost1, err := svc.ListByTarget(ctx, targetPost1)
	if err != nil {
		t.Fatalf("ListByTarget: %v", err)
	}
	if len(byPost1) != 2 {
		t.Fatalf("expected 2 items attached to post_1, got %d", len(byPost1))
	}

	// DeleteByTarget(post_1): must delete exclusive from storage & metadata, but preserve shared!
	deletedIDs, err := svc.DeleteByTarget(ctx, targetPost1)
	if err != nil {
		t.Fatalf("DeleteByTarget: %v", err)
	}
	if len(deletedIDs) != 1 || deletedIDs[0] != exclusive.ID {
		t.Fatalf("expected only exclusive %q deleted, got %v", exclusive.ID, deletedIDs)
	}

	// Exclusive must be gone from metadata and storage
	if _, err := svc.Get(ctx, exclusive.ID); !errors.Is(err, medialibrary.ErrNotFound) {
		t.Fatalf("expected exclusive to be ErrNotFound, got %v", err)
	}
	if _, err := blob.Stat(ctx, exclusive.StorageKey); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("expected exclusive object removed from storage, got %v", err)
	}

	// Shared must still exist and remain attached to post_2
	if _, err := svc.Get(ctx, shared.ID); err != nil {
		t.Fatalf("shared item should still exist: %v", err)
	}
	byPost2, err := svc.ListByTarget(ctx, targetPost2)
	if err != nil || len(byPost2) != 1 || byPost2[0].ID != shared.ID {
		t.Fatalf("shared item should remain attached to post_2, got %v, err=%v", byPost2, err)
	}

	// Usage must reflect only shared
	usage, err := svc.GetUsage(ctx, owner)
	if err != nil {
		t.Fatalf("GetUsage: %v", err)
	}
	if usage.FileCount != 1 || usage.TotalBytes != shared.ByteSize {
		t.Fatalf("unexpected usage after cascade delete: %+v", usage)
	}

	// Detach from post_2
	if err := svc.Detach(ctx, shared.ID, targetPost2); err != nil {
		t.Fatalf("Detach: %v", err)
	}
	byPost2, _ = svc.ListByTarget(ctx, targetPost2)
	if len(byPost2) != 0 {
		t.Fatalf("expected 0 items after Detach, got %d", len(byPost2))
	}
}

func TestDuplicateAddVariantSignedURLRenameMoveAndListFilters(t *testing.T) {
	ctx := tenant.MustWithTenant(context.Background(), "tenant-a")
	signStore := &signingMemoryStore{MemoryStore: storage.NewMemoryStore()}
	bus := events.NewBus()
	defer bus.Close()
	sub, _ := bus.Subscribe(ctx, medialibrary.TopicMediaDuplicated)
	defer sub.Close()

	var quotaLimit int64 = 10000
	svc := medialibrary.NewService(
		medialibrary.NewMemoryStore(),
		signStore,
		medialibrary.WithEventBus(bus),
		medialibrary.WithMaxFileBytes(5000),
		medialibrary.WithQuotaChecker(func(ctx context.Context, owner medialibrary.Owner, currentBytes, addingBytes int64) error {
			if currentBytes+addingBytes > quotaLimit {
				return medialibrary.ErrStorageQuotaExceeded
			}
			return nil
		}),
	)

	owner := medialibrary.Owner{Kind: medialibrary.OwnerAccount, ID: "acc_1"}
	pngBytes := makePNG(t, 40, 20)
	thumbBytes := makePNG(t, 10, 5)

	item, err := svc.Upload(ctx, medialibrary.UploadInput{
		Owner:      owner,
		Collection: "gallery",
		Filename:   "photo.png",
		Content:    bytes.NewReader(pngBytes),
		Tags:       []string{"summer", "beach"},
	})
	if err != nil {
		t.Fatalf("Upload: %v", err)
	}

	// SignedURL
	url, err := svc.SignedURL(ctx, item.ID, "GET", 5*time.Minute)
	if err != nil {
		t.Fatalf("SignedURL: %v", err)
	}
	if !strings.Contains(url, item.StorageKey) || !strings.Contains(url, "ttl=300") {
		t.Fatalf("unexpected SignedURL: %q", url)
	}

	// AddVariant
	item, err = svc.AddVariant(ctx, item.ID, medialibrary.AddVariantInput{
		Name:    "thumb",
		Content: bytes.NewReader(thumbBytes),
	})
	if err != nil {
		t.Fatalf("AddVariant: %v", err)
	}
	if len(item.Variants) != 1 || item.Variants[0].Width != 10 || item.Variants[0].Height != 5 {
		t.Fatalf("unexpected variants: %+v", item.Variants)
	}

	usage, _ := svc.GetUsage(ctx, owner)
	if usage.TotalBytes != int64(len(pngBytes)+len(thumbBytes)) {
		t.Fatalf("expected usage to include variant bytes, got %d", usage.TotalBytes)
	}

	// Duplicate
	dup, err := svc.Duplicate(ctx, item.ID)
	if err != nil {
		t.Fatalf("Duplicate: %v", err)
	}
	if dup.ID == item.ID || dup.StorageKey == item.StorageKey || len(dup.Variants) != 1 {
		t.Fatalf("unexpected duplicate: %+v", dup)
	}
	select {
	case ev := <-sub.Events():
		if ev.Topic != medialibrary.TopicMediaDuplicated {
			t.Fatalf("unexpected topic %q", ev.Topic)
		}
	case <-time.After(time.Second):
		t.Fatal("expected media.duplicated event")
	}

	// Rename & MoveToCollection
	dup, err = svc.Rename(ctx, dup.ID, "vacation.png")
	if err != nil || dup.Filename != "vacation.png" {
		t.Fatalf("Rename failed: %+v, err=%v", dup, err)
	}
	dup, err = svc.MoveToCollection(ctx, dup.ID, "favorites")
	if err != nil || dup.Collection != "favorites" {
		t.Fatalf("MoveToCollection failed: %+v, err=%v", dup, err)
	}

	// List filters
	favs, err := svc.List(ctx, medialibrary.Filter{Collection: "favorites", Tag: "summer", Search: "vacat"})
	if err != nil || len(favs) != 1 || favs[0].ID != dup.ID {
		t.Fatalf("unexpected filtered list: %+v, err=%v", favs, err)
	}

	// SignedURL on non-Signer store returns ErrSignedURLNotSupported
	plainSvc := medialibrary.NewService(medialibrary.NewMemoryStore(), storage.NewMemoryStore())
	plainItem, _ := plainSvc.Upload(ctx, medialibrary.UploadInput{
		Owner:    owner,
		Filename: "plain.txt",
		Content:  strings.NewReader("hello"),
	})
	if _, err := plainSvc.SignedURL(ctx, plainItem.ID, "GET", time.Minute); !errors.Is(err, medialibrary.ErrSignedURLNotSupported) {
		t.Fatalf("expected ErrSignedURLNotSupported, got %v", err)
	}
}

func TestFailClosedMultiTenantIsolation(t *testing.T) {
	svc := medialibrary.NewService(medialibrary.NewMemoryStore(), storage.NewMemoryStore())
	owner := medialibrary.Owner{Kind: medialibrary.OwnerAccount, ID: "acc_1"}

	// Without tenant -> ErrMissingTenant
	if _, err := svc.Upload(context.Background(), medialibrary.UploadInput{
		Owner:    owner,
		Filename: "a.txt",
		Content:  strings.NewReader("data"),
	}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant, got %v", err)
	}

	ctxA := tenant.MustWithTenant(context.Background(), "tenant-a")
	ctxB := tenant.MustWithTenant(context.Background(), "tenant-b")

	itemA, err := svc.Upload(ctxA, medialibrary.UploadInput{
		Owner:    owner,
		Filename: "secret.txt",
		Content:  strings.NewReader("tenant A secret"),
	})
	if err != nil {
		t.Fatalf("Upload tenant A: %v", err)
	}

	// Tenant B cannot see or delete Tenant A's item
	if _, err := svc.Get(ctxB, itemA.ID); !errors.Is(err, medialibrary.ErrNotFound) {
		t.Fatalf("tenant B should not see tenant A item, got %v", err)
	}
	if err := svc.Delete(ctxB, itemA.ID); !errors.Is(err, medialibrary.ErrNotFound) {
		t.Fatalf("tenant B should not delete tenant A item, got %v", err)
	}
	listB, err := svc.List(ctxB, medialibrary.Filter{})
	if err != nil || len(listB) != 0 {
		t.Fatalf("tenant B list should be empty, got %v, err=%v", listB, err)
	}
}

func TestMigrationsFS(t *testing.T) {
	mfs := medialibrary.Migrations()
	data, err := fs.ReadFile(mfs, "0001_create_medialibrary_tables.sql")
	if err != nil {
		t.Fatalf("ReadFile migration: %v", err)
	}
	sqlText := string(data)
	if !strings.Contains(sqlText, "medialibrary_items") || !strings.Contains(sqlText, "medialibrary_targets") {
		t.Fatalf("migration SQL missing expected tables")
	}
}

func TestSQLStore_WithStubDriver(t *testing.T) {
	if _, err := medialibrary.NewSQLStore(nil); !errors.Is(err, medialibrary.ErrNilDB) {
		t.Fatalf("expected ErrNilDB, got %v", err)
	}

	drvName := "medialibrary_stub_driver"
	registerStubDriverOnce.Do(func() {
		sql.Register(drvName, &stubDriver{})
	})

	db, err := sql.Open(drvName, "")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer db.Close()

	store, err := medialibrary.NewSQLStore(db, medialibrary.WithPostgresPlaceholders())
	if err != nil {
		t.Fatalf("NewSQLStore: %v", err)
	}

	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	item := medialibrary.MediaItem{
		ID:           "med_sql_1",
		TenantID:     "tenant-sql",
		Owner:        medialibrary.Owner{Kind: medialibrary.OwnerAccount, ID: "acc_1"},
		Collection:   "docs",
		Filename:     "report.pdf",
		OriginalName: "report.pdf",
		StorageKey:   "tenant-sql/account/acc_1/med_sql_1/report.pdf",
		MIMEType:     "application/pdf",
		Kind:         medialibrary.KindDocument,
		ByteSize:     1234,
		SHA256:       "abc123",
		Tags:         []string{"q1"},
		Metadata:     map[string]string{"env": "test"},
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := store.SaveItem(ctx, item); err != nil {
		t.Fatalf("SaveItem: %v", err)
	}
	got, err := store.GetItem(ctx, "tenant-sql", "med_sql_1")
	if err != nil {
		t.Fatalf("GetItem: %v", err)
	}
	if got.ID != item.ID || got.ByteSize != 1234 {
		t.Fatalf("unexpected item from SQLStore: %+v", got)
	}

	target := medialibrary.Target{Type: "invoice", ID: "inv_1"}
	if err := store.AttachTarget(ctx, "tenant-sql", item.ID, target); err != nil {
		t.Fatalf("AttachTarget: %v", err)
	}
	count, err := store.CountTargets(ctx, "tenant-sql", item.ID)
	if err != nil || count != 1 {
		t.Fatalf("CountTargets: got %d, err=%v", count, err)
	}
	usage, err := store.GetUsage(ctx, "tenant-sql", item.Owner)
	if err != nil || usage.TotalBytes != 1234 || usage.FileCount != 1 {
		t.Fatalf("GetUsage: got %+v, err=%v", usage, err)
	}
	if err := store.DetachTarget(ctx, "tenant-sql", item.ID, target); err != nil {
		t.Fatalf("DetachTarget: %v", err)
	}
	if err := store.DeleteItem(ctx, "tenant-sql", item.ID); err != nil {
		t.Fatalf("DeleteItem: %v", err)
	}
}

func TestConcurrencyUnderRace(t *testing.T) {
	ctx := tenant.MustWithTenant(context.Background(), "tenant-race")
	svc := medialibrary.NewService(medialibrary.NewMemoryStore(), storage.NewMemoryStore())
	owner := medialibrary.Owner{Kind: medialibrary.OwnerAccount, ID: "acc_race"}
	target := medialibrary.Target{Type: "project", ID: "proj_1"}

	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			item, err := svc.Upload(ctx, medialibrary.UploadInput{
				Owner:    owner,
				Filename: fmt.Sprintf("file-%d.txt", idx),
				Content:  strings.NewReader(fmt.Sprintf("payload-%d", idx)),
				Targets:  []medialibrary.Target{target},
			})
			if err != nil {
				t.Errorf("Upload %d: %v", idx, err)
				return
			}
			_, _ = svc.Get(ctx, item.ID)
			_, _ = svc.GetUsage(ctx, owner)
			_, _ = svc.ListByTarget(ctx, target)
		}(i)
	}
	wg.Wait()

	deleted, err := svc.DeleteByTarget(ctx, target)
	if err != nil {
		t.Fatalf("DeleteByTarget: %v", err)
	}
	if len(deleted) != 16 {
		t.Fatalf("expected 16 deleted items, got %d", len(deleted))
	}
}

// --- Minimal offline database/sql/driver stub for SQLStore unit test ---

var registerStubDriverOnce sync.Once

type stubDriver struct{}

func (d *stubDriver) Open(name string) (driver.Conn, error) {
	return &stubConn{
		items:   make(map[string][]driver.Value),
		targets: make(map[string]struct{}),
	}, nil
}

type stubConn struct {
	mu      sync.Mutex
	items   map[string][]driver.Value
	targets map[string]struct{}
}

func (c *stubConn) Prepare(query string) (driver.Stmt, error) { return nil, errors.New("not used") }
func (c *stubConn) Close() error                              { return nil }
func (c *stubConn) Begin() (driver.Tx, error)                 { return nil, errors.New("not used") }

func (c *stubConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	q := strings.ToUpper(strings.TrimSpace(query))
	switch {
	case strings.HasPrefix(q, "UPDATE MEDIALIBRARY_ITEMS"):
		key := fmt.Sprintf("%v|%v", args[18].Value, args[19].Value)
		if _, ok := c.items[key]; !ok {
			return driver.RowsAffected(0), nil
		}
		return driver.RowsAffected(1), nil
	case strings.HasPrefix(q, "INSERT INTO MEDIALIBRARY_ITEMS"):
		key := fmt.Sprintf("%v|%v", args[1].Value, args[0].Value)
		row := make([]driver.Value, len(args))
		for i, a := range args {
			row[i] = a.Value
		}
		c.items[key] = row
		return driver.RowsAffected(1), nil
	case strings.HasPrefix(q, "INSERT INTO MEDIALIBRARY_TARGETS"):
		tkey := fmt.Sprintf("%v|%v|%v|%v", args[0].Value, args[1].Value, args[2].Value, args[3].Value)
		c.targets[tkey] = struct{}{}
		return driver.RowsAffected(1), nil
	case strings.HasPrefix(q, "DELETE FROM MEDIALIBRARY_TARGETS"):
		if len(args) == 4 {
			tkey := fmt.Sprintf("%v|%v|%v|%v", args[0].Value, args[1].Value, args[2].Value, args[3].Value)
			delete(c.targets, tkey)
		} else {
			prefix := fmt.Sprintf("%v|%v|", args[0].Value, args[1].Value)
			for k := range c.targets {
				if strings.HasPrefix(k, prefix) {
					delete(c.targets, k)
				}
			}
		}
		return driver.RowsAffected(1), nil
	case strings.HasPrefix(q, "DELETE FROM MEDIALIBRARY_ITEMS"):
		key := fmt.Sprintf("%v|%v", args[0].Value, args[1].Value)
		if _, ok := c.items[key]; !ok {
			return driver.RowsAffected(0), nil
		}
		delete(c.items, key)
		return driver.RowsAffected(1), nil
	}
	return driver.RowsAffected(0), nil
}

func (c *stubConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	q := strings.ToUpper(strings.TrimSpace(query))
	switch {
	case strings.Contains(q, "SELECT COUNT(1) FROM MEDIALIBRARY_TARGETS"):
		var count int64
		if len(args) == 4 {
			tkey := fmt.Sprintf("%v|%v|%v|%v", args[0].Value, args[1].Value, args[2].Value, args[3].Value)
			if _, ok := c.targets[tkey]; ok {
				count = 1
			}
		} else {
			prefix := fmt.Sprintf("%v|%v|", args[0].Value, args[1].Value)
			for k := range c.targets {
				if strings.HasPrefix(k, prefix) {
					count++
				}
			}
		}
		return &stubRows{cols: []string{"count"}, data: [][]driver.Value{{count}}}, nil
	case strings.Contains(q, "FROM MEDIALIBRARY_ITEMS") && strings.Contains(q, "AND ID ="):
		key := fmt.Sprintf("%v|%v", args[0].Value, args[1].Value)
		row, ok := c.items[key]
		if !ok {
			return &stubRows{cols: itemCols}, nil
		}
		return &stubRows{cols: itemCols, data: [][]driver.Value{row}}, nil
	case strings.Contains(q, "FROM MEDIALIBRARY_ITEMS"):
		var rows [][]driver.Value
		for _, r := range c.items {
			rows = append(rows, r)
		}
		return &stubRows{cols: itemCols, data: rows}, nil
	}
	return &stubRows{cols: []string{"col"}}, nil
}

var itemCols = []string{
	"id", "tenant_id", "owner_kind", "owner_id", "collection", "filename", "original_name",
	"storage_key", "mime_type", "kind", "byte_size", "sha256", "width", "height", "duration_sec",
	"tags_json", "variants_json", "metadata_json", "uploaded_by", "created_at", "updated_at",
}

type stubRows struct {
	cols []string
	data [][]driver.Value
	idx  int
}

func (r *stubRows) Columns() []string { return r.cols }
func (r *stubRows) Close() error      { return nil }
func (r *stubRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.data) {
		return io.EOF
	}
	copy(dest, r.data[r.idx])
	r.idx++
	return nil
}
