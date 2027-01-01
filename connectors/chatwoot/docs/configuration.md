# Configuração

A URL base da instância Chatwoot é **sempre obrigatória** (self-hosted é o caso principal). Use `WithBaseURL("https://chat.suaempresa.com.br")` ou `CHATWOOT_BASE_URL`. Para Chatwoot Cloud, passe `WithBaseURL(chatwoot.CloudBaseURL)`.

## HTTPS e instâncias locais

- `https://` é aceito sempre.
- `http://` é aceito automaticamente apenas para endereços de loopback (`localhost`, `127.0.0.0/8`, `::1`).
- Para instâncias em rede privada/Docker interno sem TLS, habilite explicitamente `WithAllowInsecureHTTP()` ou `CHATWOOT_ALLOW_INSECURE_HTTP=true`.

## Variáveis de ambiente

| Variável | Obrigatória | Padrão | Uso |
| --- | --- | --- | --- |
| `CHATWOOT_BASE_URL` | sim | — | URL base da instância |
| `CHATWOOT_API_TOKEN` | sim em `NewClientFromEnv` | — | Token Application API |
| `CHATWOOT_PLATFORM_TOKEN` | sim em `NewPlatformClientFromEnv` | — | Token Platform API |
| `CHATWOOT_AUTH_HEADER` | não | `bearer` | `bearer` ou `api_key` |
| `CHATWOOT_TIMEOUT` | não | `30s` | Timeout por tentativa |
| `CHATWOOT_ALLOW_INSECURE_HTTP` | não | `false` | Permite `http://` fora de loopback |
