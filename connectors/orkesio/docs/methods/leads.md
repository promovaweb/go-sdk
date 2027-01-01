# Leads (Orkesio SDK para Go)

Gestão de leads, tags, colunas kanban e campos personalizados do CRM integrado da Orkesio.

### Leads.All

Percorre automaticamente todas as páginas de leads do CRM que atendem aos filtros informados.

**Quando usar:** Use para exportar ou sincronizar todos os leads do CRM sem controlar cursor manualmente.

**Rota da API:** Iterador de paginação que chama repetidamente GET /leads até esgotar os cursores.

```go
func (s *LeadsService) All(ctx context.Context, params LeadListParams) iter.Seq2[Lead, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Limit` | `int` | Não | Quantidade máxima de registros por página; zero usa o padrão do servidor. |
| `params.Cursor` | `string` | Não | Marcador retornado em Page.NextCursor para pedir a página seguinte. |
| `params.Search` | `string` | Não | Texto livre para buscar leads. |
| `params.Status` | `string` | Não | Filtra pelo estágio no funil. |
| `params.Tag` | `string` | Não | Filtra por tag do CRM. |
| `params.Board` | `string` | Não | Filtra por quadro kanban. |
| `params.Sort` | `string` | Não | Critério de ordenação dos leads. |
| `params.Filter` | `string` | Não | Expressão de filtro avançado. |
| `params.Match` | `string` | Não | Modo de combinação dos filtros. |
| `params.Total` | `*bool` | Não | Quando ligado, solicita o cálculo da quantidade total de leads. |

**Retorno:** `iter.Seq2[Lead, error]`. Devolve um iterador Go (iter.Seq2) que entrega um Lead por vez.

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
for lead, err := range client.Leads.All(ctx, orkesio.LeadListParams{ListOptions: orkesio.ListOptions{Limit: 50}}) {
	if err != nil {
		return err
	}
	fmt.Println(lead.ID, lead.Name)
}
```

### Leads.CreateTag

Cria uma nova tag ou coluna kanban no CRM de leads da Orkesio. Nunca é repetida automaticamente.

**Quando usar:** Use para criar uma nova tag ou coluna de quadro kanban no CRM.

**Rota da API:** `POST /leads/tags` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *LeadsService) CreateTag(ctx context.Context, params LeadTagCreateParams) (LeadTag, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Name` | `string` | Sim | Nome de exibição da nova tag. |
| `params.Kanban` | `*bool` | Não | Quando ligado, exibe a tag como coluna kanban. |
| `params.KanbanOrder` | `*int` | Não | Posição numérica da coluna no quadro. |
| `params.Board` | `string` | Não | Nome do quadro kanban associado. |

**Retorno:** `(LeadTag, *Response, error)`. Devolve o objeto LeadTag criado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da tag. |
| `Name` | `string` | Nome de exibição da tag ou coluna. |
| `Kanban` | `bool` | Indica se a tag aparece como coluna no quadro kanban. |
| `KanbanOrder` | `int` | Ordem de exibição da coluna no quadro. |
| `Board` | `string` | Nome do quadro kanban ao qual pertence. |
| `CreatedAt` | `*time.Time` | Data e hora em UTC de criação da tag. |
| `UpdatedAt` | `*time.Time` | Data e hora em UTC da última alteração da tag. |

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
kanban := true
tag, _, err := client.Leads.CreateTag(ctx, orkesio.LeadTagCreateParams{
	Name:   "Proposta Enviada",
	Kanban: &kanban,
	Board:  "Comercial",
})
if err != nil {
	return err
}
fmt.Println(tag.ID)
```

### Leads.DeleteTag

Exclui permanentemente uma tag do CRM de leads. Ação irreversível. Nunca é repetida automaticamente.

**Quando usar:** Use para remover uma tag ou coluna kanban que deixou de existir no processo comercial.

**Rota da API:** `DELETE /leads/tags/{tag_id}` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *LeadsService) DeleteTag(ctx context.Context, tagID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `tagID` | `string` | Sim | Identificador da tag a excluir. |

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
if _, err := client.Leads.DeleteTag(ctx, "tag_exemplo_001"); err != nil {
	return err
}
```

### Leads.Get

Busca os dados completos de um lead específico no CRM pelo identificador dele.

**Quando usar:** Use para consultar os dados cadastrais, funil e campos personalizados de um lead pelo ID.

**Rota da API:** `GET /leads/{lead_id}` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *LeadsService) Get(ctx context.Context, leadID string) (Lead, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `leadID` | `string` | Sim | Identificador do lead no CRM da Orkesio. |

**Retorno:** `(Lead, *Response, error)`. Devolve o objeto Lead com dados cadastrais, tags, notas e campos personalizados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do lead no CRM. |
| `Phone` | `string` | Número de telefone do lead. |
| `LID` | `string` | Identificador vinculado (LID) no WhatsApp, quando disponível. |
| `Name` | `string` | Nome curto de exibição do lead. |
| `FullName` | `string` | Nome completo do lead. |
| `Email` | `string` | Endereço de e-mail do lead. |
| `Document` | `string` | Documento fiscal ou de identidade (CPF ou CNPJ). |
| `Status` | `string` | Estágio atual do lead no funil do CRM. |
| `Tags` | `[]string` | Lista de tags do CRM aplicadas ao lead. |
| `Notes` | `string` | Anotações internas do CRM sobre o lead. |
| `Fields` | `map[string]string` | Valores dos campos personalizados (chaves field01 a field20). |
| `KanbanOrder` | `int` | Posição de ordenação do lead dentro da coluna kanban. |
| `Identities` | `[]LeadIdentity` | Identidades vinculadas do contato em diferentes canais ou caixas. |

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
lead, _, err := client.Leads.Get(ctx, "lead_exemplo_001")
if err != nil {
	return err
}
fmt.Println(lead.Name, lead.Status)
```

### Leads.GetFields

Consulta os nomes de exibição atribuídos aos campos personalizados de lead (field01 a field20).

**Quando usar:** Use para descobrir qual nome amigável está mapeado em cada slot field01 a field20 do CRM.

**Rota da API:** `GET /leads/fields` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *LeadsService) GetFields(ctx context.Context) ([]LeadFieldDefinition, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `([]LeadFieldDefinition, *Response, error)`. Devolve a lista de LeadFieldDefinition configurada na caixa de entrada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Key` | `string` | Chave fixa do slot personalizado ("field01" até "field20"). |
| `Name` | `string` | Rótulo amigável exibido no CRM para este campo. |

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
fields, _, err := client.Leads.GetFields(ctx)
if err != nil {
	return err
}
fmt.Println(len(fields))
```

### Leads.List

Lista uma página de leads do CRM usando paginação por cursor e filtros por funil, tag ou quadro.

**Quando usar:** Use para listar uma página de leads filtrando por funil, tag ou quadro kanban.

**Rota da API:** `GET /leads` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *LeadsService) List(ctx context.Context, params LeadListParams) (Page[Lead], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Limit` | `int` | Não | Quantidade máxima de registros por página; zero usa o padrão do servidor. |
| `params.Cursor` | `string` | Não | Marcador retornado em Page.NextCursor para pedir a página seguinte. |
| `params.Search` | `string` | Não | Texto livre para buscar leads. |
| `params.Status` | `string` | Não | Filtra pelo estágio no funil. |
| `params.Tag` | `string` | Não | Filtra por tag do CRM. |
| `params.Board` | `string` | Não | Filtra por quadro kanban. |
| `params.Sort` | `string` | Não | Critério de ordenação dos leads. |
| `params.Filter` | `string` | Não | Expressão de filtro avançado. |
| `params.Match` | `string` | Não | Modo de combinação dos filtros. |
| `params.Total` | `*bool` | Não | Quando ligado, solicita o cálculo da quantidade total de leads. |

**Retorno:** `(Page[Lead], *Response, error)`. Devolve Page[Lead] com os leads da página e o cursor da próxima.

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
page, _, err := client.Leads.List(ctx, orkesio.LeadListParams{Status: "qualified", ListOptions: orkesio.ListOptions{Limit: 20}})
if err != nil {
	return err
}
fmt.Println(len(page.Items))
```

### Leads.ListTags

Lista todas as tags e colunas kanban cadastradas no CRM de leads.

**Quando usar:** Use para carregar as tags e colunas kanban configuradas no CRM.

**Rota da API:** `GET /leads/tags` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *LeadsService) ListTags(ctx context.Context) ([]LeadTag, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `([]LeadTag, *Response, error)`. Devolve a lista de LeadTag disponíveis na caixa de entrada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da tag. |
| `Name` | `string` | Nome de exibição da tag ou coluna. |
| `Kanban` | `bool` | Indica se a tag aparece como coluna no quadro kanban. |
| `KanbanOrder` | `int` | Ordem de exibição da coluna no quadro. |
| `Board` | `string` | Nome do quadro kanban ao qual pertence. |
| `CreatedAt` | `*time.Time` | Data e hora em UTC de criação da tag. |
| `UpdatedAt` | `*time.Time` | Data e hora em UTC da última alteração da tag. |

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
tags, _, err := client.Leads.ListTags(ctx)
if err != nil {
	return err
}
fmt.Println(len(tags))
```

### Leads.Update

Atualiza dados cadastrais, funil, tags, notas e campos personalizados de um lead no CRM. Nunca é repetida automaticamente.

**Quando usar:** Use para mover um lead de etapa, salvar e-mail, documento, notas ou campos personalizados.

**Rota da API:** `PATCH /leads` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *LeadsService) Update(ctx context.Context, params LeadUpdateParams) (Lead, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.LeadID` | `string` | Não | Identificador do lead a atualizar. |
| `params.ChatID` | `string` | Não | Alternativa ao LeadID para localizar o lead pela conversa direta. |
| `params.Name` | `*string` | Não | Novo nome curto do lead. |
| `params.FullName` | `*string` | Não | Novo nome completo do lead. |
| `params.Email` | `*string` | Não | Novo e-mail do lead. |
| `params.Document` | `*string` | Não | Novo documento fiscal ou de identidade. |
| `params.Status` | `*string` | Não | Novo estágio no funil. |
| `params.Tags` | `[]string` | Não | Substitui a lista de tags do lead quando informada. |
| `params.Notes` | `*string` | Não | Atualiza as anotações internas do CRM. |
| `params.Fields` | `map[string]string` | Não | Atualiza valores de campos personalizados (field01 a field20). |
| `params.KanbanOrder` | `*int` | Não | Atualiza a posição do lead na coluna kanban. |

**Retorno:** `(Lead, *Response, error)`. Devolve o objeto Lead atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do lead no CRM. |
| `Phone` | `string` | Número de telefone do lead. |
| `LID` | `string` | Identificador vinculado (LID) no WhatsApp, quando disponível. |
| `Name` | `string` | Nome curto de exibição do lead. |
| `FullName` | `string` | Nome completo do lead. |
| `Email` | `string` | Endereço de e-mail do lead. |
| `Document` | `string` | Documento fiscal ou de identidade (CPF ou CNPJ). |
| `Status` | `string` | Estágio atual do lead no funil do CRM. |
| `Tags` | `[]string` | Lista de tags do CRM aplicadas ao lead. |
| `Notes` | `string` | Anotações internas do CRM sobre o lead. |
| `Fields` | `map[string]string` | Valores dos campos personalizados (chaves field01 a field20). |
| `KanbanOrder` | `int` | Posição de ordenação do lead dentro da coluna kanban. |
| `Identities` | `[]LeadIdentity` | Identidades vinculadas do contato em diferentes canais ou caixas. |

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
email := "maria@example.com"
lead, _, err := client.Leads.Update(ctx, orkesio.LeadUpdateParams{
	LeadID: "lead_exemplo_001",
	Email:  &email,
})
if err != nil {
	return err
}
fmt.Println(lead.Email)
```

### Leads.UpdateFields

Atualiza os nomes de exibição dos campos personalizados de lead (field01 a field20). Nunca é repetida automaticamente.

**Quando usar:** Use para definir ou renomear os rótulos dos campos personalizados field01 a field20 do CRM.

**Rota da API:** `PATCH /leads/fields` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *LeadsService) UpdateFields(ctx context.Context, fields map[string]string) ([]LeadFieldDefinition, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `fields` | `map[string]string` | Sim | Mapa onde a chave é o slot (field01 a field20) e o valor é o rótulo exibido no CRM. |

**Retorno:** `([]LeadFieldDefinition, *Response, error)`. Devolve a lista atualizada de LeadFieldDefinition.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Key` | `string` | Chave fixa do slot personalizado ("field01" até "field20"). |
| `Name` | `string` | Rótulo amigável exibido no CRM para este campo. |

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
fields, _, err := client.Leads.UpdateFields(ctx, map[string]string{
	"field01": "Segmento",
})
if err != nil {
	return err
}
fmt.Println(len(fields))
```

### Leads.UpdateTag

Atualiza o nome, a exibição no kanban, a ordem ou o quadro de uma tag do CRM. Nunca é repetida automaticamente.

**Quando usar:** Use para renomear uma tag do CRM ou reorganizar a ordem dela no quadro kanban.

**Rota da API:** `PATCH /leads/tags` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *LeadsService) UpdateTag(ctx context.Context, params LeadTagUpdateParams) (LeadTag, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.TagID` | `string` | Sim | Identificador da tag a editar. |
| `params.Name` | `*string` | Não | Novo nome de exibição. |
| `params.Kanban` | `*bool` | Não | Liga ou desliga a exibição como coluna kanban. |
| `params.KanbanOrder` | `*int` | Não | Nova posição da coluna no quadro. |
| `params.Board` | `*string` | Não | Novo nome do quadro kanban. |

**Retorno:** `(LeadTag, *Response, error)`. Devolve o objeto LeadTag atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da tag. |
| `Name` | `string` | Nome de exibição da tag ou coluna. |
| `Kanban` | `bool` | Indica se a tag aparece como coluna no quadro kanban. |
| `KanbanOrder` | `int` | Ordem de exibição da coluna no quadro. |
| `Board` | `string` | Nome do quadro kanban ao qual pertence. |
| `CreatedAt` | `*time.Time` | Data e hora em UTC de criação da tag. |
| `UpdatedAt` | `*time.Time` | Data e hora em UTC da última alteração da tag. |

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
name := "Negociação"
tag, _, err := client.Leads.UpdateTag(ctx, orkesio.LeadTagUpdateParams{
	TagID: "tag_exemplo_001",
	Name:  &name,
})
if err != nil {
	return err
}
fmt.Println(tag.Name)
```

