# Branding (Brevo SDK para Go)

Gerencia perfis de identidade visual usados nas comunicações e no programa de fidelidade.

### Branding.FetchFromWebsite

Analisa um site informado e sugere um kit de marca (logotipo, cores, fontes e links sociais) sem salvar nenhuma alteração na conta.

**Quando usar:** Facilita o cadastro inicial de uma marca extraindo sugestões automáticas de cores, fontes e logotipo a partir do site.

**Rota da API:** `POST /branding/brand-fetch`

```go
func (s *BrandingService) FetchFromWebsite(ctx context.Context, req FetchBrandParams) (BrandingFetchFromWebsiteResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Website` | `string` | Sim | Endereço do site que a Brevo vai inspecionar para sugerir logotipo, cores, fontes e redes sociais. |

**Retorno:** `(BrandingFetchFromWebsiteResult, *Response, error)`. Retorna a sugestão de kit de marca extraída do site em BrandingFetchFromWebsiteResult, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Domain` | `string` | Domínio do site analisado para gerar a sugestão. |
| `Branding` | `map[string]any` | Kit de marca sugerido pela Brevo, no mesmo formato retornado ao consultar o kit atual. |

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
res, _, err := client.Branding.FetchFromWebsite(ctx, brevo.FetchBrandParams{
	Website: "https://app.example.com",
})
if err != nil {
	return err
}
fmt.Println(res)
```

### Branding.Get

Consulta o kit de marca atual da conta Brevo, incluindo logotipo, paleta de cores, fontes, links sociais e site vinculado.

**Quando usar:** Permite conferir a identidade visual salva na conta antes de sincronizar modelos de e-mail ou exibir prévias internas.

**Rota da API:** `GET /branding/brand`

```go
func (s *BrandingService) Get(ctx context.Context) (BrandingGetResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |

**Retorno:** `(BrandingGetResult, *Response, error)`. Retorna o kit de marca configurado em BrandingGetResult, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Website` | `string` | Endereço do site associado ao kit de marca. |
| `Branding` | `*BrandingGetResultBranding` | Dados completos do kit de marca da conta. |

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
res, _, err := client.Branding.Get(ctx)
if err != nil {
	return err
}
fmt.Println(res)
```

### Branding.ListSocialIcons

Lista os ícones sociais personalizados cadastrados na conta Brevo para uso nos links do kit de marca e em e-mails.

**Quando usar:** Serve para listar os ícones personalizados já cadastrados e evitar uploads duplicados ao montar rodapés de campanhas.

**Rota da API:** `GET /branding/social-icons`

```go
func (s *BrandingService) ListSocialIcons(ctx context.Context) (BrandingListSocialIconsResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |

**Retorno:** `(BrandingListSocialIconsResult, *Response, error)`. Retorna a lista de ícones sociais personalizados em BrandingListSocialIconsResult, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `SocialMediaIcons` | `[]BrandingGetResultBrandingSocialMediaIconItem` | Lista de ícones personalizados de redes sociais disponíveis na conta. |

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
res, _, err := client.Branding.ListSocialIcons(ctx)
if err != nil {
	return err
}
fmt.Println(res)
```

### Branding.Update

Salva o kit de marca da conta Brevo (logotipo, cores, fontes e links sociais), sobrescrevendo o que está gravado ou atualizando apenas um bloco quando PartialUpdateField for informado, e atualiza as miniaturas dos modelos com marca.

**Quando usar:** Indicado após um rebranding ou troca de paleta para atualizar o kit visual aplicado aos templates da conta.

**Rota da API:** `POST /branding/brand`

```go
func (s *BrandingService) Update(ctx context.Context, req BrandingUpdateParams) (MessageResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.PartialUpdateField` | `string` | Não | Campo opcional para atualizar apenas uma parte do kit preservando o restante: logo, colors, socialMediaLinks ou fonts. |
| `req.Logo` | `string` | Não | URL da imagem do logotipo da marca, ou string vazia para remover o logotipo. |
| `req.Colors` | `[]string` | Não | Lista de cores da marca no formato hexadecimal completo #RRGGBB (seis dígitos, como #FF6A00). |
| `req.Fonts.Name` | `string` | Sim | Nome da família tipográfica usada no kit de marca. |
| `req.Fonts.Role` | `string` | Sim | Papel tipográfico onde esta fonte será aplicada: paragraph (parágrafos) ou headings (títulos). |
| `req.Fonts.Type` | `string` | Sim | Origem da fonte configurada: standard (padrão do sistema), webfont ou custom (personalizada). |
| `req.Fonts.Fallback` | `string` | Não | Nome da fonte reserva usada quando o cliente de e-mail não conseguir carregar a fonte principal. |
| `req.Fonts.ID` | `string` | Não | Identificador opcional de uma fonte personalizada cadastrada na conta. |
| `req.SocialMediaLinks.ID` | `string` | Não | Identificador opcional do ícone social personalizado quando o link usar custom-icon. |
| `req.SocialMediaLinks.Name` | `string` | Sim | Nome da rede social (como facebook, instagram, linkedin, youtube) ou custom-icon para ícone personalizado. |
| `req.SocialMediaLinks.URL` | `string` | Sim | Endereço completo do perfil ou página da marca na rede social. |

**Retorno:** `(MessageResult, *Response, error)`. Retorna a confirmação da atualização em MessageResult, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Message` | `string` | Texto informativo devolvido pela API confirmando o resultado da operação. |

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
res, _, err := client.Branding.Update(ctx, brevo.BrandingUpdateParams{
	PartialUpdateField: "colors",
	Colors:             []string{"#112233", "#F5F7FA"},
})
if err != nil {
	return err
}
fmt.Println(res.Message)
```

### Branding.UpdateWebsite

Define o endereço do site associado ao kit de marca da conta Brevo, sem alterar logotipo, cores, fontes ou links sociais já salvos.

**Quando usar:** Adequado quando a empresa muda de domínio principal e precisa atualizar apenas o endereço vinculado ao kit de marca.

**Rota da API:** `PUT /branding/account/website`

```go
func (s *BrandingService) UpdateWebsite(ctx context.Context, req UpdateBrandWebsiteParams) (MessageResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Website` | `string` | Sim | Endereço do site da empresa que ficará vinculado ao kit de marca da conta. |

**Retorno:** `(MessageResult, *Response, error)`. Retorna a confirmação da atualização em MessageResult, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Message` | `string` | Texto informativo devolvido pela API confirmando o resultado da operação. |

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
res, _, err := client.Branding.UpdateWebsite(ctx, brevo.UpdateBrandWebsiteParams{
	Website: "https://app.example.com",
})
if err != nil {
	return err
}
fmt.Println(res.Message)
```

### Branding.UpsertSocialIcon

Adiciona um novo ícone social personalizado à conta Brevo ou atualiza um ícone existente quando o identificador for informado.

**Quando usar:** Usado para incluir um novo canal social customizado ou trocar a imagem de um ícone já existente no kit de marca.

**Rota da API:** `POST /branding/social-icons`

```go
func (s *BrandingService) UpsertSocialIcon(ctx context.Context, req BrandingUpsertSocialIconParams) (BrandingGetResultBrandingSocialMediaIconItem, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.ID` | `string` | Não | Identificador opcional de um ícone social personalizado já cadastrado para atualizá-lo em vez de criar um novo. |
| `req.Title` | `string` | Sim | Rótulo de texto exibido para identificar este ícone social personalizado. |
| `req.ThumbnailURL` | `string` | Sim | URL da imagem usada como ícone personalizado da rede social. |

**Retorno:** `(BrandingGetResultBrandingSocialMediaIconItem, *Response, error)`. Retorna os dados do ícone social salvo em BrandingGetResultBrandingSocialMediaIconItem, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do ícone personalizado. |
| `Title` | `string` | Nome ou título descritivo do ícone. |
| `ThumbnailURL` | `string` | URL da imagem em miniatura do ícone. |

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
icon, _, err := client.Branding.UpsertSocialIcon(ctx, brevo.BrandingUpsertSocialIconParams{
	Title:        "Comunidade",
	ThumbnailURL: "https://app.example.com/icon.png",
})
if err != nil {
	return err
}
fmt.Println(icon.ID, icon.Title)
```

