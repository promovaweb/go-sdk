# Testes e servidor falso

O pacote `orkesiotest` fornece um servidor falso rigoroso em memória
(`orkesiotest.NewServer`) e ajudantes de assinatura Standard Webhooks
(`orkesiotest.SignWebhook` e `orkesiotest.SignWebhookMulti`).

## Validações estritas do `orkesiotest.Server`

O servidor falso recusa o que a documentação oficial da Orkesio recusa:

- `Authorization: Bearer` → HTTP 401.
- `?token=` fora de `GET /events` → HTTP 401.
- Ausência de `inboxid` em rotas da inbox → HTTP 400 (`field: "inboxid"`).
- Mistura de `admintoken` com `token`/`inboxid` → HTTP 400.
- Headers de autenticação em rotas públicas ou na URL temporária de mídia → HTTP 400.
- ID na URL em rotas `PATCH`/`PUT` que exigem ID no corpo → HTTP 400 (`id_in_body`).
- Mais de um campo (ou zero) em `PATCH /groups`, `PATCH /newsletters` e `PATCH /business-profiles/me` → HTTP 400 (`one_change_per_request`).

## Teste de contrato

`TestOpenAPIContractAll156Operations` lê `openapi/openapi.json` (`3.1.8`) e
executa todas as **156 operações HTTP** através do SDK contra o servidor falso,
garantindo aderência completa ao contrato sem chamadas reais.
