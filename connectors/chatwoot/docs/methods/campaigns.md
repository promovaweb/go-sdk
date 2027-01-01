# Campaigns (Chatwoot SDK para Go)

Cria, lista, atualiza e remove campanhas proativas enviadas a contatos.

### Campaigns.Create

Cria uma campanha de mensagens na conta. Atenção: campanhas ativas enviam mensagens diretamente a clientes finais externos. Por isso, esta operação não é repetida automaticamente em caso de falha.

**Quando usar:** Para agendar ou ativar pelo backend um disparo proativo em uma caixa de entrada específica, como avisos no widget do site.

**Rota da API:** `POST /api/v1/accounts/{account_id}/campaigns`

```go
func (s *CampaignsService) Create(ctx context.Context, accountID int64, in CampaignCreate) (Campaign, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `in.Title` | `string` | Sim | Título de identificação da campanha no painel do Chatwoot. |
| `in.Description` | `*string` | Não | Descrição interna opcional sobre o objetivo da campanha. |
| `in.Message` | `string` | Sim | Texto da mensagem entregue aos clientes alcançados pela campanha. |
| `in.InboxID` | `int64` | Sim | Identificador numérico da caixa de entrada usada para enviar a campanha. |
| `in.SenderID` | `*int64` | Não | Identificador numérico opcional do agente exibido como remetente da campanha. |
| `in.Enabled` | `*bool` | Não | Quando ligado (true), ativa a campanha para disparar mensagens aos contatos; quando desligado (false), cria a campanha inativa. |
| `in.ScheduledAt` | `*int64` | Não | Timestamp Unix em segundos que define quando uma campanha pontual deve ser disparada. |
| `in.Audience.ID` | `int64` | Sim | Identificador numérico da etiqueta ou segmento usado para escolher quem recebe a campanha. |
| `in.Audience.Type` | `string` | Sim | Tipo do recurso de audiência usado no filtro (por exemplo, Label). |
| `in.TriggerRules.URL` | `string` | Não | URL da página do site que ativa o disparo de uma campanha contínua. |
| `in.TriggerRules.TimeOnPage` | `int` | Não | Tempo em segundos que o visitante precisa permanecer na página antes de a campanha disparar. |
| `in.TemplateParams.Name` | `string` | Sim | Nome exato do modelo aprovado no WhatsApp. |
| `in.TemplateParams.Category` | `string` | Não | Categoria do modelo de WhatsApp aprovado (por exemplo, UTILITY ou MARKETING). |
| `in.TemplateParams.Language` | `string` | Sim | Código de idioma BCP-47 do modelo de WhatsApp (por exemplo, pt_BR). |
| `in.TemplateParams.Namespace` | `string` | Não | Namespace opcional do modelo no provedor de WhatsApp. |
| `in.TemplateParams.ContentMode` | `*string` | Não | Modo opcional de renderização do conteúdo do modelo de WhatsApp. |
| `in.TemplateParams.ProcessedParams.Body` | `map[string]string` | Não | Mapa de variáveis do corpo do modelo (por exemplo, chaves 1 e 2) com os textos finais. |
| `in.TemplateParams.ProcessedParams.Header.MediaType` | `string` | Não | Tipo da mídia exibida no cabeçalho do modelo: image, video ou document. |
| `in.TemplateParams.ProcessedParams.Header.MediaURL` | `string` | Não | URL pública do arquivo de mídia usado no cabeçalho do modelo. |
| `in.TemplateParams.ProcessedParams.Buttons.Type` | `string` | Não | Tipo de parâmetro do botão interativo (por exemplo, url ou copy_code). |
| `in.TemplateParams.ProcessedParams.Buttons.Parameter` | `string` | Não | Valor dinâmico preenchido no botão interativo do modelo. |
| `in.TemplateParams.ProcessedParams.Footer` | `map[string]string` | Não | Mapa de variáveis opcionais preenchidas no rodapé do modelo. |
| `in.TriggerOnlyDuringBusinessHours` | `*bool` | Não | Quando ligado (true), restringe o disparo de campanhas contínuas ao horário comercial. |

**Retorno:** `(Campaign, *Response, error)`. Devolve a campanha criada em Campaign, os metadados da resposta HTTP e um erro se a criação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica a campanha. |
| `AccountID` | `int64` | Identificador da conta dona da campanha. |
| `Title` | `string` | Título identificador da campanha no painel. |
| `Description` | `string` | Texto explicando o objetivo da campanha. |
| `Message` | `string` | Conteúdo da mensagem enviada aos contatos que atendem aos critérios da campanha. |
| `Enabled` | `bool` | Indica se a campanha está habilitada para disparos. |
| `CampaignType` | `string` | Modalidade da campanha: contínua ("ongoing") ou disparo único agendado ("one_off"). |
| `CampaignStatus` | `string` | Estado de execução da campanha ("active" enquanto ativa ou "completed" quando concluída). |
| `Inbox` | `*Inbox` | Dados da caixa de entrada usada para enviar as mensagens da campanha. |
| `Audience` | `[]CampaignAudienceItem` | Lista de etiquetas ou segmentos que definem os contatos destinatários. |
| `TriggerRules` | `*CampaignTriggerRules` | Condições de página e tempo de permanência que acionam campanhas contínuas no site. |
| `Sender` | `*Agent` | Dados do agente exibido como remetente da campanha, quando definido. |
| `TemplateParams` | `*TemplateParams` | Parâmetros de modelo (template) usados quando a campanha dispara pelo WhatsApp. |
| `ScheduledAt` | `Timestamp` | Data e hora programadas para iniciar uma campanha de disparo único. |
| `StartedAt` | `Timestamp` | Data e hora em que a campanha começou a ser executada. |
| `CompletedAt` | `Timestamp` | Data e hora em que uma campanha pontual terminou de ser executada. |
| `TriggerOnlyDuringBusinessHours` | `bool` | Quando verdadeiro, dispara campanhas contínuas somente dentro do horário comercial da caixa de entrada. |
| `CreatedAt` | `Timestamp` | Data e hora em que a campanha foi criada. |
| `UpdatedAt` | `Timestamp` | Data e hora da última alteração feita na campanha. |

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
enabled := false
campaign, _, err := client.Campaigns.Create(ctx, 1, chatwoot.CampaignCreate{
	Title:   "Boas-vindas no site",
	Message: "Olá! Precisa de ajuda com seu pedido?",
	InboxID: 10,
	Enabled: &enabled,
	TriggerRules: &chatwoot.CampaignTriggerRules{
		URL:        "https://app.example.com/precos",
		TimeOnPage: 15,
	},
})
if err != nil {
	return err
}
_ = campaign
```

### Campaigns.Delete

Exclui permanentemente uma campanha da conta. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.

**Quando usar:** Após encerrar uma ação promocional ou sazonal que não será reaproveitada na conta.

**Rota da API:** `DELETE /api/v1/accounts/{account_id}/campaigns/{id}`

```go
func (s *CampaignsService) Delete(ctx context.Context, accountID, campaignID int64) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `campaignID` | `int64` | Sim | Identificador numérico positivo da campanha que será excluída. |

**Retorno:** `(*Response, error)`. Devolve os metadados da resposta HTTP e um erro se a exclusão falhar.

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
if _, err := client.Campaigns.Delete(ctx, 1, 42); err != nil {
	return err
}
```

### Campaigns.Get

Consulta os detalhes, audiência, regras de disparo e agendamento de uma campanha específica da conta.

**Quando usar:** Para conferir o agendamento, o texto e o estado de execução de uma campanha antes de liberá-la ou gerar relatórios.

**Rota da API:** `GET /api/v1/accounts/{account_id}/campaigns/{id}`

```go
func (s *CampaignsService) Get(ctx context.Context, accountID, campaignID int64) (Campaign, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `campaignID` | `int64` | Sim | Identificador numérico positivo da campanha a consultar. |

**Retorno:** `(Campaign, *Response, error)`. Devolve a campanha em Campaign, os metadados da resposta HTTP e um erro se a consulta falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica a campanha. |
| `AccountID` | `int64` | Identificador da conta dona da campanha. |
| `Title` | `string` | Título identificador da campanha no painel. |
| `Description` | `string` | Texto explicando o objetivo da campanha. |
| `Message` | `string` | Conteúdo da mensagem enviada aos contatos que atendem aos critérios da campanha. |
| `Enabled` | `bool` | Indica se a campanha está habilitada para disparos. |
| `CampaignType` | `string` | Modalidade da campanha: contínua ("ongoing") ou disparo único agendado ("one_off"). |
| `CampaignStatus` | `string` | Estado de execução da campanha ("active" enquanto ativa ou "completed" quando concluída). |
| `Inbox` | `*Inbox` | Dados da caixa de entrada usada para enviar as mensagens da campanha. |
| `Audience` | `[]CampaignAudienceItem` | Lista de etiquetas ou segmentos que definem os contatos destinatários. |
| `TriggerRules` | `*CampaignTriggerRules` | Condições de página e tempo de permanência que acionam campanhas contínuas no site. |
| `Sender` | `*Agent` | Dados do agente exibido como remetente da campanha, quando definido. |
| `TemplateParams` | `*TemplateParams` | Parâmetros de modelo (template) usados quando a campanha dispara pelo WhatsApp. |
| `ScheduledAt` | `Timestamp` | Data e hora programadas para iniciar uma campanha de disparo único. |
| `StartedAt` | `Timestamp` | Data e hora em que a campanha começou a ser executada. |
| `CompletedAt` | `Timestamp` | Data e hora em que uma campanha pontual terminou de ser executada. |
| `TriggerOnlyDuringBusinessHours` | `bool` | Quando verdadeiro, dispara campanhas contínuas somente dentro do horário comercial da caixa de entrada. |
| `CreatedAt` | `Timestamp` | Data e hora em que a campanha foi criada. |
| `UpdatedAt` | `Timestamp` | Data e hora da última alteração feita na campanha. |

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
campaign, _, err := client.Campaigns.Get(ctx, 1, 42)
if err != nil {
	return err
}
_ = campaign
```

### Campaigns.List

Lista todas as campanhas cadastradas na conta.

**Quando usar:** Para montar um painel de acompanhamento das campanhas configuradas na conta e verificar quais estão ativas.

**Rota da API:** `GET /api/v1/accounts/{account_id}/campaigns`

```go
func (s *CampaignsService) List(ctx context.Context, accountID int64) ([]Campaign, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |

**Retorno:** `([]Campaign, *Response, error)`. Devolve a lista de campanhas em []Campaign, os metadados da resposta HTTP e um erro se a listagem falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica a campanha. |
| `AccountID` | `int64` | Identificador da conta dona da campanha. |
| `Title` | `string` | Título identificador da campanha no painel. |
| `Description` | `string` | Texto explicando o objetivo da campanha. |
| `Message` | `string` | Conteúdo da mensagem enviada aos contatos que atendem aos critérios da campanha. |
| `Enabled` | `bool` | Indica se a campanha está habilitada para disparos. |
| `CampaignType` | `string` | Modalidade da campanha: contínua ("ongoing") ou disparo único agendado ("one_off"). |
| `CampaignStatus` | `string` | Estado de execução da campanha ("active" enquanto ativa ou "completed" quando concluída). |
| `Inbox` | `*Inbox` | Dados da caixa de entrada usada para enviar as mensagens da campanha. |
| `Audience` | `[]CampaignAudienceItem` | Lista de etiquetas ou segmentos que definem os contatos destinatários. |
| `TriggerRules` | `*CampaignTriggerRules` | Condições de página e tempo de permanência que acionam campanhas contínuas no site. |
| `Sender` | `*Agent` | Dados do agente exibido como remetente da campanha, quando definido. |
| `TemplateParams` | `*TemplateParams` | Parâmetros de modelo (template) usados quando a campanha dispara pelo WhatsApp. |
| `ScheduledAt` | `Timestamp` | Data e hora programadas para iniciar uma campanha de disparo único. |
| `StartedAt` | `Timestamp` | Data e hora em que a campanha começou a ser executada. |
| `CompletedAt` | `Timestamp` | Data e hora em que uma campanha pontual terminou de ser executada. |
| `TriggerOnlyDuringBusinessHours` | `bool` | Quando verdadeiro, dispara campanhas contínuas somente dentro do horário comercial da caixa de entrada. |
| `CreatedAt` | `Timestamp` | Data e hora em que a campanha foi criada. |
| `UpdatedAt` | `Timestamp` | Data e hora da última alteração feita na campanha. |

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
campaigns, _, err := client.Campaigns.List(ctx, 1)
if err != nil {
	return err
}
_ = campaigns
```

### Campaigns.Update

Atualiza dados, ativação ou agendamento de uma campanha existente. Atenção: ativar ou editar uma campanha pode disparar mensagens para clientes finais externos. Esta operação não é repetida automaticamente em caso de falha.

**Quando usar:** Quando é preciso corrigir a mensagem, alterar o horário agendado ou pausar uma campanha antes do disparo.

**Rota da API:** `PATCH /api/v1/accounts/{account_id}/campaigns/{id}`

```go
func (s *CampaignsService) Update(ctx context.Context, accountID, campaignID int64, in CampaignUpdate) (Campaign, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `campaignID` | `int64` | Sim | Identificador numérico positivo da campanha que será alterada. |
| `in.Title` | `*string` | Não | Novo título da campanha no painel. |
| `in.Description` | `*string` | Não | Nova descrição interna da campanha. |
| `in.Message` | `*string` | Não | Novo texto da mensagem enviada aos contatos da campanha. |
| `in.InboxID` | `*int64` | Não | Novo identificador da caixa de entrada usada para o envio. |
| `in.SenderID` | `*int64` | Não | Novo identificador do agente remetente da campanha. |
| `in.Enabled` | `*bool` | Não | Quando ligado (true), ativa a campanha para disparar mensagens; quando desligado (false), pausa a campanha. |
| `in.ScheduledAt` | `*int64` | Não | Novo timestamp Unix em segundos para agendar o disparo da campanha. |
| `in.Audience.ID` | `int64` | Sim | Identificador numérico da etiqueta ou segmento de destinatários. |
| `in.Audience.Type` | `string` | Sim | Tipo do recurso de audiência usado no filtro (por exemplo, Label). |
| `in.TriggerRules.URL` | `string` | Não | URL da página do site usada como gatilho da campanha. |
| `in.TriggerRules.TimeOnPage` | `int` | Não | Tempo de permanência na página, em segundos, antes de acionar a campanha. |
| `in.TemplateParams.Name` | `string` | Sim | Nome do modelo aprovado no WhatsApp. |
| `in.TemplateParams.Category` | `string` | Não | Categoria do modelo de WhatsApp (por exemplo, UTILITY ou MARKETING). |
| `in.TemplateParams.Language` | `string` | Sim | Código de idioma BCP-47 do modelo de WhatsApp (por exemplo, pt_BR). |
| `in.TemplateParams.Namespace` | `string` | Não | Namespace opcional do modelo no provedor de WhatsApp. |
| `in.TemplateParams.ContentMode` | `*string` | Não | Modo opcional de renderização do conteúdo do modelo. |
| `in.TemplateParams.ProcessedParams.Body` | `map[string]string` | Não | Mapa de variáveis do corpo do modelo com os valores preenchidos. |
| `in.TemplateParams.ProcessedParams.Header.MediaType` | `string` | Não | Tipo da mídia do cabeçalho do modelo: image, video ou document. |
| `in.TemplateParams.ProcessedParams.Header.MediaURL` | `string` | Não | URL pública da mídia usada no cabeçalho do modelo. |
| `in.TemplateParams.ProcessedParams.Buttons.Type` | `string` | Não | Tipo de parâmetro do botão interativo (por exemplo, url ou copy_code). |
| `in.TemplateParams.ProcessedParams.Buttons.Parameter` | `string` | Não | Valor dinâmico preenchido no botão interativo do modelo. |
| `in.TemplateParams.ProcessedParams.Footer` | `map[string]string` | Não | Mapa de variáveis opcionais do rodapé do modelo. |
| `in.TriggerOnlyDuringBusinessHours` | `*bool` | Não | Quando ligado (true), limita o disparo da campanha contínua ao horário comercial. |

**Retorno:** `(Campaign, *Response, error)`. Devolve a campanha atualizada em Campaign, os metadados da resposta HTTP e um erro se a alteração falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica a campanha. |
| `AccountID` | `int64` | Identificador da conta dona da campanha. |
| `Title` | `string` | Título identificador da campanha no painel. |
| `Description` | `string` | Texto explicando o objetivo da campanha. |
| `Message` | `string` | Conteúdo da mensagem enviada aos contatos que atendem aos critérios da campanha. |
| `Enabled` | `bool` | Indica se a campanha está habilitada para disparos. |
| `CampaignType` | `string` | Modalidade da campanha: contínua ("ongoing") ou disparo único agendado ("one_off"). |
| `CampaignStatus` | `string` | Estado de execução da campanha ("active" enquanto ativa ou "completed" quando concluída). |
| `Inbox` | `*Inbox` | Dados da caixa de entrada usada para enviar as mensagens da campanha. |
| `Audience` | `[]CampaignAudienceItem` | Lista de etiquetas ou segmentos que definem os contatos destinatários. |
| `TriggerRules` | `*CampaignTriggerRules` | Condições de página e tempo de permanência que acionam campanhas contínuas no site. |
| `Sender` | `*Agent` | Dados do agente exibido como remetente da campanha, quando definido. |
| `TemplateParams` | `*TemplateParams` | Parâmetros de modelo (template) usados quando a campanha dispara pelo WhatsApp. |
| `ScheduledAt` | `Timestamp` | Data e hora programadas para iniciar uma campanha de disparo único. |
| `StartedAt` | `Timestamp` | Data e hora em que a campanha começou a ser executada. |
| `CompletedAt` | `Timestamp` | Data e hora em que uma campanha pontual terminou de ser executada. |
| `TriggerOnlyDuringBusinessHours` | `bool` | Quando verdadeiro, dispara campanhas contínuas somente dentro do horário comercial da caixa de entrada. |
| `CreatedAt` | `Timestamp` | Data e hora em que a campanha foi criada. |
| `UpdatedAt` | `Timestamp` | Data e hora da última alteração feita na campanha. |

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
enabled := false
message := "Nosso horário de atendimento foi atualizado."
campaign, _, err := client.Campaigns.Update(ctx, 1, 42, chatwoot.CampaignUpdate{
	Message: &message,
	Enabled: &enabled,
})
if err != nil {
	return err
}
_ = campaign
```

