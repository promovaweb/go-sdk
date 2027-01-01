# Mensagens, tópicos, histórico, webhooks e moderação

## Padrão seguro de menções (`MentionPolicy`)

Por padrão, `SendMessage`, `ReplyMessage`, `SendDirectMessage`, `OpenThread` (`InitialMessage`) e `SendWebhook` enviam:

```json
{"parse": []}
```

Isso garante que **nenhuma notificação é disparada**, incluindo:

- `@everyone` e `@here` (recusados com `ErrMentionNotAllowed` sem `AllowEveryone: true`);
- menções a cargos `<@&role_id>` (recusadas com `ErrMentionNotAllowed` sem `AllowRoles: true`);
- **menções a pessoas `<@user_id>`**: o texto aparece formatado no Discord, mas a pessoa **não recebe notificação** no padrão seguro.

Para notificar **apenas pessoas específicas** (recomendado):

```go
_, err := bot.SendMessage(ctx, discord.SendMessageRequest{
	ChannelID: "111111111111111111",
	Content:   "Oi <@333333333333333333> e <@444444444444444444>, revisão pronta.",
	Mentions: discord.MentionPolicy{
		UserIDs: []string{"333333333333333333"}, // só esta pessoa recebe ping
	},
})
```

Para liberar todas as menções a usuários presentes no texto, use `AllowUsers: true` (mutuamente exclusivo com `UserIDs`). Em `ReplyMessage`, o autor da mensagem original só é notificado se `PingRepliedUser: true`.

## Tópicos e mensagens diretas

- **`bot.OpenThread`:** cria tópico no canal (`DISCORDBOT_CREATE_THREAD`) ou a partir de uma mensagem (`MessageID` preenchido → `DISCORDBOT_CREATE_THREAD_FROM_MESSAGE`). Opções incompatíveis com a ação escolhida são recusadas antes do envio.
- **`bot.SendDirectMessage`:** abre a DM (`DISCORDBOT_CREATE_DM`) e envia a mensagem (`DISCORDBOT_CREATE_MESSAGE`). Se o envio falhar, devolve `DMChannelID`, `LogIDs` e `Raws` das duas etapas junto com o erro.

## Histórico em ordem cronológica (`ReadChannelHistory`)

`bot.ReadChannelHistory` pagina `DISCORDBOT_LIST_MESSAGES` (`Before`, `After` ou `Around` mutuamente exclusivos), para em cursor repetido com `ErrRepeatedCursor` devolvendo o parcial, marca `Truncated: true` quando `MaxMessages` ou `MaxPages` interrompe a leitura e ordena todas as mensagens **da mais antiga para a mais nova** comparando snowflakes como `uint64` (sem `float64`).

> **Atenção:** sem a permissão `READ_MESSAGE_HISTORY` ou o intent privilegiado `MESSAGE_CONTENT`, o Discord pode devolver mensagens com `Content` vazio mesmo com resposta HTTP 200.

## Webhooks oficiais e proteção de segredos (`SendWebhook`)

Informe `WebhookID` + `WebhookToken` (`discord.NewSecret(...)`) **ou** `WebhookURL` (`discord.NewSecret(...)`), mutuamente exclusivos. `WebhookURL` aceita apenas `https` nos hosts oficiais do Discord (`discord.com`, `discordapp.com`, `ptb.discord.com`, `canary.discord.com`, `ptb.discordapp.com`, `canary.discordapp.com`) no formato `/api[/vN]/webhooks/<id>/<token>`.

Tokens e URLs de webhook nunca aparecem em `String()`, `GoString()`, `%v`, `%+v`, `%#v`, `MarshalJSON()`, `MarshalText()`, `Raw`, `Data`, `LogID` nem na causa embrulhada de erros (`errors.Unwrap`), inclusive em formatos escapados em JSON (`\/`) ou URL (`%2F`).

> **Ferramentas diretas que devolvem o token do webhook por natureza:** `CreateWebhook`, `GetWebhook`, `GetWebhookByToken`, `GetGuildWebhooks`, `ListChannelWebhooks`, `UpdateWebhook` e `UpdateWebhookByToken` retornam o objeto de configuração do webhook (que pode incluir `token`) em `ToolResult.Data` quando bem-sucedidas; trate `ToolResult.Data` como segredo (`ToolResult.String()` e `GoString()` nunca imprimem `Data`). Em caso de erro, todas as ferramentas diretas redatam o token em todos os campos.

## Moderação e exclusões com confirmação explícita

Todas as operações destrutivas abaixo exigem `Confirm: true` (recusam com `ErrConfirmationRequired` antes do envio) e nunca são repetidas automaticamente:

- `bot.BanMember` (`DeleteMessageSeconds` de 0 a 604800)
- `bot.BulkBanMembers` (1 a 200 usuários únicos; IDs repetidos são removidos antes do envio; devolve `BulkBanResult` com `BannedUsers` e `FailedUsers` e retorna `ErrBulkBanPartial` quando algum usuário falha)
- `bot.KickMember`
- `bot.PurgeMessages` (2 a 100 mensagens únicas com menos de 14 dias; IDs repetidos são removidos antes de validar o mínimo de 2)
- `bot.RemoveChannel`
- `bot.RemoveGuild` (exige também `ConfirmGuildID == GuildID`)
