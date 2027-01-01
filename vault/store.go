package vault

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
	"time"
)

// Data maps credential identifiers to secret values inside the encrypted vault.
type Data map[string]string

// ReservedPrefix marks internal vault entries hidden from user-facing listings
// and preserved across Clear operations.
const ReservedPrefix = "@"

const (
	lockTimeout = 5 * time.Second
	lockStale   = 15 * time.Second
	lockPoll    = 10 * time.Millisecond
)

var (
	namePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]{0,63}$`)
	renameFile  = os.Rename
)

// StatusInfo summarizes the vault state without exposing secret values.
type StatusInfo struct {
	File            string          `json:"file"`
	Exists          bool            `json:"exists"`
	MasterKeySource MasterKeySource `json:"masterKeySource"`
	Count           int             `json:"count"`
	Names           []string        `json:"names"`
}

// RotateResult describes the outcome of RotateMasterKey.
type RotateResult struct {
	Rotated bool   `json:"rotated"`
	Source  string `json:"source"`
}

// Store manages an AES-256-GCM encrypted credentials vault on disk.
type Store struct {
	paths *Paths
}

// NewStore creates a Store bound to paths.
func NewStore(paths *Paths) *Store {
	return &Store{paths: paths}
}

// Paths returns the Paths associated with the store.
func (s *Store) Paths() *Paths {
	return s.paths
}

// IsReserved reports whether a vault entry name is reserved for internal state.
func IsReserved(name string) bool {
	return strings.HasPrefix(name, ReservedPrefix)
}

// ValidateName normalizes and validates a credential or profile identifier.
func ValidateName(name string) (string, error) {
	clean := strings.ToLower(strings.TrimSpace(name))
	if !namePattern.MatchString(clean) {
		return "", fmt.Errorf("%w: %q", ErrInvalidName, name)
	}
	return clean, nil
}

// ProfileKey builds a canonical key for a credential scoped to a profile/account.
func ProfileKey(profile, name string) (string, error) {
	p, err := ValidateName(profile)
	if err != nil {
		return "", err
	}
	n, err := ValidateName(name)
	if err != nil {
		return "", err
	}
	return p + ":" + n, nil
}

// MasterKeySource reports where the master key would be loaded from without creating files.
func (s *Store) MasterKeySource() MasterKeySource {
	if os.Getenv(s.paths.MasterKeyEnvVar()) != "" {
		return MasterKeyEnv
	}
	if pathExists(s.paths.MasterKeyPath()) {
		return MasterKeyFile
	}
	return MasterKeyNone
}

// KeyFromEnv reads and validates the optional environment master key without disk fallback.
func (s *Store) KeyFromEnv() ([]byte, error) {
	value := os.Getenv(s.paths.MasterKeyEnvVar())
	if value == "" {
		return nil, nil
	}
	return ParseHexKey(value)
}

// MasterKey returns the active 32-byte master key.
// When createIfMissing is true, generates master.key (0600) if neither env nor file exists.
// When ignoreEnvironment is true, reads only from master.key on disk.
func (s *Store) MasterKey(createIfMissing, ignoreEnvironment bool) ([]byte, error) {
	if !ignoreEnvironment {
		fromEnv, err := s.KeyFromEnv()
		if err != nil {
			return nil, err
		}
		if fromEnv != nil {
			return fromEnv, nil
		}
	}

	path := s.paths.MasterKeyPath()
	if pathExists(path) {
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("vault: read %s: %w", path, err)
		}
		return ParseHexKey(string(raw))
	}

	if !createIfMissing {
		return nil, fmt.Errorf("%w: set %s or write a credential to generate %s", ErrMissingMasterKey, s.paths.MasterKeyEnvVar(), path)
	}

	if _, err := s.paths.EnsureBaseDir(); err != nil {
		return nil, err
	}
	fresh, err := GenerateKey()
	if err != nil {
		return nil, err
	}
	if err := writeFileAtomic(path, []byte(hex.EncodeToString(fresh)+"\n"), 0o600); err != nil {
		return nil, fmt.Errorf("vault: write %s: %w", path, err)
	}
	return fresh, nil
}

// WithLock executes fn while holding an exclusive lock file alongside credentials.json.
func (s *Store) WithLock(fn func() error) error {
	if _, err := s.paths.EnsureBaseDir(); err != nil {
		return err
	}
	lockPath := s.paths.CredentialsPath() + ".lock"
	deadline := time.Now().Add(lockTimeout)
	var lockFile *os.File

	for lockFile == nil {
		f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			lockFile = f
			break
		}
		if !errors.Is(err, os.ErrExist) && !errors.Is(err, syscall.EEXIST) {
			return fmt.Errorf("vault: lock %s: %w", lockPath, err)
		}
		if info, statErr := os.Stat(lockPath); statErr == nil {
			if time.Since(info.ModTime()) > lockStale {
				_ = os.Remove(lockPath)
			}
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("%w: %s", ErrVaultLocked, lockPath)
		}
		time.Sleep(lockPoll)
	}

	defer func() {
		_ = lockFile.Close()
		_ = os.Remove(lockPath)
	}()

	return fn()
}

// Read reads and decrypts credentials.json. A missing file returns an empty Data map.
func (s *Store) Read(keyOverride ...[]byte) (Data, error) {
	path := s.paths.CredentialsPath()
	if !pathExists(path) {
		return Data{}, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("vault: read %s: %w", path, err)
	}
	var rawMap map[string]any
	if err := json.Unmarshal(raw, &rawMap); err != nil {
		return nil, fmt.Errorf("%w: %s does not contain valid JSON", ErrInvalidEnvelope, path)
	}
	if !IsValidEnvelope(rawMap) {
		return nil, fmt.Errorf("%w: %s has unexpected envelope format", ErrInvalidEnvelope, path)
	}
	var env EncryptedEnvelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, fmt.Errorf("%w: %s", ErrInvalidEnvelope, path)
	}

	var key []byte
	if len(keyOverride) > 0 && keyOverride[0] != nil {
		key = keyOverride[0]
	} else {
		key, err = s.MasterKey(false, false)
		if err != nil {
			return nil, err
		}
	}

	plaintext, err := Decrypt(env, key)
	if err != nil {
		return nil, err
	}

	var decoded any
	if err := json.Unmarshal([]byte(plaintext), &decoded); err != nil {
		return nil, fmt.Errorf("%w: decrypted payload is not valid JSON", ErrDecryptionFailed)
	}
	obj, ok := decoded.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("%w: decrypted payload must be a JSON object", ErrDecryptionFailed)
	}
	data := make(Data, len(obj))
	for k, v := range obj {
		str, ok := v.(string)
		if !ok {
			return nil, fmt.Errorf("%w: decrypted payload values must be strings", ErrDecryptionFailed)
		}
		data[k] = str
	}
	return data, nil
}

// Write encrypts and writes the entire vault atomically with mode 0600,
// generating master.key if needed.
func (s *Store) Write(data Data) (string, error) {
	if _, err := s.paths.EnsureBaseDir(); err != nil {
		return "", err
	}
	key, err := s.MasterKey(true, false)
	if err != nil {
		return "", err
	}
	if data == nil {
		data = Data{}
	}
	payload, err := marshalCompact(data)
	if err != nil {
		return "", fmt.Errorf("vault: serialize data: %w", err)
	}
	env, err := Encrypt(payload, key)
	if err != nil {
		return "", err
	}
	encoded, err := marshalIndented(env)
	if err != nil {
		return "", fmt.Errorf("vault: serialize envelope: %w", err)
	}
	path := s.paths.CredentialsPath()
	if err := writeFileAtomic(path, encoded, 0o600); err != nil {
		return "", fmt.Errorf("vault: write %s: %w", path, err)
	}
	return path, nil
}

// Update reads, mutates, and writes the vault under the exclusive lock.
// If mutator returns (false, nil), no write occurs.
func (s *Store) Update(mutator func(data Data) (bool, error)) error {
	return s.WithLock(func() error {
		data := Data{}
		if pathExists(s.paths.CredentialsPath()) {
			var err error
			data, err = s.Read()
			if err != nil {
				return err
			}
		}
		changed, err := mutator(data)
		if err != nil || !changed {
			return err
		}
		_, err = s.Write(data)
		return err
	})
}

// Set saves or replaces a flat credential in the vault.
func (s *Store) Set(name, value string) error {
	key, err := ValidateName(name)
	if err != nil {
		return err
	}
	if len(value) == 0 {
		return ErrEmptyValue
	}
	return s.Update(func(data Data) (bool, error) {
		data[key] = value
		return true, nil
	})
}

// Get retrieves a flat credential from the vault, returning ErrNotFound when absent.
func (s *Store) Get(name string) (string, error) {
	key, err := ValidateName(name)
	if err != nil {
		return "", err
	}
	data, err := s.Read()
	if err != nil {
		return "", err
	}
	value, ok := data[key]
	if !ok {
		return "", fmt.Errorf("%w: %s", ErrNotFound, key)
	}
	return value, nil
}

// Remove deletes a flat credential from the vault and reports whether it existed.
func (s *Store) Remove(name string) (bool, error) {
	key, err := ValidateName(name)
	if err != nil {
		return false, err
	}
	removed := false
	err = s.Update(func(data Data) (bool, error) {
		if _, ok := data[key]; !ok {
			return false, nil
		}
		delete(data, key)
		removed = true
		return true, nil
	})
	return removed, err
}

// SetForProfile saves or replaces a credential scoped to a named profile/account.
func (s *Store) SetForProfile(profile, name, value string) error {
	key, err := ProfileKey(profile, name)
	if err != nil {
		return err
	}
	if len(value) == 0 {
		return ErrEmptyValue
	}
	return s.Update(func(data Data) (bool, error) {
		data[key] = value
		return true, nil
	})
}

// GetForProfile retrieves a credential scoped to a named profile/account.
func (s *Store) GetForProfile(profile, name string) (string, error) {
	key, err := ProfileKey(profile, name)
	if err != nil {
		return "", err
	}
	data, err := s.Read()
	if err != nil {
		return "", err
	}
	value, ok := data[key]
	if !ok {
		return "", fmt.Errorf("%w: %s", ErrNotFound, key)
	}
	return value, nil
}

// RemoveForProfile deletes a credential scoped to a named profile/account.
func (s *Store) RemoveForProfile(profile, name string) (bool, error) {
	key, err := ProfileKey(profile, name)
	if err != nil {
		return false, err
	}
	removed := false
	err = s.Update(func(data Data) (bool, error) {
		if _, ok := data[key]; !ok {
			return false, nil
		}
		delete(data, key)
		removed = true
		return true, nil
	})
	return removed, err
}

// ListForProfile returns sorted credential names stored under the given profile.
func (s *Store) ListForProfile(profile string) ([]string, error) {
	p, err := ValidateName(profile)
	if err != nil {
		return nil, err
	}
	data, err := s.Read()
	if err != nil {
		return nil, err
	}
	prefix := p + ":"
	names := make([]string, 0)
	for k := range data {
		if strings.HasPrefix(k, prefix) {
			names = append(names, strings.TrimPrefix(k, prefix))
		}
	}
	sort.Strings(names)
	return names, nil
}

// ListProfiles returns sorted distinct profile names present in the vault.
func (s *Store) ListProfiles() ([]string, error) {
	data, err := s.Read()
	if err != nil {
		return nil, err
	}
	seen := make(map[string]struct{})
	for k := range data {
		if IsReserved(k) {
			continue
		}
		if p, _, ok := strings.Cut(k, ":"); ok && p != "" {
			seen[p] = struct{}{}
		}
	}
	profiles := make([]string, 0, len(seen))
	for p := range seen {
		profiles = append(profiles, p)
	}
	sort.Strings(profiles)
	return profiles, nil
}

// RemoveProfile deletes all credentials stored under profile and returns the count removed.
func (s *Store) RemoveProfile(profile string) (int, error) {
	p, err := ValidateName(profile)
	if err != nil {
		return 0, err
	}
	prefix := p + ":"
	removed := 0
	err = s.Update(func(data Data) (bool, error) {
		for k := range data {
			if strings.HasPrefix(k, prefix) {
				delete(data, k)
				removed++
			}
		}
		return removed > 0, nil
	})
	return removed, err
}

// List returns all non-reserved credential names in alphabetical order.
func (s *Store) List() ([]string, error) {
	data, err := s.Read()
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(data))
	for name := range data {
		if !IsReserved(name) {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names, nil
}

// Clear removes all user credentials while preserving reserved @ entries.
// When no reserved entries remain, credentials.json is removed. Keeps master.key.
func (s *Store) Clear() (bool, error) {
	path := s.paths.CredentialsPath()
	if !pathExists(path) {
		return false, nil
	}
	cleared := false
	err := s.WithLock(func() error {
		if !pathExists(path) {
			return nil
		}
		data, readErr := s.Read()
		if readErr == nil {
			reserved := Data{}
			for name, value := range data {
				if IsReserved(name) {
					reserved[name] = value
				}
			}
			if len(reserved) > 0 {
				if _, err := s.Write(reserved); err != nil {
					return err
				}
				cleared = true
				return nil
			}
		}
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("vault: remove %s: %w", path, err)
		}
		cleared = true
		return nil
	})
	return cleared, err
}

// Status returns a non-sensitive summary of the vault.
func (s *Store) Status() StatusInfo {
	file := s.paths.CredentialsPath()
	present := pathExists(file)
	source := s.MasterKeySource()
	names := []string{}
	if present && source != MasterKeyNone {
		if listed, err := s.List(); err == nil {
			names = listed
		}
	}
	return StatusInfo{
		File:            file,
		Exists:          present,
		MasterKeySource: source,
		Count:           len(names),
		Names:           names,
	}
}

// RotateMasterKey re-encrypts the vault with a new master key and atomically
// updates master.key (0600) and credentials.json (0600) with rollback on failure.
// When fromEnv is true, master.key decrypts the existing vault and
// <PREFIX>_MASTER_KEY supplies the replacement key.
func (s *Store) RotateMasterKey(fromEnv bool) (RotateResult, error) {
	var result RotateResult
	err := s.WithLock(func() error {
		if !pathExists(s.paths.CredentialsPath()) {
			return ErrVaultNotFound
		}
		current, err := s.MasterKey(false, fromEnv)
		if err != nil {
			return err
		}
		data, err := s.Read(current)
		if err != nil {
			return err
		}

		var fresh []byte
		if fromEnv {
			fresh, err = s.KeyFromEnv()
			if err != nil {
				return err
			}
			if fresh == nil {
				return fmt.Errorf("%w: %s must supply the new master key", ErrMissingMasterKey, s.paths.MasterKeyEnvVar())
			}
		} else {
			fresh, err = GenerateKey()
			if err != nil {
				return err
			}
		}

		payload, err := marshalCompact(data)
		if err != nil {
			return fmt.Errorf("vault: serialize data for rotation: %w", err)
		}
		env, err := Encrypt(payload, fresh)
		if err != nil {
			return err
		}
		encodedVault, err := marshalIndented(env)
		if err != nil {
			return fmt.Errorf("vault: serialize envelope for rotation: %w", err)
		}

		keyPath := s.paths.MasterKeyPath()
		var previous []byte
		hasPrevious := false
		if pathExists(keyPath) {
			previous, err = os.ReadFile(keyPath)
			if err != nil {
				return fmt.Errorf("vault: read %s: %w", keyPath, err)
			}
			hasPrevious = true
		}

		staging, err := os.MkdirTemp(s.paths.BaseDir(), ".rotate-")
		if err != nil {
			return fmt.Errorf("vault: create rotation staging dir: %w", err)
		}
		retainBackup := false
		defer func() {
			if !retainBackup {
				_ = os.RemoveAll(staging)
			}
		}()

		replaced := false
		stageErr := func() error {
			if err := os.Chmod(staging, 0o700); err != nil {
				return err
			}
			if hasPrevious {
				prevPath := filepath.Join(staging, "previous.key")
				if err := os.WriteFile(prevPath, previous, 0o600); err != nil {
					return err
				}
				_ = os.Chmod(prevPath, 0o600)
			}
			stagedKey := filepath.Join(staging, "master.key")
			stagedVault := filepath.Join(staging, "credentials.json")
			if err := os.WriteFile(stagedKey, []byte(hex.EncodeToString(fresh)+"\n"), 0o600); err != nil {
				return err
			}
			_ = os.Chmod(stagedKey, 0o600)
			if err := os.WriteFile(stagedVault, encodedVault, 0o600); err != nil {
				return err
			}
			_ = os.Chmod(stagedVault, 0o600)
			if err := renameFile(stagedKey, keyPath); err != nil {
				return err
			}
			replaced = true
			if err := renameFile(stagedVault, s.paths.CredentialsPath()); err != nil {
				return err
			}
			return nil
		}()

		if stageErr != nil {
			if replaced {
				var rollbackErr error
				if hasPrevious {
					rollbackErr = renameFile(filepath.Join(staging, "previous.key"), keyPath)
				} else {
					rollbackErr = os.Remove(keyPath)
				}
				if rollbackErr != nil {
					retainBackup = true
					return fmt.Errorf("%w: recovery files retained in %s: %v", ErrRollbackFailed, staging, rollbackErr)
				}
			}
			return fmt.Errorf("vault: master key rotation failed (vault unchanged): %w", stageErr)
		}

		if !fromEnv {
			_ = os.Unsetenv(s.paths.MasterKeyEnvVar())
		}
		source := string(MasterKeyFile)
		if fromEnv {
			source = string(MasterKeyEnv)
		}
		result = RotateResult{Rotated: true, Source: source}
		return nil
	})
	return result, err
}

func writeFileAtomic(path string, content []byte, mode os.FileMode) error {
	dir := filepath.Dir(path)
	tmpFile, err := os.CreateTemp(dir, "."+filepath.Base(path)+"-*.tmp")
	if err != nil {
		return err
	}
	tmp := tmpFile.Name()
	if _, err := tmpFile.Write(content); err != nil {
		_ = tmpFile.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := tmpFile.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Chmod(tmp, mode); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := renameFile(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func marshalCompact(v any) (string, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return "", err
	}
	return strings.TrimSuffix(buf.String(), "\n"), nil
}

func marshalIndented(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
