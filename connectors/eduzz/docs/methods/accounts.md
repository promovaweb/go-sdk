# Accounts (Eduzz SDK para Go)

Consulta ao perfil e aos dados básicos da conta autenticada na plataforma Eduzz.

### Accounts.Me

Consulta o perfil básico do usuário autenticado na conta Eduzz.

**Quando usar:** Use para validar que o token está ativo e identificar nome, e-mail e ID da conta conectada.

**Rota da API:** `GET /accounts/v1/me`

```go
func (s *AccountsService) Me(ctx context.Context) (AccountUser, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |

**Retorno:** `(AccountUser, *Response, error)`. Devolve o usuário autenticado (AccountUser) com ID, nome e e-mail, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da conta na Eduzz. |
| `Name` | `string` | Nome completo do titular da conta. |
| `Email` | `string` | E-mail principal vinculado à conta Eduzz. |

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
me, _, err := client.Accounts.Me(ctx)
if err != nil {
	return err
}
fmt.Println(me.ID, me.Email)
```

