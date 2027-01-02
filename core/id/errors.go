package id

import "errors"

var (
	// ErrInvalidULID indica que a string ou sequência de bytes não representa um ULID válido.
	ErrInvalidULID = errors.New("id: invalid ULID")

	// ErrInvalidUUID indica que a string ou sequência de bytes não representa um UUID válido.
	ErrInvalidUUID = errors.New("id: invalid UUID")

	// ErrInvalidPrefix indica que o prefixo não atende ao padrão ^[a-z][a-z0-9]{1,15}$.
	ErrInvalidPrefix = errors.New("id: invalid prefix")

	// ErrInvalidPrefixID indica que o valor não está no formato válido <prefix>_<ulid>.
	ErrInvalidPrefixID = errors.New("id: invalid prefixed ID")

	// ErrPrefixMismatch indica que o prefixo do identificador diverge do esperado.
	ErrPrefixMismatch = errors.New("id: prefix mismatch")

	// ErrEntropyOverflow indica que os 80 bits de entropia do ULID estouraram no mesmo milissegundo.
	ErrEntropyOverflow = errors.New("id: ULID entropy overflow")
)
