# 0002 HTTP e autenticação

Status: done

## Objetivo

Entregar o transporte Streamable HTTP com autenticação obrigatória (`httpserver`), o servidor OAuth 2.1 completo (`auth/oauth` com modos 1, 2 e 3), chaves de acesso opcionais no cabeçalho (`auth.KeyManager`), armazenamento em memória (`store/memory`) e armazenamento em SQLite em módulo separado (`store/sqlite`), mantendo o núcleo STDIO livre de HTTP e SQLite.

## Requisitos

- R1: `httpserver.New` exige OAuth obrigatório (`OAuthServer` ou `ExternalVerifier` + `ExternalIssuer`), valida `Host` contra `PublicURL`, valida `Origin`, bloqueia credenciais na URL e prende `Mcp-Session-Id` ao `Identity.Subject`.
- R2: `auth/oauth` implementa RFC 9728, RFC 8414 (+ `openid-configuration`), PKCE S256 obrigatório, CIMD com proteção anti-SSRF em 3 camadas (host, DNS e `dialControl`), DCR com rate limit, cliente pré-registrado, `resource` (RFC 8707), `iss` (RFC 9207), loopback RFC 8252, rotação de refresh com revogação em caso de reuso e revogação RFC 7009.
- R3: suporte aos três modos OAuth (tela HTML em português sem JS obrigatório com Argon2id/CSRF/clickjacking e redução de escopo; ponte `Authenticator`; verificador externo JWT com lista de algoritmos sem `none`).
- R4: chaves de acesso no cabeçalho (`auth.KeyManager`) opcionais, desligadas por padrão, guardadas só como hash SHA-256, com nome, escopos, validade, revogação e último uso.
- R5: `store/memory` e submódulo separado `store/sqlite` implementando `auth.Store` com transações atômicas; `go list -deps .` confirma ausência de SQLite e `httpserver` no núcleo STDIO.

## Uso

```go
oauthSrv, err := oauth.NewServer(oauth.Config{
    PublicURL: "https://mcp.example.com",
    Store:     memory.New(),
})
if err != nil {
    return err
}
handler, err := httpserver.New(srv, httpserver.Config{
    PublicURL:   "https://mcp.example.com",
    OAuthServer: oauthSrv,
})
```

## Superfície

| Nome | Mudança | Descrição |
| --- | --- | --- |
| `httpserver.Handler` | novo | transporte Streamable HTTP com autenticação obrigatória e isolamento de sessão |
| `oauth.Server` | novo | servidor OAuth 2.1 completo (modos 1 e 2) |
| `oauth.Authenticator` | novo | ponte para o login do sistema do aluno |
| `oauth.ExternalVerifier` | novo | verificador JWT para provedor OAuth/OIDC externo com `ScopeMapper` e `NewJWKSKeyFunc` |
| `oauth.NewJWKSKeyFunc` | novo | cliente JWKS com HTTPS, bloqueio de redirect, cache e atualização em rotação de `kid` |
| `oauth.ChangePassword` | novo | troca senha e revoga sessões e concessões ativas do usuário |
| `oauth.DisableUser` | novo | desabilita usuário e revoga sessões, concessões e chaves de acesso |
| `oauth.CIMDResolver` | novo | resolvedor CIMD com proteção anti-SSRF |
| `auth.KeyManager` | novo | emissão, validação e revogação de chaves de acesso no cabeçalho |
| `memory.Store` | novo | implementação em memória de `auth.Store` |
| `sqlite.Store` | novo | implementação SQLite em submódulo separado `store/sqlite` |

## HTTP

| Método e caminho | Envia | Recebe | Repete |
| --- | --- | --- | --- |
| `GET /.well-known/oauth-protected-resource` | nada | metadados RFC 9728 | sim |
| `GET /.well-known/oauth-authorization-server` | nada | metadados RFC 8414 | sim |
| `POST /oauth/register` | metadados do cliente | credenciais DCR | não |
| `GET /oauth/authorize` | query OAuth 2.1 + PKCE S256 | HTML login/consentimento ou redirect | sim |
| `POST /oauth/token` | código + `code_verifier` ou `refresh_token` | tokens OAuth 2.1 | não |
| `POST /oauth/revoke` | `token` | `200 OK` (RFC 7009) | sim |
| `POST /mcp` | JSON-RPC + `Authorization: Bearer` | resposta MCP Streamable HTTP | não |

## Variáveis

Nenhuma variável de ambiente é lida automaticamente; `oauth.BootstrapUserFromEnv` lê os nomes informados pelo chamador apenas quando chamado explicitamente.

## Erros

| Situação | Erro |
| --- | --- |
| `httpserver.New` sem OAuth | erro de configuração na inicialização |
| Requisição sem credencial ou com credencial na URL | `401 Unauthorized` com `WWW-Authenticate` RFC 9728 |
| `Host` diferente de `PublicURL` | `421 Misdirected Request` |
| `Origin` não permitida ou `Mcp-Session-Id` de outro usuário | `403 Forbidden` |
| Reuso de código ou refresh token | `400 invalid_grant` (reuso de refresh revoga toda a concessão) |

## Testes

- [x] R1: TestHTTPServerClientConformanceAndAttacks: simula todos os clientes da tabela, bloqueio de Host falso, Origin, chave na URL e sequestro de `Mcp-Session-Id`
- [x] R1: TestHTTPCORSSessionBindingAnd401Challenges: prova CORS estrito (`Vary: Origin`, nunca `*`), vínculo de sessão a `(subject, clientID, method)`, expiração de sessão ociosa e cabeçalhos `401`/`403 insufficient_scope`
- [x] R1: TestReadTokenCannotWriteInSharedSession: prova identidade e escopo por pedido HTTP via `RequestExtra.TokenInfo` com o cliente oficial (troca escrita para leitura, renovado, outro app, vencido, revogado, concorrência, com/sem sessão, JSON/SSE)
- [x] R2: TestCIMDAntiSSRFAttacks: prova bloqueio de IPv4/IPv6 interno, IPv4 não canônico, redirect, DNS interno e DNS rebinding
- [x] R2: TestOAuthServerFlowsAndAttacks: prova PKCE S256, redução de escopo, reuso concorrente de código revogando concessão, reuso de refresh revogando concessão, CSRF e RFC 7009
- [x] R2: TestTrustedProxyXFFRightToLeft: prova leitura da direita para a esquerda em `X-Forwarded-For` e fallback para `RemoteAddr` em entrada inválida
- [x] R2: TestConsentScreenAndPermissionsHardening: prova destaque do domínio de callback, apenas `read` marcado, `ServerPermissions`, sanitização bidi/controle, cookie `mcp_oauth_flow`, teto de pendentes (`503`), teto e limpeza de DCR, limite de corpo em formulários, isolamento do Modo 2 e `ChangePassword`/`DisableUser`
- [x] R2: TestPrivateKeyJWTAndMetadata: prova `private_key_jwt` RFC 7523 com JWKS anti-SSRF, tolerância de 30 s, teto de 10 min e cache anti-replay de `jti` com falha fechada
- [x] R2: TestRateLimitsLoginMemoryAndBasicEncoding: prova rate limit em `/oauth/token` e `/oauth/revoke`, teto de buscas CIMD, semáforo de Argon2id (`503`), sucesso sem zerar IP, limite `(usuário, IP)` + global e RFC 6749 §2.3.1
- [x] R3: TestExternalJWTVerifier: prova validação JWT externa e rejeição de `alg=none`, audiência errada e expiração
- [x] R3: TestJWKSAndScopeMapper: prova `NewJWKSKeyFunc` (RSA, ECDSA, Ed25519, cache, rotação de `kid`) e padrão somente leitura sem `ScopeMapper`
- [x] R3: TestHTTPServerExternalIssuerMode: prova modo 3 ponta a ponta sobre `httptest`
- [x] R4: TestAPIKeyServiceLifecycle: prova criação só como hash, `LastUsedAt`, expiração e revogação
- [x] R5: TestMemoryStoreFullContract: prova transações concorrentes em memória (código e rotação de refresh)

## Tarefas

- [x] Implementar `auth/crypto.go`, `auth/limiter.go`, `auth/apikey.go`, `store/memory` e submódulo `store/sqlite`
- [x] Implementar `auth/oauth` (servidor OAuth 2.1, CIMD, DCR, HTML em português, `Authenticator`, `ExternalVerifier`, `NewJWKSKeyFunc`)
- [x] Implementar `httpserver` com CORS estrito, isolamento de sessão por `(subject, clientID, method)` e guias em português
- [x] Endurecer segurança em `auth/oauth`, `httpserver`, `store/memory` e `store/sqlite` (identidade por pedido, `private_key_jwt`, limites de concorrência e proteção contra reuso)

## Notas

- 2027-01-01: transporte HTTP e autenticação OAuth 2.1 concluídos com 100% de cobertura, `-race`, `golangci-lint` limpo e `go vet` para Linux, macOS e Windows.
