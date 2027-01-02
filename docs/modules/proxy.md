# Módulo `proxy`

O módulo `github.com/promovaweb/go-sdk/runtime/proxy` oferece um gateway e *reverse proxy* HTTP seguro para pontes de API, construído exclusivamente com a biblioteca padrão do Go.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/runtime/proxy
```

- **Import path:** `github.com/promovaweb/go-sdk/runtime/proxy`
- **Go:** `1.27+`
- **Dependências:** nenhuma (biblioteca padrão pura do Go).

## Recursos Principais

- **Proteção anti-SSRF por padrão (`AllowPrivateHosts: false`):** `ValidateTargetURL` e o `DialContext` interno bloqueiam esquemas não-HTTP(S), `localhost`, `*.local`, `*.internal`, *loopback* (`127.0.0.0/8`, `::1`), RFC 1918 (`10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`, `fc00::/7`), *link-local*/metadados (`169.254.0.0/16`, `169.254.169.254`, `fe80::/10`) e CGNAT (`100.64.0.0/10`).
- **Injeção segura de credenciais:** suporta `AuthNone`, `AuthBearer`, `AuthHeader` e `AuthQuery` sem expor `AuthSecret` em mensagens de erro, cabeçalhos de resposta ou eventos de auditoria.
- **Remoção de cabeçalhos *hop-by-hop*:** remove `Connection` (e campos listados nele), `Keep-Alive`, `Proxy-Authenticate`, `Proxy-Authorization`, `Te`, `Trailer`, `Transfer-Encoding` e `Upgrade`.
- **Restrição de métodos e tamanho de corpo:** `AllowedMethods` devolve `405 Method Not Allowed` com cabeçalho `Allow`; `MaxBodyBytes` limita o corpo com `http.MaxBytesReader`.
- **Auditoria estruturada:** callback `OnAudit(AuditEvent)` recebe `Method`, `Path`, `StatusCode`, `Duration` e `RedactedTarget`.

## Exemplo Prático

```go
package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/promovaweb/go-sdk/runtime/proxy"
)

func newGateway() (http.Handler, error) {
	return proxy.New(proxy.Config{
		TargetURL:      "https://api.parceiro.com/v2",
		StripPrefix:    "/api/bridge",
		AuthType:       proxy.AuthHeader,
		AuthName:       "X-API-Key",
		AuthSecret:     os.Getenv("PARTNER_API_KEY"),
		AllowedMethods: []string{http.MethodGet, http.MethodPost},
		Timeout:        15 * time.Second,
		MaxBodyBytes:   1 << 20,
		OnAudit: func(ev proxy.AuditEvent) {
			log.Printf("bridge %s %s -> %s [%d] %s",
				ev.Method, ev.Path, ev.RedactedTarget, ev.StatusCode, ev.Duration)
		},
	})
}
```
