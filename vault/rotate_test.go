package vault

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRotateRandomKeyPreservesCredentials(t *testing.T) {
	paths := newTestPaths(t)
	store := NewStore(paths)

	if err := store.Set("test.token", "secret-value"); err != nil {
		t.Fatalf("Set: %v", err)
	}
	oldKeyBytes, err := os.ReadFile(paths.MasterKeyPath())
	if err != nil {
		t.Fatalf("read old key: %v", err)
	}
	oldKeyHex := strings.TrimSpace(string(oldKeyBytes))

	res, err := store.RotateMasterKey(false)
	if err != nil {
		t.Fatalf("RotateMasterKey: %v", err)
	}
	if !res.Rotated || res.Source != "file" {
		t.Fatalf("unexpected rotate result: %+v", res)
	}

	val, err := store.Get("test.token")
	if err != nil || val != "secret-value" {
		t.Fatalf("Get after rotate: %q, %v", val, err)
	}

	newKeyBytes, _ := os.ReadFile(paths.MasterKeyPath())
	if strings.TrimSpace(string(newKeyBytes)) == oldKeyHex {
		t.Fatal("expected new master key to differ from old key")
	}

	keyInfo, _ := os.Stat(paths.MasterKeyPath())
	vaultInfo, _ := os.Stat(paths.CredentialsPath())
	if keyInfo.Mode().Perm() != 0o600 || vaultInfo.Mode().Perm() != 0o600 {
		t.Fatalf("expected 0600 permissions, got key=%o vault=%o", keyInfo.Mode().Perm(), vaultInfo.Mode().Perm())
	}

	var env EncryptedEnvelope
	rawVault, _ := os.ReadFile(paths.CredentialsPath())
	_ = json.Unmarshal(rawVault, &env)
	oldKey, _ := hex.DecodeString(oldKeyHex)
	if _, err := Decrypt(env, oldKey); !errors.Is(err, ErrDecryptionFailed) {
		t.Fatalf("expected ErrDecryptionFailed with old key, got %v", err)
	}
}

func TestRotateFromEnv(t *testing.T) {
	paths := newTestPaths(t)
	store := NewStore(paths)

	if err := store.Set("test.token", "secret-value"); err != nil {
		t.Fatalf("Set: %v", err)
	}
	newHex := strings.Repeat("12", 32)
	t.Setenv(paths.MasterKeyEnvVar(), newHex)

	res, err := store.RotateMasterKey(true)
	if err != nil || !res.Rotated || res.Source != "env" {
		t.Fatalf("RotateMasterKey(true): %+v, %v", res, err)
	}
	if val, err := store.Get("test.token"); err != nil || val != "secret-value" {
		t.Fatalf("Get: %q, %v", val, err)
	}
	diskKey, _ := os.ReadFile(paths.MasterKeyPath())
	if strings.TrimSpace(string(diskKey)) != newHex {
		t.Fatalf("expected disk key %s, got %s", newHex, strings.TrimSpace(string(diskKey)))
	}
	t.Setenv(paths.MasterKeyEnvVar(), "")
	if val, err := store.Get("test.token"); err != nil || val != "secret-value" {
		t.Fatalf("Get without env: %q, %v", val, err)
	}
}

func TestRotateInvalidEnvKeyLeavesFilesUntouched(t *testing.T) {
	paths := newTestPaths(t)
	store := NewStore(paths)

	if err := store.Set("test.token", "secret-value"); err != nil {
		t.Fatalf("Set: %v", err)
	}
	origKey, _ := os.ReadFile(paths.MasterKeyPath())
	origVault, _ := os.ReadFile(paths.CredentialsPath())

	for _, bad := range []string{"", "invalid", strings.Repeat("a", 63), strings.Repeat("a", 65), strings.Repeat("g", 64)} {
		t.Setenv(paths.MasterKeyEnvVar(), bad)
		if _, err := store.RotateMasterKey(true); err == nil {
			t.Fatalf("expected error for invalid env key %q", bad)
		}
		gotKey, _ := os.ReadFile(paths.MasterKeyPath())
		gotVault, _ := os.ReadFile(paths.CredentialsPath())
		if string(gotKey) != string(origKey) || string(gotVault) != string(origVault) {
			t.Fatalf("files modified on invalid key %q", bad)
		}
	}
}

func TestRotateMissingVaultOrKey(t *testing.T) {
	paths := newTestPaths(t)
	store := NewStore(paths)

	if _, err := store.RotateMasterKey(false); !errors.Is(err, ErrVaultNotFound) {
		t.Fatalf("expected ErrVaultNotFound, got %v", err)
	}

	if err := store.Set("test.token", "secret-value"); err != nil {
		t.Fatalf("Set: %v", err)
	}
	_ = os.Remove(paths.MasterKeyPath())
	if _, err := store.RotateMasterKey(false); !errors.Is(err, ErrMissingMasterKey) {
		t.Fatalf("expected ErrMissingMasterKey, got %v", err)
	}
}

func TestRotateFailedVaultReplacementRollsBackAtomically(t *testing.T) {
	paths := newTestPaths(t)
	store := NewStore(paths)

	if err := store.Set("test.token", "secret-value"); err != nil {
		t.Fatalf("Set: %v", err)
	}
	origKey, _ := os.ReadFile(paths.MasterKeyPath())
	origVault, _ := os.ReadFile(paths.CredentialsPath())

	origRename := renameFile
	t.Cleanup(func() { renameFile = origRename })
	renameFile = func(from, to string) error {
		if to == paths.CredentialsPath() {
			return errors.New("injected replacement failure")
		}
		return origRename(from, to)
	}

	if _, err := store.RotateMasterKey(false); err == nil {
		t.Fatal("expected rotation error")
	}
	gotKey, _ := os.ReadFile(paths.MasterKeyPath())
	gotVault, _ := os.ReadFile(paths.CredentialsPath())
	if string(gotKey) != string(origKey) || string(gotVault) != string(origVault) {
		t.Fatal("expected master.key and credentials.json to be restored")
	}
	if val, err := store.Get("test.token"); err != nil || val != "secret-value" {
		t.Fatalf("Get after rollback: %q, %v", val, err)
	}
	entries, _ := os.ReadDir(paths.BaseDir())
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".rotate-") {
			t.Fatalf("unexpected leftover staging dir %s", e.Name())
		}
	}
}

func TestRotateFailedRollbackRetainsRecoveryKey(t *testing.T) {
	paths := newTestPaths(t)
	store := NewStore(paths)

	if err := store.Set("test.token", "secret-value"); err != nil {
		t.Fatalf("Set: %v", err)
	}
	origKey, _ := os.ReadFile(paths.MasterKeyPath())
	origVault, _ := os.ReadFile(paths.CredentialsPath())

	origRename := renameFile
	t.Cleanup(func() { renameFile = origRename })
	renameFile = func(from, to string) error {
		if to == paths.CredentialsPath() || strings.HasSuffix(from, "previous.key") {
			return errors.New("injected filesystem failure")
		}
		return origRename(from, to)
	}

	_, err := store.RotateMasterKey(false)
	if !errors.Is(err, ErrRollbackFailed) {
		t.Fatalf("expected ErrRollbackFailed, got %v", err)
	}
	gotVault, _ := os.ReadFile(paths.CredentialsPath())
	if string(gotVault) != string(origVault) {
		t.Fatal("expected vault to remain unchanged")
	}

	entries, _ := os.ReadDir(paths.BaseDir())
	var backupDir string
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".rotate-") {
			backupDir = e.Name()
			break
		}
	}
	if backupDir == "" {
		t.Fatal("expected .rotate-* recovery directory")
	}
	recoveryKey := filepath.Join(paths.BaseDir(), backupDir, "previous.key")
	gotRecovery, err := os.ReadFile(recoveryKey)
	if err != nil || string(gotRecovery) != string(origKey) {
		t.Fatalf("unexpected recovery key content: %v", err)
	}
	info, _ := os.Stat(recoveryKey)
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("expected 0600 on recovery key, got %o", info.Mode().Perm())
	}

	if err := origRename(recoveryKey, paths.MasterKeyPath()); err != nil {
		t.Fatalf("restore recovery key: %v", err)
	}
	if val, err := store.Get("test.token"); err != nil || val != "secret-value" {
		t.Fatalf("Get after manual recovery: %q, %v", val, err)
	}
}
