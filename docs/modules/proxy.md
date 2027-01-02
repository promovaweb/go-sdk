# `runtime/proxy` — Gateway / Reverse Proxy Anti-SSRF

## Visão Geral e Casos de Uso

O pacote `runtime/proxy` implementa um gateway e reverse-proxy HTTP seguro com **bloqueio anti-SSRF por padrão**, injeção de credenciais sem vazamento (`bearer`, `header`, `query`), remoção de cabeçalhos *hop-by-hop* (RFC 9110), lista de métodos permitidos e hook de auditoria (`AuditEvent`). É **stdlib pura**.

- **Termfy Go**: atua como ponte local segura para APIs externas sem expor segredos ao cliente chamador.
- **Full-Stack Go**: encapsula chamadas de frontend/SPA para APIs de terceiros com `StripPrefix`, `AllowedMethods` e timeout explícito.
- **Laravel Go**: padroniza auditoria de tráfego outbound e proteção contra SSRF em proxies multi-tenant.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/runtime/proxy
```

Zero dependências externas (apenas stdlib Go).

## Arquitetura e Segurança

- **Bloqueio anti-SSRF em duas camadas**:
  - Na criação (`ValidateTargetURL`), bloqueia esquemas diferentes de `http`/`https`, `localhost`, `.localhost`, `.local`, `.internal`, IPs privados, loopback, link-local, multicast, unspecified e CGNAT (`100.64.0.0/10`).
  - No dial (`safeDialContext`), valida novamente os endereços resolvidos por DNS quando `AllowPrivateHosts == false`, evitando *DNS rebinding*.
- **Proxy de ambiente desabilitado**: o `http.Transport` interno define `Proxy: nil` para evitar redirecionamento acidental via `HTTP_PROXY`.
- **Remoção de *hop-by-hop headers***: remove `Connection`, `Keep-Alive`, `Proxy-Authenticate`, `Proxy-Authorization`, `Te`, `Trailer`, `Transfer-Encoding` e `Upgrade`.
- **Auditoria sem vazamento**: `AuditEvent` expõe `RedactedTarget` sem o segredo de autenticação.

## Exemplos Completos de Código em Go

### Exemplo 1: Reverse proxy com Bearer token e auditoria

```go
package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/promovaweb/go-sdk/runtime/proxy"
)

func main() {
	gw, err := proxy.New(proxy.Config{
		TargetURL:      "https://api.example.com/v1",
		StripPrefix:    "/ext",
		AuthType:       proxy.AuthBearer,
		AuthSecret:     "tok_super_secreto",
		AllowedMethods: []string{http.MethodGet, http.MethodPost},
		Timeout:        15 * time.Second,
		OnAudit: func(ev proxy.AuditEvent) {
			fmt.Printf("audit method=%s path=%s status=%d dur=%s target=%s\n",
				ev.Method, ev.Path, ev.StatusCode, ev.Duration, ev.RedactedTarget)
		},
	})
	if err != nil {
		panic(err)
	}

	http.Handle("/ext/", gw)
	_ = http.ListenAndServe(":8080", nil)
}
```

### Exemplo 2: Validação prévia anti-SSRF de URLs de destino

```go
package main

import (
	"fmt"

	"github.com/promovaweb/go-sdk/runtime/proxy"
)

func main() {
	fmt.Println("localhost bloqueado:", proxy.ValidateTargetURL("http://127.0.0.1:8080", false))
	fmt.Println("pública permitida:", proxy.ValidateTargetURL("https://example.com", false))
}
```

## Referência Completa da API

### Constantes e erros sentinela

- `AuthType`: `AuthNone` (`"none"`), `AuthBearer` (`"bearer"`), `AuthHeader` (`"header"`), `AuthQuery` (`"query"`).
- `ErrInvalidTargetURL` — URL vazia, malformada, sem host ou esquema inválido.
- `ErrPrivateHostBlocked` — host privado, loopback, link-local ou reservado bloqueado.
- `ErrInvalidAuthConfig` — `AuthType` desconhecido ou `AuthName`/`AuthSecret` ausentes.

### Tipos e funções

- `AuditEvent`: `{Method, Path, StatusCode, Duration, RedactedTarget}`.
- `Config`: `{TargetURL, StripPrefix, AuthType, AuthName, AuthSecret, AllowedMethods, Timeout, MaxBodyBytes, AllowPrivateHosts, OnAudit}`.
- `ValidateTargetURL(raw string, allowPrivate bool) error`.
- `New(cfg Config) (*Proxy, error)` — implementa `http.Handler`.

## Testes Offline

```bash
cd runtime/proxy && go test -race ./...
```

- Suba um `httptest.NewServer` local e passe `AllowPrivateHosts: true` apenas no teste para inspecionar headers recebidos, `StripPrefix`, `AllowedMethods` e `AuditEvent`.
- Teste `AllowPrivateHosts: false` com `127.0.0.1`, `10.0.0.1`, `169.254.169.254`, `100.64.0.1` e `localhost` para garantir `ErrPrivateHostBlocked`.
