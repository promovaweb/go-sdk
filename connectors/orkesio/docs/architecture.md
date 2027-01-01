# Arquitetura

O pacote raiz `orkesio` expõe um único `Client` seguro para concorrência com
**25 serviços** cobrindo todas as **156 operações HTTP** da especificação
OpenAPI `3.1.8` (`openapi/openapi.json`):

- **Administração e servidor**: `Server` (3), `Inboxes` (4).
- **Inbox, conexão e conta**: `Inbox` (10), `Accesses` (6), `Account` (5), `Proxy` (4), `Profile` (1), `Chatwoot` (2).
- **Mensageria e eventos**: `Messages` (12), `Queue` (4), `Events` (1 SSE), `Webhooks` (12: 7 da inbox + 5 do webhook global).
- **Conversas, contatos e CRM**: `Chats` (10), `Blocks` (3), `Contacts` (3), `Numbers` (1), `Leads` (9), `Labels` (5), `Replies` (5).
- **Grupos, canais, campanhas e Business**: `Groups` (10), `StatusPosts` (2), `Calls` (4 HTTP), `Campaigns` (8), `Newsletters` (20), `Business` (12).

## Objetos tipados e JSON bruto

Todo objeto ou lista cujo schema em `openapi/openapi.json` define propriedades
possui struct Go própria no pedido e na resposta, validada por reflexão em
`TestOpenAPISchemaReflectionAll156Operations` e por `gosdk check openapi-fields`.

Permanecem em `json.RawMessage` ou `map[string]any` apenas os campos que o
contrato deixa livres ou polimórficos:

- `Message.SendRequest` (`additionalProperties: true`), `ChatHistorySyncResult.NextRequest` (objeto livre ou `null`), `FlowActionPayload.Data` (`additionalProperties: true`) e `CatalogProductVariantInfo.Availability` / `Types` (`additionalProperties: true`).
- `Event.Data` (envelope polimórfico de eventos, decodificado via `Event.DecodeData`).
- `Message.Items` (`oneOf` entre itens de cobrança e mensagens de álbum, com decodificadores tipados `Message.PaymentItems()` e `Message.AlbumItems()`).

## Tipos monetários

- `Millies`: inteiro `int64` em milésimos serializado como string de dígitos (`"19990"` = R$ 19,99), usado no catálogo (`BusinessService`).
- `DecimalAmount`: decimal validado serializado como número JSON sem `float64`, usado em cobranças (`SendPayment.Amount`).

## Rotas em `preview` (instáveis)

As **13 rotas** marcadas como `x-status: preview` na especificação `3.1.8`
estão implementadas e marcadas como instáveis nos comentários Go:

- Grupo de inboxes (`InboxService`): `Group`, `JoinGroup`, `LeaveGroup`, `RemoveGroupMember`.
- Acessos (`AccessesService`): `List`, `Create`, `Update`, `Delete`, `RotateToken`, `Me`.
- Ligações (`CallsService`): `CreateToken`, `ListAgents` (e o WebSocket abaixo).

## Operação fora do escopo

- `GET /calls/agent` (`openCallEngine`, `preview`, WebSocket): excluída do núcleo para manter **zero dependências externas** no `go.mod`.
