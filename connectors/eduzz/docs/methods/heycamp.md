# HeyCamp (Eduzz SDK para Go)

HeyCamp é a plataforma de comunidades da Eduzz; este serviço gerencia comunidades, espaços, membros, convites, publicações, comentários e métricas de engajamento.

### HeyCamp.BulkDeleteMembers

Remove membros em lote da comunidade HeyCamp. Atenção: exclusão em massa irreversível que nunca repete automaticamente.

**Quando usar:** Use apenas em rotinas controladas de limpeza de membros.

**Rota da API:** `DELETE /heycamp/v1/members/bulk`

```go
func (s *HeyCampService) BulkDeleteMembers(ctx context.Context) (StatusMessage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |

**Retorno:** `(StatusMessage, *Response, error)`. Devolve a mensagem de confirmação da exclusão em lote (StatusMessage) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Code` | `int` | Código de retorno devolvido pelo endpoint, quando presente. |
| `Message` | `string` | Mensagem textual confirmando o resultado da operação. |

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
msg, _, err := client.HeyCamp.BulkDeleteMembers(ctx)
if err != nil {
	return err
}
fmt.Println(msg.Message)
```

### HeyCamp.CreateInvitation

Cria um convite de acesso para uma comunidade e espaço no HeyCamp. Atenção: pode enviar e-mail de convite ao destinatário final e não repete automaticamente.

**Quando usar:** Use ao liberar entrada de um novo participante ou aluno na comunidade.

**Rota da API:** `POST /heycamp/v1/invitations`

```go
func (s *HeyCampService) CreateInvitation(ctx context.Context, in CreateHeyCampInvitationInput) (HeyCampInvitation, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `in.CommunityID` | `int64` | Sim | Identificador numérico da comunidade de destino. |
| `in.SpaceID` | `int64` | Sim | Identificador numérico do espaço liberado no convite. |
| `in.Email` | `string` | Sim | E-mail da pessoa convidada. |

**Retorno:** `(HeyCampInvitation, *Response, error)`. Devolve o convite criado (HeyCampInvitation) com identificador e link de convite, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador único do convite. |
| `Email` | `string` | E-mail da pessoa convidada. |
| `InvitedBy` | `int64` | Identificação de quem emitiu o convite. |
| `CreatedAt` | `string` | Data e hora de criação do convite. |
| `RedeemedAt` | `string` | Data e hora em que o convite foi aceito, quando resgatado. |
| `InvitationURL` | `string` | Link único para o convidado aceitar e entrar na comunidade. |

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
inv, _, err := client.HeyCamp.CreateInvitation(ctx, eduzz.CreateHeyCampInvitationInput{
	CommunityID: 123,
	SpaceID:     456,
	Email:       "maria@example.com",
})
if err != nil {
	return err
}
fmt.Println(inv.ID, inv.InvitationURL)
```

### HeyCamp.DeleteMember

Remove permanentemente um membro de uma comunidade no HeyCamp. Esta ação não pode ser desfeita e não repete automaticamente.

**Quando usar:** Use para revogar o acesso de um membro específico na comunidade.

**Rota da API:** `DELETE /heycamp/v1/members/{memberId}/community/{communityId}`

```go
func (s *HeyCampService) DeleteMember(ctx context.Context, memberID, communityID string) (StatusMessage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `memberID` | `string` | Sim | Identificador do membro na comunidade HeyCamp. |
| `communityID` | `string` | Sim | Identificador da comunidade no HeyCamp. |

**Retorno:** `(StatusMessage, *Response, error)`. Devolve a mensagem de confirmação (StatusMessage) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Code` | `int` | Código de retorno devolvido pelo endpoint, quando presente. |
| `Message` | `string` | Mensagem textual confirmando o resultado da operação. |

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
msg, _, err := client.HeyCamp.DeleteMember(ctx, "mem-456", "com-123")
if err != nil {
	return err
}
fmt.Println(msg.Message)
```

### HeyCamp.GetMember

Consulta os dados completos de um membro específico em uma comunidade do HeyCamp.

**Quando usar:** Use quando já possui o identificador do membro e precisa ver e-mail, origem e redes sociais.

**Rota da API:** `GET /heycamp/v1/members/{memberId}/community/{communityId}`

```go
func (s *HeyCampService) GetMember(ctx context.Context, memberID, communityID string) (HeyCampMember, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `memberID` | `string` | Sim | Identificador do membro na comunidade HeyCamp. |
| `communityID` | `string` | Sim | Identificador da comunidade no HeyCamp. |

**Retorno:** `(HeyCampMember, *Response, error)`. Devolve o perfil do membro (HeyCampMember) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador único do membro na comunidade. |
| `Email` | `string` | E-mail do membro. |
| `Name` | `string` | Nome exibido pelo membro. |
| `CreatedAt` | `string` | Data e hora em que o membro ingressou. |
| `DeletedAt` | `string` | Data e hora de remoção do membro, se foi excluído. |
| `Origin` | `string` | Canal ou origem pela qual o membro entrou na comunidade. |
| `ReferrerURL` | `string` | Endereço de referência da origem de entrada, quando houver. |
| `SocialMedias` | `*HeyCampSocialMedias` | Perfis de redes sociais informados pelo membro. |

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
m, _, err := client.HeyCamp.GetMember(ctx, "mem-456", "com-123")
if err != nil {
	return err
}
fmt.Println(m.Name, m.Email)
```

### HeyCamp.GetPost

Consulta os detalhes completos de uma publicação específica em uma comunidade do HeyCamp.

**Quando usar:** Use quando já possui o identificador da publicação e quer ler conteúdo, tags e totais.

**Rota da API:** `GET /heycamp/v1/posts/{postId}/community/{communityId}`

```go
func (s *HeyCampService) GetPost(ctx context.Context, postID, communityID string) (HeyCampPost, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `postID` | `string` | Sim | Identificador da publicação no HeyCamp. |
| `communityID` | `string` | Sim | Identificador da comunidade no HeyCamp. |

**Retorno:** `(HeyCampPost, *Response, error)`. Devolve a publicação completa (HeyCampPost) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador único da publicação. |
| `Title` | `string` | Título da publicação. |
| `Content` | `string` | Corpo textual ou HTML da publicação. |
| `CreatedAt` | `string` | Data e hora de publicação. |
| `UpdatedAt` | `string` | Data e hora da última edição. |
| `TotalComments` | `int` | Quantidade acumulada de comentários na publicação. |
| `TotalLikes` | `int` | Quantidade acumulada de curtidas na publicação. |
| `Member` | `HeyCampMemberRef` | Autor da publicação. |
| `Space` | `HeyCampSpace` | Espaço da comunidade onde a postagem foi publicada. |
| `Tags` | `[]string` | Etiquetas de assunto associadas à publicação. |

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
post, _, err := client.HeyCamp.GetPost(ctx, "post-789", "com-123")
if err != nil {
	return err
}
fmt.Println(post.Title, post.TotalLikes)
```

### HeyCamp.ListInvitations

Lista uma página de convites emitidos para uma comunidade no HeyCamp, com filtro por status.

**Quando usar:** Use para acompanhar convites pendentes ou já aceitos na comunidade.

**Rota da API:** `GET /heycamp/v1/invitations/{communityId}`

```go
func (s *HeyCampService) ListInvitations(ctx context.Context, communityID string, opts ListHeyCampInvitationsOptions) (Page[HeyCampInvitation], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `communityID` | `string` | Sim | Identificador da comunidade no HeyCamp. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |
| `opts.Status` | `string` | Não | Filtra convites pela situação (como pendente ou aceito). |

**Retorno:** `(Page[HeyCampInvitation], *Response, error)`. Devolve uma página de convites (HeyCampInvitation) com link e data de resgate, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Pages` | `int` | Quantidade total de páginas disponíveis. |
| `Page` | `int` | Número da página atual. |
| `ItemsPerPage` | `int` | Limite de registros por página aplicado. |
| `TotalItems` | `int` | Total geral de registros encontrados. |
| `Items` | `[]T` | Lista de registros retornados nesta página. |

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
page, _, err := client.HeyCamp.ListInvitations(ctx, "com-123", eduzz.ListHeyCampInvitationsOptions{Status: "pending"})
if err != nil {
	return err
}
fmt.Println(page.TotalItems)
```

### HeyCamp.ListMemberComments

Lista uma página do ranking de membros por quantidade de comentários na comunidade HeyCamp.

**Quando usar:** Use para identificar os participantes mais ativos em discussões nos últimos dias.

**Rota da API:** `GET /heycamp/v1/members/community/{communityId}/comments`

```go
func (s *HeyCampService) ListMemberComments(ctx context.Context, communityID string, opts ListHeyCampEngagementOptions) (Page[HeyCampMemberEngagement], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `communityID` | `string` | Sim | Identificador da comunidade no HeyCamp. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |
| `opts.Days` | `int` | Não | Quantidade de dias retroativos usada para somar o engajamento. |

**Retorno:** `(Page[HeyCampMemberEngagement], *Response, error)`. Devolve uma página de engajamento por membro (HeyCampMemberEngagement) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Pages` | `int` | Quantidade total de páginas disponíveis. |
| `Page` | `int` | Número da página atual. |
| `ItemsPerPage` | `int` | Limite de registros por página aplicado. |
| `TotalItems` | `int` | Total geral de registros encontrados. |
| `Items` | `[]T` | Lista de registros retornados nesta página. |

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
page, _, err := client.HeyCamp.ListMemberComments(ctx, "com-123", eduzz.ListHeyCampEngagementOptions{Days: 30})
if err != nil {
	return err
}
fmt.Println(page.TotalItems)
```

### HeyCamp.ListMemberLikes

Lista uma página do ranking de membros por quantidade de curtidas na comunidade HeyCamp.

**Quando usar:** Use para medir engajamento dos membros por curtidas em um intervalo de dias.

**Rota da API:** `GET /heycamp/v1/members/community/{communityId}/likes`

```go
func (s *HeyCampService) ListMemberLikes(ctx context.Context, communityID string, opts ListHeyCampEngagementOptions) (Page[HeyCampMemberEngagement], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `communityID` | `string` | Sim | Identificador da comunidade no HeyCamp. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |
| `opts.Days` | `int` | Não | Quantidade de dias retroativos usada para somar o engajamento. |

**Retorno:** `(Page[HeyCampMemberEngagement], *Response, error)`. Devolve uma página de engajamento por membro (HeyCampMemberEngagement) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Pages` | `int` | Quantidade total de páginas disponíveis. |
| `Page` | `int` | Número da página atual. |
| `ItemsPerPage` | `int` | Limite de registros por página aplicado. |
| `TotalItems` | `int` | Total geral de registros encontrados. |
| `Items` | `[]T` | Lista de registros retornados nesta página. |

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
page, _, err := client.HeyCamp.ListMemberLikes(ctx, "com-123", eduzz.ListHeyCampEngagementOptions{Days: 30})
if err != nil {
	return err
}
fmt.Println(page.TotalItems)
```

### HeyCamp.ListMembers

Lista uma página de membros de uma comunidade no HeyCamp com filtros por status e período.

**Quando usar:** Use para consultar quem participa da comunidade e obter o identificador de cada membro.

**Rota da API:** `GET /heycamp/v1/members/community/{communityId}`

```go
func (s *HeyCampService) ListMembers(ctx context.Context, communityID string, opts ListHeyCampMembersOptions) (Page[HeyCampMember], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `communityID` | `string` | Sim | Identificador da comunidade no HeyCamp. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |
| `opts.StartDate` | `time.Time` | Não | Data inicial de entrada do membro. |
| `opts.EndDate` | `time.Time` | Não | Data final de entrada do membro. |
| `opts.Status` | `string` | Não | Filtra membros pela situação na comunidade. |

**Retorno:** `(Page[HeyCampMember], *Response, error)`. Devolve uma página de membros da comunidade (HeyCampMember) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Pages` | `int` | Quantidade total de páginas disponíveis. |
| `Page` | `int` | Número da página atual. |
| `ItemsPerPage` | `int` | Limite de registros por página aplicado. |
| `TotalItems` | `int` | Total geral de registros encontrados. |
| `Items` | `[]T` | Lista de registros retornados nesta página. |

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
page, _, err := client.HeyCamp.ListMembers(ctx, "com-123", eduzz.ListHeyCampMembersOptions{Status: "active"})
if err != nil {
	return err
}
fmt.Println(page.TotalItems)
```

### HeyCamp.ListPostComments

Lista os comentários e respostas publicados em uma postagem da comunidade HeyCamp.

**Quando usar:** Use para exibir a conversa completa de uma publicação ou moderar respostas.

**Rota da API:** `GET /heycamp/v1/comments/on-post/{postId}/community/{communityId}`

```go
func (s *HeyCampService) ListPostComments(ctx context.Context, postID, communityID string) (HeyCampPostComments, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `postID` | `string` | Sim | Identificador da publicação no HeyCamp. |
| `communityID` | `string` | Sim | Identificador da comunidade no HeyCamp. |

**Retorno:** `(HeyCampPostComments, *Response, error)`. Devolve o cabeçalho da publicação junto das listas de comentários e respostas (HeyCampPostComments) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador da publicação. |
| `Title` | `string` | Título da publicação. |
| `CreatedAt` | `string` | Data e hora de publicação. |
| `Member` | `HeyCampMemberRef` | Autor da publicação. |
| `Comments` | `[]HeyCampCommentEntry` | Comentários de primeiro nível publicados na postagem. |
| `Replies` | `[]HeyCampCommentEntry` | Respostas aninhadas vinculadas aos comentários. |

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
res, _, err := client.HeyCamp.ListPostComments(ctx, "post-789", "com-123")
if err != nil {
	return err
}
fmt.Println(len(res.Comments))
```

### HeyCamp.ListPosts

Lista uma página de publicações de uma comunidade no HeyCamp.

**Quando usar:** Use para exibir o feed da comunidade ou localizar publicações específicas.

**Rota da API:** `GET /heycamp/v1/posts/community/{communityId}`

```go
func (s *HeyCampService) ListPosts(ctx context.Context, communityID string, opts PageOptions) (Page[HeyCampPost], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `communityID` | `string` | Sim | Identificador da comunidade no HeyCamp. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |

**Retorno:** `(Page[HeyCampPost], *Response, error)`. Devolve uma página de publicações (HeyCampPost) com autor, espaço, curtidas e comentários, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Pages` | `int` | Quantidade total de páginas disponíveis. |
| `Page` | `int` | Número da página atual. |
| `ItemsPerPage` | `int` | Limite de registros por página aplicado. |
| `TotalItems` | `int` | Total geral de registros encontrados. |
| `Items` | `[]T` | Lista de registros retornados nesta página. |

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
page, _, err := client.HeyCamp.ListPosts(ctx, "com-123", eduzz.PageOptions{Page: 1, ItemsPerPage: 20})
if err != nil {
	return err
}
fmt.Println(page.TotalItems)
```

### HeyCamp.ListSpaces

Lista uma página de espaços dentro de uma comunidade no HeyCamp.

**Quando usar:** Use para descobrir os espaços disponíveis e seus IDs antes de criar convites ou consultar publicações.

**Rota da API:** `GET /heycamp/v1/spaces/community/{communityId}`

```go
func (s *HeyCampService) ListSpaces(ctx context.Context, communityID string, opts PageOptions) (Page[HeyCampSpace], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `communityID` | `string` | Sim | Identificador da comunidade no HeyCamp. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |

**Retorno:** `(Page[HeyCampSpace], *Response, error)`. Devolve uma página de espaços da comunidade (HeyCampSpace) com indicador de privacidade e metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Pages` | `int` | Quantidade total de páginas disponíveis. |
| `Page` | `int` | Número da página atual. |
| `ItemsPerPage` | `int` | Limite de registros por página aplicado. |
| `TotalItems` | `int` | Total geral de registros encontrados. |
| `Items` | `[]T` | Lista de registros retornados nesta página. |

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
page, _, err := client.HeyCamp.ListSpaces(ctx, "com-123", eduzz.PageOptions{Page: 1, ItemsPerPage: 20})
if err != nil {
	return err
}
fmt.Println(page.TotalItems)
```

### HeyCamp.TopCommentedPosts

Lista as publicações mais comentadas de uma comunidade HeyCamp em um período de dias.

**Quando usar:** Use para descobrir os temas que mais geram discussão na comunidade.

**Rota da API:** `GET /heycamp/v1/posts/community/{communityId}/top/commented`

```go
func (s *HeyCampService) TopCommentedPosts(ctx context.Context, communityID string, opts HeyCampDaysOptions) (ItemsEnvelope[HeyCampPost], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `communityID` | `string` | Sim | Identificador da comunidade no HeyCamp. |
| `opts.Days` | `int` | Não | Quantidade de dias retroativos considerada no cálculo. |

**Retorno:** `(ItemsEnvelope[HeyCampPost], *Response, error)`. Devolve o envelope com as publicações mais comentadas (ItemsEnvelope[HeyCampPost]) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Lista de registros retornados pelo endpoint. |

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
res, _, err := client.HeyCamp.TopCommentedPosts(ctx, "com-123", eduzz.HeyCampDaysOptions{Days: 30})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### HeyCamp.TopLikedPosts

Lista as publicações mais curtidas de uma comunidade HeyCamp em um período de dias.

**Quando usar:** Use para destacar conteúdos populares no painel da comunidade.

**Rota da API:** `GET /heycamp/v1/posts/community/{communityId}/top/liked`

```go
func (s *HeyCampService) TopLikedPosts(ctx context.Context, communityID string, opts HeyCampDaysOptions) (ItemsEnvelope[HeyCampPost], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `communityID` | `string` | Sim | Identificador da comunidade no HeyCamp. |
| `opts.Days` | `int` | Não | Quantidade de dias retroativos considerada no cálculo. |

**Retorno:** `(ItemsEnvelope[HeyCampPost], *Response, error)`. Devolve o envelope com as publicações mais curtidas (ItemsEnvelope[HeyCampPost]) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Lista de registros retornados pelo endpoint. |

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
res, _, err := client.HeyCamp.TopLikedPosts(ctx, "com-123", eduzz.HeyCampDaysOptions{Days: 30})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### HeyCamp.TotalPostComments

Retorna a contagem total de comentários feitos nas publicações da comunidade HeyCamp no período escolhido.

**Quando usar:** Use para acompanhar a evolução do engajamento da comunidade em relatórios.

**Rota da API:** `GET /heycamp/v1/posts/community/{communityId}/total/comments`

```go
func (s *HeyCampService) TotalPostComments(ctx context.Context, communityID string, opts HeyCampDaysOptions) (HeyCampTotalComments, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `communityID` | `string` | Sim | Identificador da comunidade no HeyCamp. |
| `opts.Days` | `int` | Não | Quantidade de dias retroativos considerada no cálculo. |

**Retorno:** `(HeyCampTotalComments, *Response, error)`. Devolve o total de comentários no período (HeyCampTotalComments) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `TotalComments` | `int` | Número total de comentários registrados no período consultado. |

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
res, _, err := client.HeyCamp.TotalPostComments(ctx, "com-123", eduzz.HeyCampDaysOptions{Days: 30})
if err != nil {
	return err
}
fmt.Println(res.TotalComments)
```

### HeyCamp.UpdateMember

Atualiza o e-mail ou as redes sociais de um membro no HeyCamp. Não repete automaticamente em falha.

**Quando usar:** Use para sincronizar alterações cadastrais de um membro com a comunidade.

**Rota da API:** `PUT /heycamp/v1/members/{memberId}`

```go
func (s *HeyCampService) UpdateMember(ctx context.Context, memberID string, in UpdateHeyCampMemberInput) (HeyCampMember, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `memberID` | `string` | Sim | Identificador do membro na comunidade HeyCamp. |
| `in.Email` | `string` | Sim | Novo e-mail do membro na comunidade. |
| `in.SocialMedias.Instagram` | `string` | Sim | Arroba ou link da conta do membro no Instagram. |
| `in.SocialMedias.Facebook` | `string` | Sim | Página ou identificador público do membro no Facebook. |
| `in.SocialMedias.LinkedIn` | `string` | Sim | Link do perfil profissional do membro no LinkedIn. |
| `in.SocialMedias.X` | `string` | Sim | Nome de usuário do membro na rede X. |

**Retorno:** `(HeyCampMember, *Response, error)`. Devolve o perfil atualizado do membro (HeyCampMember) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador único do membro na comunidade. |
| `Email` | `string` | E-mail do membro. |
| `Name` | `string` | Nome exibido pelo membro. |
| `CreatedAt` | `string` | Data e hora em que o membro ingressou. |
| `DeletedAt` | `string` | Data e hora de remoção do membro, se foi excluído. |
| `Origin` | `string` | Canal ou origem pela qual o membro entrou na comunidade. |
| `ReferrerURL` | `string` | Endereço de referência da origem de entrada, quando houver. |
| `SocialMedias` | `*HeyCampSocialMedias` | Perfis de redes sociais informados pelo membro. |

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
m, _, err := client.HeyCamp.UpdateMember(ctx, "mem-456", eduzz.UpdateHeyCampMemberInput{
	Email: "maria@example.com",
})
if err != nil {
	return err
}
fmt.Println(m.ID, m.Email)
```

