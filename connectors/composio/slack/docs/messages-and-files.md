# Mensagens, threads, busca e arquivos

Além das 176 ferramentas tipadas em [tools.md](tools.md), o pacote oferece atalhos para os fluxos mais comuns do Slack, com validação local antes do envio, preservação de `LogID`/`LogIDs` e `Raw`/`Raws` (inclusive em erro) e proteção contra ações acidentais.

> **Lembrete:** todas as ações rodam com o **User Token da pessoa conectada**, não como bot.

## Proteção contra menções em massa

Os atalhos `WriteMessage`, `ReplyThread`, `SchedulePost` e `UploadStream` (`InitialComment`) recusam automaticamente com `ErrBroadcastMentionNotAllowed` qualquer texto que contenha:

- `<!channel>`
- `<!here>`
- `<!everyone>`
- `<!subteam^ID>` (menções a grupos de usuários, com ou sem rótulo `|...`)

Para autorizar explicitamente uma menção em massa, defina `AllowBroadcastMentions: true`.

Segundo a documentação oficial da API do Slack, `@channel`, `@here` e `@everyone` escritos soltos em `markdown_text` são tratados como texto literal e não disparam notificação.

## Enviar mensagem (`WriteMessage`) e responder em thread (`ReplyThread`)

- Aceita `Channel` (ID ou nome) **ou** `UserIDs` (1 a 8 IDs de usuário para abrir/retomar DM ou MPIM via `SLACK_OPEN_DM` antes de enviar). Os dois campos são mutuamente exclusivos.
- O campo `Markdown` passa exatamente como veio, sem `TrimSpace`.
- Se `UserIDs` abrir a conversa com sucesso e o envio seguinte falhar, o `WriteMessageResult` retornado **já traz `Channel` preenchido** com o ID da conversa aberta, além de `LogIDs` e `Raws` das duas chamadas.
- `UnfurlMedia` tem padrão `true` no Slack; passe um ponteiro para `false` para desativar pré-visualizações explicitamente.
- Tentativa única (sem retry automático). Se o Slack responder sem `ts`, o atalho devolve `ErrMessageResultUncertain` avisando para conferir no Slack antes de repetir.

## Agendar mensagem (`SchedulePost`)

- Valida que `PostAt` está estritamente no futuro e dentro do limite oficial de **120 dias** do Slack (avaliado em UTC).
- `BroadcastToChannel: true` exige `ThreadTS`.
- Assim como em `WriteMessage`, se `UserIDs` abrir o DM e o agendamento falhar depois, `SchedulePostResult.Channel` devolve o canal aberto.
- **Limitação conhecida do Slack:** `unfurl_links` e `unfurl_media` podem não ser respeitados em mensagens agendadas (`chat.scheduleMessage`).

## Ler thread completa em ordem (`ReadThread`)

- Pagina `SLACK_FETCH_MESSAGE_THREAD_FROM_A_CONVERSATION` automaticamente por cursor até `MaxPages` (padrão 50) ou `MaxMessages`.
- Ordena todas as mensagens cronologicamente pelo timestamp `ts` **sem usar `float64`** (preservando precisão de microssegundos) e separa a mensagem-raiz em `Parent`.
- Se `MaxMessages` cortar no meio de uma página, `Truncated` sai `true` e `NextCursor` fica vazio para evitar pular mensagens na continuação.
- Se o Slack repetir um cursor, para imediatamente devolvendo o que já leu junto com `ErrRepeatedCursor`.

## Buscar mensagens (`FindMessages`)

- Pagina `SLACK_SEARCH_MESSAGES` por cursor (`*` na primeira página quando `MaxPages > 1`), preservando `Query` sem `TrimSpace`.
- Aceita `Sort` (`"score"` ou `"timestamp"`), `SortDir` (`"asc"` ou `"desc"`) e `Count` de `1` a `100` (padrão `20`).
- Devolve `Total` como `*int64` (`nil` quando o Slack não informar o campo) e resultados parciais em caso de falha na página seguinte ou cursor repetido.

## Enviar arquivo em fluxo (`UploadStream`)

Executa o fluxo oficial em duas etapas do Slack: `SLACK_RESERVE_FILE_UPLOAD` -> `POST` dos bytes em fluxo -> `SLACK_COMPLETE_EXTERNAL_FILE_UPLOAD`.

- Para `io.Reader` sem `io.Seeker`, grava em arquivo temporário (fechado antes de remover, compatível com Windows) para descobrir o tamanho exato sem carregar tudo na memória.
- **URL de upload secreta:** a `upload_url` temporária devolvida pela etapa 1 nunca aparece em mensagens de erro, nem em `String()` ou `GoString()`.
- Se a etapa 3 falhar depois do envio dos bytes, o resultado devolve o `FileID` reservado e todos os `LogIDs`/`Raws`, avisando para conferir no Slack antes de repetir.

## Baixar arquivo (`DownloadTo`) e revogar URL pública

A ação `SLACK_DOWNLOAD_SLACK_FILE` na Composio baixa o arquivo do Slack e o expõe em uma **URL pública**. Por segurança:

1. `DownloadTo` **recusa** a chamada com `ErrPublicExposureRequired` se `AllowPublicURL: true` não for informado explicitamente.
2. O resultado (`DownloadFileResult`) omite a URL pública em `String()` e `GoString()`.
3. **Como desfazer a URL pública logo após o download:** revogue o compartilhamento público chamando `RevokeFilePublicSharing` (`SLACK_REVOKE_FILE_PUBLIC_SHARING`):

```go
var buf bytes.Buffer
res, err := client.DownloadTo(ctx, slack.DownloadFileRequest{
	FileID:         fileID,
	AllowPublicURL: true,
}, &buf)
if err != nil {
	return err
}

// Revoga a URL pública gerada no Slack assim que o download terminar.
if _, _, revokeErr := client.RevokeFilePublicSharing(ctx, slack.RevokeFilePublicSharingParams{
	File: res.FileID,
}); revokeErr != nil {
	return revokeErr
}
```
