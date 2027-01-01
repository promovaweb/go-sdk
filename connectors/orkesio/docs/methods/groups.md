# Groups (Orkesio SDK para Go)

Criação, consulta, edição, gestão de participantes, convites, saída e subgrupos de grupos e comunidades do WhatsApp.

### Groups.AcceptInvite

Faz a caixa de entrada entrar em um grupo do WhatsApp usando o código de convite. Nunca é repetida automaticamente.

**Quando usar:** Use para fazer a caixa de entrada ingressar em um grupo a partir de um código de convite recebido.

**Rota da API:** `POST /group-invites/accept` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *GroupsService) AcceptInvite(ctx context.Context, code string) (Group, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `code` | `string` | Sim | Código alfanumérico extraído do link de convite do grupo. |

**Retorno:** `(Group, *Response, error)`. Devolve o objeto Group em que a caixa de entrada entrou.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador do grupo (por exemplo, 120363028782550019@g.us). |
| `Name` | `string` | Assunto ou nome do grupo. |
| `NameSetAt` | `*time.Time` | Data e hora em UTC da última alteração do nome. |
| `NameSetBy` | `*Participant` | Participante que alterou o nome por último. |
| `IsAdmin` | `bool` | Indica se a caixa de entrada é administradora do grupo. |
| `IsMember` | `bool` | Indica se a caixa de entrada participa do grupo. |
| `CanSend` | `bool` | Indica se a caixa de entrada pode enviar mensagens neste grupo. |
| `Description` | `string` | Descrição do grupo. |
| `DescriptionSetAt` | `*time.Time` | Data e hora em UTC da última alteração da descrição. |
| `DescriptionSetBy` | `*Participant` | Participante que alterou a descrição por último. |
| `Announce` | `bool` | Indica se apenas administradores podem enviar mensagens. |
| `Locked` | `bool` | Indica se apenas administradores podem alterar informações do grupo. |
| `Community` | `bool` | Indica se este grupo é uma Comunidade do WhatsApp. |
| `PictureURL` | `string` | URL da foto de perfil completa do grupo. |
| `PicturePreviewURL` | `string` | URL da miniatura da foto do grupo. |
| `Owner` | `*Participant` | Participante criador ou dono do grupo. |
| `CreatedAt` | `*time.Time` | Data e hora em UTC de criação do grupo. |
| `JoinApproval` | `bool` | Indica se novos membros dependem de aprovação de administrador. |
| `MemberAddMode` | `string` | Regra que define quem pode adicionar novos membros. |
| `EphemeralSeconds` | `int` | Duração em segundos das mensagens temporárias no grupo. |
| `ParentCommunity` | `*CommunitySummary` | Comunidade pai caso seja um subgrupo. |
| `DefaultSubgroup` | `bool` | Indica se é o grupo padrão de avisos de uma comunidade. |
| `DefaultSubgroupID` | `string` | Identificador do grupo padrão de avisos quando é uma comunidade. |
| `ParticipantCount` | `int` | Quantidade total de participantes no grupo. |
| `Participants` | `[]GroupParticipant` | Lista de participantes quando solicitada. |
| `InviteLink` | `string` | URL de convite ativa do grupo, quando incluída. |
| `PendingRequests` | `[]GroupPendingRequest` | Solicitações pendentes de entrada no grupo, quando incluídas. |
| `NeedsRefresh` | `bool` | Indica que os metadados locais podem estar defasados e recomendam atualização. |

**Erros para tratar:**

- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
grp, _, err := client.Groups.AcceptInvite(ctx, "CodigoConviteExemplo")
if err != nil {
	return err
}
fmt.Println(grp.ID, grp.Name)
```

### Groups.All

Percorre automaticamente todas as páginas de grupos da caixa de entrada.

**Quando usar:** Use para carregar todos os grupos da caixa de entrada sem controlar cursor manualmente.

**Rota da API:** Iterador de paginação que chama repetidamente GET /groups até esgotar os cursores.

```go
func (s *GroupsService) All(ctx context.Context, params GroupListParams) iter.Seq2[Group, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Limit` | `int` | Não | Quantidade máxima de registros por página; zero usa o padrão do servidor. |
| `params.Cursor` | `string` | Não | Marcador retornado em Page.NextCursor para pedir a página seguinte. |
| `params.Search` | `string` | Não | Texto para filtrar grupos pelo assunto. |
| `params.Participants` | `*bool` | Não | Quando ligado, inclui a lista de participantes em cada grupo. |
| `params.Refresh` | `*bool` | Não | Quando ligado, atualiza metadados diretamente no WhatsApp. |

**Retorno:** `iter.Seq2[Group, error]`. Devolve um iterador Go (iter.Seq2) que entrega um Group por vez.

**Erros para tratar:**

- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
for grp, err := range client.Groups.All(ctx, orkesio.GroupListParams{ListOptions: orkesio.ListOptions{Limit: 20}}) {
	if err != nil {
		return err
	}
	fmt.Println(grp.ID, grp.Name)
}
```

### Groups.Create

Cria um novo grupo ou comunidade no WhatsApp. Atenção: notifica imediatamente os participantes reais adicionados. Nunca é repetida automaticamente.

**Quando usar:** Use para criar um novo grupo de atendimento, turma ou comunidade com participantes iniciais.

**Rota da API:** `POST /groups` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *GroupsService) Create(ctx context.Context, params GroupCreateParams) (GroupCreateResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Name` | `string` | Sim | Assunto do novo grupo ou comunidade. |
| `params.Participants` | `[]string` | Não | Telefones ou JIDs dos participantes iniciais. |
| `params.Community` | `*bool` | Não | Quando ligado, cria uma Comunidade em vez de grupo comum. |

**Retorno:** `(GroupCreateResult, *Response, error)`. Devolve GroupCreateResult com o grupo criado e eventual lista de participantes que falharam.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Group` | `Group` | Metadados do grupo recém-criado. |
| `Failed` | `[]GroupParticipantFailure` | Participantes que não puderam ser adicionados na criação. |

**Erros para tratar:**

- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Groups.Create(ctx, orkesio.GroupCreateParams{
	Name:         "Grupo Projeto Exemplo",
	Participants: []string{"5511999990001"},
})
if err != nil {
	return err
}
fmt.Println(res.Group.ID)
```

### Groups.Get

Busca os metadados detalhados de um grupo específico do WhatsApp.

**Quando usar:** Use para consultar participantes, permissões ou link de convite de um grupo específico.

**Rota da API:** `GET /groups/{group_id}` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *GroupsService) Get(ctx context.Context, groupID string, params GroupGetParams) (Group, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `groupID` | `string` | Sim | Identificador do grupo consultado. |
| `params.Participants` | `*bool` | Não | Quando ligado, inclui a lista de participantes. |
| `params.Include` | `string` | Não | Campos adicionais solicitados na resposta. |
| `params.Refresh` | `*bool` | Não | Quando ligado, busca metadados atualizados direto no WhatsApp. |

**Retorno:** `(Group, *Response, error)`. Devolve o objeto Group com configurações e participantes solicitados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador do grupo (por exemplo, 120363028782550019@g.us). |
| `Name` | `string` | Assunto ou nome do grupo. |
| `NameSetAt` | `*time.Time` | Data e hora em UTC da última alteração do nome. |
| `NameSetBy` | `*Participant` | Participante que alterou o nome por último. |
| `IsAdmin` | `bool` | Indica se a caixa de entrada é administradora do grupo. |
| `IsMember` | `bool` | Indica se a caixa de entrada participa do grupo. |
| `CanSend` | `bool` | Indica se a caixa de entrada pode enviar mensagens neste grupo. |
| `Description` | `string` | Descrição do grupo. |
| `DescriptionSetAt` | `*time.Time` | Data e hora em UTC da última alteração da descrição. |
| `DescriptionSetBy` | `*Participant` | Participante que alterou a descrição por último. |
| `Announce` | `bool` | Indica se apenas administradores podem enviar mensagens. |
| `Locked` | `bool` | Indica se apenas administradores podem alterar informações do grupo. |
| `Community` | `bool` | Indica se este grupo é uma Comunidade do WhatsApp. |
| `PictureURL` | `string` | URL da foto de perfil completa do grupo. |
| `PicturePreviewURL` | `string` | URL da miniatura da foto do grupo. |
| `Owner` | `*Participant` | Participante criador ou dono do grupo. |
| `CreatedAt` | `*time.Time` | Data e hora em UTC de criação do grupo. |
| `JoinApproval` | `bool` | Indica se novos membros dependem de aprovação de administrador. |
| `MemberAddMode` | `string` | Regra que define quem pode adicionar novos membros. |
| `EphemeralSeconds` | `int` | Duração em segundos das mensagens temporárias no grupo. |
| `ParentCommunity` | `*CommunitySummary` | Comunidade pai caso seja um subgrupo. |
| `DefaultSubgroup` | `bool` | Indica se é o grupo padrão de avisos de uma comunidade. |
| `DefaultSubgroupID` | `string` | Identificador do grupo padrão de avisos quando é uma comunidade. |
| `ParticipantCount` | `int` | Quantidade total de participantes no grupo. |
| `Participants` | `[]GroupParticipant` | Lista de participantes quando solicitada. |
| `InviteLink` | `string` | URL de convite ativa do grupo, quando incluída. |
| `PendingRequests` | `[]GroupPendingRequest` | Solicitações pendentes de entrada no grupo, quando incluídas. |
| `NeedsRefresh` | `bool` | Indica que os metadados locais podem estar defasados e recomendam atualização. |

**Erros para tratar:**

- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
withParts := true
grp, _, err := client.Groups.Get(ctx, "grupo_exemplo_001", orkesio.GroupGetParams{Participants: &withParts})
if err != nil {
	return err
}
fmt.Println(grp.Name, grp.ParticipantCount)
```

### Groups.GetInvite

Consulta uma prévia dos dados de um grupo a partir do código de convite sem entrar nele.

**Quando usar:** Use para conferir nome e participantes de um grupo antes de decidir entrar pelo convite.

**Rota da API:** `GET /group-invites/{code}` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *GroupsService) GetInvite(ctx context.Context, code string) (Group, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `code` | `string` | Sim | Código alfanumérico do link de convite do grupo. |

**Retorno:** `(Group, *Response, error)`. Devolve o objeto Group com nome, descrição e participantes visíveis no convite.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador do grupo (por exemplo, 120363028782550019@g.us). |
| `Name` | `string` | Assunto ou nome do grupo. |
| `NameSetAt` | `*time.Time` | Data e hora em UTC da última alteração do nome. |
| `NameSetBy` | `*Participant` | Participante que alterou o nome por último. |
| `IsAdmin` | `bool` | Indica se a caixa de entrada é administradora do grupo. |
| `IsMember` | `bool` | Indica se a caixa de entrada participa do grupo. |
| `CanSend` | `bool` | Indica se a caixa de entrada pode enviar mensagens neste grupo. |
| `Description` | `string` | Descrição do grupo. |
| `DescriptionSetAt` | `*time.Time` | Data e hora em UTC da última alteração da descrição. |
| `DescriptionSetBy` | `*Participant` | Participante que alterou a descrição por último. |
| `Announce` | `bool` | Indica se apenas administradores podem enviar mensagens. |
| `Locked` | `bool` | Indica se apenas administradores podem alterar informações do grupo. |
| `Community` | `bool` | Indica se este grupo é uma Comunidade do WhatsApp. |
| `PictureURL` | `string` | URL da foto de perfil completa do grupo. |
| `PicturePreviewURL` | `string` | URL da miniatura da foto do grupo. |
| `Owner` | `*Participant` | Participante criador ou dono do grupo. |
| `CreatedAt` | `*time.Time` | Data e hora em UTC de criação do grupo. |
| `JoinApproval` | `bool` | Indica se novos membros dependem de aprovação de administrador. |
| `MemberAddMode` | `string` | Regra que define quem pode adicionar novos membros. |
| `EphemeralSeconds` | `int` | Duração em segundos das mensagens temporárias no grupo. |
| `ParentCommunity` | `*CommunitySummary` | Comunidade pai caso seja um subgrupo. |
| `DefaultSubgroup` | `bool` | Indica se é o grupo padrão de avisos de uma comunidade. |
| `DefaultSubgroupID` | `string` | Identificador do grupo padrão de avisos quando é uma comunidade. |
| `ParticipantCount` | `int` | Quantidade total de participantes no grupo. |
| `Participants` | `[]GroupParticipant` | Lista de participantes quando solicitada. |
| `InviteLink` | `string` | URL de convite ativa do grupo, quando incluída. |
| `PendingRequests` | `[]GroupPendingRequest` | Solicitações pendentes de entrada no grupo, quando incluídas. |
| `NeedsRefresh` | `bool` | Indica que os metadados locais podem estar defasados e recomendam atualização. |

**Erros para tratar:**

- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
grp, _, err := client.Groups.GetInvite(ctx, "CodigoConviteExemplo")
if err != nil {
	return err
}
fmt.Println(grp.Name)
```

### Groups.Leave

Remove a caixa de entrada de um grupo do WhatsApp. Atenção: para voltar depois será necessário novo convite ou adição por um administrador. Nunca é repetida automaticamente.

**Quando usar:** Use quando a caixa de entrada deve sair definitivamente de um grupo.

**Rota da API:** `POST /groups/leave` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *GroupsService) Leave(ctx context.Context, groupID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `groupID` | `string` | Sim | Identificador do grupo que a caixa de entrada vai deixar. |

**Retorno:** `(*Response, error)`. Devolve os metadados da resposta HTTP e eventual erro.

**Erros para tratar:**

- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
if _, err := client.Groups.Leave(ctx, "grupo_exemplo_001"); err != nil {
	return err
}
```

### Groups.List

Lista uma página de grupos da caixa de entrada usando paginação por cursor.

**Quando usar:** Use para listar uma página de grupos da caixa de entrada com filtro por nome.

**Rota da API:** `GET /groups` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *GroupsService) List(ctx context.Context, params GroupListParams) (Page[Group], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Limit` | `int` | Não | Quantidade máxima de registros por página; zero usa o padrão do servidor. |
| `params.Cursor` | `string` | Não | Marcador retornado em Page.NextCursor para pedir a página seguinte. |
| `params.Search` | `string` | Não | Texto para filtrar grupos pelo assunto. |
| `params.Participants` | `*bool` | Não | Quando ligado, inclui a lista de participantes em cada grupo. |
| `params.Refresh` | `*bool` | Não | Quando ligado, atualiza metadados diretamente no WhatsApp. |

**Retorno:** `(Page[Group], *Response, error)`. Devolve Page[Group] com os grupos da página e o cursor da próxima.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Registros retornados nesta página. |
| `NextCursor` | `string` | Marcador para solicitar a próxima página, ou vazio quando acabou. |
| `Total` | `*int` | Total estimado de registros quando solicitado ou suportado pelo endpoint. |
| `TotalCapped` | `bool` | Indica se o valor de Total atingiu o teto de contagem do servidor. |

**Erros para tratar:**

- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
page, _, err := client.Groups.List(ctx, orkesio.GroupListParams{Search: "Projeto", ListOptions: orkesio.ListOptions{Limit: 20}})
if err != nil {
	return err
}
fmt.Println(len(page.Items))
```

### Groups.ResetInviteLink

Revoga o link de convite atual do grupo e gera um novo. O link antigo deixa de funcionar imediatamente. Nunca é repetida automaticamente.

**Quando usar:** Use para invalidar um link de convite vazado e gerar um novo link para o grupo.

**Rota da API:** `POST /groups/invite-link/reset` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *GroupsService) ResetInviteLink(ctx context.Context, groupID string) (GroupInviteLink, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `groupID` | `string` | Sim | Identificador do grupo cujo link de convite será redefinido. |

**Retorno:** `(GroupInviteLink, *Response, error)`. Devolve GroupInviteLink com a nova URL de convite.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `InviteLink` | `string` | URL ativa de convite do grupo. |

**Erros para tratar:**

- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
link, _, err := client.Groups.ResetInviteLink(ctx, "grupo_exemplo_001")
if err != nil {
	return err
}
fmt.Println(link.InviteLink)
```

### Groups.Update

Altera exatamente um atributo de um grupo do WhatsApp por chamada. Se zero ou mais de um campo alterável forem preenchidos, falha localmente com ErrOneChangePerRequest antes de chamar a API. Nunca é repetida automaticamente.

**Quando usar:** Use para alterar um único atributo por vez (nome, descrição, foto ou regra de moderação) de um grupo.

**Rota da API:** `PATCH /groups` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *GroupsService) Update(ctx context.Context, params GroupUpdateParams) (Group, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.GroupID` | `string` | Sim | Identificador do grupo a atualizar. |
| `params.Name` | `*string` | Não | Novo assunto do grupo. |
| `params.Description` | `*string` | Não | Nova descrição do grupo. |
| `params.Picture` | `*string` | Não | Nova foto do grupo (URL, base64 ou "remove"). |
| `params.Announce` | `*bool` | Não | Restringe envio de mensagens apenas a administradores quando true. |
| `params.Locked` | `*bool` | Não | Restringe edição de informações do grupo apenas a administradores quando true. |
| `params.JoinApproval` | `*bool` | Não | Exige aprovação de administrador para entrar quando true. |
| `params.MemberAddMode` | `*string` | Não | Define quem pode adicionar novos participantes. |
| `params.EphemeralSeconds` | `*int` | Não | Define o tempo em segundos das mensagens temporárias. |

**Retorno:** `(Group, *Response, error)`. Devolve o objeto Group atualizado e metadados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador do grupo (por exemplo, 120363028782550019@g.us). |
| `Name` | `string` | Assunto ou nome do grupo. |
| `NameSetAt` | `*time.Time` | Data e hora em UTC da última alteração do nome. |
| `NameSetBy` | `*Participant` | Participante que alterou o nome por último. |
| `IsAdmin` | `bool` | Indica se a caixa de entrada é administradora do grupo. |
| `IsMember` | `bool` | Indica se a caixa de entrada participa do grupo. |
| `CanSend` | `bool` | Indica se a caixa de entrada pode enviar mensagens neste grupo. |
| `Description` | `string` | Descrição do grupo. |
| `DescriptionSetAt` | `*time.Time` | Data e hora em UTC da última alteração da descrição. |
| `DescriptionSetBy` | `*Participant` | Participante que alterou a descrição por último. |
| `Announce` | `bool` | Indica se apenas administradores podem enviar mensagens. |
| `Locked` | `bool` | Indica se apenas administradores podem alterar informações do grupo. |
| `Community` | `bool` | Indica se este grupo é uma Comunidade do WhatsApp. |
| `PictureURL` | `string` | URL da foto de perfil completa do grupo. |
| `PicturePreviewURL` | `string` | URL da miniatura da foto do grupo. |
| `Owner` | `*Participant` | Participante criador ou dono do grupo. |
| `CreatedAt` | `*time.Time` | Data e hora em UTC de criação do grupo. |
| `JoinApproval` | `bool` | Indica se novos membros dependem de aprovação de administrador. |
| `MemberAddMode` | `string` | Regra que define quem pode adicionar novos membros. |
| `EphemeralSeconds` | `int` | Duração em segundos das mensagens temporárias no grupo. |
| `ParentCommunity` | `*CommunitySummary` | Comunidade pai caso seja um subgrupo. |
| `DefaultSubgroup` | `bool` | Indica se é o grupo padrão de avisos de uma comunidade. |
| `DefaultSubgroupID` | `string` | Identificador do grupo padrão de avisos quando é uma comunidade. |
| `ParticipantCount` | `int` | Quantidade total de participantes no grupo. |
| `Participants` | `[]GroupParticipant` | Lista de participantes quando solicitada. |
| `InviteLink` | `string` | URL de convite ativa do grupo, quando incluída. |
| `PendingRequests` | `[]GroupPendingRequest` | Solicitações pendentes de entrada no grupo, quando incluídas. |
| `NeedsRefresh` | `bool` | Indica que os metadados locais podem estar defasados e recomendam atualização. |

**Erros para tratar:**

- `ErrOneChangePerRequest`: Zero ou mais de um campo alterável foi preenchido. Envie exatamente uma alteração por chamada.
- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
name := "Grupo Suporte VIP"
grp, _, err := client.Groups.Update(ctx, orkesio.GroupUpdateParams{
	GroupID: "grupo_exemplo_001",
	Name:    &name,
})
if err != nil {
	return err
}
fmt.Println(grp.Name)
```

### Groups.UpdateParticipants

Adiciona, remove, promove a administrador ou rebaixa participantes em um grupo do WhatsApp. Atenção: afeta e notifica pessoas reais no grupo. Nunca é repetida automaticamente.

**Quando usar:** Use para adicionar, remover, promover a admin ou rebaixar membros em um grupo.

**Rota da API:** `POST /groups/participants` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *GroupsService) UpdateParticipants(ctx context.Context, params GroupParticipantsParams) (GroupParticipantsResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.GroupID` | `string` | Sim | Identificador do grupo alvo. |
| `params.Action` | `string` | Sim | Operação executada ("add", "remove", "promote" ou "demote"). |
| `params.Participants` | `[]string` | Sim | Lista de telefones ou JIDs dos participantes. |
| `params.ShareHistory` | `*bool` | Não | Quando ligado ao adicionar, compartilha mensagens recentes do grupo. |

**Retorno:** `(GroupParticipantsResult, *Response, error)`. Devolve GroupParticipantsResult com o resultado individual por participante e o estado do grupo.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Results` | `[]GroupParticipantResult` | Resultado individual de cada participante. |
| `Group` | `*Group` | Metadados atualizados do grupo, quando retornados. |
| `NeedsRefresh` | `bool` | Indica se convém atualizar os metadados do grupo. |
| `History` | `*GroupHistoryShareResult` | Resultado do compartilhamento de histórico, quando solicitado. |

**Erros para tratar:**

- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Groups.UpdateParticipants(ctx, orkesio.GroupParticipantsParams{
	GroupID:      "grupo_exemplo_001",
	Action:       "add",
	Participants: []string{"5511999990001"},
})
if err != nil {
	return err
}
fmt.Println(len(res.Results))
```

### Groups.UpdateSubgroups

Vincula ou desvincula subgrupos em uma Comunidade do WhatsApp. Nunca é repetida automaticamente.

**Quando usar:** Use para vincular ou desvincular grupos dentro de uma Comunidade do WhatsApp.

**Rota da API:** `POST /groups/subgroups` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *GroupsService) UpdateSubgroups(ctx context.Context, params CommunitySubgroupsParams) (CommunitySubgroupsResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.GroupID` | `string` | Sim | Identificador da Comunidade principal. |
| `params.Action` | `string` | Sim | Ação desejada ("add" para vincular ou "remove" para desvincular). |
| `params.GroupIDs` | `[]string` | Sim | Lista de identificadores dos subgrupos afetados. |

**Retorno:** `(CommunitySubgroupsResult, *Response, error)`. Devolve CommunitySubgroupsResult com o resultado individual de cada subgrupo.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Results` | `[]CommunitySubgroupResult` | Lista com o resultado de cada subgrupo informado. |

**Erros para tratar:**

- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Groups.UpdateSubgroups(ctx, orkesio.CommunitySubgroupsParams{
	GroupID:  "grupo_exemplo_001",
	Action:   "add",
	GroupIDs: []string{"grupo_exemplo_002"},
})
if err != nil {
	return err
}
fmt.Println(len(res.Results))
```

