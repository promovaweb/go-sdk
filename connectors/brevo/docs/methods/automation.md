# Automation (Brevo SDK para Go)

Lista e consulta fluxos de automação de marketing configurados na conta Brevo.

### Automation.CreateWorkflow

Cria um fluxo de automação completo com gatilhos e etapas em uma única chamada. O fluxo nasce sempre como rascunho e não é ativado nem dispara mensagens para contatos automaticamente.

**Quando usar:** Apropriado ao provisionar novas réguas automatizadas a partir de templates internos sem ativar disparos de imediato.

**Rota da API:** `POST /automation/workflows`

```go
func (s *AutomationService) CreateWorkflow(ctx context.Context, req AutomationCreateWorkflowParams) (AutomationCreateWorkflowResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Name` | `string` | Sim | Nome do fluxo de automação exibido no painel da Brevo, com 1 a 255 caracteres. |
| `req.Description` | `string` | Não | Texto interno opcional para explicar o objetivo deste fluxo de automação para a equipe. |
| `req.Reentry.Allowed` | `*bool` | Não | Define se um mesmo contato pode entrar novamente neste fluxo após já ter passado por ele; se omitido ou falso, cada contato entra no máximo uma vez. |
| `req.Reentry.Delay` | `string` | Não | Intervalo mínimo que o contato precisa aguardar antes de entrar novamente no fluxo, no formato de duração ISO 8601 (por exemplo, P1D para um dia). |
| `req.Triggers.Type` | `string` | Sim | Tipo do evento que dispara a entrada do contato no fluxo, conforme listado no catálogo de automação (por exemplo, added_to_lists ou custom_event). |
| `req.Triggers.Lists.ID` | `int64` | Sim | Identificador numérico da lista de contatos monitorada pelo gatilho. |
| `req.Triggers.Lists.Name` | `string` | Sim | Nome da lista de contatos monitorada pelo gatilho (se divergir do painel, a Brevo armazena o nome oficial da conta). |
| `req.Triggers.EventName` | `string` | Não | Nome do evento personalizado usado apenas no gatilho do tipo custom_event, com até 100 caracteres. |
| `req.Triggers.Segment.ID` | `int64` | Sim | Identificador numérico do segmento de contatos monitorado no gatilho contact_match_one_segment. |
| `req.Triggers.Segment.Name` | `string` | Sim | Nome do segmento de contatos monitorado no gatilho contact_match_one_segment. |
| `req.Triggers.Schedule` | `map[string]any` | Não | Horário e configuração de agendamento usados nos gatilhos contact_match_one_segment e anniversary. |
| `req.Triggers.Attribute` | `string` | Não | Nome exato do atributo de data do contato usado apenas no gatilho do tipo anniversary. |
| `req.Triggers.When` | `string` | Não | Define se o gatilho anniversary dispara no mesmo dia (same_day), antes da data (before_the_date) ou depois da data (after_the_date). |
| `req.Triggers.Offset.Duration` | `int64` | Sim | Quantidade de unidades de tempo antes ou depois da data comemorativa no gatilho anniversary. |
| `req.Triggers.Offset.Unit` | `string` | Sim | Unidade de tempo aplicada ao deslocamento da data no gatilho anniversary: day, week ou month. |
| `req.Steps.ID` | `string` | Sim | Rótulo identificador único desta etapa dentro da requisição, com 1 a 32 letras, números, sublinhado ou hífen. |
| `req.Steps.Type` | `string` | Sim | Tipo de ação executada nesta etapa, conforme os tipos disponíveis no catálogo de automação (por exemplo, send_email, time_delay ou add_to_list). |
| `req.Steps.Next` | `string` | Sim | Rótulo da próxima etapa que será executada em seguida, ou nulo quando esta for a última etapa do caminho. |
| `req.Steps.SendEmail` | `map[string]any` | Não | Configuração da etapa send_email com o modelo de e-mail que será enviado ao contato quando o fluxo estiver ativo. |
| `req.Steps.TimeDelay` | `map[string]any` | Não | Configuração da etapa time_delay com o tempo de espera em duração ISO 8601 antes de seguir para a próxima etapa. |
| `req.Steps.AddToList` | `map[string]any` | Não | Configuração da etapa add_to_list com as listas nas quais o contato será incluído. |
| `req.Steps.RemoveFromList` | `map[string]any` | Não | Configuração da etapa remove_from_list com as listas das quais o contato será removido. |
| `req.Steps.UpdateContactAttribute` | `map[string]any` | Não | Configuração da etapa update_contact_attribute para preencher ou limpar um atributo do contato. |
| `req.Steps.CallWebhook` | `map[string]any` | Não | Configuração da etapa call_webhook com a URL HTTP ou HTTPS pública que o fluxo chamará ao passar por este ponto. |
| `req.Steps.SendSMS` | `map[string]any` | Não | Configuração da etapa send_sms com remetente, conteúdo ou modelo do SMS que será enviado ao contato quando o fluxo estiver ativo. |
| `req.Steps.DeleteContact` | `map[string]any` | Não | Configuração da etapa delete_contact, que exclui permanentemente o contato e seus dados da conta sem possibilidade de desfazer (deve ser a última etapa do caminho). |
| `req.Steps.BlocklistContact` | `map[string]any` | Não | Configuração da etapa blocklist_contact para bloquear futuros envios ao contato no escopo transacional, de marketing ou ambos. |
| `req.Steps.StartAnotherWorkflow` | `map[string]any` | Não | Configuração da etapa start_another_workflow com o identificador de outro fluxo da conta que será iniciado para o contato. |
| `req.Steps.GoToStep` | `map[string]any` | Não | Configuração da etapa go_to_step que redireciona o contato para outra etapa existente do mesmo fluxo. |
| `req.Steps.PercentageSplit` | `map[string]any` | Não | Configuração da etapa percentage_split para dividir os contatos em caminhos diferentes conforme porcentagens definidas. |

**Retorno:** `(AutomationCreateWorkflowResult, *Response, error)`. Retorna os dados do fluxo criado em AutomationCreateWorkflowResult, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador numérico gerado para a nova automação. |
| `Status` | `string` | Situação inicial da automação recém-criada. |
| `Warnings` | `[]AutomationCreateWorkflowResultWarningItem` | Lista de avisos não bloqueantes identificados durante a criação. |
| `Definition` | `*AutomationCreateWorkflowResultDefinition` | Definição completa da nova automação, incluindo o link do editor na Brevo. |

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
res, _, err := client.Automation.CreateWorkflow(ctx, brevo.AutomationCreateWorkflowParams{
	Name:        "Boas-vindas",
	Description: "Fluxo inicial para novos cadastros",
	Triggers: []brevo.AutomationCreateWorkflowParamsTriggerItem{
		{Type: "custom_event", EventName: "signup_completed"},
	},
	Steps: []brevo.AutomationCreateWorkflowParamsStepItem{
		{ID: "espera", Type: "time_delay", TimeDelay: map[string]any{"duration": "P1D"}},
	},
})
if err != nil {
	return err
}
fmt.Println(res.ID)
```

### Automation.GetCatalog

Lista todos os tipos de gatilhos e etapas de automação que sua conta Brevo pode usar para montar fluxos.

**Quando usar:** Ajuda a descobrir quais blocos e gatilhos a conta suporta antes de montar um construtor dinâmico de fluxos.

**Rota da API:** `GET /automation/catalog`

```go
func (s *AutomationService) GetCatalog(ctx context.Context, opts *AutomationGetCatalogOptions) (AutomationGetCatalogResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Category` | `string` | Não | Categoria opcional em minúsculas para filtrar apenas os gatilhos e etapas de um grupo específico do editor (como contacts, email ou ecommerce). |

**Retorno:** `(AutomationGetCatalogResult, *Response, error)`. Retorna o catálogo de gatilhos e etapas em AutomationGetCatalogResult, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Triggers` | `[]AutomationGetCatalogResultTriggerItem` | Tipos de gatilhos que esta conta pode usar em fluxos de automação. |
| `UnavailableTriggers` | `[]AutomationGetCatalogUnavailableTriggerItem` | Tipos de gatilhos ainda indisponíveis na conta, com o requisito necessário para ativá-los. |
| `Steps` | `[]AutomationGetCatalogResultStepItem` | Tipos de etapas que esta conta pode usar em fluxos de automação. |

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
res, _, err := client.Automation.GetCatalog(ctx, &brevo.AutomationGetCatalogOptions{
	Category: "triggers",
})
if err != nil {
	return err
}
fmt.Println(res)
```

### Automation.GetStepSchema

Consulta o esquema JSON com todos os campos obrigatórios e opcionais de um tipo específico de gatilho ou etapa do catálogo de automação.

**Quando usar:** Necessário ao gerar formulários ou validar configurações de uma etapa específica sem consultar a documentação manualmente.

**Rota da API:** `GET /automation/catalog/{type}/schema`

```go
func (s *AutomationService) GetStepSchema(ctx context.Context, kind string) (AutomationGetStepSchemaResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `kind` | `string` | Sim | Nome do tipo de gatilho ou etapa listado no catálogo de automação cujo esquema de campos você deseja consultar. |

**Retorno:** `(AutomationGetStepSchemaResult, *Response, error)`. Retorna o esquema de campos do tipo consultado em AutomationGetStepSchemaResult, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Title` | `string` | Nome do tipo de gatilho ou etapa descrito pelo esquema. |
| `Description` | `string` | Explicação do que o gatilho ou a etapa executa. |
| `XKind` | `string` | Indica se o esquema descreve um gatilho (trigger) ou uma etapa (step). |
| `Type` | `string` | Tipo estrutural do esquema JSON (sempre object). |
| `Properties` | `map[string]any` | Mapa em formato JSON Schema com os campos aceitos pelo gatilho ou pela etapa. |
| `Required` | `[]string` | Lista com os nomes dos campos obrigatórios na requisição. |
| `AdditionalProperties` | `bool` | Indica se propriedades extras fora do esquema são aceitas (sempre false). |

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
res, _, err := client.Automation.GetStepSchema(ctx, "time_delay")
if err != nil {
	return err
}
fmt.Println(res)
```

### Automation.GetWorkflow

Obtém a estrutura completa de um fluxo de automação existente, incluindo nome, status, link do editor, gatilhos e etapas.

**Quando usar:** Permite inspecionar a estrutura atual e a versão de um fluxo antes de aplicar edições ou fazer cópias de segurança.

**Rota da API:** `GET /automation/workflows/{workflowId}`

```go
func (s *AutomationService) GetWorkflow(ctx context.Context, workflowID int64, opts *AutomationGetWorkflowOptions) (AutomationGetWorkflowResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workflowID` | `int64` | Sim | Identificador numérico positivo do fluxo de automação que será consultado. |
| `opts.Format` | `string` | Não | Formato opcional da resposta; passe request para receber o fluxo já estruturado no formato aceito pela atualização com UpdateWorkflow. |

**Retorno:** `(AutomationGetWorkflowResult, *Response, error)`. Retorna os detalhes do fluxo em AutomationGetWorkflowResult, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador numérico da automação. |
| `Name` | `string` | Nome da automação exibido no painel da Brevo. |
| `Description` | `string` | Descrição interna da automação, quando cadastrada. |
| `Version` | `string` | Identificador da versão atual da automação, obrigatório para enviar atualizações. |
| `Status` | `string` | Estado atual da automação: active, pause ou inactive (rascunho ou parada). |
| `Editor` | `string` | Editor da Brevo em que a automação foi criada. |
| `EditorURL` | `string` | Link para abrir a automação no editor visual da Brevo, omitido quando indisponível. |
| `Triggers` | `[]AutomationCreateWorkflowDefinitionTriggerItem` | Lista de gatilhos configurados na automação. |
| `Steps` | `[]AutomationCreateWorkflowDefinitionStepItem` | Lista de etapas na ordem do caminho, com identificador, tipo e próxima etapa. |
| `Request` | `map[string]any` | Corpo pronto para edição e envio no endpoint de atualização da automação, já incluindo a versão. |
| `Templates` | `map[string]AutomationGetWorkflowResultTemplatesValue` | Mapa dos e-mails enviados por cada etapa send_email, indexado pelo identificador da etapa em request. |
| `Unsupported` | `[]AutomationGetWorkflowResultUnsupportedItem` | Partes do fluxo que a API não consegue representar diretamente. |
| `Preserved` | `*AutomationGetWorkflowResultPreserved` | Configurações e condições armazenadas que não aparecem em request, mas são mantidas na atualização. |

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
res, _, err := client.Automation.GetWorkflow(ctx, 42, &brevo.AutomationGetWorkflowOptions{
	Format: "full",
})
if err != nil {
	return err
}
fmt.Println(res)
```

### Automation.GetWorkflowMetrics

Consulta as métricas de desempenho de um fluxo de automação em um período, mostrando quantos contatos iniciaram, concluíram ou foram suspensos.

**Quando usar:** Facilita montar painéis de acompanhamento para medir quantos contatos entraram, concluíram ou converteram em uma automação.

**Rota da API:** `GET /automation/workflows/{workflowId}/metrics`

```go
func (s *AutomationService) GetWorkflowMetrics(ctx context.Context, workflowID int64, opts *AutomationGetWorkflowMetricsOptions) (AutomationWorkflowMetrics, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workflowID` | `int64` | Sim | Identificador numérico positivo do fluxo de automação cujas métricas serão consultadas. |
| `opts.DateRange` | `string` | Não | Período predefinido até o momento atual (last_7_days, last_30_days ou last_90_days); não deve ser combinado com FromDate ou ToDate. |
| `opts.FromDate` | `string` | Não | Data inicial de um intervalo personalizado no formato YYYY-MM-DD ou YYYY-MM-DDThh:mm:ssZ (usada junto com ToDate). |
| `opts.ToDate` | `string` | Não | Data final de um intervalo personalizado no formato YYYY-MM-DD ou YYYY-MM-DDThh:mm:ssZ (usada junto com FromDate). |
| `opts.Include` | `string` | Não | Detalhamento adicional a incluir na resposta; passe steps para receber também as métricas separadas por etapa. |

**Retorno:** `(AutomationWorkflowMetrics, *Response, error)`. Retorna os indicadores do fluxo em AutomationWorkflowMetrics, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador numérico do fluxo de automação. |
| `Name` | `string` | Nome do fluxo de automação. |
| `Status` | `string` | Estado atual do fluxo de automação. |
| `DateRange` | `*AutomationWorkflowMetricsDateRange` | Intervalo de datas coberto pelas métricas retornadas. |
| `Throughput` | `*AutomationWorkflowMetricsThroughput` | Contagem de contatos que entraram, saíram, concluíram ou estão ativos no fluxo. |
| `Conversions` | `*AutomationWorkflowMetricsConversions` | Eventos de conversão atribuídos às etapas de mensagem da automação. |
| `Channels` | `map[string]AutomationChannelMetrics` | Métricas de mensagens somadas por canal, indexadas por email, sms, whatsapp ou push. |
| `Steps` | `[]AutomationWorkflowMetricsStepItem` | Métricas detalhadas por etapa, retornadas apenas quando include=steps é solicitado. |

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
res, _, err := client.Automation.GetWorkflowMetrics(ctx, 42, &brevo.AutomationGetWorkflowMetricsOptions{
	DateRange: "last_30_days",
	Include:   "steps",
})
if err != nil {
	return err
}
fmt.Println(res.Name, res.Status)
```

### Automation.ListWorkflows

Lista os fluxos de automação da conta Brevo, ordenados do mais recente para o mais antigo, com filtros opcionais por nome, status e tipo de gatilho.

**Quando usar:** Recomendado para localizar fluxos por nome ou status em rotinas de auditoria e sincronização de automações.

**Rota da API:** `GET /automation/workflows`

```go
func (s *AutomationService) ListWorkflows(ctx context.Context, opts *AutomationListWorkflowsOptions) (AutomationListWorkflowsResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Name` | `string` | Não | Trecho do nome do fluxo para busca sem diferenciar maiúsculas de minúsculas; se contiver apenas dígitos, também pode encontrar pelo identificador. |
| `opts.Status` | `string` | Não | Filtro opcional pelo estado atual do fluxo: active (ativo), pause (pausado) ou inactive (rascunho ou parado). |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de fluxos retornados na página. |
| `opts.Offset` | `*int64` | Não | Quantidade inicial de fluxos a pular na paginação. |
| `opts.TriggerTypes` | `string` | Não | Lista separada por vírgulas dos tipos de objeto que disparam o fluxo (por exemplo, contacts) para restringir a busca. |

**Retorno:** `(AutomationListWorkflowsResult, *Response, error)`. Retorna a lista de fluxos encontrados em AutomationListWorkflowsResult, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `TotalWorkflowsCount` | `int64` | Quantidade total de automações que atendem aos filtros informados, independentemente de limit e offset. |
| `Workflows` | `[]AutomationListWorkflowsResultWorkflowItem` | Lista de automações encontradas, ordenadas das mais recentes para as mais antigas. |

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
res, _, err := client.Automation.ListWorkflows(ctx, &brevo.AutomationListWorkflowsOptions{
	Status: "active",
	Limit:  &limit,
})
if err != nil {
	return err
}
fmt.Println(res)
```

### Automation.UpdateWorkflow

Substitui por completo a definição de um fluxo de automação existente (rascunho, ativo ou pausado). Quando o fluxo está ativo, as novas etapas passam a valer para os contatos e podem disparar mensagens ou remover contatos que aguardavam em etapas excluídas.

**Quando usar:** Cabe quando um fluxo já criado precisa ter gatilhos ou etapas reformulados por completo mantendo o mesmo identificador.

**Rota da API:** `PUT /automation/workflows/{workflowId}`

```go
func (s *AutomationService) UpdateWorkflow(ctx context.Context, workflowID int64, req UpdateWorkflowParams) (AutomationUpdateWorkflowResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workflowID` | `int64` | Sim | Identificador numérico positivo do fluxo de automação que será atualizado. |
| `req.Name` | `string` | Sim | Nome atualizado do fluxo de automação exibido no painel da Brevo, com 1 a 255 caracteres. |
| `req.Description` | `string` | Não | Texto interno opcional do fluxo; como a edição substitui tudo, omitir este campo remove a descrição salva anteriormente. |
| `req.Reentry.Allowed` | `*bool` | Não | Define se um mesmo contato pode voltar a entrar neste fluxo; se omitido ou falso, cada contato executa o fluxo no máximo uma vez. |
| `req.Reentry.Delay` | `string` | Não | Intervalo mínimo de espera antes de o contato poder entrar novamente no fluxo, em formato ISO 8601 (por exemplo, P1D). |
| `req.Triggers.ID` | `json.RawMessage` | Não | Identificador inteiro opcional de um gatilho já existente para preservá-lo na atualização; sem ele, o gatilho é recriado. |
| `req.Triggers.Type` | `string` | Sim | Tipo do gatilho que coloca o contato no fluxo, conforme os tipos do catálogo de automação. |
| `req.Triggers.Lists.ID` | `int64` | Sim | Identificador numérico da lista de contatos observada pelo gatilho. |
| `req.Triggers.Lists.Name` | `string` | Sim | Nome da lista de contatos observada pelo gatilho. |
| `req.Triggers.EventName` | `string` | Não | Nome do evento personalizado usado exclusivamente no gatilho do tipo custom_event, com até 100 caracteres. |
| `req.Triggers.Segment.ID` | `int64` | Sim | Identificador numérico do segmento de contatos monitorado no gatilho contact_match_one_segment. |
| `req.Triggers.Segment.Name` | `string` | Sim | Nome do segmento de contatos monitorado no gatilho contact_match_one_segment. |
| `req.Triggers.Schedule` | `map[string]any` | Não | Configuração de horário em que os gatilhos contact_match_one_segment e anniversary são avaliados. |
| `req.Triggers.Attribute` | `string` | Não | Nome do atributo de data do contato usado exclusivamente no gatilho do tipo anniversary. |
| `req.Triggers.When` | `string` | Não | Momento de disparo do gatilho anniversary: no mesmo dia (same_day), antes (before_the_date) ou depois da data (after_the_date). |
| `req.Triggers.Offset.Duration` | `int64` | Sim | Número de unidades de tempo antes ou depois da data comemorativa no gatilho anniversary. |
| `req.Triggers.Offset.Unit` | `string` | Sim | Unidade de tempo do deslocamento no gatilho anniversary: day, week ou month. |
| `req.Steps.ID` | `json.RawMessage` | Sim | Identificador inteiro de uma etapa existente para mantê-la, ou um rótulo de texto (1 a 32 caracteres) para criar uma etapa nova. |
| `req.Steps.Type` | `string` | Sim | Tipo de ação executada nesta etapa, conforme o catálogo de automação da Brevo. |
| `req.Steps.Next` | `json.RawMessage` | Sim | Identificador ou rótulo da etapa executada logo após esta, ou nulo quando encerrar o caminho. |
| `req.Steps.SendEmail` | `map[string]any` | Não | Configuração da etapa send_email com o modelo de e-mail enviado ao contato. |
| `req.Steps.TimeDelay` | `map[string]any` | Não | Configuração da etapa time_delay com o tempo de espera em duração ISO 8601. |
| `req.Steps.AddToList` | `map[string]any` | Não | Configuração da etapa add_to_list com as listas nas quais o contato será adicionado. |
| `req.Steps.RemoveFromList` | `map[string]any` | Não | Configuração da etapa remove_from_list com as listas das quais o contato será retirado. |
| `req.Steps.UpdateContactAttribute` | `map[string]any` | Não | Configuração da etapa update_contact_attribute para definir ou limpar um atributo do contato. |
| `req.Steps.CallWebhook` | `map[string]any` | Não | Configuração da etapa call_webhook com a URL pública HTTP ou HTTPS chamada quando o contato chegar a esta etapa. |
| `req.Steps.SendSMS` | `map[string]any` | Não | Configuração da etapa send_sms com remetente, conteúdo ou modelo do SMS enviado ao contato. |
| `req.Steps.DeleteContact` | `map[string]any` | Não | Configuração da etapa delete_contact, que apaga permanentemente o contato e seus dados da conta sem possibilidade de desfazer. |
| `req.Steps.BlocklistContact` | `map[string]any` | Não | Configuração da etapa blocklist_contact para bloquear envios futuros ao contato no escopo escolhido. |
| `req.Steps.StartAnotherWorkflow` | `map[string]any` | Não | Configuração da etapa start_another_workflow com o fluxo secundário da conta que será iniciado para o contato. |
| `req.Steps.GoToStep` | `map[string]any` | Não | Configuração da etapa go_to_step que faz o contato saltar para outra etapa existente do mesmo fluxo. |
| `req.Steps.PercentageSplit` | `map[string]any` | Não | Configuração da etapa percentage_split para distribuir contatos entre caminhos diferentes por porcentagem. |
| `req.Version` | `string` | Sim | Versão atual do fluxo obtida antes com GetWorkflow, exigida para evitar sobrescrever edições simultâneas. |
| `req.ConfirmContactExit` | `*bool` | Não | Confirmação explícita (true) de que você aceita a saída imediata dos contatos que estavam aguardando em etapas removidas por esta edição. |

**Retorno:** `(AutomationUpdateWorkflowResult, *Response, error)`. Retorna o resultado da atualização do fluxo em AutomationUpdateWorkflowResult, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador numérico da automação atualizada. |
| `Status` | `string` | Estado atual da automação, que permanece inalterado pela edição. |
| `Version` | `string` | Nova versão da automação gerada após salvar; envie este valor na próxima edição. |
| `Warnings` | `[]AutomationCreateWorkflowResultWarningItem` | Lista de avisos não bloqueantes identificados após a atualização. |
| `Changes` | `map[string]any` | Resumo estruturado das alterações aplicadas ao fluxo. |
| `Impact` | `map[string]any` | Resumo dos contatos que aguardavam em etapas removidas de uma automação ativa ou pausada. |
| `Definition` | `*AutomationCreateWorkflowResultDefinition` | Definição completa da automação após a edição. |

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
res, _, err := client.Automation.UpdateWorkflow(ctx, 42, brevo.UpdateWorkflowParams{
	Name:    "Boas-vindas v2",
	Version: "1",
	Triggers: []brevo.UpdateWorkflowParamsTriggerItem{
		{Type: "custom_event", EventName: "signup_completed"},
	},
	Steps: []brevo.UpdateWorkflowParamsStepItem{
		{
			ID:        json.RawMessage(`"espera"`),
			Type:      "time_delay",
			Next:      json.RawMessage(`null`),
			TimeDelay: map[string]any{"duration": "P2D"},
		},
	},
})
if err != nil {
	return err
}
fmt.Println(res)
```

### Automation.UpdateWorkflowStatus

Ativa, pausa ou desativa um fluxo de automação. Ao colocar o fluxo em active, contatos reais passam a entrar e podem receber e-mails, SMS ou outras ações configuradas. Esta operação nunca é repetida automaticamente em caso de falha.

**Quando usar:** Empregado para colocar uma automação em produção após revisão ou pausá-la rapidamente durante incidentes.

**Rota da API:** `PUT /automation/workflows/{workflowId}/status`

```go
func (s *AutomationService) UpdateWorkflowStatus(ctx context.Context, workflowID int64, req UpdateWorkflowStatusParams) (AutomationUpdateWorkflowStatusResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workflowID` | `int64` | Sim | Identificador numérico positivo do fluxo de automação cujo estado será alterado. |
| `req.Status` | `string` | Sim | Novo estado do fluxo: active (inicia o fluxo para contatos reais), pause (impede novas entradas mantendo quem já está dentro) ou inactive (interrompe o fluxo). |

**Retorno:** `(AutomationUpdateWorkflowStatusResult, *Response, error)`. Retorna o resultado da mudança de estado em AutomationUpdateWorkflowStatusResult, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Status` | `bool` | Indica se o estado da automação foi alterado com sucesso (true). |
| `Reason` | `string` | Motivo pelo qual o estado não foi alterado, preenchido quando a mudança não ocorrer. |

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
res, _, err := client.Automation.UpdateWorkflowStatus(ctx, 42, brevo.UpdateWorkflowStatusParams{
	Status: "paused",
})
if err != nil {
	return err
}
fmt.Println(res)
```

### Automation.ValidateWorkflow

Valida a estrutura completa de um fluxo de automação na sua conta Brevo sem criar nem alterar nada, útil para checar erros e impacto antes de salvar.

**Quando usar:** Indicado como etapa prévia em pipelines de publicação para detectar erros de estrutura sem modificar a conta.

**Rota da API:** `POST /automation/workflows/validate`

```go
func (s *AutomationService) ValidateWorkflow(ctx context.Context, req ValidateWorkflowParams, opts *AutomationValidateWorkflowOptions) (AutomationValidateWorkflowResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Name` | `string` | Sim | Nome do fluxo de automação a validar, com 1 a 255 caracteres. |
| `req.Description` | `string` | Não | Texto interno opcional que descreve o propósito do fluxo de automação. |
| `req.Reentry.Allowed` | `*bool` | Não | Define se um mesmo contato poderá entrar novamente no fluxo após concluí-lo. |
| `req.Reentry.Delay` | `string` | Não | Intervalo mínimo de espera para reentrada do contato, em formato de duração ISO 8601 (como P1D). |
| `req.Triggers.ID` | `json.RawMessage` | Não | Identificador inteiro opcional de um gatilho existente quando a validação simula a edição de um fluxo. |
| `req.Triggers.Type` | `string` | Sim | Tipo do gatilho que inicia o fluxo de automação. |
| `req.Triggers.Lists.ID` | `int64` | Sim | Identificador numérico da lista de contatos vinculada ao gatilho. |
| `req.Triggers.Lists.Name` | `string` | Sim | Nome da lista de contatos vinculada ao gatilho. |
| `req.Triggers.EventName` | `string` | Não | Nome do evento personalizado usado no gatilho custom_event, com até 100 caracteres. |
| `req.Triggers.Segment.ID` | `int64` | Sim | Identificador numérico do segmento de contatos monitorado no gatilho contact_match_one_segment. |
| `req.Triggers.Segment.Name` | `string` | Sim | Nome do segmento de contatos monitorado no gatilho contact_match_one_segment. |
| `req.Triggers.Schedule` | `map[string]any` | Não | Horário de execução dos gatilhos contact_match_one_segment e anniversary. |
| `req.Triggers.Attribute` | `string` | Não | Nome do atributo de data do contato usado no gatilho anniversary. |
| `req.Triggers.When` | `string` | Não | Momento de disparo do gatilho anniversary: same_day, before_the_date ou after_the_date. |
| `req.Triggers.Offset.Duration` | `int64` | Sim | Quantidade de unidades de tempo antes ou depois da data comemorativa no gatilho anniversary. |
| `req.Triggers.Offset.Unit` | `string` | Sim | Unidade de tempo do deslocamento no gatilho anniversary: day, week ou month. |
| `req.Steps.ID` | `json.RawMessage` | Sim | Identificador inteiro de etapa existente ou rótulo de texto (1 a 32 caracteres) único dentro da requisição. |
| `req.Steps.Type` | `string` | Sim | Tipo de ação da etapa, conforme os tipos disponíveis no catálogo de automação. |
| `req.Steps.Next` | `json.RawMessage` | Sim | Identificador ou rótulo da etapa seguinte, ou nulo se esta etapa encerrar o caminho. |
| `req.Steps.SendEmail` | `map[string]any` | Não | Configuração da etapa send_email com o modelo de e-mail a enviar ao contato. |
| `req.Steps.TimeDelay` | `map[string]any` | Não | Configuração da etapa time_delay com o tempo de pausa em duração ISO 8601. |
| `req.Steps.AddToList` | `map[string]any` | Não | Configuração da etapa add_to_list com as listas de destino do contato. |
| `req.Steps.RemoveFromList` | `map[string]any` | Não | Configuração da etapa remove_from_list com as listas das quais o contato será removido. |
| `req.Steps.UpdateContactAttribute` | `map[string]any` | Não | Configuração da etapa update_contact_attribute para alterar ou limpar um atributo do contato. |
| `req.Steps.CallWebhook` | `map[string]any` | Não | Configuração da etapa call_webhook com a URL pública HTTP ou HTTPS a ser acionada. |
| `req.Steps.SendSMS` | `map[string]any` | Não | Configuração da etapa send_sms com os dados ou modelo do SMS a enviar ao contato. |
| `req.Steps.DeleteContact` | `map[string]any` | Não | Configuração da etapa delete_contact, que exclui permanentemente o contato e seus dados da conta. |
| `req.Steps.BlocklistContact` | `map[string]any` | Não | Configuração da etapa blocklist_contact para bloquear futuros envios ao contato. |
| `req.Steps.StartAnotherWorkflow` | `map[string]any` | Não | Configuração da etapa start_another_workflow indicando outro fluxo da conta a iniciar. |
| `req.Steps.GoToStep` | `map[string]any` | Não | Configuração da etapa go_to_step que direciona o fluxo para outra etapa já declarada. |
| `req.Steps.PercentageSplit` | `map[string]any` | Não | Configuração da etapa percentage_split com a divisão percentual dos contatos entre caminhos. |
| `req.Version` | `string` | Não | Versão atual do fluxo existente quando você está validando uma atualização. |
| `req.ConfirmContactExit` | `*bool` | Não | Indica se a simulação deve considerar aceita a saída de contatos que aguardam em etapas removidas. |
| `opts.WorkflowID` | `*int64` | Não | Identificador opcional de um fluxo existente quando você deseja validar uma alteração antes de chamar UpdateWorkflow. |

**Retorno:** `(AutomationValidateWorkflowResult, *Response, error)`. Retorna o resultado da validação com eventuais avisos ou impactos em AutomationValidateWorkflowResult, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Valid` | `bool` | Indica se o corpo enviado seria aceito pela API de criação ou edição de automações. |
| `Errors` | `[]AutomationValidateWorkflowResultErrorItem` | Lista de erros que impedem a criação ou atualização da automação. |
| `Warnings` | `[]AutomationCreateWorkflowResultWarningItem` | Lista de avisos não bloqueantes encontrados durante a validação. |
| `Definition` | `*AutomationCreateWorkflowResultDefinition` | Prévia da automação como ficaria após criar ou editar, preenchida quando o corpo é válido. |
| `Changes` | `map[string]any` | Resumo das alterações que seriam aplicadas; retornado apenas quando workflow_id é informado. |
| `Impact` | `map[string]any` | Estimativa de impacto sobre contatos em espera; retornado apenas quando workflow_id é informado. |
| `CurrentVersion` | `string` | Versão atual da automação existente; retornado sempre que workflow_id é informado. |
| `Unsupported` | `[]map[string]any` | Partes sem suporte na API; retornado apenas com workflow_id em caso de erro unsupported_workflow. |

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
res, _, err := client.Automation.ValidateWorkflow(ctx, brevo.ValidateWorkflowParams{
	Name: "Boas-vindas",
	Triggers: []brevo.ValidateWorkflowParamsTriggerItem{
		{Type: "custom_event", EventName: "signup_completed"},
	},
	Steps: []brevo.ValidateWorkflowParamsStepItem{
		{
			ID:        json.RawMessage(`"espera"`),
			Type:      "time_delay",
			Next:      json.RawMessage(`null`),
			TimeDelay: map[string]any{"duration": "P1D"},
		},
	},
}, nil)
if err != nil {
	return err
}
fmt.Println(res)
```

