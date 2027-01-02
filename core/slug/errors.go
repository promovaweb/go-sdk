package slug

import "errors"

var (
	// ErrEmptySlug indica que o slug gerado ou informado está vazio.
	ErrEmptySlug = errors.New("slug: empty slug")

	// ErrInvalidSlug indica que o slug não atende às regras de formato ou tamanho.
	ErrInvalidSlug = errors.New("slug: invalid slug format")

	// ErrReservedSlug indica que o slug corresponde a uma palavra reservada.
	ErrReservedSlug = errors.New("slug: reserved word")

	// ErrMaxAttemptsExceeded indica que o limite de tentativas para encontrar
	// um slug único foi excedido.
	ErrMaxAttemptsExceeded = errors.New("slug: max uniqueness attempts exceeded")

	// ErrInvalidIdentifier indica que um identificador SQL (tabela ou coluna)
	// não atende ao padrão seguro ^[a-zA-Z_][a-zA-Z0-9_]*$.
	ErrInvalidIdentifier = errors.New("slug: invalid SQL identifier")
)
