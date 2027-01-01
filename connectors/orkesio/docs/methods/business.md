# Business (Orkesio SDK para Go)

Consulta e edição do perfil WhatsApp Business, categorias, produtos e coleções do catálogo comercial.

### Business.AllCollections

Percorre automaticamente todas as páginas de coleções do catálogo WhatsApp Business sem precisar controlar o cursor manualmente.

**Quando usar:** Use para ler todas as coleções do catálogo em sequência sem precisar controlar o cursor de paginação.

**Rota da API:** Iterador de paginação que chama repetidamente GET /catalog/collections até esgotar os cursores.

```go
func (s *BusinessService) AllCollections(ctx context.Context, opts ListOptions) iter.Seq2[CatalogCollection, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `opts.Limit` | `int` | Não | Quantidade máxima de registros por página; zero usa o padrão do servidor. |
| `opts.Cursor` | `string` | Não | Marcador retornado em Page.NextCursor para pedir a página seguinte. |

**Retorno:** `iter.Seq2[CatalogCollection, error]`. Devolve um iterador Go (iter.Seq2) que entrega uma CatalogCollection por vez até o fim da lista ou erro.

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
for col, err := range client.Business.AllCollections(ctx, orkesio.ListOptions{Limit: 20}) {
	if err != nil {
		return err
	}
	fmt.Println(col.ID, col.Name)
}
```

### Business.AllProducts

Percorre automaticamente todas as páginas de produtos do catálogo WhatsApp Business sem precisar controlar o cursor manualmente.

**Quando usar:** Use para exportar ou sincronizar todos os produtos do catálogo sem gerenciar páginas manualmente.

**Rota da API:** Iterador de paginação que chama repetidamente GET /catalog/products até esgotar os cursores.

```go
func (s *BusinessService) AllProducts(ctx context.Context, params CatalogProductsListParams) iter.Seq2[CatalogProduct, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Limit` | `int` | Não | Quantidade máxima de registros por página; zero usa o padrão do servidor. |
| `params.Cursor` | `string` | Não | Marcador retornado em Page.NextCursor para pedir a página seguinte. |
| `params.ChatID` | `string` | Não | Identificador opcional de outra conta comercial para ler o catálogo dela. |

**Retorno:** `iter.Seq2[CatalogProduct, error]`. Devolve um iterador Go (iter.Seq2) que entrega um CatalogProduct por vez até o fim da lista ou erro.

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
for prod, err := range client.Business.AllProducts(ctx, orkesio.CatalogProductsListParams{ListOptions: orkesio.ListOptions{Limit: 20}}) {
	if err != nil {
		return err
	}
	fmt.Println(prod.ID, prod.Name)
}
```

### Business.CreateCollection

Cria uma nova coleção no catálogo WhatsApp Business agrupando produtos existentes. Visível aos clientes após aprovação do WhatsApp. Nunca é repetida automaticamente.

**Quando usar:** Use para agrupar produtos relacionados em uma vitrine temática no catálogo do WhatsApp Business.

**Rota da API:** `POST /catalog/collections` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *BusinessService) CreateCollection(ctx context.Context, params CatalogCollectionCreateParams) (CatalogCollection, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Name` | `string` | Sim | Nome de exibição da nova coleção. |
| `params.ProductIDs` | `[]string` | Sim | Lista de identificadores dos produtos incluídos na coleção. |

**Retorno:** `(CatalogCollection, *Response, error)`. Devolve a CatalogCollection criada com status de revisão e metadados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da coleção. |
| `Name` | `string` | Nome de exibição da coleção. |
| `ReviewStatus` | `string` | Estado de aprovação da coleção pelo WhatsApp. |
| `StatusInfo` | `*CatalogCollectionStatusInfo` | Detalhes adicionais da revisão da coleção. |
| `Products` | `[]CatalogProduct` | Lista de produtos pertencentes à coleção. |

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
col, _, err := client.Business.CreateCollection(ctx, orkesio.CatalogCollectionCreateParams{
	Name:       "Ofertas da Semana",
	ProductIDs: []string{"prod_exemplo_001"},
})
if err != nil {
	return err
}
fmt.Println(col.ID, col.Name)
```

### Business.CreateProduct

Cadastra um novo produto no catálogo WhatsApp Business com preço exato em Millies (milésimos da moeda, sem ponto flutuante). Fica visível aos clientes no catálogo quando IsHidden não estiver ligado. Nunca é repetida automaticamente.

**Quando usar:** Use para publicar um novo item no catálogo comercial sincronizado a partir do seu estoque ou ERP.

**Rota da API:** `POST /catalog/products` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *BusinessService) CreateProduct(ctx context.Context, params CatalogProductCreateParams) (CatalogProduct, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Name` | `string` | Sim | Nome do produto exibido no catálogo. |
| `params.Description` | `string` | Não | Descrição do produto para os clientes. |
| `params.Currency` | `string` | Não | Código ISO 4217 da moeda (obrigatório quando Price é informado). |
| `params.Price` | `*Millies` | Não | Preço em milésimos da moeda via Millies. |
| `params.SalePrice` | `*Millies` | Não | Preço promocional opcional em milésimos da moeda via Millies. |
| `params.URL` | `string` | Não | Link HTTPS do produto no site da empresa. |
| `params.RetailerID` | `string` | Não | Código interno (SKU) do produto. |
| `params.IsHidden` | `*bool` | Não | Quando ligado, cria o produto oculto no catálogo. |
| `params.ImageURLs` | `[]string` | Não | Lista de 1 a 10 endereços públicos de imagens. |
| `params.VideoURLs` | `[]string` | Não | Lista de endereços públicos de vídeos. |
| `params.ImageData` | `string` | Não | Imagem única enviada em base64. |
| `params.ImageURL` | `string` | Não | Endereço público único de imagem. |
| `params.ComplianceCategory` | `string` | Não | Categoria regulatória do produto. |
| `params.ComplianceInfo.CountryCodeOrigin` | `string` | Não | Código ISO do país de origem do produto. |
| `params.ComplianceInfo.ImporterName` | `string` | Não | Nome registrado do importador responsável. |
| `params.ComplianceInfo.ImporterAddress.Street1` | `string` | Não | Linha principal do endereço (rua e número). |
| `params.ComplianceInfo.ImporterAddress.Street2` | `string` | Não | Complemento do endereço (bloco, sala ou bairro). |
| `params.ComplianceInfo.ImporterAddress.City` | `string` | Não | Nome da cidade. |
| `params.ComplianceInfo.ImporterAddress.Region` | `string` | Não | Estado ou província. |
| `params.ComplianceInfo.ImporterAddress.PostalCode` | `string` | Não | CEP ou código postal. |
| `params.ComplianceInfo.ImporterAddress.CountryCode` | `string` | Não | Código ISO do país. |
| `params.Width` | `*int` | Não | Largura em pixels ao enviar imagem via ImageData. |
| `params.Height` | `*int` | Não | Altura em pixels ao enviar imagem via ImageData. |

**Retorno:** `(CatalogProduct, *Response, error)`. Devolve o CatalogProduct cadastrado e metadados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do produto no catálogo. |
| `RetailerID` | `string` | Código interno (SKU) do produto no estoque do lojista. |
| `BelongsTo` | `string` | Identificador da conta dona do catálogo. |
| `Name` | `string` | Nome do produto exibido ao cliente. |
| `Description` | `string` | Descrição detalhada do produto. |
| `Price` | `*Millies` | Preço regular do produto em milésimos da moeda (Millies). |
| `SalePrice` | `*CatalogSalePrice` | Dados de preço promocional devolvidos pelo WhatsApp. |
| `Currency` | `string` | Código ISO 4217 da moeda (por exemplo, BRL). |
| `URL` | `string` | Endereço do produto na loja do lojista. |
| `ShimmedURL` | `string` | Endereço intermediário redirecionado pelo WhatsApp. |
| `IsHidden` | `bool` | Indica se o produto está oculto para clientes. |
| `IsSanctioned` | `bool` | Indica se o WhatsApp aplicou restrição ao produto. |
| `MaxAvailable` | `*int` | Quantidade máxima permitida por pedido, quando definida. |
| `ProductAvailability` | `string` | Texto de disponibilidade em estoque. |
| `ComplianceCategory` | `string` | Categoria regulatória do produto. |
| `ComplianceInfo` | `*BusinessComplianceInfo` | Dados regulatórios e do importador. |
| `Media` | `*CatalogProductMedia` | Imagens e vídeos associados ao produto. |
| `StatusInfo` | `*CatalogProductStatusInfo` | Estado da revisão do produto pelo WhatsApp. |
| `VariantInfo` | `*CatalogProductVariantInfo` | Metadados de variações do produto (como cor e tamanho). |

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
price, err := orkesio.NewMillies(49900)
if err != nil {
	return err
}
prod, _, err := client.Business.CreateProduct(ctx, orkesio.CatalogProductCreateParams{
	Name:        "Camiseta Exemplo",
	Description: "Algodão 100 por cento.",
	Currency:    "BRL",
	Price:       &price,
	ImageURLs:   []string{"https://cdn.example.com/camiseta.jpg"},
})
if err != nil {
	return err
}
fmt.Println(prod.ID)
```

### Business.DeleteCollection

Exclui permanentemente uma coleção do catálogo WhatsApp Business. Ação irreversível. Nunca é repetida automaticamente.

**Quando usar:** Use para remover uma coleção sazonal ou descontinuada do catálogo comercial.

**Rota da API:** `DELETE /catalog/collections/{collection_id}` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *BusinessService) DeleteCollection(ctx context.Context, collectionID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `collectionID` | `string` | Sim | Identificador da coleção que será removida. |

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
if _, err := client.Business.DeleteCollection(ctx, "col_exemplo_001"); err != nil {
	return err
}
```

### Business.DeleteProduct

Exclui permanentemente um produto do catálogo WhatsApp Business. Ação irreversível: o produto deixa de aparecer para clientes. Nunca é repetida automaticamente.

**Quando usar:** Use para retirar definitivamente um produto fora de linha do catálogo WhatsApp Business.

**Rota da API:** `DELETE /catalog/products/{product_id}` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *BusinessService) DeleteProduct(ctx context.Context, productID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `productID` | `string` | Sim | Identificador do produto que será removido do catálogo. |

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
if _, err := client.Business.DeleteProduct(ctx, "prod_exemplo_001"); err != nil {
	return err
}
```

### Business.GetProduct

Busca os detalhes completos de um produto específico do catálogo WhatsApp Business.

**Quando usar:** Use para consultar preço, mídia e status de revisão de um produto específico pelo identificador.

**Rota da API:** `GET /catalog/products/{product_id}` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *BusinessService) GetProduct(ctx context.Context, productID, chatID string) (CatalogProduct, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `productID` | `string` | Sim | Identificador do produto no catálogo. |
| `chatID` | `string` | Sim | Identificador opcional de outra conta comercial para consultar um produto do catálogo dela. |

**Retorno:** `(CatalogProduct, *Response, error)`. Devolve o CatalogProduct encontrado e metadados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do produto no catálogo. |
| `RetailerID` | `string` | Código interno (SKU) do produto no estoque do lojista. |
| `BelongsTo` | `string` | Identificador da conta dona do catálogo. |
| `Name` | `string` | Nome do produto exibido ao cliente. |
| `Description` | `string` | Descrição detalhada do produto. |
| `Price` | `*Millies` | Preço regular do produto em milésimos da moeda (Millies). |
| `SalePrice` | `*CatalogSalePrice` | Dados de preço promocional devolvidos pelo WhatsApp. |
| `Currency` | `string` | Código ISO 4217 da moeda (por exemplo, BRL). |
| `URL` | `string` | Endereço do produto na loja do lojista. |
| `ShimmedURL` | `string` | Endereço intermediário redirecionado pelo WhatsApp. |
| `IsHidden` | `bool` | Indica se o produto está oculto para clientes. |
| `IsSanctioned` | `bool` | Indica se o WhatsApp aplicou restrição ao produto. |
| `MaxAvailable` | `*int` | Quantidade máxima permitida por pedido, quando definida. |
| `ProductAvailability` | `string` | Texto de disponibilidade em estoque. |
| `ComplianceCategory` | `string` | Categoria regulatória do produto. |
| `ComplianceInfo` | `*BusinessComplianceInfo` | Dados regulatórios e do importador. |
| `Media` | `*CatalogProductMedia` | Imagens e vídeos associados ao produto. |
| `StatusInfo` | `*CatalogProductStatusInfo` | Estado da revisão do produto pelo WhatsApp. |
| `VariantInfo` | `*CatalogProductVariantInfo` | Metadados de variações do produto (como cor e tamanho). |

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
prod, _, err := client.Business.GetProduct(ctx, "prod_exemplo_001", "")
if err != nil {
	return err
}
fmt.Println(prod.Name, prod.Currency)
```

### Business.GetProfile

Consulta o perfil comercial do WhatsApp Business de uma conversa ou da própria conta.

**Quando usar:** Use para ler a descrição, endereço, categorias e horários de uma conta comercial.

**Rota da API:** `GET /business-profiles/{chat_id}` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *BusinessService) GetProfile(ctx context.Context, chatID string) (BusinessProfile, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `chatID` | `string` | Sim | Identificador da conversa ou conta comercial consultada. |

**Retorno:** `(BusinessProfile, *Response, error)`. Devolve BusinessProfile com descrição, endereço, e-mail, sites, categorias e horários.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador do perfil comercial. |
| `Description` | `string` | Descrição comercial exibida aos clientes. |
| `Address` | `string` | Endereço físico exibido no perfil. |
| `Email` | `string` | E-mail comercial exibido no perfil. |
| `Websites` | `[]string` | Lista de sites oficiais cadastrados no perfil. |
| `Categories` | `[]BusinessCategory` | Categorias comerciais atribuídas à conta. |
| `BusinessHours` | `*BusinessHours` | Grade de horários de atendimento da empresa. |
| `Options` | `map[string]string` | Opções adicionais em formato chave-valor retornadas pelo perfil. |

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
prof, _, err := client.Business.GetProfile(ctx, "chat_exemplo_001")
if err != nil {
	return err
}
fmt.Println(prof.Description, prof.Email)
```

### Business.ListCategories

Lista todas as categorias comerciais disponíveis no WhatsApp Business.

**Quando usar:** Use para descobrir os códigos oficiais de categoria disponíveis no WhatsApp Business.

**Rota da API:** `GET /business-categories` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *BusinessService) ListCategories(ctx context.Context) ([]BusinessCategory, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `([]BusinessCategory, *Response, error)`. Devolve a lista de BusinessCategory e metadados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador da categoria no WhatsApp Business. |
| `Name` | `string` | Nome de exibição da categoria. |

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
cats, _, err := client.Business.ListCategories(ctx)
if err != nil {
	return err
}
fmt.Println(len(cats))
```

### Business.ListCollections

Lista uma página de coleções do catálogo WhatsApp Business usando paginação por cursor.

**Quando usar:** Use para exibir uma página de coleções do catálogo em interfaces com paginação sob demanda.

**Rota da API:** `GET /catalog/collections` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *BusinessService) ListCollections(ctx context.Context, opts ListOptions) (Page[CatalogCollection], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `opts.Limit` | `int` | Não | Quantidade máxima de registros por página; zero usa o padrão do servidor. |
| `opts.Cursor` | `string` | Não | Marcador retornado em Page.NextCursor para pedir a página seguinte. |

**Retorno:** `(Page[CatalogCollection], *Response, error)`. Devolve Page[CatalogCollection] com os itens da página e o cursor da próxima.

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
page, _, err := client.Business.ListCollections(ctx, orkesio.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(len(page.Items), page.NextCursor)
```

### Business.ListProducts

Lista uma página de produtos do catálogo WhatsApp Business usando paginação por cursor.

**Quando usar:** Use para listar uma página de produtos do próprio catálogo ou do catálogo de outro contato comercial.

**Rota da API:** `GET /catalog/products` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *BusinessService) ListProducts(ctx context.Context, params CatalogProductsListParams) (Page[CatalogProduct], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Limit` | `int` | Não | Quantidade máxima de registros por página; zero usa o padrão do servidor. |
| `params.Cursor` | `string` | Não | Marcador retornado em Page.NextCursor para pedir a página seguinte. |
| `params.ChatID` | `string` | Não | Identificador opcional de outra conta comercial para ler o catálogo dela. |

**Retorno:** `(Page[CatalogProduct], *Response, error)`. Devolve Page[CatalogProduct] com os produtos da página e o cursor da próxima.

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
page, _, err := client.Business.ListProducts(ctx, orkesio.CatalogProductsListParams{ListOptions: orkesio.ListOptions{Limit: 20}})
if err != nil {
	return err
}
fmt.Println(len(page.Items))
```

### Business.UpdateCollection

Altera o nome ou adiciona e remove produtos de uma coleção existente no catálogo WhatsApp Business. Nunca é repetida automaticamente.

**Quando usar:** Use para renomear uma coleção ou incluir e retirar produtos dela sem recriá-la.

**Rota da API:** `PATCH /catalog/collections` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *BusinessService) UpdateCollection(ctx context.Context, params CatalogCollectionUpdateParams) (CatalogCollection, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.CollectionID` | `string` | Sim | Identificador da coleção a atualizar. |
| `params.Name` | `*string` | Não | Novo nome da coleção quando informado. |
| `params.AddProductIDs` | `[]string` | Não | Identificadores de produtos a adicionar na coleção. |
| `params.RemoveProductIDs` | `[]string` | Não | Identificadores de produtos a remover da coleção. |

**Retorno:** `(CatalogCollection, *Response, error)`. Devolve a CatalogCollection atualizada e metadados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da coleção. |
| `Name` | `string` | Nome de exibição da coleção. |
| `ReviewStatus` | `string` | Estado de aprovação da coleção pelo WhatsApp. |
| `StatusInfo` | `*CatalogCollectionStatusInfo` | Detalhes adicionais da revisão da coleção. |
| `Products` | `[]CatalogProduct` | Lista de produtos pertencentes à coleção. |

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
name := "Destaques do Mês"
col, _, err := client.Business.UpdateCollection(ctx, orkesio.CatalogCollectionUpdateParams{
	CollectionID:  "col_exemplo_001",
	Name:          &name,
	AddProductIDs: []string{"prod_exemplo_002"},
})
if err != nil {
	return err
}
fmt.Println(col.Name)
```

### Business.UpdateProduct

Atualiza os campos informados de um produto existente no catálogo WhatsApp Business. Alterações ficam visíveis aos clientes. Nunca é repetida automaticamente.

**Quando usar:** Use para atualizar preço, descrição, visibilidade ou imagens de um produto já publicado no catálogo.

**Rota da API:** `PATCH /catalog/products` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *BusinessService) UpdateProduct(ctx context.Context, params CatalogProductUpdateParams) (CatalogProduct, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.ProductID` | `string` | Sim | Identificador do produto a atualizar. |
| `params.Name` | `*string` | Não | Novo nome do produto. |
| `params.Description` | `*string` | Não | Nova descrição do produto. |
| `params.Currency` | `*string` | Não | Novo código ISO 4217 da moeda. |
| `params.Price` | `*Millies` | Não | Novo preço em milésimos da moeda via Millies. |
| `params.SalePrice` | `*Millies` | Não | Novo preço promocional em milésimos via Millies. |
| `params.URL` | `*string` | Não | Nova URL do produto na loja. |
| `params.RetailerID` | `*string` | Não | Novo código interno (SKU). |
| `params.IsHidden` | `*bool` | Não | Oculta (true) ou exibe (false) o produto no catálogo. |
| `params.ImageURLs` | `[]string` | Não | Substitui a lista de imagens do produto. |
| `params.VideoURLs` | `[]string` | Não | Substitui a lista de vídeos do produto. |
| `params.ImageData` | `*string` | Não | Substitui a imagem enviando conteúdo em base64. |
| `params.ImageURL` | `*string` | Não | Substitui a imagem informando uma única URL pública. |
| `params.ComplianceCategory` | `*string` | Não | Nova categoria regulatória. |
| `params.ComplianceInfo.CountryCodeOrigin` | `string` | Não | Código ISO do país de origem do produto. |
| `params.ComplianceInfo.ImporterName` | `string` | Não | Nome registrado do importador responsável. |
| `params.ComplianceInfo.ImporterAddress.Street1` | `string` | Não | Linha principal do endereço (rua e número). |
| `params.ComplianceInfo.ImporterAddress.Street2` | `string` | Não | Complemento do endereço (bloco, sala ou bairro). |
| `params.ComplianceInfo.ImporterAddress.City` | `string` | Não | Nome da cidade. |
| `params.ComplianceInfo.ImporterAddress.Region` | `string` | Não | Estado ou província. |
| `params.ComplianceInfo.ImporterAddress.PostalCode` | `string` | Não | CEP ou código postal. |
| `params.ComplianceInfo.ImporterAddress.CountryCode` | `string` | Não | Código ISO do país. |
| `params.Width` | `*int` | Não | Largura em pixels para ImageData. |
| `params.Height` | `*int` | Não | Altura em pixels para ImageData. |

**Retorno:** `(CatalogProduct, *Response, error)`. Devolve o CatalogProduct atualizado e metadados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do produto no catálogo. |
| `RetailerID` | `string` | Código interno (SKU) do produto no estoque do lojista. |
| `BelongsTo` | `string` | Identificador da conta dona do catálogo. |
| `Name` | `string` | Nome do produto exibido ao cliente. |
| `Description` | `string` | Descrição detalhada do produto. |
| `Price` | `*Millies` | Preço regular do produto em milésimos da moeda (Millies). |
| `SalePrice` | `*CatalogSalePrice` | Dados de preço promocional devolvidos pelo WhatsApp. |
| `Currency` | `string` | Código ISO 4217 da moeda (por exemplo, BRL). |
| `URL` | `string` | Endereço do produto na loja do lojista. |
| `ShimmedURL` | `string` | Endereço intermediário redirecionado pelo WhatsApp. |
| `IsHidden` | `bool` | Indica se o produto está oculto para clientes. |
| `IsSanctioned` | `bool` | Indica se o WhatsApp aplicou restrição ao produto. |
| `MaxAvailable` | `*int` | Quantidade máxima permitida por pedido, quando definida. |
| `ProductAvailability` | `string` | Texto de disponibilidade em estoque. |
| `ComplianceCategory` | `string` | Categoria regulatória do produto. |
| `ComplianceInfo` | `*BusinessComplianceInfo` | Dados regulatórios e do importador. |
| `Media` | `*CatalogProductMedia` | Imagens e vídeos associados ao produto. |
| `StatusInfo` | `*CatalogProductStatusInfo` | Estado da revisão do produto pelo WhatsApp. |
| `VariantInfo` | `*CatalogProductVariantInfo` | Metadados de variações do produto (como cor e tamanho). |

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
hidden := false
prod, _, err := client.Business.UpdateProduct(ctx, orkesio.CatalogProductUpdateParams{
	ProductID: "prod_exemplo_001",
	IsHidden:  &hidden,
})
if err != nil {
	return err
}
fmt.Println(prod.ID, prod.IsHidden)
```

### Business.UpdateProfile

Atualiza exatamente um campo (Description, Address ou Email) do perfil WhatsApp Business da caixa de entrada. Se zero ou mais de um campo forem preenchidos, falha localmente com ErrOneChangePerRequest antes de chamar a API. Nunca é repetida automaticamente.

**Quando usar:** Use para alterar um único campo por vez (descrição, endereço ou e-mail) do perfil comercial da conta.

**Rota da API:** `PATCH /business-profiles/me` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *BusinessService) UpdateProfile(ctx context.Context, params BusinessProfileUpdateParams) (BusinessProfile, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Description` | `*string` | Não | Nova descrição comercial do perfil (envie apenas um campo por chamada). |
| `params.Address` | `*string` | Não | Novo endereço físico do perfil (envie apenas um campo por chamada). |
| `params.Email` | `*string` | Não | Novo e-mail comercial do perfil (envie apenas um campo por chamada). |

**Retorno:** `(BusinessProfile, *Response, error)`. Devolve o BusinessProfile atualizado e metadados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador do perfil comercial. |
| `Description` | `string` | Descrição comercial exibida aos clientes. |
| `Address` | `string` | Endereço físico exibido no perfil. |
| `Email` | `string` | E-mail comercial exibido no perfil. |
| `Websites` | `[]string` | Lista de sites oficiais cadastrados no perfil. |
| `Categories` | `[]BusinessCategory` | Categorias comerciais atribuídas à conta. |
| `BusinessHours` | `*BusinessHours` | Grade de horários de atendimento da empresa. |
| `Options` | `map[string]string` | Opções adicionais em formato chave-valor retornadas pelo perfil. |

**Erros para tratar:**

- `ErrOneChangePerRequest`: Zero ou mais de um campo foi preenchido. Envie exatamente um campo por chamada.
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
email := "contato@example.com"
prof, _, err := client.Business.UpdateProfile(ctx, orkesio.BusinessProfileUpdateParams{
	Email: &email,
})
if err != nil {
	return err
}
fmt.Println(prof.Email)
```

