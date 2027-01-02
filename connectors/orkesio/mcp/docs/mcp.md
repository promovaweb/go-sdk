# Guia do Orkesio MCP

Este guia documenta o módulo `github.com/promovaweb/go-sdk/connectors/orkesio/mcp`, que expõe a API da Orkesio como servidor MCP sobre o [`go-sdk-mcp`](https://github.com/promovaweb/go-sdk/runtime/mcp).

## Perfil padrão enxuto

Um assistente trabalha melhor com poucas ferramentas claras do que com dezenas de endpoints brutos. O perfil padrão liga **10 ferramentas de leitura** e mantém **2 ferramentas de escrita** desligadas (fora de `tools/list`) até o dono do servidor habilitar `sdkmcp.AllowWrite()`:

| Ferramenta | Grupo | Permissão | O que faz |
| --- | --- | --- | --- |
| `orkesio_list_accounts` | `accounts` | `read` | Lista os apelidos das contas WhatsApp disponíveis para o usuário autenticado. |
| `orkesio_inbox_status` | `inbox` | `read` | Mostra o estado de conexão da caixa de entrada (sem QR Code ou segredos). |
| `orkesio_list_chats` | `chats` | `read` | Lista conversas com `last_message_from_me`, `waiting_since` e filtros `waiting_only` e `waiting_longer_than_minutes`. |
| `orkesio_get_chat` | `chats` | `read` | Detalhes de uma conversa específica. |
| `orkesio_count_chats` | `chats` | `read` | Contagem rápida de conversas. |
| `orkesio_list_messages` | `messages` | `read` | Mensagens recentes de uma conversa, com mídia como referência (nunca base64). |
| `orkesio_list_contacts` | `contacts` | `read` | Lista ou filtra contatos na página atual (com `search_scope: "page"` e aviso quando existe `next_cursor`). |
| `orkesio_check_numbers` | `numbers` | `read` | Verifica se até 25 números possuem WhatsApp, com limite horário contado por número verificado. |
| `orkesio_list_labels` | `labels` | `read` | Lista etiquetas disponíveis na conta. |
| `orkesio_list_replies` | `replies` | `read` | Lista respostas rápidas cadastradas. |
| `orkesio_resolve_chat` | `chats` | `write` | Marca conversas aguardando resposta como resolvidas (desligada por padrão). |
| `orkesio_send_message` | `messages` | `write` + confirmação | Envia mensagem de texto ou mídia HTTPS pública (desligada por padrão). |

### Quem está esperando resposta

`orkesio_list_chats` devolve `last_message_from_me` (booleano) e `waiting_since` (data RFC3339 quando o cliente enviou a última mensagem) e aceita `waiting_only: true` e `waiting_longer_than_minutes: N`. O filtro usa apenas a resposta de `Chats.List` (sem uma chamada por conversa), devolve `waiting_scope: "page"` e inclui aviso explícito quando há mais páginas em `next_cursor`.

### Envio de mensagens (`orkesio_send_message` e `orkesio_reply_chat`)

1. `orkesio_send_message` fica fora de `tools/list` enquanto a escrita estiver desligada.
2. Aceita `chat_id` **ou** `phone` (nunca os dois juntos). Não aceita nome de destinatário informado pelo assistente: a prévia consulta a API comparando apenas dígitos exatos do telefone, mostra destino/número antes do nome sanitizado em linha única (sem caracteres de controle/bidi, até 60 caracteres, entre aspas), exibe a URL de mídia completa e delimita o texto final com contagem de linhas/caracteres e prefixo `> ` em cada linha entre `--- BEGIN MESSAGE ... ---` e `--- END MESSAGE ---`.
3. **Sem repetição automática:** erro de rede, timeout ou HTTP 5xx após o envio de mensagem, status, campanha ou ligação devolve `uncertain_outcome` (nunca "retry later"), orientando a conferir a conversa antes de tentar de novo.
4. **Mídia segura:** `media_url` aceita apenas URLs `https://` públicas (sem endereços locais/privados, userinfo ou fragmentos), e o servidor nunca baixa o arquivo.
5. **Opt-out opcional:** `orkesiomcp.WithSkipConfirmForExistingChatReplies()` registra `orkesio_reply_chat` para respostas em texto puro numa conversa já existente (recusa `phone`, mídia e encaminhamento, e valida que o `chat.ID` devolvido pela API bate com o pedido).

## Grupos opcionais e catálogo completo (156 operações)

Todas as **156 operações** exportadas do `*orkesio.Client` estão mapeadas em `OperationCatalog()` e verificadas por teste de reflexão e rota HTTP (`catalog_reflection_test.go`):

- **133 operações** implementadas em **91 ferramentas** ligadas ao SDK (mais `orkesio_list_accounts`, totalizando **92 ferramentas** no catálogo padrão e **93** quando `orkesio_reply_chat` está ativo).
- **23 operações** explicitamente excluídas com motivo registrado:
  - `Accesses` (6): emissão/rotação e gestão de tokens de acesso.
  - `Inboxes` (4), `Server` (3) e `Webhooks` de servidor (5): administração global que exige `admintoken`.
  - `Calls.CreateToken` (1): gera credencial WebRTC/SIP.
  - `Events.Stream` (1): stream SSE contínuo sem semântica de chamada única MCP.
  - `Inbox.Connect` (1): devolve QR Code / pairing code sensível.
  - `Inbox.JoinGroup` (1): exige o token secreto bruto de outra caixa de entrada, que o servidor MCP não guarda nem expõe.
  - `Messages.DownloadMedia` (1): baixa mídia binária/base64; o MCP devolve apenas referências.

### Grupos disponíveis via `sdkmcp.WithGroups(...)`

`accounts`, `account`, `blocks`, `business`, `calls`, `campaigns`, `chats`, `contacts`, `groups`, `inbox`, `labels`, `leads`, `messages`, `newsletters`, `numbers`, `profile`, `queue`, `replies`, `status_posts` e `integrations` (grupo isolado com webhooks, Chatwoot e proxy, nunca ligado por padrão).

### Atualizações seguras (sem apagar campos omitidos)

- `orkesio_update_chatwoot` faz leitura prévia (`Chatwoot.Get`), preserva todos os campos omitidos no `PUT`, recusa a gravação se o token vier mascarado (`chatwoot_token_masked`) ou ausente numa integração já configurada (`chatwoot_token_missing`), valida URL HTTPS pública na prévia e na execução, oculta caminhos de URL de integração (`/…`) nas respostas e mostra **antes e depois** sem token na prévia.
- `orkesio_update_label` preserva `name` e `color` omitidos via leitura prévia antes do `PUT /labels`.
- Todas as demais ferramentas de edição usam `PATCH` parcial com campos opcionais.

### Campanhas e disparo em massa

`orkesio_create_campaign` e `orkesio_delete_many_campaigns` usam `BulkDestructive: true` (`PermissionDelete` + `sdkmcp.AllowBulkDestructive()`), porque o `go-sdk-mcp` v0.1.0 exige `PermissionDelete` em ferramentas marcadas com `BulkDestructive`. `orkesio_create_campaign` mostra o total de destinatários (e avisa `"showing first 5 of N"` quando há mais de 5), e `orkesio_delete_many_campaigns` exige ao menos um filtro e consulta `Campaigns.List` para informar quantas campanhas serão afetadas.

## Múltiplas contas e proteções

- **Isolamento por usuário:** `AccountRegistry` separa contas por `Identity.Subject`; conta ambígua ou inexistente retorna erro claro sem adivinhar.
- **Conteúdo de terceiros:** mensagens, nomes de contato, nomes de grupo, etiquetas, legendas, nomes de arquivo, notas, leads e posts de status/canais são embrulhados em `untrusted_content`, com aviso nas instruções do servidor (`ServerInstructions()`).
- **Limite horário de `orkesio_check_numbers`:** conta o total de **números** consultados por `(usuário, conta)` na janela móvel de 1 hora (padrão: 60 números/hora, ajustável via `WithCheckNumbersHourlyLimit`).
