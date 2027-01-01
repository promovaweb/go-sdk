# HelpCenter (Chatwoot SDK para Go)

Gerencia portais, categorias e artigos da Central de Ajuda do Chatwoot.

### HelpCenter.CreateArticle

Cria um novo artigo em um portal da Central de Ajuda da conta. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Para publicar automaticamente documentação versionada em Markdown ou CMS diretamente em um portal da Central de Ajuda.

**Rota da API:** `POST /api/v1/accounts/{account_id}/portals/{portal_slug}/articles`

```go
func (s *HelpCenterService) CreateArticle(ctx context.Context, accountID int64, portalSlug string, in ArticleCreate) (Article, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `portalSlug` | `string` | Sim | Identificador de URL do portal da Central de Ajuda onde o artigo será criado. |
| `in.Title` | `string` | Sim | Título principal exibido no artigo. |
| `in.Slug` | `string` | Sim | Trecho de endereço amigável usado na URL do artigo. |
| `in.Content` | `string` | Sim | Corpo completo do texto do artigo. |
| `in.Description` | `*string` | Não | Resumo curto opcional do conteúdo do artigo. |
| `in.Locale` | `*string` | Não | Código de idioma opcional do artigo (por exemplo, en ou pt_BR). |
| `in.CategoryID` | `*int64` | Não | Identificador numérico opcional da categoria onde o artigo será organizado. |
| `in.AssociatedArticleID` | `*int64` | Não | Identificador numérico opcional de um artigo equivalente em outro idioma para vincular traduções. |
| `in.AuthorID` | `*int64` | Não | Identificador numérico opcional do agente definido como autor do artigo. |
| `in.Status` | `any` | Não | Estado inicial de publicação do artigo (pode ser 0 para rascunho, 1 para publicado ou o texto correspondente). |
| `in.Position` | `*int` | Não | Número inteiro opcional que define a ordem de exibição do artigo na listagem. |
| `in.Meta` | `map[string]any` | Não | Mapa opcional de metadados de SEO do artigo. |

**Retorno:** `(Article, *Response, error)`. Devolve o artigo criado com seu identificador e metadados, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o artigo na Central de Ajuda. |
| `AccountID` | `int64` | Identificador da conta proprietária do artigo. |
| `Title` | `string` | Título principal exibido no topo do artigo. |
| `Slug` | `string` | Trecho amigável usado no endereço web (URL) do artigo. |
| `Content` | `string` | Corpo completo do artigo exibido ao leitor na Central de Ajuda. |
| `Description` | `string` | Resumo curto do assunto tratado no artigo. |
| `Status` | `string` | Estado de publicação do artigo (por exemplo, "draft" para rascunho ou "published" para publicado). |
| `Position` | `int` | Número usado para definir a ordem em que o artigo aparece na listagem. |
| `CategoryID` | `int64` | Identificador da categoria em que o artigo está organizado. |
| `FolderID` | `*int64` | Identificador da pasta que contém o artigo, quando houver organização por pastas. |
| `PortalID` | `int64` | Identificador do portal da Central de Ajuda ao qual o artigo pertence. |
| `AssociatedArticleID` | `*int64` | Identificador que liga este artigo a versões traduzidas ou relacionadas em outros idiomas. |
| `AuthorID` | `int64` | Identificador do agente registrado como autor do artigo. |
| `Views` | `int64` | Quantidade total de visualizações registradas para o artigo. |
| `Meta` | `json.RawMessage` | Objeto JSON bruto com metadados adicionais, como informações de SEO do artigo. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
locale := "pt_BR"
article, _, err := client.HelpCenter.CreateArticle(ctx, 1, "ajuda", chatwoot.ArticleCreate{
	Title:   "Como redefinir sua senha",
	Slug:    "como-redefinir-sua-senha",
	Content: "Acesse a tela de login e clique em Esqueci minha senha.",
	Locale:  &locale,
})
if err != nil {
	return err
}
_ = article
```

### HelpCenter.CreateCategory

Cria uma nova categoria para organizar artigos em um portal da Central de Ajuda. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Ao estruturar as seções temáticas de um portal novo antes de importar os artigos de suporte.

**Rota da API:** `POST /api/v1/accounts/{account_id}/portals/{portal_slug}/categories`

```go
func (s *HelpCenterService) CreateCategory(ctx context.Context, accountID int64, portalSlug string, in CategoryCreate) (Category, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `portalSlug` | `string` | Sim | Identificador de URL do portal da Central de Ajuda onde a categoria será criada. |
| `in.Name` | `string` | Sim | Nome visível da categoria no portal. |
| `in.Slug` | `string` | Sim | Trecho de endereço amigável usado na URL da categoria. |
| `in.Description` | `*string` | Não | Texto opcional explicando quais assuntos entram nessa categoria. |
| `in.Icon` | `*string` | Não | Emoji ou identificador de ícone opcional exibido junto à categoria. |
| `in.Locale` | `*string` | Não | Código de idioma opcional da categoria (por exemplo, en ou pt_BR). |
| `in.Position` | `*int` | Não | Número inteiro opcional que define a ordem de exibição da categoria. |
| `in.ParentCategoryID` | `*int64` | Não | Identificador numérico opcional de uma categoria superior quando esta categoria for uma subcategoria. |
| `in.AssociatedCategoryID` | `*int64` | Não | Identificador numérico opcional de uma categoria equivalente em outro idioma para vincular traduções. |

**Retorno:** `(Category, *Response, error)`. Devolve a categoria criada, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica a categoria. |
| `AccountID` | `int64` | Identificador da conta proprietária da categoria. |
| `Name` | `string` | Nome da categoria exibido aos leitores no portal. |
| `Slug` | `string` | Trecho amigável usado no endereço web (URL) da categoria. |
| `Description` | `string` | Texto explicando o tema coberto pelos artigos desta categoria. |
| `Icon` | `string` | Emoji ou identificador de ícone opcional exibido junto ao nome da categoria. |
| `Locale` | `string` | Código do idioma da categoria (por exemplo, "en" ou "pt_BR"). |
| `Position` | `int` | Número que define a ordem de exibição da categoria na listagem. |
| `PortalID` | `int64` | Identificador do portal da Central de Ajuda ao qual a categoria pertence. |
| `ParentCategoryID` | `*int64` | Identificador da categoria pai quando esta categoria está aninhada como subcategoria. |
| `AssociatedCategoryID` | `*int64` | Identificador que liga esta categoria às suas equivalentes traduzidas em outros idiomas. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
locale := "pt_BR"
category, _, err := client.HelpCenter.CreateCategory(ctx, 1, "ajuda", chatwoot.CategoryCreate{
	Name:   "Primeiros Passos",
	Slug:   "primeiros-passos",
	Locale: &locale,
})
if err != nil {
	return err
}
_ = category
```

### HelpCenter.CreatePortal

Cria um novo portal da Central de Ajuda na conta para publicar artigos e categorias de suporte. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** No setup de uma nova marca ou produto que precisa de sua própria Central de Ajuda com slug e domínio dedicados.

**Rota da API:** `POST /api/v1/accounts/{account_id}/portals`

```go
func (s *HelpCenterService) CreatePortal(ctx context.Context, accountID int64, in PortalCreate) (Portal, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `in.Name` | `string` | Sim | Nome de exibição do portal da Central de Ajuda. |
| `in.Slug` | `string` | Sim | Trecho de endereço amigável usado na URL do portal. |
| `in.Color` | `*string` | Não | Cor principal opcional do portal em código hexadecimal. |
| `in.CustomDomain` | `*string` | Não | Domínio próprio opcional usado para acessar o portal da Central de Ajuda. |
| `in.HeaderText` | `*string` | Não | Texto opcional exibido no cabeçalho do portal. |
| `in.HomepageLink` | `*string` | Não | Endereço opcional do site principal da empresa para o link de retorno no portal. |
| `in.PageTitle` | `*string` | Não | Título opcional exibido na aba do navegador para as páginas do portal. |
| `in.Archived` | `*bool` | Não | Quando verdadeiro, cria o portal já marcado como arquivado. |
| `in.Config` | `map[string]any` | Não | Mapa opcional com configurações de idiomas habilitados e exibição do portal. |

**Retorno:** `(Portal, *Response, error)`. Devolve o portal criado com suas configurações, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o portal. |
| `AccountID` | `int64` | Número identificador da conta dona deste portal. |
| `Name` | `string` | Nome de exibição do portal da Central de Ajuda. |
| `Slug` | `string` | Identificador curto usado na URL do portal. |
| `Archived` | `bool` | Indica se o portal foi arquivado e não está mais em uso ativo. |
| `Color` | `string` | Cor principal da identidade visual do portal em formato hexadecimal. |
| `CustomDomain` | `string` | Domínio próprio configurado para acessar a Central de Ajuda, quando houver. |
| `HeaderText` | `string` | Texto exibido no cabeçalho da página inicial do portal. |
| `HomepageLink` | `string` | Endereço do site principal da empresa exibido como link de retorno no portal. |
| `PageTitle` | `string` | Título HTML exibido na aba do navegador e nos mecanismos de busca. |
| `Logo` | `*PortalLogo` | Metadados do arquivo de logotipo exibido no portal, quando configurado. |
| `Inbox` | `*Inbox` | Dados da caixa de entrada vinculada ao portal, quando houver um chat integrado. |
| `Meta` | `*PortalMeta` | Contadores de artigos, categorias e idioma padrão do portal. |
| `Config` | `*PortalConfig` | Configurações de idiomas habilitados no portal. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
domain := "ajuda.example.com"
portal, _, err := client.HelpCenter.CreatePortal(ctx, 1, chatwoot.PortalCreate{
	Name:         "Central de Ajuda Exemplo",
	Slug:         "ajuda",
	CustomDomain: &domain,
})
if err != nil {
	return err
}
_ = portal
```

### HelpCenter.GetPortal

Busca os detalhes, configurações de idioma e contadores de um portal específico da Central de Ajuda pelo seu identificador de URL.

**Quando usar:** Para conferir os idiomas habilitados e os contadores de artigos de um portal específico antes de sincronizar conteúdo.

**Rota da API:** `GET /api/v1/accounts/{account_id}/portals/{portal_slug}`

```go
func (s *HelpCenterService) GetPortal(ctx context.Context, accountID int64, portalSlug string) (Portal, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `portalSlug` | `string` | Sim | Identificador de URL do portal da Central de Ajuda que você quer consultar. |

**Retorno:** `(Portal, *Response, error)`. Devolve os dados completos do portal encontrado, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o portal. |
| `AccountID` | `int64` | Número identificador da conta dona deste portal. |
| `Name` | `string` | Nome de exibição do portal da Central de Ajuda. |
| `Slug` | `string` | Identificador curto usado na URL do portal. |
| `Archived` | `bool` | Indica se o portal foi arquivado e não está mais em uso ativo. |
| `Color` | `string` | Cor principal da identidade visual do portal em formato hexadecimal. |
| `CustomDomain` | `string` | Domínio próprio configurado para acessar a Central de Ajuda, quando houver. |
| `HeaderText` | `string` | Texto exibido no cabeçalho da página inicial do portal. |
| `HomepageLink` | `string` | Endereço do site principal da empresa exibido como link de retorno no portal. |
| `PageTitle` | `string` | Título HTML exibido na aba do navegador e nos mecanismos de busca. |
| `Logo` | `*PortalLogo` | Metadados do arquivo de logotipo exibido no portal, quando configurado. |
| `Inbox` | `*Inbox` | Dados da caixa de entrada vinculada ao portal, quando houver um chat integrado. |
| `Meta` | `*PortalMeta` | Contadores de artigos, categorias e idioma padrão do portal. |
| `Config` | `*PortalConfig` | Configurações de idiomas habilitados no portal. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
portal, _, err := client.HelpCenter.GetPortal(ctx, 1, "ajuda")
if err != nil {
	return err
}
_ = portal
```

### HelpCenter.ListPortals

Lista todos os portais da Central de Ajuda cadastrados na conta.

**Quando usar:** Para descobrir os slugs dos portais existentes na conta antes de publicar categorias ou artigos.

**Rota da API:** `GET /api/v1/accounts/{account_id}/portals`

```go
func (s *HelpCenterService) ListPortals(ctx context.Context, accountID int64) ([]Portal, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |

**Retorno:** `([]Portal, *Response, error)`. Devolve a lista de portais da conta, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o portal. |
| `AccountID` | `int64` | Número identificador da conta dona deste portal. |
| `Name` | `string` | Nome de exibição do portal da Central de Ajuda. |
| `Slug` | `string` | Identificador curto usado na URL do portal. |
| `Archived` | `bool` | Indica se o portal foi arquivado e não está mais em uso ativo. |
| `Color` | `string` | Cor principal da identidade visual do portal em formato hexadecimal. |
| `CustomDomain` | `string` | Domínio próprio configurado para acessar a Central de Ajuda, quando houver. |
| `HeaderText` | `string` | Texto exibido no cabeçalho da página inicial do portal. |
| `HomepageLink` | `string` | Endereço do site principal da empresa exibido como link de retorno no portal. |
| `PageTitle` | `string` | Título HTML exibido na aba do navegador e nos mecanismos de busca. |
| `Logo` | `*PortalLogo` | Metadados do arquivo de logotipo exibido no portal, quando configurado. |
| `Inbox` | `*Inbox` | Dados da caixa de entrada vinculada ao portal, quando houver um chat integrado. |
| `Meta` | `*PortalMeta` | Contadores de artigos, categorias e idioma padrão do portal. |
| `Config` | `*PortalConfig` | Configurações de idiomas habilitados no portal. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
portals, _, err := client.HelpCenter.ListPortals(ctx, 1)
if err != nil {
	return err
}
_ = portals
```

### HelpCenter.UpdatePortal

Atualiza parcialmente os dados visuais, domínio, idiomas ou estado de arquivamento de um portal da Central de Ajuda. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Quando mudam a cor, o título, o domínio personalizado ou o estado de arquivamento de um portal já publicado.

**Rota da API:** `PATCH /api/v1/accounts/{account_id}/portals/{portal_slug}`

```go
func (s *HelpCenterService) UpdatePortal(ctx context.Context, accountID int64, portalSlug string, in PortalUpdate) (Portal, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `portalSlug` | `string` | Sim | Identificador de URL atual do portal da Central de Ajuda que será alterado. |
| `in.Name` | `*string` | Não | Novo nome de exibição do portal. |
| `in.Slug` | `*string` | Não | Novo trecho de endereço amigável usado na URL do portal. |
| `in.Color` | `*string` | Não | Nova cor principal do portal em código hexadecimal. |
| `in.CustomDomain` | `*string` | Não | Novo domínio próprio configurado para o portal. |
| `in.HeaderText` | `*string` | Não | Novo texto exibido no cabeçalho do portal. |
| `in.HomepageLink` | `*string` | Não | Novo endereço do site principal vinculado no portal. |
| `in.PageTitle` | `*string` | Não | Novo título HTML exibido na aba do navegador. |
| `in.Archived` | `*bool` | Não | Quando verdadeiro, marca o portal como arquivado; quando falso, mantém o portal ativo. |
| `in.Config` | `map[string]any` | Não | Mapa atualizado com configurações de idiomas e exibição do portal. |

**Retorno:** `(Portal, *Response, error)`. Devolve o portal atualizado, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o portal. |
| `AccountID` | `int64` | Número identificador da conta dona deste portal. |
| `Name` | `string` | Nome de exibição do portal da Central de Ajuda. |
| `Slug` | `string` | Identificador curto usado na URL do portal. |
| `Archived` | `bool` | Indica se o portal foi arquivado e não está mais em uso ativo. |
| `Color` | `string` | Cor principal da identidade visual do portal em formato hexadecimal. |
| `CustomDomain` | `string` | Domínio próprio configurado para acessar a Central de Ajuda, quando houver. |
| `HeaderText` | `string` | Texto exibido no cabeçalho da página inicial do portal. |
| `HomepageLink` | `string` | Endereço do site principal da empresa exibido como link de retorno no portal. |
| `PageTitle` | `string` | Título HTML exibido na aba do navegador e nos mecanismos de busca. |
| `Logo` | `*PortalLogo` | Metadados do arquivo de logotipo exibido no portal, quando configurado. |
| `Inbox` | `*Inbox` | Dados da caixa de entrada vinculada ao portal, quando houver um chat integrado. |
| `Meta` | `*PortalMeta` | Contadores de artigos, categorias e idioma padrão do portal. |
| `Config` | `*PortalConfig` | Configurações de idiomas habilitados no portal. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
headerText := "Como podemos ajudar?"
portal, _, err := client.HelpCenter.UpdatePortal(ctx, 1, "ajuda", chatwoot.PortalUpdate{
	HeaderText: &headerText,
})
if err != nil {
	return err
}
_ = portal
```

