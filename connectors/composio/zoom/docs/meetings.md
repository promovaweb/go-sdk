# Reuniões, presença, gravações, transcrição e resumo

Além das 113 ações tipadas em `tools.go`, o pacote oferece sete atalhos de alto nível sem JSON cru na entrada, com leitura tolerante, `LogID`/`LogIDs` e `Raw`/`Raws` preservados inclusive em erro.

## 1. Agendar reunião (`ScheduleMeeting`)

Cria uma reunião agendada (`type: 2`) preservando a hora de parede no fuso IANA informado, sem deslocar o horário (inclusive em fusos com horário de verão, como `America/New_York` ou `Europe/London`).

- Se `Timezone` for omitido, o atalho usa `StartTime.Location()` quando ela for uma zona IANA válida. `time.Local` é recusado para evitar troca silenciosa de horário conforme a máquina.
- `Topic` e `Agenda` passam sem `TrimSpace`. `Agenda` respeita o limite de 2.000 caracteres do Zoom.
- Nunca repete automaticamente em falha. Se a resposta não trouxer `ID` nem `JoinURL`, devolve `ErrMeetingResultUncertain` orientando conferir antes de repetir.

### Segredos protegidos (`ProtectedValue` e `JoinURL`)

No Zoom, `start_url` dá controle de anfitrião sem login e a senha da reunião é um segredo. O `join_url` também pode trazer a senha embutida em `pwd=`.

- `StartURL` e `Password` são devolvidos no tipo `ProtectedValue`: `String()`, `GoString()`, `%v`, `%+v`, `%#v`, `%s`, `%q` e `MarshalText` imprimem `[REDACTED]`. Para ler o valor real, chame `.Value()`.
- `JoinURL` continua acessível diretamente como campo `string` (para enviar ao convidado), mas tem `pwd=` e `zak=` mascarados em `String()`, `GoString()`, `%+v`, `%#v` e mensagens de erro. O campo `Raw` também sai redigido na formatação.

## 2. Próximas reuniões (`UpcomingMeetings`)

Pagina `ListMeetings` por `next_page_token` até `MaxPages` (padrão 50) ou `MaxItems`.

- Identificadores numéricos longos (acima de 32 bits ou 53 bits) são lidos como `string` sem passar por `float64`.
- Se o servidor repetir `next_page_token`, devolve `ErrRepeatedPageToken` junto com as reuniões já lidas, `LogIDs` e `Raws`.
- Quando `MaxPages` ou `MaxItems` interrompe a leitura, marca `Truncated: true` sem devolver cursor enganoso.

## 3. Lista de presença (`AttendanceReport`)

Pagina `GetPastMeetingParticipants` e calcula o tempo total de presença por pessoa.

- Sessões sobrepostas da mesma pessoa (por exemplo, entrada simultânea pelo computador e celular) são fundidas antes da soma de `TotalDuration`, sem contar duas vezes.
- Sessão sem `leave_time` marca `Ongoing: true` ("em andamento"). Se você informar `MeetingEndTime`, a sessão aberta é limitada a esse horário e marcada com `EndEstimated: true` (nunca usa o relógio atual).
- **Identidade incerta (`IdentityUncertain`)**: o agrupamento prioriza `user_email`, depois `user_id` e depois `id`. Uma pessoa com e-mail ou ID nunca é fundida com outra que tenha apenas o mesmo nome. Quando o Zoom devolve somente `name` (sem e-mail nem identificador), o atalho agrupa por nome e marca `IdentityUncertain: true` para avisar que duas pessoas diferentes com o mesmo nome não podem ser separadas com segurança.
- Se um participante vier sem nenhum identificador (`user_email`, `user_id`, `id` ou `name`), devolve `ErrUnrecognizedResponse` junto com os registros já lidos.

## 4. Gravações (`MeetingRecordings` e `DeleteRecordings`)

- `MeetingRecordings` consulta `GetMeetingRecordings`, protege `Password` e `DownloadAccessToken` em `ProtectedValue` e recusa `TokenTTLSeconds` quando `IncludeDownloadToken` não for `true`.
- `DeleteRecordings` envia `action: "trash"` por padrão (envia para a lixeira, recuperável). Com `RecordingID` vazio apaga todas as gravações da reunião; com `RecordingID` preenchido apaga apenas aquele arquivo.
- Exclusão definitiva exige `Permanent: true` **e** `ConfirmPermanentDelete: true`. Sem confirmação explícita, recusa com `ErrConfirmationRequired` antes de chamar a API. Nunca repete automaticamente.

## 5. Transcrição (`MeetingTranscript`)

Chama `GetMeetingTranscript`, preserva o texto integral em `Content` sem `TrimSpace` e extrai falas WebVTT em `Cues` (`Start`, `End`, `Speaker`, `Text`) quando o conteúdo for VTT.

## 6. Resumo IA (`MeetingSummary`)

Aceita exatamente um identificador: `MeetingUUID` (UUID de instância) ou `MeetingID` (ID numérico).

- Para reuniões recorrentes ou quando você tem apenas o ID numérico, informar `MeetingID` faz o atalho consultar `ListPastMeetingInstances`, escolher a instância mais recente por `start_time` e buscar o resumo dela em `GetMeetingSummary`, retornando `LogIDs` e `Raws` de todas as chamadas.
- `Overview` e os textos de `Details` são preservados sem `TrimSpace`.

## UUIDs com `/` ou `//` (`EncodeZoomUUID`)

Na API do Zoom, UUIDs de instância que começam com `/` ou contêm `//` precisam ser codificados duas vezes em URL (`%252F`). Todos os atalhos (`AttendanceReport`, `MeetingRecordings`, `DeleteRecordings`, `MeetingTranscript` e `MeetingSummary`) aplicam `EncodeZoomUUID` automaticamente. Para chamadas diretas a `GetMeeting` ou outras ações brutas, você pode chamar `zoom.EncodeZoomUUID(uuid)` diretamente.
