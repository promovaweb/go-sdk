# EmailCampaigns (Brevo SDK para Go)

Cria, edita, agenda, testa, envia e analisa campanhas de e-mail marketing.

### EmailCampaigns.Create

Cria uma nova campanha de e-mail na Brevo com remetente, conteúdo, destinatários e configurações opcionais de agendamento ou teste A/B. Quando a data de agendamento é informada, a campanha fica programada para envio aos clientes finais.

**Quando usar:** Montar um novo disparo de newsletter ou promoção a partir de um CMS ou agenda editorial automatizada.

**Rota da API:** `POST /emailCampaigns`

```go
func (s *EmailCampaignsService) Create(ctx context.Context, req EmailCampaignCreateParams) (IDResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.ABTesting` | `*bool` | Não | Define se a campanha vai usar teste A/B para comparar duas versões de assunto antes do disparo principal. |
| `req.AttachmentURL` | `string` | Não | Endereço completo (URL absoluta) de um arquivo hospedado na internet para enviar como anexo do e-mail, sem aceitar arquivo local. |
| `req.EmailExpirationDate.Duration` | `*int64` | Não | Quantidade de tempo após o qual o e-mail expira na caixa do destinatário, recurso voltado a reduzir a pegada de carbono. |
| `req.EmailExpirationDate.Unit` | `string` | Não | Unidade de medida usada junto com a duração para definir o prazo de expiração do e-mail. |
| `req.Footer` | `string` | Não | Texto ou código HTML exibido no rodapé da campanha de e-mail. |
| `req.Header` | `string` | Não | Texto ou código HTML exibido no cabeçalho da campanha de e-mail. |
| `req.HTMLContent` | `string` | Não | Corpo completo da mensagem em HTML. É obrigatório quando não são informados endereço HTML nem modelo pronto. |
| `req.HTMLURL` | `string` | Não | Endereço público (URL) de onde a Brevo busca o HTML da mensagem. É obrigatório quando não são informados corpo HTML nem modelo pronto. |
| `req.IncreaseRate` | `*int64` | Não | Percentual ou ritmo de aumento diário do volume de envio durante o aquecimento de IP. Obrigatório quando o aquecimento está ativado. |
| `req.InitialQuota` | `*int64` | Não | Quantidade inicial de e-mails enviada no começo do aquecimento de IP. Obrigatório quando o aquecimento está ativado. |
| `req.InlineImageActivation` | `*bool` | Não | Quando verdadeiro, incorpora as imagens diretamente dentro do e-mail em vez de carregá-las por links externos. |
| `req.IPWarmupEnable` | `*bool` | Não | Ativa o aquecimento gradual de envio para clientes que usam endereço IP dedicado. |
| `req.MirrorActive` | `*bool` | Não | Quando verdadeiro, habilita o link de versão espelho para o destinatário abrir o e-mail no navegador. |
| `req.Name` | `string` | Sim | Nome interno da campanha para identificação no painel da Brevo. |
| `req.Params` | `map[string]any` | Não | Mapa de variáveis personalizadas preenchidas dinamicamente no corpo de campanhas clássicas. |
| `req.PreviewText` | `string` | Não | Texto de prévia (pré-cabeçalho) exibido ao lado do assunto na caixa de entrada do destinatário. |
| `req.Recipients.ExclusionListIDs` | `[]int64` | Não | Lista de identificadores numéricos das listas de contatos que não devem receber esta campanha. |
| `req.Recipients.ExclusionSegmentIDs` | `[]int64` | Não | Lista de identificadores numéricos dos segmentos de contatos que não devem receber esta campanha. |
| `req.Recipients.ListIDs` | `[]int64` | Não | Lista de identificadores numéricos das listas de contatos que vão receber esta campanha. |
| `req.Recipients.SegmentIDs` | `[]int64` | Não | Lista de identificadores numéricos dos segmentos de contatos que vão receber esta campanha. |
| `req.ReplyTo` | `string` | Não | Endereço de e-mail que recebe as respostas quando os destinatários clicam em responder. |
| `req.ScheduledAt` | `string` | Não | Data e horário em UTC (formato YYYY-MM-DDTHH:mm:ss.SSSZ) para agendar o disparo automático da campanha. |
| `req.SendAtBestTime` | `*bool` | Não | Quando verdadeiro, faz a Brevo escolher o melhor horário de envio para cada destinatário. |
| `req.Sender.Email` | `string` | Não | Endereço de e-mail do remetente que aparece para quem recebe a campanha. |
| `req.Sender.ID` | `*int64` | Não | Identificador numérico de um remetente já cadastrado na conta da Brevo. |
| `req.Sender.Name` | `string` | Não | Nome de exibição do remetente mostrado na caixa de entrada do cliente. |
| `req.SplitRule` | `*int64` | Não | Percentual da base separado para os grupos de teste em uma campanha A/B. |
| `req.Subject` | `string` | Não | Linha de assunto exibida na caixa de entrada do destinatário. |
| `req.SubjectA` | `string` | Não | Primeira opção de assunto testada na campanha A/B. |
| `req.SubjectB` | `string` | Não | Segunda opção de assunto testada na campanha A/B. |
| `req.Tag` | `string` | Não | Etiqueta de texto usada para agrupar e filtrar a campanha em relatórios. |
| `req.TemplateID` | `*int64` | Não | Identificador numérico de um modelo transacional ativo na Brevo. Obrigatório quando não são informados corpo HTML nem endereço HTML. |
| `req.ToField` | `string` | Não | Expressão usada para personalizar o campo Para do e-mail com dados do contato. |
| `req.UnsubscriptionPageID` | `string` | Não | Identificador da página personalizada de descadastramento usada nos links de saída da campanha. |
| `req.UpdateFormID` | `string` | Não | Identificador do formulário de atualização de perfil. Obrigatório ao usar um modelo que contenha a marcação de atualização de perfil. |
| `req.UTMCampaign` | `string` | Não | Valor personalizado do parâmetro utm_campaign adicionado aos links para rastreamento de marketing. |
| `req.UTMContent` | `string` | Não | Valor personalizado do parâmetro utm_content adicionado aos links para diferenciar variações do anúncio ou e-mail. |
| `req.UTMID` | `string` | Não | Valor personalizado do parâmetro utm_id adicionado aos links para identificar a campanha nas ferramentas de análise. |
| `req.UTMMedium` | `string` | Não | Valor personalizado do parâmetro utm_medium adicionado aos links para indicar o meio de origem do tráfego. |
| `req.UTMSource` | `string` | Não | Valor personalizado do parâmetro utm_source adicionado aos links para indicar a origem do tráfego. |
| `req.UTMTerm` | `string` | Não | Valor personalizado do parâmetro utm_term adicionado aos links para registrar termos ou palavras-chave. |
| `req.WinnerCriteria` | `string` | Não | Métrica usada para decidir qual versão vence o teste A/B (como aberturas ou cliques). |
| `req.WinnerDelay` | `*int64` | Não | Tempo de espera antes de a Brevo escolher a versão vencedora do teste A/B e disparar para o restante da base. |

**Retorno:** `(IDResult, *Response, error)`. Devolve o identificador numérico da campanha criada, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador numérico atribuído pela Brevo ao recurso recém-criado. |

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
res, _, err := client.EmailCampaigns.Create(ctx, brevo.EmailCampaignCreateParams{
	Name:    "Newsletter Janeiro",
	Subject: "Novidades do mes",
	Sender: brevo.EmailSender{
		Name:  "Equipe Exemplo",
		Email: "noticias@example.com",
	},
	HTMLContent: "<html><body><p>Ola!</p></body></html>",
	Recipients: &brevo.EmailCampaignCreateParamsRecipients{
		ListIDs: []int64{42},
	},
})
if err != nil {
	return err
}
fmt.Println(res.ID)
```

### EmailCampaigns.Delete

Exclui permanentemente uma campanha de e-mail da conta na Brevo. Esta ação não pode ser desfeita e não tem nova tentativa automática em caso de falha.

**Quando usar:** Descartar um rascunho de campanha cancelado para manter o painel organizado.

**Rota da API:** `DELETE /emailCampaigns/{campaignId}`

```go
func (s *EmailCampaignsService) Delete(ctx context.Context, campaignID int64) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `campaignID` | `int64` | Sim | Identificador numérico da campanha de e-mail que será excluída permanentemente. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a exclusão e um eventual erro.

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
resp, err := client.EmailCampaigns.Delete(ctx, 12)
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### EmailCampaigns.ExportRecipients

Inicia um processo em segundo plano para exportar a lista de destinatários de uma campanha de e-mail conforme o tipo de interação escolhido.

**Quando usar:** Gerar um arquivo com quem abriu, clicou ou rejeitou uma campanha para análise externa ou reengajamento.

**Rota da API:** `POST /emailCampaigns/{campaignId}/exportRecipients`

```go
func (s *EmailCampaignsService) ExportRecipients(ctx context.Context, campaignID int64, req EmailCampaignExportRecipientsParams) (ProcessIDResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `campaignID` | `int64` | Sim | Identificador numérico da campanha cujos destinatários serão exportados. |
| `req.NotifyURL` | `string` | Não | Endereço de webhook que a Brevo chama automaticamente quando a exportação terminar. |
| `req.RecipientsType` | `string` | Sim | Grupo de destinatários que deve entrar na exportação (como todos, abertos, clicados ou não abertos). |

**Retorno:** `(ProcessIDResult, *Response, error)`. Devolve o identificador do processo em segundo plano criado para a exportação, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ProcessID` | `int64` | Identificador numérico do processo criado para acompanhar o andamento depois. |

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
res, _, err := client.EmailCampaigns.ExportRecipients(ctx, 12, brevo.EmailCampaignExportRecipientsParams{
	RecipientsType: "openers",
	NotifyURL:      "https://app.example.com/webhook",
})
if err != nil {
	return err
}
fmt.Println(res.ProcessID)
```

### EmailCampaigns.Get

Consulta os detalhes e o relatório completo de uma campanha de e-mail específica.

**Quando usar:** Acompanhar métricas de abertura, cliques e configurações de uma campanha específica após o envio.

**Rota da API:** `GET /emailCampaigns/{campaignId}`

```go
func (s *EmailCampaignsService) Get(ctx context.Context, campaignID int64, opts *EmailCampaignGetOptions) (EmailCampaignListResultCampaignItem, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `campaignID` | `int64` | Sim | Identificador numérico da campanha de e-mail que você deseja consultar. |
| `opts.Statistics` | `string` | Não | Define quais blocos de métricas e estatísticas devem ser incluídos no relatório da campanha. |
| `opts.ExcludeHTMLContent` | `*bool` | Não | Quando verdadeiro, omite o código HTML da mensagem na resposta para deixá-la mais leve. |

**Retorno:** `(EmailCampaignListResultCampaignItem, *Response, error)`. Devolve os dados da campanha e suas estatísticas conforme as opções escolhidas, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AttachmentFile` | `string` | Endereço do arquivo anexado à campanha de e-mail. |
| `ABTesting` | `bool` | Indica se o recurso de teste A/B está ativado nesta campanha. |
| `ID` | `int64` | Identificador numérico único da campanha de e-mail na Brevo. |
| `Name` | `string` | Nome interno usado para identificar a campanha no painel da Brevo. |
| `PreviewText` | `string` | Texto de pré-visualização (preheader) exibido ao lado do assunto na caixa de entrada. |
| `ScheduledAt` | `string` | Data e hora em UTC agendadas para o disparo da campanha (formato ISO 8601). |
| `SendAtBestTime` | `bool` | Indica se a Brevo escolhe automaticamente o melhor horário individual de envio para cada contato. |
| `SplitRule` | `int64` | Percentual da base usado para formar os grupos de teste no teste A/B. |
| `Status` | `string` | Estado atual da campanha no fluxo de envio (como rascunho, agendada, enviada ou arquivada). |
| `Subject` | `string` | Linha de assunto principal exibida para os destinatários da campanha. |
| `SubjectA` | `string` | Linha de assunto usada na variação A quando a campanha possui teste A/B. |
| `SubjectB` | `string` | Linha de assunto usada na variação B quando a campanha possui teste A/B. |
| `Type` | `string` | Categoria da campanha de e-mail, como clássica ou acionada por gatilho. |
| `WinnerCriteria` | `string` | Métrica definida para escolher a versão vencedora no teste A/B. |
| `WinnerDelay` | `int64` | Duração do teste A/B em horas antes do envio automático da versão vencedora. |
| `AttachmentURL` | `string` | Endereço completo do anexo vinculado à campanha de e-mail. |
| `CreatedAt` | `string` | Data e hora em UTC em que a campanha foi criada (formato ISO 8601). |
| `EmailExpirationDate` | `*EmailCampaignListResultItemEmailExpirationDate` | Configuração de prazo de expiração do e-mail da campanha, quando definida. |
| `Footer` | `string` | Texto ou conteúdo configurado para aparecer no rodapé da campanha. |
| `Header` | `string` | Texto ou conteúdo configurado para aparecer no cabeçalho da campanha. |
| `HTMLContent` | `string` | Corpo completo da mensagem da campanha em formato HTML. |
| `InlineImageActivation` | `bool` | Indica se as imagens são incorporadas diretamente no corpo do e-mail (inline). |
| `MirrorActive` | `bool` | Indica se o link espelho (para visualizar o e-mail no navegador) está ativo na campanha. |
| `ModifiedAt` | `string` | Data e hora em UTC da última alteração feita na campanha (formato ISO 8601). |
| `Recurring` | `bool` | Indica se a campanha é recorrente, aplicável apenas a campanhas do tipo gatilho (trigger). |
| `ReplyTo` | `string` | Endereço de e-mail configurado para receber as respostas dos destinatários da campanha. |
| `ReturnBounce` | `int64` | Quantidade total de envios não entregues associados a esta campanha. |
| `Sender` | `EmailSenderResult` | Dados do remetente exibido na campanha, com identificador, nome e endereço de e-mail. |
| `SentDate` | `string` | Data e hora em UTC em que a campanha foi efetivamente enviada (formato ISO 8601). |
| `ShareLink` | `string` | Link pronto para compartilhar a visualização da campanha em redes sociais. |
| `Tag` | `string` | Etiqueta principal atribuída à campanha para organização e relatórios. |
| `Tags` | `[]string` | Lista de etiquetas associadas à campanha para facilitar filtros e agrupamentos. |
| `TestSent` | `bool` | Indica se já foi disparado algum e-mail de teste para esta campanha. |
| `ToField` | `string` | Personalização do campo Para (To) exibido ao destinatário, como uso de nome do contato. |
| `UTMCampaignValue` | `string` | Valor do parâmetro utm_campaign adicionado aos links da campanha para rastreamento. |
| `UTMContent` | `string` | Valor do parâmetro utm_content adicionado aos links da campanha para rastreamento. |
| `UTMID` | `int64` | Valor numérico legado do parâmetro utm_id aplicado aos links rastreados da campanha. |
| `UTMID2` | `string` | Valor textual do parâmetro utm_id aplicado aos links rastreados da campanha, retornado exatamente como foi gravado. |
| `UTMMedium` | `string` | Valor do parâmetro utm_medium adicionado aos links da campanha para rastreamento. |
| `UTMSource` | `string` | Valor do parâmetro utm_source adicionado aos links da campanha para rastreamento. |
| `UTMTerm` | `string` | Valor do parâmetro utm_term adicionado aos links da campanha para rastreamento. |
| `Recipients` | `EmailCampaignListResultCampaignItemRecipients` | Listas e segmentos incluídos ou excluídos como destinatários desta campanha. |
| `Statistics` | `EmailCampaignListResultCampaignItemStatistics` | Conjunto de métricas de desempenho da campanha, tanto globais quanto por lista, link, domínio e dispositivo. |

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
camp, _, err := client.EmailCampaigns.Get(ctx, 12, &brevo.EmailCampaignGetOptions{
	Statistics: "globalStats",
})
if err != nil {
	return err
}
fmt.Println(camp.ID, camp.Name, camp.Status)
```

### EmailCampaigns.GetABTestResult

Consulta os resultados comparativos das versões A e B de uma campanha de e-mail com teste A/B.

**Quando usar:** Comparar qual assunto ou variação obteve melhor desempenho em uma campanha com teste dividido.

**Rota da API:** `GET /emailCampaigns/{campaignId}/abTestCampaignResult`

```go
func (s *EmailCampaignsService) GetABTestResult(ctx context.Context, campaignID int64) (EmailCampaignGetABTestResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `campaignID` | `int64` | Sim | Identificador numérico da campanha de e-mail com teste A/B. |

**Retorno:** `(EmailCampaignGetABTestResult, *Response, error)`. Devolve o desempenho das variações testadas e a versão vencedora, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ClickRate` | `string` | Taxa de cliques alcançada pela versão vencedora atual do teste A/B. |
| `ClickedLinks` | `*EmailCampaignGetABTestResultClickedLinks` | Links clicados pelos destinatários, separados entre a versão A e a versão B do teste. |
| `OpenRate` | `string` | Taxa de abertura alcançada pela versão vencedora atual do teste A/B. |
| `Statistics` | `*EmailCampaignGetABTestResultStatistics` | Comparativo de estatísticas entre a versão A e a versão B, incluindo aberturas, cliques, rejeições e descadastros. |
| `WinningCriteria` | `string` | Critério escolhido para definir qual versão vence o teste A/B (por abertura ou por clique). |
| `WinningSubjectLine` | `string` | Linha de assunto usada na versão vencedora atual do teste A/B. |
| `WinningVersion` | `string` | Indicação de qual versão da campanha venceu o teste A/B. |
| `WinningVersionRate` | `string` | Percentual de abertura ou clique que garantiu a vitória da versão escolhida. |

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
res, _, err := client.EmailCampaigns.GetABTestResult(ctx, 12)
if err != nil {
	return err
}
fmt.Println(res.WinningVersion, res.WinningSubjectLine)
```

### EmailCampaigns.GetSharedURL

Obtém o endereço compartilhável do modelo visual de uma campanha de e-mail para reutilização ou visualização.

**Quando usar:** Compartilhar o layout de uma campanha aprovada com outra conta ou equipe de revisão.

**Rota da API:** `GET /emailCampaigns/{campaignId}/sharedUrl`

```go
func (s *EmailCampaignsService) GetSharedURL(ctx context.Context, campaignID int64) (EmailCampaignGetSharedURLResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `campaignID` | `int64` | Sim | Identificador numérico da campanha de e-mail da qual se deseja gerar o link compartilhável. |

**Retorno:** `(EmailCampaignGetSharedURLResult, *Response, error)`. Devolve o endereço (URL) compartilhável do modelo da campanha, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `SharedURL` | `string` | Endereço único gerado pela Brevo para compartilhar a visualização da campanha ou do modelo. |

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
res, _, err := client.EmailCampaigns.GetSharedURL(ctx, 12)
if err != nil {
	return err
}
fmt.Println(res.SharedURL)
```

### EmailCampaigns.List

Lista as campanhas de e-mail criadas na conta, permitindo filtrar por tipo, situação e nível de detalhamento.

**Quando usar:** Montar um histórico de disparos enviados ou agendados em um painel interno de marketing.

**Rota da API:** `GET /emailCampaigns`

```go
func (s *EmailCampaignsService) List(ctx context.Context, opts *EmailCampaignListOptions) (EmailCampaignListResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Type` | `string` | Não | Filtra as campanhas pelo tipo (como clássica ou acionada por automação). |
| `opts.Status` | `string` | Não | Filtra as campanhas pela situação atual (como rascunho, agendada, enviada ou suspensa). |
| `opts.Statistics` | `string` | Não | Seleciona o nível de estatísticas retornado junto com cada campanha listada. |
| `opts.StartDate` | `string` | Não | Data inicial do período usado para filtrar as campanhas retornadas. |
| `opts.EndDate` | `string` | Não | Data final do período usado para filtrar as campanhas retornadas. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de campanhas retornadas por página na consulta. |
| `opts.Offset` | `*int64` | Não | Posição inicial da listagem, usada para avançar entre páginas de resultados. |
| `opts.Sort` | `string` | Não | Ordem de classificação das campanhas retornadas (por exemplo, crescente ou decrescente). |
| `opts.ExcludeHTMLContent` | `*bool` | Não | Quando verdadeiro, remove o conteúdo HTML das campanhas na listagem para reduzir o tamanho da resposta. |
| `opts.ExcludePDFAttachment` | `*bool` | Não | Quando verdadeiro, omite informações de anexos PDF na resposta da listagem. |

**Retorno:** `(EmailCampaignListResult, *Response, error)`. Devolve a lista de campanhas encontradas com a contagem total, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Campaigns` | `[]EmailCampaignListResultCampaignItem` | Lista de campanhas de e-mail retornadas conforme os filtros aplicados. |
| `Count` | `int64` | Quantidade total de campanhas de e-mail encontradas para a consulta. |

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
res, _, err := client.EmailCampaigns.List(ctx, &brevo.EmailCampaignListOptions{
	Status: "sent",
	Sort:   "desc",
})
if err != nil {
	return err
}
fmt.Println(res.Count, len(res.Campaigns))
```

### EmailCampaigns.SendNow

Dispara imediatamente uma campanha de e-mail para os destinatários configurados. Esta ação envia e-mails reais aos clientes finais, consome créditos da conta, não pode ser desfeita depois de iniciada e não tem nova tentativa automática.

**Quando usar:** Iniciar o envio imediato de uma campanha já revisada sem aguardar agendamento futuro.

**Rota da API:** `POST /emailCampaigns/{campaignId}/sendNow`

```go
func (s *EmailCampaignsService) SendNow(ctx context.Context, campaignID int64) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `campaignID` | `int64` | Sim | Identificador numérico da campanha de e-mail que será enviada agora. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando o início do disparo e um eventual erro.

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
resp, err := client.EmailCampaigns.SendNow(ctx, 12)
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### EmailCampaigns.SendReport

Envia por e-mail o relatório em PDF com os resultados de uma campanha para os endereços informados. Esta ação dispara mensagens reais para os destinatários escolhidos.

**Quando usar:** Encaminhar o resumo em PDF com os resultados da campanha para a diretoria ou clientes.

**Rota da API:** `POST /emailCampaigns/{campaignId}/sendReport`

```go
func (s *EmailCampaignsService) SendReport(ctx context.Context, campaignID int64, req SendReportParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `campaignID` | `int64` | Sim | Identificador numérico da campanha cujo relatório será enviado por e-mail. |
| `req.Email.Body` | `string` | Sim | Texto personalizado exibido no corpo do e-mail que acompanha o relatório. |
| `req.Email.To` | `[]string` | Sim | Lista de endereços de e-mail que vão receber o relatório da campanha. |
| `req.Language` | `string` | Não | Idioma usado no conteúdo do e-mail de envio do relatório. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando o envio do relatório e um eventual erro.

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
resp, err := client.EmailCampaigns.SendReport(ctx, 12, brevo.SendReportParams{
	Language: "pt",
	Email: brevo.SendReportParamsEmail{
		To:   []string{"ana@example.com"},
		Body: "Segue o relatorio da campanha.",
	},
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### EmailCampaigns.SendTest

Envia uma prévia da campanha de e-mail para uma lista de endereços de teste antes do disparo oficial. Esta ação dispara e-mails reais para os endereços informados e não tem nova tentativa automática.

**Quando usar:** Validar visualização, links e personalização na caixa de entrada da equipe antes do disparo oficial.

**Rota da API:** `POST /emailCampaigns/{campaignId}/sendTest`

```go
func (s *EmailCampaignsService) SendTest(ctx context.Context, campaignID int64, req SendTestEmailParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `campaignID` | `int64` | Sim | Identificador numérico da campanha de e-mail que será testada. |
| `req.EmailTo` | `[]string` | Não | Lista de endereços de e-mail que vão receber a mensagem de teste. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando o envio de teste e um eventual erro.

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
resp, err := client.EmailCampaigns.SendTest(ctx, 12, brevo.SendTestEmailParams{
	EmailTo: []string{"ana@example.com"},
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### EmailCampaigns.Update

Atualiza as configurações, o conteúdo, os destinatários ou o agendamento de uma campanha de e-mail existente.

**Quando usar:** Ajustar assunto, texto de prévia, conteúdo ou horário de uma campanha ainda em rascunho ou agendada.

**Rota da API:** `PUT /emailCampaigns/{campaignId}`

```go
func (s *EmailCampaignsService) Update(ctx context.Context, campaignID int64, req EmailCampaignUpdateParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `campaignID` | `int64` | Sim | Identificador numérico da campanha de e-mail que será atualizada. |
| `req.ABTesting` | `*bool` | Não | Define se a campanha vai usar teste A/B para comparar duas versões de assunto antes do disparo principal. |
| `req.AttachmentURL` | `string` | Não | Endereço completo (URL absoluta) de um arquivo hospedado na internet para enviar como anexo do e-mail, sem aceitar arquivo local. |
| `req.EmailExpirationDate.Duration` | `*int64` | Não | Quantidade de tempo após o qual o e-mail expira na caixa do destinatário, recurso voltado a reduzir a pegada de carbono. |
| `req.EmailExpirationDate.Unit` | `string` | Não | Unidade de medida usada junto com a duração para definir o prazo de expiração do e-mail. |
| `req.Footer` | `string` | Não | Texto ou código HTML exibido no rodapé da campanha de e-mail. |
| `req.Header` | `string` | Não | Texto ou código HTML exibido no cabeçalho da campanha de e-mail. |
| `req.HTMLContent` | `string` | Não | Corpo completo da mensagem em HTML. É obrigatório quando não são informados endereço HTML nem modelo pronto. |
| `req.HTMLURL` | `string` | Não | Endereço público (URL) de onde a Brevo busca o HTML da mensagem. É obrigatório quando não são informados corpo HTML nem modelo pronto. |
| `req.IncreaseRate` | `*int64` | Não | Percentual ou ritmo de aumento diário do volume de envio durante o aquecimento de IP. Obrigatório quando o aquecimento está ativado. |
| `req.InitialQuota` | `*int64` | Não | Quantidade inicial de e-mails enviada no começo do aquecimento de IP. Obrigatório quando o aquecimento está ativado. |
| `req.InlineImageActivation` | `*bool` | Não | Quando verdadeiro, incorpora as imagens diretamente dentro do e-mail em vez de carregá-las por links externos. |
| `req.IPWarmupEnable` | `*bool` | Não | Ativa o aquecimento gradual de envio para clientes que usam endereço IP dedicado. |
| `req.MirrorActive` | `*bool` | Não | Quando verdadeiro, habilita o link de versão espelho para o destinatário abrir o e-mail no navegador. |
| `req.Name` | `string` | Não | Nome interno da campanha para identificação no painel da Brevo. |
| `req.Params` | `map[string]any` | Não | Mapa de variáveis personalizadas preenchidas dinamicamente no corpo de campanhas clássicas. |
| `req.PreviewText` | `string` | Não | Texto de prévia (pré-cabeçalho) exibido ao lado do assunto na caixa de entrada do destinatário. |
| `req.Recipients.ExclusionListIDs` | `[]int64` | Não | Lista de identificadores numéricos das listas de contatos que não devem receber esta campanha. |
| `req.Recipients.ExclusionSegmentIDs` | `[]int64` | Não | Lista de identificadores numéricos dos segmentos de contatos que não devem receber esta campanha. |
| `req.Recipients.ListIDs` | `[]int64` | Não | Lista de identificadores numéricos das listas de contatos que vão receber esta campanha. |
| `req.Recipients.SegmentIDs` | `[]int64` | Não | Lista de identificadores numéricos dos segmentos de contatos que vão receber esta campanha. |
| `req.Recurring` | `*bool` | Não | Indica se a campanha funciona de forma recorrente para disparos automáticos repetidos. |
| `req.ReplyTo` | `string` | Não | Endereço de e-mail que recebe as respostas quando os destinatários clicam em responder. |
| `req.ScheduledAt` | `string` | Não | Data e horário em UTC (formato YYYY-MM-DDTHH:mm:ss.SSSZ) para agendar o disparo automático da campanha. |
| `req.SendAtBestTime` | `*bool` | Não | Quando verdadeiro, faz a Brevo escolher o melhor horário de envio para cada destinatário. |
| `req.Sender.Email` | `string` | Não | Endereço de e-mail do remetente que aparece para quem recebe a campanha. |
| `req.Sender.ID` | `*int64` | Não | Identificador numérico de um remetente já cadastrado na conta da Brevo. |
| `req.Sender.Name` | `string` | Não | Nome de exibição do remetente mostrado na caixa de entrada do cliente. |
| `req.SplitRule` | `*int64` | Não | Percentual da base separado para os grupos de teste em uma campanha A/B. |
| `req.Subject` | `string` | Não | Linha de assunto exibida na caixa de entrada do destinatário. |
| `req.SubjectA` | `string` | Não | Primeira opção de assunto testada na campanha A/B. |
| `req.SubjectB` | `string` | Não | Segunda opção de assunto testada na campanha A/B. |
| `req.Tag` | `string` | Não | Etiqueta de texto usada para agrupar e filtrar a campanha em relatórios. |
| `req.ToField` | `string` | Não | Expressão usada para personalizar o campo Para do e-mail com dados do contato. |
| `req.UnsubscriptionPageID` | `string` | Não | Identificador da página personalizada de descadastramento usada nos links de saída da campanha. |
| `req.UpdateFormID` | `string` | Não | Identificador do formulário de atualização de perfil. Obrigatório ao usar um modelo que contenha a marcação de atualização de perfil. |
| `req.UTMCampaign` | `string` | Não | Valor personalizado do parâmetro utm_campaign adicionado aos links para rastreamento de marketing. |
| `req.UTMContent` | `string` | Não | Valor personalizado do parâmetro utm_content adicionado aos links para diferenciar variações do anúncio ou e-mail. |
| `req.UTMID` | `string` | Não | Valor personalizado do parâmetro utm_id adicionado aos links para identificar a campanha nas ferramentas de análise. |
| `req.UTMMedium` | `string` | Não | Valor personalizado do parâmetro utm_medium adicionado aos links para indicar o meio de origem do tráfego. |
| `req.UTMSource` | `string` | Não | Valor personalizado do parâmetro utm_source adicionado aos links para indicar a origem do tráfego. |
| `req.UTMTerm` | `string` | Não | Valor personalizado do parâmetro utm_term adicionado aos links para registrar termos ou palavras-chave. |
| `req.WinnerCriteria` | `string` | Não | Métrica usada para decidir qual versão vence o teste A/B (como aberturas ou cliques). |
| `req.WinnerDelay` | `*int64` | Não | Tempo de espera antes de a Brevo escolher a versão vencedora do teste A/B e disparar para o restante da base. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a atualização e um eventual erro.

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
resp, err := client.EmailCampaigns.Update(ctx, 12, brevo.EmailCampaignUpdateParams{
	Subject:     "Novidades de Janeiro",
	PreviewText: "Confira os destaques da semana",
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### EmailCampaigns.UpdateStatus

Altera a situação operacional de uma campanha de e-mail (por exemplo, suspender, retomar ou arquivar). Esta ação modifica o estado da campanha na conta e não tem nova tentativa automática.

**Quando usar:** Pausar um envio agendado, retomar uma campanha suspensa ou arquivar disparos antigos.

**Rota da API:** `PUT /emailCampaigns/{campaignId}/status`

```go
func (s *EmailCampaignsService) UpdateStatus(ctx context.Context, campaignID int64, req UpdateCampaignStatusParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `campaignID` | `int64` | Sim | Identificador numérico da campanha de e-mail que terá a situação alterada. |
| `req.Status` | `string` | Não | Nova situação desejada para a campanha (como suspensa, arquivada ou em fila). |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a troca de situação e um eventual erro.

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
resp, err := client.EmailCampaigns.UpdateStatus(ctx, 12, brevo.UpdateCampaignStatusParams{
	Status: "suspended",
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### EmailCampaigns.UploadImage

Importa uma imagem a partir de uma URL pública para a galeria de imagens da conta na Brevo, deixando o arquivo pronto para uso em campanhas.

**Quando usar:** Hospedar um banner ou foto na biblioteca da conta antes de referenciá-lo no HTML da campanha.

**Rota da API:** `POST /emailCampaigns/images`

```go
func (s *EmailCampaignsService) UploadImage(ctx context.Context, req UploadCampaignImageParams) (UploadCampaignImageResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.ImageURL` | `string` | Sim | Endereço público (URL) da imagem que a Brevo deve baixar e guardar na galeria. |
| `req.Name` | `string` | Não | Nome opcional atribuído à imagem dentro da galeria da conta. |

**Retorno:** `(UploadCampaignImageResult, *Response, error)`. Devolve os dados da imagem salva na galeria (incluindo o novo endereço hospedado na Brevo), a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `URL` | `string` | Endereço web hospedado pela Brevo para a imagem enviada. |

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
res, _, err := client.EmailCampaigns.UploadImage(ctx, brevo.UploadCampaignImageParams{
	ImageURL: "https://cdn.example.com/banner.png",
	Name:     "banner-janeiro.png",
})
if err != nil {
	return err
}
fmt.Println(res.URL)
```

