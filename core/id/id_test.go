package id_test

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/core/id"
)

func TestULIDMonotonicSameMillisecond(t *testing.T) {
	gen := id.NewGenerator(rand.Reader)
	fixed := time.Date(2027, 1, 2, 12, 0, 0, 123_000_000, time.UTC)

	const n = 2000
	var prev id.ULID
	for i := 0; i < n; i++ {
		u, err := gen.NewULIDAt(fixed)
		if err != nil {
			t.Fatalf("NewULIDAt(%d): %v", i, err)
		}
		if i > 0 {
			if u.Compare(prev) <= 0 {
				t.Fatalf("expected strictly increasing ULID at %d: prev=%s curr=%s", i, prev, u)
			}
			if u.String() <= prev.String() {
				t.Fatalf("expected lexicographically increasing string at %d: prev=%s curr=%s", i, prev, u)
			}
		}
		if got := u.Time(); !got.Equal(fixed) {
			t.Fatalf("Time() = %v, want %v", got, fixed)
		}
		prev = u
	}
}

func TestULIDConcurrentUniqueness(t *testing.T) {
	const goroutines = 16
	const perGoroutine = 250
	var (
		wg  sync.WaitGroup
		mu  sync.Mutex
		all = make(map[string]struct{}, goroutines*perGoroutine)
	)
	wg.Add(goroutines)
	for g := 0; g < goroutines; g++ {
		go func() {
			defer wg.Done()
			local := make([]string, 0, perGoroutine)
			for i := 0; i < perGoroutine; i++ {
				u, err := id.NewULID()
				if err != nil {
					t.Errorf("NewULID: %v", err)
					return
				}
				local = append(local, u.String())
			}
			mu.Lock()
			for _, s := range local {
				if _, dup := all[s]; dup {
					t.Errorf("duplicate ULID generated: %s", s)
				}
				all[s] = struct{}{}
			}
			mu.Unlock()
		}()
	}
	wg.Wait()
}

func TestULIDParseAliasesAndErrors(t *testing.T) {
	u := id.MustNewULID()
	s := u.String()
	parsed, err := id.ParseULID(strings.ToLower(s))
	if err != nil {
		t.Fatalf("ParseULID lowercase: %v", err)
	}
	if parsed != u {
		t.Fatalf("parsed mismatch: got %s, want %s", parsed, u)
	}

	// Crockford aliases: I/L -> 1, O -> 0
	aliased := "01ARZ3NDEKTSV4RRFFQ69G5FAV"
	a1, err := id.ParseULID(aliased)
	if err != nil {
		t.Fatalf("ParseULID canonical: %v", err)
	}
	replaced := "OIARZ3NDEKTSV4RRFFQ69G5FAV"
	a2, err := id.ParseULID(replaced)
	if err != nil {
		t.Fatalf("ParseULID alias: %v", err)
	}
	if a1 != a2 {
		t.Fatalf("expected alias match: %s vs %s", a1, a2)
	}

	for _, bad := range []string{"", "too-short", "81ARZ3NDEKTSV4RRFFQ69G5FAV", "01ARZ3NDEKTSV4RRFFQ69G5FA!"} {
		if _, err := id.ParseULID(bad); !errors.Is(err, id.ErrInvalidULID) {
			t.Errorf("ParseULID(%q) error = %v, want ErrInvalidULID", bad, err)
		}
	}

	var zero id.ULID
	if !zero.IsZero() {
		t.Fatal("zero ULID should report IsZero() == true")
	}
	if u.IsZero() {
		t.Fatal("non-zero ULID should report IsZero() == false")
	}
}

func TestULIDSerializationAndSQL(t *testing.T) {
	orig := id.MustNewULID()
	b, err := json.Marshal(struct{ ID id.ULID }{ID: orig})
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	var out struct{ ID id.ULID }
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	if out.ID != orig {
		t.Fatalf("JSON roundtrip mismatch: got %s, want %s", out.ID, orig)
	}

	val, err := orig.Value()
	if err != nil {
		t.Fatalf("Value: %v", err)
	}
	var scanned id.ULID
	if err := scanned.Scan(val); err != nil {
		t.Fatalf("Scan(string): %v", err)
	}
	if scanned != orig {
		t.Fatalf("SQL string roundtrip mismatch: got %s, want %s", scanned, orig)
	}
	var scannedBytes id.ULID
	if err := scannedBytes.Scan(orig[:]); err != nil {
		t.Fatalf("Scan([]byte 16): %v", err)
	}
	if scannedBytes != orig {
		t.Fatalf("SQL bytes roundtrip mismatch: got %s, want %s", scannedBytes, orig)
	}
	if err := scanned.Scan(nil); err != nil {
		t.Fatalf("Scan(nil): %v", err)
	}
	if !scanned.IsZero() {
		t.Fatal("Scan(nil) should produce zero ULID")
	}
}

func TestUUIDv7RFC9562(t *testing.T) {
	fixed := time.Date(2027, 1, 2, 12, 30, 45, 678_000_000, time.UTC)
	u, err := id.NewUUIDv7At(fixed)
	if err != nil {
		t.Fatalf("NewUUIDv7At: %v", err)
	}
	if u.Version() != 7 {
		t.Fatalf("Version() = %d, want 7", u.Version())
	}
	if u.Variant() != 2 {
		t.Fatalf("Variant() = %d, want 2 (RFC 9562)", u.Variant())
	}
	if got := u.Time(); !got.Equal(fixed) {
		t.Fatalf("Time() = %v, want %v", got, fixed)
	}
	s := u.String()
	if len(s) != 36 || s[14] != '7' {
		t.Fatalf("unexpected UUIDv7 string format: %q", s)
	}

	parsed, err := id.ParseUUID(strings.ToUpper(s))
	if err != nil {
		t.Fatalf("ParseUUID: %v", err)
	}
	if parsed != u {
		t.Fatalf("ParseUUID mismatch: got %s, want %s", parsed, u)
	}

	if _, err := id.ParseUUID("not-a-uuid"); !errors.Is(err, id.ErrInvalidUUID) {
		t.Fatalf("expected ErrInvalidUUID, got %v", err)
	}

	b, err := json.Marshal(u)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	var out id.UUID
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	if out != u {
		t.Fatalf("JSON roundtrip mismatch: got %s, want %s", out, u)
	}

	val, err := u.Value()
	if err != nil {
		t.Fatalf("Value: %v", err)
	}
	var scanned id.UUID
	if err := scanned.Scan(val); err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if scanned != u {
		t.Fatalf("SQL roundtrip mismatch: got %s, want %s", scanned, u)
	}
}

func TestPrefixID(t *testing.T) {
	pid, err := id.New("usr")
	if err != nil {
		t.Fatalf("New(usr): %v", err)
	}
	if pid.Prefix() != "usr" {
		t.Fatalf("Prefix() = %q, want usr", pid.Prefix())
	}
	if !strings.HasPrefix(pid.String(), "usr_") {
		t.Fatalf("String() = %q, missing usr_ prefix", pid.String())
	}
	if pid.ULID().IsZero() {
		t.Fatal("ULID() should not be zero")
	}
	if pid.Time().IsZero() {
		t.Fatal("Time() should not be zero")
	}

	parsed, err := id.MustHavePrefix(pid.String(), "usr")
	if err != nil {
		t.Fatalf("MustHavePrefix: %v", err)
	}
	if parsed != pid {
		t.Fatalf("MustHavePrefix mismatch: got %s, want %s", parsed, pid)
	}

	if _, err := id.MustHavePrefix(pid.String(), "ord"); !errors.Is(err, id.ErrPrefixMismatch) {
		t.Fatalf("expected ErrPrefixMismatch, got %v", err)
	}

	for _, badPrefix := range []string{"", "a", "A1", "1abc", "usr_x", "abcdefghijklmnopq"} {
		if _, err := id.New(badPrefix); !errors.Is(err, id.ErrInvalidPrefix) {
			t.Errorf("New(%q) error = %v, want ErrInvalidPrefix", badPrefix, err)
		}
	}

	if _, err := id.Parse("nounderscore"); !errors.Is(err, id.ErrInvalidPrefixID) {
		t.Fatalf("expected ErrInvalidPrefixID, got %v", err)
	}

	b, err := json.Marshal(pid)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	var out id.PrefixID
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	if out != pid {
		t.Fatalf("JSON roundtrip mismatch: got %s, want %s", out, pid)
	}

	val, err := pid.Value()
	if err != nil {
		t.Fatalf("Value: %v", err)
	}
	var scanned id.PrefixID
	if err := scanned.Scan(val); err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if scanned != pid {
		t.Fatalf("SQL roundtrip mismatch: got %s, want %s", scanned, pid)
	}
}
