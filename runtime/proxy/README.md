# `runtime/proxy`: Gateway e Reverse Proxy HTTP Seguro

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/runtime/proxy.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/runtime/proxy)

O pacote `proxy` implementa um gateway e *reverse proxy* HTTP seguro para pontes de API, construído **exclusivamente com a biblioteca padrão do Go** (zero dependências externas).

Ele protege a aplicação contra SSRF bloqueando destinos privados, *loopback*, *link-local* e endereços de metadados em nuvem por padrão, injeta credenciais sem vazar segredos em logs ou erros, remove cabeçalhos *hop-by-hop* e emite eventos de auditoria estruturados.

---

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/runtime/proxy
```

- **Módulo:** `github.com/promovaweb/go-sdk/runtime/proxy`
- **Versão mínima do Go:** `go 1.27`
- **Dependências externas:** nenhuma (apenas biblioteca padrão do Go).

---

## Arquitetura e Segurança Anti-SSRF

Por padrão (`AllowPrivateHosts: false`), o pacote bloqueia:

- Esquemas fora de `http` e `https` (como `file://`, `ftp://`, `gopher://`);
- Hosts locais e internos (`localhost`, `*.localhost`, `*.local`, `*.internal`, `metadata.google.internal`);
- Endereços IP de *loopback* (`127.0.0.0/8`, `::1`), redes privadas RFC 1918 (`10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`, `fc00::/7`), *link-local* e metadados (`169.254.0.0/16`, incluindo `169.254.169.254`, e `fe80::/10`), CGNAT (`100.64.0.0/10`), *multicast* e não especificados (`0.0.0.0`, `::`).

A verificação acontece tanto na criação (`ValidateTargetURL`) quanto na resolução DNS antes da discagem (`DialContext`), mitigando ataques de *DNS rebinding*. Use `AllowPrivateHosts: true` apenas em ambientes controlados ou testes locais com `httptest.NewServer`.

---

## Exemplos de Uso

### 1. Gateway com Autenticação Bearer e Auditoria

```go
package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/promovaweb/go-sdk/runtime/proxy"
)

func main() {
	gw, err := proxy.New(proxy.Config{
		TargetURL:      "https://api.exemplo.com/v1",
		StripPrefix:    "/bridge",
		AuthType:       proxy.AuthBearer,
		AuthSecret:     os.Getenv("UPSTREAM_API_TOKEN"),
		AllowedMethods: []string{http.MethodGet, http.MethodPost},
		Timeout:        15 * time.Second,
		MaxBodyBytes:   1 << 20, // 1 MiB
		OnAudit: func(ev proxy.AuditEvent) {
			log.Printf("proxy %s %s -> %s (%d em %s)",
				ev.Method, ev.Path, ev.RedactedTarget, ev.StatusCode, ev.Duration)
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.Handle("/bridge/", gw)

	log.Fatal(http.ListenAndServe(":8080", mux))
}
```

### 2. Validar URL Externa Antes de Registrar Integração

```go
package main

import (
	"errors"
	"fmt"

	"github.com/promovaweb/go-sdk/runtime/proxy"
)

func main() {
	err := proxy.ValidateTargetURL("http://169.254.169.254/latest/meta-data/", false)
	if errors.Is(err, proxy.ErrPrivateHostBlocked) {
		fmt.Println("Destino interno bloqueado com segurança!")
	}
}
```

---

## Referência Completa da API

| Símbolo | Descrição |
| --- | --- |
| `ValidateTargetURL(raw string, allowPrivate bool) error` | Valida esquema HTTP(S), host e política anti-SSRF |
| `New(cfg Config) (*Proxy, error)` | Valida configuração e retorna `*Proxy` (`http.Handler`) |
| `Config` | `TargetURL`, `StripPrefix`, `AuthType`, `AuthName`, `AuthSecret`, `AllowedMethods`, `Timeout`, `MaxBodyBytes`, `AllowPrivateHosts`, `OnAudit` |
| `AuthType` | `AuthNone`, `AuthBearer`, `AuthHeader`, `AuthQuery` |
| `AuditEvent` | `Method`, `Path`, `StatusCode`, `Duration`, `RedactedTarget` |

### Erros Sentinela

- **`ErrInvalidTargetURL`**: URL de destino vazia, malformada ou com esquema não permitido.
- **`ErrPrivateHostBlocked`**: destino resolve para host/IP privado, *loopback*, *link-local* ou metadados.
- **`ErrInvalidAuthConfig`**: combinação inválida de `AuthType`, `AuthName` e `AuthSecret`.

---

## Migrations SQL

Este módulo não possui `Migrations() fs.FS`.

---

## Testes Offline

```bash
cd runtime/proxy && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---


---

## Guia de Integração e Boas Práticas

O módulo `runtime/proxy` (`github.com/promovaweb/go-sdk/runtime/proxy`) segue os padrões do Promovaweb Go SDK para facilitar adoção incremental, testes offline e baixo acoplamento entre camadas.

### Operação em Produção

- **Propagação de contexto:** passe sempre um `context.Context` com timeout ou cancelamento explícito nas chamadas de I/O, rede ou subprocessos.
- **Isolamento de credenciais:** carregue tokens, chaves e DSNs de variáveis de ambiente ou cofre de segredos; nunca versione credenciais no repositório.
- **Validação na inicialização:** valide configurações e dependências logo no bootstrap da aplicação para falhar rápido antes de aceitar tráfego.
- **Observabilidade:** registre erros com `fmt.Errorf("...: %w", err)` preservando erros sentinela para checagens com `errors.Is` e `errors.As`.
- **Testes determinísticos:** execute `go vet ./...` e `go test -race ./...` em CI sem depender de serviços externos.

### Resumo de Símbolos Exportados (Extraído do Código)

- **Tipos e interfaces:** `AuthType`, `AuditEvent`, `Config`, `Proxy`.
- **Construtores e funções:** `ValidateTargetURL`, `New`.
- **Métodos principais:** `ServeHTTP`, `WriteHeader`, `Write`, `Flush`.

### Checklist de Adoção

1. Adicione o módulo com `go get github.com/promovaweb/go-sdk/runtime/proxy`.
2. Defina limites de timeout e retry compatíveis com o SLA do serviço consumidor.
3. Confirme que não há migrations SQL pendentes para este módulo.
4. Cubra o caminho feliz e o tratamento de erros com testes offline usando `GOWORK=off go test -race ./...`.

### Comandos Úteis de Verificação

```bash
cd runtime/proxy && GOWORK=off go vet ./...
cd runtime/proxy && GOWORK=off go test -race -count=1 ./...
```

### Compatibilidade com Outros Módulos do SDK

- Integra-se naturalmente com `core/doctor` para verificações de saúde no startup.
- Pode ser combinado com `runtime/events` e `infra/notify` para alertas e auditoria de falhas operacionais.
- Mantém compatibilidade com execução isolada (`GOWORK=off`) e em workspace Go (`go.work`).

---


### Notas de Manutenção

- Ao adicionar novas opções `With*` ou métodos exportados, atualize este README no mesmo PR.
- Evite dependências externas desnecessárias para manter o tempo de compilação baixo.
- Prefira interfaces pequenas e doubles em memória para testes rápidos e confiáveis.
- Mantenha mensagens de erro claras, acionáveis e em conformidade com o padrão do SDK.
- Revise periodicamente os limites de timeout, tamanho de payload e concorrência.

---

## Licença

Licença MIT — consulte o arquivo `LICENSE` na raiz do repositório.
