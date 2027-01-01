# Inbox (Orkesio SDK para Go)

Conexão, desconexão, reinício, status, edição, exclusão e agrupamento compartilhado da caixa de entrada alvo.

### Inbox.Connect

Inicia o pareamento da caixa de entrada com o WhatsApp Web por QR Code ou código de pareamento por telefone. Nunca é repetida automaticamente.

**Quando usar:** Use para gerar o QR Code ou código de pareamento ao conectar um número WhatsApp na caixa de entrada.

**Rota da API:** `POST /inbox/connect` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *InboxService) Connect(ctx context.Context, params InboxConnectParams) (Inbox, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Phone` | `string` | Não | Número de telefone para gerar código de pareamento em vez de QR Code. |
| `params.Browser` | `string` | Não | Rótulo de navegador exibido no aparelho vinculado. |
| `params.SystemName` | `string` | Não | Nome do dispositivo exibido no aparelho vinculado. |
| `params.Proxy.Country` | `string` | Sim | Código ISO alpha-2 em minúsculas (por exemplo, br). |
| `params.Proxy.State` | `string` | Não | Código opcional do estado dentro do país. |
| `params.Proxy.City` | `string` | Sim | Código da cidade retornado por Proxy.ListCities. |
| `params.HistoryDays` | `*int` | Não | Limite de dias de histórico na sincronização inicial, quando suportado. |

**Retorno:** `(Inbox, *Response, error)`. Devolve o objeto Inbox contendo o QRCode ou PairCode e o status de conexão.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador da caixa enviado no cabeçalho inboxid. |
| `Name` | `string` | Nome de exibição da caixa de entrada. |
| `Token` | `Secret` | Token principal da caixa (presente na criação e na listagem administrativa). |
| `Status` | `string` | Estado de conexão ("connected", "connecting", "disconnected", entre outros). |
| `Channel` | `string` | Tipo de canal (por exemplo, whatsapp_web). |
| `Phone` | `string` | Número de telefone pareado, quando disponível. |
| `AccountID` | `string` | Identificador da conta WhatsApp pareada. |
| `ProfileName` | `string` | Nome de exibição no perfil WhatsApp. |
| `ProfilePictureURL` | `string` | URL da foto de perfil no WhatsApp. |
| `IsBusiness` | `bool` | Indica se a conta pareada é WhatsApp Business. |
| `Platform` | `string` | Plataforma do aparelho pareado. |
| `SystemName` | `string` | Rótulo de sistema ou dispositivo configurado. |
| `AdminField01` | `string` | Primeiro campo livre reservado para administração. |
| `AdminField02` | `string` | Segundo campo livre reservado para administração. |
| `LastDisconnectAt` | `string` | Data e hora em UTC da última desconexão. |
| `LastDisconnectReason` | `string` | Motivo registrado da última desconexão. |
| `CreatedAt` | `string` | Data e hora em UTC de criação da caixa. |
| `UpdatedAt` | `string` | Data e hora em UTC da última atualização da caixa. |
| `Presence` | `string` | Presença configurada ("available" ou "unavailable"). |
| `Reason` | `string` | Motivo atual de conexão ou desconexão. |
| `BannedUntil` | `string` | Data e hora em UTC de término de banimento temporário, quando houver. |
| `QRCode` | `string` | Conteúdo do QR Code atual quando aguardando leitura. |
| `PairCode` | `string` | Código de pareamento atual ao conectar por número de telefone. |
| `HistoryRequestID` | `string` | Identificador da última solicitação de sincronização inicial de histórico. |
| `WebhookURL` | `string` | URL de webhook configurada quando exposta pelo servidor. |
| `VerifyToken` | `Secret` | Token de verificação de webhook quando exposto pelo servidor. |
| `Resetting` | `bool` | Indica se um reinício de conexão está em andamento. |
| `Queue` | `*QueueSettings` | Configurações de intervalo da fila de envio, quando retornadas. |
| `LeadFields` | `[]LeadFieldDefinition` | Definições de nomes dos campos personalizados de lead, quando retornadas. |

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
inb, _, err := client.Inbox.Connect(ctx, orkesio.InboxConnectParams{
	SystemName: "Atendimento Principal",
})
if err != nil {
	return err
}
fmt.Println(inb.Status, inb.QRCode != "")
```

### Inbox.Delete

Exclui permanentemente a caixa de entrada alvo e seus dados na Orkesio. Ação irreversível: encerra o vínculo e apaga o registro da caixa. Nunca é repetida automaticamente.

**Quando usar:** Use quando quiser encerrar e apagar definitivamente a caixa de entrada alvo na Orkesio.

**Rota da API:** `DELETE /inbox` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *InboxService) Delete(ctx context.Context) (InboxDeleteResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `(InboxDeleteResult, *Response, error)`. Devolve InboxDeleteResult confirmando a exclusão.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Status` | `string` | Estado textual confirmando a exclusão. |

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
res, _, err := client.Inbox.Delete(ctx)
if err != nil {
	return err
}
fmt.Println(res.Status)
```

### Inbox.Disconnect

Desconecta a caixa de entrada do WhatsApp Web encerrando a sessão pareada. Para voltar a enviar mensagens será preciso parear novamente. Nunca é repetida automaticamente.

**Quando usar:** Use para encerrar a sessão do WhatsApp Web mantendo o cadastro da caixa de entrada na Orkesio.

**Rota da API:** `POST /inbox/disconnect` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *InboxService) Disconnect(ctx context.Context) (Inbox, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `(Inbox, *Response, error)`. Devolve o objeto Inbox com o estado desconectado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador da caixa enviado no cabeçalho inboxid. |
| `Name` | `string` | Nome de exibição da caixa de entrada. |
| `Token` | `Secret` | Token principal da caixa (presente na criação e na listagem administrativa). |
| `Status` | `string` | Estado de conexão ("connected", "connecting", "disconnected", entre outros). |
| `Channel` | `string` | Tipo de canal (por exemplo, whatsapp_web). |
| `Phone` | `string` | Número de telefone pareado, quando disponível. |
| `AccountID` | `string` | Identificador da conta WhatsApp pareada. |
| `ProfileName` | `string` | Nome de exibição no perfil WhatsApp. |
| `ProfilePictureURL` | `string` | URL da foto de perfil no WhatsApp. |
| `IsBusiness` | `bool` | Indica se a conta pareada é WhatsApp Business. |
| `Platform` | `string` | Plataforma do aparelho pareado. |
| `SystemName` | `string` | Rótulo de sistema ou dispositivo configurado. |
| `AdminField01` | `string` | Primeiro campo livre reservado para administração. |
| `AdminField02` | `string` | Segundo campo livre reservado para administração. |
| `LastDisconnectAt` | `string` | Data e hora em UTC da última desconexão. |
| `LastDisconnectReason` | `string` | Motivo registrado da última desconexão. |
| `CreatedAt` | `string` | Data e hora em UTC de criação da caixa. |
| `UpdatedAt` | `string` | Data e hora em UTC da última atualização da caixa. |
| `Presence` | `string` | Presença configurada ("available" ou "unavailable"). |
| `Reason` | `string` | Motivo atual de conexão ou desconexão. |
| `BannedUntil` | `string` | Data e hora em UTC de término de banimento temporário, quando houver. |
| `QRCode` | `string` | Conteúdo do QR Code atual quando aguardando leitura. |
| `PairCode` | `string` | Código de pareamento atual ao conectar por número de telefone. |
| `HistoryRequestID` | `string` | Identificador da última solicitação de sincronização inicial de histórico. |
| `WebhookURL` | `string` | URL de webhook configurada quando exposta pelo servidor. |
| `VerifyToken` | `Secret` | Token de verificação de webhook quando exposto pelo servidor. |
| `Resetting` | `bool` | Indica se um reinício de conexão está em andamento. |
| `Queue` | `*QueueSettings` | Configurações de intervalo da fila de envio, quando retornadas. |
| `LeadFields` | `[]LeadFieldDefinition` | Definições de nomes dos campos personalizados de lead, quando retornadas. |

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
inb, _, err := client.Inbox.Disconnect(ctx)
if err != nil {
	return err
}
fmt.Println(inb.Status)
```

### Inbox.Group

Consulta o grupo de caixas de entrada que compartilham dados de CRM para o token atual (rota em preview na API 3.1.8). Exige apenas o cabeçalho token.

**Quando usar:** Use para verificar quais caixas de entrada compartilham a mesma base de CRM com o token atual.

**Rota da API:** `GET /inbox/group` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *InboxService) Group(ctx context.Context) (InboxGroup, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `(InboxGroup, *Response, error)`. Devolve InboxGroup com o identificador do grupo e a lista de membros vinculados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador do grupo de caixas de entrada. |
| `Members` | `[]InboxGroupMember` | Lista de contas e caixas vinculadas ao grupo. |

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
grp, _, err := client.Inbox.Group(ctx)
if err != nil {
	return err
}
fmt.Println(grp.ID, len(grp.Members))
```

### Inbox.JoinGroup

Vincula a caixa de entrada atual a outra caixa em um grupo compartilhado de CRM usando o token principal da outra caixa (rota em preview na API 3.1.8). Nunca é repetida automaticamente.

**Quando usar:** Use para unir duas caixas de entrada no mesmo grupo compartilhado de CRM.

**Rota da API:** `POST /inbox/group` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *InboxService) JoinGroup(ctx context.Context, params InboxGroupJoinParams) (InboxGroup, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Token` | `Secret` | Não | Token principal secreto da outra caixa de entrada a vincular. |

**Retorno:** `(InboxGroup, *Response, error)`. Devolve o InboxGroup atualizado com os membros vinculados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador do grupo de caixas de entrada. |
| `Members` | `[]InboxGroupMember` | Lista de contas e caixas vinculadas ao grupo. |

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
grp, _, err := client.Inbox.JoinGroup(ctx, orkesio.InboxGroupJoinParams{
	Token: orkesio.NewSecret("tok_outra_inbox_exemplo"),
})
if err != nil {
	return err
}
fmt.Println(grp.ID)
```

### Inbox.LeaveGroup

Remove a caixa de entrada atual do seu grupo compartilhado de CRM (rota em preview na API 3.1.8). Nunca é repetida automaticamente.

**Quando usar:** Use para desvincular a caixa de entrada atual de um grupo compartilhado de CRM.

**Rota da API:** `DELETE /inbox/group` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *InboxService) LeaveGroup(ctx context.Context) (InboxGroup, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `(InboxGroup, *Response, error)`. Devolve o InboxGroup atualizado após a saída.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador do grupo de caixas de entrada. |
| `Members` | `[]InboxGroupMember` | Lista de contas e caixas vinculadas ao grupo. |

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
grp, _, err := client.Inbox.LeaveGroup(ctx)
if err != nil {
	return err
}
fmt.Println(len(grp.Members))
```

### Inbox.RemoveGroupMember

Remove outra conta membro do grupo compartilhado de caixas de entrada (rota em preview na API 3.1.8). Nunca é repetida automaticamente.

**Quando usar:** Use para remover outra conta membro do grupo compartilhado de caixas de entrada.

**Rota da API:** `DELETE /inbox/group/members/{account}` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *InboxService) RemoveGroupMember(ctx context.Context, account string) (InboxGroup, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `account` | `string` | Sim | Identificador da conta WhatsApp a remover do grupo de caixas. |

**Retorno:** `(InboxGroup, *Response, error)`. Devolve o InboxGroup atualizado sem o membro removido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador do grupo de caixas de entrada. |
| `Members` | `[]InboxGroupMember` | Lista de contas e caixas vinculadas ao grupo. |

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
grp, _, err := client.Inbox.RemoveGroupMember(ctx, "5511999990002")
if err != nil {
	return err
}
fmt.Println(len(grp.Members))
```

### Inbox.Reset

Reinicia a conexão WhatsApp da caixa de entrada sem apagar a configuração. Pode causar breve interrupção no envio e recebimento. Nunca é repetida automaticamente.

**Quando usar:** Use para reiniciar uma sessão travada da caixa de entrada sem desconectar o número definitivamente.

**Rota da API:** `POST /inbox/reset` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *InboxService) Reset(ctx context.Context) (InboxResetResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `(InboxResetResult, *Response, error)`. Devolve InboxResetResult com o status do reinício e quantos segundos aguardar antes de reconectar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Status` | `string` | Estado textual confirmando o reinício. |
| `RetryAfterSeconds` | `int` | Segundos recomendados de espera antes de reconectar. |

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
res, _, err := client.Inbox.Reset(ctx)
if err != nil {
	return err
}
fmt.Println(res.Status, res.RetryAfterSeconds)
```

### Inbox.Status

Consulta o estado atual de conexão da caixa de entrada, além de QR Code ou código de pareamento quando estiver aguardando vínculo.

**Quando usar:** Use antes de disparar mensagens ou em checagens de saúde para confirmar se a caixa está conectada.

**Rota da API:** `GET /inbox/status` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *InboxService) Status(ctx context.Context) (Inbox, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `(Inbox, *Response, error)`. Devolve o objeto Inbox com status, telefone conectado, perfil e motivo de última desconexão.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador da caixa enviado no cabeçalho inboxid. |
| `Name` | `string` | Nome de exibição da caixa de entrada. |
| `Token` | `Secret` | Token principal da caixa (presente na criação e na listagem administrativa). |
| `Status` | `string` | Estado de conexão ("connected", "connecting", "disconnected", entre outros). |
| `Channel` | `string` | Tipo de canal (por exemplo, whatsapp_web). |
| `Phone` | `string` | Número de telefone pareado, quando disponível. |
| `AccountID` | `string` | Identificador da conta WhatsApp pareada. |
| `ProfileName` | `string` | Nome de exibição no perfil WhatsApp. |
| `ProfilePictureURL` | `string` | URL da foto de perfil no WhatsApp. |
| `IsBusiness` | `bool` | Indica se a conta pareada é WhatsApp Business. |
| `Platform` | `string` | Plataforma do aparelho pareado. |
| `SystemName` | `string` | Rótulo de sistema ou dispositivo configurado. |
| `AdminField01` | `string` | Primeiro campo livre reservado para administração. |
| `AdminField02` | `string` | Segundo campo livre reservado para administração. |
| `LastDisconnectAt` | `string` | Data e hora em UTC da última desconexão. |
| `LastDisconnectReason` | `string` | Motivo registrado da última desconexão. |
| `CreatedAt` | `string` | Data e hora em UTC de criação da caixa. |
| `UpdatedAt` | `string` | Data e hora em UTC da última atualização da caixa. |
| `Presence` | `string` | Presença configurada ("available" ou "unavailable"). |
| `Reason` | `string` | Motivo atual de conexão ou desconexão. |
| `BannedUntil` | `string` | Data e hora em UTC de término de banimento temporário, quando houver. |
| `QRCode` | `string` | Conteúdo do QR Code atual quando aguardando leitura. |
| `PairCode` | `string` | Código de pareamento atual ao conectar por número de telefone. |
| `HistoryRequestID` | `string` | Identificador da última solicitação de sincronização inicial de histórico. |
| `WebhookURL` | `string` | URL de webhook configurada quando exposta pelo servidor. |
| `VerifyToken` | `Secret` | Token de verificação de webhook quando exposto pelo servidor. |
| `Resetting` | `bool` | Indica se um reinício de conexão está em andamento. |
| `Queue` | `*QueueSettings` | Configurações de intervalo da fila de envio, quando retornadas. |
| `LeadFields` | `[]LeadFieldDefinition` | Definições de nomes dos campos personalizados de lead, quando retornadas. |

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
inb, _, err := client.Inbox.Status(ctx)
if err != nil {
	return err
}
fmt.Println(inb.Status, inb.Phone)
```

### Inbox.Update

Atualiza o nome de exibição ou a presença padrão da caixa de entrada. Nunca é repetida automaticamente.

**Quando usar:** Use para renomear a caixa de entrada ou ajustar se ela aparece disponível ou indisponível.

**Rota da API:** `PATCH /inbox` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *InboxService) Update(ctx context.Context, params InboxUpdateParams) (Inbox, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Name` | `*string` | Não | Novo nome de exibição da caixa. |
| `params.Presence` | `*string` | Não | Nova presença padrão ("available" ou "unavailable"). |

**Retorno:** `(Inbox, *Response, error)`. Devolve o objeto Inbox atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador da caixa enviado no cabeçalho inboxid. |
| `Name` | `string` | Nome de exibição da caixa de entrada. |
| `Token` | `Secret` | Token principal da caixa (presente na criação e na listagem administrativa). |
| `Status` | `string` | Estado de conexão ("connected", "connecting", "disconnected", entre outros). |
| `Channel` | `string` | Tipo de canal (por exemplo, whatsapp_web). |
| `Phone` | `string` | Número de telefone pareado, quando disponível. |
| `AccountID` | `string` | Identificador da conta WhatsApp pareada. |
| `ProfileName` | `string` | Nome de exibição no perfil WhatsApp. |
| `ProfilePictureURL` | `string` | URL da foto de perfil no WhatsApp. |
| `IsBusiness` | `bool` | Indica se a conta pareada é WhatsApp Business. |
| `Platform` | `string` | Plataforma do aparelho pareado. |
| `SystemName` | `string` | Rótulo de sistema ou dispositivo configurado. |
| `AdminField01` | `string` | Primeiro campo livre reservado para administração. |
| `AdminField02` | `string` | Segundo campo livre reservado para administração. |
| `LastDisconnectAt` | `string` | Data e hora em UTC da última desconexão. |
| `LastDisconnectReason` | `string` | Motivo registrado da última desconexão. |
| `CreatedAt` | `string` | Data e hora em UTC de criação da caixa. |
| `UpdatedAt` | `string` | Data e hora em UTC da última atualização da caixa. |
| `Presence` | `string` | Presença configurada ("available" ou "unavailable"). |
| `Reason` | `string` | Motivo atual de conexão ou desconexão. |
| `BannedUntil` | `string` | Data e hora em UTC de término de banimento temporário, quando houver. |
| `QRCode` | `string` | Conteúdo do QR Code atual quando aguardando leitura. |
| `PairCode` | `string` | Código de pareamento atual ao conectar por número de telefone. |
| `HistoryRequestID` | `string` | Identificador da última solicitação de sincronização inicial de histórico. |
| `WebhookURL` | `string` | URL de webhook configurada quando exposta pelo servidor. |
| `VerifyToken` | `Secret` | Token de verificação de webhook quando exposto pelo servidor. |
| `Resetting` | `bool` | Indica se um reinício de conexão está em andamento. |
| `Queue` | `*QueueSettings` | Configurações de intervalo da fila de envio, quando retornadas. |
| `LeadFields` | `[]LeadFieldDefinition` | Definições de nomes dos campos personalizados de lead, quando retornadas. |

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
name := "Comercial SP"
inb, _, err := client.Inbox.Update(ctx, orkesio.InboxUpdateParams{Name: &name})
if err != nil {
	return err
}
fmt.Println(inb.Name)
```

