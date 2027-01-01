# Configuração

O cliente é configurado por funções `hubspot.Option` em `NewClient` ou por variáveis de ambiente em `NewClientFromEnv`. Toda opção inválida (nula, vazia, negativa ou malformada) devolve erro na criação do cliente, antes de qualquer chamada de rede.

## Opções de `NewClient`

| Opção | Padrão | Validação e o que faz |
| --- | --- | --- |
| `WithEnvironment(env)` | `hubspot.Production` | Aceita `hubspot.Production` (`https://api.hubspot.example/v1`) ou `hubspot.Sandbox` (`https://sandbox.hubspot.example/v1`). Valor desconhecido devolve erro listando os aceitos. `WithBaseURL` sempre vence `WithEnvironment`. |
| `WithBaseURL(rawURL)` | URL do ambiente (`https://api.hubspot.example/v1`) | Exige HTTPS; permite HTTP apenas em loopback (`localhost`, `127.0.0.0/8`, `::1`). Rejeita URL vazia, sem host, com userinfo, query ou fragmento. Preserva prefixo de caminho (como `/v1`) e vence `WithEnvironment` em qualquer ordem. |
| `WithHTTPClient(hc)` | Cópia de `http.DefaultTransport` | Rejeita `nil`. Copia a struct `*http.Client` sem alterar a original. Mantém `Transport` e `Jar`, mas substitui `Timeout` e `CheckRedirect` da cópia; use `WithTimeout` para o prazo. |
| `WithAuth(auth)` | Sem autenticação | Rejeita `nil`. Define o `Authenticator` chamado a cada tentativa. |
| `WithTimeout(d)` | `30s` | Exige `d > 0`. Define o prazo por tentativa via `context.WithTimeout`, cobrindo envio e leitura do corpo. |
| `WithUserAgent(ua)` | `hubspot-go/<Version>` | Rejeita string vazia ou com caracteres de controle (CR, LF, etc.). |
| `WithHeader(name, value)` | Nenhum | Valida token HTTP (RFC 7230) e valor sem caracteres de controle. Rejeita `Authorization`, `Host` e `Content-Length`. Pode ser chamada várias vezes. |
| `WithRetry(policy)` | `DefaultRetryPolicy()` (3 tentativas, 200 ms a 5 s) | Exige `MaxAttempts >= 1`; se `MaxAttempts > 1`, exige `MinDelay >= 0`, `MaxDelay >= 0` e `MinDelay <= MaxDelay` (quando `MaxDelay > 0`). |
| `WithLogger(logger)` | `nil` (sem log) | Rejeita `nil`. Recebe resumos de cada tentativa em nível `slog.LevelDebug`, sem headers, corpo nem query. |
| `WithMaxResponseBytes(n)` | `10 MiB` (`10 << 20`) | Exige `n > 0`. Limita bytes lidos de respostas de sucesso; acima disso devolve `ErrResponseTooLarge`. |

Passar uma opção `nil` para `NewClient` também devolve erro.

## Variáveis de ambiente (`NewClientFromEnv`)

Somente `NewClientFromEnv` lê o ambiente. Opções passadas explicitamente nos argumentos de `NewClientFromEnv(opts...)` sempre vencem as variáveis.

| Variável | Obrigatória | Padrão | Equivale a | Formato e validação |
| --- | --- | --- | --- | --- |
| `HUBSPOT_API_KEY` | Sim, sem `WithAuth` | Nenhum | `WithAuth(BearerAuth(...))` | Espaços nas pontas são removidos. Ausente sem `WithAuth` devolve `ErrMissingCredentials`. |
| `HUBSPOT_ENVIRONMENT` | Não | `production` | `WithEnvironment` | Aceita `production` ou `sandbox` (sem diferenciar maiúsculas). Valor inválido devolve erro listando os aceitos sem expor o valor. |
| `HUBSPOT_BASE_URL` | Não | URL do ambiente | `WithBaseURL` | Mesmas regras de `WithBaseURL`; vence `HUBSPOT_ENVIRONMENT`. |
| `HUBSPOT_TIMEOUT` | Não | `30s` | `WithTimeout` | Sintaxe de `time.ParseDuration` (ex.: `15s`, `1m30s`). Valor inválido devolve erro sem expor o conteúdo da variável. |

Um modelo pronto para desenvolvimento local está em [.env.example](../.env.example).

## Ambientes e chaves com prefixo por ambiente

Use `WithEnvironment(hubspot.Sandbox)` ou `HUBSPOT_ENVIRONMENT=sandbox` para apontar para o sandbox sem escrever a URL à mão. Se `WithBaseURL` (ou `HUBSPOT_BASE_URL`) também for informada, a URL explícita sempre vence o ambiente escolhido.

Quando a API real usa prefixos distintos na chave de API para produção e sandbox, confira a compatibilidade entre a chave e o ambiente escolhido na construção do cliente (logo após aplicar as `Option` em `NewClient`, ou na camada que carrega a credencial), retornando erro antes de enviar qualquer requisição. Assim uma chave de produção nunca é enviada por engano ao sandbox e vice-versa. A HubSpot de exemplo não impõe prefixo fixo na chave.

## Exemplo combinando opções

```go
package main

import (
	"log/slog"
	"os"
	"time"

	hubspot "github.com/promovaweb/go-sdk/connectors/hubspot"
)

// newProductionClient builds a client configured for production.
func newProductionClient() (*hubspot.Client, error) {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))

	return hubspot.NewClient(
		hubspot.WithBaseURL("https://api.hubspot.example/v1"),
		hubspot.WithAuth(hubspot.BearerAuth(hubspot.NewSecret(os.Getenv("HUBSPOT_API_KEY")))),
		hubspot.WithTimeout(15*time.Second),
		hubspot.WithRetry(hubspot.RetryPolicy{
			MaxAttempts: 4,
			MinDelay:    250 * time.Millisecond,
			MaxDelay:    5 * time.Second,
		}),
		hubspot.WithMaxResponseBytes(4<<20),
		hubspot.WithUserAgent("meu-servico/1.0"),
		hubspot.WithHeader("X-App-Env", "production"),
		hubspot.WithLogger(logger),
	)
}
```
