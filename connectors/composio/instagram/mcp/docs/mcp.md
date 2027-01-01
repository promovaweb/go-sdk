# Guia técnico do servidor MCP do Instagram

## Arquitetura

O módulo `github.com/promovaweb/go-sdk/connectors/composio/instagram/mcp` isola as dependências do protocolo MCP fora do módulo raiz do SDK. Cada conta registrada no `AccountRegistry` vincula `APIKey`, `UserID` e `ConnectedAccountID` a um `subject` autenticado. Antes da primeira chamada de cada conta, o servidor valida via `GET /api/v3.1/connected_accounts` que a conta conectada existe, pertence ao `UserID` registrado e usa o toolkit `instagram`.

## Lista de domínios de mídia (`WithAllowedMediaHosts`)

As ferramentas de publicação (`instagram_publish_photo`, `instagram_publish_video` e `instagram_publish_carousel`) recusam qualquer URL que não use `https://`, contenha credenciais embutidas ou aponte para um domínio fora da lista configurada pelo operador com `WithAllowedMediaHosts(...)`. Se nenhum domínio for configurado, toda publicação de mídia é bloqueada com `forbidden`.

## Prévias e confirmação humana

Toda operação de moderação, publicação, resposta pública ou exclusão permanente gera uma prévia textual completa mostrando conta, perfil de destino, formato, visibilidade/alcance, URLs de mídia e texto integral, com sanitização contra quebra de linha forjada. O servidor revalida o alvo no `Handler` antes da chamada de escrita.

Consulte a lista completa de ferramentas e exemplos reais de prévia em [tools.md](tools.md).
