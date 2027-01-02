# `proxy`

Módulo independente (`github.com/promovaweb/go-sdk/runtime/proxy`, Go 1.27, zero dependências externas) para gateway/reverse-proxy HTTP seguro em pontes de API.

## API Principal

- **Validação anti-SSRF:** `proxy.ValidateTargetURL(raw string, allowPrivate bool) error` bloqueia esquemas fora de `http`/`https`, `localhost`/`*.local`/`*.internal`, *loopback* (`127.0.0.1`, `::1`), RFC 1918, *link-local*/metadados (`169.254.169.254`) e CGNAT quando `allowPrivate == false`.
- **Criação:** `proxy.New(cfg proxy.Config) (*proxy.Proxy, error)` implementa `http.Handler`.
- **Configuração (`proxy.Config`):**
  - `TargetURL`, `StripPrefix`
  - `AuthType` (`AuthNone`, `AuthBearer`, `AuthHeader`, `AuthQuery`), `AuthName`, `AuthSecret`
  - `AllowedMethods` (retorna `405` com `Allow` para métodos não listados)
  - `Timeout` (padrão `30s`), `MaxBodyBytes`
  - `AllowPrivateHosts` (padrão `false`; usar `true` apenas em testes/ambientes controlados)
  - `OnAudit func(AuditEvent)`
- **Auditoria:** `proxy.AuditEvent{Method, Path, StatusCode, Duration, RedactedTarget}` — nunca expõe `AuthSecret` nem query strings sensíveis.
- **Erros sentinela:** `ErrInvalidTargetURL`, `ErrPrivateHostBlocked`, `ErrInvalidAuthConfig`.
