# Accesses (Orkesio SDK para Go)

Criação, consulta, edição, rotação e revogação de tokens de acesso com escopo limitado (rotas em preview na API 3.1.8).

### Accesses.Create

Cria um novo token de acesso com permissão controlada (rota em preview na API 3.1.8). O segredo bruto do token é devolvido apenas nesta resposta. Nunca é repetida automaticamente.

**Quando usar:** Use ao emitir uma credencial dedicada com permissão restrita para um operador, bot ou integração externa.

**Rota da API:** `POST /inbox/access` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *AccessesService) Create(ctx context.Context, params AccessCreateParams) (InboxAccess, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Name` | `string` | Sim | Rótulo legível que identifica o operador ou sistema que usará este acesso. |
| `params.Level` | `AccessLevel` | Sim | Nível hierárquico de permissão concedido ao novo token. |

**Retorno:** `(InboxAccess, *Response, error)`. Devolve o InboxAccess criado com o segredo em Token (disponível só na criação) e metadados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do acesso. |
| `Name` | `string` | Rótulo legível do acesso. |
| `Level` | `AccessLevel` | Nível hierárquico de permissão do acesso. |
| `Token` | `Secret` | Segredo bruto do token, devolvido apenas na criação e na rotação. |
| `TokenLast4` | `string` | Últimos quatro caracteres do token para identificação segura. |
| `InboxID` | `string` | Identificador da caixa de entrada à qual o acesso pertence. |
| `LastUsedAt` | `string` | Data e hora em UTC do último uso registrado deste token. |
| `CreatedAt` | `string` | Data e hora em UTC de criação do acesso. |
| `Principal` | `bool` | Indica se o registro representa o token principal da caixa. |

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
acc, _, err := client.Accesses.Create(ctx, orkesio.AccessCreateParams{
	Name:  "Integração CRM",
	Level: orkesio.AccessLevelSend,
})
if err != nil {
	return err
}
fmt.Println(acc.ID, acc.TokenLast4)
```

### Accesses.Delete

Revoga e exclui permanentemente um token de acesso com escopo (rota em preview na API 3.1.8). Ação irreversível: qualquer integração usando este token perde acesso imediatamente. Nunca é repetida automaticamente.

**Quando usar:** Use quando uma integração ou operador não deve mais ter acesso à caixa de entrada.

**Rota da API:** `DELETE /inbox/access/{access_id}` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *AccessesService) Delete(ctx context.Context, accessID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `accessID` | `string` | Sim | Identificador do acesso que será revogado e excluído. |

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
if _, err := client.Accesses.Delete(ctx, "acc_exemplo_001"); err != nil {
	return err
}
```

### Accesses.List

Lista todos os tokens de acesso com escopo visíveis para o token atual (rota em preview na API 3.1.8), sem expor os segredos completos.

**Quando usar:** Use para auditar quais tokens com escopo estão ativos na caixa de entrada e quando foram usados pela última vez.

**Rota da API:** `GET /inbox/access` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *AccessesService) List(ctx context.Context) ([]InboxAccess, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `([]InboxAccess, *Response, error)`. Devolve a lista de InboxAccess cadastrados e metadados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do acesso. |
| `Name` | `string` | Rótulo legível do acesso. |
| `Level` | `AccessLevel` | Nível hierárquico de permissão do acesso. |
| `Token` | `Secret` | Segredo bruto do token, devolvido apenas na criação e na rotação. |
| `TokenLast4` | `string` | Últimos quatro caracteres do token para identificação segura. |
| `InboxID` | `string` | Identificador da caixa de entrada à qual o acesso pertence. |
| `LastUsedAt` | `string` | Data e hora em UTC do último uso registrado deste token. |
| `CreatedAt` | `string` | Data e hora em UTC de criação do acesso. |
| `Principal` | `bool` | Indica se o registro representa o token principal da caixa. |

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
list, _, err := client.Accesses.List(ctx)
if err != nil {
	return err
}
fmt.Println(len(list))
```

### Accesses.Me

Consulta a identidade, o nível de permissão e as caixas de entrada acessíveis pelo token atual (rota em preview na API 3.1.8). Exige apenas o cabeçalho token.

**Quando usar:** Use na inicialização da aplicação para confirmar o nível de permissão do token e quais caixas de entrada ele alcança.

**Rota da API:** `GET /access/me` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *AccessesService) Me(ctx context.Context) (AccessMe, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `(AccessMe, *Response, error)`. Devolve o objeto AccessMe com permissão efetiva e lista de caixas de entrada acessíveis.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador do acesso com escopo (vazio quando é o token principal). |
| `Name` | `string` | Nome de exibição do acesso. |
| `Level` | `AccessLevel` | Nível efetivo de permissão deste token. |
| `InboxID` | `string` | Identificador da caixa de entrada onde o token foi criado. |
| `Inboxes` | `[]AccessInbox` | Lista de todas as caixas de entrada em que este token pode operar. |
| `Principal` | `bool` | Indica se este token é o token principal da caixa de entrada. |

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
me, _, err := client.Accesses.Me(ctx)
if err != nil {
	return err
}
fmt.Println(me.Name, me.Level, len(me.Inboxes))
```

### Accesses.RotateToken

Gera um novo segredo para um token de acesso existente (rota em preview na API 3.1.8). O token anterior é invalidado imediatamente e não pode ser recuperado. Nunca é repetida automaticamente.

**Quando usar:** Use em caso de vazamento suspeito ou rotação periódica de segredos de uma integração.

**Rota da API:** `POST /inbox/access/{access_id}/token/rotate` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *AccessesService) RotateToken(ctx context.Context, accessID string) (InboxAccess, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `accessID` | `string` | Sim | Identificador do acesso cujo segredo será rotacionado. |

**Retorno:** `(InboxAccess, *Response, error)`. Devolve o InboxAccess atualizado contendo o novo segredo em Token.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do acesso. |
| `Name` | `string` | Rótulo legível do acesso. |
| `Level` | `AccessLevel` | Nível hierárquico de permissão do acesso. |
| `Token` | `Secret` | Segredo bruto do token, devolvido apenas na criação e na rotação. |
| `TokenLast4` | `string` | Últimos quatro caracteres do token para identificação segura. |
| `InboxID` | `string` | Identificador da caixa de entrada à qual o acesso pertence. |
| `LastUsedAt` | `string` | Data e hora em UTC do último uso registrado deste token. |
| `CreatedAt` | `string` | Data e hora em UTC de criação do acesso. |
| `Principal` | `bool` | Indica se o registro representa o token principal da caixa. |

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
acc, _, err := client.Accesses.RotateToken(ctx, "acc_exemplo_001")
if err != nil {
	return err
}
fmt.Println(acc.TokenLast4)
```

### Accesses.Update

Altera o rótulo ou o nível de permissão de um token de acesso existente (rota em preview na API 3.1.8). Nunca é repetida automaticamente.

**Quando usar:** Use para renomear um acesso existente ou ajustar o nível de permissão dele sem revogar o token.

**Rota da API:** `PATCH /inbox/access/{access_id}` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *AccessesService) Update(ctx context.Context, accessID string, params AccessUpdateParams) (InboxAccess, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `accessID` | `string` | Sim | Identificador do acesso a atualizar. |
| `params.Name` | `*string` | Não | Novo rótulo de exibição do acesso quando informado. |
| `params.Level` | `*AccessLevel` | Não | Novo nível hierárquico de permissão quando informado. |

**Retorno:** `(InboxAccess, *Response, error)`. Devolve o InboxAccess atualizado e metadados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do acesso. |
| `Name` | `string` | Rótulo legível do acesso. |
| `Level` | `AccessLevel` | Nível hierárquico de permissão do acesso. |
| `Token` | `Secret` | Segredo bruto do token, devolvido apenas na criação e na rotação. |
| `TokenLast4` | `string` | Últimos quatro caracteres do token para identificação segura. |
| `InboxID` | `string` | Identificador da caixa de entrada à qual o acesso pertence. |
| `LastUsedAt` | `string` | Data e hora em UTC do último uso registrado deste token. |
| `CreatedAt` | `string` | Data e hora em UTC de criação do acesso. |
| `Principal` | `bool` | Indica se o registro representa o token principal da caixa. |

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
name := "CRM Somente Leitura"
level := orkesio.AccessLevelRead
acc, _, err := client.Accesses.Update(ctx, "acc_exemplo_001", orkesio.AccessUpdateParams{
	Name:  &name,
	Level: &level,
})
if err != nil {
	return err
}
fmt.Println(acc.Name, acc.Level)
```

