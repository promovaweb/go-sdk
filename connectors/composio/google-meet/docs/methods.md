# Referência de métodos do Google Meet (Composio) SDK para Go

SDK da Promovaweb para você integrar o Google Meet pelo Composio no seu sistema desenvolvido em Go.

## Sumário

- [Client](#client)
  - [`Client.AttendanceReport`](#clientattendancereport): Consulta o registro da conferência, percorre todos os participantes e suas sessões e calcula a duração real de presença sem contar intervalos sobrepostos duas vezes.
  - [`Client.BatchUpdateMembers`](#clientbatchupdatemembers): Aplica atualizações de papel ou e-mail em vários membros do mesmo espaço de reunião em uma só requisição, modificando permissões da sala sem repetição automática em caso de falha.
  - [`Client.ConferenceRecordings`](#clientconferencerecordings): Percorre todas as páginas de gravações de uma conferência e devolve estado, horários e links do Google Drive já estruturados.
  - [`Client.CreateMember`](#clientcreatemember): Adiciona uma pessoa como membro pré-configurado de um espaço do Google Meet, concedendo papel de coanfitrião ou acesso definido na sala.
  - [`Client.CreateRoom`](#clientcreateroom): Cria um novo espaço de reunião no Google Meet com política de acesso, moderação e gravação automática configuradas e cadastra os coanfitriões informados na sequência.
  - [`Client.CreateSpace`](#clientcreatespace): Cria um espaço de reunião no Google Meet enviando diretamente o objeto JSON de configuração aceito pela ferramenta do Composio.
  - [`Client.DeleteMember`](#clientdeletemember): Remove o papel pré-configurado de um membro em um espaço do Google Meet, revogando privilégios como o de coanfitrião.
  - [`Client.EndActiveConference`](#clientendactiveconference): Encerra imediatamente a conferência em andamento no espaço informado, desconectando na hora todos os participantes conectados, sem exigir confirmação prévia.
  - [`Client.EndConference`](#clientendconference): Derruba a conferência ativa de um espaço desconectando todos os participantes, mas exige confirmação explícita no pedido antes de chamar o Google Meet.
  - [`Client.FullTranscript`](#clientfulltranscript): Baixa todas as páginas de uma transcrição, ordena as falas datadas cronologicamente mantendo o texto original intacto e opcionalmente resolve o nome de quem falou.
  - [`Client.GetConferenceRecord`](#clientgetconferencerecord): Consulta os metadados de um registro de conferência pelo nome completo, incluindo espaço associado e horários de início e término.
  - [`Client.GetMember`](#clientgetmember): Lê o e-mail e o papel configurado de um membro específico dentro de um espaço do Google Meet.
  - [`Client.GetParticipant`](#clientgetparticipant): Obtém os dados de identificação e o primeiro e último horário de presença de um participante em uma conferência.
  - [`Client.GetParticipantSession`](#clientgetparticipantsession): Busca os horários exatos de entrada e saída de uma sessão individual de conexão de um participante.
  - [`Client.GetRecording`](#clientgetrecording): Consulta o estado, o período e o arquivo de destino no Google Drive de uma gravação individual.
  - [`Client.GetRecordingsByConference`](#clientgetrecordingsbyconference): Obtém as gravações vinculadas a uma conferência informando apenas o identificador curto do registro.
  - [`Client.GetSmartNote`](#clientgetsmartnote): Busca os metadados e o destino de uma anotação inteligente gerada automaticamente pelo Google Meet em uma conferência.
  - [`Client.GetSpace`](#clientgetspace): Retorna o link da reunião, o código, a conferência ativa e as configurações de acesso de um espaço do Google Meet.
  - [`Client.GetTranscript`](#clientgettranscript): Consulta o estado e o link do documento no Google Docs de uma transcrição específica.
  - [`Client.GetTranscriptEntry`](#clientgettranscriptentry): Lê uma fala específica dentro de uma transcrição, trazendo texto, idioma, orador e marcações de tempo.
  - [`Client.LatestConference`](#clientlatestconference): Busca a conferência mais recente que corresponde ao espaço, código da reunião ou filtro informado, escolhendo pelo maior horário de início.
  - [`Client.ListConferenceRecords`](#clientlistconferencerecords): Lista registros de conferências da conta com suporte a filtro EBNF por código, espaço ou período e paginação manual.
  - [`Client.ListMembers`](#clientlistmembers): Lista os membros pré-configurados de um espaço do Google Meet, com paginação e seleção opcional de campos.
  - [`Client.ListParticipantSessions`](#clientlistparticipantsessions): Lista todas as sessões de entrada e saída de um participante em uma conferência, permitindo filtrar por janela de horário.
  - [`Client.ListParticipants`](#clientlistparticipants): Lista uma página de participantes de uma conferência, com filtro opcional por horários de entrada e saída.
  - [`Client.ListRecordings`](#clientlistrecordings): Lista uma página de gravações associadas a um registro de conferência pelo nome completo do recurso.
  - [`Client.ListSmartNotes`](#clientlistsmartnotes): Lista as anotações inteligentes geradas pelo Google Meet em uma conferência específica.
  - [`Client.ListTranscriptEntries`](#clientlisttranscriptentries): Lista uma página de falas individuais de uma transcrição usando os identificadores da conferência e da transcrição.
  - [`Client.ListTranscripts`](#clientlisttranscripts): Lista as transcrições disponíveis para um registro de conferência, com paginação manual.
  - [`Client.UpdateMember`](#clientupdatemember): Altera o papel ou o e-mail de um membro já cadastrado em um espaço do Google Meet, atualizando suas permissões na sala conforme a máscara informada.
  - [`Client.UpdateSpace`](#clientupdatespace): Modifica as regras de acesso, moderação ou gravação automática de um espaço do Google Meet, aplicando imediatamente as mudanças aos próximos acessos.
  - [`Client.Version`](#clientversion): Devolve a versão do toolkit Google Meet atualmente fixada na instância do cliente.
- [Opções de configuração](#opções-de-configuração)
  - [`WithConnectedAccountID`](#withconnectedaccountid): Configura o identificador padrão da conta conectada do Google Meet enviado em todas as chamadas do cliente.
  - [`WithUserID`](#withuserid): Define o identificador padrão de usuário final enviado ao Composio em cada ferramenta executada.
  - [`WithVersion`](#withversion): Substitui a versão padrão fixada do toolkit Google Meet utilizada nas execuções pelo Composio.
- [Funções auxiliares](#funções-auxiliares)
  - [`NewClient`](#newclient): Constrói um cliente do Google Meet aproveitando um cliente base do Composio já inicializado.
  - [`NewClientFromEnv`](#newclientfromenv): Cria o cliente base do Composio e o cliente do Google Meet lendo diretamente as variáveis de ambiente da aplicação.
- [Constantes e enums](#constantes-e-enums)
- [Erros exportados](#erros-exportados)

## Client

Cliente tipado para executar as 25 ferramentas do Google Meet no Composio e 6 atalhos de alto nível (criar sala com coanfitriões, localizar a última conferência, gerar relatório de presença, montar a transcrição completa, listar gravações e encerrar conferência ativa com confirmação). Seguro para uso concorrente.

### Client.AttendanceReport

Consulta o registro da conferência, percorre todos os participantes e suas sessões e calcula a duração real de presença sem contar intervalos sobrepostos duas vezes.

**Quando usar:** Após uma aula ao vivo, treinamento ou reunião com clientes, para emitir lista de presença e horas assistidas por pessoa.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AttendanceReport(ctx context.Context, req AttendanceRequest) (AttendanceResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e controle de tempo limite da requisição. |
| `req.ConferenceRecordID` | `string` | Não | Identificador do registro da conferência ou nome completo conferenceRecords/{id}. Obrigatório. |
| `req.MaxPages` | `int` | Não | Teto de páginas consultadas em cada listagem; quando zerado, usa o padrão interno de 50 páginas. |
| `req.PageSize` | `int64` | Não | Quantidade máxima de itens solicitada por página nas chamadas de listagem. |
| `req.Now` | `time.Time` | Não | Horário de referência usado para calcular a duração de sessões ainda abertas; assume a hora UTC atual se omitido. |

**Retorno:** `(AttendanceResult, error)`. O relatório de presença com participantes, sessões ordenadas, duração total mesclada e metadados de paginação.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ConferenceRecordID` | `string` | Identificador normalizado da conferência sem o prefixo conferenceRecords/. |
| `ConferenceEndTime` | `time.Time` | Horário de encerramento da conferência informado pelo Google Meet, ou zero se ainda estiver ativa. |
| `Entries` | `[]AttendanceEntry` | Lista com os dados de presença consolidados de cada participante encontrado. |
| `PagesRead` | `int` | Total de páginas de participantes e sessões efetivamente lidas durante a coleta. |
| `Truncated` | `bool` | Verdadeiro quando a paginação parou no limite configurado ainda havendo mais páginas disponíveis. |
| `LogIDs` | `[]string` | Identificadores de log do Composio de todas as execuções feitas para compor o relatório. |
| `Raw` | `json.RawMessage` | Payload JSON bruto devolvido pela última ferramenta executada na montagem do relatório. |
| `Raws` | `[]json.RawMessage` | Sequência com o payload JSON bruto de cada chamada executada, na ordem em que ocorreu. |

**Erros para tratar:**

- `ErrRepeatedPageToken`: A API repetiu um cursor durante a leitura de participantes ou sessões. Os dados já coletados voltam junto com o erro.
- `ErrUnrecognizedResponse`: O retorno do registro da conferência ou de um participante veio fora do formato JSON esperado.
- `ErrProviderAPI`: A API do Google Meet rejeitou a solicitação (por exemplo, permissão negada, sala inexistente ou limite de cota). Inspecione *ProviderError com errors.As para ler o código e o status devolvidos pelo Google antes de decidir se vale repetir a chamada.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Meet não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth segue ativa.
- `composio.ErrRateLimited`: O Composio ou o Google Meet restringiu temporariamente o volume de requisições. Aguarde o intervalo sugerido antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: Uma alteração de sala, membro ou encerramento pode já ter sido aplicada no Google Meet, mas a resposta chegou ilegível. Consulte o estado atual da sala antes de repetir a operação para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes de a resposta chegar. Aumente o tempo limite do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, err := client.AttendanceReport(ctx, meet.AttendanceRequest{
	ConferenceRecordID: "conf_exemplo_01",
	PageSize:           50,
})
if err != nil {
	return err
}
fmt.Println(len(res.Entries))
```

### Client.BatchUpdateMembers

Aplica atualizações de papel ou e-mail em vários membros do mesmo espaço de reunião em uma só requisição, modificando permissões da sala sem repetição automática em caso de falha.

**Quando usar:** Ao promover uma equipe inteira a coanfitriã ou ajustar permissões de dezenas de pessoas antes de um evento corporativo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) BatchUpdateMembers(ctx context.Context, in BatchUpdateMembersParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e controle de tempo limite da requisição. |
| `in.Parent` | `string` | Sim | Espaço compartilhado por todos os membros atualizados, no formato spaces/{espaco}. Obrigatório. |
| `in.Requests` | `[]json.RawMessage` | Sim | Lista entre 1 e 500 objetos JSON descrevendo cada atualização individual de membro. Obrigatório. |
| `in.UpdateMask` | `string` | Não | Máscara de campos aplicada a todas as atualizações do lote, como role ou email,role. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da ferramenta com o JSON dos membros atualizados, o identificador de log e a resposta HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador da execução registrado pelo Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pelo Composio junto à resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Meet rejeitou a solicitação (por exemplo, permissão negada, sala inexistente ou limite de cota). Inspecione *ProviderError com errors.As para ler o código e o status devolvidos pelo Google antes de decidir se vale repetir a chamada.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Meet não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth segue ativa.
- `composio.ErrRateLimited`: O Composio ou o Google Meet restringiu temporariamente o volume de requisições. Aguarde o intervalo sugerido antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: Uma alteração de sala, membro ou encerramento pode já ter sido aplicada no Google Meet, mas a resposta chegou ilegível. Consulte o estado atual da sala antes de repetir a operação para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes de a resposta chegar. Aumente o tempo limite do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.BatchUpdateMembers(ctx, meet.BatchUpdateMembersParams{
	Parent:     "spaces/espaco_exemplo_01",
	UpdateMask: "role",
	Requests: []json.RawMessage{
		json.RawMessage(`{"member":{"name":"spaces/espaco_exemplo_01/members/m1","role":"COHOST"}}`),
	},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ConferenceRecordings

Percorre todas as páginas de gravações de uma conferência e devolve estado, horários e links do Google Drive já estruturados.

**Quando usar:** Para coletar automaticamente os links dos vídeos gravados e publicar na área de alunos ou no CRM logo após o encontro.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ConferenceRecordings(ctx context.Context, req RecordingsRequest) (RecordingsResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e controle de tempo limite da requisição. |
| `req.ConferenceRecordID` | `string` | Não | Identificador do registro de conferência ou nome conferenceRecords/{id}. Obrigatório. |
| `req.MaxPages` | `int` | Não | Teto de páginas percorridas; quando zerado, usa o padrão de 50 páginas. |
| `req.PageSize` | `int64` | Não | Quantidade opcional de gravações pedida por página. |

**Retorno:** `(RecordingsResult, error)`. A lista completa de gravações da conferência, indicando páginas lidas, truncamento e payloads brutos.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ConferenceRecordID` | `string` | Identificador normalizado da conferência sem prefixo. |
| `Recordings` | `[]RecordingSummary` | Gravações estruturadas com estado, período e destino no Google Drive. |
| `PagesRead` | `int` | Quantidade total de páginas lidas durante a coleta. |
| `Truncated` | `bool` | Verdadeiro quando a coleta parou no limite de páginas ainda havendo cursor seguinte. |
| `LogIDs` | `[]string` | Identificadores de log do Composio de cada página consultada. |
| `Raw` | `json.RawMessage` | Payload JSON bruto da última página retornada pelo Google Meet. |
| `Raws` | `[]json.RawMessage` | Lista com o payload JSON bruto de cada página lida, em ordem. |

**Erros para tratar:**

- `ErrRepeatedPageToken`: O cursor de paginação se repetiu; as gravações já lidas são devolvidas junto com o erro.
- `ErrUnrecognizedResponse`: A resposta de listagem veio sem o campo de gravações esperado.
- `ErrProviderAPI`: A API do Google Meet rejeitou a solicitação (por exemplo, permissão negada, sala inexistente ou limite de cota). Inspecione *ProviderError com errors.As para ler o código e o status devolvidos pelo Google antes de decidir se vale repetir a chamada.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Meet não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth segue ativa.
- `composio.ErrRateLimited`: O Composio ou o Google Meet restringiu temporariamente o volume de requisições. Aguarde o intervalo sugerido antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: Uma alteração de sala, membro ou encerramento pode já ter sido aplicada no Google Meet, mas a resposta chegou ilegível. Consulte o estado atual da sala antes de repetir a operação para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes de a resposta chegar. Aumente o tempo limite do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, err := client.ConferenceRecordings(ctx, meet.RecordingsRequest{
	ConferenceRecordID: "conf_exemplo_01",
	PageSize:           20,
})
if err != nil {
	return err
}
fmt.Println(len(res.Recordings))
```

### Client.CreateMember

Adiciona uma pessoa como membro pré-configurado de um espaço do Google Meet, concedendo papel de coanfitrião ou acesso definido na sala.

**Quando usar:** Antes de uma reunião importante, para garantir que um colega ou consultor entre já com poderes de moderação.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateMember(ctx context.Context, in CreateMemberParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e controle de tempo limite da requisição. |
| `in.Name` | `string` | Não | Nome completo opcional do recurso do membro no formato spaces/{espaco}/members/{membro}. |
| `in.Role` | `string` | Não | Papel atribuído ao membro na sala, como COHOST ou ROLE_UNSPECIFIED. |
| `in.Email` | `string` | Sim | Endereço de e-mail da pessoa que receberá o papel na sala. Obrigatório. |
| `in.Fields` | `string` | Não | Seletor opcional de resposta parcial para reduzir os campos devolvidos pela API. |
| `in.Parent` | `string` | Sim | Espaço onde o membro será adicionado, no formato spaces/{espaco}. Obrigatório. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Os dados JSON do membro criado, o identificador de log do Composio e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador da execução registrado pelo Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pelo Composio junto à resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Meet rejeitou a solicitação (por exemplo, permissão negada, sala inexistente ou limite de cota). Inspecione *ProviderError com errors.As para ler o código e o status devolvidos pelo Google antes de decidir se vale repetir a chamada.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Meet não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth segue ativa.
- `composio.ErrRateLimited`: O Composio ou o Google Meet restringiu temporariamente o volume de requisições. Aguarde o intervalo sugerido antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: Uma alteração de sala, membro ou encerramento pode já ter sido aplicada no Google Meet, mas a resposta chegou ilegível. Consulte o estado atual da sala antes de repetir a operação para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes de a resposta chegar. Aumente o tempo limite do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.CreateMember(ctx, meet.CreateMemberParams{
	Parent: "spaces/espaco_exemplo_01",
	Email:  "ana@example.com",
	Role:   "COHOST",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.CreateRoom

Cria um novo espaço de reunião no Google Meet com política de acesso, moderação e gravação automática configuradas e cadastra os coanfitriões informados na sequência.

**Quando usar:** Ao agendar atendimentos, entrevistas ou mentorias pelo sistema interno gerando um link exclusivo já pronto para uso.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateRoom(ctx context.Context, req CreateRoomRequest) (RoomResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e controle de tempo limite da requisição. |
| `req.AccessType` | `string` | Não | Política de entrada na sala, como OPEN, TRUSTED ou RESTRICTED. |
| `req.EntryPointAccess` | `string` | Não | Restrição dos pontos de entrada permitidos, como ALL ou CREATOR_APP_ONLY. |
| `req.Moderation` | `string` | Não | Controla se a moderação do anfitrião nasce ativada (ON) ou desativada (OFF). |
| `req.AutoRecording` | `*bool` | Não | Quando preenchido, liga ou desliga a gravação automática ao iniciar a chamada. |
| `req.AutoTranscription` | `*bool` | Não | Quando preenchido, liga ou desliga a transcrição automática durante a reunião. |
| `req.AutoSmartNotes` | `*bool` | Não | Quando preenchido, liga ou desliga a geração automática de anotações inteligentes. |
| `req.CoHosts` | `[]string` | Não | Lista opcional de e-mails cadastrados como coanfitriões logo após a criação do espaço. |

**Retorno:** `(RoomResult, error)`. Os dados da sala criada (link, código, identificador) e a lista de coanfitriões adicionados; se um coanfitrião falhar, devolve a sala já criada junto com o erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Name` | `string` | Nome completo do recurso do espaço no formato spaces/{espaco}. |
| `SpaceID` | `string` | Identificador curto do espaço sem o prefixo spaces/. |
| `MeetingURI` | `string` | URL pronta para os participantes entrarem na chamada do Google Meet. |
| `MeetingCode` | `string` | Código legível da reunião, como abc-defg-hij. |
| `AccessType` | `string` | Tipo de acesso confirmado pelo Google Meet para a sala, quando presente na resposta. |
| `CoHostsAdded` | `[]MemberSummary` | Lista dos coanfitriões efetivamente adicionados ao espaço. |
| `CoHostRaws` | `[]json.RawMessage` | Payloads JSON brutos devolvidos em cada cadastro de coanfitrião, na ordem executada. |
| `LogID` | `string` | Identificador de log do Composio referente à criação do espaço. |
| `LogIDs` | `[]string` | Todos os identificadores de log do Composio gerados na criação da sala e dos coanfitriões. |
| `Raw` | `json.RawMessage` | Payload JSON bruto devolvido pela chamada de criação do espaço. |
| `Raws` | `[]json.RawMessage` | Payloads JSON brutos de todas as chamadas executadas durante a operação. |

**Erros para tratar:**

- `ErrRoomResultUncertain`: A criação terminou sem nome de espaço nem URL da reunião; confira no Google Meet antes de repetir.
- `ErrUnrecognizedResponse`: O retorno da criação do espaço não pôde ser interpretado como objeto JSON.
- `ErrProviderAPI`: A API do Google Meet rejeitou a solicitação (por exemplo, permissão negada, sala inexistente ou limite de cota). Inspecione *ProviderError com errors.As para ler o código e o status devolvidos pelo Google antes de decidir se vale repetir a chamada.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Meet não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth segue ativa.
- `composio.ErrRateLimited`: O Composio ou o Google Meet restringiu temporariamente o volume de requisições. Aguarde o intervalo sugerido antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: Uma alteração de sala, membro ou encerramento pode já ter sido aplicada no Google Meet, mas a resposta chegou ilegível. Consulte o estado atual da sala antes de repetir a operação para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes de a resposta chegar. Aumente o tempo limite do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
gravar := true
res, err := client.CreateRoom(ctx, meet.CreateRoomRequest{
	AccessType:    "TRUSTED",
	Moderation:    "ON",
	AutoRecording: &gravar,
	CoHosts:       []string{"ana@example.com"},
})
if err != nil {
	return err
}
fmt.Println(res.MeetingURI)
```

### Client.CreateSpace

Cria um espaço de reunião no Google Meet enviando diretamente o objeto JSON de configuração aceito pela ferramenta do Composio.

**Quando usar:** Quando você precisa enviar parâmetros avançados de configuração da sala que ainda não possuem campo dedicado no atalho de criação.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateSpace(ctx context.Context, in CreateSpaceParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e controle de tempo limite da requisição. |
| `in.Config` | `json.RawMessage` | Não | Objeto JSON opcional com regras de acesso, moderação e artefatos automáticos do espaço. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Payload JSON do espaço recém-criado com link e código da reunião, acompanhado do LogID e dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador da execução registrado pelo Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pelo Composio junto à resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Meet rejeitou a solicitação (por exemplo, permissão negada, sala inexistente ou limite de cota). Inspecione *ProviderError com errors.As para ler o código e o status devolvidos pelo Google antes de decidir se vale repetir a chamada.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Meet não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth segue ativa.
- `composio.ErrRateLimited`: O Composio ou o Google Meet restringiu temporariamente o volume de requisições. Aguarde o intervalo sugerido antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: Uma alteração de sala, membro ou encerramento pode já ter sido aplicada no Google Meet, mas a resposta chegou ilegível. Consulte o estado atual da sala antes de repetir a operação para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes de a resposta chegar. Aumente o tempo limite do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.CreateSpace(ctx, meet.CreateSpaceParams{
	Config: json.RawMessage(`{"accessType":"TRUSTED"}`),
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.DeleteMember

Remove o papel pré-configurado de um membro em um espaço do Google Meet, revogando privilégios como o de coanfitrião.

**Quando usar:** Quando alguém sai de um projeto recorrente e não deve mais manter permissões especiais em uma sala fixa da equipe.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteMember(ctx context.Context, in DeleteMemberParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e controle de tempo limite da requisição. |
| `in.Name` | `string` | Sim | Nome completo do recurso do membro a excluir, no formato spaces/{espaco}/members/{membro}. Obrigatório. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Resposta em JSON confirmando a revogação do membro, mais o LogID de execução e o status HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador da execução registrado pelo Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pelo Composio junto à resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Meet rejeitou a solicitação (por exemplo, permissão negada, sala inexistente ou limite de cota). Inspecione *ProviderError com errors.As para ler o código e o status devolvidos pelo Google antes de decidir se vale repetir a chamada.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Meet não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth segue ativa.
- `composio.ErrRateLimited`: O Composio ou o Google Meet restringiu temporariamente o volume de requisições. Aguarde o intervalo sugerido antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: Uma alteração de sala, membro ou encerramento pode já ter sido aplicada no Google Meet, mas a resposta chegou ilegível. Consulte o estado atual da sala antes de repetir a operação para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes de a resposta chegar. Aumente o tempo limite do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.DeleteMember(ctx, meet.DeleteMemberParams{
	Name: "spaces/espaco_exemplo_01/members/membro_01",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.EndActiveConference

Encerra imediatamente a conferência em andamento no espaço informado, desconectando na hora todos os participantes conectados, sem exigir confirmação prévia.

**Quando usar:** Em rotinas administrativas ou integrações diretas que já validaram a decisão de derrubar a chamada ativa de uma sala.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) EndActiveConference(ctx context.Context, in EndActiveConferenceParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e controle de tempo limite da requisição. |
| `in.SpaceName` | `string` | Sim | Nome do espaço no formato spaces/{espaco} cuja chamada em andamento será encerrada. Obrigatório. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação em JSON enviada pelo Google Meet após encerrar a chamada, junto do LogID e do retorno HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador da execução registrado pelo Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pelo Composio junto à resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Meet rejeitou a solicitação (por exemplo, permissão negada, sala inexistente ou limite de cota). Inspecione *ProviderError com errors.As para ler o código e o status devolvidos pelo Google antes de decidir se vale repetir a chamada.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Meet não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth segue ativa.
- `composio.ErrRateLimited`: O Composio ou o Google Meet restringiu temporariamente o volume de requisições. Aguarde o intervalo sugerido antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: Uma alteração de sala, membro ou encerramento pode já ter sido aplicada no Google Meet, mas a resposta chegou ilegível. Consulte o estado atual da sala antes de repetir a operação para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes de a resposta chegar. Aumente o tempo limite do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.EndActiveConference(ctx, meet.EndActiveConferenceParams{
	SpaceName: "spaces/espaco_exemplo_01",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.EndConference

Derruba a conferência ativa de um espaço desconectando todos os participantes, mas exige confirmação explícita no pedido antes de chamar o Google Meet.

**Quando usar:** Em painéis de suporte ou automações de encerramento de salas onde você quer impedir desligamentos acidentais por chamadas sem confirmação.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) EndConference(ctx context.Context, req EndConferenceRequest) (EndConferenceResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e controle de tempo limite da requisição. |
| `req.SpaceName` | `string` | Não | Nome do espaço (spaces/{id}) ou apenas o identificador curto da sala. Obrigatório. |
| `req.ConfirmEndActive` | `bool` | Não | Confirmação obrigatória (true) para desconectar todos os participantes; falso bloqueia a chamada. |

**Retorno:** `(EndConferenceResult, error)`. O nome normalizado do espaço encerrado, o identificador de log do Composio e o payload bruto.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `SpaceName` | `string` | Nome normalizado do espaço no formato spaces/{id}. |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Raw` | `json.RawMessage` | Payload JSON bruto devolvido pelo Google Meet após o encerramento. |

**Erros para tratar:**

- `ErrConfirmationRequired`: Retornado sem acionar a API quando ConfirmEndActive não está marcado como verdadeiro.
- `ErrProviderAPI`: A API do Google Meet rejeitou a solicitação (por exemplo, permissão negada, sala inexistente ou limite de cota). Inspecione *ProviderError com errors.As para ler o código e o status devolvidos pelo Google antes de decidir se vale repetir a chamada.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Meet não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth segue ativa.
- `composio.ErrRateLimited`: O Composio ou o Google Meet restringiu temporariamente o volume de requisições. Aguarde o intervalo sugerido antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: Uma alteração de sala, membro ou encerramento pode já ter sido aplicada no Google Meet, mas a resposta chegou ilegível. Consulte o estado atual da sala antes de repetir a operação para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes de a resposta chegar. Aumente o tempo limite do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, err := client.EndConference(ctx, meet.EndConferenceRequest{
	SpaceName:        "spaces/espaco_exemplo_01",
	ConfirmEndActive: true,
})
if err != nil {
	return err
}
fmt.Println(res.SpaceName)
```

### Client.FullTranscript

Baixa todas as páginas de uma transcrição, ordena as falas datadas cronologicamente mantendo o texto original intacto e opcionalmente resolve o nome de quem falou.

**Quando usar:** Para gerar atas, resumos com inteligência artificial ou busca interna sobre o conteúdo completo de uma reunião gravada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) FullTranscript(ctx context.Context, req TranscriptRequest) (TranscriptResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e controle de tempo limite da requisição. |
| `req.ConferenceRecordID` | `string` | Não | Identificador da conferência ou nome conferenceRecords/{id}. Obrigatório. |
| `req.TranscriptID` | `string` | Não | Identificador de uma transcrição específica; se vazio, seleciona automaticamente a mais recente. |
| `req.MaxPages` | `int` | Não | Teto de páginas de trechos lidas; quando zerado, usa o padrão de 100 páginas. |
| `req.PageSize` | `int64` | Não | Quantidade opcional de trechos solicitada por página. |
| `req.ResolveSpeakers` | `bool` | Não | Quando verdadeiro, consulta os participantes da conferência para preencher o nome de cada orador. |

**Retorno:** `(TranscriptResult, error)`. A transcrição estruturada com falas ordenadas, link do Google Docs, estado e logs das chamadas executadas.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ConferenceRecordID` | `string` | Identificador normalizado da conferência sem prefixo. |
| `TranscriptID` | `string` | Identificador normalizado da transcrição selecionada. |
| `State` | `string` | Situação atual da transcrição, como FILE_GENERATED. |
| `DocsDocumentID` | `string` | Identificador do documento exportado no Google Docs, quando disponível. |
| `ExportURI` | `string` | Link direto para abrir a transcrição no Google Docs, quando disponível. |
| `Entries` | `[]TranscriptLine` | Falas da reunião ordenadas cronologicamente pelo horário de início. |
| `PagesRead` | `int` | Quantidade de páginas de entradas de transcrição lidas. |
| `Truncated` | `bool` | Verdadeiro quando a leitura parou no limite de páginas ainda havendo mais trechos. |
| `LogIDs` | `[]string` | Identificadores de log do Composio de todas as chamadas realizadas. |
| `Raw` | `json.RawMessage` | Payload JSON bruto da última execução realizada pelo atalho. |
| `Raws` | `[]json.RawMessage` | Lista com o payload JSON bruto de cada chamada executada, na ordem. |

**Erros para tratar:**

- `ErrTranscriptNotFound`: Nenhuma transcrição foi encontrada para a conferência quando o identificador da transcrição foi omitido.
- `ErrRepeatedPageToken`: A paginação repetiu um cursor; os trechos já lidos e ordenados retornam junto com o erro.
- `ErrUnrecognizedResponse`: O retorno da transcrição ou de seus trechos veio em formato JSON desconhecido.
- `ErrProviderAPI`: A API do Google Meet rejeitou a solicitação (por exemplo, permissão negada, sala inexistente ou limite de cota). Inspecione *ProviderError com errors.As para ler o código e o status devolvidos pelo Google antes de decidir se vale repetir a chamada.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Meet não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth segue ativa.
- `composio.ErrRateLimited`: O Composio ou o Google Meet restringiu temporariamente o volume de requisições. Aguarde o intervalo sugerido antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: Uma alteração de sala, membro ou encerramento pode já ter sido aplicada no Google Meet, mas a resposta chegou ilegível. Consulte o estado atual da sala antes de repetir a operação para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes de a resposta chegar. Aumente o tempo limite do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, err := client.FullTranscript(ctx, meet.TranscriptRequest{
	ConferenceRecordID: "conf_exemplo_01",
	ResolveSpeakers:    true,
})
if err != nil {
	return err
}
fmt.Println(len(res.Entries))
```

### Client.GetConferenceRecord

Consulta os metadados de um registro de conferência pelo nome completo, incluindo espaço associado e horários de início e término.

**Quando usar:** Para verificar se uma chamada conhecida já foi encerrada antes de disparar o download da gravação ou da transcrição.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetConferenceRecord(ctx context.Context, in GetConferenceRecordParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e controle de tempo limite da requisição. |
| `in.Name` | `string` | Sim | Nome completo do recurso no padrão conferenceRecords/{id}. Obrigatório. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Dados JSON do registro da conferência (espaço, início e término), além do identificador de log e dos cabeçalhos HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador da execução registrado pelo Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pelo Composio junto à resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Meet rejeitou a solicitação (por exemplo, permissão negada, sala inexistente ou limite de cota). Inspecione *ProviderError com errors.As para ler o código e o status devolvidos pelo Google antes de decidir se vale repetir a chamada.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Meet não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth segue ativa.
- `composio.ErrRateLimited`: O Composio ou o Google Meet restringiu temporariamente o volume de requisições. Aguarde o intervalo sugerido antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: Uma alteração de sala, membro ou encerramento pode já ter sido aplicada no Google Meet, mas a resposta chegou ilegível. Consulte o estado atual da sala antes de repetir a operação para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes de a resposta chegar. Aumente o tempo limite do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.GetConferenceRecord(ctx, meet.GetConferenceRecordParams{
	Name: "conferenceRecords/conf_exemplo_01",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetMember

Lê o e-mail e o papel configurado de um membro específico dentro de um espaço do Google Meet.

**Quando usar:** Para conferir se uma pessoa específica ainda está cadastrada como coanfitriã antes de alterar ou remover o acesso.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetMember(ctx context.Context, in GetMemberParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e controle de tempo limite da requisição. |
| `in.Name` | `string` | Sim | Nome completo do recurso do membro no padrão spaces/{espaco}/members/{membro}. Obrigatório. |
| `in.Fields` | `string` | Não | Seletor opcional para restringir os campos retornados no JSON de resposta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Objeto JSON contendo e-mail e papel atual do membro no espaço, junto do LogID de rastreio e da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador da execução registrado pelo Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pelo Composio junto à resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Meet rejeitou a solicitação (por exemplo, permissão negada, sala inexistente ou limite de cota). Inspecione *ProviderError com errors.As para ler o código e o status devolvidos pelo Google antes de decidir se vale repetir a chamada.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Meet não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth segue ativa.
- `composio.ErrRateLimited`: O Composio ou o Google Meet restringiu temporariamente o volume de requisições. Aguarde o intervalo sugerido antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: Uma alteração de sala, membro ou encerramento pode já ter sido aplicada no Google Meet, mas a resposta chegou ilegível. Consulte o estado atual da sala antes de repetir a operação para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes de a resposta chegar. Aumente o tempo limite do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.GetMember(ctx, meet.GetMemberParams{
	Name: "spaces/espaco_exemplo_01/members/membro_01",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetParticipant

Obtém os dados de identificação e o primeiro e último horário de presença de um participante em uma conferência.

**Quando usar:** Quando você já tem o identificador de um participante vindo de uma transcrição e quer descobrir o nome ou o tipo de conta.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetParticipant(ctx context.Context, in GetParticipantParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e controle de tempo limite da requisição. |
| `in.Name` | `string` | Sim | Nome completo do recurso no padrão conferenceRecords/{registro}/participants/{id}. Obrigatório. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Detalhes em JSON do participante (nome, tipo de conta e horários), acompanhados do log de execução e do retorno HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador da execução registrado pelo Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pelo Composio junto à resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Meet rejeitou a solicitação (por exemplo, permissão negada, sala inexistente ou limite de cota). Inspecione *ProviderError com errors.As para ler o código e o status devolvidos pelo Google antes de decidir se vale repetir a chamada.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Meet não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth segue ativa.
- `composio.ErrRateLimited`: O Composio ou o Google Meet restringiu temporariamente o volume de requisições. Aguarde o intervalo sugerido antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: Uma alteração de sala, membro ou encerramento pode já ter sido aplicada no Google Meet, mas a resposta chegou ilegível. Consulte o estado atual da sala antes de repetir a operação para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes de a resposta chegar. Aumente o tempo limite do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.GetParticipant(ctx, meet.GetParticipantParams{
	Name: "conferenceRecords/conf_exemplo_01/participants/part_01",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetParticipantSession

Busca os horários exatos de entrada e saída de uma sessão individual de conexão de um participante.

**Quando usar:** Para auditar uma reconexão específica ou investigar quedas de ligação de um convidado durante a chamada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetParticipantSession(ctx context.Context, in GetParticipantSessionParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e controle de tempo limite da requisição. |
| `in.Name` | `string` | Sim | Nome completo do recurso da sessão no padrão conferenceRecords/{registro}/participants/{participante}/participantSessions/{sessao}. Obrigatório. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Registro JSON com os horários de entrada e saída daquela sessão específica, mais o LogID e os dados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador da execução registrado pelo Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pelo Composio junto à resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Meet rejeitou a solicitação (por exemplo, permissão negada, sala inexistente ou limite de cota). Inspecione *ProviderError com errors.As para ler o código e o status devolvidos pelo Google antes de decidir se vale repetir a chamada.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Meet não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth segue ativa.
- `composio.ErrRateLimited`: O Composio ou o Google Meet restringiu temporariamente o volume de requisições. Aguarde o intervalo sugerido antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: Uma alteração de sala, membro ou encerramento pode já ter sido aplicada no Google Meet, mas a resposta chegou ilegível. Consulte o estado atual da sala antes de repetir a operação para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes de a resposta chegar. Aumente o tempo limite do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.GetParticipantSession(ctx, meet.GetParticipantSessionParams{
	Name: "conferenceRecords/conf_exemplo_01/participants/part_01/participantSessions/sess_01",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetRecording

Consulta o estado, o período e o arquivo de destino no Google Drive de uma gravação individual.

**Quando usar:** Para acompanhar se um vídeo gravado já terminou de ser processado e recuperar o link direto no Drive.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetRecording(ctx context.Context, in GetRecordingParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e controle de tempo limite da requisição. |
| `in.Name` | `string` | Sim | Nome completo do recurso no padrão conferenceRecords/{registro}/recordings/{id}. Obrigatório. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Metadados JSON da gravação, incluindo estado de geração e destino no Google Drive, junto do LogID e retorno HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador da execução registrado pelo Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pelo Composio junto à resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Meet rejeitou a solicitação (por exemplo, permissão negada, sala inexistente ou limite de cota). Inspecione *ProviderError com errors.As para ler o código e o status devolvidos pelo Google antes de decidir se vale repetir a chamada.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Meet não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth segue ativa.
- `composio.ErrRateLimited`: O Composio ou o Google Meet restringiu temporariamente o volume de requisições. Aguarde o intervalo sugerido antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: Uma alteração de sala, membro ou encerramento pode já ter sido aplicada no Google Meet, mas a resposta chegou ilegível. Consulte o estado atual da sala antes de repetir a operação para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes de a resposta chegar. Aumente o tempo limite do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.GetRecording(ctx, meet.GetRecordingParams{
	Name: "conferenceRecords/conf_exemplo_01/recordings/rec_01",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetRecordingsByConference

Obtém as gravações vinculadas a uma conferência informando apenas o identificador curto do registro.

**Quando usar:** Para consultar rapidamente os arquivos de vídeo de uma chamada sem precisar montar o caminho completo do recurso.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetRecordingsByConference(ctx context.Context, in GetRecordingsByConferenceParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e controle de tempo limite da requisição. |
| `in.ConferenceRecordID` | `string` | Sim | Identificador único do registro de conferência consultado. Obrigatório. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Lista em JSON das gravações vinculadas àquela conferência, com identificador de log e metadados da chamada HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador da execução registrado pelo Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pelo Composio junto à resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Meet rejeitou a solicitação (por exemplo, permissão negada, sala inexistente ou limite de cota). Inspecione *ProviderError com errors.As para ler o código e o status devolvidos pelo Google antes de decidir se vale repetir a chamada.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Meet não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth segue ativa.
- `composio.ErrRateLimited`: O Composio ou o Google Meet restringiu temporariamente o volume de requisições. Aguarde o intervalo sugerido antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: Uma alteração de sala, membro ou encerramento pode já ter sido aplicada no Google Meet, mas a resposta chegou ilegível. Consulte o estado atual da sala antes de repetir a operação para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes de a resposta chegar. Aumente o tempo limite do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.GetRecordingsByConference(ctx, meet.GetRecordingsByConferenceParams{
	ConferenceRecordID: "conf_exemplo_01",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetSmartNote

Busca os metadados e o destino de uma anotação inteligente gerada automaticamente pelo Google Meet em uma conferência.

**Quando usar:** Para localizar o documento de resumo gerado pelo Gemini depois de uma reunião e anexá-lo à tarefa do cliente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetSmartNote(ctx context.Context, in GetSmartNoteParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e controle de tempo limite da requisição. |
| `in.Name` | `string` | Sim | Nome completo do recurso no padrão conferenceRecords/{registro}/smartNotes/{nota}. Obrigatório. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Estrutura JSON da anotação inteligente e do documento gerado, acompanhada do log do Composio e status HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador da execução registrado pelo Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pelo Composio junto à resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Meet rejeitou a solicitação (por exemplo, permissão negada, sala inexistente ou limite de cota). Inspecione *ProviderError com errors.As para ler o código e o status devolvidos pelo Google antes de decidir se vale repetir a chamada.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Meet não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth segue ativa.
- `composio.ErrRateLimited`: O Composio ou o Google Meet restringiu temporariamente o volume de requisições. Aguarde o intervalo sugerido antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: Uma alteração de sala, membro ou encerramento pode já ter sido aplicada no Google Meet, mas a resposta chegou ilegível. Consulte o estado atual da sala antes de repetir a operação para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes de a resposta chegar. Aumente o tempo limite do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.GetSmartNote(ctx, meet.GetSmartNoteParams{
	Name: "conferenceRecords/conf_exemplo_01/smartNotes/nota_01",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetSpace

Retorna o link da reunião, o código, a conferência ativa e as configurações de acesso de um espaço do Google Meet.

**Quando usar:** Antes de reenviar um convite ou encerrar uma sala, para confirmar o link atual e se existe chamada em andamento.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetSpace(ctx context.Context, in GetSpaceParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e controle de tempo limite da requisição. |
| `in.SpaceName` | `string` | Sim | Identificador ou nome do espaço (spaces/{espaco}) cujos detalhes serão lidos. Obrigatório. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Configurações, link de acesso, código e eventual conferência ativa do espaço em JSON, mais LogID e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador da execução registrado pelo Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pelo Composio junto à resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Meet rejeitou a solicitação (por exemplo, permissão negada, sala inexistente ou limite de cota). Inspecione *ProviderError com errors.As para ler o código e o status devolvidos pelo Google antes de decidir se vale repetir a chamada.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Meet não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth segue ativa.
- `composio.ErrRateLimited`: O Composio ou o Google Meet restringiu temporariamente o volume de requisições. Aguarde o intervalo sugerido antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: Uma alteração de sala, membro ou encerramento pode já ter sido aplicada no Google Meet, mas a resposta chegou ilegível. Consulte o estado atual da sala antes de repetir a operação para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes de a resposta chegar. Aumente o tempo limite do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.GetSpace(ctx, meet.GetSpaceParams{
	SpaceName: "spaces/espaco_exemplo_01",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetTranscript

Consulta o estado e o link do documento no Google Docs de uma transcrição específica.

**Quando usar:** Para checar se a transcrição já foi finalizada antes de ler cada fala ou compartilhar o documento exportado.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetTranscript(ctx context.Context, in GetTranscriptParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e controle de tempo limite da requisição. |
| `in.Name` | `string` | Sim | Nome completo do recurso no padrão conferenceRecords/{registro}/transcripts/{transcricao}. Obrigatório. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Situação da transcrição e link do documento no Google Docs em formato JSON, com LogID e metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador da execução registrado pelo Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pelo Composio junto à resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Meet rejeitou a solicitação (por exemplo, permissão negada, sala inexistente ou limite de cota). Inspecione *ProviderError com errors.As para ler o código e o status devolvidos pelo Google antes de decidir se vale repetir a chamada.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Meet não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth segue ativa.
- `composio.ErrRateLimited`: O Composio ou o Google Meet restringiu temporariamente o volume de requisições. Aguarde o intervalo sugerido antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: Uma alteração de sala, membro ou encerramento pode já ter sido aplicada no Google Meet, mas a resposta chegou ilegível. Consulte o estado atual da sala antes de repetir a operação para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes de a resposta chegar. Aumente o tempo limite do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.GetTranscript(ctx, meet.GetTranscriptParams{
	Name: "conferenceRecords/conf_exemplo_01/transcripts/tr_01",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetTranscriptEntry

Lê uma fala específica dentro de uma transcrição, trazendo texto, idioma, orador e marcações de tempo.

**Quando usar:** Ao exibir uma citação exata ou um ponto marcado da reunião sem precisar baixar a transcrição inteira novamente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetTranscriptEntry(ctx context.Context, in GetTranscriptEntryParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e controle de tempo limite da requisição. |
| `in.Name` | `string` | Sim | Nome completo do recurso do trecho no padrão conferenceRecords/{registro}/transcripts/{transcricao}/entries/{entrada}. Obrigatório. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Trecho falado em JSON trazendo texto, idioma, orador e timestamps, além do log de execução e status HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador da execução registrado pelo Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pelo Composio junto à resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Meet rejeitou a solicitação (por exemplo, permissão negada, sala inexistente ou limite de cota). Inspecione *ProviderError com errors.As para ler o código e o status devolvidos pelo Google antes de decidir se vale repetir a chamada.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Meet não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth segue ativa.
- `composio.ErrRateLimited`: O Composio ou o Google Meet restringiu temporariamente o volume de requisições. Aguarde o intervalo sugerido antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: Uma alteração de sala, membro ou encerramento pode já ter sido aplicada no Google Meet, mas a resposta chegou ilegível. Consulte o estado atual da sala antes de repetir a operação para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes de a resposta chegar. Aumente o tempo limite do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.GetTranscriptEntry(ctx, meet.GetTranscriptEntryParams{
	Name: "conferenceRecords/conf_exemplo_01/transcripts/tr_01/entries/ent_01",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.LatestConference

Busca a conferência mais recente que corresponde ao espaço, código da reunião ou filtro informado, escolhendo pelo maior horário de início.

**Quando usar:** Logo depois de uma reunião recorrente terminar, para descobrir o identificador da sessão que acabou de acontecer e baixar presença ou transcrição.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) LatestConference(ctx context.Context, req LatestConferenceRequest) (ConferenceResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e controle de tempo limite da requisição. |
| `req.SpaceName` | `string` | Não | Nome completo do espaço (spaces/{id}) ou identificador curto para filtrar conferências daquela sala. |
| `req.MeetingCode` | `string` | Não | Código legível da reunião (como abc-defg-hij) usado para filtrar as conferências da sala. |
| `req.Filter` | `string` | Não | Expressão EBNF livre para filtrar conferências; não pode ser combinada com espaço ou código da reunião. |
| `req.PageSize` | `int64` | Não | Limite opcional de registros buscados na consulta ao Google Meet. |

**Retorno:** `(ConferenceResult, error)`. O resumo da conferência mais recente encontrada, o LogID do Composio e o payload JSON bruto.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Conference` | `ConferenceSummary` | Resumo estruturado da conferência mais recente encontrada. |
| `LogID` | `string` | Identificador de log da execução no Composio para depuração. |
| `Raw` | `json.RawMessage` | Payload JSON bruto devolvido pela listagem do Google Meet. |

**Erros para tratar:**

- `ErrConferenceNotFound`: Nenhuma conferência correspondeu aos critérios informados.
- `ErrUnrecognizedResponse`: A resposta de listagem veio fora do formato JSON reconhecido.
- `ErrProviderAPI`: A API do Google Meet rejeitou a solicitação (por exemplo, permissão negada, sala inexistente ou limite de cota). Inspecione *ProviderError com errors.As para ler o código e o status devolvidos pelo Google antes de decidir se vale repetir a chamada.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Meet não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth segue ativa.
- `composio.ErrRateLimited`: O Composio ou o Google Meet restringiu temporariamente o volume de requisições. Aguarde o intervalo sugerido antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: Uma alteração de sala, membro ou encerramento pode já ter sido aplicada no Google Meet, mas a resposta chegou ilegível. Consulte o estado atual da sala antes de repetir a operação para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes de a resposta chegar. Aumente o tempo limite do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, err := client.LatestConference(ctx, meet.LatestConferenceRequest{
	MeetingCode: "abc-defg-hij",
})
if err != nil {
	return err
}
fmt.Println(res.Conference.ID)
```

### Client.ListConferenceRecords

Lista registros de conferências da conta com suporte a filtro EBNF por código, espaço ou período e paginação manual.

**Quando usar:** Para construir um histórico paginado de reuniões no painel administrativo ou varrer chamadas de uma data específica.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListConferenceRecords(ctx context.Context, in ListConferenceRecordsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e controle de tempo limite da requisição. |
| `in.Filter` | `string` | Não | Condição de filtro em sintaxe EBNF sobre campos como space.meeting_code, space.name ou start_time. |
| `in.PageSize` | `*int64` | Não | Quantidade máxima de registros devolvida em uma página. |
| `in.PageToken` | `string` | Não | Cursor recebido na página anterior para continuar a listagem. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página em JSON com registros de conferências e token para a próxima página, junto do LogID e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador da execução registrado pelo Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pelo Composio junto à resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Meet rejeitou a solicitação (por exemplo, permissão negada, sala inexistente ou limite de cota). Inspecione *ProviderError com errors.As para ler o código e o status devolvidos pelo Google antes de decidir se vale repetir a chamada.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Meet não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth segue ativa.
- `composio.ErrRateLimited`: O Composio ou o Google Meet restringiu temporariamente o volume de requisições. Aguarde o intervalo sugerido antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: Uma alteração de sala, membro ou encerramento pode já ter sido aplicada no Google Meet, mas a resposta chegou ilegível. Consulte o estado atual da sala antes de repetir a operação para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes de a resposta chegar. Aumente o tempo limite do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
limite := int64(20)
res, _, err := client.ListConferenceRecords(ctx, meet.ListConferenceRecordsParams{
	PageSize: &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListMembers

Lista os membros pré-configurados de um espaço do Google Meet, com paginação e seleção opcional de campos.

**Quando usar:** Para auditar quem possui papel de coanfitrião em uma sala fixa antes de adicionar ou revogar acessos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListMembers(ctx context.Context, in ListMembersParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e controle de tempo limite da requisição. |
| `in.Fields` | `string` | Não | Seletor opcional de resposta parcial para filtrar campos no retorno. |
| `in.Parent` | `string` | Sim | Espaço cujos membros serão listados, no padrão spaces/{espaco}. Obrigatório. |
| `in.PageSize` | `*int64` | Não | Quantidade máxima de membros retornada por página. |
| `in.PageToken` | `string` | Não | Cursor de continuação vindo de uma listagem anterior. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Coleção JSON com os membros da página atual e eventual token de continuação, mais LogID e dados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador da execução registrado pelo Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pelo Composio junto à resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Meet rejeitou a solicitação (por exemplo, permissão negada, sala inexistente ou limite de cota). Inspecione *ProviderError com errors.As para ler o código e o status devolvidos pelo Google antes de decidir se vale repetir a chamada.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Meet não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth segue ativa.
- `composio.ErrRateLimited`: O Composio ou o Google Meet restringiu temporariamente o volume de requisições. Aguarde o intervalo sugerido antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: Uma alteração de sala, membro ou encerramento pode já ter sido aplicada no Google Meet, mas a resposta chegou ilegível. Consulte o estado atual da sala antes de repetir a operação para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes de a resposta chegar. Aumente o tempo limite do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
limite := int64(25)
res, _, err := client.ListMembers(ctx, meet.ListMembersParams{
	Parent:   "spaces/espaco_exemplo_01",
	PageSize: &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListParticipantSessions

Lista todas as sessões de entrada e saída de um participante em uma conferência, permitindo filtrar por janela de horário.

**Quando usar:** Para inspecionar quantas vezes uma pessoa entrou e saiu de uma chamada quando você precisa dos registros crus por página.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListParticipantSessions(ctx context.Context, in ListParticipantSessionsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e controle de tempo limite da requisição. |
| `in.Filter` | `string` | Não | Expressão EBNF opcional sobre start_time e end_time para recortar as sessões. |
| `in.PageSize` | `*int64` | Não | Limite opcional de sessões retornadas nesta página. |
| `in.PageToken` | `string` | Não | Cursor de página anterior para avançar na listagem. |
| `in.ParticipantID` | `string` | Sim | Identificador único do participante dentro da conferência. Obrigatório. |
| `in.ConferenceRecordID` | `string` | Sim | Identificador único do registro de conferência. Obrigatório. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Intervalos de sessão do participante nesta página em JSON e cursor para continuar, com LogID e retorno HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador da execução registrado pelo Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pelo Composio junto à resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Meet rejeitou a solicitação (por exemplo, permissão negada, sala inexistente ou limite de cota). Inspecione *ProviderError com errors.As para ler o código e o status devolvidos pelo Google antes de decidir se vale repetir a chamada.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Meet não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth segue ativa.
- `composio.ErrRateLimited`: O Composio ou o Google Meet restringiu temporariamente o volume de requisições. Aguarde o intervalo sugerido antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: Uma alteração de sala, membro ou encerramento pode já ter sido aplicada no Google Meet, mas a resposta chegou ilegível. Consulte o estado atual da sala antes de repetir a operação para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes de a resposta chegar. Aumente o tempo limite do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
limite := int64(50)
res, _, err := client.ListParticipantSessions(ctx, meet.ListParticipantSessionsParams{
	ConferenceRecordID: "conf_exemplo_01",
	ParticipantID:      "part_01",
	PageSize:           &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListParticipants

Lista uma página de participantes de uma conferência, com filtro opcional por horários de entrada e saída.

**Quando usar:** Quando você quer paginar manualmente quem participou da reunião ou consultar apenas os primeiros nomes sem calcular durações.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListParticipants(ctx context.Context, in ListParticipantsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e controle de tempo limite da requisição. |
| `in.Filter` | `string` | Não | Condição EBNF opcional sobre earliest_start_time e latest_end_time. |
| `in.Parent` | `string` | Sim | Conferência consultada no padrão conferenceRecords/{registro}. Obrigatório. |
| `in.PageSize` | `*int64` | Não | Limite opcional de participantes devolvidos por página. |
| `in.PageToken` | `string` | Não | Cursor retornado pela página anterior para continuar a leitura. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Relação em JSON dos participantes da página e token seguinte quando houver mais registros, mais LogID e status HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador da execução registrado pelo Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pelo Composio junto à resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Meet rejeitou a solicitação (por exemplo, permissão negada, sala inexistente ou limite de cota). Inspecione *ProviderError com errors.As para ler o código e o status devolvidos pelo Google antes de decidir se vale repetir a chamada.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Meet não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth segue ativa.
- `composio.ErrRateLimited`: O Composio ou o Google Meet restringiu temporariamente o volume de requisições. Aguarde o intervalo sugerido antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: Uma alteração de sala, membro ou encerramento pode já ter sido aplicada no Google Meet, mas a resposta chegou ilegível. Consulte o estado atual da sala antes de repetir a operação para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes de a resposta chegar. Aumente o tempo limite do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
limite := int64(50)
res, _, err := client.ListParticipants(ctx, meet.ListParticipantsParams{
	Parent:   "conferenceRecords/conf_exemplo_01",
	PageSize: &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListRecordings

Lista uma página de gravações associadas a um registro de conferência pelo nome completo do recurso.

**Quando usar:** Quando você prefere controlar a paginação manualmente em vez de usar o atalho que percorre todas as páginas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListRecordings(ctx context.Context, in ListRecordingsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e controle de tempo limite da requisição. |
| `in.Parent` | `string` | Sim | Conferência consultada no padrão conferenceRecords/{registro}. Obrigatório. |
| `in.PageSize` | `*int64` | Não | Quantidade máxima de gravações retornada na página. |
| `in.PageToken` | `string` | Não | Cursor da página anterior para continuar a listagem. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página JSON listando gravações da conferência e token de paginação, acompanhada do LogID e metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador da execução registrado pelo Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pelo Composio junto à resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Meet rejeitou a solicitação (por exemplo, permissão negada, sala inexistente ou limite de cota). Inspecione *ProviderError com errors.As para ler o código e o status devolvidos pelo Google antes de decidir se vale repetir a chamada.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Meet não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth segue ativa.
- `composio.ErrRateLimited`: O Composio ou o Google Meet restringiu temporariamente o volume de requisições. Aguarde o intervalo sugerido antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: Uma alteração de sala, membro ou encerramento pode já ter sido aplicada no Google Meet, mas a resposta chegou ilegível. Consulte o estado atual da sala antes de repetir a operação para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes de a resposta chegar. Aumente o tempo limite do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
limite := int64(10)
res, _, err := client.ListRecordings(ctx, meet.ListRecordingsParams{
	Parent:   "conferenceRecords/conf_exemplo_01",
	PageSize: &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListSmartNotes

Lista as anotações inteligentes geradas pelo Google Meet em uma conferência específica.

**Quando usar:** Para descobrir quais resumos automáticos foram produzidos em uma chamada e obter os identificadores de cada nota.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListSmartNotes(ctx context.Context, in ListSmartNotesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e controle de tempo limite da requisição. |
| `in.Parent` | `string` | Sim | Conferência consultada no padrão conferenceRecords/{registro}. Obrigatório. |
| `in.PageSize` | `*int64` | Não | Quantidade máxima de anotações retornada por página. |
| `in.PageToken` | `string` | Não | Cursor de continuação vindo da chamada anterior. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Lista em JSON das anotações inteligentes disponíveis nesta página e token seguinte, junto do LogID e retorno HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador da execução registrado pelo Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pelo Composio junto à resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Meet rejeitou a solicitação (por exemplo, permissão negada, sala inexistente ou limite de cota). Inspecione *ProviderError com errors.As para ler o código e o status devolvidos pelo Google antes de decidir se vale repetir a chamada.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Meet não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth segue ativa.
- `composio.ErrRateLimited`: O Composio ou o Google Meet restringiu temporariamente o volume de requisições. Aguarde o intervalo sugerido antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: Uma alteração de sala, membro ou encerramento pode já ter sido aplicada no Google Meet, mas a resposta chegou ilegível. Consulte o estado atual da sala antes de repetir a operação para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes de a resposta chegar. Aumente o tempo limite do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
limite := int64(10)
res, _, err := client.ListSmartNotes(ctx, meet.ListSmartNotesParams{
	Parent:   "conferenceRecords/conf_exemplo_01",
	PageSize: &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListTranscriptEntries

Lista uma página de falas individuais de uma transcrição usando os identificadores da conferência e da transcrição.

**Quando usar:** Para processar transcrições muito longas sob demanda, página por página, sem carregar todas as falas de uma vez na memória.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListTranscriptEntries(ctx context.Context, in ListTranscriptEntriesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e controle de tempo limite da requisição. |
| `in.PageSize` | `*int64` | Não | Quantidade máxima de trechos devolvida por página. |
| `in.PageToken` | `string` | Não | Cursor retornado na página anterior para ler os próximos trechos. |
| `in.TranscriptID` | `string` | Sim | Identificador único da transcrição dentro da conferência. Obrigatório. |
| `in.ConferenceRecordID` | `string` | Sim | Identificador único do registro de conferência. Obrigatório. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Bloco em JSON com os trechos falados desta página e cursor de continuação, mais identificador de log e status HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador da execução registrado pelo Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pelo Composio junto à resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Meet rejeitou a solicitação (por exemplo, permissão negada, sala inexistente ou limite de cota). Inspecione *ProviderError com errors.As para ler o código e o status devolvidos pelo Google antes de decidir se vale repetir a chamada.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Meet não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth segue ativa.
- `composio.ErrRateLimited`: O Composio ou o Google Meet restringiu temporariamente o volume de requisições. Aguarde o intervalo sugerido antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: Uma alteração de sala, membro ou encerramento pode já ter sido aplicada no Google Meet, mas a resposta chegou ilegível. Consulte o estado atual da sala antes de repetir a operação para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes de a resposta chegar. Aumente o tempo limite do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
limite := int64(100)
res, _, err := client.ListTranscriptEntries(ctx, meet.ListTranscriptEntriesParams{
	ConferenceRecordID: "conf_exemplo_01",
	TranscriptID:       "tr_01",
	PageSize:           &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListTranscripts

Lista as transcrições disponíveis para um registro de conferência, com paginação manual.

**Quando usar:** Para verificar se há mais de uma transcrição gerada na mesma chamada e escolher qual identificador consultar em seguida.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListTranscripts(ctx context.Context, in ListTranscriptsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e controle de tempo limite da requisição. |
| `in.PageSize` | `*int64` | Não | Quantidade máxima de transcrições devolvida por página. |
| `in.PageToken` | `string` | Não | Cursor de continuação retornado por uma consulta anterior. |
| `in.ConferenceRecordID` | `string` | Sim | Identificador único do registro de conferência. Obrigatório. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Relação JSON das transcrições encontradas para a conferência e cursor seguinte, além do LogID e dados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador da execução registrado pelo Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pelo Composio junto à resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Meet rejeitou a solicitação (por exemplo, permissão negada, sala inexistente ou limite de cota). Inspecione *ProviderError com errors.As para ler o código e o status devolvidos pelo Google antes de decidir se vale repetir a chamada.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Meet não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth segue ativa.
- `composio.ErrRateLimited`: O Composio ou o Google Meet restringiu temporariamente o volume de requisições. Aguarde o intervalo sugerido antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: Uma alteração de sala, membro ou encerramento pode já ter sido aplicada no Google Meet, mas a resposta chegou ilegível. Consulte o estado atual da sala antes de repetir a operação para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes de a resposta chegar. Aumente o tempo limite do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
limite := int64(10)
res, _, err := client.ListTranscripts(ctx, meet.ListTranscriptsParams{
	ConferenceRecordID: "conf_exemplo_01",
	PageSize:           &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.UpdateMember

Altera o papel ou o e-mail de um membro já cadastrado em um espaço do Google Meet, atualizando suas permissões na sala conforme a máscara informada.

**Quando usar:** Ao mudar o nível de permissão de um participante pré-cadastrado sem precisar removê-lo e cadastrá-lo de novo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateMember(ctx context.Context, in UpdateMemberParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e controle de tempo limite da requisição. |
| `in.Name` | `string` | Sim | Nome completo do recurso do membro no padrão spaces/{espaco}/members/{membro}. Obrigatório. |
| `in.Role` | `string` | Não | Novo papel do membro na sala, como COHOST ou ROLE_UNSPECIFIED. |
| `in.Email` | `string` | Não | Novo endereço de e-mail associado ao membro, quando incluído na atualização. |
| `in.UpdateMask` | `string` | Não | Lista de campos a atualizar separados por vírgula, como role ou email,role. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Representação JSON do membro após a alteração de papel ou e-mail, com log de execução e metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador da execução registrado pelo Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pelo Composio junto à resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Meet rejeitou a solicitação (por exemplo, permissão negada, sala inexistente ou limite de cota). Inspecione *ProviderError com errors.As para ler o código e o status devolvidos pelo Google antes de decidir se vale repetir a chamada.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Meet não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth segue ativa.
- `composio.ErrRateLimited`: O Composio ou o Google Meet restringiu temporariamente o volume de requisições. Aguarde o intervalo sugerido antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: Uma alteração de sala, membro ou encerramento pode já ter sido aplicada no Google Meet, mas a resposta chegou ilegível. Consulte o estado atual da sala antes de repetir a operação para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes de a resposta chegar. Aumente o tempo limite do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.UpdateMember(ctx, meet.UpdateMemberParams{
	Name:       "spaces/espaco_exemplo_01/members/membro_01",
	Role:       "COHOST",
	UpdateMask: "role",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.UpdateSpace

Modifica as regras de acesso, moderação ou gravação automática de um espaço do Google Meet, aplicando imediatamente as mudanças aos próximos acessos.

**Quando usar:** Para restringir uma sala que estava aberta ou ativar moderação e gravação automática antes de iniciar uma sessão sensível.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateSpace(ctx context.Context, in UpdateSpaceParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e controle de tempo limite da requisição. |
| `in.Name` | `string` | Sim | Nome completo do espaço a alterar, no padrão spaces/{espaco}. Obrigatório. |
| `in.Config` | `json.RawMessage` | Não | Objeto JSON com os novos ajustes de acesso, moderação ou artefatos da sala. |
| `in.UpdateMask` | `string` | Não | Máscara indicando exatamente quais campos da configuração devem ser substituídos. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Estado final em JSON do espaço com as novas regras aplicadas, acompanhado do LogID e do retorno HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador da execução registrado pelo Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pelo Composio junto à resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Meet rejeitou a solicitação (por exemplo, permissão negada, sala inexistente ou limite de cota). Inspecione *ProviderError com errors.As para ler o código e o status devolvidos pelo Google antes de decidir se vale repetir a chamada.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Meet não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth segue ativa.
- `composio.ErrRateLimited`: O Composio ou o Google Meet restringiu temporariamente o volume de requisições. Aguarde o intervalo sugerido antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: Uma alteração de sala, membro ou encerramento pode já ter sido aplicada no Google Meet, mas a resposta chegou ilegível. Consulte o estado atual da sala antes de repetir a operação para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes de a resposta chegar. Aumente o tempo limite do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.UpdateSpace(ctx, meet.UpdateSpaceParams{
	Name:       "spaces/espaco_exemplo_01",
	Config:     json.RawMessage(`{"accessType":"RESTRICTED"}`),
	UpdateMask: "config.accessType",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.Version

Devolve a versão do toolkit Google Meet atualmente fixada na instância do cliente.

**Quando usar:** Para registrar em logs de auditoria ou diagnósticos qual revisão do toolkit do Composio está ativa nas chamadas.

**Rota da API:** Lê a versão configurada em memória no cliente, sem chamada de rede.

```go
func (c *Client) Version() string
```

**Retorno:** `string`. Texto com a versão do toolkit configurada no cliente.

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Meet rejeitou a solicitação (por exemplo, permissão negada, sala inexistente ou limite de cota). Inspecione *ProviderError com errors.As para ler o código e o status devolvidos pelo Google antes de decidir se vale repetir a chamada.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Meet não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth segue ativa.
- `composio.ErrRateLimited`: O Composio ou o Google Meet restringiu temporariamente o volume de requisições. Aguarde o intervalo sugerido antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: Uma alteração de sala, membro ou encerramento pode já ter sido aplicada no Google Meet, mas a resposta chegou ilegível. Consulte o estado atual da sala antes de repetir a operação para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes de a resposta chegar. Aumente o tempo limite do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
versao := client.Version()
fmt.Println(versao)
```

## Opções de configuração

### WithConnectedAccountID

Configura o identificador padrão da conta conectada do Google Meet enviado em todas as chamadas do cliente.

**Quando usar:** Quando o cliente opera sempre sobre a mesma conta conectada do Composio e você quer centralizar essa escolha na criação.

```go
func WithConnectedAccountID(id string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador da conta conectada no Composio, como "ca_exemplo_01". |

**Retorno:** `Option`. Uma opção de configuração aceita por NewClient e NewClientFromEnv.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
opt := meet.WithConnectedAccountID("ca_exemplo_01")
c, err := meet.NewClient(cc, opt)
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### WithUserID

Define o identificador padrão de usuário final enviado ao Composio em cada ferramenta executada.

**Quando usar:** Quando o roteamento da conta do Google Meet no Composio é resolvido pelo identificador de usuário final.

```go
func WithUserID(id string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador do usuário final no Composio, como "usr_exemplo_01". |

**Retorno:** `Option`. Uma opção de configuração aceita por NewClient e NewClientFromEnv.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
opt := meet.WithUserID("usr_exemplo_01")
c, err := meet.NewClient(cc, opt)
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### WithVersion

Substitui a versão padrão fixada do toolkit Google Meet utilizada nas execuções pelo Composio.

**Quando usar:** Ao validar uma revisão mais nova do toolkit em homologação ou travar uma versão específica sem editar o pacote.

```go
func WithVersion(version string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `version` | `string` | Sim | Versão do toolkit Google Meet no Composio, como "20261125_00". |

**Retorno:** `Option`. Uma opção de configuração aceita por NewClient e NewClientFromEnv.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
opt := meet.WithVersion(meet.DefaultVersion)
c, err := meet.NewClient(cc, opt)
if err != nil {
	return err
}
fmt.Println(c.Version())
```

## Funções auxiliares

### NewClient

Constrói um cliente do Google Meet aproveitando um cliente base do Composio já inicializado.

**Quando usar:** Quando sua aplicação compartilha uma única conexão do Composio entre vários toolkits ou injeta transporte HTTP customizado.

```go
func NewClient(base *composio.Client, opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `base` | `*composio.Client` | Não | Cliente base do Composio já configurado; não pode ser nulo. |
| `opts` | `...Option` | Não | Opções funcionais para definir conta conectada, usuário ou versão do toolkit. |

**Retorno:** `(*Client, error)`. O cliente do Google Meet pronto para executar chamadas, ou erro de validação.

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Meet rejeitou a solicitação (por exemplo, permissão negada, sala inexistente ou limite de cota). Inspecione *ProviderError com errors.As para ler o código e o status devolvidos pelo Google antes de decidir se vale repetir a chamada.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Meet não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth segue ativa.
- `composio.ErrRateLimited`: O Composio ou o Google Meet restringiu temporariamente o volume de requisições. Aguarde o intervalo sugerido antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: Uma alteração de sala, membro ou encerramento pode já ter sido aplicada no Google Meet, mas a resposta chegou ilegível. Consulte o estado atual da sala antes de repetir a operação para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes de a resposta chegar. Aumente o tempo limite do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
c, err := meet.NewClient(cc,
	meet.WithConnectedAccountID("ca_exemplo_01"),
	meet.WithUserID("usr_exemplo_01"),
)
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### NewClientFromEnv

Cria o cliente base do Composio e o cliente do Google Meet lendo diretamente as variáveis de ambiente da aplicação.

**Quando usar:** Na inicialização de serviços, jobs ou CLIs configurados por variáveis como COMPOSIO_API_KEY e COMPOSIO_GOOGLEMEET_CONNECTED_ACCOUNT_ID.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Opções explícitas que sobrescrevem os valores carregados do ambiente. |

**Retorno:** `(*Client, error)`. O cliente configurado a partir do ambiente ou erro caso falte variável obrigatória.

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Meet rejeitou a solicitação (por exemplo, permissão negada, sala inexistente ou limite de cota). Inspecione *ProviderError com errors.As para ler o código e o status devolvidos pelo Google antes de decidir se vale repetir a chamada.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Meet não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth segue ativa.
- `composio.ErrRateLimited`: O Composio ou o Google Meet restringiu temporariamente o volume de requisições. Aguarde o intervalo sugerido antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: Uma alteração de sala, membro ou encerramento pode já ter sido aplicada no Google Meet, mas a resposta chegou ilegível. Consulte o estado atual da sala antes de repetir a operação para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes de a resposta chegar. Aumente o tempo limite do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
c, err := meet.NewClientFromEnv(
	meet.WithConnectedAccountID("ca_exemplo_01"),
)
if err != nil {
	return err
}
fmt.Println(c.Version())
```

## Constantes e enums

| Constante | Valor | Descrição |
| --- | --- | --- |
| `DefaultVersion` | `"20261125_00"` | Versão fixa do toolkit Google Meet no Composio aplicada por padrão quando nenhuma outra é configurada. |
| `SlugBatchUpdateMembers` | `"GOOGLEMEET_BATCH_UPDATE_MEMBERS"` | Identificador da ferramenta do Composio que atualiza vários membros de um espaço de reunião em lote. |
| `SlugCreateMember` | `"GOOGLEMEET_CREATE_MEMBER"` | Identificador da ferramenta do Composio que adiciona um membro com papel definido a um espaço. |
| `SlugCreateSpace` | `"GOOGLEMEET_CREATE_MEET"` | Identificador da ferramenta do Composio que cria um novo espaço de reunião no Google Meet. |
| `SlugDeleteMember` | `"GOOGLEMEET_DELETE_MEMBER"` | Identificador da ferramenta do Composio que remove o papel configurado de um membro em um espaço. |
| `SlugEndActiveConference` | `"GOOGLEMEET_END_ACTIVE_CONFERENCE"` | Identificador da ferramenta do Composio que encerra imediatamente a conferência ativa de um espaço. |
| `SlugGetConferenceRecord` | `"GOOGLEMEET_GET_CONFERENCE_RECORD_BY_NAME"` | Identificador da ferramenta do Composio que consulta um registro de conferência pelo nome completo do recurso. |
| `SlugGetMember` | `"GOOGLEMEET_GET_MEMBER"` | Identificador da ferramenta do Composio que busca os dados de um membro específico em um espaço. |
| `SlugGetParticipant` | `"GOOGLEMEET_GET_PARTICIPANT"` | Identificador da ferramenta do Composio que retorna os detalhes de um participante de uma conferência. |
| `SlugGetParticipantSession` | `"GOOGLEMEET_GET_PARTICIPANT_SESSION"` | Identificador da ferramenta do Composio que lê uma sessão individual de entrada e saída de um participante. |
| `SlugGetRecording` | `"GOOGLEMEET_GET_RECORDING"` | Identificador da ferramenta do Composio que consulta os metadados e o destino no Drive de uma gravação. |
| `SlugGetRecordingsByConference` | `"GOOGLEMEET_GET_RECORDINGS_BY_CONFERENCE_RECORD_ID"` | Identificador da ferramenta do Composio que obtém gravações filtrando pelo identificador do registro de conferência. |
| `SlugGetSmartNote` | `"GOOGLEMEET_GET_SMART_NOTE"` | Identificador da ferramenta do Composio que consulta uma anotação inteligente gerada em uma conferência. |
| `SlugGetSpace` | `"GOOGLEMEET_GET_MEET"` | Identificador da ferramenta do Composio que retorna as configurações e o link de um espaço do Google Meet. |
| `SlugGetTranscript` | `"GOOGLEMEET_GET_TRANSCRIPT"` | Identificador da ferramenta do Composio que consulta os metadados de uma transcrição de conferência. |
| `SlugGetTranscriptEntry` | `"GOOGLEMEET_GET_TRANSCRIPT_ENTRY"` | Identificador da ferramenta do Composio que busca uma fala individual dentro de uma transcrição. |
| `SlugListConferenceRecords` | `"GOOGLEMEET_LIST_CONFERENCE_RECORDS"` | Identificador da ferramenta do Composio que lista registros históricos e ativos de conferências. |
| `SlugListMembers` | `"GOOGLEMEET_LIST_MEMBERS"` | Identificador da ferramenta do Composio que lista os membros configurados em um espaço do Google Meet. |
| `SlugListParticipantSessions` | `"GOOGLEMEET_LIST_PARTICIPANT_SESSIONS"` | Identificador da ferramenta do Composio que lista todas as sessões de conexão de um participante. |
| `SlugListParticipants` | `"GOOGLEMEET_LIST_PARTICIPANTS"` | Identificador da ferramenta do Composio que lista quem participou de uma conferência. |
| `SlugListRecordings` | `"GOOGLEMEET_LIST_RECORDINGS"` | Identificador da ferramenta do Composio que lista as gravações associadas a um registro de conferência. |
| `SlugListSmartNotes` | `"GOOGLEMEET_LIST_SMART_NOTES"` | Identificador da ferramenta do Composio que lista as anotações inteligentes de uma conferência. |
| `SlugListTranscriptEntries` | `"GOOGLEMEET_LIST_TRANSCRIPT_ENTRIES"` | Identificador da ferramenta do Composio que lista os trechos falados de uma transcrição. |
| `SlugListTranscripts` | `"GOOGLEMEET_GET_TRANSCRIPTS_BY_CONFERENCE_RECORD_ID"` | Identificador da ferramenta do Composio que lista as transcrições vinculadas a um registro de conferência. |
| `SlugUpdateMember` | `"GOOGLEMEET_UPDATE_MEMBER"` | Identificador da ferramenta do Composio que altera o papel ou o e-mail de um membro do espaço. |
| `SlugUpdateSpace` | `"GOOGLEMEET_UPDATE_SPACE"` | Identificador da ferramenta do Composio que modifica as configurações de acesso e moderação de um espaço. |

## Erros exportados

| Erro | Descrição |
| --- | --- |
| `ErrConferenceNotFound` | A consulta de conferências retornou uma lista vazia reconhecida para o filtro informado. Verifique o código da reunião, o nome do espaço ou se a chamada já foi iniciada. |
| `ErrConfirmationRequired` | O encerramento da conferência foi bloqueado porque a confirmação explícita não foi marcada. Defina o campo de confirmação como verdadeiro antes de chamar novamente. |
| `ErrProviderAPI` | A falha ocorreu na própria API do Google Meet durante a execução da ferramenta. Use errors.As com *ProviderError para inspecionar código, status HTTP e mensagem retornados pelo Google. |
| `ErrRepeatedPageToken` | O serviço repetiu um cursor de paginação já percorrido, indicando loop de páginas. Aproveite os itens parciais já devolvidos no resultado e investigue o payload bruto antes de tentar de novo. |
| `ErrRoomResultUncertain` | A criação da sala terminou sem retornar o nome do recurso nem o link da reunião. Confira no Google Meet se o espaço já foi criado antes de tentar novamente para não gerar salas duplicadas. |
| `ErrTranscriptNotFound` | Nenhuma transcrição foi encontrada para a conferência informada. Confirme se a transcrição automática estava ativada na chamada e se o processamento já concluiu. |
| `ErrUnrecognizedResponse` | A ferramenta respondeu sem erro, mas o JSON veio em um formato que o atalho não reconheceu. Inspecione os campos de resposta bruta e identificador de log no resultado para diagnosticar a divergência. |

