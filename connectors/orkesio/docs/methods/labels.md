# Labels (Orkesio SDK para Go)

Criação, listagem, edição, exclusão e sincronização de etiquetas do WhatsApp Business.

### Labels.Create

Cria uma nova etiqueta do WhatsApp Business na caixa de entrada. Nunca é repetida automaticamente.

**Quando usar:** Use para criar uma nova etiqueta de organização no WhatsApp Business.

**Rota da API:** `POST /labels` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *LabelsService) Create(ctx context.Context, params LabelCreateParams) (Label, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Name` | `string` | Sim | Nome de exibição da nova etiqueta. |
| `params.Color` | `*int` | Não | Índice numérico da cor da etiqueta. |

**Retorno:** `(Label, *Response, error)`. Devolve o objeto Label criado com identificador e cor.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da etiqueta. |
| `Name` | `string` | Nome de exibição da etiqueta. |
| `Color` | `int` | Índice numérico da cor no WhatsApp Business. |
| `ColorHex` | `string` | Código hexadecimal da cor (por exemplo, #FF0000). |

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
color := 3
lbl, _, err := client.Labels.Create(ctx, orkesio.LabelCreateParams{
	Name:  "VIP",
	Color: &color,
})
if err != nil {
	return err
}
fmt.Println(lbl.ID, lbl.Name)
```

### Labels.Delete

Exclui permanentemente uma etiqueta do WhatsApp Business. Ação irreversível. Nunca é repetida automaticamente.

**Quando usar:** Use para excluir definitivamente uma etiqueta que não é mais usada no atendimento.

**Rota da API:** `DELETE /labels/{label_id}` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *LabelsService) Delete(ctx context.Context, labelID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `labelID` | `string` | Sim | Identificador da etiqueta a excluir. |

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
if _, err := client.Labels.Delete(ctx, "lbl_exemplo_001"); err != nil {
	return err
}
```

### Labels.List

Lista todas as etiquetas do WhatsApp Business cadastradas na caixa de entrada.

**Quando usar:** Use para listar todas as etiquetas disponíveis antes de filtrar ou etiquetar conversas.

**Rota da API:** `GET /labels/list` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *LabelsService) List(ctx context.Context) ([]Label, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `([]Label, *Response, error)`. Devolve a lista de Label disponíveis e metadados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da etiqueta. |
| `Name` | `string` | Nome de exibição da etiqueta. |
| `Color` | `int` | Índice numérico da cor no WhatsApp Business. |
| `ColorHex` | `string` | Código hexadecimal da cor (por exemplo, #FF0000). |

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
labels, _, err := client.Labels.List(ctx)
if err != nil {
	return err
}
fmt.Println(len(labels))
```

### Labels.Sync

Sincroniza as etiquetas da caixa de entrada com o WhatsApp Business. Nunca é repetida automaticamente.

**Quando usar:** Use quando etiquetas criadas no celular ainda não apareceram na API e precisam ser sincronizadas.

**Rota da API:** `POST /labels/sync` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *LabelsService) Sync(ctx context.Context, params LabelSyncParams) (LabelSyncResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Full` | `*bool` | Não | Quando ligado, faz ressincronização completa com o WhatsApp. |

**Retorno:** `(LabelSyncResult, *Response, error)`. Devolve LabelSyncResult confirmando o disparo da sincronização.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Status` | `string` | Estado textual da sincronização. |
| `Full` | `bool` | Indica se foi solicitada ressincronização completa. |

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
full := false
res, _, err := client.Labels.Sync(ctx, orkesio.LabelSyncParams{Full: &full})
if err != nil {
	return err
}
fmt.Println(res.Status)
```

### Labels.Update

Edita o nome ou a cor de uma etiqueta existente do WhatsApp Business (PUT). Envie os campos desejados para não limpar valores omitidos. Nunca é repetida automaticamente.

**Quando usar:** Use para renomear ou trocar a cor de uma etiqueta existente do WhatsApp Business.

**Rota da API:** `PUT /labels` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *LabelsService) Update(ctx context.Context, params LabelUpdateParams) (Label, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.LabelID` | `string` | Sim | Identificador da etiqueta a atualizar. |
| `params.Name` | `string` | Não | Nome atualizado da etiqueta. |
| `params.Color` | `*int` | Não | Novo índice numérico de cor. |

**Retorno:** `(Label, *Response, error)`. Devolve o objeto Label atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da etiqueta. |
| `Name` | `string` | Nome de exibição da etiqueta. |
| `Color` | `int` | Índice numérico da cor no WhatsApp Business. |
| `ColorHex` | `string` | Código hexadecimal da cor (por exemplo, #FF0000). |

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
color := 5
lbl, _, err := client.Labels.Update(ctx, orkesio.LabelUpdateParams{
	LabelID: "lbl_exemplo_001",
	Name:    "Prioridade Alta",
	Color:   &color,
})
if err != nil {
	return err
}
fmt.Println(lbl.Name)
```

