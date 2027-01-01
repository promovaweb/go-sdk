# Contacts (Brevo SDK para Go)

Gerencia contatos, listas, pastas, segmentos, atributos, importações e exportações na base da Brevo.

### Contacts.AddContactsToList

Adiciona contatos já cadastrados na Brevo a uma lista específica usando e-mails, identificadores numéricos ou identificadores externos.

**Quando usar:** Acionado para incluir clientes já existentes em uma nova lista segmentada ou campanha sem recriar os cadastros.

**Rota da API:** `POST /contacts/lists/{listId}/contacts/add`

```go
func (s *ContactsService) AddContactsToList(ctx context.Context, listID int64, req ContactsAddContactsToListParams) (ContactListChangeResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `listID` | `int64` | Sim | Identificador numérico da lista de destino onde os contatos serão incluídos. |
| `req.Emails` | `[]string` | Não | Lista de endereços de e-mail dos contatos existentes que serão adicionados à lista. |
| `req.IDs` | `[]int64` | Não | Lista de identificadores numéricos internos da Brevo dos contatos que serão adicionados à lista. |
| `req.ExtIDs` | `[]string` | Não | Lista de identificadores externos (usados no seu sistema) dos contatos que serão adicionados à lista. |

**Retorno:** `(ContactListChangeResult, *Response, error)`. Devolve o resumo dos contatos adicionados com sucesso e das eventuais falhas, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Contacts` | `ContactListChangeResultContacts` | Detalhes dos contatos processados com sucesso, falhas ou processo assíncrono gerado. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Contacts.AddContactsToList(ctx, 10, brevo.ContactsAddContactsToListParams{
	Emails: []string{"ana@example.com", "carlos@example.com"},
})
if err != nil {
	return err
}
fmt.Println(res)
```

### Contacts.All

Percorre automaticamente todos os contatos da conta que atendem aos filtros informados, cuidando da paginação por deslocamento sem precisar chamar página por página.

**Quando usar:** Recomendado em rotinas de sincronização completa ou auditoria que precisam varrer toda a base sem controlar páginas manualmente.

**Rota da API:** Helper de paginação automática em Go que itera internamente sobre GET /contacts gerenciando deslocamento e páginas.

```go
func (s *ContactsService) All(ctx context.Context, opts *ContactsListOptions) iter.Seq2[ContactListContactItem, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de contatos retornados por página. |
| `opts.Offset` | `*int64` | Não | Quantidade inicial de contatos a pular na paginação. |
| `opts.ModifiedSince` | `string` | Não | Retorna apenas contatos modificados a partir da data e hora informadas. |
| `opts.CreatedSince` | `string` | Não | Filtra apenas contatos criados a partir da data e hora informadas. |
| `opts.Sort` | `string` | Não | Direção da ordenação dos contatos retornados. |
| `opts.IDs` | `[]string` | Não | Lista de identificadores numéricos de contatos específicos para consultar. |
| `opts.SegmentID` | `*int64` | Não | Identificador numérico de um segmento salvo na Brevo para limitar os contatos retornados. |
| `opts.ListIDs` | `[]string` | Não | Lista de identificadores numéricos das listas das quais os contatos devem fazer parte. |
| `opts.Filter` | `string` | Não | Expressão de filtro usada pela API da Brevo para restringir quais contatos entram na listagem. |

**Retorno:** `iter.Seq2[ContactListContactItem, error]`. Devolve um iterador Go (iter.Seq2) que entrega cada contato encontrado e um eventual erro a cada passo do laço.

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
limit := int64(50)
for contact, err := range client.Contacts.All(ctx, &brevo.ContactsListOptions{
	Limit: &limit,
}) {
	if err != nil {
		return err
	}
	fmt.Println(contact.ID, contact.Email)
}
```

### Contacts.Create

Cria um novo contato na base da Brevo e, opcionalmente, atualiza ou mescla com um contato já existente caso compartilhe o mesmo identificador.

**Quando usar:** Usado ao capturar um novo lead em formulários, checkouts ou integrações de cadastro com inclusão imediata em listas.

**Rota da API:** `POST /contacts`

```go
func (s *ContactsService) Create(ctx context.Context, req CreateContactParams) (IDResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Attributes` | `map[string]json.RawMessage` | Não | Mapa com os atributos personalizados do contato, como nome, telefone ou dados do seu negócio. |
| `req.Email` | `string` | Não | Endereço de e-mail principal do contato a ser cadastrado. |
| `req.EmailBlacklisted` | `*bool` | Não | Quando verdadeiro, marca o contato como descadastrado para não receber campanhas de e-mail. |
| `req.ExtID` | `string` | Não | Identificador externo do contato no seu próprio sistema, útil para sincronização entre plataformas. |
| `req.ListIDs` | `[]int64` | Não | Identificadores numéricos das listas nas quais o contato será incluído ao ser criado. |
| `req.SMSBlacklisted` | `*bool` | Não | Quando verdadeiro, marca o contato como descadastrado para não receber campanhas de SMS. |
| `req.SMTPBlacklistSender` | `[]string` | Não | Lista de e-mails remetentes proibidos de enviar mensagens transacionais a este contato (válido apenas para contatos de e-mail quando updateEnabled está ativo). |
| `req.UpdateEnabled` | `*bool` | Não | Quando verdadeiro, atualiza o contato se ele já existir na conta em vez de falhar por duplicidade. |
| `req.ForceMerge` | `*bool` | Não | Quando verdadeiro, força a mesclagem caso o contato compartilhe e-mail, SMS, identificador externo, WhatsApp ou telefone fixo com um cadastro existente. |
| `req.GetID` | `*bool` | Não | Quando verdadeiro, faz a resposta incluir o identificador do contato sobrevivente após uma mesclagem. |

**Retorno:** `(IDResult, *Response, error)`. Devolve o identificador numérico do contato criado (ou mantido após mesclagem), a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador numérico atribuído pela Brevo ao recurso recém-criado. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
updateEnabled := true
res, _, err := client.Contacts.Create(ctx, brevo.CreateContactParams{
	Email:         "ana@example.com",
	ExtID:         "usr-4092",
	ListIDs:       []int64{10},
	UpdateEnabled: &updateEnabled,
	Attributes: map[string]json.RawMessage{
		"FIRSTNAME": json.RawMessage(`"Ana"`),
	},
})
if err != nil {
	return err
}
fmt.Println(res.ID)
```

### Contacts.CreateAttribute

Cria um novo atributo personalizado para armazenar informações extras nos contatos da conta (como campos normais, categorias, múltipla escolha, calculados, globais ou transacionais).

**Quando usar:** Necessário ao preparar a conta para guardar novos dados de perfil, como plano contratado ou cidade, nos contatos.

**Rota da API:** `POST /contacts/attributes/{attributeCategory}/{attributeName}`

```go
func (s *ContactsService) CreateAttribute(ctx context.Context, attributeCategory string, attributeName string, req ContactsCreateAttributeParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `attributeCategory` | `string` | Sim | Categoria do atributo que está sendo criado na Brevo (como normal, transactional, category, calculated ou global). |
| `attributeName` | `string` | Sim | Nome único do atributo que será usado para gravar e consultar esse campo nos contatos. |
| `req.Enumeration.Label` | `string` | Sim | Rótulo legível exibido para cada opção permitida quando a categoria do atributo é "category". |
| `req.Enumeration.Value` | `int64` | Sim | Valor numérico associado a cada opção permitida quando a categoria do atributo é "category". |
| `req.IsRecurring` | `*bool` | Não | Indica se um atributo de categoria "calculated" ou "global" é recorrente. |
| `req.MultiCategoryOptions` | `[]string` | Não | Lista de opções disponíveis quando o atributo é da categoria "normal" e do tipo "multiple-choice". |
| `req.Type` | `string` | Não | Tipo de dado armazenado pelo atributo (usado apenas nas categorias "normal", "category" ou "transactional"). |
| `req.Value` | `string` | Não | Fórmula ou valor fixo do atributo (usado apenas nas categorias "calculated" ou "global"). |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a criação do atributo e um eventual erro.

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
resp, err := client.Contacts.CreateAttribute(ctx, "normal", "PLANO", brevo.ContactsCreateAttributeParams{
	Type: "text",
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Contacts.CreateDOI

Inicia o cadastro de um contato por dupla confirmação (Double Opt-In) e envia um e-mail de confirmação ao cliente final. Esta operação envia mensagem externa ao destinatário e não é repetida automaticamente em caso de falha.

**Quando usar:** Indicado em formulários públicos de newsletter onde o assinante precisa confirmar o e-mail antes de entrar na lista.

**Rota da API:** `POST /contacts/doubleOptinConfirmation`

```go
func (s *ContactsService) CreateDOI(ctx context.Context, req CreateDOIContactParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Attributes` | `map[string]json.RawMessage` | Não | Mapa com os atributos personalizados que serão salvos no contato após a confirmação. |
| `req.ContactPixelTrackingConsent` | `*bool` | Não | Indica o consentimento do destinatário para rastreamento de abertura e cliques no e-mail de dupla confirmação. |
| `req.Email` | `string` | Sim | Endereço de e-mail do cliente final que receberá a mensagem de confirmação de cadastro. |
| `req.ExcludeListIDs` | `[]int64` | Não | Identificadores numéricos das listas das quais o contato será removido ao concluir a confirmação. |
| `req.IncludeListIDs` | `[]int64` | Sim | Identificadores numéricos das listas nas quais o contato será adicionado depois de clicar no link de confirmação. |
| `req.RedirectionURL` | `string` | Sim | Endereço da página web para onde o cliente será levado após clicar no link de confirmação do e-mail. |
| `req.TemplateID` | `int64` | Sim | Identificador numérico do modelo de e-mail de dupla confirmação configurado na Brevo. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando o disparo do fluxo de dupla confirmação e um eventual erro.

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
resp, err := client.Contacts.CreateDOI(ctx, brevo.CreateDOIContactParams{
	Email:          "ana@example.com",
	IncludeListIDs: []int64{10},
	TemplateID:     5,
	RedirectionURL: "https://app.example.com/confirmado",
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Contacts.CreateFolder

Cria uma nova pasta na Brevo para organizar listas de contatos por projeto, campanha ou área da empresa.

**Quando usar:** Ajuda a separar listas por produto, cliente ou unidade de negócio desde o início da organização da conta.

**Rota da API:** `POST /contacts/folders`

```go
func (s *ContactsService) CreateFolder(ctx context.Context, req CreateUpdateFolderParams) (IDResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Name` | `string` | Não | Nome da nova pasta que agrupará listas de contatos na conta. |

**Retorno:** `(IDResult, *Response, error)`. Devolve o identificador numérico da pasta criada, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador numérico atribuído pela Brevo ao recurso recém-criado. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Contacts.CreateFolder(ctx, brevo.CreateUpdateFolderParams{
	Name: "Campanhas 2026",
})
if err != nil {
	return err
}
fmt.Println(res.ID)
```

### Contacts.CreateList

Cria uma nova lista de contatos dentro de uma pasta já existente na Brevo.

**Quando usar:** Empregado para abrir uma nova lista de destinatários dentro de uma pasta antes de importar leads de um evento ou lançamento.

**Rota da API:** `POST /contacts/lists`

```go
func (s *ContactsService) CreateList(ctx context.Context, req ContactsCreateListParams) (IDResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.FolderID` | `int64` | Sim | Identificador numérico da pasta onde a nova lista será armazenada. |
| `req.Name` | `string` | Sim | Nome da nova lista de contatos. |

**Retorno:** `(IDResult, *Response, error)`. Devolve o identificador numérico da lista criada, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador numérico atribuído pela Brevo ao recurso recém-criado. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Contacts.CreateList(ctx, brevo.ContactsCreateListParams{
	Name:     "Webinar Maio",
	FolderID: 3,
})
if err != nil {
	return err
}
fmt.Println(res.ID)
```

### Contacts.Delete

Exclui permanentemente um contato da conta da Brevo. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.

**Quando usar:** Exigido ao atender pedidos formais de exclusão de dados pessoais ou remover cadastros inválidos em definitivo.

**Rota da API:** `DELETE /contacts/{identifier}`

```go
func (s *ContactsService) Delete(ctx context.Context, id ContactIdentifier, opts *ContactsDeleteOptions) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id.Value` | `string` | Não | Valor do identificador do contato que será excluído. |
| `id.Type` | `ContactIdentifierType` | Não | Tipo de identificador usado para localizar o contato (como e-mail, identificador numérico, SMS ou identificador externo). |
| `opts.IdentifierType` | `string` | Não | Parâmetro opcional de consulta que informa explicitamente à API qual tipo de identificador está sendo enviado. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a remoção do contato e um eventual erro.

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
resp, err := client.Contacts.Delete(ctx, brevo.ContactEmail("ana@example.com"), nil)
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Contacts.DeleteAttribute

Exclui permanentemente um atributo de contato da conta. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.

**Quando usar:** Serve para eliminar um campo personalizado que não é mais alimentado pelas integrações e só polui a ficha dos contatos.

**Rota da API:** `DELETE /contacts/attributes/{attributeCategory}/{attributeName}`

```go
func (s *ContactsService) DeleteAttribute(ctx context.Context, attributeCategory string, attributeName string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `attributeCategory` | `string` | Sim | Categoria do atributo que será removido (como normal, transactional, category, calculated ou global). |
| `attributeName` | `string` | Sim | Nome exato do atributo de contato que será excluído. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a exclusão do atributo e um eventual erro.

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
resp, err := client.Contacts.DeleteAttribute(ctx, "normal", "CAMPO_ANTIGO")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Contacts.DeleteFolder

Exclui permanentemente uma pasta e todas as listas de contatos contidas nela. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.

**Quando usar:** Aplicado ao encerrar um projeto antigo cujas listas internas já foram arquivadas e podem ser removidas em conjunto.

**Rota da API:** `DELETE /contacts/folders/{folderId}`

```go
func (s *ContactsService) DeleteFolder(ctx context.Context, folderID int64) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `folderID` | `int64` | Sim | Identificador numérico da pasta que será excluída junto com suas listas. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a exclusão da pasta e um eventual erro.

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
resp, err := client.Contacts.DeleteFolder(ctx, 3)
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Contacts.DeleteList

Exclui permanentemente uma lista de contatos da conta. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.

**Quando usar:** Útil para descartar listas temporárias de campanhas concluídas sem apagar os contatos da base principal.

**Rota da API:** `DELETE /contacts/lists/{listId}`

```go
func (s *ContactsService) DeleteList(ctx context.Context, listID int64) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `listID` | `int64` | Sim | Identificador numérico da lista de contatos que será removida. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a exclusão da lista e um eventual erro.

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
resp, err := client.Contacts.DeleteList(ctx, 10)
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Contacts.DeleteMultiAttributeOption

Remove permanentemente uma opção de um atributo de múltipla escolha dos contatos. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.

**Quando usar:** Usado quando uma opção de interesse ou tag múltipla deixa de ser oferecida e precisa sair do cadastro do atributo.

**Rota da API:** `DELETE /contacts/attributes/{attributeType}/{multipleChoiceAttribute}/{multipleChoiceAttributeOption}`

```go
func (s *ContactsService) DeleteMultiAttributeOption(ctx context.Context, attributeType string, multipleChoiceAttribute string, multipleChoiceAttributeOption string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `attributeType` | `string` | Sim | Tipo do atributo que contém a opção a ser removida. |
| `multipleChoiceAttribute` | `string` | Sim | Nome do atributo de múltipla escolha que terá uma opção excluída. |
| `multipleChoiceAttributeOption` | `string` | Sim | Nome exato da opção que será removida do atributo de múltipla escolha. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a remoção da opção e um eventual erro.

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
resp, err := client.Contacts.DeleteMultiAttributeOption(ctx, "multiple-choice", "INTERESSES", "Promocoes")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Contacts.Export

Inicia uma exportação assíncrona de contatos em formato CSV segundo os filtros informados e avisa o endereço de retorno quando o arquivo ficar pronto.

**Quando usar:** Ideal para gerar extrações grandes em CSV para BI ou cópias de segurança recebendo aviso por webhook ao concluir.

**Rota da API:** `POST /contacts/export`

```go
func (s *ContactsService) Export(ctx context.Context, req ExportContactsParams) (ProcessIDResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.CustomContactFilter.ActionForContacts` | `string` | Não | Filtra os contatos conforme o status geral de inscrição ou descadastro na conta. |
| `req.CustomContactFilter.ActionForEmailCampaigns` | `string` | Não | Filtra os contatos pela interação com uma campanha de e-mail (como aberturas, cliques ou envios). |
| `req.CustomContactFilter.ActionForSMSCampaigns` | `string` | Não | Filtra os contatos pela interação com uma campanha de SMS. |
| `req.CustomContactFilter.CreatedSince` | `string` | Não | Inclui na exportação apenas contatos criados a partir da data e hora informadas. |
| `req.CustomContactFilter.EmailCampaignID` | `*int64` | Não | Identificador numérico da campanha de e-mail usada junto ao filtro de interação de e-mail. |
| `req.CustomContactFilter.ListID` | `*int64` | Não | Identificador numérico da lista específica cujos contatos serão exportados. |
| `req.CustomContactFilter.ModifiedSince` | `string` | Não | Filtra contatos atualizados a partir desta data (considerado apenas quando ActionForContacts é informado). |
| `req.CustomContactFilter.SegmentID` | `*int64` | Não | Identificador numérico do segmento salvo cujos contatos serão exportados. |
| `req.CustomContactFilter.SMSCampaignID` | `*int64` | Não | Identificador numérico da campanha de SMS usada junto ao filtro de interação de SMS. |
| `req.DisableNotification` | `*bool` | Não | Quando verdadeiro, desativa o envio de e-mail de notificação ao finalizar a exportação. |
| `req.ExportAttributes` | `[]string` | Não | Lista com os nomes dos atributos dos contatos que devem aparecer como colunas no CSV exportado. |
| `req.ExportMandatoryAttributes` | `*bool` | Não | Quando verdadeiro, inclui no CSV os atributos obrigatórios da conta, como e-mail e datas de cadastro e alteração. |
| `req.ExportMetadata` | `[]string` | Não | Quando verdadeiro, exporta também metadados dos contatos, como listas associadas e datas internas. |
| `req.ExportDateInUtc` | `*bool` | Não | Quando verdadeiro, exporta os campos de data de criação e modificação no padrão UTC. |
| `req.ExportSubscriptionStatus` | `[]string` | Não | Lista de canais (como email_marketing ou sms_marketing) para incluir o status de assinatura de marketing na exportação. |
| `req.NotifyURL` | `string` | Não | Endereço webhook que a Brevo chamará quando o arquivo CSV da exportação terminar de ser gerado. |

**Retorno:** `(ProcessIDResult, *Response, error)`. Devolve o identificador do processo em segundo plano criado na Brevo, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ProcessID` | `int64` | Identificador numérico do processo criado para acompanhar o andamento depois. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
listID := int64(10)
res, _, err := client.Contacts.Export(ctx, brevo.ExportContactsParams{
	ExportAttributes: []string{"EMAIL", "FIRSTNAME"},
	NotifyURL:        "https://app.example.com/webhook",
	CustomContactFilter: brevo.ExportContactsParamsCustomContactFilter{
		ActionForContacts: "allContacts",
		ListID:            &listID,
	},
})
if err != nil {
	return err
}
fmt.Println(res.ProcessID)
```

### Contacts.Get

Busca os dados completos de um contato específico na Brevo, incluindo atributos, listas e status de envio.

**Quando usar:** Permite consultar rapidamente atributos, listas e restrições de envio de um contato antes de disparar uma mensagem ou exibir seu perfil.

**Rota da API:** `GET /contacts/{identifier}`

```go
func (s *ContactsService) Get(ctx context.Context, id ContactIdentifier, opts *ContactsGetOptions) (Contact, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id.Value` | `string` | Não | Valor do identificador do contato que será consultado. |
| `id.Type` | `ContactIdentifierType` | Não | Tipo de identificador usado para localizar o contato (como e-mail, identificador numérico, SMS ou identificador externo). |
| `opts.IdentifierType` | `string` | Não | Parâmetro opcional de consulta que informa explicitamente à API qual tipo de identificador foi passado. |
| `opts.StartDate` | `string` | Não | Data inicial do período das estatísticas retornadas no contato. |
| `opts.EndDate` | `string` | Não | Data final do período das estatísticas retornadas no contato. |

**Retorno:** `(Contact, *Response, error)`. Devolve os detalhes completos do contato encontrado, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Attributes` | `map[string]any` | Mapa com os atributos personalizados salvos para o contato. |
| `CreatedAt` | `string` | Data e hora em UTC em que o contato foi criado (formato YYYY-MM-DDTHH:mm:ss.SSSZ). |
| `Email` | `string` | Endereço de e-mail cadastrado para o contato. |
| `EmailBlacklisted` | `bool` | Indica se o contato está bloqueado para campanhas de e-mail (true) ou liberado (false). |
| `ID` | `int64` | Identificador numérico único do contato na Brevo. |
| `ListIDs` | `[]int64` | Identificadores das listas das quais o contato faz parte. |
| `ListUnsubscribed` | `[]int64` | Identificadores das listas das quais o contato solicitou descadastro. |
| `ModifiedAt` | `string` | Data e hora em UTC da última alteração do contato (formato YYYY-MM-DDTHH:mm:ss.SSSZ). |
| `SMSBlacklisted` | `bool` | Indica se o contato está bloqueado para campanhas de SMS (true) ou liberado (false). |
| `WhatsAppBlacklisted` | `bool` | Indica se o contato está bloqueado para campanhas de WhatsApp (true) ou liberado (false). |
| `ConsentGroups` | `[]ConsentGroupItem` | Grupos de consentimento aos quais o contato pertence, com sua situação de inscrição. |
| `Statistics` | `ContactStatistics` | Estatísticas consolidadas de interação do contato com campanhas. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
contact, _, err := client.Contacts.Get(ctx, brevo.ContactEmail("ana@example.com"), nil)
if err != nil {
	return err
}
fmt.Println(contact.ID, contact.EmailBlacklisted)
```

### Contacts.GetCampaignStats

Consulta as estatísticas de campanhas de e-mail de um contato específico, como mensagens enviadas, abertas, clicadas e rejeitadas.

**Quando usar:** Apropriado para avaliar o engajamento histórico de um cliente em campanhas durante atendimentos ou análises de retenção.

**Rota da API:** `GET /contacts/{identifier}/campaignStats`

```go
func (s *ContactsService) GetCampaignStats(ctx context.Context, id ContactIdentifier, opts *ContactsGetCampaignStatsOptions) (ContactsGetCampaignStatsResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id.Value` | `string` | Não | Valor do identificador do contato cujas estatísticas serão consultadas. |
| `id.Type` | `ContactIdentifierType` | Não | Tipo de identificador usado para localizar o contato. |
| `opts.StartDate` | `string` | Não | Data inicial do período das estatísticas consultadas. |
| `opts.EndDate` | `string` | Não | Data final do período das estatísticas consultadas. |

**Retorno:** `(ContactsGetCampaignStatsResult, *Response, error)`. Devolve os números de desempenho em campanhas de e-mail para o contato, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Clicked` | `[]ContactStatisticsClickedItem` | Lista de cliques em links de campanhas realizados pelo contato. |
| `Complaints` | `[]ContactStatisticsComplaintItem` | Lista de marcações de spam feitas pelo contato. |
| `Delivered` | `[]ContactStatisticsComplaintItem` | Lista de campanhas entregues ao contato. |
| `HardBounces` | `[]ContactStatisticsComplaintItem` | Lista de falhas permanentes de entrega registradas para o contato. |
| `MessagesSent` | `[]ContactStatisticsComplaintItem` | Lista de campanhas enviadas ao contato. |
| `Opened` | `[]ContactStatisticsOpenedItem` | Lista de aberturas de campanhas feitas pelo contato. |
| `SoftBounces` | `[]ContactStatisticsComplaintItem` | Lista de falhas temporárias de entrega registradas para o contato. |
| `TransactionalAttributes` | `[]ContactsGetCampaignTransactionalAttributeItem` | Lista de registros transacionais (pedidos) associados ao contato. |
| `Unsubscriptions` | `*ContactStatisticsUnsubscriptions` | Histórico de descadastros do contato, por usuário ou administrador. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
stats, _, err := client.Contacts.GetCampaignStats(ctx, brevo.ContactEmail("ana@example.com"), &brevo.ContactsGetCampaignStatsOptions{
	StartDate: "2026-01-01",
	EndDate:   "2026-03-31",
})
if err != nil {
	return err
}
fmt.Println(stats)
```

### Contacts.GetFolder

Consulta os detalhes de uma pasta de contatos pelo seu identificador, como nome e total de listas vinculadas.

**Quando usar:** Serve para verificar o nome e o total de assinantes de uma pasta específica antes de criar ou mover listas.

**Rota da API:** `GET /contacts/folders/{folderId}`

```go
func (s *ContactsService) GetFolder(ctx context.Context, folderID int64) (Folder, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `folderID` | `int64` | Sim | Identificador numérico único da pasta de contatos a consultar. |

**Retorno:** `(Folder, *Response, error)`. Devolve os dados da pasta encontrada, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador numérico único da pasta. |
| `Name` | `string` | Nome da pasta exibido na organização de contatos. |
| `TotalBlacklisted` | `int64` | Quantidade de contatos bloqueados (na lista de bloqueio) presentes nas listas desta pasta. |
| `TotalSubscribers` | `int64` | Quantidade total de contatos nas listas desta pasta, podendo incluir repetições entre listas. |
| `UniqueSubscribers` | `int64` | Quantidade de contatos únicos presentes nas listas desta pasta. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
folder, _, err := client.Contacts.GetFolder(ctx, 3)
if err != nil {
	return err
}
fmt.Println(folder.Name, folder.TotalSubscribers)
```

### Contacts.GetList

Consulta os detalhes de uma lista de contatos específica, como nome, pasta de origem e quantidade de assinantes.

**Quando usar:** Indicado para conferir o volume de assinantes e os dados de uma lista antes de disparar uma campanha para ela.

**Rota da API:** `GET /contacts/lists/{listId}`

```go
func (s *ContactsService) GetList(ctx context.Context, listID int64, opts *ContactsGetListOptions) (ContactsGetListResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `listID` | `int64` | Sim | Identificador numérico único da lista de contatos a consultar. |
| `opts.StartDate` | `string` | Não | Data inicial do período para o cálculo das estatísticas da lista. |
| `opts.EndDate` | `string` | Não | Data final do período para o cálculo das estatísticas da lista. |

**Retorno:** `(ContactsGetListResult, *Response, error)`. Devolve os dados da lista de contatos encontrada, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador numérico único da lista. |
| `Name` | `string` | Nome da lista de contatos. |
| `TotalBlacklisted` | `int64` | Quantidade de contatos bloqueados presentes na lista. |
| `TotalSubscribers` | `int64` | Quantidade total de contatos cadastrados na lista. |
| `UniqueSubscribers` | `int64` | Quantidade de contatos únicos presentes na lista. |
| `CampaignStats` | `[]ContactsGetListResultCampaignStatItem` | Lista de estatísticas das campanhas enviadas para esta lista. |
| `CreatedAt` | `string` | Data e hora em UTC de criação da lista (formato YYYY-MM-DDTHH:mm:ss.SSSZ). |
| `DynamicList` | `bool` | Indica se a lista é dinâmica (true) ou estática (false). |
| `FolderID` | `int64` | Identificador numérico da pasta à qual a lista pertence. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
list, _, err := client.Contacts.GetList(ctx, 10, &brevo.ContactsGetListOptions{
	StartDate: "2026-01-01",
	EndDate:   "2026-01-31",
})
if err != nil {
	return err
}
fmt.Println(list)
```

### Contacts.Import

Inicia uma importação assíncrona de contatos em lote a partir de um arquivo remoto, conteúdo textual ou lista JSON, podendo adicioná-los a listas e grupos de consentimento.

**Quando usar:** Recomendado para subir centenas ou milhares de contatos de uma vez em segundo plano com atualização opcional de existentes.

**Rota da API:** `POST /contacts/import`

```go
func (s *ContactsService) Import(ctx context.Context, req ImportContactsParams) (ProcessIDResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.DisableNotification` | `*bool` | Não | Quando verdadeiro, desativa o e-mail de aviso enviado ao concluir a importação. |
| `req.EmailBlacklist` | `*bool` | Não | Quando verdadeiro, marca todos os contatos importados como descadastrados para campanhas de e-mail. |
| `req.EmptyContactsAttributes` | `*bool` | Não | Quando verdadeiro, campos vazios presentes na importação apagam os valores antigos dos atributos em contatos já existentes. |
| `req.FileBody` | `string` | Não | Conteúdo bruto em texto (como linhas CSV) com os contatos a importar diretamente na requisição. |
| `req.FileURL` | `string` | Não | Endereço público de onde a Brevo fará o download do arquivo de contatos para importar. |
| `req.JSONBody.Attributes` | `map[string]any` | Não | Mapa com os atributos personalizados de cada contato enviado no formato JSON. |
| `req.JSONBody.Email` | `string` | Não | Endereço de e-mail de cada contato enviado no formato JSON. |
| `req.ListIDs` | `[]int64` | Não | Identificadores numéricos das listas existentes onde os contatos importados serão incluídos. |
| `req.ConsentGroupIDs` | `[]int64` | Não | Identificadores numéricos opcionais dos grupos de consentimento aos quais todos os contatos importados serão adicionados. |
| `req.NewList.FolderID` | `*int64` | Não | Identificador numérico da pasta onde será criada uma nova lista para receber os contatos importados. |
| `req.NewList.ListName` | `string` | Não | Nome da nova lista que será criada durante a importação para armazenar os contatos. |
| `req.NotifyURL` | `string` | Não | Endereço webhook que a Brevo chamará ao terminar o processamento da importação. |
| `req.SMSBlacklist` | `*bool` | Não | Quando verdadeiro, marca todos os contatos importados como descadastrados para campanhas de SMS. |
| `req.UpdateExistingContacts` | `*bool` | Não | Quando verdadeiro, atualiza os dados dos contatos que já existem na base em vez de ignorá-los. |

**Retorno:** `(ProcessIDResult, *Response, error)`. Devolve o identificador do processo de importação em segundo plano, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ProcessID` | `int64` | Identificador numérico do processo criado para acompanhar o andamento depois. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
updateExisting := true
res, _, err := client.Contacts.Import(ctx, brevo.ImportContactsParams{
	ListIDs:                []int64{10},
	UpdateExistingContacts: &updateExisting,
	NotifyURL:              "https://app.example.com/webhook",
	JSONBody: []brevo.ImportContactsParamsJSONBodyItem{
		{Email: "ana@example.com", Attributes: map[string]any{"FIRSTNAME": "Ana"}},
	},
})
if err != nil {
	return err
}
fmt.Println(res.ProcessID)
```

### Contacts.List

Lista os contatos cadastrados na conta da Brevo, com opções de filtro por data, lista, segmento ou identificadores.

**Quando usar:** Útil quando a aplicação controla a própria paginação ou precisa buscar apenas um recorte recente de contatos alterados.

**Rota da API:** `GET /contacts`

```go
func (s *ContactsService) List(ctx context.Context, opts *ContactsListOptions) (ContactList, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de contatos retornados por página. |
| `opts.Offset` | `*int64` | Não | Quantidade inicial de contatos a pular na paginação. |
| `opts.ModifiedSince` | `string` | Não | Retorna apenas contatos modificados a partir da data e hora informadas. |
| `opts.CreatedSince` | `string` | Não | Retorna apenas contatos criados a partir da data e hora informadas. |
| `opts.Sort` | `string` | Não | Direção da ordenação dos contatos retornados. |
| `opts.IDs` | `[]string` | Não | Lista de identificadores numéricos de contatos específicos para buscar. |
| `opts.SegmentID` | `*int64` | Não | Identificador numérico de um segmento salvo na Brevo para filtrar os contatos. |
| `opts.ListIDs` | `[]string` | Não | Identificadores numéricos das listas cujos contatos devem ser retornados. |
| `opts.Filter` | `string` | Não | Expressão de filtro usada pela Brevo para restringir os contatos retornados. |

**Retorno:** `(ContactList, *Response, error)`. Devolve a página de contatos encontrados com o total correspondente, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Contacts` | `[]ContactListContactItem` | Lista de contatos retornados pela consulta. |
| `Count` | `int64` | Quantidade total de contatos encontrados. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
limit := int64(25)
offset := int64(0)
res, _, err := client.Contacts.List(ctx, &brevo.ContactsListOptions{
	Limit:  &limit,
	Offset: &offset,
	Sort:   "desc",
})
if err != nil {
	return err
}
fmt.Println(res.Count, len(res.Contacts))
```

### Contacts.ListAttributes

Lista todos os atributos de contato configurados na conta da Brevo, com suas categorias e tipos.

**Quando usar:** Facilita descobrir quais atributos personalizados já existem na conta antes de mapear colunas ou criar campos novos.

**Rota da API:** `GET /contacts/attributes`

```go
func (s *ContactsService) ListAttributes(ctx context.Context) (ContactsListAttributesResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |

**Retorno:** `(ContactsListAttributesResult, *Response, error)`. Devolve a lista de atributos disponíveis na conta, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Attributes` | `[]ContactsListAttributesResultAttributeItem` | Lista de atributos de contato disponíveis na conta. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Contacts.ListAttributes(ctx)
if err != nil {
	return err
}
fmt.Println(res)
```

### Contacts.ListContactsInList

Lista os contatos que pertencem a uma lista específica da Brevo.

**Quando usar:** Apropriado para conferir quem faz parte de uma lista específica ou sincronizar apenas o público de uma campanha.

**Rota da API:** `GET /contacts/lists/{listId}/contacts`

```go
func (s *ContactsService) ListContactsInList(ctx context.Context, listID int64, opts *ContactsListContactsInListOptions) (ContactList, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `listID` | `int64` | Sim | Identificador numérico da lista cujos contatos serão consultados. |
| `opts.ModifiedSince` | `string` | Não | Retorna apenas contatos modificados a partir da data e hora informadas. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de contatos retornados por página. |
| `opts.Offset` | `*int64` | Não | Quantidade inicial de contatos a pular na paginação. |
| `opts.Sort` | `string` | Não | Direção da ordenação dos contatos retornados. |

**Retorno:** `(ContactList, *Response, error)`. Devolve a lista de contatos encontrados naquela lista, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Contacts` | `[]ContactListContactItem` | Lista de contatos retornados pela consulta. |
| `Count` | `int64` | Quantidade total de contatos encontrados. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
limit := int64(50)
res, _, err := client.Contacts.ListContactsInList(ctx, 10, &brevo.ContactsListContactsInListOptions{
	Limit: &limit,
	Sort:  "desc",
})
if err != nil {
	return err
}
fmt.Println(res.Count, len(res.Contacts))
```

### Contacts.ListFolderLists

Lista todas as listas de contatos armazenadas dentro de uma pasta específica.

**Quando usar:** Ajuda a navegar pela hierarquia da conta exibindo apenas as listas que pertencem a uma pasta selecionada.

**Rota da API:** `GET /contacts/folders/{folderId}/lists`

```go
func (s *ContactsService) ListFolderLists(ctx context.Context, folderID int64, opts *ContactsListFolderListsOptions) (ContactsListFolderListsResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `folderID` | `int64` | Sim | Identificador numérico da pasta cujas listas serão consultadas. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de listas retornadas por página. |
| `opts.Offset` | `*int64` | Não | Quantidade inicial de listas a pular na paginação. |
| `opts.Sort` | `string` | Não | Direção da ordenação das listas retornadas. |

**Retorno:** `(ContactsListFolderListsResult, *Response, error)`. Devolve as listas pertencentes à pasta informada, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Count` | `int64` | Quantidade total de listas encontradas dentro da pasta. |
| `Lists` | `[]Folder` | Lista com os dados das listas pertencentes à pasta. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
limit := int64(20)
res, _, err := client.Contacts.ListFolderLists(ctx, 3, &brevo.ContactsListFolderListsOptions{
	Limit: &limit,
})
if err != nil {
	return err
}
fmt.Println(res)
```

### Contacts.ListFolders

Lista todas as pastas de contatos criadas na conta da Brevo.

**Quando usar:** Usado para preencher menus de organização e localizar o identificador da pasta onde novas listas devem ser criadas.

**Rota da API:** `GET /contacts/folders`

```go
func (s *ContactsService) ListFolders(ctx context.Context, opts *ContactsListFoldersOptions) (ContactsListFoldersResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de pastas retornadas por página. |
| `opts.Offset` | `*int64` | Não | Quantidade inicial de pastas a pular na paginação. |
| `opts.Sort` | `string` | Não | Direção da ordenação das pastas retornadas. |

**Retorno:** `(ContactsListFoldersResult, *Response, error)`. Devolve a lista de pastas da conta, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Count` | `int64` | Quantidade total de pastas disponíveis na conta. |
| `Folders` | `[]FolderItem` | Lista com os detalhes de cada pasta encontrada. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
limit := int64(20)
res, _, err := client.Contacts.ListFolders(ctx, &brevo.ContactsListFoldersOptions{
	Limit: &limit,
})
if err != nil {
	return err
}
fmt.Println(res)
```

### Contacts.ListLists

Lista todas as listas de contatos existentes na conta da Brevo.

**Quando usar:** Serve para listar todas as listas disponíveis na conta ao configurar integrações de formulários ou regras de segmentação.

**Rota da API:** `GET /contacts/lists`

```go
func (s *ContactsService) ListLists(ctx context.Context, opts *ContactsListListsOptions) (ContactsListListsResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de listas retornadas por página. |
| `opts.Offset` | `*int64` | Não | Quantidade inicial de listas a pular na paginação. |
| `opts.Sort` | `string` | Não | Direção da ordenação das listas retornadas. |

**Retorno:** `(ContactsListListsResult, *Response, error)`. Devolve a coleção de listas de contatos da conta, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Count` | `int64` | Quantidade total de listas existentes na conta. |
| `Lists` | `[]ContactsListListsResultListItem` | Relação das listas de contatos disponíveis na conta. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
limit := int64(20)
res, _, err := client.Contacts.ListLists(ctx, &brevo.ContactsListListsOptions{
	Limit: &limit,
})
if err != nil {
	return err
}
fmt.Println(res)
```

### Contacts.ListSegments

Lista todos os segmentos de contatos salvos na conta da Brevo.

**Quando usar:** Indicado para consultar os segmentos dinâmicos prontos na conta e reutilizá-los em filtros de exportação ou relatórios.

**Rota da API:** `GET /contacts/segments`

```go
func (s *ContactsService) ListSegments(ctx context.Context, opts *ContactsListSegmentsOptions) (ContactsListSegmentsResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de segmentos retornados por página. |
| `opts.Offset` | `*int64` | Não | Quantidade inicial de segmentos a pular na paginação. |
| `opts.Sort` | `string` | Não | Direção da ordenação dos segmentos retornados. |

**Retorno:** `(ContactsListSegmentsResult, *Response, error)`. Devolve a lista de segmentos configurados na conta, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Count` | `int64` | Quantidade total de segmentos disponíveis na conta. |
| `Segments` | `[]ContactsListSegmentsResultSegmentItem` | Lista dos segmentos de contatos encontrados na conta. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
limit := int64(20)
res, _, err := client.Contacts.ListSegments(ctx, &brevo.ContactsListSegmentsOptions{
	Limit: &limit,
})
if err != nil {
	return err
}
fmt.Println(res)
```

### Contacts.RemoveContactsFromList

Remove contatos específicos, ou todos os contatos, de uma lista sem apagar o cadastro principal deles da conta.

**Quando usar:** Empregado quando clientes saem de uma etapa ou campanha específica, mas precisam continuar cadastrados na base geral.

**Rota da API:** `POST /contacts/lists/{listId}/contacts/remove`

```go
func (s *ContactsService) RemoveContactsFromList(ctx context.Context, listID int64, req ContactsRemoveContactsFromListParams) (ContactListChangeResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `listID` | `int64` | Sim | Identificador numérico da lista da qual os contatos serão retirados. |
| `req.Emails` | `[]string` | Não | Lista de endereços de e-mail dos contatos que serão retirados da lista. |
| `req.IDs` | `[]int64` | Não | Lista de identificadores numéricos internos da Brevo dos contatos que serão retirados da lista. |
| `req.All` | `*bool` | Não | Quando verdadeiro, remove todos os contatos pertencentes à lista informada. |
| `req.ExtIDs` | `[]string` | Não | Lista de identificadores externos dos contatos que serão retirados da lista. |

**Retorno:** `(ContactListChangeResult, *Response, error)`. Devolve o resumo dos contatos removidos com sucesso e das eventuais falhas, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Contacts` | `ContactListChangeResultContacts` | Detalhes dos contatos processados com sucesso, falhas ou processo assíncrono gerado. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Contacts.RemoveContactsFromList(ctx, 10, brevo.ContactsRemoveContactsFromListParams{
	Emails: []string{"ana@example.com"},
})
if err != nil {
	return err
}
fmt.Println(res)
```

### Contacts.Update

Atualiza atributos, listas, preferências de descadastro ou mesclagem de um contato já existente na Brevo.

**Quando usar:** Acionado sempre que um usuário altera dados cadastrais, muda de plano ou pede descadastro em sua área logada.

**Rota da API:** `PUT /contacts/{identifier}`

```go
func (s *ContactsService) Update(ctx context.Context, id ContactIdentifier, req UpdateContactParams, opts *ContactsUpdateOptions) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id.Value` | `string` | Não | Valor do identificador do contato que será atualizado. |
| `id.Type` | `ContactIdentifierType` | Não | Tipo de identificador usado para localizar o contato a ser atualizado. |
| `req.Attributes` | `map[string]json.RawMessage` | Não | Mapa com os atributos personalizados e novos valores a gravar no contato. |
| `req.EmailBlacklisted` | `*bool` | Não | Quando verdadeiro, marca o contato como descadastrado para campanhas de e-mail; quando falso, libera o recebimento. |
| `req.ExtID` | `string` | Não | Novo identificador externo do contato no seu sistema. |
| `req.ListIDs` | `[]int64` | Não | Identificadores numéricos das listas às quais o contato será vinculado. |
| `req.SMSBlacklisted` | `*bool` | Não | Quando verdadeiro, marca o contato como descadastrado para campanhas de SMS; quando falso, libera o recebimento. |
| `req.SMTPBlacklistSender` | `[]string` | Não | Lista de remetentes transacionais que não podem enviar e-mails para este contato. |
| `req.UnlinkListIDs` | `[]int64` | Não | Identificadores numéricos das listas das quais o contato será removido. |
| `req.ForceMerge` | `*bool` | Não | Quando verdadeiro, mescla o contato com outro cadastro existente caso passem a compartilhar um mesmo identificador. |
| `opts.IdentifierType` | `string` | Não | Parâmetro opcional de consulta que informa explicitamente qual tipo de identificador foi enviado. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a atualização do contato e um eventual erro.

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
emailBlacklisted := false
resp, err := client.Contacts.Update(ctx, brevo.ContactEmail("ana@example.com"), brevo.UpdateContactParams{
	EmailBlacklisted: &emailBlacklisted,
	ListIDs:          []int64{10},
	Attributes: map[string]json.RawMessage{
		"FIRSTNAME": json.RawMessage(`"Ana Paula"`),
	},
}, nil)
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Contacts.UpdateAttribute

Atualiza a definição de um atributo de contato existente, como fórmula, opções de categoria ou opções de múltipla escolha.

**Quando usar:** Necessário ao incluir novas opções em um atributo de categoria ou ajustar a expressão de um campo calculado.

**Rota da API:** `PUT /contacts/attributes/{attributeCategory}/{attributeName}`

```go
func (s *ContactsService) UpdateAttribute(ctx context.Context, attributeCategory string, attributeName string, req ContactsUpdateAttributeParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `attributeCategory` | `string` | Sim | Categoria do atributo que será alterado (como normal, category, calculated ou global). |
| `attributeName` | `string` | Sim | Nome exato do atributo de contato que será atualizado. |
| `req.Enumeration.Label` | `string` | Sim | Novo rótulo exibido para cada opção permitida de um atributo da categoria "category". |
| `req.Enumeration.Value` | `int64` | Sim | Valor numérico associado a cada opção de um atributo da categoria "category". |
| `req.MultiCategoryOptions` | `[]string` | Não | Lista atualizada de opções válidas para um atributo de múltipla escolha. |
| `req.Value` | `string` | Não | Nova fórmula ou valor fixo para atributos das categorias "calculated" ou "global". |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a atualização do atributo e um eventual erro.

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
resp, err := client.Contacts.UpdateAttribute(ctx, "category", "PLANO", brevo.ContactsUpdateAttributeParams{
	Enumeration: []brevo.ContactsUpdateAttributeParamsEnumerationItem{
		{Value: 1, Label: "Inicial"},
		{Value: 2, Label: "Pro"},
	},
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Contacts.UpdateBatch

Atualiza vários contatos de uma só vez em uma única requisição em lote, alterando atributos, listas e preferências de envio.

**Quando usar:** Preferível a múltiplas chamadas individuais quando uma rotina sincroniza dezenas de contatos alterados de uma só vez.

**Rota da API:** `POST /contacts/batch`

```go
func (s *ContactsService) UpdateBatch(ctx context.Context, req BatchUpdateContactsParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Contacts.Attributes` | `map[string]any` | Não | Mapa com os atributos personalizados atualizados de cada contato do lote. |
| `req.Contacts.Email` | `string` | Não | Endereço de e-mail usado para localizar ou atualizar cada contato do lote. |
| `req.Contacts.EmailBlacklisted` | `*bool` | Não | Define se cada contato do lote fica descadastrado para campanhas de e-mail. |
| `req.Contacts.ExtID` | `string` | Não | Identificador externo usado para localizar ou atualizar cada contato do lote. |
| `req.Contacts.ID` | `*int64` | Não | Identificador numérico interno da Brevo de cada contato do lote. |
| `req.Contacts.ListIDs` | `[]int64` | Não | Identificadores numéricos das listas às quais cada contato do lote será adicionado. |
| `req.Contacts.SMS` | `string` | Não | Número de telefone SMS usado para localizar ou atualizar cada contato do lote. |
| `req.Contacts.SMSBlacklisted` | `*bool` | Não | Define se cada contato do lote fica descadastrado para campanhas de SMS. |
| `req.Contacts.SMTPBlacklistSender` | `[]string` | Não | Lista de remetentes transacionais proibidos para cada contato do lote. |
| `req.Contacts.UnlinkListIDs` | `[]int64` | Não | Identificadores numéricos das listas das quais cada contato do lote será removido. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando o recebimento da atualização em lote e um eventual erro.

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
resp, err := client.Contacts.UpdateBatch(ctx, brevo.BatchUpdateContactsParams{
	Contacts: []brevo.BatchUpdateContactsParamsContactItem{
		{
			Email:      "ana@example.com",
			Attributes: map[string]any{"FIRSTNAME": "Ana"},
		},
		{
			Email:      "carlos@example.com",
			Attributes: map[string]any{"FIRSTNAME": "Carlos"},
		},
	},
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Contacts.UpdateFolder

Renomeia uma pasta de contatos existente na Brevo.

**Quando usar:** Útil para renomear uma pasta existente quando a taxonomia de campanhas ou equipes muda ao longo do tempo.

**Rota da API:** `PUT /contacts/folders/{folderId}`

```go
func (s *ContactsService) UpdateFolder(ctx context.Context, folderID int64, req CreateUpdateFolderParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `folderID` | `int64` | Sim | Identificador numérico da pasta que será renomeada. |
| `req.Name` | `string` | Não | Novo nome atribuído à pasta de contatos. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a atualização da pasta e um eventual erro.

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
resp, err := client.Contacts.UpdateFolder(ctx, 3, brevo.CreateUpdateFolderParams{
	Name: "Campanhas Ativas 2026",
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Contacts.UpdateList

Atualiza o nome de uma lista de contatos ou a move para outra pasta.

**Quando usar:** Reorganizar a base de contatos renomeando uma lista ou transferindo o grupo para outra pasta de campanhas.

**Rota da API:** `PUT /contacts/lists/{listId}`

```go
func (s *ContactsService) UpdateList(ctx context.Context, listID int64, req ContactsUpdateListParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `listID` | `int64` | Sim | Identificador numérico da lista de contatos que será alterada. |
| `req.FolderID` | `*int64` | Não | Identificador numérico da pasta de destino para onde a lista será movida. |
| `req.Name` | `string` | Não | Novo nome atribuído à lista de contatos. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a atualização da lista e um eventual erro.

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
resp, err := client.Contacts.UpdateList(ctx, 42, brevo.ContactsUpdateListParams{
	Name: "Clientes ativos",
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

