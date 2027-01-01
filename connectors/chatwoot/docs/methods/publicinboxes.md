# PublicInboxes (Chatwoot SDK para Go)

Consulta informações públicas de uma caixa de entrada configurada para acesso externo.

### PublicInboxes.Get

Consulta os metadados públicos de uma caixa de entrada pela Client API, como nome, fuso horário, horário de atendimento e se a validação HMAC está ativada.

**Quando usar:** Ao inicializar um chat próprio no frontend ou BFF, para saber se a caixa está em horário de atendimento e se exige HMAC.

**Rota da API:** `GET /public/api/v1/inboxes/{inbox_identifier}`

```go
func (s *PublicInboxesService) Get(ctx context.Context, inboxIdentifier string) (PublicInbox, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `inboxIdentifier` | `string` | Sim | Identificador público da caixa de entrada que você quer consultar. |

**Retorno:** `(PublicInbox, *Response, error)`. Devolve as informações públicas da caixa de entrada, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Identifier` | `string` | Código público que identifica a caixa de entrada na Client API. |
| `Name` | `string` | Nome público da caixa de entrada. |
| `Timezone` | `string` | Fuso horário configurado na caixa de entrada. |
| `WorkingHours` | `[]WorkingHour` | Grade de horários de funcionamento configurada por dia da semana. |
| `WorkingHoursEnabled` | `bool` | Indica se o controle de horário de funcionamento está ativo. |
| `CSATSurveyEnabled` | `bool` | Indica se a caixa de entrada envia pesquisa de satisfação (CSAT) ao encerrar conversas. |
| `GreetingEnabled` | `bool` | Indica se a mensagem automática de boas-vindas está ativa. |
| `IdentityValidationEnabled` | `bool` | Indica se a caixa de entrada exige assinatura HMAC para validar a identidade dos contatos. |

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
public, err := chatwoot.NewPublicClient(
	chatwoot.WithBaseURL("https://chat.example.com"),
)
if err != nil {
	return err
}
inbox, _, err := public.Inboxes.Get(ctx, "inbox-exemplo")
if err != nil {
	return err
}
_ = inbox
```

