package db

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

const maxTenantIDLength = 128

// TenantScope holds a validated tenant identifier for executing tenant-scoped
// database transactions in a fail-closed manner.
type TenantScope struct {
	tenantID string
}

// NewTenantScope validates tenantID and returns a TenantScope.
func NewTenantScope(tenantID string) (TenantScope, error) {
	valid, err := RequireTenant(tenantID)
	if err != nil {
		return TenantScope{}, err
	}
	return TenantScope{tenantID: valid}, nil
}

// TenantID returns the validated tenant identifier.
func (s TenantScope) TenantID() string {
	return s.tenantID
}

// Exec runs fn inside a database transaction scoped to the validated tenant.
// If the TenantScope was not properly initialized with a valid tenant ID, it
// fails closed without opening a transaction.
func (s TenantScope) Exec(
	ctx context.Context,
	conn *sql.DB,
	fn func(ctx context.Context, tx *sql.Tx, tenantID string) error,
) error {
	return WithTenantScope(ctx, conn, s.tenantID, fn)
}

// RequireTenant validates tenantID in a fail-closed manner. It rejects empty
// identifiers, lengths exceeding 128 characters, path traversal sequences, and
// characters outside [a-zA-Z0-9._-].
func RequireTenant(tenantID string) (string, error) {
	if tenantID == "" {
		return "", ErrMissingTenant
	}
	if len(tenantID) > maxTenantIDLength {
		return "", fmt.Errorf("%w: exceeds maximum length of %d characters", ErrInvalidTenant, maxTenantIDLength)
	}
	if tenantID == "." || tenantID == ".." || strings.Contains(tenantID, "..") {
		return "", fmt.Errorf("%w: path traversal sequence is not allowed", ErrInvalidTenant)
	}
	for i := 0; i < len(tenantID); i++ {
		c := tenantID[i]
		isAlphaNum := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
		isAllowedPunct := c == '.' || c == '_' || c == '-'
		if !isAlphaNum && !isAllowedPunct {
			return "", fmt.Errorf("%w: contains disallowed character %q", ErrInvalidTenant, c)
		}
	}
	return tenantID, nil
}

// WithTenantScope validates tenantID and executes fn inside a transaction,
// passing the validated tenantID to fn. Validation happens before opening any
// transaction (fail-closed).
func WithTenantScope(
	ctx context.Context,
	conn *sql.DB,
	tenantID string,
	fn func(ctx context.Context, tx *sql.Tx, tenantID string) error,
) error {
	validTenant, err := RequireTenant(tenantID)
	if err != nil {
		return err
	}
	if conn == nil {
		return ErrNilDB
	}
	if fn == nil {
		return ErrNilFunc
	}

	return WithTx(ctx, conn, nil, func(txCtx context.Context, tx *sql.Tx) error {
		return fn(txCtx, tx, validTenant)
	})
}
