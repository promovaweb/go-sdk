package tempdir

import "errors"

var (
	// ErrQuotaExceeded indica que uma operação ultrapassaria MaxScopeBytes ou MaxTotalBytes.
	ErrQuotaExceeded = errors.New("tempdir: quota exceeded")

	// ErrPathTraversal indica uma tentativa de acessar caminho fora do diretório do escopo.
	ErrPathTraversal = errors.New("tempdir: path traversal detected")

	// ErrScopeClosed indica que o escopo já foi fechado e não aceita novas operações.
	ErrScopeClosed = errors.New("tempdir: scope is closed")

	// ErrInvalidConfig indica configuração inválida fornecida ao Manager ou Scope.
	ErrInvalidConfig = errors.New("tempdir: invalid configuration")
)
