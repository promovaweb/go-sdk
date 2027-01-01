# SMSTemplates (Brevo SDK para Go)

Lista modelos de mensagem SMS salvos na conta Brevo.

### SMSTemplates.List

Lista todos os modelos (templates) de SMS transacional cadastrados na conta.

**Quando usar:** Para descobrir os identificadores e conteúdos dos modelos de SMS transacional disponíveis antes de automatizar disparos.

**Rota da API:** `GET /transactionalSMS/templates`

```go
func (s *SMSTemplatesService) List(ctx context.Context, opts *SMSTemplateListOptions) (SMSTemplateListResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de modelos de SMS retornados por consulta. |
| `opts.Offset` | `*int64` | Não | Índice inicial usado para paginar a lista de modelos de SMS. |
| `opts.Sort` | `string` | Não | Ordem de classificação aplicada à listagem de modelos. |

**Retorno:** `(SMSTemplateListResult, *Response, error)`. Devolve a lista de modelos de SMS (SMSTemplateListResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Count` | `int64` | Quantidade total de modelos de SMS transacionais encontrados. |
| `Templates` | `[]SMSTemplateListResultTemplateItem` | Lista com os detalhes de cada modelo de SMS disponível. |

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
out, _, err := client.SMSTemplates.List(ctx, &brevo.SMSTemplateListOptions{
	Limit: &limit,
	Sort:  "desc",
})
if err != nil {
	return err
}
fmt.Println(out)
```

