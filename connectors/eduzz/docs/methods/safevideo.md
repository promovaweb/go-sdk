# SafeVideo (Eduzz SDK para Go)

SafeVideo é o serviço de hospedagem e proteção de vídeos da Eduzz; este serviço gerencia mídias, links de incorporação e domínios autorizados.

### SafeVideo.DeleteMedia

Exclui permanentemente um vídeo hospedado no SafeVideo. Atenção: não pode ser desfeita, remove o arquivo e interrompe players que incorporam o vídeo. Nunca repete automaticamente.

**Quando usar:** Use apenas quando tiver certeza de que o vídeo não está mais em uso em nenhuma aula ou página.

**Rota da API:** `DELETE /safevideo/v1/medias/{id}`

```go
func (s *SafeVideoService) DeleteMedia(ctx context.Context, id string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `id` | `string` | Sim | Identificador único do recurso na rota da operação. |

**Retorno:** `(*Response, error)`. Devolve apenas os metadados da resposta HTTP confirmando a exclusão.

**Erros para tratar:**

- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
resp, err := client.SafeVideo.DeleteMedia(ctx, "med-123")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### SafeVideo.DeleteMediaDomains

Remove a restrição de domínios autorizados de um vídeo no SafeVideo. Não repete automaticamente.

**Quando usar:** Use quando quiser limpar os domínios configurados anteriormente para o player do vídeo.

**Rota da API:** `DELETE /safevideo/v1/medias/{id}/domains`

```go
func (s *SafeVideoService) DeleteMediaDomains(ctx context.Context, id string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `id` | `string` | Sim | Identificador único do recurso na rota da operação. |

**Retorno:** `(*Response, error)`. Devolve apenas os metadados da resposta HTTP confirmando a remoção das restrições.

**Erros para tratar:**

- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
resp, err := client.SafeVideo.DeleteMediaDomains(ctx, "med-123")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### SafeVideo.GetMedia

Consulta os detalhes completos de um vídeo hospedado no SafeVideo, incluindo arquivo original e resoluções codificadas.

**Quando usar:** Use quando já tem o identificador do vídeo e quer ver tamanho, resoluções ou status de processamento.

**Rota da API:** `GET /safevideo/v1/medias/{id}`

```go
func (s *SafeVideoService) GetMedia(ctx context.Context, id string) (SafeVideoMedia, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `id` | `string` | Sim | Identificador único do recurso na rota da operação. |

**Retorno:** `(SafeVideoMedia, *Response, error)`. Devolve os metadados completos da mídia (SafeVideoMedia) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da mídia no SafeVideo. |
| `Key` | `string` | Chave interna do arquivo no armazenamento. |
| `UserID` | `string` | Identificador da conta proprietária do vídeo. |
| `UserEmail` | `string` | E-mail da conta proprietária do vídeo. |
| `Title` | `string` | Título do vídeo exibido no painel. |
| `Filename` | `string` | Nome do arquivo enviado. |
| `Status` | `string` | Situação do processamento ou codificação do vídeo. |
| `Duration` | `int` | Duração do vídeo em segundos. |
| `Order` | `int` | Posição de ordenação da mídia. |
| `Tags` | `[]string` | Etiquetas de organização associadas ao vídeo. |
| `Storage` | `string` | Informações de armazenamento da mídia. |
| `DeletedAt` | `string` | Data e hora de exclusão, quando removido. |
| `Description` | `string` | Descrição editorial do vídeo. |
| `CreatedAt` | `string` | Data e hora de envio do vídeo. |
| `UpdatedAt` | `string` | Data e hora da última alteração do vídeo. |
| `Thumbnail` | `string` | Endereço da imagem em miniatura do vídeo. |
| `Source` | `*SafeVideoSource` | Metadados do arquivo original enviado. |
| `Encoded` | `[]SafeVideoEncoded` | Metadados da versão codificada para reprodução. |

**Erros para tratar:**

- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
media, _, err := client.SafeVideo.GetMedia(ctx, "med-123")
if err != nil {
	return err
}
fmt.Println(media.Title, media.Status)
```

### SafeVideo.GetMediaEmbed

Obtém o link de incorporação (embed) de um vídeo hospedado no SafeVideo.

**Quando usar:** Use para montar o player do vídeo dentro da sua área de membros ou página protegida.

**Rota da API:** `GET /safevideo/v1/medias/{id}/embed`

```go
func (s *SafeVideoService) GetMediaEmbed(ctx context.Context, id string) (SafeVideoLink, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `id` | `string` | Sim | Identificador único do recurso na rota da operação. |

**Retorno:** `(SafeVideoLink, *Response, error)`. Devolve o link de incorporação (SafeVideoLink) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Link` | `string` | URL do player pronto para incorporar na página ou área de membros. |

**Erros para tratar:**

- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
embed, _, err := client.SafeVideo.GetMediaEmbed(ctx, "med-123")
if err != nil {
	return err
}
fmt.Println(embed.Link)
```

### SafeVideo.ListMedias

Lista os vídeos e mídias hospedados na conta do SafeVideo com filtros opcionais por ID, título e tipo.

**Quando usar:** Use para localizar vídeos enviados e conferir status de codificação e duração.

**Rota da API:** `GET /safevideo/v1/medias`

```go
func (s *SafeVideoService) ListMedias(ctx context.Context, opts ListSafeVideoMediasOptions) ([]SafeVideoMedia, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `opts.ID` | `string` | Não | Filtra por identificador específico de mídia. |
| `opts.Title` | `string` | Não | Filtra vídeos pelo título. |
| `opts.Type` | `string` | Não | Filtra pelo tipo de mídia. |

**Retorno:** `([]SafeVideoMedia, *Response, error)`. Devolve a lista de mídias encontradas no SafeVideo (slice de SafeVideoMedia) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da mídia no SafeVideo. |
| `Key` | `string` | Chave interna do arquivo no armazenamento. |
| `UserID` | `string` | Identificador da conta proprietária do vídeo. |
| `UserEmail` | `string` | E-mail da conta proprietária do vídeo. |
| `Title` | `string` | Título do vídeo exibido no painel. |
| `Filename` | `string` | Nome do arquivo enviado. |
| `Status` | `string` | Situação do processamento ou codificação do vídeo. |
| `Duration` | `int` | Duração do vídeo em segundos. |
| `Order` | `int` | Posição de ordenação da mídia. |
| `Tags` | `[]string` | Etiquetas de organização associadas ao vídeo. |
| `Storage` | `string` | Informações de armazenamento da mídia. |
| `DeletedAt` | `string` | Data e hora de exclusão, quando removido. |
| `Description` | `string` | Descrição editorial do vídeo. |
| `CreatedAt` | `string` | Data e hora de envio do vídeo. |
| `UpdatedAt` | `string` | Data e hora da última alteração do vídeo. |
| `Thumbnail` | `string` | Endereço da imagem em miniatura do vídeo. |
| `Source` | `*SafeVideoSource` | Metadados do arquivo original enviado. |
| `Encoded` | `[]SafeVideoEncoded` | Metadados da versão codificada para reprodução. |

**Erros para tratar:**

- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
medias, _, err := client.SafeVideo.ListMedias(ctx, eduzz.ListSafeVideoMediasOptions{Title: "Aula 01"})
if err != nil {
	return err
}
fmt.Println(len(medias))
```

### SafeVideo.SetMediaDomains

Define a lista de domínios autorizados a incorporar um vídeo do SafeVideo. Não repete automaticamente.

**Quando usar:** Use para restringir a reprodução do vídeo apenas aos domínios da sua escola ou site.

**Rota da API:** `PUT /safevideo/v1/medias/{id}/domains`

```go
func (s *SafeVideoService) SetMediaDomains(ctx context.Context, id string, in SetSafeVideoDomainsInput) (SafeVideoLink, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `id` | `string` | Sim | Identificador único do recurso na rota da operação. |
| `in.Domains` | `[]string` | Sim | Domínios liberados para exibir o player (por exemplo, escola.example.com). |

**Retorno:** `(SafeVideoLink, *Response, error)`. Devolve o link atualizado de incorporação (SafeVideoLink) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Link` | `string` | URL do player pronto para incorporar na página ou área de membros. |

**Erros para tratar:**

- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
link, _, err := client.SafeVideo.SetMediaDomains(ctx, "med-123", eduzz.SetSafeVideoDomainsInput{
	Domains: []string{"escola.example.com"},
})
if err != nil {
	return err
}
fmt.Println(link.Link)
```

### SafeVideo.UpdateMedia

Atualiza o título e a descrição de um vídeo hospedado no SafeVideo. Não repete automaticamente.

**Quando usar:** Use para ajustar a identificação editorial de um vídeo já enviado.

**Rota da API:** `PUT /safevideo/v1/medias/{id}`

```go
func (s *SafeVideoService) UpdateMedia(ctx context.Context, id string, in UpdateSafeVideoMediaInput) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `id` | `string` | Sim | Identificador único do recurso na rota da operação. |
| `in.Title` | `string` | Sim | Novo título exibido para o vídeo. |
| `in.Description` | `string` | Sim | Nova descrição do vídeo. |

**Retorno:** `(*Response, error)`. Devolve apenas os metadados da resposta HTTP confirmando a atualização.

**Erros para tratar:**

- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
resp, err := client.SafeVideo.UpdateMedia(ctx, "med-123", eduzz.UpdateSafeVideoMediaInput{
	Title:       "Aula 01 - Revisada",
	Description: "Apresentacao inicial do modulo.",
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

