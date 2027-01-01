# Limites e cuidados do Zoom

## Cotas e janelas documentadas no toolkit

- **Criação de reuniões (`ZOOM_CREATE_A_MEETING`)**: limite de **100 requisições por dia por anfitrião**. O campo `agenda` aceita no máximo **2.000 caracteres**. O `start_url` do anfitrião expira em **2 horas** para usuários comuns (ou 90 dias para `custCreate`).
- **Participantes e instâncias passadas (`ZOOM_GET_PAST_MEETING_PARTICIPANTS`, `ZOOM_LIST_PAST_MEETING_INSTANCES`)**: o Zoom cobre até os **últimos 15 meses**. Reuniões de 1 único participante ficam de fora por padrão.
- **Resumo IA (`ZOOM_GET_A_MEETING_SUMMARY`)**: aceita apenas **UUID de instância passada** (não o UUID da definição em `list_meetings`). Reuniões com criptografia ponta a ponta (E2EE) não geram resumo.
- **Gravações em nuvem (`ZOOM_LIST_ALL_RECORDINGS`)**: janela máxima de **1 mês** entre `from` e `to`.
- **Arquivos arquivados (`ZOOM_LIST_ARCHIVED_FILES`)**: janela máxima de **7 dias** e requer o recurso *Meeting and Webinar Archiving*.
- **Paginação (`next_page_token`)**: tokens expiram em **15 minutos**; não introduza atrasos longos entre páginas.
- **Whiteboards em lote**: `CreateWhiteboardExport`, `MoveWhiteboardsToProject` e `RemoveWhiteboardsFromProject` aceitam até **50 IDs** por chamada; colaboradores até **100** por chamada.
- **Lotes CRM do ZRA**: até **2.000 itens** por chamada (`CreateZRACRMAccounts`, `Contacts`, `Deals`, `Leads`).

## UUIDs com `/` ou `//`

UUIDs de reunião ou instância que começam com `/` ou contêm `//` precisam de codificação dupla em URL (`%252F`). Os atalhos do pacote aplicam `EncodeZoomUUID` automaticamente; ao chamar ações brutas diretamente (como `GetMeeting`), passe `zoom.EncodeZoomUUID(uuid)`.

## Ações irreversíveis e sem repetição automática

Nenhuma ação de escrita ou exclusão é repetida automaticamente pelo pacote. As ações abaixo podem apagar dados definitivamente, revogar acessos ou notificar pessoas:

- `DeleteMeeting` (`ZOOM_DELETE_A_MEETING`)
- `DeleteMeetingRecordings` (`ZOOM_DELETE_MEETING_RECORDINGS`) e `DeleteRecordingFile` (`ZOOM_DELETE_RECORDING_FILE`) — enviam para a lixeira por padrão (`action: "trash"`), mas `action: "delete"` apaga definitivamente.
- `DeleteWhiteboard`, `DeleteProject`, `RemoveWhiteboardsFromProject`, `DeleteWhiteboardCollaborator`, `DeleteProjectCollaborator`
- `DeleteZRAConversation`, `DeleteZRAConversationComment`, `DeleteZRACRMSettings`, `DeleteZRADealActivities`
- `AddMeetingRegistrant`, `AddWebinarRegistrant` (podem disparar e-mails de confirmação)
- `CreateZRACRMAccounts`, `CreateZRACRMContacts`, `CreateZRACRMDeals`, `CreateZRACRMLeads` (podem atualizar ou excluir registros em lote)

## Ações legadas do Zoom IQ

As ações `ZOOM_*_IQ_*` foram substituídas pelas equivalentes `ZOOM_*_ZRA_*` após a mudança de nome do Zoom IQ para Zoom Revenue Accelerator. Elas permanecem disponíveis por compatibilidade com a marcação `Deprecated:` apontando para a substituta em ZRA.
