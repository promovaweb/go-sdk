# Configuração

## URL base obrigatória

O Mautic é self-hosted, portanto não existe URL global padrão. Informe a URL
da instância via `WithBaseURL` ou `MAUTIC_BASE_URL`:

- Subpastas são preservadas (`https://exemplo.com/mautic`).
- Barras finais e o sufixo `/api` são normalizados automaticamente.
- Apenas `https://` é aceito por padrão, exceto em endereços locais
  (`localhost`, `127.0.0.0/8`, `::1`). Para HTTP em rede interna (por exemplo,
  Docker/Tailscale), habilite explicitamente `WithAllowInsecureHTTP()` ou
  `MAUTIC_ALLOW_INSECURE_HTTP=true`.

## Variáveis de ambiente (`NewClientFromEnv`)

| Variável | Função |
| --- | --- |
| `MAUTIC_BASE_URL` | URL base da instância (obrigatória sem `WithBaseURL`) |
| `MAUTIC_ALLOW_INSECURE_HTTP` | Booleano (`true`/`false`) para HTTP fora de loopback |
| `MAUTIC_USERNAME` / `MAUTIC_PASSWORD` | Credenciais de HTTP Basic Auth |
| `MAUTIC_CLIENT_ID` / `MAUTIC_CLIENT_SECRET` | Credenciais de OAuth 2.0 `client_credentials` |
| `MAUTIC_ACCESS_TOKEN` | Bearer token já emitido |
| `MAUTIC_TIMEOUT` | Prazo por tentativa (`time.ParseDuration`, padrão `30s`) |

Opções passadas explicitamente em `NewClientFromEnv(opts...)` sempre têm
precedência sobre variáveis de ambiente.
