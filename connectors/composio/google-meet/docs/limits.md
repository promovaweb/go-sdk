# Limites e particularidades do Google Meet

## Edições do Google Workspace

- **Gravações** (`ListRecordings`, `GetRecording`, `ConferenceRecordings`) e **Smart Notes do Gemini** (`ListSmartNotes`, `GetSmartNote`) exigem edições compatíveis do Google Workspace (como Business Standard/Plus, Enterprise Standard/Plus, Education Plus ou Essentials). Em contas sem esse recurso, a API retorna HTTP `403`.
- Após o término de uma reunião, gravações e transcrições podem levar alguns minutos para serem processadas. Uma lista vazia logo após o fim da chamada pode ser temporária.

## Cotas e lotes

- A Google Meet REST API aplica cotas por minuto e diárias (`429` / `Quota Exhausted`). No app OAuth gerenciado pelo Composio a cota é compartilhada; para volume alto, configure OAuth próprio.
- Contas Google possuem limite aproximado de 50 refresh tokens ativos por cliente OAuth.
- `BatchUpdateMembers` aceita entre **1 e 500 membros** por chamada; listas vazias são recusadas antes do envio.

## Sem upload/download binário e sem gatilhos

- Este toolkit possui **0 gatilhos** (sem webhooks nativos).
- Não há upload nem download binário de vídeo ou texto no toolkit Google Meet: gravações retornam o ID do arquivo MP4 no Google Drive (`DriveFileID` / `ExportURI`) e transcrições/Smart Notes retornam referências do Google Docs.

## Ações irreversíveis e paginação

- `EndActiveConference` (e o atalho `EndConference`) encerra imediatamente a conferência ativa, desconectando todos os participantes, e **não pode ser desfeita**. `EndConference` exige `ConfirmEndActive: true`.
- `DeleteMember` remove definitivamente o papel configurado do membro na sala e **não se repete automaticamente**.
- Os atalhos paginados (`AttendanceReport`, `FullTranscript` e `ConferenceRecordings`) aplicam limite de páginas (`MaxPages`), interrompem em cursor repetido (`ErrRepeatedPageToken`) e devolvem o que já foi lido junto com o erro.

## Dados pessoais nas respostas

As respostas de participantes, sessões, transcrições e Smart Notes podem conter nomes, e-mails, telefones, horários de permanência e falas completas de reuniões. Trate `Raw` e os resultados conforme a política de privacidade da sua aplicação.
