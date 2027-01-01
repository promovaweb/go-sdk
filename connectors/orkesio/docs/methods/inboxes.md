# Inboxes (Orkesio SDK para Go)

Administração global de caixas de entrada no servidor (criação, listagem geral, rotação do token principal e campos administrativos) usando admintoken.

### Inboxes.Create

Provisiona uma nova caixa de entrada no servidor Orkesio. Exige admintoken. O token principal gerado vem na resposta e deve ser guardado com segurança. Nunca é repetida automaticamente.

**Quando usar:** Use em rotinas administrativas com admintoken para provisionar novas caixas de entrada no servidor.

**Rota da API:** `POST /inbox/create` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *InboxesService) Create(ctx context.Context, params InboxCreateParams) (Inbox, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Name` | `string` | Sim | Nome de exibição da nova caixa. |
| `params.SystemName` | `string` | Não | Rótulo opcional de sistema ou dispositivo. |
| `params.AdminField01` | `string` | Não | Primeiro campo administrativo opcional. |
| `params.AdminField02` | `string` | Não | Segundo campo administrativo opcional. |
| `params.Proxy.Country` | `string` | Sim | Código ISO alpha-2 em minúsculas (por exemplo, br). |
| `params.Proxy.State` | `string` | Não | Código opcional do estado dentro do país. |
| `params.Proxy.City` | `string` | Sim | Código da cidade retornado por Proxy.ListCities. |

**Retorno:** `(Inbox, *Response, error)`. Devolve o objeto Inbox criado contendo ID e o token principal em Token.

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
inb, _, err := client.Inboxes.Create(ctx, orkesio.InboxCreateParams{
	Name: "Suporte Filial 01",
})
if err != nil {
	return err
}
fmt.Println(inb.ID)
```

### Inboxes.List

Lista todas as caixas de entrada existentes no servidor Orkesio. Exige admintoken.

**Quando usar:** Use em painéis administrativos com admintoken para inventariar todas as caixas hospedadas no servidor.

**Rota da API:** `GET /inbox/all` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *InboxesService) List(ctx context.Context) ([]Inbox, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `([]Inbox, *Response, error)`. Devolve a lista completa de Inbox hospedadas no servidor.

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
list, _, err := client.Inboxes.List(ctx)
if err != nil {
	return err
}
fmt.Println(len(list))
```

### Inboxes.RotateToken

Gera um novo token principal para uma caixa de entrada específica. Exige admintoken. Ação irreversível: o token antigo deixa de funcionar imediatamente e pode desconectar integrações ativas. Nunca é repetida automaticamente.

**Quando usar:** Use com admintoken para substituir imediatamente o token principal comprometido de uma caixa de entrada.

**Rota da API:** `POST /inbox/token/rotate` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *InboxesService) RotateToken(ctx context.Context, params InboxTokenRotateParams) (InboxTokenRotation, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.InboxID` | `string` | Sim | Identificador da caixa alvo. |
| `params.ConfirmImpacts` | `*bool` | Não | Confirma a rotação mesmo quando integrações ativas serão afetadas. |

**Retorno:** `(InboxTokenRotation, *Response, error)`. Devolve InboxTokenRotation com o novo token principal, lista de impactos e avisos.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Token` | `Secret` | Novo token principal secreto recém-emitido. |
| `RotatedAt` | `string` | Data e hora em UTC da rotação. |
| `Impacts` | `*InboxTokenRotateImpacts` | Resumo das integrações afetadas pela troca do token. |
| `Warnings` | `[]string` | Avisos não bloqueantes retornados pelo servidor. |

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
confirm := true
rot, _, err := client.Inboxes.RotateToken(ctx, orkesio.InboxTokenRotateParams{
	InboxID:        "inb_exemplo_001",
	ConfirmImpacts: &confirm,
})
if err != nil {
	return err
}
fmt.Println(rot.RotatedAt)
```

### Inboxes.UpdateAdminFields

Atualiza os campos livres de metadados administrativos de uma caixa de entrada. Exige admintoken. Nunca é repetida automaticamente.

**Quando usar:** Use com admintoken para gravar metadados internos de controle (como ID do cliente ou plano) em uma caixa.

**Rota da API:** `PATCH /inbox/admin-fields` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *InboxesService) UpdateAdminFields(ctx context.Context, params InboxAdminFieldsParams) (Inbox, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.InboxID` | `string` | Sim | Identificador da caixa de entrada alvo. |
| `params.AdminField01` | `*string` | Não | Novo valor do primeiro campo administrativo. |
| `params.AdminField02` | `*string` | Não | Novo valor do segundo campo administrativo. |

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
f1 := "plano_pro"
inb, _, err := client.Inboxes.UpdateAdminFields(ctx, orkesio.InboxAdminFieldsParams{
	InboxID:      "inb_exemplo_001",
	AdminField01: &f1,
})
if err != nil {
	return err
}
fmt.Println(inb.AdminField01)
```

