# Chatwoot (Orkesio SDK para Go)

Consulta e configuração da integração entre a caixa de entrada da Orkesio e uma instância do Chatwoot.

### Chatwoot.Get

Consulta a configuração atual e o diagnóstico de saúde da integração com o Chatwoot.

**Quando usar:** Use para verificar se a integração com o Chatwoot está ativa e conferir os diagnósticos de conexão e webhook.

**Rota da API:** `GET /integrations/chatwoot` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *ChatwootService) Get(ctx context.Context) (ChatwootConfig, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `(ChatwootConfig, *Response, error)`. Devolve ChatwootConfig com URL, conta, inbox, opções de sincronização e estado da conexão.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Enabled` | `bool` | Indica se a integração com o Chatwoot está ativa. |
| `URL` | `string` | Endereço base da instância do Chatwoot. |
| `AccountID` | `int` | Identificador numérico da conta no Chatwoot. |
| `ChatwootInboxID` | `int` | Identificador numérico da caixa de entrada no Chatwoot. |
| `AccessToken` | `Secret` | Token da API do Chatwoot (mascarado para tokens que não são owner). |
| `IgnoreGroups` | `bool` | Quando ligado, ignora conversas de grupo na sincronização. |
| `SignMessages` | `bool` | Quando ligado, adiciona o nome do atendente antes das mensagens enviadas. |
| `CreateNewConversation` | `bool` | Quando ligado, abre uma nova conversa no Chatwoot após a anterior ser resolvida. |
| `ChatwootInboxName` | `string` | Nome configurado para a caixa de entrada no Chatwoot. |
| `IntegrationStatus` | `*ChatwootIntegrationStatus` | Resultado da verificação de conectividade e configuração no Chatwoot. |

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
cfg, _, err := client.Chatwoot.Get(ctx)
if err != nil {
	return err
}
fmt.Println(cfg.Enabled, cfg.URL)
```

### Chatwoot.Update

Substitui completamente a configuração da integração com o Chatwoot (PUT). Envie todos os campos que deseja manter para evitar limpar opções existentes. Nunca é repetida automaticamente.

**Quando usar:** Use para configurar ou ajustar a ponte entre a caixa de entrada da Orkesio e uma caixa no Chatwoot.

**Rota da API:** `PUT /integrations/chatwoot` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *ChatwootService) Update(ctx context.Context, cfg ChatwootConfig) (ChatwootConfig, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `cfg.Enabled` | `bool` | Não | Indica se a integração com o Chatwoot está ativa. |
| `cfg.URL` | `string` | Não | Endereço base da instância do Chatwoot. |
| `cfg.AccountID` | `int` | Não | Identificador numérico da conta no Chatwoot. |
| `cfg.ChatwootInboxID` | `int` | Não | Identificador numérico da caixa de entrada no Chatwoot. |
| `cfg.AccessToken` | `Secret` | Não | Token da API do Chatwoot (mascarado para tokens que não são owner). |
| `cfg.IgnoreGroups` | `bool` | Não | Quando ligado, ignora conversas de grupo na sincronização. |
| `cfg.SignMessages` | `bool` | Não | Quando ligado, adiciona o nome do atendente antes das mensagens enviadas. |
| `cfg.CreateNewConversation` | `bool` | Não | Quando ligado, abre uma nova conversa no Chatwoot após a anterior ser resolvida. |
| `cfg.ChatwootInboxName` | `string` | Não | Nome configurado para a caixa de entrada no Chatwoot. |
| `cfg.IntegrationStatus.Status` | `string` | Não | Situação geral da verificação ("ok", "warning", "error", "timeout" ou "disabled"). |
| `cfg.IntegrationStatus.ConnectionOK` | `bool` | Não | Indica se o servidor Chatwoot respondeu. |
| `cfg.IntegrationStatus.CredentialsOK` | `bool` | Não | Indica se o token de acesso foi aceito pelo Chatwoot. |
| `cfg.IntegrationStatus.ChatwootInboxExists` | `bool` | Não | Indica se a caixa de entrada configurada foi encontrada no Chatwoot. |
| `cfg.IntegrationStatus.ChatwootInboxName` | `string` | Não | Nome da caixa de entrada observado no servidor remoto. |
| `cfg.IntegrationStatus.WebhookConfigured` | `bool` | Não | Indica se o webhook está configurado corretamente no Chatwoot. |
| `cfg.IntegrationStatus.WebhookURL` | `string` | Não | URL de webhook atualmente cadastrada no Chatwoot. |
| `cfg.IntegrationStatus.ExpectedWebhookURL` | `string` | Não | URL de webhook esperada pela Orkesio. |
| `cfg.IntegrationStatus.ErrorMessage` | `string` | Não | Mensagem de erro retornada durante a verificação. |
| `cfg.IntegrationStatus.Details` | `[]string` | Não | Lista de mensagens de diagnóstico detalhadas. |
| `cfg.IntegrationStatus.Message` | `string` | Não | Resumo legível da saúde da integração. |

**Retorno:** `(ChatwootConfig, *Response, error)`. Devolve ChatwootConfig salvo e o estado de verificação da integração.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Enabled` | `bool` | Indica se a integração com o Chatwoot está ativa. |
| `URL` | `string` | Endereço base da instância do Chatwoot. |
| `AccountID` | `int` | Identificador numérico da conta no Chatwoot. |
| `ChatwootInboxID` | `int` | Identificador numérico da caixa de entrada no Chatwoot. |
| `AccessToken` | `Secret` | Token da API do Chatwoot (mascarado para tokens que não são owner). |
| `IgnoreGroups` | `bool` | Quando ligado, ignora conversas de grupo na sincronização. |
| `SignMessages` | `bool` | Quando ligado, adiciona o nome do atendente antes das mensagens enviadas. |
| `CreateNewConversation` | `bool` | Quando ligado, abre uma nova conversa no Chatwoot após a anterior ser resolvida. |
| `ChatwootInboxName` | `string` | Nome configurado para a caixa de entrada no Chatwoot. |
| `IntegrationStatus` | `*ChatwootIntegrationStatus` | Resultado da verificação de conectividade e configuração no Chatwoot. |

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
cfg, _, err := client.Chatwoot.Update(ctx, orkesio.ChatwootConfig{
	Enabled:         true,
	URL:             "https://chatwoot.example.com",
	AccountID:       1,
	ChatwootInboxID: 2,
	AccessToken:     orkesio.NewSecret("cw_token_exemplo"),
	IgnoreGroups:    true,
})
if err != nil {
	return err
}
fmt.Println(cfg.Enabled)
```

