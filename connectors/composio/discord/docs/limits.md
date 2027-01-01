# Limites e contagem de caracteres

## Como o Discord conta caracteres

O Discord conta o comprimento de textos em **code points Unicode** (`utf8.RuneCountInString` em Go), e não em bytes UTF-8 nem em grafemas visuais:

- Emoji simples (ex.: `🔥`): **1** code point.
- Bandeira regional (ex.: `🇧🇷`): **2** code points.
- Emoji composto com ZWJ (ex.: `👨‍👩‍👧‍👦`): **7** code points (4 emojis + 3 conectores ZWJ).
- Letra com acento combinante (`e\u0301`): **2** code points.

O texto da pessoa é sempre enviado exatamente como informado, **sem `TrimSpace`**.

## Limites validados antes do envio

| Campo / Recurso | Limite oficial |
| --- | --- |
| `Content` (mensagem ou webhook) | 2.000 code points |
| `Embeds` por mensagem | Até 10 |
| `Embed.Title` | 256 code points |
| `Embed.Description` | 4.096 code points |
| `Embed.Fields` | Até 25 campos (`Name` ≤ 256, `Value` ≤ 1.024) |
| `Embed.Footer.Text` | 2.048 code points |
| `Embed.Author.Name` | 256 code points |
| Soma de textos de todos os embeds | 6.000 code points |
| `Name` de tópico / `ThreadName` de webhook | 100 code points |
| `Username` de webhook | 80 code points |
| `SlowmodeSeconds` (`rate_limit_per_user`) | 0 a 21.600 s (6 horas) |
| `ReadChannelHistory` (`PageSize`) | 1 a 100 (padrão 50) |
| `ListGuilds` (`PageSize`) | 1 a 200 (padrão 200) |
| `PurgeMessages` | 2 a 100 mensagens, todas com menos de 14 dias |
| `BulkBanMembers` | 1 a 200 usuários; `DeleteMessageSeconds` ≤ 604.800 (7 dias) |
| `MentionPolicy.UserIDs` / `RoleIDs` | Até 100 IDs cada |
