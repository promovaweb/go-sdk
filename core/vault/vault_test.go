package vault

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

func newTestPaths(t *testing.T) *Paths {
	t.Helper()
	dir := t.TempDir()
	p, err := NewPaths("demo-cli", WithBaseDir(dir))
	if err != nil {
		t.Fatalf("NewPaths: %v", err)
	}
	t.Setenv(p.HomeEnvVar(), "")
	t.Setenv(p.MasterKeyEnvVar(), "")
	return p
}

func TestPathsResolutionAndPermissions(t *testing.T) {
	if _, err := NewPaths(""); !errors.Is(err, ErrInvalidAppName) {
		t.Fatalf("expected ErrInvalidAppName for empty name, got %v", err)
	}
	if _, err := NewPaths("../evil"); !errors.Is(err, ErrInvalidAppName) {
		t.Fatalf("expected ErrInvalidAppName for traversal, got %v", err)
	}
	if _, err := NewPaths("bad app"); !errors.Is(err, ErrInvalidAppName) {
		t.Fatalf("expected ErrInvalidAppName for space, got %v", err)
	}

	envDir := t.TempDir()
	p, err := NewPaths("my-tool")
	if err != nil {
		t.Fatalf("NewPaths: %v", err)
	}
	if p.EnvPrefix() != "MY_TOOL" || p.HomeEnvVar() != "MY_TOOL_HOME" || p.MasterKeyEnvVar() != "MY_TOOL_MASTER_KEY" {
		t.Fatalf("unexpected env vars: prefix=%s home=%s key=%s", p.EnvPrefix(), p.HomeEnvVar(), p.MasterKeyEnvVar())
	}
	t.Setenv("MY_TOOL_HOME", envDir)
	if p.BaseDir() != envDir {
		t.Fatalf("expected env override %s, got %s", envDir, p.BaseDir())
	}

	xdgDir := t.TempDir()
	t.Setenv("MY_TOOL_HOME", "")
	t.Setenv("XDG_CONFIG_HOME", xdgDir)
	pXDG, err := NewPaths("my-tool", WithXDG(true))
	if err != nil {
		t.Fatalf("NewPaths XDG: %v", err)
	}
	if want := filepath.Join(xdgDir, "my-tool"); pXDG.BaseDir() != want {
		t.Fatalf("expected XDG dir %s, got %s", want, pXDG.BaseDir())
	}

	subDir := filepath.Join(t.TempDir(), "nested")
	pBase, err := NewPaths("my-tool", WithBaseDir(subDir), WithEnvPrefix("custom"))
	if err != nil {
		t.Fatalf("NewPaths WithBaseDir: %v", err)
	}
	if pBase.EnvPrefix() != "CUSTOM" {
		t.Fatalf("expected CUSTOM prefix, got %s", pBase.EnvPrefix())
	}
	created, err := pBase.EnsureBaseDir()
	if err != nil || created != subDir {
		t.Fatalf("EnsureBaseDir: %q, %v", created, err)
	}
	info, err := os.Stat(subDir)
	if err != nil || info.Mode().Perm() != 0o700 {
		t.Fatalf("expected 0700 on base dir, got %v (%v)", info, err)
	}
}

func TestCryptoEncryptDecryptDeriveAndMask(t *testing.T) {
	key, err := GenerateKey()
	if err != nil || len(key) != KeySize {
		t.Fatalf("GenerateKey: len=%d err=%v", len(key), err)
	}

	derived1, err := DeriveKey([]byte("passphrase"), []byte("salt-1"), "vault-v1")
	if err != nil || len(derived1) != KeySize {
		t.Fatalf("DeriveKey: len=%d err=%v", len(derived1), err)
	}
	derived2, err := DeriveKey([]byte("passphrase"), []byte("salt-1"), "vault-v1")
	if err != nil || !bytes.Equal(derived1, derived2) {
		t.Fatalf("DeriveKey must be deterministic")
	}
	derivedOther, err := DeriveKey([]byte("passphrase"), []byte("salt-1"), "vault-v2")
	if err != nil || bytes.Equal(derived1, derivedOther) {
		t.Fatalf("DeriveKey must separate domains via info")
	}
	if _, err := DeriveKey(nil, []byte("salt"), "info"); !errors.Is(err, ErrInvalidMasterKey) {
		t.Fatalf("expected ErrInvalidMasterKey for empty secret, got %v", err)
	}

	env, err := Encrypt("top-secret-payload", derived1)
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	if env.Version != 1 || env.Algorithm != "aes-256-gcm" {
		t.Fatalf("unexpected envelope: %+v", env)
	}
	plain, err := Decrypt(env, derived1)
	if err != nil || plain != "top-secret-payload" {
		t.Fatalf("Decrypt: %q, %v", plain, err)
	}

	wrongKey := bytes.Repeat([]byte{9}, KeySize)
	if _, err := Decrypt(env, wrongKey); !errors.Is(err, ErrDecryptionFailed) {
		t.Fatalf("expected ErrDecryptionFailed on wrong key, got %v", err)
	}

	badEnv := env
	badEnv.Version = 2
	if _, err := Decrypt(badEnv, derived1); !errors.Is(err, ErrInvalidEnvelope) {
		t.Fatalf("expected ErrInvalidEnvelope on bad version, got %v", err)
	}

	if got := Mask("short"); got != "*****" {
		t.Fatalf("Mask(short) = %q, want *****", got)
	}
	if matched, _ := regexp.MatchString(`^sk-1\*+ef$`, Mask("sk-1234567890abcdef")); !matched {
		t.Fatalf("unexpected Mask output: %q", Mask("sk-1234567890abcdef"))
	}
}

func TestStoreCRUDReservedProfilesAndPermissions(t *testing.T) {
	paths := newTestPaths(t)
	store := NewStore(paths)

	if err := store.Set("openai.api_key", "sk-1234567890abcdef"); err != nil {
		t.Fatalf("Set: %v", err)
	}
	if err := store.Set("empty.val", ""); !errors.Is(err, ErrEmptyValue) {
		t.Fatalf("expected ErrEmptyValue, got %v", err)
	}
	if err := store.Set("bad name", "val"); !errors.Is(err, ErrInvalidName) {
		t.Fatalf("expected ErrInvalidName, got %v", err)
	}

	raw, err := os.ReadFile(paths.CredentialsPath())
	if err != nil {
		t.Fatalf("read credentials.json: %v", err)
	}
	if strings.Contains(string(raw), "sk-1234567890abcdef") {
		t.Fatal("plaintext secret leaked into credentials.json")
	}
	var envMap map[string]any
	if err := json.Unmarshal(raw, &envMap); err != nil || !IsValidEnvelope(envMap) {
		t.Fatalf("unexpected envelope JSON: %s", string(raw))
	}

	keyInfo, err := os.Stat(paths.MasterKeyPath())
	if err != nil || keyInfo.Mode().Perm() != 0o600 {
		t.Fatalf("expected 0600 on master.key, got %v (%v)", keyInfo, err)
	}
	credInfo, err := os.Stat(paths.CredentialsPath())
	if err != nil || credInfo.Mode().Perm() != 0o600 {
		t.Fatalf("expected 0600 on credentials.json, got %v (%v)", credInfo, err)
	}

	val, err := store.Get("OpenAI.API_Key")
	if err != nil || val != "sk-1234567890abcdef" {
		t.Fatalf("Get: %q, %v", val, err)
	}
	if _, err := store.Get("missing.key"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}

	// Multi-profile credentials
	if err := store.SetForProfile("work", "github.token", "ghp_work_secret"); err != nil {
		t.Fatalf("SetForProfile work: %v", err)
	}
	if err := store.SetForProfile("personal", "github.token", "ghp_personal_secret"); err != nil {
		t.Fatalf("SetForProfile personal: %v", err)
	}
	if err := store.SetForProfile("work", "stripe.key", "sk_live_work"); err != nil {
		t.Fatalf("SetForProfile work stripe: %v", err)
	}

	workToken, err := store.GetForProfile("work", "github.token")
	if err != nil || workToken != "ghp_work_secret" {
		t.Fatalf("GetForProfile work: %q, %v", workToken, err)
	}
	profiles, err := store.ListProfiles()
	if err != nil || len(profiles) != 2 || profiles[0] != "personal" || profiles[1] != "work" {
		t.Fatalf("ListProfiles: %v, %v", profiles, err)
	}
	workKeys, err := store.ListForProfile("work")
	if err != nil || len(workKeys) != 2 || workKeys[0] != "github.token" || workKeys[1] != "stripe.key" {
		t.Fatalf("ListForProfile(work): %v, %v", workKeys, err)
	}

	removedCount, err := store.RemoveProfile("work")
	if err != nil || removedCount != 2 {
		t.Fatalf("RemoveProfile(work): %d, %v", removedCount, err)
	}
	if _, err := store.GetForProfile("work", "github.token"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after RemoveProfile, got %v", err)
	}

	// Reserved @ entry stays hidden from List and survives Clear
	if err := store.Update(func(d Data) (bool, error) {
		d["@internal/session"] = "keep-me"
		return true, nil
	}); err != nil {
		t.Fatalf("Update reserved: %v", err)
	}
	listed, err := store.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	for _, n := range listed {
		if IsReserved(n) {
			t.Fatalf("reserved key %q leaked into List()", n)
		}
	}

	status := store.Status()
	if !status.Exists || status.MasterKeySource != MasterKeyFile || status.Count != len(listed) {
		t.Fatalf("unexpected Status(): %+v", status)
	}

	cleared, err := store.Clear()
	if err != nil || !cleared {
		t.Fatalf("Clear: %v, %v", cleared, err)
	}
	data, err := store.Read()
	if err != nil || len(data) != 1 || data["@internal/session"] != "keep-me" {
		t.Fatalf("expected only reserved entry after Clear, got %+v, %v", data, err)
	}

	// Stale lock (>15s) is cleaned up automatically
	lockPath := paths.CredentialsPath() + ".lock"
	if err := os.WriteFile(lockPath, nil, 0o600); err != nil {
		t.Fatalf("write stale lock: %v", err)
	}
	staleTime := time.Now().Add(-20 * time.Second)
	if err := os.Chtimes(lockPath, staleTime, staleTime); err != nil {
		t.Fatalf("chtimes stale lock: %v", err)
	}
	if err := store.Set("after.stale", "recovered"); err != nil {
		t.Fatalf("Set after stale lock: %v", err)
	}
}

func TestSettingsTOMLValidationMigrationAndConcurrency(t *testing.T) {
	paths := newTestPaths(t)
	schema := []SettingDefinition{
		{Key: "output.format", Type: SettingEnum, Default: "text", Values: []string{"text", "json"}},
		{Key: "output.colors", Type: SettingBoolean, Default: true},
		{Key: "server.port", Type: SettingNumber, Default: int64(8080)},
		{Key: "server.host", Type: SettingString, Default: "127.0.0.1"},
	}
	ss := NewSettingsStore(paths, schema...)

	// Legacy settings.json migration
	legacyRaw := `{"output":{"format":"json"},"server":{"host":"0.0.0.0"},"custom":{"flag":true}}`
	if err := os.WriteFile(paths.LegacySettingsPath(), []byte(legacyRaw), 0o600); err != nil {
		t.Fatalf("write legacy settings.json: %v", err)
	}

	cfg, err := ss.Read()
	if err != nil {
		t.Fatalf("Read with migration: %v", err)
	}
	if got, _ := GetPath(cfg, "output.format"); got != "json" {
		t.Fatalf("expected output.format=json, got %v", got)
	}
	if got, _ := GetPath(cfg, "server.host"); got != "0.0.0.0" {
		t.Fatalf("expected server.host=0.0.0.0, got %v", got)
	}
	if got, _ := GetPath(cfg, "server.port"); got != int64(8080) {
		t.Fatalf("expected default server.port=8080, got %v", got)
	}
	if !pathExists(paths.SettingsPath()) || !pathExists(paths.LegacySettingsPath()+".bak") {
		t.Fatal("expected settings.toml and settings.json.bak after migration")
	}

	info, err := os.Stat(paths.SettingsPath())
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("expected 0600 on settings.toml, got %v (%v)", info, err)
	}

	// Set & validation
	if err := ss.Set("output.colors", "no"); err != nil {
		t.Fatalf("Set output.colors: %v", err)
	}
	if err := ss.Set("output.format", "xml"); !errors.Is(err, ErrInvalidSettings) {
		t.Fatalf("expected ErrInvalidSettings for invalid enum, got %v", err)
	}
	if err := ss.Set("server.port", "not-a-number"); !errors.Is(err, ErrInvalidSettings) {
		t.Fatalf("expected ErrInvalidSettings for invalid number, got %v", err)
	}

	reloaded, err := ss.Read()
	if err != nil {
		t.Fatalf("Read reloaded: %v", err)
	}
	if got, _ := GetPath(reloaded, "output.colors"); got != false {
		t.Fatalf("expected output.colors=false, got %v", got)
	}

	// RemovePath & Flatten
	if !RemovePath(reloaded, "custom.flag") {
		t.Fatal("expected RemovePath(custom.flag) to succeed")
	}
	if RemovePath(reloaded, "custom.flag") {
		t.Fatal("expected second RemovePath(custom.flag) to return false")
	}
	flat := Flatten(Settings{"b": 2, "a": map[string]any{"z": 1, "a": 0}})
	if len(flat) != 3 || flat[0].Key != "a.a" || flat[1].Key != "a.z" || flat[2].Key != "b" {
		t.Fatalf("unexpected Flatten: %+v", flat)
	}

	// Concurrent atomic writes
	var wg sync.WaitGroup
	errCh := make(chan error, 12)
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			s := ss.Defaults()
			SetPath(s, "worker.id", int64(n))
			if _, err := ss.Write(s); err != nil {
				errCh <- err
			}
		}(i)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("concurrent Write failed: %v", err)
	}
	if _, err := ss.Read(); err != nil {
		t.Fatalf("Read after concurrent writes failed: %v", err)
	}
}
