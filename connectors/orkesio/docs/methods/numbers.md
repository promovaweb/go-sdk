# Numbers (Orkesio SDK para Go)

Verificação se números de telefone estão registrados no WhatsApp e resolução de seus identificadores.

### Numbers.Check

Verifica se os números de telefone informados têm conta ativa no WhatsApp e devolve o identificador pronto para envio. Nunca é repetida automaticamente.

**Quando usar:** Use antes de enviar a primeira mensagem para confirmar se o telefone tem WhatsApp e obter o JID exato.

**Rota da API:** `POST /numbers/check` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *NumbersService) Check(ctx context.Context, params NumbersCheckParams) ([]NumberCheckResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Numbers` | `[]string` | Sim | Lista de números de telefone com código do país. |
| `params.Include` | `[]string` | Não | Campos extras opcionais solicitados (por exemplo, ["about"]). |

**Retorno:** `([]NumberCheckResult, *Response, error)`. Devolve uma lista de NumberCheckResult indicando se cada número está no WhatsApp e seu JID.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Query` | `string` | Número original enviado na consulta. |
| `ID` | `string` | Identificador WhatsApp (JID ou grupo) resolvido pronto para envio. |
| `JID` | `string` | Apelido de compatibilidade para o JID resolvido. |
| `LID` | `string` | Identificador vinculado (LID) do contato, quando conhecido. |
| `OnWhatsApp` | `bool` | Indica se o número tem conta ativa no WhatsApp ou se o grupo existe. |
| `Exists` | `bool` | Campo de compatibilidade indicando se o número existe no WhatsApp. |
| `VerifiedName` | `string` | Nome comercial verificado no WhatsApp Business, quando presente. |
| `GroupName` | `string` | Nome do grupo quando o identificador consultado é um grupo. |
| `Username` | `string` | Identificador @username do contato, quando disponível. |
| `About` | `string` | Texto de recado do perfil (retornado apenas quando include contém "about"). |
| `Error` | `string` | Motivo pelo qual o número não foi encontrado ou não pôde ser verificado. |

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
res, _, err := client.Numbers.Check(ctx, orkesio.NumbersCheckParams{
	Numbers: []string{"5511999990001"},
})
if err != nil {
	return err
}
fmt.Println(len(res))
```

