# Documentação do Mautic SDK para Go

SDK da Promovaweb para você integrar o Mautic no seu sistema desenvolvido em Go
(API REST v1, compatível com Mautic 5, 6 e 7).

## Guias

- [Primeiros passos](getting-started.md) — instalação, URL base obrigatória e primeira chamada.
- [Catálogo de serviços e tipos](services.md) — coleções de serviços, rotas, o que é tipado e o que fica em `json.RawMessage`.
- [Autenticação](authentication.md) — Basic Auth, Bearer e OAuth 2.0 (`client_credentials`, `authorization_code` e `refresh_token` com rotação e callback `OnToken`).
- [Configuração](configuration.md) — opções `With*`, subpasta, HTTP inseguro em rede privada e variáveis `MAUTIC_*`.
- [Transporte HTTP](http.md) — timeouts, prazo de inatividade em streams, retries seguros e bloqueio de redirecionamento em escritas e SMS.
- [Erros](errors.md) — os 3 formatos de erro do Mautic, sentinelas HTTP e `ErrAcceptedWriteResponse`.
- [Paginação](pagination.md) — `List`, `All` (`iter.Seq2`), `ListMap[T]` e ordenação estável.
- [Webhooks](webhooks.md) — `Webhook-Signature` (HMAC-SHA256 em base64), múltiplos eventos e proteção contra repetição.
- [Rastreamento no servidor](tracking.md) — cliente `Tracker` sem credenciais, `TrackingSession`, formulários públicos, DWC, consentimento e LGPD.
- [Testes e servidor falso](testing.md) — uso do pacote `mautictest` sem rede.
- [Arquitetura](architecture.md) — organização dos arquivos, base genérica interna e contrato OpenAPI mantido no repositório.

## Próximos passos (fora da 0.1.0)

- **API v2 (`/api/v2/...`, API Platform — Mautic 7+ apenas)**: ficou fora da `0.1.0` porque não existe no Mautic 5 e 6 e não expõe rotas de ação (envio de e-mail, vínculo contato/segmento, DNC, pontos, UTM e batch). O suporte opcional à API v2 está previsto como próximo passo para instâncias exclusivamente Mautic 7+.
- [Referência de métodos](methods.md): todos os métodos, parâmetros, constantes e erros.
- [Servidor MCP](../mcp/docs/mcp.md): guia de segurança, grupos isolados, DNC, STDIO e HTTP + OAuth 2.1.
- [Ferramentas do servidor MCP](../mcp/docs/tools.md): catálogo gerado com prévias reais de confirmação.
