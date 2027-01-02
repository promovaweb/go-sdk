package slug

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Checker verifica se um slug já está em uso em um repositório ou banco de dados.
type Checker interface {
	Exists(ctx context.Context, slug string) (bool, error)
}

// CheckerFunc adapta uma função comum para implementar a interface Checker.
type CheckerFunc func(ctx context.Context, slug string) (bool, error)

// Exists chama a função subjacente.
func (f CheckerFunc) Exists(ctx context.Context, slug string) (bool, error) {
	return f(ctx, slug)
}

// GenerateUnique gera um slug único consultando o Checker informado.
// Em caso de colisão, aplica CollisionSequential (ex.: post-2, post-3) ou
// CollisionRandomSuffix (ex.: post-k7x9) até MaxAttempts (padrão 20).
func (g *Generator) GenerateUnique(ctx context.Context, input string, checker Checker) (string, error) {
	if checker == nil {
		return "", errors.New("slug: checker cannot be nil")
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}

	if g.cfg.mode == ModeRandom {
		for attempt := 0; attempt < g.cfg.maxAttempts; attempt++ {
			if err := ctx.Err(); err != nil {
				return "", err
			}
			candidate, err := g.generateRandom()
			if err != nil {
				return "", err
			}
			exists, err := checker.Exists(ctx, candidate)
			if err != nil {
				return "", err
			}
			if !exists {
				return candidate, nil
			}
		}
		return "", ErrMaxAttemptsExceeded
	}

	base, err := g.Generate(input)
	if err != nil {
		return "", err
	}

	exists, err := checker.Exists(ctx, base)
	if err != nil {
		return "", err
	}
	if !exists {
		return base, nil
	}

	sepStr := string(g.cfg.separator)
	for attempt := 1; attempt <= g.cfg.maxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return "", err
		}

		var suffix string
		switch g.cfg.collisionStrategy {
		case CollisionRandomSuffix:
			suffix, err = RandomCode(g.cfg.suffixLength, g.cfg.alphabet)
			if err != nil {
				return "", err
			}
		default:
			suffix = strconv.Itoa(attempt + 1)
		}

		candidate := joinWithMaxLength(base, suffix, sepStr, g.cfg.maxLength)
		if _, reserved := g.cfg.reserved[strings.ToLower(candidate)]; reserved {
			continue
		}

		exists, err := checker.Exists(ctx, candidate)
		if err != nil {
			return "", err
		}
		if !exists {
			return candidate, nil
		}
	}

	return "", ErrMaxAttemptsExceeded
}

func joinWithMaxLength(base, suffix, sep string, maxLength int) string {
	if maxLength > 0 {
		allowedBase := maxLength - len(sep) - len(suffix)
		if allowedBase > 0 && len(base) > allowedBase {
			base = strings.TrimRight(base[:allowedBase], sep)
		}
	}
	return base + sep + suffix
}

// PlaceholderStyle define o formato dos placeholders SQL em SQLChecker.
type PlaceholderStyle int

const (
	// PlaceholderQuestion usa '?' (ex.: SQLite, MySQL).
	PlaceholderQuestion PlaceholderStyle = iota
	// PlaceholderDollar usa '$1', '$2', ... (ex.: PostgreSQL).
	PlaceholderDollar
)

var validSQLIdentifier = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

func validateSQLIdentifier(name string) error {
	if !validSQLIdentifier.MatchString(name) {
		return fmt.Errorf("%w: %q", ErrInvalidIdentifier, name)
	}
	return nil
}

// SQLOption configura o SQLChecker.
type SQLOption func(*SQLChecker) error

// WithTenantFilter adiciona filtro por coluna de tenant à consulta de unicidade.
func WithTenantFilter(tenantCol, tenantID string) SQLOption {
	return func(c *SQLChecker) error {
		if err := validateSQLIdentifier(tenantCol); err != nil {
			return err
		}
		c.tenantCol = tenantCol
		c.tenantID = tenantID
		c.hasTenant = true
		return nil
	}
}

// WithExcludeID ignora o registro com o ID informado (útil ao atualizar um registro).
func WithExcludeID(idCol string, id any) SQLOption {
	return func(c *SQLChecker) error {
		if err := validateSQLIdentifier(idCol); err != nil {
			return err
		}
		c.idCol = idCol
		c.excludeID = id
		c.hasExclude = true
		return nil
	}
}

// WithPlaceholderStyle define o estilo de placeholder SQL (? ou $1).
func WithPlaceholderStyle(style PlaceholderStyle) SQLOption {
	return func(c *SQLChecker) error {
		c.placeholder = style
		return nil
	}
}

// SQLChecker verifica unicidade de slugs diretamente em um *sql.DB,
// validando estritamente todos os identificadores SQL contra SQL injection.
type SQLChecker struct {
	db          *sql.DB
	table       string
	column      string
	tenantCol   string
	tenantID    string
	hasTenant   bool
	idCol       string
	excludeID   any
	hasExclude  bool
	placeholder PlaceholderStyle
}

// NewSQLChecker cria um SQLChecker validando tabela, coluna e opções SQL.
func NewSQLChecker(db *sql.DB, table, column string, opts ...SQLOption) (*SQLChecker, error) {
	if db == nil {
		return nil, errors.New("slug: sql.DB cannot be nil")
	}
	if err := validateSQLIdentifier(table); err != nil {
		return nil, err
	}
	if err := validateSQLIdentifier(column); err != nil {
		return nil, err
	}

	c := &SQLChecker{
		db:          db,
		table:       table,
		column:      column,
		placeholder: PlaceholderQuestion,
	}
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		if err := opt(c); err != nil {
			return nil, err
		}
	}
	return c, nil
}

// BuildQuery monta a consulta SQL parametrizada e a lista de argumentos.
func (c *SQLChecker) BuildQuery(slug string) (string, []any) {
	var b strings.Builder
	args := make([]any, 0, 3)
	argIdx := 1

	nextPlaceholder := func() string {
		if c.placeholder == PlaceholderDollar {
			p := "$" + strconv.Itoa(argIdx)
			argIdx++
			return p
		}
		return "?"
	}

	b.WriteString("SELECT 1 FROM ")
	b.WriteString(c.table)
	b.WriteString(" WHERE ")
	b.WriteString(c.column)
	b.WriteString(" = ")
	b.WriteString(nextPlaceholder())
	args = append(args, slug)

	if c.hasTenant {
		b.WriteString(" AND ")
		b.WriteString(c.tenantCol)
		b.WriteString(" = ")
		b.WriteString(nextPlaceholder())
		args = append(args, c.tenantID)
	}

	if c.hasExclude {
		b.WriteString(" AND ")
		b.WriteString(c.idCol)
		b.WriteString(" <> ")
		b.WriteString(nextPlaceholder())
		args = append(args, c.excludeID)
	}

	b.WriteString(" LIMIT 1")
	return b.String(), args
}

// Exists retorna true se o slug já existir na tabela configurada.
func (c *SQLChecker) Exists(ctx context.Context, slug string) (bool, error) {
	query, args := c.BuildQuery(slug)
	var dummy int
	err := c.db.QueryRowContext(ctx, query, args...).Scan(&dummy)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}
