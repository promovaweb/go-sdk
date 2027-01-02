# `proxy`

Módulo independente (`github.com/promovaweb/go-sdk/runtime/proxy`, Go 1.27, biblioteca padrão pura) para gateway e reverse-proxy HTTP seguro com bloqueio anti-SSRF por padrão, injeção de credenciais sem vazamento e hook de auditoria.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/runtime/proxy
```

## Quando usar e integrações

Use `runtime/proxy` quando sua aplicação precisar encaminhar requisições para APIs externas sem expor segredos ao cliente chamador nem abrir vetor de SSRF.

- **`runtime/router`**: monte o `*proxy.Proxy` sob um prefixo de grupo (ex.: `/ext/`) protegido por middlewares de autenticação e tenant.
- **`runtime/events`**: publique eventos de auditoria recebidos em `OnAudit` para monitoramento em tempo real.
- **`core/tenant`**: combine com middleware de tenant para isolar logs de saída por conta.

## Exemplo completo de uso

```go
package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/promovaweb/go-sdk/runtime/proxy"
)

func main() {
	// Validação prévia anti-SSRF
	if err := proxy.ValidateTargetURL("http://127.0.0.1:8080", false); err != nil {
		fmt.Println("bloqueado como esperado:", err)
	}

	gw, err := proxy.New(proxy.Config{
		TargetURL:      "https://api.example.com/v1",
		StripPrefix:    "/ext",
		AuthType:       proxy.AuthBearer,
		AuthSecret:     "tok_super_secreto",
		AllowedMethods: []string{http.MethodGet, http.MethodPost},
		Timeout:        15 * time.Second,
		MaxBodyBytes:   1 << 20, // 1 MiB
		OnAudit: func(ev proxy.AuditEvent) {
			log.Printf("audit method=%s path=%s status=%d dur=%s target=%s",
				ev.Method, ev.Path, ev.StatusCode, ev.Duration, ev.RedactedTarget)
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.Handle("/ext/", gw)
	log.Fatal(http.ListenAndServe(":8080", mux))
}
```

## Segurança em camadas

- **Anti-SSRF na criação**: `ValidateTargetURL` bloqueia esquemas fora de `http`/`https`, `localhost`, `.localhost`, `.local`, `.internal`, IPs privados (RFC 1918), *loopback* (`127.0.0.1`, `::1`), *link-local*/metadados (`169.254.169.254`), multicast, unspecified e CGNAT (`100.64.0.0/10`).
- **Anti-SSRF no dial**: o transporte interno revalida os endereços resolvidos por DNS quando `AllowPrivateHosts == false`, mitigando *DNS rebinding*.
- **Proxy de ambiente desativado**: o `http.Transport` usa `Proxy: nil` para impedir desvio acidental via `HTTP_PROXY`.
- **Remoção de *hop-by-hop headers***: remove `Connection`, `Keep-Alive`, `Proxy-Authenticate`, `Proxy-Authorization`, `Te`, `Trailer`, `Transfer-Encoding` e `Upgrade`.
- **Auditoria segura**: `RedactedTarget` nunca inclui `AuthSecret` nem query strings sensíveis.

## API principal

### Constantes de autenticação (`AuthType`)

- `AuthNone` (`"none"`) — sem autenticação injetada.
- `AuthBearer` (`"bearer"`) — `Authorization: Bearer <AuthSecret>`.
- `AuthHeader` (`"header"`) — cabeçalho customizado `AuthName: AuthSecret`.
- `AuthQuery` (`"query"`) — parâmetro de query `AuthName=AuthSecret`.

### Erros sentinela

- `ErrInvalidTargetURL` — URL vazia, malformada, sem host ou com esquema inválido.
- `ErrPrivateHostBlocked` — host privado, *loopback*, *link-local* ou reservado bloqueado.
- `ErrInvalidAuthConfig` — `AuthType` desconhecido ou `AuthName`/`AuthSecret` ausentes.

### Tipos e funções

- `Config`:
  - `TargetURL string`, `StripPrefix string`
  - `AuthType AuthType`, `AuthName string`, `AuthSecret string`
  - `AllowedMethods []string` (responde `405` com header `Allow` quando não permitido)
  - `Timeout time.Duration` (padrão `30s`)
  - `MaxBodyBytes int64`
  - `AllowPrivateHosts bool` (padrão `false`; use `true` apenas em testes ou ambientes controlados)
  - `OnAudit func(AuditEvent)`
- `AuditEvent`: `{Method, Path, StatusCode, Duration, RedactedTarget}`
- `ValidateTargetURL(raw string, allowPrivate bool) error`
- `New(cfg Config) (*Proxy, error)` — implementa `http.Handler`.

## Persistência e verificação

Módulo *stateless* (sem migrations SQL nem `SQLStore`).

```bash
cd runtime/proxy && go test -race ./...
```

Em testes offline, use `httptest.NewServer` com `AllowPrivateHosts: true` apenas no teste para validar headers, `StripPrefix`, `AllowedMethods` e `AuditEvent`.

## Links

- README: https://github.com/promovaweb/go-sdk/blob/main/runtime/proxy/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/proxy.md
