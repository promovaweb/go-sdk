package oauth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	"golang.org/x/crypto/argon2"
)

const (
	// argonMemory is the Argon2id memory parameter in KiB (64 MiB).
	argonMemory uint32 = 64 * 1024
	// argonTime is the Argon2id iteration count.
	argonTime uint32 = 3
	// argonThreads is the Argon2id parallelism factor.
	argonThreads uint8 = 4
	// argonKeyLen is the Argon2id derived key length in bytes.
	argonKeyLen uint32 = 32
	// minPasswordLen is the minimum accepted password length for local accounts.
	minPasswordLen = 8
)

var (
	// dummyHashOnce lazily computes dummyHash with the exact same Argon2id parameters
	// so failed lookups for nonexistent users take the same time as existing users.
	dummyHashOnce sync.Once
	// dummyHash is a valid Argon2id hash used for constant-time unknown-user verification.
	dummyHash string
)

// getDummyPasswordHash returns a precomputed Argon2id hash with identical
// parameters to real user hashes.
func getDummyPasswordHash() string {
	dummyHashOnce.Do(func() {
		dummyHash, _ = HashPassword("dummy-constant-time-password")
	})
	return dummyHash
}

// HashPassword hashes password with Argon2id and a fresh 16-byte random salt.
func HashPassword(password string) (string, error) {
	if len(password) < minPasswordLen {
		return "", fmt.Errorf("oauth: password must be at least %d characters", minPasswordLen)
	}
	salt := make([]byte, 16)
	_, _ = rand.Read(salt)
	hash := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	return fmt.Sprintf(
		"$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		argonMemory,
		argonTime,
		argonThreads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash),
	), nil
}

// VerifyPassword compares password against an encoded Argon2id hash in constant time.
func VerifyPassword(password, encodedHash string) bool {
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false
	}
	var memory, iterations uint32
	var threads uint8
	for _, kv := range strings.Split(parts[3], ",") {
		pair := strings.SplitN(kv, "=", 2)
		if len(pair) != 2 {
			return false
		}
		v, err := strconv.ParseUint(pair[1], 10, 32)
		if err != nil {
			return false
		}
		switch pair[0] {
		case "m":
			memory = uint32(v)
		case "t":
			iterations = uint32(v)
		case "p":
			if v == 0 || v > 255 {
				return false
			}
			threads = uint8(v)
		}
	}
	if memory == 0 || iterations == 0 || threads == 0 {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false
	}
	expected, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(expected) == 0 || len(expected) > 1024 {
		return false
	}
	derived := argon2.IDKey([]byte(password), salt, iterations, memory, threads, uint32(len(expected))) //nolint:gosec // length is bounded to <= 1024 above
	return subtle.ConstantTimeCompare(derived, expected) == 1
}

// CreateUser creates a new local user with an Argon2id password hash in store.
// It never accepts an empty or default password.
func CreateUser(ctx context.Context, store auth.Store, username, password string) (auth.UserRecord, error) {
	cleanUser := strings.ToLower(strings.TrimSpace(username))
	if cleanUser == "" {
		return auth.UserRecord{}, errors.New("oauth: username must not be empty")
	}
	hash, err := HashPassword(password)
	if err != nil {
		return auth.UserRecord{}, err
	}
	subSecret := auth.RandomSecret(12)
	rec := auth.UserRecord{
		Subject:      "usr_" + subSecret,
		Username:     cleanUser,
		PasswordHash: hash,
		CreatedAt:    time.Now().UTC(),
	}
	if err := store.SaveUser(ctx, rec); err != nil {
		return auth.UserRecord{}, err
	}
	return rec, nil
}

// ChangePassword replaces username's password hash and immediately revokes all
// browser sessions and active OAuth grants belonging to that user.
func ChangePassword(ctx context.Context, store auth.Store, username, newPassword string, now time.Time) error {
	user, err := store.GetUser(ctx, username)
	if err != nil {
		return err
	}
	hash, err := HashPassword(newPassword)
	if err != nil {
		return err
	}
	if err := store.UpdateUserPassword(ctx, user.Username, hash); err != nil {
		return err
	}
	if err := store.RevokeUserSessions(ctx, user.Subject); err != nil {
		return err
	}
	return store.RevokeUserGrants(ctx, user.Subject, now)
}

// DisableUser disables login for username and immediately revokes all browser
// sessions, active OAuth grants, and active API keys belonging to that user.
func DisableUser(ctx context.Context, store auth.Store, username string, now time.Time) error {
	user, err := store.GetUser(ctx, username)
	if err != nil {
		return err
	}
	if err = store.SetUserDisabled(ctx, user.Username, true); err != nil {
		return err
	}
	if err = store.RevokeUserSessions(ctx, user.Subject); err != nil {
		return err
	}
	if err = store.RevokeUserGrants(ctx, user.Subject, now); err != nil {
		return err
	}
	keys, err := store.ListAPIKeys(ctx, user.Subject)
	if err != nil {
		return err
	}
	for _, k := range keys {
		if k.RevokedAt.IsZero() {
			if err = store.RevokeAPIKey(ctx, k.ID, now); err != nil {
				return err
			}
		}
	}
	return nil
}

// EnsureUser returns the existing local user record for username or creates it
// with password when it does not exist yet. The boolean reports whether a new
// user was created.
func EnsureUser(ctx context.Context, store auth.Store, username, password string) (auth.UserRecord, bool, error) {
	cleanUser := strings.ToLower(strings.TrimSpace(username))
	if cleanUser == "" {
		return auth.UserRecord{}, false, errors.New("oauth: username must not be empty")
	}
	existing, err := store.GetUser(ctx, cleanUser)
	if err == nil {
		return existing, false, nil
	}
	if !errors.Is(err, auth.ErrNotFound) {
		return auth.UserRecord{}, false, err
	}
	created, err := CreateUser(ctx, store, cleanUser, password)
	if err != nil {
		return auth.UserRecord{}, false, err
	}
	return created, true, nil
}

// BootstrapUserFromEnv creates the initial local user from userEnv and passEnv
// when store has no users yet. If users already exist, it does nothing.
func BootstrapUserFromEnv(ctx context.Context, store auth.Store, userEnv, passEnv string) (bool, error) {
	count, err := store.CountUsers(ctx)
	if err != nil {
		return false, err
	}
	if count > 0 {
		return false, nil
	}
	username := strings.TrimSpace(os.Getenv(userEnv))
	password := os.Getenv(passEnv)
	if username == "" || password == "" {
		return false, fmt.Errorf("oauth: no users exist; set %s and %s or create a user with CreateUser", userEnv, passEnv)
	}
	if _, err := CreateUser(ctx, store, username, password); err != nil {
		return false, err
	}
	return true, nil
}
