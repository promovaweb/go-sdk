# Server (Orkesio SDK para Go)

Status público de saúde do servidor e operações administrativas globais de reinício e rotação do admintoken.

### Server.Restart

Agenda o reinício da aplicação do servidor Orkesio. Exige admintoken. Atenção: derruba conexões ativas e descarta novas tentativas de webhook que estejam pendentes em memória. Nunca é repetida automaticamente.

**Quando usar:** Use com admintoken em janelas de manutenção quando for necessário reiniciar o servidor Orkesio.

**Rota da API:** `POST /admin/restart` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *ServerService) Restart(ctx context.Context, reason string) (AdminRestartResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `reason` | `string` | Sim | Motivo opcional registrado nos logs do reinício do servidor. |

**Retorno:** `(AdminRestartResult, *Response, error)`. Devolve AdminRestartResult confirmando o agendamento e o atraso em milissegundos.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Success` | `bool` | Indica se o reinício foi agendado com sucesso. |
| `Message` | `string` | Mensagem legível de confirmação. |
| `Reason` | `string` | Motivo informado na solicitação de reinício. |
| `DelayMS` | `int` | Atraso em milissegundos antes de reiniciar o processo. |
| `Timestamp` | `string` | Data e hora em UTC registradas pelo servidor. |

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
res, _, err := client.Server.Restart(ctx, "manutenção programada")
if err != nil {
	return err
}
fmt.Println(res.Success, res.DelayMS)
```

### Server.RotateAdminToken

Gera um novo admintoken global para o servidor Orkesio. Exige o admintoken atual. Ação irreversível: o admintoken anterior deixa de funcionar imediatamente. Nunca é repetida automaticamente.

**Quando usar:** Use com admintoken para substituir imediatamente o segredo administrativo global do servidor.

**Rota da API:** `POST /admin/token/rotate` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *ServerService) RotateAdminToken(ctx context.Context) (AdminTokenRotation, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `(AdminTokenRotation, *Response, error)`. Devolve AdminTokenRotation com o novo segredo em AdminToken e status de sincronização de licença.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Success` | `bool` | Indica se o novo admintoken foi gerado com sucesso. |
| `Message` | `string` | Mensagem legível de confirmação. |
| `AdminToken` | `Secret` | Novo segredo admintoken emitido (o anterior deixa de funcionar imediatamente). |
| `LicenseSyncTriggered` | `bool` | Indica se a sincronização de licença foi iniciada. |
| `LicenseSynced` | `bool` | Indica se a sincronização de licença foi concluída. |
| `Timestamp` | `string` | Data e hora em UTC da rotação. |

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
rot, _, err := client.Server.RotateAdminToken(ctx)
if err != nil {
	return err
}
fmt.Println(rot.Success, rot.Timestamp)
```

### Server.Status

Consulta o estado público de saúde, versão em execução e contagem de caixas de entrada do servidor Orkesio. Rota pública: não envia cabeçalhos de autenticação.

**Quando usar:** Use em probes de monitoramento para conferir se o servidor está de pé, a versão e o total de caixas conectadas.

**Rota da API:** `GET /status` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *ServerService) Status(ctx context.Context) (ServerStatus, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `(ServerStatus, *Response, error)`. Devolve ServerStatus com informações de build, saúde do banco e contagem de caixas de entrada por estado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Info` | `string` | Resumo legível da verificação de saúde. |
| `Build` | `*ServerBuild` | Metadados da versão da API em execução. |
| `InstanceCounts` | `*ServerInstanceCounts` | Contagem de caixas de entrada por estado. |
| `Status` | `*ServerStatusDetail` | Bloco detalhado de saúde do servidor e do banco de dados. |
| `APIUsage` | `*ServerAPIUsage` | Contadores de uso entre API v1 e v2. |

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
st, _, err := client.Server.Status(ctx)
if err != nil {
	return err
}
fmt.Println(st.Info)
```

