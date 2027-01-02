# Referência Completa de API — `github.com/promovaweb/go-sdk/runtime/proxy`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 4 tipo(s), 2 função(ões), 1 método(s), 0 constante(s), 3 variável(is)

## Pacote `proxy`

```go
import "github.com/promovaweb/go-sdk/runtime/proxy"
```

Package proxy implementa um gateway/reverse-proxy HTTP seguro para pontes de API,
com proteção anti-SSRF, injeção de credenciais sem vazamento em logs/erros,
remoção de cabeçalhos hop-by-hop e auditoria estruturada.

### Variáveis e Erros

- `ErrInvalidAuthConfig`: Erros sentinela do pacote proxy.
- `ErrInvalidTargetURL`: Erros sentinela do pacote proxy.
- `ErrPrivateHostBlocked`: Erros sentinela do pacote proxy.

### Funções

```go
func ValidateTargetURL(raw string, allowPrivate bool) error
```

- **Parâmetros:** `raw string`, `allowPrivate bool`
- **Retornos:** `error`

ValidateTargetURL valida a URL de destino e aplica bloqueio anti-SSRF quando allowPrivate é false.

### Tipos

#### `type AuditEvent` (struct)

```go
type AuditEvent struct {
	Method         string
	Path           string
	StatusCode     int
	Duration       time.Duration
	RedactedTarget string
}
```

AuditEvent representa um evento de auditoria emitido após o processamento de cada requisição.

**Campos:**

- `Method` (`string`)
- `Path` (`string`)
- `StatusCode` (`int`)
- `Duration` (`time.Duration`)
- `RedactedTarget` (`string`)

#### `type AuthType` (named)

```go
type AuthType string
```

AuthType define o mecanismo de injeção de credenciais na requisição encaminhada.

#### `type Config` (struct)

```go
type Config struct {
	TargetURL         string
	StripPrefix       string
	AuthType          AuthType
	AuthName          string
	AuthSecret        string
	AllowedMethods    []string
	Timeout           time.Duration
	MaxBodyBytes      int64
	AllowPrivateHosts bool
	OnAudit           func(AuditEvent)
}
```

Config define as opções de configuração do Proxy.

**Campos:**

- `TargetURL` (`string`)
- `StripPrefix` (`string`)
- `AuthType` (`AuthType`)
- `AuthName` (`string`)
- `AuthSecret` (`string`)
- `AllowedMethods` (`[]string`)
- `Timeout` (`time.Duration`)
- `MaxBodyBytes` (`int64`)
- `AllowPrivateHosts` (`bool`)
- `OnAudit` (`func(AuditEvent)`)

#### `type Proxy` (struct)

```go
type Proxy struct {
	cfg            Config
	target         *url.URL
	allowedMethods map[string]struct{}
	allowHeader    string
	reverseProxy   *httputil.ReverseProxy
	timeout        time.Duration
}
```

Proxy é um gateway/reverse-proxy HTTP seguro que implementa http.Handler.

**Construtores:**

```go
func New(cfg Config) (*Proxy, error)
```

- **Parâmetros:** `cfg Config`
- **Retornos:** `*Proxy`, `error`

New cria uma nova instância de Proxy validando a configuração e preparando o transporte seguro.

**Métodos:**

```go
func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request)
```

- **Parâmetros:** `w http.ResponseWriter`, `r *http.Request`

ServeHTTP implementa http.Handler, aplicando validação de método, limite de corpo,
timeout, forwarding seguro e auditoria sem vazamento de segredos.

