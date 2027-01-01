# Lista de ferramentas do toolkit Google Meet (25 ações)

Referência das 25 ferramentas do toolkit Google Meet na Composio cobertas pelo pacote `meet`.

- **Fonte oficial**: <https://docs.composio.dev/toolkits/googlemeet>
- **Versão fixada padrão (`DefaultVersion`)**: `20261125_00`
- **Data da conferência**: 01/01/2027

| Método Go | Slug Composio | Categoria | Observação |
| --- | --- | --- | --- |
| `BatchUpdateMembers` | `GOOGLEMEET_BATCH_UPDATE_MEMBERS` | Membros | Escrita, sem retry |
| `CreateMember` | `GOOGLEMEET_CREATE_MEMBER` | Membros | Escrita, sem retry |
| `CreateSpace` | `GOOGLEMEET_CREATE_MEET` | Salas | Escrita, sem retry |
| `DeleteMember` | `GOOGLEMEET_DELETE_MEMBER` | Membros | Exclusão definitiva, sem retry |
| `EndActiveConference` | `GOOGLEMEET_END_ACTIVE_CONFERENCE` | Salas | Escrita irreversível, sem retry |
| `GetConferenceRecord` | `GOOGLEMEET_GET_CONFERENCE_RECORD_BY_NAME` | Conferências | Leitura |
| `GetMember` | `GOOGLEMEET_GET_MEMBER` | Membros | Leitura |
| `GetParticipant` | `GOOGLEMEET_GET_PARTICIPANT` | Participantes e sessões | Leitura |
| `GetParticipantSession` | `GOOGLEMEET_GET_PARTICIPANT_SESSION` | Participantes e sessões | Leitura |
| `GetRecording` | `GOOGLEMEET_GET_RECORDING` | Gravações | Leitura |
| `GetRecordingsByConference` | `GOOGLEMEET_GET_RECORDINGS_BY_CONFERENCE_RECORD_ID` | Gravações | Leitura |
| `GetSmartNote` | `GOOGLEMEET_GET_SMART_NOTE` | Smart Notes | Leitura |
| `GetSpace` | `GOOGLEMEET_GET_MEET` | Salas | Leitura |
| `GetTranscript` | `GOOGLEMEET_GET_TRANSCRIPT` | Transcrições | Leitura |
| `GetTranscriptEntry` | `GOOGLEMEET_GET_TRANSCRIPT_ENTRY` | Transcrições | Leitura |
| `ListConferenceRecords` | `GOOGLEMEET_LIST_CONFERENCE_RECORDS` | Conferências | Leitura |
| `ListMembers` | `GOOGLEMEET_LIST_MEMBERS` | Membros | Leitura |
| `ListParticipantSessions` | `GOOGLEMEET_LIST_PARTICIPANT_SESSIONS` | Participantes e sessões | Leitura |
| `ListParticipants` | `GOOGLEMEET_LIST_PARTICIPANTS` | Participantes e sessões | Leitura |
| `ListRecordings` | `GOOGLEMEET_LIST_RECORDINGS` | Gravações | Leitura |
| `ListSmartNotes` | `GOOGLEMEET_LIST_SMART_NOTES` | Smart Notes | Leitura |
| `ListTranscriptEntries` | `GOOGLEMEET_LIST_TRANSCRIPT_ENTRIES` | Transcrições | Leitura |
| `ListTranscripts` | `GOOGLEMEET_GET_TRANSCRIPTS_BY_CONFERENCE_RECORD_ID` | Transcrições | Leitura |
| `UpdateMember` | `GOOGLEMEET_UPDATE_MEMBER` | Membros | Escrita, sem retry |
| `UpdateSpace` | `GOOGLEMEET_UPDATE_SPACE` | Salas | Escrita, sem retry |

## Atalhos de alto nível (`helpers.go`)

Além das 25 ferramentas diretas acima, o pacote oferece 6 atalhos para as tarefas mais comuns, sempre preservando `LogID`/`LogIDs` e `Raw`/`Raws` de todas as chamadas (inclusive em erro) e devolvendo `ErrUnrecognizedResponse` quando a forma da resposta não for reconhecida:

- `CreateRoom`: cria sala com acesso, moderação, gravação/transcrição/Smart Notes automáticas e co-hosts opcionais; preserva `Raw` como a resposta da sala criada, grava as respostas dos co-hosts em `CoHostRaws` (e todas em `Raws`) e, em falha parcial, devolve a sala criada indicando no erro qual e-mail falhou.
- `LatestConference`: busca a conferência mais recente por `StartTime`, com filtro por sala, código da reunião ou EBNF.
- `AttendanceReport`: lê a conferência uma vez (`GetConferenceRecord`), pagina participantes e sessões, soma o tempo total por pessoa fundindo sessões sobrepostas e marca sessão sem saída como em andamento (`Ongoing: true`) somente se a conferência também não terminou; caso a conferência já tenha `EndTime`, a sessão sem saída é limitada a esse `EndTime` com `EndEstimated: true` (nunca até `Now`). Participante sem identificação devolve `ErrUnrecognizedResponse` junto com os itens já lidos.
- `FullTranscript`: sem `TranscriptID`, percorre todas as páginas de `ListTranscripts` para encontrar a transcrição mais recente; com `TranscriptID`, preenche `State`, `DocsDocumentID` e `ExportURI` via `GetTranscript`. Lê todas as páginas de falas ordenando as datadas por `StartTime` e mantendo falas com horário ausente ou inválido na posição exata em que chegaram, preserva `Text` sem `TrimSpace` e opcionalmente resolve os nomes dos falantes (se a busca de participantes falhar, devolve a transcrição já lida junto com o erro).
- `ConferenceRecordings`: lista todas as gravações da conferência com IDs e links do Google Drive, com limite de páginas (`Truncated: true` quando restam páginas) e proteção contra cursor repetido.
- `EndConference`: encerra uma conferência ativa exigindo `ConfirmEndActive: true` (sem repetição automática).
