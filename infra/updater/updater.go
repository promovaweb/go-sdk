package updater

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

var (
	// ErrChecksumMismatch is returned when the downloaded binary SHA-256 does not match ReleaseInfo.SHA256.
	ErrChecksumMismatch = errors.New("updater: sha256 checksum mismatch")
	// ErrMissingChecksum is returned when ReleaseInfo.SHA256 is empty (fail-closed).
	ErrMissingChecksum = errors.New("updater: missing required sha256 checksum")
	// ErrInvalidSignature is returned when Ed25519 signature verification fails or the signature is missing/malformed.
	ErrInvalidSignature = errors.New("updater: invalid ed25519 signature")
	// ErrMissingPublicKey is returned when signature verification is required but no Ed25519 public key was configured.
	ErrMissingPublicKey = errors.New("updater: missing ed25519 public key")
	// ErrInvalidTargetPath is returned when ApplyOptions.TargetPath is empty.
	ErrInvalidTargetPath = errors.New("updater: target path is required")
)

// Option configures an Updater.
type Option func(*Updater)

// WithPublicKey configures the Ed25519 public key used to verify downloaded binaries.
// When a public key is configured, signature verification is mandatory (fail-closed).
func WithPublicKey(pub ed25519.PublicKey) Option {
	return func(u *Updater) {
		if len(pub) > 0 {
			cp := make(ed25519.PublicKey, len(pub))
			copy(cp, pub)
			u.publicKey = cp
			u.requireSignature = true
		}
	}
}

// WithRequireSignature enforces Ed25519 signature verification even if no key was set yet.
func WithRequireSignature(require bool) Option {
	return func(u *Updater) {
		u.requireSignature = require
	}
}

// WithHTTPClient sets the HTTP client used to download release artifacts.
func WithHTTPClient(client *http.Client) Option {
	return func(u *Updater) {
		if client != nil {
			u.httpClient = client
		}
	}
}

// WithChannel sets the default release channel ("stable" or "prerelease").
func WithChannel(channel string) Option {
	return func(u *Updater) {
		if channel != "" {
			u.channel = normalizeChannel(channel, ChannelStable)
		}
	}
}

// UpdateCheck describes the result of checking a ReleaseSource against the current version.
type UpdateCheck struct {
	CurrentVersion  string      `json:"current_version"`
	LatestVersion   string      `json:"latest_version"`
	UpdateAvailable bool        `json:"update_available"`
	Release         ReleaseInfo `json:"release"`
}

// ApplyOptions configures how a release artifact is downloaded and installed.
type ApplyOptions struct {
	TargetPath string
	DryRun     bool
	OnProgress func(downloaded, total int64)
}

// ApplyResult summarizes a completed or dry-run binary update.
type ApplyResult struct {
	NewVersion        string `json:"new_version"`
	TargetPath        string `json:"target_path"`
	BackupPath        string `json:"backup_path,omitempty"`
	SHA256            string `json:"sha256"`
	BytesDownloaded   int64  `json:"bytes_downloaded"`
	SignatureVerified bool   `json:"signature_verified"`
	DryRun            bool   `json:"dry_run"`
}

// Updater checks for new releases, verifies SHA-256 and optional/required Ed25519
// signatures, and atomically replaces the target binary with automatic rollback.
type Updater struct {
	source           ReleaseSource
	httpClient       *http.Client
	publicKey        ed25519.PublicKey
	requireSignature bool
	channel          string
}

// New creates a new Updater backed by source.
func New(source ReleaseSource, opts ...Option) *Updater {
	u := &Updater{
		source:     source,
		httpClient: http.DefaultClient,
		channel:    ChannelStable,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(u)
		}
	}
	return u
}

// CheckUpdate queries the ReleaseSource and compares the latest version against currentVersion.
func (u *Updater) CheckUpdate(ctx context.Context, currentVersion string) (*UpdateCheck, error) {
	if u.source == nil {
		return nil, errors.New("updater: release source is required")
	}
	cur, err := ParseSemver(currentVersion)
	if err != nil {
		return nil, err
	}
	rel, err := u.source.Latest(ctx, u.channel)
	if err != nil {
		return nil, err
	}
	latest, err := ParseSemver(rel.Version)
	if err != nil {
		return nil, err
	}

	return &UpdateCheck{
		CurrentVersion:  currentVersion,
		LatestVersion:   rel.Version,
		UpdateAvailable: latest.Compare(cur) > 0,
		Release:         rel,
	}, nil
}

// Apply downloads release.DownloadURL to a temporary file in the same directory
// as opts.TargetPath, verifies the mandatory SHA-256 checksum and Ed25519
// signature (when configured or required), and atomically replaces
// opts.TargetPath with a .old backup and automatic rollback on failure.
func (u *Updater) Apply(ctx context.Context, release ReleaseInfo, opts ApplyOptions) (ApplyResult, error) {
	if strings.TrimSpace(opts.TargetPath) == "" {
		return ApplyResult{}, ErrInvalidTargetPath
	}
	expectedSHA := strings.ToLower(strings.TrimSpace(release.SHA256))
	if expectedSHA == "" {
		return ApplyResult{}, ErrMissingChecksum
	}
	if u.requireSignature && len(u.publicKey) != ed25519.PublicKeySize {
		return ApplyResult{}, ErrMissingPublicKey
	}

	dir := filepath.Dir(opts.TargetPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return ApplyResult{}, err
	}

	tmpFile, err := os.CreateTemp(dir, ".updater-*.tmp")
	if err != nil {
		return ApplyResult{}, err
	}
	tmpPath := tmpFile.Name()
	cleanupTmp := true
	defer func() {
		if cleanupTmp {
			_ = os.Remove(tmpPath)
		}
	}()

	gotSHA, downloaded, err := u.downloadAndHash(ctx, release.DownloadURL, tmpFile, opts.OnProgress)
	if closeErr := tmpFile.Close(); err == nil && closeErr != nil {
		err = closeErr
	}
	if err != nil {
		return ApplyResult{}, err
	}

	if subtle.ConstantTimeCompare([]byte(gotSHA), []byte(expectedSHA)) != 1 {
		return ApplyResult{}, fmt.Errorf("%w: got %s want %s", ErrChecksumMismatch, gotSHA, expectedSHA)
	}

	sigVerified := false
	if u.requireSignature || len(u.publicKey) == ed25519.PublicKeySize {
		if err := u.verifySignature(tmpPath, release.SignatureHex); err != nil {
			return ApplyResult{}, err
		}
		sigVerified = true
	}

	result := ApplyResult{
		NewVersion:        release.Version,
		TargetPath:        opts.TargetPath,
		SHA256:            gotSHA,
		BytesDownloaded:   downloaded,
		SignatureVerified: sigVerified,
		DryRun:            opts.DryRun,
	}

	if opts.DryRun {
		return result, nil
	}

	mode := os.FileMode(0o755)
	targetExists := false
	if info, err := os.Stat(opts.TargetPath); err == nil {
		targetExists = true
		mode = info.Mode().Perm()
	}
	if err := os.Chmod(tmpPath, mode); err != nil {
		return ApplyResult{}, err
	}

	backupPath := opts.TargetPath + ".old"
	if targetExists {
		_ = os.Remove(backupPath)
		if err := os.Rename(opts.TargetPath, backupPath); err != nil {
			return ApplyResult{}, fmt.Errorf("updater: backup existing binary: %w", err)
		}
	}

	if err := os.Rename(tmpPath, opts.TargetPath); err != nil {
		// Automatic rollback if swapping the new binary into place fails.
		if targetExists {
			_ = os.Rename(backupPath, opts.TargetPath)
		}
		return ApplyResult{}, fmt.Errorf("updater: replace target binary: %w", err)
	}

	cleanupTmp = false
	if targetExists {
		result.BackupPath = backupPath
	}
	return result, nil
}

func (u *Updater) downloadAndHash(ctx context.Context, url string, dst io.Writer, onProgress func(downloaded, total int64)) (string, int64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", 0, err
	}
	resp, err := u.httpClient.Do(req)
	if err != nil {
		return "", 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", 0, fmt.Errorf("updater: download returned status %d", resp.StatusCode)
	}

	hasher := sha256.New()
	total := resp.ContentLength
	var downloaded int64
	buf := make([]byte, 32*1024)

	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			chunk := buf[:n]
			if _, err := dst.Write(chunk); err != nil {
				return "", downloaded, err
			}
			hasher.Write(chunk)
			downloaded += int64(n)
			if onProgress != nil {
				onProgress(downloaded, total)
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return "", downloaded, readErr
		}
	}

	return hex.EncodeToString(hasher.Sum(nil)), downloaded, nil
}

func (u *Updater) verifySignature(path, sigHex string) error {
	sigHex = strings.TrimSpace(sigHex)
	if sigHex == "" {
		return fmt.Errorf("%w: empty signature", ErrInvalidSignature)
	}
	sig, err := hex.DecodeString(sigHex)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return fmt.Errorf("%w: malformed hex signature", ErrInvalidSignature)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if !ed25519.Verify(u.publicKey, data, sig) {
		return ErrInvalidSignature
	}
	return nil
}
