package supabase

import (
	"database/sql"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
)

// ConnectionMode define como a aplicação se conecta ao Postgres do Supabase.
type ConnectionMode string

const (
	// ModeDirect conecta diretamente em db.<project_ref>.supabase.co:5432.
	ModeDirect ConnectionMode = "direct"
	// ModeSessionPooler conecta via Supavisor Session Pooler (<pooler_host>:5432).
	ModeSessionPooler ConnectionMode = "session_pooler"
	// ModeTransactionPooler conecta via Supavisor Transaction Pooler (<pooler_host>:6543),
	// adicionando automaticamente parâmetros de protocolo simples para compatibilidade
	// com PgBouncer/Supavisor.
	ModeTransactionPooler ConnectionMode = "transaction_pooler"
)

const (
	defaultDirectPort            = 5432
	defaultSessionPoolerPort     = 5432
	defaultTransactionPoolerPort = 6543
	defaultDatabase              = "postgres"
	defaultSSLMode               = "require"
)

// PostgresConfig configura a montagem de DSN e abertura de conexões Postgres no Supabase.
type PostgresConfig struct {
	// Mode define o modo de conexão (padrão: ModeDirect).
	Mode ConnectionMode
	// ProjectRef é o identificador do projeto Supabase (obrigatório em ModeDirect e usado
	// como sufixo padrão do usuário postgres.<project_ref> nos modos pooler quando User é vazio).
	ProjectRef string
	// PoolerHost é o hostname do Supavisor Pooler (obrigatório em ModeSessionPooler e ModeTransactionPooler).
	PoolerHost string
	// Port sobrescreve a porta padrão (5432 em Direct/SessionPooler, 6543 em TransactionPooler).
	Port int
	// User define o usuário Postgres. Quando vazio, usa "postgres" no modo direto ou
	// "postgres.<project_ref>" nos modos pooler quando ProjectRef é informado.
	User string
	// Password define a senha do banco (obrigatória).
	Password string
	// Database define o nome do banco (padrão: "postgres").
	Database string
	// SSLMode define o parâmetro sslmode (padrão: "require").
	SSLMode string
	// ApplicationName define opcionalmente application_name na query string.
	ApplicationName string
	// Params permite parâmetros extras na query string da DSN.
	Params map[string]string
}

// BuildDSN valida a configuração e retorna a URI Postgres com escaping seguro de usuário e senha.
func (c PostgresConfig) BuildDSN() (string, error) {
	return c.buildDSN(c.Password, true)
}

// RedactedDSN retorna a URI Postgres equivalente com a senha substituída por REDACTED.
// Retorna string vazia caso a configuração esteja incompleta ou inválida.
func (c PostgresConfig) RedactedDSN() string {
	dsn, err := c.buildDSN(redactedPlaceholder, false)
	if err != nil {
		return ""
	}
	return dsn
}

func (c PostgresConfig) buildDSN(password string, requirePassword bool) (string, error) {
	mode := c.Mode
	if mode == "" {
		mode = ModeDirect
	}

	if requirePassword && c.Password == "" {
		return "", ErrMissingPassword
	}

	projectRef := strings.TrimSpace(c.ProjectRef)
	poolerHost := strings.TrimSpace(c.PoolerHost)

	var host string
	var port int
	user := strings.TrimSpace(c.User)

	switch mode {
	case ModeDirect:
		if projectRef == "" {
			return "", ErrMissingProjectRef
		}
		host = fmt.Sprintf("db.%s.supabase.co", projectRef)
		port = defaultDirectPort
		if user == "" {
			user = "postgres"
		}
	case ModeSessionPooler:
		if poolerHost == "" {
			return "", ErrMissingPoolerHost
		}
		host = poolerHost
		port = defaultSessionPoolerPort
		if user == "" {
			if projectRef != "" {
				user = "postgres." + projectRef
			} else {
				user = "postgres"
			}
		}
	case ModeTransactionPooler:
		if poolerHost == "" {
			return "", ErrMissingPoolerHost
		}
		host = poolerHost
		port = defaultTransactionPoolerPort
		if user == "" {
			if projectRef != "" {
				user = "postgres." + projectRef
			} else {
				user = "postgres"
			}
		}
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidMode, mode)
	}

	if c.Port > 0 {
		port = c.Port
	}

	database := strings.TrimSpace(c.Database)
	if database == "" {
		database = defaultDatabase
	}

	sslMode := strings.TrimSpace(c.SSLMode)
	if sslMode == "" {
		sslMode = defaultSSLMode
	}

	query := url.Values{}
	query.Set("sslmode", sslMode)

	if mode == ModeTransactionPooler {
		query.Set("default_query_exec_mode", "simple_protocol")
		query.Set("prefer_simple_protocol", "true")
	}

	if appName := strings.TrimSpace(c.ApplicationName); appName != "" {
		query.Set("application_name", appName)
	}

	for k, v := range c.Params {
		key := strings.TrimSpace(k)
		if key == "" {
			continue
		}
		query.Set(key, v)
	}

	u := &url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(user, password),
		Host:     net.JoinHostPort(host, strconv.Itoa(port)),
		Path:     "/" + database,
		RawQuery: query.Encode(),
	}

	return u.String(), nil
}

// OpenPostgres monta a DSN a partir de cfg e abre um *sql.DB usando o driver informado
// (por exemplo "pgx", "postgres" do lib/pq ou um driver registrado para testes).
// O *sql.DB retornado é compatível com db.Migrator, db.WithTx e db.HealthCheck.
func OpenPostgres(driverName string, cfg PostgresConfig) (*sql.DB, error) {
	driver := strings.TrimSpace(driverName)
	if driver == "" {
		return nil, ErrMissingDriverName
	}

	dsn, err := cfg.BuildDSN()
	if err != nil {
		return nil, err
	}

	conn, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, fmt.Errorf("supabase: open postgres (%s): %s", driver, redactSecrets(err.Error(), cfg.Password))
	}
	return conn, nil
}
