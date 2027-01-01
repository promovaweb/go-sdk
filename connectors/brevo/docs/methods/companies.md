# Companies (Brevo SDK para Go)

Cria, consulta, atualiza, vincula e remove empresas no CRM da Brevo.

### Companies.Create

Cadastra uma nova empresa no CRM da Brevo com nome, atributos personalizados e vínculos opcionais com contatos e negócios.

**Quando usar:** Acionado ao registrar uma nova conta corporativa no CRM assim que um lead B2B é qualificado no sistema.

**Rota da API:** `POST /companies`

```go
func (s *CompaniesService) Create(ctx context.Context, req CreateCompanyParams) (StringIDResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Attributes` | `map[string]any` | Não | Mapa com os atributos personalizados da empresa no CRM (como domínio, setor ou responsável). |
| `req.CountryCode` | `*int64` | Não | Código telefônico numérico do país associado à empresa. |
| `req.LinkedContactsIDs` | `[]int64` | Não | Lista de identificadores numéricos de contatos já existentes que serão vinculados à empresa criada. |
| `req.LinkedDealsIDs` | `[]string` | Não | Lista de identificadores de negócios (deals) já existentes que serão vinculados à empresa criada. |
| `req.Name` | `string` | Sim | Nome da empresa que será cadastrada no CRM. |

**Retorno:** `(StringIDResult, *Response, error)`. Retorna o identificador da empresa criada em StringIDResult, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único em formato de texto do recurso criado ou referenciado. |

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
res, _, err := client.Companies.Create(ctx, brevo.CreateCompanyParams{
	Name: "Acme Exemplo",
	Attributes: map[string]any{
		"domain": "acme.example.com",
	},
	LinkedContactsIDs: []int64{101},
})
if err != nil {
	return err
}
fmt.Println(res.ID)
```

### Companies.CreateAttribute

Cria um novo atributo personalizado no CRM para empresas ou negócios (deals), definindo tipo de dado, rótulo e opções quando aplicável.

**Quando usar:** Necessário quando o time comercial passa a acompanhar uma informação própria em empresas ou negócios que não existe por padrão.

**Rota da API:** `POST /crm/attributes`

```go
func (s *CompaniesService) CreateAttribute(ctx context.Context, req CompaniesCreateAttributeParams) (StringIDResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.AttributeType` | `string` | Sim | Tipo do campo personalizado no CRM: text, user, number, single-select, date, boolean ou multi-choice. |
| `req.Description` | `string` | Não | Texto explicativo opcional sobre o que deve ser preenchido neste atributo. |
| `req.Label` | `string` | Sim | Rótulo visível do atributo no CRM, único dentro do tipo de objeto e com até 50 caracteres. |
| `req.ObjectType` | `string` | Sim | Tipo de registro do CRM ao qual o atributo pertence: companies (empresas) ou deals (negócios). |
| `req.OptionsLabels` | `[]string` | Não | Lista de opções selecionáveis usadas quando o atributo for do tipo single-select ou multi-choice. |

**Retorno:** `(StringIDResult, *Response, error)`. Retorna o identificador do atributo criado em StringIDResult, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único em formato de texto do recurso criado ou referenciado. |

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
res, _, err := client.Companies.CreateAttribute(ctx, brevo.CompaniesCreateAttributeParams{
	AttributeType: "single-select",
	Label:         "Segmento",
	ObjectType:    "companies",
	OptionsLabels: []string{"SaaS", "Varejo"},
})
if err != nil {
	return err
}
fmt.Println(res.ID)
```

### Companies.Delete

Exclui permanentemente uma empresa do CRM pelo identificador. Esta ação não pode ser desfeita e nunca é repetida automaticamente em caso de falha.

**Quando usar:** Empregado na limpeza de cadastros duplicados ou empresas de teste que não devem permanecer no CRM.

**Rota da API:** `DELETE /companies/{id}`

```go
func (s *CompaniesService) Delete(ctx context.Context, id string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador da empresa no CRM que será excluída permanentemente. |

**Retorno:** `(*Response, error)`. Retorna a resposta HTTP da exclusão e um eventual erro.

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
resp, err := client.Companies.Delete(ctx, "comp-1001")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Companies.DeleteAttribute

Exclui permanentemente um atributo personalizado de empresas ou negócios no CRM e remove seus dados associados. Esta ação não pode ser desfeita e nunca é repetida automaticamente.

**Quando usar:** Serve para remover um campo personalizado obsoleto do CRM depois que seus dados já foram migrados ou descartados.

**Rota da API:** `DELETE /crm/attributes/{id}`

```go
func (s *CompaniesService) DeleteAttribute(ctx context.Context, id string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador do atributo personalizado do CRM que será excluído permanentemente. |

**Retorno:** `(*Response, error)`. Retorna a resposta HTTP da exclusão e um eventual erro.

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
resp, err := client.Companies.DeleteAttribute(ctx, "attr-2001")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Companies.Get

Consulta todos os detalhes de uma empresa específica no CRM, incluindo atributos, contatos vinculados e negócios vinculados.

**Quando usar:** Útil para carregar a ficha completa de uma empresa, incluindo contatos e negócios associados, ao abrir a tela de detalhes.

**Rota da API:** `GET /companies/{id}`

```go
func (s *CompaniesService) Get(ctx context.Context, id string) (Company, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador da empresa no CRM que será consultada. |

**Retorno:** `(Company, *Response, error)`. Retorna os dados completos da empresa em Company, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Attributes` | `map[string]any` | Mapa com os atributos personalizados e valores cadastrados para a empresa. |
| `ID` | `string` | Identificador único da empresa no CRM. |
| `LinkedContactsIDs` | `[]int64` | Lista de identificadores numéricos dos contatos vinculados a esta empresa. |
| `LinkedDealsIDs` | `[]string` | Lista de identificadores dos negócios vinculados a esta empresa. |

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
company, _, err := client.Companies.Get(ctx, "comp-1001")
if err != nil {
	return err
}
fmt.Println(company.ID, company.LinkedContactsIDs)
```

### Companies.Import

Envia um arquivo CSV para importar empresas em lote no CRM (criando novas e atualizando existentes) de forma assíncrona.

**Quando usar:** Indicado na migração inicial de carteira B2B ou em atualizações periódicas vindas de planilhas de vendas.

**Rota da API:** `POST /companies/import`

```go
func (s *CompaniesService) Import(ctx context.Context, file UploadFile, mapping map[string]any) (ProcessIDResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `file.Filename` | `string` | Não | Nome do arquivo informado no cabeçalho Content-Disposition do envio multipart, sem caracteres de controle. |
| `file.ContentType` | `string` | Não | Tipo MIME opcional do arquivo enviado (se omitido, o SDK usa application/octet-stream). |
| `file.Body` | `io.Reader` | Não | Leitor (io.Reader) com o conteúdo do arquivo CSV transmitido na requisição multipart; se implementar io.Closer, cabe a quem chamou fechá-lo. |
| `mapping` | `map[string]any` | Sim | Mapa opcional que relaciona as colunas do arquivo CSV aos atributos das empresas no CRM. |

**Retorno:** `(ProcessIDResult, *Response, error)`. Retorna o identificador do processo assíncrono em ProcessIDResult, a resposta HTTP e um eventual erro.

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
file := brevo.UploadFile{
	Filename:    "empresas.csv",
	ContentType: "text/csv",
	Body:        strings.NewReader("name,domain\nAcme Exemplo,acme.example.com\n"),
}
res, _, err := client.Companies.Import(ctx, file, map[string]any{
	"name":   "name",
	"domain": "domain",
})
if err != nil {
	return err
}
fmt.Println(res.ProcessID)
```

### Companies.LinkUnlink

Vincula e desvincula contatos e negócios (deals) de uma empresa específica no CRM em uma única chamada.

**Quando usar:** Facilita associar ou desassociar contatos e negócios de uma empresa sem precisar reenviar os demais atributos dela.

**Rota da API:** `PATCH /companies/link-unlink/{id}`

```go
func (s *CompaniesService) LinkUnlink(ctx context.Context, id string, req CompaniesLinkUnlinkParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador da empresa no CRM cujos vínculos serão alterados. |
| `req.LinkContactIDs` | `[]int64` | Não | Lista de identificadores numéricos de contatos que devem ser vinculados a esta empresa. |
| `req.LinkDealsIDs` | `[]string` | Não | Lista de identificadores de negócios (deals) que devem ser vinculados a esta empresa. |
| `req.UnlinkContactIDs` | `[]int64` | Não | Lista de identificadores numéricos de contatos que devem ser desvinculados desta empresa. |
| `req.UnlinkDealsIDs` | `[]string` | Não | Lista de identificadores de negócios (deals) que devem ser desvinculados desta empresa. |

**Retorno:** `(*Response, error)`. Retorna a resposta HTTP da atualização de vínculos e um eventual erro.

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
resp, err := client.Companies.LinkUnlink(ctx, "comp-1001", brevo.CompaniesLinkUnlinkParams{
	LinkContactIDs:   []int64{101},
	UnlinkContactIDs: []int64{102},
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Companies.List

Lista as empresas cadastradas no CRM de forma paginada, com opções de filtro por nome, vínculos, data de criação e ordenação.

**Quando usar:** Apropriado para alimentar buscas, tabelas paginadas ou sincronizações incrementais de empresas modificadas recentemente.

**Rota da API:** `GET /companies`

```go
func (s *CompaniesService) List(ctx context.Context, opts *CompaniesListOptions) (CompaniesListResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.FiltersAttributesName` | `string` | Não | Texto usado para filtrar empresas pelo atributo de nome. |
| `opts.LinkedContactsIDs` | `*int64` | Não | Identificador numérico de contato para retornar apenas empresas vinculadas a ele. |
| `opts.LinkedDealsIDs` | `string` | Não | Identificador de negócio (deal) para retornar apenas empresas vinculadas a ele. |
| `opts.ModifiedSince` | `string` | Não | Retorna apenas empresas modificadas a partir da data informada. |
| `opts.CreatedSince` | `string` | Não | Data e hora UTC no formato YYYY-MM-DDTHH:mm:ss.SSSZ para retornar apenas empresas criadas após esse momento. |
| `opts.Page` | `*int64` | Não | Índice numérico da página de resultados que será consultada. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de empresas retornadas por página. |
| `opts.Sort` | `string` | Não | Direção da ordenação dos resultados (crescente ou decrescente). |
| `opts.SortBy` | `string` | Não | Nome do campo usado para definir a ordenação das empresas listadas. |

**Retorno:** `(CompaniesListResult, *Response, error)`. Retorna a lista paginada de empresas em CompaniesListResult, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]Company` | Lista de empresas retornadas pela consulta. |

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
page := int64(1)
limit := int64(20)
res, _, err := client.Companies.List(ctx, &brevo.CompaniesListOptions{
	Page:  &page,
	Limit: &limit,
	Sort:  "desc",
})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Companies.ListAttributes

Lista todos os atributos disponíveis para empresas no CRM da Brevo, incluindo campos padrão do sistema e campos personalizados.

**Quando usar:** Ajuda a mapear dinamicamente os campos aceitos pelo CRM antes de montar integrações ou telas de importação.

**Rota da API:** `GET /crm/attributes/companies`

```go
func (s *CompaniesService) ListAttributes(ctx context.Context) ([]CRMAttribute, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |

**Retorno:** `([]CRMAttribute, *Response, error)`. Retorna a lista de definições de atributos em []CRMAttribute, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `InternalName` | `string` | Nome interno do atributo usado nas chamadas de API. |
| `AttributeTypeName` | `string` | Tipo de dado aceito pelo atributo no CRM. |
| `Label` | `string` | Rótulo legível exibido para o atributo na interface do CRM. |
| `AttributeOptions` | `[]KeyValue` | Opções disponíveis quando o atributo é de seleção única ou múltipla escolha. |
| `IsRequired` | `bool` | Indica se o preenchimento deste atributo é obrigatório. |
| `IsValueReadonly` | `bool` | Indica se o valor deste atributo é somente leitura. |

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
attrs, _, err := client.Companies.ListAttributes(ctx)
if err != nil {
	return err
}
fmt.Println(len(attrs))
```

### Companies.Update

Atualiza o nome, os atributos ou os vínculos de contatos e negócios de uma empresa existente no CRM.

**Quando usar:** Usado ao sincronizar mudanças cadastrais de um cliente corporativo vindas do ERP ou do portal administrativo.

**Rota da API:** `PATCH /companies/{id}`

```go
func (s *CompaniesService) Update(ctx context.Context, id string, req UpdateCompanyParams) (Company, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador da empresa no CRM que será atualizada. |
| `req.Attributes` | `map[string]any` | Não | Mapa com os atributos personalizados da empresa que serão atualizados. |
| `req.CountryCode` | `*int64` | Não | Código telefônico numérico atualizado do país da empresa. |
| `req.LinkedContactsIDs` | `[]int64` | Não | Lista de identificadores numéricos de contatos vinculados à empresa. |
| `req.LinkedDealsIDs` | `[]string` | Não | Lista de identificadores de negócios (deals) vinculados à empresa. |
| `req.Name` | `string` | Não | Nome atualizado da empresa no CRM. |

**Retorno:** `(Company, *Response, error)`. Retorna os dados atualizados da empresa em Company, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Attributes` | `map[string]any` | Mapa com os atributos personalizados e valores cadastrados para a empresa. |
| `ID` | `string` | Identificador único da empresa no CRM. |
| `LinkedContactsIDs` | `[]int64` | Lista de identificadores numéricos dos contatos vinculados a esta empresa. |
| `LinkedDealsIDs` | `[]string` | Lista de identificadores dos negócios vinculados a esta empresa. |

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
company, _, err := client.Companies.Update(ctx, "comp-1001", brevo.UpdateCompanyParams{
	Name: "Acme Exemplo LTDA",
	Attributes: map[string]any{
		"domain": "acme.example.com",
	},
})
if err != nil {
	return err
}
fmt.Println(company.ID)
```

### Companies.UpdateAttribute

Atualiza o rótulo ou as opções selecionáveis de um atributo personalizado existente no CRM.

**Quando usar:** Cabe quando um campo personalizado precisa mudar de rótulo ou receber novas opções selecionáveis sem perder o histórico.

**Rota da API:** `PATCH /crm/attributes/{id}`

```go
func (s *CompaniesService) UpdateAttribute(ctx context.Context, id string, req CompaniesUpdateAttributeParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador do atributo personalizado do CRM que será atualizado. |
| `req.Label` | `string` | Não | Novo rótulo visível exibido para este atributo no CRM. |
| `req.OptionsLabels.Key` | `string` | Não | Identificador interno da opção dentro de um atributo de seleção. |
| `req.OptionsLabels.Value` | `string` | Não | Texto visível exibido ao usuário para esta opção de seleção. |
| `req.ObjectType` | `string` | Não | Tipo de objeto ao qual o atributo pertence (companies ou deals); não pode ser trocado após a criação. |

**Retorno:** `(*Response, error)`. Retorna a resposta HTTP da atualização e um eventual erro.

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
resp, err := client.Companies.UpdateAttribute(ctx, "attr-2001", brevo.CompaniesUpdateAttributeParams{
	Label:      "Vertical de Mercado",
	ObjectType: "companies",
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

