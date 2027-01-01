# Testes com `composiotest`

O pacote `github.com/promovaweb/go-sdk/connectors/composio/composiotest` fornece um servidor falso em memória (`httptest.Server`) para testar integrações sem rede e sem chamar APIs reais:

- `composiotest.NewServer(t, opts...)`: inicia o servidor e registra `Close` em `t.Cleanup`.
- `srv.HandleTool(slug, fn)`: simula execuções de `POST /api/v3.1/tools/execute/{slug}`.
- `srv.Handle` / `srv.HandleFunc`: sobrescreve qualquer rota HTTP v3.1.
- `srv.PresignedURL(key)` e `srv.Uploaded(key)`: simula upload pré-assinado recusando com `400` qualquer requisição que carregue cabeçalhos de chave da Composio.
- `composiotest.SignWebhook(msgID, payload, secret, ts)`: gera cabeçalhos Standard Webhooks válidos para testar handlers.
- `srv.Requests()` e `srv.ResetRequests()`: inspeciona as requisições recebidas.
