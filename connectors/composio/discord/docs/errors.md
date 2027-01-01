# Erros e novas tentativas

## Separação de erros

- **Falhas da API do Discord:** retornam `*ProviderError`, compatível com `errors.Is(err, discord.ErrProviderAPI)` e `errors.Is(err, composio.ErrProviderError)`. Use `errors.As(err, &pe)` para ler `Code`, `Status`, `LogID` e `Unwrap()` para o `*composio.ToolExecutionError`.
- **Falhas da plataforma Composio** (conta conectada ausente, parâmetro inválido, auth config): permanecem `*composio.ToolExecutionError`.

## Sentinelas exportadas

- `ErrProviderAPI` — erro originado na API do Discord.
- `ErrUnrecognizedResponse` — resposta bem-sucedida com formato não reconhecido; `LogID`/`LogIDs` e `Raw`/`Raws` continuam preenchidos.
- `ErrMentionNotAllowed` — `@everyone`, `@here` ou `<@&role_id>` sem opt-in explícito.
- `ErrConfirmationRequired` — operação destrutiva sem `Confirm: true` (ou `ConfirmGuildID` divergente em `RemoveGuild`).
- `ErrBulkBanPartial` — `BulkBanMembers` concluiu com um ou mais IDs em `FailedUsers`; `BannedUsers`, `FailedUsers`, `LogID` e `Raw` continuam preenchidos no resultado.
- `ErrMessageResultUncertain` / `ErrActionResultUncertain` — escrita concluída sem ID na resposta; confira no Discord antes de repetir.
- `ErrRepeatedCursor` — cursor/ID repetido durante paginação; resultados parciais já lidos são devolvidos junto com o erro.

## Sem novas tentativas em escrita e redação de segredos

Nenhuma operação de envio, resposta, tópico, DM, webhook, banimento, expulsão ou exclusão é repetida automaticamente. Tokens e URLs de webhook são redatados em `*ProviderError.Error()` e em erros sanitizados de `SendWebhook`.
