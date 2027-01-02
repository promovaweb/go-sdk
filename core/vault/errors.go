// Package vault provides application configuration path resolution, AES-256-GCM
// encrypted multi-profile credential storage with atomic writes and key
// rotation, and validated TOML settings persistence.
package vault

import "errors"

var (
	// ErrInvalidAppName indicates that an application name is empty or contains unsafe characters.
	ErrInvalidAppName = errors.New("vault: invalid application name")
	// ErrInvalidName indicates that a credential or profile name failed validation.
	ErrInvalidName = errors.New("vault: invalid credential name")
	// ErrEmptyValue indicates that a credential value cannot be empty.
	ErrEmptyValue = errors.New("vault: credential value cannot be empty")
	// ErrNotFound indicates that a requested credential does not exist in the vault.
	ErrNotFound = errors.New("vault: credential not found")
	// ErrMissingMasterKey indicates that no master key is available in the environment or on disk.
	ErrMissingMasterKey = errors.New("vault: master key not found")
	// ErrInvalidMasterKey indicates that a master key is malformed or has an invalid length.
	ErrInvalidMasterKey = errors.New("vault: invalid master key")
	// ErrDecryptionFailed indicates that the vault could not be decrypted with the supplied key.
	ErrDecryptionFailed = errors.New("vault: decryption failed")
	// ErrInvalidEnvelope indicates that the credentials file is not a valid encrypted envelope.
	ErrInvalidEnvelope = errors.New("vault: invalid encrypted envelope")
	// ErrVaultLocked indicates that the vault lock could not be acquired before the timeout.
	ErrVaultLocked = errors.New("vault: locked by another process")
	// ErrVaultNotFound indicates that credentials.json does not exist when required (e.g. rotation).
	ErrVaultNotFound = errors.New("vault: credentials file not found")
	// ErrRollbackFailed indicates that rolling back a failed key rotation did not succeed.
	ErrRollbackFailed = errors.New("vault: key rotation rollback failed")
	// ErrInvalidSettings indicates that settings.toml content or values failed validation.
	ErrInvalidSettings = errors.New("vault: invalid settings")
)
