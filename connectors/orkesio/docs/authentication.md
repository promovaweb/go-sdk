# Autenticação

A API nova da Orkesio usa exclusivamente headers HTTP. O SDK nunca envia
`Authorization: Bearer` nem coloca tokens na URL (`?token=`).

## Modos de autenticação

| Modo | Headers enviados | Onde se aplica |
| --- | --- | --- |
| Inbox (`WithToken` + `WithInboxID`) | `token` e `inboxid` | Todas as rotas da inbox (mensagens, conversas, grupos, CRM, webhooks, SSE, etc.) |
| Somente token (`WithToken`) | `token` | `GET /access/me`, `GET /inbox/group`, `GET /inbox/access`, `POST /inbox/access`, `PATCH/DELETE /inbox/access/{access_id}`, `POST /inbox/access/{access_id}/token/rotate` |
| Administrativo (`WithAdminToken`) | `admintoken` | 11 rotas administrativas (`/inbox/all`, `/inbox/create`, `/inbox/admin-fields`, `/inbox/token/rotate`, `/admin/restart`, `/admin/token/rotate`, `/server/webhook*`). Nunca envia `token` ou `inboxid` junto |
| Público | nenhum | `GET /status`, `GET /proxy-regions/countries`, `GET /proxy-regions/cities` e `DownloadMediaURL` |

## Validação local antes da requisição

- Ausência de `WithBaseURL` falha em `NewClient` com `ErrMissingBaseURL`.
- Chamada de rota da inbox sem `WithInboxID` falha antes do envio com `ErrMissingInboxID`.
- Chamada sem `WithToken` falha com `ErrMissingToken`; chamada administrativa sem `WithAdminToken` falha com `ErrMissingAdminToken`.

## Proteção de credenciais

Todo token, segredo e URL de proxy com credenciais entra e sai encapsulado em
`orkesio.Secret` (incluindo `Inbox.Token`, `Inbox.VerifyToken`,
`InboxAccess.Token`, `InboxTokenRotation.Token`, `InboxGroupJoinParams.Token`,
`AdminTokenRotation.AdminToken`, `Webhook.Secret`, `ChatwootConfig.AccessToken`,
`CallToken.Token`, `Message.FlowToken`, `ProxyConfig.URL`, `ProxyConfig.Fallback`
e `ProxyUpdateParams.URL`), que mascara o valor em logs, `fmt`, `slog` e JSON
enquanto permite leitura explícita por `Reveal()`. `WithHeader` bloqueia
`token`, `inboxid`, `admintoken` e `Authorization`. Credenciais ecoadas pelo
servidor em respostas de erro são redatadas para `[REDACTED]` quando têm 6 ou
mais caracteres.
