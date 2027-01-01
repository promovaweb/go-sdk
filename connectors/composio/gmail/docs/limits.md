# Limites e permissões do Gmail

Pontos práticos da API do Gmail e do toolkit na Composio (`20261216_01`).

## Cotas e limites de taxa

- O Google impõe cotas por minuto e diárias por usuário e por projeto (erros `Quota Exhausted` ou `rate limit exceeded`).
- No aplicativo OAuth gerenciado pelo Composio, a cota do projeto é compartilhada; em produção, crie um OAuth próprio no Google Cloud Console para ter cota dedicada.
- Uma conta Google possui limite aproximado de ~50 refresh tokens ativos simultaneamente.

## Lotes e paginação

- `BatchModifyMessages` (`GMAIL_BATCH_MODIFY_MESSAGES`) aceita até **1.000** IDs de mensagem por chamada; o cliente recusa listas vazias antes do envio.
- `BatchDeleteMessages` (`GMAIL_BATCH_DELETE_MESSAGES`) exclui permanentemente e também recusa listas vazias antes do envio.
- Listagens paginadas (`FetchEmails`, `ListHistory`, `ListMessages`) são limitadas a **500** itens por página.

## Marcadores e identificadores

- IDs de mensagem no Gmail são strings hexadecimais (por exemplo, `18c5f5d1a2b3c4d5`); não passe UUIDs nem IDs de thread onde a ação espera `message_id`.
- Marcadores customizados exigem o ID (`Label_123`), não o nome exibido; consulte `ListLabels` antes de modificar rótulos.
- Marcadores de sistema como `SENT`, `DRAFT` e `CHAT` são imutáveis.

## Dados pessoais e segredos

As respostas do Gmail contêm alto volume de dados pessoais (endereços, nomes, contatos, corpo completo de mensagens, anexos, histórico, regras de encaminhamento, aliases `send-as`, certificados S/MIME e chaves públicas CSE). Evite registrar `ToolResult.Data` ou `Raw` em logs de produção.
