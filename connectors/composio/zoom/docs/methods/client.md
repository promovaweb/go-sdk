# Client (Zoom (Composio) SDK para Go)

Cliente principal do Zoom via Composio. Reúne as 113 ações do catálogo do Zoom, os utilitários de alto nível para reuniões, presença, gravações, transcrições e resumos, e pode ser compartilhado entre goroutines.

### Client.AddMeetingRegistrant

Inscreve uma pessoa em uma reunião do Zoom que exige cadastro prévio, podendo aprovar automaticamente e disparar e-mail de confirmação com link individual. A inscrição não é desfeita nem repetida de forma automática.

**Quando usar:** Ao integrar uma página de captura ou checkout que registra alunos e clientes diretamente na reunião assim que concluem o formulário.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AddMeetingRegistrant(ctx context.Context, in AddMeetingRegistrantParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.Org` | `string` | Não | Nome da organização ou empresa informada pelo inscrito. |
| `in.Zip` | `string` | Não | Código postal ou CEP informado pelo participante inscrito. |
| `in.City` | `string` | Não | Cidade informada no cadastro do inscrito. |
| `in.Email` | `string` | Sim | Endereço de e-mail principal do participante inscrito. |
| `in.Phone` | `string` | Não | Telefone de contato informado pelo inscrito. |
| `in.State` | `string` | Não | Estado ou província informados pelo participante inscrito. |
| `in.Address` | `string` | Não | Endereço residencial ou comercial informado pelo inscrito. |
| `in.Country` | `string` | Não | Código de duas letras do país do inscrito segundo o padrão adotado pelo Zoom. |
| `in.Comments` | `string` | Não | Dúvidas ou observações livres enviadas pelo inscrito no formulário. |
| `in.Industry` | `string` | Não | Setor de atuação informado pelo inscrito. |
| `in.Language` | `string` | Não | Código de idioma preferido para os e-mails de confirmação enviados ao inscrito. |
| `in.JobTitle` | `string` | Não | Cargo ocupado pelo participante inscrito. |
| `in.LastName` | `string` | Sim | Sobrenome do participante inscrito. |
| `in.FirstName` | `string` | Sim | Primeiro nome do participante inscrito. |
| `in.MeetingID` | `int64` | Sim | Identificador numérico da reunião ou UUID de uma instância específica. |
| `in.AutoApprove` | `*bool` | Não | Quando verdadeiro, aprova imediatamente a inscrição mesmo que a reunião exija revisão manual. |
| `in.OccurrenceIDs` | `string` | Não | Identificadores de ocorrências separados por vírgula em eventos recorrentes. |
| `in.NoOfEmployees` | `string` | Não | Faixa de quantidade de funcionários informada pela empresa do inscrito. |
| `in.CustomQuestions` | `[]json.RawMessage` | Não | Respostas às perguntas personalizadas configuradas no formulário de inscrição. |
| `in.PurchasingTimeFrame` | `string` | Não | Prazo estimado de compra informado pelo inscrito no formulário. |
| `in.RoleInPurchaseProcess` | `string` | Não | Papel desempenhado pelo inscrito no processo de compra. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Dados da inscrição confirmada no Zoom, incluindo link individual de acesso quando retornado, além do log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
aprovar := true
res, _, err := client.AddMeetingRegistrant(ctx, zoom.AddMeetingRegistrantParams{
	MeetingID:   81234567890,
	Email:       "ana@example.com",
	FirstName:   "Ana",
	LastName:    "Silva",
	AutoApprove: &aprovar,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.AddProjectCollaborators

Concede acesso de colaboração a usuários ou canais em um projeto de quadros brancos, enviando notificação de convite salvo quando o silenciamento está ativado.

**Quando usar:** Quando uma nova equipe entra em um projeto de quadros brancos e precisa receber permissão em lote logo após o onboarding.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AddProjectCollaborators(ctx context.Context, in AddProjectCollaboratorsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.ProjectID` | `string` | Sim | Identificador único do projeto de quadros brancos alvo da operação. |
| `in.Collaborators` | `[]json.RawMessage` | Sim | Lista de objetos JSON com e-mails, canais ou usuários e seus respectivos papéis de acesso. |
| `in.InviteMessage` | `string` | Não | Mensagem personalizada enviada no convite de colaboração. |
| `in.SkipNotifications` | `*bool` | Não | Quando verdadeiro, evita o disparo de e-mails ou alertas ao adicionar colaboradores. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação dos colaboradores adicionados ao projeto, identificador de log e resposta HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
silenciar := false
res, _, err := client.AddProjectCollaborators(ctx, zoom.AddProjectCollaboratorsParams{
	ProjectID:         "proj_exemplo_01",
	Collaborators:     []json.RawMessage{json.RawMessage(`{"email":"ana@example.com","role":"editor"}`)},
	InviteMessage:     "Bem-vinda ao projeto de planejamento.",
	SkipNotifications: &silenciar,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.AddWebinarRegistrant

Registra um participante em um webinar do Zoom e aciona o fluxo de confirmação configurado no evento, gerando convite nominal que não pode ser revertido automaticamente.

**Quando usar:** Em campanhas de lançamento ou transmissões ao vivo onde cada lead cadastrado no site precisa receber imediatamente seu link pessoal do webinar.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AddWebinarRegistrant(ctx context.Context, in AddWebinarRegistrantParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.Org` | `string` | Não | Nome da organização ou empresa informada pelo inscrito. |
| `in.Zip` | `string` | Não | Código postal ou CEP informado pelo participante inscrito. |
| `in.City` | `string` | Não | Cidade informada no cadastro do inscrito. |
| `in.Email` | `string` | Sim | Endereço de e-mail principal do participante inscrito. |
| `in.Phone` | `string` | Não | Telefone de contato informado pelo inscrito. |
| `in.State` | `string` | Não | Estado ou província informados pelo participante inscrito. |
| `in.Address` | `string` | Não | Endereço residencial ou comercial informado pelo inscrito. |
| `in.Country` | `string` | Não | Código de duas letras do país do inscrito segundo o padrão adotado pelo Zoom. |
| `in.Comments` | `string` | Não | Dúvidas ou observações livres enviadas pelo inscrito no formulário. |
| `in.Industry` | `string` | Não | Setor de atuação informado pelo inscrito. |
| `in.Language` | `string` | Não | Código de idioma preferido para os e-mails de confirmação enviados ao inscrito. |
| `in.JobTitle` | `string` | Não | Cargo ocupado pelo participante inscrito. |
| `in.LastName` | `string` | Não | Sobrenome do participante inscrito. |
| `in.SourceID` | `string` | Não | Identificador da origem de rastreamento vinculada à inscrição do webinar. |
| `in.FirstName` | `string` | Sim | Primeiro nome do participante inscrito. |
| `in.WebinarID` | `string` | Sim | Identificador numérico ou UUID do webinar alvo da operação. |
| `in.OccurrenceIDs` | `string` | Não | Identificadores de ocorrências separados por vírgula em eventos recorrentes. |
| `in.NoOfEmployees` | `string` | Não | Faixa de quantidade de funcionários informada pela empresa do inscrito. |
| `in.CustomQuestions` | `[]json.RawMessage` | Não | Respostas às perguntas personalizadas configuradas no formulário de inscrição. |
| `in.PurchasingTimeFrame` | `string` | Não | Prazo estimado de compra informado pelo inscrito no formulário. |
| `in.RoleInPurchaseProcess` | `string` | Não | Papel desempenhado pelo inscrito no processo de compra. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Registro do inscrito no webinar com os dados retornados pelo Zoom e o identificador de execução no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.AddWebinarRegistrant(ctx, zoom.AddWebinarRegistrantParams{
	WebinarID: "98765432101",
	Email:     "ana@example.com",
	FirstName: "Ana",
	LastName:  "Silva",
	Org:       "Empresa Exemplo",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.AddWhiteboardCollaborator

Inclui colaboradores com papéis definidos em um quadro branco específico, disparando aviso por e-mail ou aplicativo a menos que as notificações sejam suprimidas.

**Quando usar:** Ao liberar edição ou visualização de um mapa mental ou diagrama colaborativo para participantes de uma oficina.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AddWhiteboardCollaborator(ctx context.Context, in AddWhiteboardCollaboratorParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.Collaborators` | `[]json.RawMessage` | Sim | Lista de objetos JSON com e-mails, canais ou usuários e seus respectivos papéis de acesso. |
| `in.WhiteboardID` | `string` | Sim | Identificador único do quadro branco alvo da ação. |
| `in.InviteMessage` | `string` | Não | Mensagem personalizada enviada no convite de colaboração. |
| `in.SkipNotifications` | `*bool` | Não | Quando verdadeiro, evita o disparo de e-mails ou alertas ao adicionar colaboradores. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Resposta da API do Zoom confirmando o compartilhamento do quadro branco e o log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
silenciar := true
res, _, err := client.AddWhiteboardCollaborator(ctx, zoom.AddWhiteboardCollaboratorParams{
	WhiteboardID:      "wb_exemplo_01",
	Collaborators:     []json.RawMessage{json.RawMessage(`{"email":"ana@example.com","role":"editor"}`)},
	SkipNotifications: &silenciar,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ApplyWhiteboardClassification

Associa um rótulo de classificação de segurança ou confidencialidade a um quadro branco existente na conta.

**Quando usar:** Em políticas de governança que rotulam automaticamente quadros financeiros ou jurídicos como confidenciais logo após a criação.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ApplyWhiteboardClassification(ctx context.Context, in ApplyWhiteboardClassificationParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.WhiteboardID` | `string` | Sim | Identificador único do quadro branco alvo da ação. |
| `in.ClassificationID` | `string` | Sim | Identificador único do rótulo de classificação aplicado ou editado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorno da aplicação do rótulo no quadro branco junto com o log do Composio e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.ApplyWhiteboardClassification(ctx, zoom.ApplyWhiteboardClassificationParams{
	WhiteboardID:     "wb_exemplo_01",
	ClassificationID: "cls_confidencial_01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.AttendanceReport

Coleta todas as páginas de participantes de uma reunião encerrada, agrupa entradas da mesma pessoa e funde intervalos sobrepostos para não somar duas vezes quem conectou em mais de um aparelho.

**Quando usar:** Ao gerar certificados de presença, contabilizar carga horária de aulas ao vivo ou auditar participação real de equipes em treinamentos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AttendanceReport(ctx context.Context, req AttendanceRequest) (AttendanceResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `req.MeetingID` | `string` | Não | Identificador numérico da reunião ou UUID da instância encerrada; barras são codificadas automaticamente. |
| `req.MeetingEndTime` | `*time.Time` | Não | Horário de encerramento opcional usado para fechar sessões sem registro de saída como estimadas. |
| `req.PageSize` | `int` | Não | Quantidade de registros de participação solicitados por página. |
| `req.MaxPages` | `int` | Não | Número máximo de páginas consultadas antes de encerrar a paginação. |

**Retorno:** `(AttendanceResult, error)`. Relatório de presença ordenado por horário de entrada com duração líquida por pessoa e rastreamento das chamadas.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MeetingID` | `string` | Identificador normalizado da reunião consultada na geração do relatório. |
| `Entries` | `[]AttendanceEntry` | Lista ordenada de participantes com duração total e sessões consolidadas. |
| `PagesRead` | `int` | Quantidade de páginas de participantes consultadas no Zoom. |
| `Truncated` | `bool` | Verdadeiro quando restaram páginas não lidas ao atingir o limite configurado. |
| `LogIDs` | `[]string` | Lista dos identificadores de log do Composio de cada página buscada. |
| `Raw` | `json.RawMessage` | Resposta JSON bruta da última página consultada. |
| `Raws` | `[]json.RawMessage` | Todas as respostas JSON brutas recebidas durante a paginação. |

**Erros para tratar:**

- `ErrRepeatedPageToken`: O cursor de paginação se repetiu durante a leitura. Os participantes já consolidados acompanham o erro.
- `ErrUnrecognizedResponse`: Um registro de participante veio sem nenhum identificador ou fora do formato esperado. Revise a resposta bruta.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
fim := time.Date(2026, 6, 15, 16, 0, 0, 0, time.UTC)
relatorio, err := client.AttendanceReport(ctx, zoom.AttendanceRequest{
	MeetingID:      "81234567890",
	MeetingEndTime: &fim,
	PageSize:       100,
})
if err != nil {
	return err
}
fmt.Println(len(relatorio.Entries), relatorio.PagesRead)
```

### Client.CreateIQConversation

Registra uma conversa na interface legada do Zoom IQ. O catálogo marca esta ação como obsoleta em favor da criação de conversas no Zoom Revenue Accelerator.

**Quando usar:** Somente durante a manutenção de fluxos legados que ainda dependem da estrutura antiga do Zoom IQ antes da migração para o Revenue Accelerator.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateIQConversation(ctx context.Context, in CreateIQConversationParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.Topic` | `string` | Não | Título ou assunto principal atribuído à reunião ou conversa. |
| `in.HostID` | `string` | Não | Identificador de usuário ou e-mail do anfitrião associado à conversa. |
| `in.Duration` | `*int64` | Não | Duração total da conversa gravada em segundos. |
| `in.MeetingID` | `string` | Não | Identificador numérico da reunião ou UUID de uma instância específica. |
| `in.StartTime` | `string` | Não | Data e horário de início do encontro ou da conversa no formato ISO 8601. |
| `in.PrimaryLanguage` | `string` | Não | Código do idioma principal falado na conversa para orientar a análise automática. |
| `in.ConversationType` | `string` | Não | Categoria da conversa, como reunião, ligação telefônica ou gravação externa. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Identificadores e metadados da conversa criada no Zoom IQ, acompanhados do log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
duracao := int64(1800)
res, _, err := client.CreateIQConversation(ctx, zoom.CreateIQConversationParams{
	Topic:            "Demonstração comercial",
	HostID:           "ana@example.com",
	Duration:         &duracao,
	StartTime:        "2026-06-15T14:00:00Z",
	PrimaryLanguage:  "pt",
	ConversationType: "meeting",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateIQConversationComment

Publica um comentário ancorado em uma conversa da API legada do Zoom IQ, podendo mencionar usuários ou equipes. Prefira o equivalente do Zoom Revenue Accelerator em integrações novas.

**Quando usar:** Para manter integrações antigas de revisão de ligações no Zoom IQ enquanto a conta ainda migra seus comentários para o Revenue Accelerator.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateIQConversationComment(ctx context.Context, in CreateIQConversationCommentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.Comment` | `string` | Sim | Texto do comentário publicado ou atualizado na conversa. |
| `in.IsPrivate` | `*bool` | Não | Indica se o comentário fica restrito a usuários específicos em vez de visível a todos na conversa. |
| `in.ConversationID` | `string` | Sim | Identificador único da conversa registrada na plataforma de análise. |
| `in.MentionTeamIDs` | `[]string` | Não | Identificadores de equipes mencionadas no corpo do comentário. |
| `in.MentionUserIDs` | `[]string` | Não | Identificadores de usuários mencionados no corpo do comentário. |
| `in.ParentCommentID` | `string` | Não | Identificador do comentário principal quando a publicação é uma resposta encadeada. |
| `in.TimeInRecording` | `string` | Não | Marca de tempo no formato HH:MM:SS em que o comentário fica ancorado na gravação. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Objeto retornado pelo Zoom para o comentário criado e o registro de log no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
privado := false
res, _, err := client.CreateIQConversationComment(ctx, zoom.CreateIQConversationCommentParams{
	ConversationID:  "conv_exemplo_01",
	Comment:         "Validar objeção de preço citada neste trecho.",
	IsPrivate:       &privado,
	TimeInRecording: "00:12:30",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateIQUserConversation

Cria uma conversa associada a um usuário específico pelo fluxo legado do Zoom IQ, mantido apenas para compatibilidade até a adoção do Zoom Revenue Accelerator.

**Quando usar:** Ao sustentar rotinas antigas que importam chamadas por vendedor no Zoom IQ sem quebrar scripts já em produção.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateIQUserConversation(ctx context.Context, in CreateIQUserConversationParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.ID` | `string` | Não | Identificador único do recurso alvo na conta Zoom. |
| `in.Type` | `string` | Não | Categoria ou código que identifica o tipo de reunião, webinar, conversa, arquivo ou indicador. |
| `in.Topic` | `string` | Não | Título ou assunto principal atribuído à reunião ou conversa. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Payload retornado com os dados da conversa de usuário no Zoom IQ e o log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.CreateIQUserConversation(ctx, zoom.CreateIQUserConversationParams{
	ID:    "me",
	Type:  "meeting",
	Topic: "Ligação de descoberta",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateMeeting

Cria uma reunião instantânea, agendada ou recorrente diretamente pela ferramenta bruta do Zoom, aceitando todas as regras de sala, recorrência e notificações. Não faz nova tentativa automática em caso de falha.

**Quando usar:** Quando você precisa configurar parâmetros avançados do Zoom, como recorrência detalhada, salas simultâneas ou interpretação de idiomas, além do que o auxiliar de agendamento expõe.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateMeeting(ctx context.Context, in CreateMeetingParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.Type` | `*int64` | Não | Código do tipo de reunião: 1 instantânea, 2 agendada, 3 recorrente sem horário fixo ou 8 recorrente com horário fixo. |
| `in.Topic` | `string` | Não | Título ou assunto principal atribuído à reunião ou conversa. |
| `in.Agenda` | `string` | Não | Pauta ou descrição detalhada apresentada no convite da reunião. |
| `in.UserID` | `string` | Não | Identificador de usuário ou endereço de e-mail da conta alvo no Zoom. |
| `in.Duration` | `*int64` | Não | Duração prevista da reunião em minutos. |
| `in.Password` | `string` | Não | Senha de acesso exigida para ingressar na reunião. |
| `in.Timezone` | `string` | Não | Fuso horário IANA aplicado na interpretação de datas e horários da requisição. |
| `in.StartTime` | `string` | Não | Data e horário de início do encontro ou da conversa no formato ISO 8601. |
| `in.TemplateID` | `string` | Não | Identificador do modelo de reunião configurado pelo administrador da conta. |
| `in.PreSchedule` | `*bool` | Não | Indica se a reunião está sendo pré-agendada por meio da integração com calendário externo. |
| `in.ScheduleFor` | `string` | Não | E-mail ou identificador do usuário em nome de quem a reunião está sendo agendada. |
| `in.SettingsAudio` | `string` | Não | Meio de áudio liberado aos participantes: computador, telefone ou ambos. |
| `in.TrackingFields` | `[]json.RawMessage` | Não | Lista em JSON de campos de rastreamento corporativo associados à reunião. |
| `in.DefaultPassword` | `*bool` | Não | Solicita ao Zoom que aplique automaticamente a senha padrão configurada para o usuário. |
| `in.RecurrenceType` | `*int64` | Não | Código da frequência de recorrência: diária, semanal ou mensal. |
| `in.SettingsUsePmi` | `*bool` | Não | Utiliza o identificador pessoal de reunião do anfitrião em vez de gerar um número aleatório. |
| `in.SettingsJbhTime` | `*int64` | Não | Limite de antecedência permitido para entrada antes do anfitrião. |
| `in.SettingsResources` | `[]json.RawMessage` | Não | Lista em JSON com materiais ou recursos anexados à reunião. |
| `in.SettingsWatermark` | `*bool` | Não | Exibe marca d'água identificadora sobre telas compartilhadas na reunião. |
| `in.SettingsCnMeeting` | `*bool` | Não | Indica se a reunião deve ser hospedada em servidores na China. |
| `in.SettingsFocusMode` | `*bool` | Não | Inicia a reunião em modo de foco, limitando o vídeo dos participantes ao anfitrião. |
| `in.SettingsHostVideo` | `*bool` | Não | Liga automaticamente a câmera do anfitrião ao iniciar a reunião. |
| `in.SettingsInMeeting` | `*bool` | Não | Indica se a reunião deve ser hospedada em servidores na Índia. |
| `in.RecurrenceEndTimes` | `*int64` | Não | Quantidade total de repetições antes de encerrar automaticamente a série recorrente. |
| `in.SettingsContactName` | `string` | Não | Nome do responsável exibido na página de inscrição da reunião. |
| `in.SettingsWaitingRoom` | `*bool` | Não | Mantém participantes na sala de espera até liberação manual do anfitrião. |
| `in.RecurrenceMonthlyDay` | `*int64` | Não | Dia fixo do mês em que uma reunião recorrente mensal se repete. |
| `in.RecurrenceWeeklyDays` | `string` | Sim | Dias da semana em que uma reunião recorrente semanal acontece. |
| `in.SettingsApprovalType` | `*int64` | Não | Código que define se a inscrição é automática, manual ou desativada. |
| `in.SettingsContactEmail` | `string` | Não | E-mail de contato exibido na página de inscrição da reunião. |
| `in.RecurrenceMonthlyWeek` | `*int64` | Não | Semana do mês utilizada no agendamento de recorrência mensal. |
| `in.SettingsAutoRecording` | `string` | Não | Configuração de gravação automática ao iniciar: local, nuvem ou nenhuma. |
| `in.SettingsEncryptionType` | `string` | Não | Tipo de criptografia adotado na sala, como avançada ou ponta a ponta. |
| `in.SettingsPrivateMeeting` | `*bool` | Não | Define a reunião como privada, ocultando detalhes de visualização pública. |
| `in.RecurrenceEndDateTime` | `string` | Não | Data e horário limite após os quais a série recorrente deixa de gerar encontros. |
| `in.SettingsInternalMeeting` | `*bool` | Não | Marca a reunião como interna, restrita ao ambiente da organização. |
| `in.SettingsMeetingInvitees` | `[]json.RawMessage` | Não | Lista em JSON dos convidados pré-adicionados ao agendamento. |
| `in.SettingsMuteUponEntry` | `*bool` | Não | Mantém o microfone dos participantes silenciado no momento da entrada. |
| `in.RecurrenceRepeatInterval` | `*int64` | Não | Intervalo entre repetições sucessivas da reunião recorrente. |
| `in.SettingsAlternativeHosts` | `string` | Não | E-mails ou identificadores de anfitriões alternativos separados por ponto e vírgula. |
| `in.SettingsJoinBeforeHost` | `*bool` | Não | Autoriza que convidados entrem na sala antes da chegada do anfitrião. |
| `in.SettingsParticipantVideo` | `*bool` | Não | Liga automaticamente a câmera dos participantes ao ingressarem na reunião. |
| `in.SettingsRegistrationType` | `*int64` | Não | Regra de inscrição para séries recorrentes: única, por ocorrência ou múltipla. |
| `in.SettingsCloseRegistration` | `*bool` | Não | Encerra automaticamente novas inscrições após a data do evento. |
| `in.SettingsEmailNotification` | `*bool` | Não | Define se anfitriões alternativos e agendadores recebem avisos por e-mail. |
| `in.SettingsShowShareButton` | `*bool` | Não | Exibe botões de compartilhamento em redes sociais na página de inscrição. |
| `in.RecurrenceMonthlyWeekDay` | `*int64` | Não | Dia da semana combinado com a semana do mês na recorrência mensal. |
| `in.SettingsBreakoutRoomRooms` | `[]json.RawMessage` | Não | Definições em JSON das salas simultâneas e dos participantes pré-alocados. |
| `in.SettingsAuthenticationOption` | `string` | Não | Identificador da regra de autenticação exigida para entrar na sala. |
| `in.SettingsBreakoutRoomEnable` | `*bool` | Não | Habilita a pré-atribuição de salas simultâneas antes do encontro. |
| `in.SettingsAudioConferenceInfo` | `string` | Não | Instruções de teleconferência de terceiros exibidas aos participantes. |
| `in.SettingsAuthenticationDomains` | `string` | Não | Domínios de e-mail autorizados quando a reunião exige autenticação corporativa. |
| `in.SettingsMeetingAuthentication` | `*bool` | Não | Exige que cada participante esteja autenticado para entrar na sala. |
| `in.SettingsAllowMultipleDevices` | `*bool` | Não | Autoriza ou impede que o mesmo participante entre simultaneamente em mais de um dispositivo. |
| `in.SettingsHostSaveVideoOrder` | `*bool` | Não | Permite que o anfitrião salve a ordenação dos vídeos na grade da sala. |
| `in.SettingsAuthenticationException` | `[]json.RawMessage` | Não | Lista em JSON de convidados dispensados da autenticação obrigatória. |
| `in.SettingsPushChangeToCalendar` | `*bool` | Não | Sincroniza automaticamente as alterações feitas na reunião com o calendário vinculado. |
| `in.SettingsGlobalDialInCountries` | `[]string` | Não | Lista de países cujos números de discagem aparecem no convite. |
| `in.SettingsAutoStartMeetingSummary` | `*bool` | Não | Inicia automaticamente o resumo do Zoom AI Companion assim que a sala abre. |
| `in.SettingsParticipantFocusedMeeting` | `*bool` | Não | Configura a sala com foco prioritário nos participantes. |
| `in.SettingsAlternativeHostUpdatePolls` | `*bool` | Não | Permite que anfitriões alternativos criem e editem enquetes da reunião. |
| `in.SettingsLanguageInterpretationEnable` | `*bool` | Não | Ativa o recurso de interpretação simultânea de idiomas na reunião. |
| `in.SettingsRegistrantsConfirmationEmail` | `*bool` | Não | Envia e-mail automático de confirmação assim que a inscrição é concluída. |
| `in.SettingsRegistrantsEmailNotification` | `*bool` | Não | Envia e-mails aos inscritos quando o status muda para aprovado, recusado ou cancelado. |
| `in.SettingsAdditionalDataCenterRegions` | `[]string` | Não | Regiões extras de data center autorizadas para rotear o tráfego da reunião. |
| `in.SettingsContinuousMeetingChatEnable` | `*bool` | Não | Ativa o chat contínuo para que mensagens permaneçam acessíveis antes e depois da reunião. |
| `in.SettingsApprovedDeniedRegionsDeniedList` | `[]string` | Não | Lista de códigos de países ou regiões bloqueados para entrar na reunião. |
| `in.SettingsAutoStartAiCompanionQuestions` | `*bool` | Não | Ativa automaticamente as perguntas ao Zoom AI Companion quando a reunião começa. |
| `in.SettingsLanguageInterpretationInterpreters` | `[]json.RawMessage` | Não | Lista em JSON dos intérpretes de idiomas designados para o encontro. |
| `in.SettingsSignLanguageInterpretationEnable` | `*bool` | Não | Ativa o suporte a intérpretes de língua de sinais durante a reunião. |
| `in.SettingsAlternativeHostsEmailNotification` | `*bool` | Não | Controla o envio de notificação por e-mail aos anfitriões alternativos. |
| `in.SettingsApprovedDeniedRegionsApprovedList` | `[]string` | Não | Lista de códigos de países ou regiões liberados para entrar na reunião. |
| `in.SettingsMeetingChatAutoAddExternalUsers` | `*bool` | Não | Adiciona automaticamente convidados externos ao chat contínuo da reunião. |
| `in.SettingsSignLanguageInterpretationInterpreters` | `[]json.RawMessage` | Não | Lista em JSON com os intérpretes de língua de sinais cadastrados para o encontro. |
| `in.SettingsApprovedOrDeniedCountriesOrRegionsEnable` | `*bool` | Não | Ativa a regra de permissão ou bloqueio geográfico de participantes. |
| `in.SettingsApprovedOrDeniedCountriesOrRegionsMethod` | `string` | Não | Define se a lista geográfica atua por permissão explícita ou bloqueio. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Resposta completa da reunião criada contendo ID, links de entrada e início, acompanhada do log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
tipo := int64(2)
duracao := int64(60)
res, _, err := client.CreateMeeting(ctx, zoom.CreateMeetingParams{
	UserID:    "me",
	Type:      &tipo,
	Topic:     "Planejamento mensal",
	StartTime: "2026-06-20T13:00:00Z",
	Timezone:  "America/Sao_Paulo",
	Duration:  &duracao,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateProject

Abre um novo projeto para organizar quadros brancos no Zoom, podendo já incluir quadros existentes e convidar colaboradores com notificação.

**Quando usar:** Ao iniciar uma nova iniciativa ou cliente e estruturar automaticamente um espaço compartilhado para todos os quadros da equipe.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateProject(ctx context.Context, in CreateProjectParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.OwnerEmail` | `string` | Não | Endereço de e-mail da pessoa definida como proprietária do recurso. |
| `in.ProjectName` | `string` | Sim | Nome de exibição do projeto de quadros brancos. |
| `in.Collaborators` | `[]json.RawMessage` | Não | Lista de objetos JSON com e-mails, canais ou usuários e seus respectivos papéis de acesso. |
| `in.InviteMessage` | `string` | Não | Mensagem personalizada enviada no convite de colaboração. |
| `in.WhiteboardIDs` | `[]string` | Não | Lista de identificadores de quadros brancos incluídos na operação em lote. |
| `in.SkipNotifications` | `*bool` | Não | Quando verdadeiro, evita o disparo de e-mails ou alertas ao adicionar colaboradores. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Dados do projeto recém-criado no Zoom, identificador do log no Composio e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.CreateProject(ctx, zoom.CreateProjectParams{
	OwnerEmail:  "ana@example.com",
	ProjectName: "Arquitetura Q3",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateWhiteboard

Cria um quadro branco vazio na conta conectada do Zoom com o nome definido na requisição.

**Quando usar:** Para provisionar quadros prontos antes de workshops, sessões de design ou dinâmicas de retrospectiva da equipe.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateWhiteboard(ctx context.Context, in CreateWhiteboardParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.Name` | `string` | Não | Nome de exibição atribuído ao recurso. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Metadados e identificador do novo quadro branco devolvidos pelo Zoom junto ao log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.CreateWhiteboard(ctx, zoom.CreateWhiteboardParams{
	Name: "Fluxo de onboarding 2026",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateWhiteboardExport

Inicia em segundo plano uma tarefa de exportação reunindo um ou mais quadros brancos para posterior acompanhamento e download.

**Quando usar:** Para gerar cópias arquiváveis de quadros estratégicos antes de encerrar um projeto ou cumprir exigências de auditoria.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateWhiteboardExport(ctx context.Context, in CreateWhiteboardExportParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.WhiteboardIDs` | `[]string` | Sim | Lista de identificadores de quadros brancos incluídos na operação em lote. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Identificador da tarefa assíncrona de exportação devolvido pelo Zoom e log da chamada no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.CreateWhiteboardExport(ctx, zoom.CreateWhiteboardExportParams{
	WhiteboardIDs: []string{"wb_exemplo_01", "wb_exemplo_02"},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateZRACRMAccounts

Importa ou atualiza em lote contas de CRM no Zoom Revenue Accelerator, alterando diretamente a base comercial vinculada às análises de chamadas.

**Quando usar:** Durante a sincronização periódica de clientes do seu CRM proprietário para associar gravações comerciais às contas corretas no Zoom.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateZRACRMAccounts(ctx context.Context, in CreateZRACRMAccountsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.Data` | `[]json.RawMessage` | Sim | Lista de registros em JSON enviados para importação ou atualização em lote no CRM. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Relatório do lote processado pelo Zoom Revenue Accelerator e o log da execução no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.CreateZRACRMAccounts(ctx, zoom.CreateZRACRMAccountsParams{
	Data: []json.RawMessage{json.RawMessage(`{"account_id":"acc_01","name":"Empresa Exemplo"}`)},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateZRACRMContacts

Grava em lote contatos comerciais no Zoom Revenue Accelerator para cruzar participantes de chamadas com a carteira do CRM.

**Quando usar:** Para espelhar contatos atualizados do time de vendas no Zoom Revenue Accelerator e enriquecer relatórios de interação.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateZRACRMContacts(ctx context.Context, in CreateZRACRMContactsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.Data` | `[]json.RawMessage` | Sim | Lista de registros em JSON enviados para importação ou atualização em lote no CRM. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Resultado da importação de contatos no Zoom Revenue Accelerator e log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.CreateZRACRMContacts(ctx, zoom.CreateZRACRMContactsParams{
	Data: []json.RawMessage{json.RawMessage(`{"contact_id":"cnt_01","email":"ana@example.com"}`)},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateZRACRMDeals

Importa, atualiza ou remove negócios de CRM em lote no Zoom Revenue Accelerator; alterações enviadas neste lote modificam imediatamente os registros comerciais.

**Quando usar:** Ao manter o funil de oportunidades sincronizado entre o CRM da empresa e os painéis de receita do Zoom.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateZRACRMDeals(ctx context.Context, in CreateZRACRMDealsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.Data` | `[]json.RawMessage` | Sim | Lista de registros em JSON enviados para importação ou atualização em lote no CRM. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Resumo do processamento em lote dos negócios de CRM e identificador de log no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.CreateZRACRMDeals(ctx, zoom.CreateZRACRMDealsParams{
	Data: []json.RawMessage{json.RawMessage(`{"deal_id":"deal_01","name":"Expansão anual"}`)},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateZRACRMLeads

Envia uma carga em lote de leads de CRM para o Zoom Revenue Accelerator, persistindo os novos registros sem desfazer automaticamente em caso de erro posterior.

**Quando usar:** Para abastecer o Zoom Revenue Accelerator com leads qualificados vindos de automações de marketing ou CRM próprio.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateZRACRMLeads(ctx context.Context, in CreateZRACRMLeadsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.Data` | `[]json.RawMessage` | Sim | Lista de registros em JSON enviados para importação ou atualização em lote no CRM. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorno da importação de leads no Zoom Revenue Accelerator junto com o log da operação.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.CreateZRACRMLeads(ctx, zoom.CreateZRACRMLeadsParams{
	Data: []json.RawMessage{json.RawMessage(`{"lead_id":"lead_01","email":"ana@example.com"}`)},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateZRACRMSettings

Registra as configurações de integração de CRM no Zoom Revenue Accelerator, incluindo moeda, etapas de funil e padrões de link para abrir registros externos.

**Quando usar:** Na implantação inicial de um CRM customizado junto ao Zoom Revenue Accelerator para padronizar links e estágios comerciais.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateZRACRMSettings(ctx context.Context, in CreateZRACRMSettingsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.CRMName` | `string` | Não | Nome de exibição atribuído à integração de CRM configurada. |
| `in.CRMType` | `string` | Sim | Identificador curto do tipo de CRM em letras e números, começando por letra, como salesforce ou hubspot. |
| `in.DealStages` | `[]json.RawMessage` | Sim | Lista em JSON com as etapas do funil de vendas configuradas para o CRM. |
| `in.CurrencyType` | `string` | Não | Sigla da moeda utilizada nos valores comerciais, como BRL, USD ou EUR. |
| `in.URLPatternDeal` | `string` | Não | Modelo de URL usado para abrir diretamente negócios no CRM externo. |
| `in.URLPatternLead` | `string` | Não | Modelo de URL usado para abrir diretamente leads no CRM externo. |
| `in.URLPatternAccount` | `string` | Não | Modelo de URL usado para abrir diretamente contas no CRM externo. |
| `in.URLPatternContact` | `string` | Não | Modelo de URL usado para abrir diretamente contatos no CRM externo. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Configuração de CRM gravada pelo Zoom Revenue Accelerator e identificador de log no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.CreateZRACRMSettings(ctx, zoom.CreateZRACRMSettingsParams{
	CRMName:      "CRM Interno",
	CRMType:      "customcrm",
	CurrencyType: "BRL",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateZRAConversation

Adiciona uma conversa gravada ao Zoom Revenue Accelerator associando anfitrião, participantes, negócio de CRM, linha do tempo e origem da mídia.

**Quando usar:** Para submeter chamadas comerciais externas ou reuniões gravadas à análise de inteligência de receita do Zoom.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateZRAConversation(ctx context.Context, in CreateZRAConversationParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.DealID` | `string` | Não | Identificador do negócio no CRM associado à conversa ou usado como filtro. |
| `in.FileID` | `string` | Não | Identificador único do arquivo já enviado para download ou importação. |
| `in.HostID` | `string` | Não | Identificador de usuário ou e-mail do anfitrião associado à conversa. |
| `in.Timeline` | `[]json.RawMessage` | Não | Linha do tempo em JSON indicando os intervalos de fala de cada participante na gravação. |
| `in.Timezone` | `string` | Não | Fuso horário IANA aplicado na interpretação de datas e horários da requisição. |
| `in.DownloadURL` | `string` | Não | Endereço HTTPS de download da gravação ou transcrição fornecido pelo Zoom. |
| `in.Participants` | `[]json.RawMessage` | Não | Lista em JSON com os participantes presentes na conversa registrada. |
| `in.MeetingEndTime` | `string` | Não | Data e horário de término da reunião ou chamada no formato ISO 8601. |
| `in.PrimaryLanguage` | `string` | Não | Código do idioma principal falado na conversa para orientar a análise automática. |
| `in.ConversationType` | `string` | Sim | Categoria da conversa, como reunião, ligação telefônica ou gravação externa. |
| `in.ConversationTopic` | `string` | Não | Título ou assunto atribuído à chamada ou reunião analisada. |
| `in.MeetingStartTime` | `string` | Sim | Data e horário de início da reunião ou chamada no formato ISO 8601. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Dados da conversa registrada no Zoom Revenue Accelerator e o identificador do log no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.CreateZRAConversation(ctx, zoom.CreateZRAConversationParams{
	HostID:            "ana@example.com",
	ConversationTopic: "Negociação de renovação",
	ConversationType:  "meeting",
	MeetingStartTime:  "2026-06-15T14:00:00Z",
	MeetingEndTime:    "2026-06-15T14:45:00Z",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateZRAConversationComment

Publica um comentário em uma conversa do Zoom Revenue Accelerator, com suporte a marcação de tempo na gravação, visibilidade privada e menções a pessoas ou equipes.

**Quando usar:** Para registrar feedbacks de coaching comercial ou destacar compromissos assumidos em um minuto específico da ligação.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateZRAConversationComment(ctx context.Context, in CreateZRAConversationCommentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.ID` | `string` | Sim | Identificador único do recurso alvo na conta Zoom. |
| `in.Comment` | `string` | Sim | Texto do comentário publicado ou atualizado na conversa. |
| `in.IsPrivate` | `*bool` | Não | Indica se o comentário fica restrito a usuários específicos em vez de visível a todos na conversa. |
| `in.MentionTeamIDs` | `[]string` | Não | Identificadores de equipes mencionadas no corpo do comentário. |
| `in.MentionUserIDs` | `[]string` | Não | Identificadores de usuários mencionados no corpo do comentário. |
| `in.ParentCommentID` | `string` | Não | Identificador do comentário principal quando a publicação é uma resposta encadeada. |
| `in.TimeInRecording` | `string` | Não | Marca de tempo no formato HH:MM:SS em que o comentário fica ancorado na gravação. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Comentário criado no Zoom Revenue Accelerator com seu identificador e o log da chamada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
privado := false
res, _, err := client.CreateZRAConversationComment(ctx, zoom.CreateZRAConversationCommentParams{
	ID:              "conv_zra_01",
	Comment:         "Ótima condução na etapa de diagnóstico.",
	IsPrivate:       &privado,
	TimeInRecording: "00:08:15",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateZRAUserConversation

Cadastra uma conversa diretamente vinculada a um usuário no Zoom Revenue Accelerator informando assunto e horário de início.

**Quando usar:** Quando uma automação registra chamadas de um executivo de contas específico sem precisar montar todos os campos de negócio e linha do tempo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateZRAUserConversation(ctx context.Context, in CreateZRAUserConversationParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.ID` | `string` | Sim | Identificador único do recurso alvo na conta Zoom. |
| `in.Topic` | `string` | Sim | Título ou assunto principal atribuído à reunião ou conversa. |
| `in.StartTime` | `string` | Sim | Data e horário de início do encontro ou da conversa no formato ISO 8601. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Informações da conversa criada para o usuário no Zoom Revenue Accelerator e log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.CreateZRAUserConversation(ctx, zoom.CreateZRAUserConversationParams{
	ID:        "me",
	Topic:     "Apresentação inicial",
	StartTime: "2026-06-15T15:00:00Z",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteIQConversation

Remove permanentemente uma conversa armazenada no Zoom IQ, eliminando o registro sem possibilidade de desfazer pela API.

**Quando usar:** Para atender a políticas de retenção de dados ou apagar gravações de teste criadas no ambiente legado do Zoom IQ.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteIQConversation(ctx context.Context, in DeleteIQConversationParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.ID` | `string` | Sim | Identificador único do recurso alvo na conta Zoom. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação de exclusão devolvida pelo Zoom IQ, log do Composio e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.DeleteIQConversation(ctx, zoom.DeleteIQConversationParams{
	ID: "conv_iq_01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteIQConversationComment

Apaga definitivamente um comentário em uma conversa do fluxo legado do Zoom IQ. Para novas integrações, prefira o método equivalente do Zoom Revenue Accelerator.

**Quando usar:** Em rotinas de moderação ou limpeza que ainda operam sobre comentários armazenados no Zoom IQ legado.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteIQConversationComment(ctx context.Context, in DeleteIQConversationCommentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.CommentID` | `string` | Sim | Identificador único do comentário dentro da conversa. |
| `in.ConversationID` | `string` | Sim | Identificador único da conversa registrada na plataforma de análise. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Resultado da remoção definitiva do comentário no Zoom IQ e identificador de log.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.DeleteIQConversationComment(ctx, zoom.DeleteIQConversationCommentParams{
	ConversationID: "conv_iq_01",
	CommentID:      "cmt_iq_01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteIQDealActivities

Exclui de forma irreversível uma ou mais atividades vinculadas a um negócio no Zoom IQ legado. Recomenda-se migrar novos fluxos para o Zoom Revenue Accelerator.

**Quando usar:** Ao limpar atividades duplicadas ou incorretas em negócios mantidos ainda na API antiga do Zoom IQ.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteIQDealActivities(ctx context.Context, in DeleteIQDealActivitiesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.ID` | `string` | Sim | Identificador único do recurso alvo na conta Zoom. |
| `in.ActivityIDs` | `string` | Não | Lista de identificadores de atividades separados por vírgula a serem removidos do negócio. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorno confirmando a remoção das atividades informadas no Zoom IQ e log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.DeleteIQDealActivities(ctx, zoom.DeleteIQDealActivitiesParams{
	ID:          "deal_iq_01",
	ActivityIDs: "act_01,act_02",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteMeeting

Cancela ou exclui permanentemente uma reunião agendada ou uma ocorrência específica de série recorrente, podendo notificar anfitriões e inscritos por e-mail sobre o cancelamento.

**Quando usar:** Quando um cliente desmarca um atendimento pelo seu sistema e a sala correspondente no Zoom precisa ser removida imediatamente da agenda.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteMeeting(ctx context.Context, in DeleteMeetingParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.MeetingID` | `string` | Sim | Identificador numérico da reunião ou UUID de uma instância específica. |
| `in.OccurrenceID` | `string` | Não | Identificador de uma ocorrência específica dentro de uma série recorrente. |
| `in.ScheduleForReminder` | `*bool` | Não | Define se o anfitrião e os coanfitriões recebem aviso sobre o cancelamento da reunião. |
| `in.CancelMeetingReminder` | `*bool` | Não | Indica se os inscritos devem receber e-mail avisando sobre o cancelamento da reunião. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação do cancelamento ou exclusão da reunião no Zoom e log de execução no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
avisar := true
res, _, err := client.DeleteMeeting(ctx, zoom.DeleteMeetingParams{
	MeetingID:             "81234567890",
	CancelMeetingReminder: &avisar,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteMeetingRecordings

Move todas as gravações em nuvem de uma reunião para a lixeira ou apaga todo o conjunto permanentemente quando a ação de exclusão definitiva é escolhida.

**Quando usar:** Para liberar cota de armazenamento em nuvem descartando todas as mídias de uma reunião após arquivá-las em repositório próprio.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteMeetingRecordings(ctx context.Context, in DeleteMeetingRecordingsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.Action` | `string` | Não | Modo de remoção de todas as gravações da reunião: 'trash' envia para a lixeira e 'delete' apaga definitivamente. |
| `in.MeetingID` | `string` | Sim | Identificador numérico da reunião ou UUID de uma instância específica. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da remoção das gravações da reunião no Zoom junto ao identificador de log.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.DeleteMeetingRecordings(ctx, zoom.DeleteMeetingRecordingsParams{
	MeetingID: "81234567890",
	Action:    "trash",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteProject

Exclui permanentemente um projeto de quadros brancos da conta Zoom sem possibilidade de reversão automática.

**Quando usar:** Ao encerrar ciclos de trabalho ou remover pastas de projetos de quadros brancos criados para testes temporários.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteProject(ctx context.Context, in DeleteProjectParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.ProjectID` | `string` | Sim | Identificador único do projeto de quadros brancos alvo da operação. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Resposta de confirmação da exclusão do projeto no Zoom e log da chamada no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.DeleteProject(ctx, zoom.DeleteProjectParams{
	ProjectID: "proj_exemplo_01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteProjectCollaborator

Revoga imediatamente a permissão de um colaborador específico em um projeto de quadros brancos.

**Quando usar:** Durante o desligamento de um membro ou troca de equipe, retirando o acesso dele aos quadros agrupados no projeto.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteProjectCollaborator(ctx context.Context, in DeleteProjectCollaboratorParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.ProjectID` | `string` | Sim | Identificador único do projeto de quadros brancos alvo da operação. |
| `in.CollaboratorID` | `string` | Sim | Identificador do colaborador cujo acesso será revogado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da remoção do colaborador do projeto e identificador de log no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.DeleteProjectCollaborator(ctx, zoom.DeleteProjectCollaboratorParams{
	ProjectID:      "proj_exemplo_01",
	CollaboratorID: "colab_exemplo_01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteRecordingFile

Envia um único arquivo de gravação para a lixeira ou o elimina permanentemente da nuvem do Zoom sem remover os demais arquivos da mesma reunião.

**Quando usar:** Quando você deseja apagar apenas um vídeo duplicado ou uma faixa específica mantendo a transcrição e os outros arquivos intactos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteRecordingFile(ctx context.Context, in DeleteRecordingFileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.Action` | `string` | Não | Modo de remoção do arquivo selecionado: 'trash' envia para a lixeira e 'delete' apaga definitivamente. |
| `in.MeetingID` | `string` | Sim | Identificador numérico da reunião ou UUID de uma instância específica. |
| `in.RecordingID` | `string` | Sim | Identificador único do arquivo de gravação específico alvo da exclusão. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação de remoção do arquivo selecionado e log da execução no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.DeleteRecordingFile(ctx, zoom.DeleteRecordingFileParams{
	MeetingID:   "81234567890",
	RecordingID: "rec_exemplo_01",
	Action:      "trash",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteRecordings

Move gravações em nuvem para a lixeira por padrão ou apaga os arquivos de forma definitiva quando a exclusão permanente e a confirmação explícita são ativadas juntas. Se um arquivo específico não for indicado, remove todas as gravações da reunião.

**Quando usar:** Em rotinas de limpeza de armazenamento em nuvem ou atendimento a pedidos de exclusão de gravações antigas com trava de segurança contra deleção acidental.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteRecordings(ctx context.Context, req DeleteRecordingsRequest) (DeleteRecordingsResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `req.MeetingID` | `string` | Sim | Identificador numérico da reunião ou UUID da instância cujas gravações serão removidas. |
| `req.RecordingID` | `string` | Não | Identificador opcional de um único arquivo; quando vazio, todas as gravações da reunião são afetadas. |
| `req.Permanent` | `bool` | Não | Quando verdadeiro, solicita remoção definitiva em vez de enviar para a lixeira. |
| `req.ConfirmPermanentDelete` | `bool` | Não | Confirmação obrigatória em conjunto com Permanent para autorizar a exclusão irreversível. |

**Retorno:** `(DeleteRecordingsResult, error)`. Confirmação da ação enviada ao Zoom (lixeira ou exclusão definitiva), identificadores normalizados e log da execução.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MeetingID` | `string` | Identificador normalizado da reunião enviada ao Zoom. |
| `RecordingID` | `string` | Identificador do arquivo específico removido, vazio quando toda a gravação da reunião foi alvo. |
| `Action` | `string` | Operação efetivamente enviada ao Zoom: envio para a lixeira ou remoção definitiva. |
| `LogID` | `string` | Identificador do log da execução no Composio. |
| `Raw` | `json.RawMessage` | Resposta JSON original retornada pela API do Zoom. |

**Erros para tratar:**

- `ErrConfirmationRequired`: A exclusão definitiva foi pedida sem confirmar explicitamente. Ative a confirmação apenas quando quiser apagar sem recuperação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
remocao, err := client.DeleteRecordings(ctx, zoom.DeleteRecordingsRequest{
	MeetingID:   "81234567890",
	RecordingID: "rec_exemplo_01",
	Permanent:   false,
})
if err != nil {
	return err
}
fmt.Println(remocao.Action, remocao.LogID)
```

### Client.DeleteWhiteboard

Exclui permanentemente um quadro branco do Zoom; após concluída, a remoção não pode ser desfeita pela integração.

**Quando usar:** Para eliminar quadros descartáveis gerados em dinâmicas temporárias ou cumprir solicitações de descarte de conteúdo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteWhiteboard(ctx context.Context, in DeleteWhiteboardParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.WhiteboardID` | `string` | Sim | Identificador único do quadro branco alvo da ação. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação de exclusão do quadro branco no Zoom e registro de log no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.DeleteWhiteboard(ctx, zoom.DeleteWhiteboardParams{
	WhiteboardID: "wb_exemplo_01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteWhiteboardCollaborator

Retira o acesso de um colaborador em um quadro branco específico, removendo suas permissões de visualização e edição.

**Quando usar:** Quando um convidado externo conclui sua participação em um quadro colaborativo e não deve mais acessar o material.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteWhiteboardCollaborator(ctx context.Context, in DeleteWhiteboardCollaboratorParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.WhiteboardID` | `string` | Sim | Identificador único do quadro branco alvo da ação. |
| `in.CollaboratorID` | `string` | Sim | Identificador do colaborador cujo acesso será revogado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Resposta confirmando a revogação de acesso no quadro branco e log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.DeleteWhiteboardCollaborator(ctx, zoom.DeleteWhiteboardCollaboratorParams{
	WhiteboardID:   "wb_exemplo_01",
	CollaboratorID: "colab_exemplo_01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteZRACRMSettings

Apaga definitivamente a configuração de integração de CRM ativa no Zoom Revenue Accelerator, interrompendo o vínculo configurado na conta.

**Quando usar:** Antes de substituir o CRM conectado à empresa ou desativar permanentemente a sincronização de receita no Zoom.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteZRACRMSettings(ctx context.Context, in DeleteZRACRMSettingsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in` | `DeleteZRACRMSettingsParams` | Sim | Estrutura vazia exigida pela assinatura do método, sem campos configuráveis. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação de remoção das configurações de CRM no Zoom Revenue Accelerator e log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
var params zoom.DeleteZRACRMSettingsParams
res, _, err := client.DeleteZRACRMSettings(ctx, params)
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteZRAConversation

Apaga de maneira irreversível uma conversa do Zoom Revenue Accelerator, incluindo sua análise associada na plataforma.

**Quando usar:** Para excluir ligações gravadas por engano ou atender a solicitações formais de exclusão de gravações comerciais.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteZRAConversation(ctx context.Context, in DeleteZRAConversationParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.ID` | `string` | Sim | Identificador único do recurso alvo na conta Zoom. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação de exclusão da conversa no Zoom Revenue Accelerator e identificador de log.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.DeleteZRAConversation(ctx, zoom.DeleteZRAConversationParams{
	ID: "conv_zra_01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteZRAConversationComment

Exclui permanentemente um comentário específico dentro de uma conversa do Zoom Revenue Accelerator.

**Quando usar:** Para remover anotações equivocadas ou informações sensíveis publicadas por engano em uma revisão de chamada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteZRAConversationComment(ctx context.Context, in DeleteZRAConversationCommentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.CommentID` | `string` | Sim | Identificador único do comentário dentro da conversa. |
| `in.ConversationID` | `string` | Sim | Identificador único da conversa registrada na plataforma de análise. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da exclusão do comentário no Zoom Revenue Accelerator e log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.DeleteZRAConversationComment(ctx, zoom.DeleteZRAConversationCommentParams{
	ConversationID: "conv_zra_01",
	CommentID:      "cmt_zra_01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteZRADealActivities

Remove permanentemente as atividades indicadas de um negócio no Zoom Revenue Accelerator.

**Quando usar:** Ao reconciliar histórico de vendas e descartar atividades duplicadas importadas para uma oportunidade.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteZRADealActivities(ctx context.Context, in DeleteZRADealActivitiesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.ID` | `string` | Sim | Identificador único do recurso alvo na conta Zoom. |
| `in.ActivityIDs` | `string` | Sim | Lista de identificadores de atividades separados por vírgula a serem removidos do negócio. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação de exclusão das atividades do negócio no Zoom Revenue Accelerator e log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.DeleteZRADealActivities(ctx, zoom.DeleteZRADealActivitiesParams{
	ID:          "deal_zra_01",
	ActivityIDs: "act_01,act_02",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DownloadImportedWhiteboardFile

Baixa um arquivo previamente importado dentro de um quadro branco identificado pelo par de IDs do quadro e do arquivo.

**Quando usar:** Para recuperar o documento original que originou um quadro branco e gerar backup local ou auditoria de anexos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DownloadImportedWhiteboardFile(ctx context.Context, in DownloadImportedWhiteboardFileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo já enviado para download ou importação. |
| `in.WhiteboardID` | `string` | Sim | Identificador único do quadro branco alvo da ação. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Referência ou conteúdo do arquivo importado devolvido pelo Composio junto com o log da execução.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.DownloadImportedWhiteboardFile(ctx, zoom.DownloadImportedWhiteboardFileParams{
	WhiteboardID: "wb_exemplo_01",
	FileID:       "file_exemplo_01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DownloadRecordingFile

Realiza o download de um arquivo de gravação ou transcrição usando a URL HTTPS de download devolvida pela listagem de gravações do Zoom.

**Quando usar:** Em pipelines que transferem gravações em nuvem do Zoom para um bucket próprio de armazenamento ou para processamento de áudio.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DownloadRecordingFile(ctx context.Context, in DownloadRecordingFileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.FileName` | `string` | Não | Nome sugerido para o arquivo retornado no download. |
| `in.DownloadURL` | `string` | Sim | Endereço HTTPS de download da gravação ou transcrição fornecido pelo Zoom. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Dados ou referência do arquivo baixado retornados pela ferramenta do Composio e o log da chamada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.DownloadRecordingFile(ctx, zoom.DownloadRecordingFileParams{
	DownloadURL: "https://example.com/zoom/rec/download/arquivo-01",
	FileName:    "aula-01.mp4",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DownloadWhiteboardExport

Baixa o pacote finalizado de uma exportação de quadros brancos a partir do identificador da tarefa assíncrona concluída.

**Quando usar:** Logo depois de confirmar que o status da exportação de quadros brancos chegou à conclusão e o arquivo está pronto para coleta.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DownloadWhiteboardExport(ctx context.Context, in DownloadWhiteboardExportParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.TaskID` | `string` | Sim | Identificador único da tarefa ou do processo de exportação consultado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Arquivo exportado ou link retornado pelo Composio para a tarefa concluída e o identificador de log.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.DownloadWhiteboardExport(ctx, zoom.DownloadWhiteboardExportParams{
	TaskID: "task_export_01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DownloadWhiteboardSessionActivity

Baixa o arquivo compactado com o registro detalhado de atividades ocorridas em uma sessão de quadro branco.

**Quando usar:** Para arquivar logs de colaboração de quadros brancos em rotinas de conformidade ou auditoria interna.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DownloadWhiteboardSessionActivity(ctx context.Context, in DownloadWhiteboardSessionActivityParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.Path` | `string` | Sim | Caminho do arquivo compactado de atividades da sessão de quadro branco. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Conteúdo ou referência do arquivo de atividades da sessão junto com o log no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.DownloadWhiteboardSessionActivity(ctx, zoom.DownloadWhiteboardSessionActivityParams{
	Path: "/archives/2026/06/sessao-01.zip",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetDailyUsageReport

Consulta o relatório diário de uso da conta Zoom para um mês e ano determinados, podendo restringir os números a um grupo específico.

**Quando usar:** Para acompanhar volume diário de reuniões, minutos consumidos e adesão de usuários em painéis gerenciais mensais.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetDailyUsageReport(ctx context.Context, in GetDailyUsageReportParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.Year` | `*int64` | Não | Ano com quatro dígitos referente ao relatório diário de uso. |
| `in.Month` | `*int64` | Não | Número do mês de referência do relatório, de 1 a 12. |
| `in.GroupID` | `string` | Não | Identificador do grupo da conta usado para restringir os resultados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Totais diários de reuniões, participantes e minutos retornados pelo Zoom junto com o log da requisição.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
ano := int64(2026)
mes := int64(6)
res, _, err := client.GetDailyUsageReport(ctx, zoom.GetDailyUsageReportParams{
	Year:  &ano,
	Month: &mes,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetIQConversationComments

Busca os comentários registrados em uma conversa pelo endpoint legado do Zoom IQ com paginação por cursor. Em projetos novos, prefira a consulta equivalente do Zoom Revenue Accelerator.

**Quando usar:** Para ler anotações históricas ainda armazenadas em integrações antigas do Zoom IQ.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetIQConversationComments(ctx context.Context, in GetIQConversationCommentsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.PageSize` | `*int64` | Não | Quantidade de registros retornados em cada página da consulta. |
| `in.ConversationID` | `string` | Sim | Identificador único da conversa registrada na plataforma de análise. |
| `in.NextPageToken` | `string` | Não | Token de continuação recebido na página anterior para carregar o próximo lote de resultados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página de comentários da conversa no Zoom IQ, próximo cursor quando houver e log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
limite := int64(30)
res, _, err := client.GetIQConversationComments(ctx, zoom.GetIQConversationCommentsParams{
	ConversationID: "conv_iq_01",
	PageSize:       &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetIQConversationContentAnalysis

Recupera a análise de conteúdo produzida pelo Zoom IQ para uma conversa, trazendo tópicos, palavras-chave e indicadores detectados na gravação.

**Quando usar:** Ao extrair temas recorrentes e sinais de objeção de chamadas de vendas analisadas no Zoom IQ.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetIQConversationContentAnalysis(ctx context.Context, in GetIQConversationContentAnalysisParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.ID` | `string` | Sim | Identificador único do recurso alvo na conta Zoom. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Relatório de análise de conteúdo da conversa no Zoom IQ e log de execução no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.GetIQConversationContentAnalysis(ctx, zoom.GetIQConversationContentAnalysisParams{
	ID: "conv_iq_01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetIQConversationInteractions

Obtém as métricas de interação de uma conversa no fluxo legado do Zoom IQ, como ritmo de fala e trocas entre participantes. Prefira o método do Zoom Revenue Accelerator em integrações novas.

**Quando usar:** Para manter painéis existentes de coaching comercial que ainda consomem o histórico pelo Zoom IQ.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetIQConversationInteractions(ctx context.Context, in GetIQConversationInteractionsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.ID` | `string` | Sim | Identificador único do recurso alvo na conta Zoom. |
| `in.PageSize` | `*int64` | Não | Quantidade de registros retornados em cada página da consulta. |
| `in.NextPageToken` | `string` | Não | Token de continuação recebido na página anterior para carregar o próximo lote de resultados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página com eventos e métricas de interação da conversa no Zoom IQ e log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
limite := int64(25)
res, _, err := client.GetIQConversationInteractions(ctx, zoom.GetIQConversationInteractionsParams{
	ID:       "conv_iq_01",
	PageSize: &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetIQConversationScorecards

Consulta os cartões de avaliação preenchidos para uma conversa pela interface legada do Zoom IQ. Para novas integrações, utilize a consulta do Zoom Revenue Accelerator.

**Quando usar:** Na leitura de notas e avaliações históricas de vendedores ainda ligadas à API antiga do Zoom IQ.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetIQConversationScorecards(ctx context.Context, in GetIQConversationScorecardsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.ID` | `string` | Sim | Identificador único do recurso alvo na conta Zoom. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Cartões de avaliação vinculados à conversa no Zoom IQ e identificador de log no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.GetIQConversationScorecards(ctx, zoom.GetIQConversationScorecardsParams{
	ID: "conv_iq_01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetIQDeal

Busca os detalhes cadastrados para um negócio específico registrado no Zoom IQ.

**Quando usar:** Para inspecionar estágio, valor e associações de uma oportunidade acompanhada no Zoom IQ.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetIQDeal(ctx context.Context, in GetIQDealParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.ID` | `string` | Sim | Identificador único do recurso alvo na conta Zoom. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Metadados completos do negócio no Zoom IQ e identificador de log da chamada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.GetIQDeal(ctx, zoom.GetIQDealParams{
	ID: "deal_iq_01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetIQDealActivities

Lista de forma paginada as atividades relacionadas a um negócio pelo fluxo legado do Zoom IQ. Prefira a consulta do Zoom Revenue Accelerator para novas integrações.

**Quando usar:** Ao reconciliar linha do tempo de ligações e interações em negócios legados do Zoom IQ.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetIQDealActivities(ctx context.Context, in GetIQDealActivitiesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.ID` | `string` | Sim | Identificador único do recurso alvo na conta Zoom. |
| `in.PageSize` | `*int64` | Não | Quantidade de registros retornados em cada página da consulta. |
| `in.NextPageToken` | `string` | Não | Token de continuação recebido na página anterior para carregar o próximo lote de resultados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página de atividades associadas ao negócio no Zoom IQ e log de execução no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
limite := int64(20)
res, _, err := client.GetIQDealActivities(ctx, zoom.GetIQDealActivitiesParams{
	ID:       "deal_iq_01",
	PageSize: &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetIQUserConversationPlaylists

Recupera as playlists de conversas pertencentes a um usuário pelo fluxo legado do Zoom IQ. Novas integrações devem preferir o método do Zoom Revenue Accelerator.

**Quando usar:** Para acessar coletâneas de chamadas de treinamento mantidas por gestores no ambiente antigo do Zoom IQ.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetIQUserConversationPlaylists(ctx context.Context, in GetIQUserConversationPlaylistsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.ID` | `string` | Sim | Identificador único do recurso alvo na conta Zoom. |
| `in.PageSize` | `*int64` | Não | Quantidade de registros retornados em cada página da consulta. |
| `in.NextPageToken` | `string` | Não | Token de continuação recebido na página anterior para carregar o próximo lote de resultados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página de playlists de conversas do usuário no Zoom IQ e identificador de log.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
limite := int64(20)
res, _, err := client.GetIQUserConversationPlaylists(ctx, zoom.GetIQUserConversationPlaylistsParams{
	ID:       "me",
	PageSize: &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetMarketplaceUserApps

Lista os aplicativos do Zoom Marketplace instalados na conta de um usuário específico com suporte a paginação.

**Quando usar:** Em auditorias de segurança para verificar quais integrações de terceiros cada colaborador autorizou no Zoom.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetMarketplaceUserApps(ctx context.Context, in GetMarketplaceUserAppsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.ID` | `string` | Sim | Identificador do usuário cujos aplicativos instalados serão listados. |
| `in.PageSize` | `*int64` | Não | Quantidade de registros retornados em cada página da consulta. |
| `in.NextPageToken` | `string` | Não | Token de continuação recebido na página anterior para carregar o próximo lote de resultados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página com os aplicativos instalados pelo usuário no Marketplace e log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
limite := int64(30)
res, _, err := client.GetMarketplaceUserApps(ctx, zoom.GetMarketplaceUserAppsParams{
	ID:       "me",
	PageSize: &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetMarketplaceUserEntitlements

Consulta as licenças e direitos de uso de aplicativos do Zoom Marketplace atribuídos a um usuário.

**Quando usar:** Para conferir se um usuário possui licença ativa de um aplicativo pago ou extensão corporativa antes de liberar um fluxo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetMarketplaceUserEntitlements(ctx context.Context, in GetMarketplaceUserEntitlementsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.ID` | `string` | Sim | Identificador do usuário cujas licenças e permissões no Marketplace serão consultadas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Conjunto de permissões e direitos do usuário no Zoom Marketplace acompanhado do log no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.GetMarketplaceUserEntitlements(ctx, zoom.GetMarketplaceUserEntitlementsParams{
	ID: "me",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetMeeting

Retorna a configuração completa de uma reunião do Zoom, incluindo link de entrada, horário, recorrência e ocorrências anteriores quando solicitadas.

**Quando usar:** Para exibir os detalhes atualizados de uma sala na tela do cliente ou conferir configurações antes de aplicar uma edição.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetMeeting(ctx context.Context, in GetMeetingParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.MeetingID` | `string` | Sim | Identificador numérico da reunião ou UUID de uma instância específica. |
| `in.OccurrenceID` | `string` | Não | Identificador de uma ocorrência específica dentro de uma série recorrente. |
| `in.ShowPreviousOccurrences` | `*bool` | Não | Quando verdadeiro, retorna também os detalhes das ocorrências anteriores da série recorrente. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Objeto JSON completo da reunião devolvido pelo Zoom junto ao identificador de log no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
anteriores := false
res, _, err := client.GetMeeting(ctx, zoom.GetMeetingParams{
	MeetingID:               "81234567890",
	ShowPreviousOccurrences: &anteriores,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetMeetingRecordings

Consulta diretamente a ferramenta bruta de gravações em nuvem de uma reunião, permitindo pedir o token temporário de download e definir seu tempo de validade.

**Quando usar:** Quando você precisa ler o retorno JSON integral da API de gravações sem o tratamento estruturado do auxiliar de alto nível.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetMeetingRecordings(ctx context.Context, in GetMeetingRecordingsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.Ttl` | `*int64` | Não | Tempo de vida em segundos para o token de acesso de download retornado. |
| `in.MeetingID` | `string` | Sim | Identificador numérico da reunião ou UUID de uma instância específica. |
| `in.IncludeFields` | `string` | Não | Campos complementares solicitados no retorno, como token de download ou atributos personalizados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Carga bruta de gravações em nuvem devolvida pelo Zoom e o identificador de log no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
ttl := int64(1800)
res, _, err := client.GetMeetingRecordings(ctx, zoom.GetMeetingRecordingsParams{
	MeetingID:     "81234567890",
	IncludeFields: "download_access_token",
	Ttl:           &ttl,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetMeetingSummary

Busca diretamente o resumo bruto produzido pelo Zoom AI Companion para o UUID de uma instância encerrada de reunião.

**Quando usar:** Quando você já possui o UUID exato da instância e deseja processar o JSON original do resumo sem resolver instâncias automaticamente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetMeetingSummary(ctx context.Context, in GetMeetingSummaryParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.MeetingID` | `string` | Sim | Identificador numérico da reunião ou UUID de uma instância específica. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Carga JSON original do resumo do AI Companion junto com o identificador de log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.GetMeetingSummary(ctx, zoom.GetMeetingSummaryParams{
	MeetingID: "uuid-instancia-exemplo-01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetMeetingTranscript

Recupera o arquivo ou texto bruto da transcrição de uma reunião gravada em nuvem pela chamada direta à ferramenta do Composio.

**Quando usar:** Ao salvar o arquivo VTT original de uma reunião sem precisar da extração de blocos de fala feita pelo auxiliar.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetMeetingTranscript(ctx context.Context, in GetMeetingTranscriptParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.FileName` | `string` | Não | Nome sugerido para o arquivo retornado no download. |
| `in.MeetingID` | `string` | Sim | Identificador numérico da reunião ou UUID de uma instância específica. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Conteúdo ou referência da transcrição devolvida pelo Zoom e log de execução no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.GetMeetingTranscript(ctx, zoom.GetMeetingTranscriptParams{
	MeetingID: "81234567890",
	FileName:  "transcricao-exemplo.vtt",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetPastMeetingParticipants

Obtém uma página de participantes que compareceram a uma reunião encerrada, com horários de entrada, saída e duração individual.

**Quando usar:** Quando você precisa ler página a página os registros brutos de presença de uma reunião passada sem consolidação automática.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetPastMeetingParticipants(ctx context.Context, in GetPastMeetingParticipantsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.PageSize` | `*int64` | Não | Quantidade de registros retornados em cada página da consulta. |
| `in.MeetingID` | `string` | Sim | Identificador numérico da reunião ou UUID de uma instância específica. |
| `in.NextPageToken` | `string` | Não | Token de continuação recebido na página anterior para carregar o próximo lote de resultados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página bruta de participantes da reunião passada, token da página seguinte quando houver e log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
limite := int64(50)
res, _, err := client.GetPastMeetingParticipants(ctx, zoom.GetPastMeetingParticipantsParams{
	MeetingID: "81234567890",
	PageSize:  &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetProject

Retorna os metadados detalhados de um projeto de quadros brancos identificado pelo seu ID.

**Quando usar:** Para exibir nome, proprietário e propriedades atuais de um projeto antes de adicionar colaboradores ou mover quadros.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetProject(ctx context.Context, in GetProjectParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.ProjectID` | `string` | Sim | Identificador único do projeto de quadros brancos alvo da operação. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Objeto JSON com as informações do projeto de quadros brancos e log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.GetProject(ctx, zoom.GetProjectParams{
	ProjectID: "proj_exemplo_01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetUser

Lê o perfil completo de um usuário da conta Zoom a partir do identificador ou e-mail, com opções de busca por ID único e e-mail criptografado.

**Quando usar:** Para validar licenças, fuso horário e status de conta de um anfitrião antes de agendar reuniões em nome dele.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetUser(ctx context.Context, in GetUserParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.UserID` | `string` | Sim | Identificador de usuário ou endereço de e-mail da conta alvo no Zoom. |
| `in.LoginType` | `*int64` | Não | Código numérico que identifica o provedor de autenticação utilizado pelo usuário. |
| `in.EncryptedEmail` | `*bool` | Não | Quando verdadeiro, solicita o retorno do e-mail do usuário em formato criptografado. |
| `in.SearchByUniqueID` | `*bool` | Não | Quando verdadeiro, procura o usuário pelo identificador único corporativo. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Perfil detalhado do usuário devolvido pelo Zoom e identificador de log no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.GetUser(ctx, zoom.GetUserParams{
	UserID: "ana@example.com",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetUserSettings

Consulta as preferências e políticas aplicadas a um usuário do Zoom, podendo filtrar blocos específicos ou incluir campos personalizados.

**Quando usar:** Antes de automatizar agendamentos para conferir se gravação em nuvem, sala de espera ou recursos de IA estão liberados no perfil do anfitrião.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetUserSettings(ctx context.Context, in GetUserSettingsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.Option` | `string` | Não | Filtro que restringe quais blocos de configurações do usuário são devolvidos. |
| `in.UserID` | `string` | Sim | Identificador de usuário ou endereço de e-mail da conta alvo no Zoom. |
| `in.LoginType` | `*int64` | Não | Código numérico que identifica o provedor de autenticação utilizado pelo usuário. |
| `in.CustomQueryFields` | `string` | Não | Nomes de campos adicionais separados por vírgula para incluir no retorno. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Mapa de configurações ativas do usuário no Zoom junto com o log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.GetUserSettings(ctx, zoom.GetUserSettingsParams{
	UserID: "me",
	Option: "meeting_security",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetWebinar

Recupera a ficha completa de um webinar agendado ou recorrente, incluindo detalhes de uma ocorrência específica ou do histórico anterior.

**Quando usar:** Para sincronizar título, horário e página de inscrição de um webinar com o portal de eventos da empresa.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetWebinar(ctx context.Context, in GetWebinarParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.WebinarID` | `string` | Sim | Identificador numérico ou UUID do webinar alvo da operação. |
| `in.OccurrenceID` | `string` | Não | Identificador de uma ocorrência específica dentro de uma série recorrente. |
| `in.ShowPreviousOccurrences` | `*bool` | Não | Quando verdadeiro, retorna também os detalhes das ocorrências anteriores da série recorrente. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Metadados completos do webinar retornados pelo Zoom e identificador de log no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
anteriores := false
res, _, err := client.GetWebinar(ctx, zoom.GetWebinarParams{
	WebinarID:               "98765432101",
	ShowPreviousOccurrences: &anteriores,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetWhiteboard

Consulta os dados principais de um quadro branco do Zoom, como título, projeto associado, datas e propriedades de compartilhamento.

**Quando usar:** Para inspecionar um quadro específico antes de alterar permissões, aplicar classificação ou iniciar uma exportação.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetWhiteboard(ctx context.Context, in GetWhiteboardParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.WhiteboardID` | `string` | Sim | Identificador único do quadro branco alvo da ação. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Detalhes do quadro branco devolvidos pelo Zoom e log da chamada no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.GetWhiteboard(ctx, zoom.GetWhiteboardParams{
	WhiteboardID: "wb_exemplo_01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetWhiteboardExportStatus

Verifica em que etapa está uma tarefa de exportação de quadros brancos iniciada anteriormente.

**Quando usar:** Em rotinas de verificação periódica para saber o momento exato em que o arquivo exportado fica pronto para download.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetWhiteboardExportStatus(ctx context.Context, in GetWhiteboardExportStatusParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.TaskID` | `string` | Sim | Identificador único da tarefa ou do processo de exportação consultado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Situação atual da tarefa de exportação de quadros brancos e log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.GetWhiteboardExportStatus(ctx, zoom.GetWhiteboardExportStatusParams{
	TaskID: "task_export_01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetWhiteboardSession

Retorna os dados e eventos de uma sessão específica de colaboração em quadro branco com paginação por cursor.

**Quando usar:** Para auditar quem participou de uma sessão de quadro branco e revisar os registros de atividade vinculados.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetWhiteboardSession(ctx context.Context, in GetWhiteboardSessionParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.PageSize` | `*int64` | Não | Quantidade de registros retornados em cada página da consulta. |
| `in.SessionID` | `string` | Sim | Identificador único da sessão colaborativa de quadro branco. |
| `in.NextPageToken` | `string` | Não | Token de continuação recebido na página anterior para carregar o próximo lote de resultados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página de dados da sessão de quadro branco e identificador de log no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
limite := int64(25)
res, _, err := client.GetWhiteboardSession(ctx, zoom.GetWhiteboardSessionParams{
	SessionID: "sess_wb_01",
	PageSize:  &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetZRAConversationComments

Lista de forma paginada todos os comentários publicados em uma conversa do Zoom Revenue Accelerator.

**Quando usar:** Para sincronizar observações de gestores e vendedores registradas em chamadas comerciais com o histórico do CRM.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetZRAConversationComments(ctx context.Context, in GetZRAConversationCommentsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.ID` | `string` | Sim | Identificador único do recurso alvo na conta Zoom. |
| `in.PageSize` | `*int64` | Não | Quantidade de registros retornados em cada página da consulta. |
| `in.NextPageToken` | `string` | Não | Token de continuação recebido na página anterior para carregar o próximo lote de resultados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página de comentários da conversa no Zoom Revenue Accelerator e log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
limite := int64(30)
res, _, err := client.GetZRAConversationComments(ctx, zoom.GetZRAConversationCommentsParams{
	ID:       "conv_zra_01",
	PageSize: &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetZRAConversationInteractions

Consulta os eventos e indicadores de interação registrados durante uma conversa no Zoom Revenue Accelerator.

**Quando usar:** Para medir equilíbrio de tempo de fala, perguntas feitas e engajamento dos clientes em reuniões comerciais.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetZRAConversationInteractions(ctx context.Context, in GetZRAConversationInteractionsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.ID` | `string` | Sim | Identificador único do recurso alvo na conta Zoom. |
| `in.PageSize` | `*int64` | Não | Quantidade de registros retornados em cada página da consulta. |
| `in.NextPageToken` | `string` | Não | Token de continuação recebido na página anterior para carregar o próximo lote de resultados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página com as métricas de interação da conversa no Revenue Accelerator e log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
limite := int64(30)
res, _, err := client.GetZRAConversationInteractions(ctx, zoom.GetZRAConversationInteractionsParams{
	ID:       "conv_zra_01",
	PageSize: &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetZRAConversationScorecards

Obtém os cartões de avaliação associados a uma conversa analisada no Zoom Revenue Accelerator.

**Quando usar:** Para consolidar notas de qualidade de atendimento e aderência ao roteiro comercial em relatórios da equipe.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetZRAConversationScorecards(ctx context.Context, in GetZRAConversationScorecardsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.ID` | `string` | Sim | Identificador único do recurso alvo na conta Zoom. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Lista de cartões de avaliação da conversa no Revenue Accelerator e log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.GetZRAConversationScorecards(ctx, zoom.GetZRAConversationScorecardsParams{
	ID: "conv_zra_01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetZRADealActivities

Recupera de forma paginada as atividades comerciais vinculadas a um negócio no Zoom Revenue Accelerator.

**Quando usar:** Ao montar a linha do tempo completa de ligações, reuniões e marcos que influenciaram uma oportunidade de venda.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetZRADealActivities(ctx context.Context, in GetZRADealActivitiesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.ID` | `string` | Sim | Identificador único do recurso alvo na conta Zoom. |
| `in.PageSize` | `*int64` | Não | Quantidade de registros retornados em cada página da consulta. |
| `in.NextPageToken` | `string` | Não | Token de continuação recebido na página anterior para carregar o próximo lote de resultados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página de atividades do negócio no Zoom Revenue Accelerator e identificador de log.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
limite := int64(25)
res, _, err := client.GetZRADealActivities(ctx, zoom.GetZRADealActivitiesParams{
	ID:       "deal_zra_01",
	PageSize: &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ImportWhiteboard

Converte um arquivo previamente enviado em um novo quadro branco, definindo proprietário, projeto de destino e colaboradores iniciais.

**Quando usar:** Para migrar diagramas ou documentos externos para dentro do Zoom Whiteboards preservando organização por projeto.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ImportWhiteboard(ctx context.Context, in ImportWhiteboardParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.Type` | `int64` | Sim | Categoria ou código que identifica o tipo de reunião, webinar, conversa, arquivo ou indicador. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo já enviado para download ou importação. |
| `in.ProjectID` | `string` | Não | Identificador único do projeto de quadros brancos alvo da operação. |
| `in.OwnerEmail` | `string` | Não | Endereço de e-mail da pessoa definida como proprietária do recurso. |
| `in.Collaborators` | `[]json.RawMessage` | Não | Lista de objetos JSON com e-mails, canais ou usuários e seus respectivos papéis de acesso. |
| `in.WhiteboardName` | `string` | Não | Nome atribuído ao quadro branco criado a partir do arquivo importado. |
| `in.SkipNotifications` | `*bool` | Não | Quando verdadeiro, evita o disparo de e-mails ou alertas ao adicionar colaboradores. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Dados do quadro branco gerado pela importação e identificador de log no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.ImportWhiteboard(ctx, zoom.ImportWhiteboardParams{
	Type:           1,
	FileID:         "file_exemplo_01",
	OwnerEmail:     "ana@example.com",
	WhiteboardName: "Mapa importado",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListAllRecordings

Lista todas as gravações em nuvem de um usuário em um intervalo de datas, com opção de consultar itens ativos ou enviados à lixeira.

**Quando usar:** Para auditar o acervo mensal de gravações de um anfitrião e identificar vídeos prontos para arquivamento ou limpeza.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListAllRecordings(ctx context.Context, in ListAllRecordingsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.Mc` | `string` | Não | Metadados de consulta quando a gravação utiliza conector de reunião local. |
| `in.To` | `string` | Não | Data ou data e hora final do período consultado em UTC. |
| `in.From` | `string` | Não | Data ou data e hora inicial do período consultado em UTC. |
| `in.Trash` | `*bool` | Não | Quando verdadeiro, lista gravações que estão na lixeira em vez das gravações ativas. |
| `in.UserID` | `string` | Sim | Identificador de usuário ou endereço de e-mail da conta alvo no Zoom. |
| `in.PageSize` | `*int64` | Não | Quantidade de registros retornados em cada página da consulta. |
| `in.MeetingID` | `*int64` | Não | Identificador numérico da reunião ou UUID de uma instância específica. |
| `in.TrashType` | `string` | Não | Tipo de gravação em nuvem filtrada ao consultar a lixeira. |
| `in.NextPageToken` | `string` | Não | Token de continuação recebido na página anterior para carregar o próximo lote de resultados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página de reuniões gravadas no período solicitado, cursor seguinte quando houver e log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
limite := int64(30)
lixeira := false
res, _, err := client.ListAllRecordings(ctx, zoom.ListAllRecordingsParams{
	UserID:   "me",
	From:     "2026-06-01",
	To:       "2026-06-30",
	Trash:    &lixeira,
	PageSize: &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListArchivedFiles

Consulta os arquivos arquivados para conformidade na conta Zoom dentro de uma janela de datas e opcionalmente por grupo.

**Quando usar:** Em processos jurídicos ou de compliance que precisam coletar gravações e arquivos retidos automaticamente pela política da organização.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListArchivedFiles(ctx context.Context, in ListArchivedFilesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.To` | `string` | Não | Data ou data e hora final do período consultado em UTC. |
| `in.From` | `string` | Não | Data ou data e hora inicial do período consultado em UTC. |
| `in.GroupID` | `string` | Não | Identificador do grupo da conta usado para restringir os resultados. |
| `in.PageSize` | `*int64` | Não | Quantidade de registros retornados em cada página da consulta. |
| `in.NextPageToken` | `string` | Não | Token de continuação recebido na página anterior para carregar o próximo lote de resultados. |
| `in.QueryDateType` | `string` | Não | Tipo de data considerado ao filtrar arquivos arquivados na consulta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página de arquivos arquivados da conta Zoom e identificador de log no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
limite := int64(30)
res, _, err := client.ListArchivedFiles(ctx, zoom.ListArchivedFilesParams{
	From:     "2026-06-01T00:00:00Z",
	To:       "2026-06-07T23:59:59Z",
	PageSize: &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListDevices

Lista os equipamentos cadastrados na conta Zoom com filtros por tipo, fabricante, modelo, sistema operacional, status e gestão ZDM.

**Quando usar:** Para monitorar salas de conferência, telefones IP e equipamentos corporativos em painéis de TI.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListDevices(ctx context.Context, in ListDevicesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.PageSize` | `*int64` | Não | Quantidade de registros retornados em cada página da consulta. |
| `in.DeviceType` | `*int64` | Não | Código numérico da categoria de hardware para filtrar a listagem. |
| `in.PlatformOs` | `string` | Não | Sistema operacional usado para filtrar os dispositivos cadastrados. |
| `in.SearchText` | `string` | Não | Trecho de nome ou número de série usado para filtrar dispositivos. |
| `in.DeviceModel` | `string` | Não | Modelo do equipamento usado para filtrar os dispositivos cadastrados. |
| `in.DeviceStatus` | `*int64` | Não | Código numérico de situação operacional para filtrar dispositivos. |
| `in.DeviceVendor` | `string` | Não | Fabricante do dispositivo usado como filtro na busca. |
| `in.NextPageToken` | `string` | Não | Token de continuação recebido na página anterior para carregar o próximo lote de resultados. |
| `in.IsEnrolledInZdm` | `*bool` | Não | Filtra dispositivos conforme estejam ou não inscritos no Zoom Device Management. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página com os dispositivos encontrados conforme os filtros informados e log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
limite := int64(25)
res, _, err := client.ListDevices(ctx, zoom.ListDevicesParams{
	SearchText: "Sala",
	PageSize:   &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListIQConversations

Lista de forma paginada as conversas registradas pelo fluxo legado do Zoom IQ. Para novas integrações, prefira a listagem do Zoom Revenue Accelerator.

**Quando usar:** Ao manter rotinas antigas que percorrem o histórico de chamadas diretamente pela API legada do Zoom IQ.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListIQConversations(ctx context.Context, in ListIQConversationsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.PageSize` | `*int64` | Não | Quantidade de registros retornados em cada página da consulta. |
| `in.NextPageToken` | `string` | Não | Token de continuação recebido na página anterior para carregar o próximo lote de resultados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página de conversas do Zoom IQ com cursor de continuação e log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
limite := int64(20)
res, _, err := client.ListIQConversations(ctx, zoom.ListIQConversationsParams{
	PageSize: &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListIQDeals

Retorna uma página de negócios cadastrados no Zoom IQ legado. Recomenda-se adotar a listagem do Zoom Revenue Accelerator em projetos novos.

**Quando usar:** Durante a migração de relatórios comerciais que ainda consultam oportunidades cadastradas no Zoom IQ.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListIQDeals(ctx context.Context, in ListIQDealsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.PageSize` | `*int64` | Não | Quantidade de registros retornados em cada página da consulta. |
| `in.NextPageToken` | `string` | Não | Token de continuação recebido na página anterior para carregar o próximo lote de resultados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página de negócios do Zoom IQ acompanhada do identificador de log no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
limite := int64(20)
res, _, err := client.ListIQDeals(ctx, zoom.ListIQDealsParams{
	PageSize: &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListMarketplaceAppCustomFields

Consulta a relação de campos personalizados configurados para aplicativos do Zoom Marketplace na conta.

**Quando usar:** Para descobrir quais metadados extras estão disponíveis antes de validar ou integrar um aplicativo corporativo no Marketplace.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListMarketplaceAppCustomFields(ctx context.Context, in ListMarketplaceAppCustomFieldsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in` | `ListMarketplaceAppCustomFieldsParams` | Sim | Estrutura vazia exigida pela assinatura do método, sem parâmetros adicionais. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Lista de campos personalizados de aplicativos do Marketplace e log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
var params zoom.ListMarketplaceAppCustomFieldsParams
res, _, err := client.ListMarketplaceAppCustomFields(ctx, params)
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListMeetingNotes

Lista os documentos de anotações associados a uma reunião específica do Zoom.

**Quando usar:** Para reunir atas colaborativas criadas no Zoom Notes junto com a gravação e o resumo da mesma reunião.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListMeetingNotes(ctx context.Context, in ListMeetingNotesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.MeetingID` | `string` | Sim | Identificador numérico da reunião ou UUID de uma instância específica. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Coleção de documentos de anotações vinculados à reunião e log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.ListMeetingNotes(ctx, zoom.ListMeetingNotesParams{
	MeetingID: "81234567890",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListMeetingRegistrants

Lista os inscritos de uma reunião com filtro por situação (pendente, aprovado ou recusado) e por ocorrência em séries recorrentes.

**Quando usar:** Para conferir quem já garantiu vaga em uma aula ou evento restrito e sincronizar a lista de presença esperada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListMeetingRegistrants(ctx context.Context, in ListMeetingRegistrantsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.Status` | `string` | Não | Filtra inscritos da reunião por situação: pending, approved ou denied. |
| `in.PageSize` | `*int64` | Não | Quantidade de registros retornados em cada página da consulta. |
| `in.MeetingID` | `int64` | Sim | Identificador numérico da reunião ou UUID de uma instância específica. |
| `in.OccurrenceID` | `string` | Não | Identificador de uma ocorrência específica dentro de uma série recorrente. |
| `in.NextPageToken` | `string` | Não | Token de continuação recebido na página anterior para carregar o próximo lote de resultados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página de inscritos da reunião filtrada pelo status escolhido e log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
limite := int64(50)
res, _, err := client.ListMeetingRegistrants(ctx, zoom.ListMeetingRegistrantsParams{
	MeetingID: 81234567890,
	Status:    "approved",
	PageSize:  &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListMeetingSummaryTemplates

Obtém os modelos de resumo do Zoom AI Companion disponíveis para o usuário informado.

**Quando usar:** Para apresentar ao time quais formatos padronizados de ata podem ser aplicados aos resumos automáticos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListMeetingSummaryTemplates(ctx context.Context, in ListMeetingSummaryTemplatesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.UserID` | `string` | Sim | Identificador de usuário ou endereço de e-mail da conta alvo no Zoom. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Lista de modelos de resumo configurados para o usuário e identificador de log no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.ListMeetingSummaryTemplates(ctx, zoom.ListMeetingSummaryTemplatesParams{
	UserID: "me",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListMeetings

Consulta diretamente uma página de reuniões de um usuário filtrando por categoria (agendadas, ao vivo, futuras ou anteriores) e por intervalo de datas.

**Quando usar:** Quando você prefere controlar manualmente o cursor de paginação ou ler o JSON bruto da listagem de reuniões.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListMeetings(ctx context.Context, in ListMeetingsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.To` | `string` | Não | Data ou data e hora final do período consultado em UTC. |
| `in.From` | `string` | Não | Data ou data e hora inicial do período consultado em UTC. |
| `in.Type` | `string` | Não | Categoria ou código que identifica o tipo de reunião, webinar, conversa, arquivo ou indicador. |
| `in.UserID` | `string` | Sim | Identificador de usuário ou endereço de e-mail da conta alvo no Zoom. |
| `in.Timezone` | `string` | Não | Fuso horário IANA aplicado na interpretação de datas e horários da requisição. |
| `in.PageSize` | `*int64` | Não | Quantidade de registros retornados em cada página da consulta. |
| `in.PageNumber` | `*int64` | Não | Número da página solicitada em listagens legadas por índice numérico. |
| `in.NextPageToken` | `string` | Não | Token de continuação recebido na página anterior para carregar o próximo lote de resultados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página bruta de reuniões devolvida pelo Zoom, cursor da página seguinte e log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
limite := int64(30)
res, _, err := client.ListMeetings(ctx, zoom.ListMeetingsParams{
	UserID:   "me",
	Type:     "upcoming",
	PageSize: &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListPastMeetingInstances

Lista todas as instâncias já encerradas de uma reunião numérica, devolvendo o UUID e o horário de início de cada realização.

**Quando usar:** Para escolher qual edição específica de uma reunião recorrente terá sua presença, gravação ou resumo consultado.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPastMeetingInstances(ctx context.Context, in ListPastMeetingInstancesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.MeetingID` | `string` | Sim | Identificador numérico da reunião ou UUID de uma instância específica. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Relação de instâncias passadas da reunião com seus UUIDs e identificador de log no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.ListPastMeetingInstances(ctx, zoom.ListPastMeetingInstancesParams{
	MeetingID: "81234567890",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListProjectCollaborators

Retorna de forma paginada as pessoas e canais com permissão de acesso em um projeto de quadros brancos.

**Quando usar:** Para revisar quem tem permissão de edição ou visualização em um projeto antes de fazer ajustes de governança.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListProjectCollaborators(ctx context.Context, in ListProjectCollaboratorsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.PageSize` | `*int64` | Não | Quantidade de registros retornados em cada página da consulta. |
| `in.ProjectID` | `string` | Sim | Identificador único do projeto de quadros brancos alvo da operação. |
| `in.NextPageToken` | `string` | Não | Token de continuação recebido na página anterior para carregar o próximo lote de resultados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página com os colaboradores vinculados ao projeto e o log da chamada no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
limite := int64(30)
res, _, err := client.ListProjectCollaborators(ctx, zoom.ListProjectCollaboratorsParams{
	ProjectID: "proj_exemplo_01",
	PageSize:  &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListProjects

Lista os projetos de quadros brancos pertencentes a um usuário com suporte a pesquisa por nome e paginação.

**Quando usar:** Para montar seletores de projetos ou localizar o identificador de uma pasta antes de organizar novos quadros brancos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListProjects(ctx context.Context, in ListProjectsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.UserID` | `string` | Não | Identificador de usuário ou endereço de e-mail da conta alvo no Zoom. |
| `in.PageSize` | `*int64` | Não | Quantidade de registros retornados em cada página da consulta. |
| `in.SearchKey` | `string` | Não | Termo textual usado para pesquisar por nome, título, descrição ou e-mail. |
| `in.NextPageToken` | `string` | Não | Token de continuação recebido na página anterior para carregar o próximo lote de resultados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página de projetos de quadros brancos encontrados e identificador de log no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
limite := int64(25)
res, _, err := client.ListProjects(ctx, zoom.ListProjectsParams{
	UserID:    "ana@example.com",
	SearchKey: "Produto",
	PageSize:  &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListRecordingRegistrants

Lista as pessoas cadastradas para assistir a uma gravação em nuvem filtrando pelo status da inscrição.

**Quando usar:** Para mensurar quantos leads solicitaram acesso ao replay de um evento gravado no Zoom.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListRecordingRegistrants(ctx context.Context, in ListRecordingRegistrantsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.Status` | `string` | Não | Filtra inscritos da gravação por situação: pending, approved ou denied. |
| `in.PageSize` | `*int64` | Não | Quantidade de registros retornados em cada página da consulta. |
| `in.MeetingID` | `int64` | Sim | Identificador numérico da reunião ou UUID de uma instância específica. |
| `in.NextPageToken` | `string` | Não | Token de continuação recebido na página anterior para carregar o próximo lote de resultados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página de inscritos da gravação em nuvem acompanhada do log de execução no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
limite := int64(50)
res, _, err := client.ListRecordingRegistrants(ctx, zoom.ListRecordingRegistrantsParams{
	MeetingID: 81234567890,
	Status:    "approved",
	PageSize:  &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListTasks

Consulta tarefas na conta Zoom com filtros combinados de responsável, status, prazo, busca textual, origem, favoritos e ordenação.

**Quando usar:** Para integrar pendências criadas em reuniões do Zoom ao painel interno de tarefas da equipe.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListTasks(ctx context.Context, in ListTasksParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.Status` | `string` | Não | Situação atual aplicada como filtro ou novo estado atribuído ao registro. |
| `in.Unread` | `*bool` | Não | Quando verdadeiro, restringe a listagem às tarefas ainda não lidas pelo usuário. |
| `in.SortBy` | `string` | Não | Campo utilizado como referência para ordenar as tarefas retornadas. |
| `in.Starred` | `*bool` | Não | Indica ou filtra tarefas marcadas com estrela pelo usuário atual. |
| `in.SortAsc` | `*bool` | Não | Define se a ordenação dos resultados ocorre em ordem crescente. |
| `in.PageSize` | `*int64` | Não | Quantidade de registros retornados em cada página da consulta. |
| `in.SearchKey` | `string` | Não | Termo textual usado para pesquisar por nome, título, descrição ou e-mail. |
| `in.SourceType` | `string` | Não | Filtra tarefas pela ferramenta ou canal que deu origem ao registro. |
| `in.DueDateEnd` | `string` | Não | Data limite final inclusiva para filtrar tarefas no formato AAAA-MM-DD. |
| `in.AssigneeEmail` | `string` | Não | E-mail do responsável usado para restringir a listagem de tarefas. |
| `in.DueDateStart` | `string` | Não | Data limite inicial inclusiva para filtrar tarefas no formato AAAA-MM-DD. |
| `in.NextPageToken` | `string` | Não | Token de continuação recebido na página anterior para carregar o próximo lote de resultados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página de tarefas correspondentes aos filtros aplicados e log da requisição no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
limite := int64(25)
naoLidas := true
res, _, err := client.ListTasks(ctx, zoom.ListTasksParams{
	AssigneeEmail: "ana@example.com",
	Unread:        &naoLidas,
	PageSize:      &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListUserCollaborationDevices

Lista os dispositivos de colaboração associados a um usuário específico da conta Zoom.

**Quando usar:** Para conferir quais equipamentos pessoais de sala ou mesa estão vinculados ao perfil de um colaborador.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListUserCollaborationDevices(ctx context.Context, in ListUserCollaborationDevicesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.UserID` | `string` | Sim | Identificador de usuário ou endereço de e-mail da conta alvo no Zoom. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Lista de dispositivos de colaboração do usuário devolvida pelo Zoom e log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.ListUserCollaborationDevices(ctx, zoom.ListUserCollaborationDevicesParams{
	UserID: "me",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListUsers

Lista os usuários cadastrados na conta Zoom permitindo filtrar por status cadastral, papel de permissão e tipo de licença.

**Quando usar:** Para sincronizar o diretório interno de colaboradores com as licenças ativas e pendentes da conta Zoom.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListUsers(ctx context.Context, in ListUsersParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.Status` | `string` | Não | Filtra usuários da conta pelo estado cadastral: active, inactive ou pending. |
| `in.License` | `string` | Não | Filtro por licença atribuída ao usuário, como Workforce ou Compliance Management. |
| `in.RoleID` | `string` | Não | Identificador do perfil de permissão usado para filtrar usuários. |
| `in.PageSize` | `*int64` | Não | Quantidade de registros retornados em cada página da consulta. |
| `in.PageNumber` | `string` | Não | Número da página solicitada em listagens legadas por índice numérico. |
| `in.IncludeFields` | `string` | Não | Campos complementares solicitados no retorno, como token de download ou atributos personalizados. |
| `in.NextPageToken` | `string` | Não | Token de continuação recebido na página anterior para carregar o próximo lote de resultados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página de usuários da conta Zoom com seus perfis resumidos e identificador de log no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
limite := int64(50)
res, _, err := client.ListUsers(ctx, zoom.ListUsersParams{
	Status:   "active",
	PageSize: &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListWebinarParticipants

Retorna de forma paginada as pessoas que efetivamente assistiram a um webinar encerrado.

**Quando usar:** Para cruzar a lista de inscritos com a audiência real do webinar e disparar fluxos pós-evento segmentados.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListWebinarParticipants(ctx context.Context, in ListWebinarParticipantsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.PageSize` | `*int64` | Não | Quantidade de registros retornados em cada página da consulta. |
| `in.WebinarID` | `string` | Sim | Identificador numérico ou UUID do webinar alvo da operação. |
| `in.NextPageToken` | `string` | Não | Token de continuação recebido na página anterior para carregar o próximo lote de resultados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página de participantes do webinar com horários de permanência e log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
limite := int64(50)
res, _, err := client.ListWebinarParticipants(ctx, zoom.ListWebinarParticipantsParams{
	WebinarID: "98765432101",
	PageSize:  &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListWebinarRegistrants

Lista os inscritos de um webinar com filtros por status de aprovação, ocorrência recorrente e origem de rastreamento.

**Quando usar:** Para acompanhar a evolução das inscrições de um webinar por campanha de origem antes da transmissão ao vivo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListWebinarRegistrants(ctx context.Context, in ListWebinarRegistrantsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.Status` | `string` | Não | Filtra inscritos do webinar por situação: pending, approved ou denied. |
| `in.PageSize` | `*int64` | Não | Quantidade de registros retornados em cada página da consulta. |
| `in.WebinarID` | `string` | Sim | Identificador numérico ou UUID do webinar alvo da operação. |
| `in.OccurrenceID` | `string` | Não | Identificador de uma ocorrência específica dentro de uma série recorrente. |
| `in.NextPageToken` | `string` | Não | Token de continuação recebido na página anterior para carregar o próximo lote de resultados. |
| `in.TrackingSourceID` | `string` | Não | Identificador de origem usado para filtrar inscritos vindos de uma campanha específica. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página de inscritos do webinar conforme os filtros aplicados e log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
limite := int64(50)
res, _, err := client.ListWebinarRegistrants(ctx, zoom.ListWebinarRegistrantsParams{
	WebinarID: "98765432101",
	Status:    "approved",
	PageSize:  &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListWebinars

Lista os webinars vinculados a um usuário do Zoom filtrando por categoria e paginação.

**Quando usar:** Para publicar automaticamente no site a programação dos próximos webinars de uma conta ou instrutor.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListWebinars(ctx context.Context, in ListWebinarsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.Type` | `string` | Não | Categoria ou código que identifica o tipo de reunião, webinar, conversa, arquivo ou indicador. |
| `in.UserID` | `string` | Sim | Identificador de usuário ou endereço de e-mail da conta alvo no Zoom. |
| `in.PageSize` | `*int64` | Não | Quantidade de registros retornados em cada página da consulta. |
| `in.PageNumber` | `*int64` | Não | Número da página solicitada em listagens legadas por índice numérico. |
| `in.NextPageToken` | `string` | Não | Token de continuação recebido na página anterior para carregar o próximo lote de resultados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página de webinars do usuário com datas, títulos e identificador de log no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
limite := int64(30)
res, _, err := client.ListWebinars(ctx, zoom.ListWebinarsParams{
	UserID:   "me",
	Type:     "upcoming",
	PageSize: &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListWhiteboards

Lista os quadros brancos disponíveis na conta com filtros por proprietário, projeto, palavra-chave e intervalo de datas.

**Quando usar:** Para catalogar quadros ativos de uma equipe ou localizar rapidamente diagramas modificados em determinado período.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListWhiteboards(ctx context.Context, in ListWhiteboardsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.To` | `string` | Não | Data ou data e hora final do período consultado em UTC. |
| `in.From` | `string` | Não | Data ou data e hora inicial do período consultado em UTC. |
| `in.UserID` | `string` | Não | Identificador de usuário ou endereço de e-mail da conta alvo no Zoom. |
| `in.PageSize` | `*int64` | Não | Quantidade de registros retornados em cada página da consulta. |
| `in.ProjectID` | `string` | Não | Identificador único do projeto de quadros brancos alvo da operação. |
| `in.SearchKey` | `string` | Não | Termo textual usado para pesquisar por nome, título, descrição ou e-mail. |
| `in.NextPageToken` | `string` | Não | Token de continuação recebido na página anterior para carregar o próximo lote de resultados. |
| `in.DateFilterType` | `string` | Não | Critério de data usado para filtrar os quadros brancos, como criação ou última edição. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página de quadros brancos encontrados segundo os filtros informados e log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
limite := int64(25)
res, _, err := client.ListWhiteboards(ctx, zoom.ListWhiteboardsParams{
	UserID:    "ana@example.com",
	SearchKey: "Arquitetura",
	PageSize:  &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListZRACRMAccounts

Consulta contas de CRM sincronizadas no Zoom Revenue Accelerator a partir de uma lista de identificadores.

**Quando usar:** Para conferir se contas específicas do CRM corporativo já foram recebidas corretamente pelo Zoom Revenue Accelerator.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListZRACRMAccounts(ctx context.Context, in ListZRACRMAccountsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.CRMAccountIDs` | `string` | Sim | Identificadores das contas de CRM separados por vírgula para consulta no Zoom Revenue Accelerator. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Registros das contas de CRM localizadas no Revenue Accelerator e log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.ListZRACRMAccounts(ctx, zoom.ListZRACRMAccountsParams{
	CRMAccountIDs: "acc_01,acc_02",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListZRACRMContacts

Busca contatos de CRM sincronizados no Zoom Revenue Accelerator usando seus identificadores separados por vírgula.

**Quando usar:** Para auditar o espelhamento de contatos entre o CRM comercial e as conversas registradas no Zoom.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListZRACRMContacts(ctx context.Context, in ListZRACRMContactsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.CRMContactIDs` | `string` | Sim | Identificadores dos contatos de CRM separados por vírgula a serem recuperados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Dados dos contatos de CRM encontrados no Revenue Accelerator e log da execução.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.ListZRACRMContacts(ctx, zoom.ListZRACRMContactsParams{
	CRMContactIDs: "cnt_01,cnt_02",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListZRACRMDeals

Consulta negócios de CRM armazenados no Zoom Revenue Accelerator a partir dos seus identificadores.

**Quando usar:** Para validar valores, estágios e vínculos de oportunidades sincronizadas no painel de receita do Zoom.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListZRACRMDeals(ctx context.Context, in ListZRACRMDealsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.CRMDealIDs` | `string` | Sim | Identificadores dos negócios de CRM separados por vírgula para consulta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Lista de negócios de CRM retornada pelo Revenue Accelerator e log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.ListZRACRMDeals(ctx, zoom.ListZRACRMDealsParams{
	CRMDealIDs: "deal_01,deal_02",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListZRACRMLeads

Recupera leads de CRM sincronizados no Zoom Revenue Accelerator informando os identificadores desejados.

**Quando usar:** Para verificar se os leads enviados por uma rotina de importação já constam ativos no Zoom Revenue Accelerator.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListZRACRMLeads(ctx context.Context, in ListZRACRMLeadsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.CRMLeadIDs` | `string` | Sim | Identificadores dos leads de CRM separados por vírgula a serem retornados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Registros dos leads de CRM consultados no Revenue Accelerator e identificador de log.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.ListZRACRMLeads(ctx, zoom.ListZRACRMLeadsParams{
	CRMLeadIDs: "lead_01,lead_02",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListZRACRMSettings

Lê a configuração atual de integração de CRM cadastrada no Zoom Revenue Accelerator.

**Quando usar:** Antes de atualizar etapas de funil ou moeda, para inspecionar qual integração de CRM está ativa na conta.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListZRACRMSettings(ctx context.Context, in ListZRACRMSettingsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in` | `ListZRACRMSettingsParams` | Sim | Estrutura vazia exigida pela assinatura do método, sem campos configuráveis. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Parâmetros ativos da integração de CRM no Revenue Accelerator e log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
var params zoom.ListZRACRMSettingsParams
res, _, err := client.ListZRACRMSettings(ctx, params)
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListZRAConversations

Lista conversas do Zoom Revenue Accelerator filtrando por período, anfitrião, participante, equipe, negócio ou tipo de chamada.

**Quando usar:** Para alimentar painéis de inteligência comercial com todas as ligações analisadas de uma equipe ou oportunidade em determinado mês.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListZRAConversations(ctx context.Context, in ListZRAConversationsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.To` | `string` | Não | Data ou data e hora final do período consultado em UTC. |
| `in.From` | `string` | Não | Data ou data e hora inicial do período consultado em UTC. |
| `in.DealID` | `string` | Não | Identificador do negócio no CRM associado à conversa ou usado como filtro. |
| `in.HostID` | `string` | Não | Identificador de usuário ou e-mail do anfitrião associado à conversa. |
| `in.TeamID` | `string` | Não | Identificador da equipe usado para filtrar conversas. |
| `in.PageSize` | `*int64` | Não | Quantidade de registros retornados em cada página da consulta. |
| `in.PeriodType` | `string` | Não | Agrupamento temporal aplicado ao filtro de conversas no Revenue Accelerator. |
| `in.ParticipantID` | `string` | Não | Identificador de participante usado para filtrar as conversas retornadas. |
| `in.NextPageToken` | `string` | Não | Token de continuação recebido na página anterior para carregar o próximo lote de resultados. |
| `in.ConversationType` | `string` | Não | Categoria da conversa, como reunião, ligação telefônica ou gravação externa. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página de conversas do Revenue Accelerator acompanhada de cursor de continuação e log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
limite := int64(25)
res, _, err := client.ListZRAConversations(ctx, zoom.ListZRAConversationsParams{
	From:     "2026-06-01T00:00:00Z",
	To:       "2026-06-30T23:59:59Z",
	PageSize: &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListZRADeals

Lista de forma paginada os negócios acompanhados no Zoom Revenue Accelerator.

**Quando usar:** Para obter os identificadores de negócios disponíveis antes de buscar atividades ou associar novas conversas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListZRADeals(ctx context.Context, in ListZRADealsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.PageSize` | `*int64` | Não | Quantidade de registros retornados em cada página da consulta. |
| `in.NextPageToken` | `string` | Não | Token de continuação recebido na página anterior para carregar o próximo lote de resultados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página de negócios do Revenue Accelerator e identificador de log no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
limite := int64(25)
res, _, err := client.ListZRADeals(ctx, zoom.ListZRADealsParams{
	PageSize: &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListZRAScheduled

Lista as reuniões futuras já agendadas para gravação e análise automática pelo Zoom Revenue Accelerator.

**Quando usar:** Para conferir quais chamadas comerciais previstas nos próximos dias entrarão automaticamente na fila de análise de receita.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListZRAScheduled(ctx context.Context, in ListZRAScheduledParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.PageSize` | `*int64` | Não | Quantidade de registros retornados em cada página da consulta. |
| `in.NextPageToken` | `string` | Não | Token de continuação recebido na página anterior para carregar o próximo lote de resultados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página de reuniões agendadas no Revenue Accelerator junto com o log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
limite := int64(25)
res, _, err := client.ListZRAScheduled(ctx, zoom.ListZRAScheduledParams{
	PageSize: &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListZRASettingsIndicators

Lista os indicadores de acompanhamento configurados no Zoom Revenue Accelerator, podendo filtrar por tipo ou categoria.

**Quando usar:** Para mapear palavras-chave, sinais de risco comercial e critérios de avaliação definidos pela gestão de vendas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListZRASettingsIndicators(ctx context.Context, in ListZRASettingsIndicatorsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.Type` | `string` | Não | Categoria ou código que identifica o tipo de reunião, webinar, conversa, arquivo ou indicador. |
| `in.PageSize` | `*int64` | Não | Quantidade de registros retornados em cada página da consulta. |
| `in.CategoryID` | `string` | Não | Identificador da categoria usado para filtrar apenas os indicadores pertencentes a ela. |
| `in.NextPageToken` | `string` | Não | Token de continuação recebido na página anterior para carregar o próximo lote de resultados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página de indicadores configurados no Revenue Accelerator e identificador de log.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
limite := int64(25)
res, _, err := client.ListZRASettingsIndicators(ctx, zoom.ListZRASettingsIndicatorsParams{
	PageSize: &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListZRAUserConversationPlaylists

Lista as playlists de conversas pertencentes a um usuário no Zoom Revenue Accelerator.

**Quando usar:** Para exibir bibliotecas de melhores ligações de vendas organizadas por um gestor para treinamento de novos vendedores.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListZRAUserConversationPlaylists(ctx context.Context, in ListZRAUserConversationPlaylistsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.ID` | `string` | Sim | Identificador único do recurso alvo na conta Zoom. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Playlists de conversas do usuário no Revenue Accelerator e log da execução no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.ListZRAUserConversationPlaylists(ctx, zoom.ListZRAUserConversationPlaylistsParams{
	ID: "me",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.MeetingRecordings

Busca os metadados e arquivos de gravação em nuvem de uma reunião ou webinar, aplicando codificação dupla automática no UUID e protegendo senha e token temporário de download.

**Quando usar:** Para listar vídeos MP4, faixas de áudio e transcrições disponíveis após uma aula ou reunião e preparar o download autenticado dos arquivos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) MeetingRecordings(ctx context.Context, req MeetingRecordingsRequest) (MeetingRecordingsResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `req.MeetingID` | `string` | Não | Identificador numérico do encontro ou UUID da instância cujas gravações serão consultadas. |
| `req.IncludeDownloadToken` | `bool` | Não | Quando verdadeiro, solicita ao Zoom um token JWT temporário para baixar os arquivos privados. |
| `req.TokenTTLSeconds` | `*int64` | Não | Tempo de validade em segundos do token de download, aceito apenas quando o token é solicitado. |

**Retorno:** `(MeetingRecordingsResult, error)`. Metadados completos da gravação, lista de arquivos individuais e credenciais protegidas para acesso ou download.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador numérico da reunião preservado como texto. |
| `UUID` | `string` | Identificador único universal da instância gravada. |
| `Topic` | `string` | Título da reunião associada às gravações. |
| `StartTime` | `string` | Horário de início da reunião gravada. |
| `DurationMinutes` | `*int64` | Duração total da gravação em minutos, quando informada. |
| `TotalSizeBytes` | `*int64` | Soma do tamanho em bytes de todos os arquivos gravados, quando presente. |
| `RecordingCount` | `*int64` | Quantidade de arquivos de gravação reportada pelo Zoom. |
| `ShareURL` | `string` | Link de compartilhamento da página de visualização da gravação. |
| `Password` | `ProtectedValue` | Senha de acesso à gravação encapsulada em valor protegido contra exposição em logs. |
| `DownloadAccessToken` | `ProtectedValue` | Token JWT opcional de download protegido contra vazamento em formatações padrão. |
| `Files` | `[]RecordingFile` | Lista com cada arquivo de mídia ou transcrição disponível. |
| `LogID` | `string` | Identificador do log de execução no Composio. |
| `Raw` | `json.RawMessage` | Carga JSON bruta devolvida pelo Zoom. |

**Erros para tratar:**

- `ErrUnrecognizedResponse`: A carga devolvida não trouxe os campos reconhecidos de gravação em nuvem. Verifique o payload bruto.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
ttl := int64(3600)
gravacoes, err := client.MeetingRecordings(ctx, zoom.MeetingRecordingsRequest{
	MeetingID:            "81234567890",
	IncludeDownloadToken: true,
	TokenTTLSeconds:      &ttl,
})
if err != nil {
	return err
}
fmt.Println(gravacoes.Topic, len(gravacoes.Files))
```

### Client.MeetingSummary

Recupera o resumo gerado pelo Zoom AI Companion usando diretamente o UUID da instância ou localizando primeiro a instância encerrada mais recente a partir do número da reunião.

**Quando usar:** Para publicar atas automáticas e listas de próximos passos no CRM ou no canal da equipe logo após o encerramento de uma chamada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) MeetingSummary(ctx context.Context, req MeetingSummaryRequest) (MeetingSummaryResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `req.MeetingUUID` | `string` | Não | Identificador único da instância encerrada; mutuamente exclusivo com MeetingID. |
| `req.MeetingID` | `string` | Não | Identificador numérico da reunião usado para localizar automaticamente a instância encerrada mais recente. |

**Retorno:** `(MeetingSummaryResult, error)`. Visão geral, seções temáticas, próximos passos, horários da reunião e o rastro de logs das chamadas executadas.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MeetingUUID` | `string` | UUID da instância encerrada cujo resumo foi recuperado. |
| `MeetingID` | `string` | Identificador numérico da reunião, quando disponível. |
| `Topic` | `string` | Título da reunião ou cabeçalho principal do resumo. |
| `Overview` | `string` | Texto de visão geral gerado pela inteligência do Zoom. |
| `Details` | `[]SummarySection` | Lista de seções temáticas que aprofundam os assuntos tratados. |
| `NextSteps` | `[]string` | Ações e encaminhamentos identificados pelo AI Companion ao final do encontro. |
| `StartTime` | `string` | Horário de início da reunião resumida. |
| `EndTime` | `string` | Horário de encerramento da reunião resumida. |
| `LogID` | `string` | Identificador do log da última chamada feita no Composio. |
| `LogIDs` | `[]string` | Identificadores de log de todas as chamadas executadas, incluindo a busca de instâncias quando aplicável. |
| `Raw` | `json.RawMessage` | Resposta JSON bruta da chamada que devolveu o resumo. |
| `Raws` | `[]json.RawMessage` | Todas as respostas JSON brutas obtidas no fluxo de consulta. |

**Erros para tratar:**

- `ErrInstanceNotFound`: Nenhuma instância encerrada foi encontrada para o ID numérico informado. Confirme se a reunião já terminou.
- `ErrUnrecognizedResponse`: O resumo retornou fora do esquema esperado pelo auxiliar. Analise o JSON bruto devolvido.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
resumo, err := client.MeetingSummary(ctx, zoom.MeetingSummaryRequest{
	MeetingID: "81234567890",
})
if err != nil {
	return err
}
fmt.Println(resumo.Topic, len(resumo.NextSteps))
```

### Client.MeetingTranscript

Obtém a transcrição de uma reunião gravada preservando o texto integral e separando automaticamente cada bloco de fala WebVTT com marcação de tempo e interlocutor.

**Quando usar:** Para indexar o conteúdo falado de reuniões em busca interna, alimentar resumos próprios ou exibir legendas sincronizadas por participante.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) MeetingTranscript(ctx context.Context, req MeetingTranscriptRequest) (MeetingTranscriptResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `req.MeetingID` | `string` | Sim | Identificador numérico da reunião ou UUID da instância cuja transcrição será lida. |
| `req.FileName` | `string` | Não | Nome sugerido opcional para o arquivo VTT retornado pela ferramenta. |

**Retorno:** `(MeetingTranscriptResult, error)`. Texto bruto da transcrição, link externo quando fornecido, lista de falas estruturadas e identificador de log.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MeetingID` | `string` | Identificador normalizado da reunião consultada. |
| `FileName` | `string` | Nome do arquivo de transcrição reportado pela resposta. |
| `Content` | `string` | Texto integral da transcrição preservado exatamente como recebido. |
| `DownloadURL` | `string` | Endereço do arquivo quando o Zoom ou o Composio devolve a transcrição por link externo. |
| `Cues` | `[]TranscriptCue` | Lista de trechos WebVTT decodificados com tempos e falantes. |
| `LogID` | `string` | Identificador do log no Composio para esta consulta. |
| `Raw` | `json.RawMessage` | Carga JSON original devolvida pela ferramenta. |

**Erros para tratar:**

- `ErrUnrecognizedResponse`: O retorno não continha texto de transcrição nem referência de arquivo reconhecível. Inspecione o campo bruto.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
transcricao, err := client.MeetingTranscript(ctx, zoom.MeetingTranscriptRequest{
	MeetingID: "81234567890",
	FileName:  "reuniao-produto.vtt",
})
if err != nil {
	return err
}
fmt.Println(len(transcricao.Cues), transcricao.FileName)
```

### Client.MoveWhiteboardsToProject

Move um ou mais quadros brancos para dentro do projeto de destino especificado.

**Quando usar:** Para reorganizar quadros soltos criados durante reuniões e concentrá-los na pasta do projeto correspondente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) MoveWhiteboardsToProject(ctx context.Context, in MoveWhiteboardsToProjectParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.ProjectID` | `string` | Sim | Identificador único do projeto de quadros brancos alvo da operação. |
| `in.WhiteboardIDs` | `[]string` | Sim | Lista de identificadores de quadros brancos incluídos na operação em lote. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da movimentação dos quadros para o projeto e log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.MoveWhiteboardsToProject(ctx, zoom.MoveWhiteboardsToProjectParams{
	ProjectID:     "proj_exemplo_01",
	WhiteboardIDs: []string{"wb_exemplo_01", "wb_exemplo_02"},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.RemoveWhiteboardClassification

Retira o rótulo de classificação atualmente aplicado a um quadro branco do Zoom.

**Quando usar:** Quando um material deixa de ser restrito ou precisa perder a etiqueta anterior antes de receber outra classificação.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) RemoveWhiteboardClassification(ctx context.Context, in RemoveWhiteboardClassificationParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.WhiteboardID` | `string` | Sim | Identificador único do quadro branco alvo da ação. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da remoção do rótulo no quadro branco e identificador de log no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.RemoveWhiteboardClassification(ctx, zoom.RemoveWhiteboardClassificationParams{
	WhiteboardID: "wb_exemplo_01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.RemoveWhiteboardsFromProject

Desvincula permanentemente os quadros brancos indicados do projeto especificado, retirando-os daquela organização.

**Quando usar:** Ao limpar um projeto removendo quadros que foram arquivados ou transferidos para fora do escopo da equipe.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) RemoveWhiteboardsFromProject(ctx context.Context, in RemoveWhiteboardsFromProjectParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.ProjectID` | `string` | Sim | Identificador único do projeto de quadros brancos alvo da operação. |
| `in.WhiteboardIDs` | `[]string` | Sim | Lista de identificadores de quadros brancos incluídos na operação em lote. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da desvinculação dos quadros do projeto e log da chamada no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.RemoveWhiteboardsFromProject(ctx, zoom.RemoveWhiteboardsFromProjectParams{
	ProjectID:     "proj_exemplo_01",
	WhiteboardIDs: []string{"wb_exemplo_01"},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ScheduleMeeting

Agenda uma reunião no Zoom preservando a hora de relógio no fuso IANA informado, sem deslocar o horário por conta do servidor, e protege senha e link de anfitrião no retorno. Nunca repete a escrita automaticamente.

**Quando usar:** Para criar reuniões a partir de uma agenda ou CRM brasileiro garantindo que 14h em America/Sao_Paulo continue sendo 14h mesmo quando o servidor roda em UTC.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ScheduleMeeting(ctx context.Context, req ScheduleMeetingRequest) (ScheduledMeeting, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `req.UserID` | `string` | Não | Identificador ou e-mail do usuário anfitrião no Zoom; quando omitido, usa a própria conta autenticada. |
| `req.Topic` | `string` | Não | Título visível da reunião no convite e na sala do Zoom. |
| `req.Agenda` | `string` | Não | Pauta ou descrição detalhada exibida aos participantes, limitada a 2.000 caracteres. |
| `req.StartTime` | `time.Time` | Sim | Data e hora de início da reunião cujo horário de relógio é preservado no fuso informado. |
| `req.Timezone` | `string` | Não | Fuso horário IANA usado para interpretar o início da reunião, como America/Sao_Paulo. |
| `req.DurationMinutes` | `*int64` | Não | Tempo previsto de duração do encontro em minutos, devendo ser maior ou igual a zero. |
| `req.Password` | `string` | Não | Código de acesso opcional exigido para entrar na sala da reunião. |
| `req.DefaultPassword` | `*bool` | Não | Quando verdadeiro, pede ao Zoom que gere automaticamente a senha padrão da conta. |
| `req.WaitingRoom` | `*bool` | Não | Ativa ou desativa a sala de espera antes de liberar a entrada dos participantes. |
| `req.JoinBeforeHost` | `*bool` | Não | Permite ou bloqueia a entrada dos convidados antes da chegada do anfitrião. |
| `req.MuteUponEntry` | `*bool` | Não | Define se o microfone dos participantes entra silenciado automaticamente ao conectar. |
| `req.AutoRecording` | `string` | Não | Modo de gravação automática ao iniciar a reunião: local, em nuvem ou desativada. |

**Retorno:** `(ScheduledMeeting, error)`. Detalhes estruturados da reunião agendada com senha e link de início protegidos contra exposição em logs.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador numérico da reunião preservado como texto para evitar perda de precisão. |
| `UUID` | `string` | Identificador único universal atribuído pelo Zoom à instância da reunião. |
| `Topic` | `string` | Título confirmado da reunião criada no Zoom. |
| `StartTime` | `string` | Data e horário de início registrados pelo Zoom no retorno. |
| `Timezone` | `string` | Fuso horário IANA associado ao agendamento no Zoom. |
| `DurationMinutes` | `*int64` | Duração agendada em minutos devolvida pela API, quando informada. |
| `JoinURL` | `string` | Endereço de entrada para os convidados participarem da reunião. |
| `StartURL` | `ProtectedValue` | Endereço protegido que inicia a reunião diretamente como anfitrião sem pedir login. |
| `Password` | `ProtectedValue` | Senha da reunião encapsulada em valor protegido para evitar vazamento em registros. |
| `LogID` | `string` | Identificador de execução registrado pelo Composio para esta criação. |
| `Raw` | `json.RawMessage` | Resposta JSON original devolvida pelo Zoom para inspeção complementar. |

**Erros para tratar:**

- `ErrMeetingResultUncertain`: O Zoom retornou sucesso sem identificador nem link de entrada. Liste as reuniões antes de tentar agendar outra vez.
- `ErrUnrecognizedResponse`: A resposta não veio no formato JSON esperado pelo auxiliar. Verifique os dados brutos e o log do Composio.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
duracao := int64(45)
espera := true
reuniao, err := client.ScheduleMeeting(ctx, zoom.ScheduleMeetingRequest{
	Topic:           "Revisão de sprint",
	StartTime:       time.Date(2026, 6, 15, 14, 0, 0, 0, time.UTC),
	Timezone:        "America/Sao_Paulo",
	DurationMinutes: &duracao,
	WaitingRoom:     &espera,
})
if err != nil {
	return err
}
fmt.Println(reuniao.ID, reuniao.JoinURL)
```

### Client.SearchCompanyContacts

Pesquisa contatos no diretório interno da empresa no Zoom por nome, sobrenome ou e-mail, podendo incluir o status de presença atual.

**Quando usar:** Para implementar autocompletar de participantes internos ao agendar reuniões ou compartilhar quadros brancos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SearchCompanyContacts(ctx context.Context, in SearchCompanyContactsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.PageSize` | `*int64` | Não | Quantidade de registros retornados em cada página da consulta. |
| `in.SearchKey` | `string` | Sim | Termo textual usado para pesquisar por nome, título, descrição ou e-mail. |
| `in.NextPageToken` | `string` | Não | Token de continuação recebido na página anterior para carregar o próximo lote de resultados. |
| `in.QueryPresenceStatus` | `*bool` | Não | Quando verdadeiro, inclui o status de presença atual de cada contato encontrado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página de contatos encontrados no diretório corporativo e identificador de log no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
limite := int64(20)
presenca := true
res, _, err := client.SearchCompanyContacts(ctx, zoom.SearchCompanyContactsParams{
	SearchKey:           "Ana",
	QueryPresenceStatus: &presenca,
	PageSize:            &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpcomingMeetings

Percorre automaticamente as páginas de reuniões de um usuário, preserva os IDs numéricos como texto sem perda de precisão e interrompe o laço caso o servidor repita um token de página.

**Quando usar:** Para montar painéis de agenda, sincronizar próximas chamadas em um calendário interno ou conferir reuniões ao vivo sem implementar paginação manual.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpcomingMeetings(ctx context.Context, req UpcomingMeetingsRequest) (UpcomingMeetingsResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `req.UserID` | `string` | Não | Identificador ou e-mail do usuário dono da agenda; quando vazio, consulta a conta autenticada. |
| `req.Type` | `string` | Não | Recorte das reuniões retornadas: futuras, agendadas, ao vivo ou anteriores. |
| `req.From` | `string` | Não | Data inicial opcional do intervalo de busca no formato AAAA-MM-DD. |
| `req.To` | `string` | Não | Data final opcional do intervalo de busca no formato AAAA-MM-DD. |
| `req.Timezone` | `string` | Não | Fuso horário IANA aplicado na interpretação das datas inicial e final. |
| `req.PageSize` | `int` | Não | Quantidade máxima de reuniões solicitadas por página em cada chamada. |
| `req.MaxPages` | `int` | Não | Teto de páginas percorridas automaticamente antes de interromper a coleta. |
| `req.MaxItems` | `int` | Não | Limite máximo de reuniões acumuladas na resposta antes de truncar a busca. |

**Retorno:** `(UpcomingMeetingsResult, error)`. Lista consolidada de reuniões, total de páginas lidas, indicador de truncamento e trilha de logs do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Meetings` | `[]MeetingSummary` | Lista de reuniões coletadas em todas as páginas consultadas. |
| `PagesRead` | `int` | Total de páginas efetivamente obtidas da API do Zoom. |
| `Truncated` | `bool` | Indica se ainda existiam resultados não carregados por causa do limite de páginas ou de itens. |
| `LogIDs` | `[]string` | Identificadores de log do Composio referentes a cada requisição executada. |
| `Raw` | `json.RawMessage` | Carga JSON bruta da última página recebida na consulta. |
| `Raws` | `[]json.RawMessage` | Sequência com todas as respostas JSON brutas obtidas página a página. |

**Erros para tratar:**

- `ErrRepeatedPageToken`: O servidor repetiu um cursor de paginação já lido. Aproveite as reuniões parciais retornadas e registre o incidente.
- `ErrUnrecognizedResponse`: Um bloco retornado não correspondeu à estrutura esperada de reuniões. Inspecione o conteúdo bruto devolvido.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
agenda, err := client.UpcomingMeetings(ctx, zoom.UpcomingMeetingsRequest{
	UserID:   "me",
	Type:     "upcoming",
	PageSize: 30,
	MaxPages: 5,
})
if err != nil {
	return err
}
fmt.Println(len(agenda.Meetings), agenda.Truncated)
```

### Client.UpdateClassificationLabel

Atualiza nome, cor, descrição, link de política, nível de sensibilidade ou comportamento padrão de um rótulo de classificação.

**Quando usar:** Ao revisar a taxonomia corporativa de confidencialidade para quadros brancos sem precisar recriar os rótulos existentes.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateClassificationLabel(ctx context.Context, in UpdateClassificationLabelParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.Name` | `string` | Não | Nome de exibição atribuído ao recurso. |
| `in.Color` | `string` | Não | Código de cor hexadecimal exibido no rótulo de classificação. |
| `in.IsDefault` | `*bool` | Não | Define se o rótulo passa a ser aplicado automaticamente a novos quadros brancos. |
| `in.Description` | `string` | Não | Descrição explicando quando a equipe deve aplicar este rótulo de classificação. |
| `in.GuidelineURL` | `string` | Não | Endereço HTTPS com as políticas e orientações de uso do rótulo de classificação. |
| `in.ClassificationID` | `string` | Sim | Identificador único do rótulo de classificação aplicado ou editado. |
| `in.SensitivityLevel` | `*int64` | Não | Grau numérico de sensibilidade atribuído ao rótulo de classificação. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da atualização do rótulo de classificação e log da operação no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
padrao := false
res, _, err := client.UpdateClassificationLabel(ctx, zoom.UpdateClassificationLabelParams{
	ClassificationID: "cls_confidencial_01",
	Name:             "Restrito interno",
	Color:            "#D97706",
	Description:      "Uso exclusivo da equipe interna.",
	IsDefault:        &padrao,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateIQConversationComment

Edita o texto, as menções ou a marcação de tempo de um comentário na interface legada do Zoom IQ. Para novas integrações, prefira o método do Zoom Revenue Accelerator.

**Quando usar:** Ao corrigir anotações em fluxos legados de revisão de chamadas que ainda utilizam a API antiga do Zoom IQ.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateIQConversationComment(ctx context.Context, in UpdateIQConversationCommentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.Comment` | `string` | Não | Texto do comentário publicado ou atualizado na conversa. |
| `in.CommentID` | `string` | Sim | Identificador único do comentário dentro da conversa. |
| `in.ConversationID` | `string` | Sim | Identificador único da conversa registrada na plataforma de análise. |
| `in.MentionTeamIDs` | `[]string` | Não | Identificadores de equipes mencionadas no corpo do comentário. |
| `in.MentionUserIDs` | `[]string` | Não | Identificadores de usuários mencionados no corpo do comentário. |
| `in.TimeInRecording` | `string` | Não | Marca de tempo no formato HH:MM:SS em que o comentário fica ancorado na gravação. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Comentário atualizado no Zoom IQ e identificador de log no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.UpdateIQConversationComment(ctx, zoom.UpdateIQConversationCommentParams{
	ConversationID:  "conv_iq_01",
	CommentID:       "cmt_iq_01",
	Comment:         "Revisar proposta enviada após a ligação.",
	TimeInRecording: "00:14:00",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateIQConversationHost

Transfere o anfitrião de uma conversa no fluxo legado do Zoom IQ para outro usuário ou e-mail. Novas integrações devem utilizar o Zoom Revenue Accelerator.

**Quando usar:** Para reatribuir a titularidade de gravações antigas quando um vendedor muda de carteira no ambiente legado do Zoom IQ.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateIQConversationHost(ctx context.Context, in UpdateIQConversationHostParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.ID` | `string` | Sim | Identificador único do recurso alvo na conta Zoom. |
| `in.HostID` | `string` | Sim | Identificador de usuário ou e-mail do anfitrião associado à conversa. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da troca de anfitrião no Zoom IQ e log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.UpdateIQConversationHost(ctx, zoom.UpdateIQConversationHostParams{
	ID:     "conv_iq_01",
	HostID: "ana@example.com",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateMeeting

Altera horário, título, pauta, recorrência ou configurações de segurança de uma reunião já agendada, podendo propagar a mudança para o calendário vinculado.

**Quando usar:** Quando uma reunião é remarcada no sistema da empresa ou precisa ativar sala de espera e gravação automática antes de começar.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateMeeting(ctx context.Context, in UpdateMeetingParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.Type` | `*int64` | Não | Código do tipo de reunião atualizado conforme a modalidade desejada. |
| `in.Topic` | `string` | Não | Título ou assunto principal atribuído à reunião ou conversa. |
| `in.Agenda` | `string` | Não | Pauta ou descrição detalhada apresentada no convite da reunião. |
| `in.Duration` | `*int64` | Não | Nova duração agendada da reunião em minutos. |
| `in.Password` | `string` | Não | Senha de acesso exigida para ingressar na reunião. |
| `in.Timezone` | `string` | Não | Fuso horário IANA aplicado na interpretação de datas e horários da requisição. |
| `in.MeetingID` | `int64` | Sim | Identificador numérico da reunião ou UUID de uma instância específica. |
| `in.StartTime` | `string` | Não | Data e horário de início do encontro ou da conversa no formato ISO 8601. |
| `in.TemplateID` | `string` | Não | Identificador do modelo de reunião configurado pelo administrador da conta. |
| `in.PreSchedule` | `*bool` | Não | Indica se a reunião está sendo pré-agendada por meio da integração com calendário externo. |
| `in.ScheduleFor` | `string` | Não | E-mail ou identificador do usuário em nome de quem a reunião está sendo agendada. |
| `in.OccurrenceID` | `string` | Não | Identificador de uma ocorrência específica dentro de uma série recorrente. |
| `in.SettingsAudio` | `string` | Não | Meio de áudio liberado aos participantes: computador, telefone ou ambos. |
| `in.TrackingFields` | `[]json.RawMessage` | Não | Lista em JSON de campos de rastreamento corporativo associados à reunião. |
| `in.RecurrenceType` | `*int64` | Não | Código da frequência de recorrência: diária, semanal ou mensal. |
| `in.SettingsUsePmi` | `*bool` | Não | Utiliza o identificador pessoal de reunião do anfitrião em vez de gerar um número aleatório. |
| `in.SettingsJbhTime` | `*int64` | Não | Limite de antecedência permitido para entrada antes do anfitrião. |
| `in.SettingsResources` | `[]json.RawMessage` | Não | Lista em JSON com materiais ou recursos anexados à reunião. |
| `in.SettingsWatermark` | `*bool` | Não | Exibe marca d'água identificadora sobre telas compartilhadas na reunião. |
| `in.SettingsCnMeeting` | `*bool` | Não | Indica se a reunião deve ser hospedada em servidores na China. |
| `in.SettingsFocusMode` | `*bool` | Não | Inicia a reunião em modo de foco, limitando o vídeo dos participantes ao anfitrião. |
| `in.SettingsHostVideo` | `*bool` | Não | Liga automaticamente a câmera do anfitrião ao iniciar a reunião. |
| `in.SettingsInMeeting` | `*bool` | Não | Indica se a reunião deve ser hospedada em servidores na Índia. |
| `in.RecurrenceEndTimes` | `*int64` | Não | Quantidade total de repetições antes de encerrar automaticamente a série recorrente. |
| `in.SettingsCustomKeys` | `[]json.RawMessage` | Não | Pares personalizados de chave e valor associados aos metadados da reunião. |
| `in.SettingsContactName` | `string` | Não | Nome do responsável exibido na página de inscrição da reunião. |
| `in.SettingsWaitingRoom` | `*bool` | Não | Mantém participantes na sala de espera até liberação manual do anfitrião. |
| `in.RecurrenceMonthlyDay` | `*int64` | Não | Dia fixo do mês em que uma reunião recorrente mensal se repete. |
| `in.RecurrenceWeeklyDays` | `string` | Sim | Dias da semana em que uma reunião recorrente semanal acontece. |
| `in.SettingsApprovalType` | `*int64` | Não | Código que define se a inscrição é automática, manual ou desativada. |
| `in.SettingsCalendarType` | `*int64` | Não | Código da integração de calendário utilizada ao agendar a reunião. |
| `in.SettingsContactEmail` | `string` | Não | E-mail de contato exibido na página de inscrição da reunião. |
| `in.SettingsEnforceLogin` | `*bool` | Não | Restringe a entrada apenas a usuários autenticados em uma conta Zoom. |
| `in.RecurrenceMonthlyWeek` | `*int64` | Não | Semana do mês utilizada no agendamento de recorrência mensal. |
| `in.SettingsAutoRecording` | `string` | Não | Configuração de gravação automática ao iniciar: local, nuvem ou nenhuma. |
| `in.SettingsEncryptionType` | `string` | Não | Tipo de criptografia adotado na sala, como avançada ou ponta a ponta. |
| `in.SettingsPrivateMeeting` | `*bool` | Não | Define a reunião como privada, ocultando detalhes de visualização pública. |
| `in.RecurrenceEndDateTime` | `string` | Não | Data e horário limite após os quais a série recorrente deixa de gerar encontros. |
| `in.SettingsInternalMeeting` | `*bool` | Não | Marca a reunião como interna, restrita ao ambiente da organização. |
| `in.SettingsMeetingInvitees` | `[]json.RawMessage` | Não | Lista em JSON dos convidados pré-adicionados ao agendamento. |
| `in.SettingsMuteUponEntry` | `*bool` | Não | Mantém o microfone dos participantes silenciado no momento da entrada. |
| `in.RecurrenceRepeatInterval` | `*int64` | Não | Intervalo entre repetições sucessivas da reunião recorrente. |
| `in.SettingsAlternativeHosts` | `string` | Não | E-mails ou identificadores de anfitriões alternativos separados por ponto e vírgula. |
| `in.SettingsJoinBeforeHost` | `*bool` | Não | Autoriza que convidados entrem na sala antes da chegada do anfitrião. |
| `in.SettingsParticipantVideo` | `*bool` | Não | Liga automaticamente a câmera dos participantes ao ingressarem na reunião. |
| `in.SettingsRegistrationType` | `*int64` | Não | Regra de inscrição para séries recorrentes: única, por ocorrência ou múltipla. |
| `in.SettingsCloseRegistration` | `*bool` | Não | Encerra automaticamente novas inscrições após a data do evento. |
| `in.SettingsEmailNotification` | `*bool` | Não | Define se anfitriões alternativos e agendadores recebem avisos por e-mail. |
| `in.SettingsShowShareButton` | `*bool` | Não | Exibe botões de compartilhamento em redes sociais na página de inscrição. |
| `in.RecurrenceMonthlyWeekDay` | `*int64` | Não | Dia da semana combinado com a semana do mês na recorrência mensal. |
| `in.SettingsAuthenticationName` | `string` | Não | Nome do perfil de autenticação aplicado à reunião. |
| `in.SettingsBreakoutRoomRooms` | `[]json.RawMessage` | Não | Definições em JSON das salas simultâneas e dos participantes pré-alocados. |
| `in.SettingsAuthenticationOption` | `string` | Não | Identificador da regra de autenticação exigida para entrar na sala. |
| `in.SettingsBreakoutRoomEnable` | `*bool` | Não | Habilita a pré-atribuição de salas simultâneas antes do encontro. |
| `in.SettingsAudioConferenceInfo` | `string` | Não | Instruções de teleconferência de terceiros exibidas aos participantes. |
| `in.SettingsAuthenticationDomains` | `string` | Não | Domínios de e-mail autorizados quando a reunião exige autenticação corporativa. |
| `in.SettingsEnforceLoginDomains` | `string` | Não | Domínios permitidos quando apenas usuários autenticados podem ingressar. |
| `in.SettingsMeetingAuthentication` | `*bool` | Não | Exige que cada participante esteja autenticado para entrar na sala. |
| `in.SettingsAllowMultipleDevices` | `*bool` | Não | Autoriza ou impede que o mesmo participante entre simultaneamente em mais de um dispositivo. |
| `in.SettingsHostSaveVideoOrder` | `*bool` | Não | Permite que o anfitrião salve a ordenação dos vídeos na grade da sala. |
| `in.SettingsAuthenticationException` | `[]json.RawMessage` | Não | Lista em JSON de convidados dispensados da autenticação obrigatória. |
| `in.SettingsGlobalDialInNumbers` | `[]json.RawMessage` | Não | Lista em JSON com os números telefônicos internacionais de discagem. |
| `in.SettingsGlobalDialInCountries` | `[]string` | Não | Lista de países cujos números de discagem aparecem no convite. |
| `in.SettingsAutoStartMeetingSummary` | `*bool` | Não | Inicia automaticamente o resumo do Zoom AI Companion assim que a sala abre. |
| `in.SettingsParticipantFocusedMeeting` | `*bool` | Não | Configura a sala com foco prioritário nos participantes. |
| `in.SettingsAlternativeHostUpdatePolls` | `*bool` | Não | Permite que anfitriões alternativos criem e editem enquetes da reunião. |
| `in.SettingsLanguageInterpretationEnable` | `*bool` | Não | Ativa o recurso de interpretação simultânea de idiomas na reunião. |
| `in.SettingsRegistrantsConfirmationEmail` | `*bool` | Não | Envia e-mail automático de confirmação assim que a inscrição é concluída. |
| `in.SettingsRegistrantsEmailNotification` | `*bool` | Não | Envia e-mails aos inscritos quando o status muda para aprovado, recusado ou cancelado. |
| `in.SettingsContinuousMeetingChatEnable` | `*bool` | Não | Ativa o chat contínuo para que mensagens permaneçam acessíveis antes e depois da reunião. |
| `in.SettingsApprovedDeniedRegionsDeniedList` | `[]string` | Não | Lista de códigos de países ou regiões bloqueados para entrar na reunião. |
| `in.SettingsAutoStartAiCompanionQuestions` | `*bool` | Não | Ativa automaticamente as perguntas ao Zoom AI Companion quando a reunião começa. |
| `in.SettingsLanguageInterpretationInterpreters` | `[]json.RawMessage` | Não | Lista em JSON dos intérpretes de idiomas designados para o encontro. |
| `in.SettingsSignLanguageInterpretationEnable` | `*bool` | Não | Ativa o suporte a intérpretes de língua de sinais durante a reunião. |
| `in.SettingsAlternativeHostsEmailNotification` | `*bool` | Não | Controla o envio de notificação por e-mail aos anfitriões alternativos. |
| `in.SettingsApprovedDeniedRegionsApprovedList` | `[]string` | Não | Lista de códigos de países ou regiões liberados para entrar na reunião. |
| `in.SettingsMeetingChatAutoAddExternalUsers` | `*bool` | Não | Adiciona automaticamente convidados externos ao chat contínuo da reunião. |
| `in.SettingsSignLanguageInterpretationInterpreters` | `[]json.RawMessage` | Não | Lista em JSON com os intérpretes de língua de sinais cadastrados para o encontro. |
| `in.SettingsApprovedOrDeniedCountriesOrRegionsEnable` | `*bool` | Não | Ativa a regra de permissão ou bloqueio geográfico de participantes. |
| `in.SettingsApprovedOrDeniedCountriesOrRegionsMethod` | `string` | Não | Define se a lista geográfica atua por permissão explícita ou bloqueio. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da atualização da reunião no Zoom e identificador de log no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
duracao := int64(50)
espera := true
res, _, err := client.UpdateMeeting(ctx, zoom.UpdateMeetingParams{
	MeetingID:           81234567890,
	Topic:               "Revisão de sprint atualizada",
	Duration:            &duracao,
	SettingsWaitingRoom: &espera,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateProject

Renomeia um projeto de quadros brancos existente preservando seus quadros e colaboradores atuais.

**Quando usar:** Para padronizar o nome de projetos de quadros brancos após renomeação de trimestre, cliente ou área interna.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateProject(ctx context.Context, in UpdateProjectParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.ProjectID` | `string` | Sim | Identificador único do projeto de quadros brancos alvo da operação. |
| `in.ProjectName` | `string` | Não | Nome de exibição do projeto de quadros brancos. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da renomeação do projeto no Zoom e log da chamada no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.UpdateProject(ctx, zoom.UpdateProjectParams{
	ProjectID:   "proj_exemplo_01",
	ProjectName: "Arquitetura Q4",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateProjectCollaborators

Atualiza os papéis e níveis de permissão dos colaboradores já associados a um projeto de quadros brancos.

**Quando usar:** Para promover um visualizador a editor ou restringir permissões de edição após o fechamento de uma etapa do projeto.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateProjectCollaborators(ctx context.Context, in UpdateProjectCollaboratorsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.ProjectID` | `string` | Sim | Identificador único do projeto de quadros brancos alvo da operação. |
| `in.Collaborators` | `[]json.RawMessage` | Sim | Lista de objetos JSON com e-mails, canais ou usuários e seus respectivos papéis de acesso. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da atualização de permissões dos colaboradores do projeto e log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.UpdateProjectCollaborators(ctx, zoom.UpdateProjectCollaboratorsParams{
	ProjectID:     "proj_exemplo_01",
	Collaborators: []json.RawMessage{json.RawMessage(`{"email":"ana@example.com","role":"viewer"}`)},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateTask

Modifica título, descrição, prazo, prioridade, status, favorito ou visibilidade pública de uma tarefa cadastrada no Zoom.

**Quando usar:** Para sincronizar a conclusão ou mudança de prazo de uma tarefa quando o status é atualizado no gerenciador da equipe.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateTask(ctx context.Context, in UpdateTaskParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.Title` | `string` | Não | Novo título exibido para a tarefa, limitado a 500 caracteres. |
| `in.Status` | `string` | Não | Novo status operacional gravado na tarefa. |
| `in.Starred` | `*bool` | Não | Indica ou filtra tarefas marcadas com estrela pelo usuário atual. |
| `in.TaskID` | `string` | Sim | Identificador único da tarefa ou do processo de exportação consultado. |
| `in.DueDate` | `string` | Não | Nova data limite de conclusão da tarefa no formato AAAA-MM-DD. |
| `in.Priority` | `string` | Não | Nível de prioridade atribuído à tarefa. |
| `in.IsPublic` | `*bool` | Não | Controla se qualquer pessoa da organização pode visualizar a tarefa. |
| `in.Description` | `string` | Não | Nova descrição detalhada da tarefa, com até 10.000 caracteres. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação dos novos atributos salvos na tarefa e identificador de log no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
publica := false
res, _, err := client.UpdateTask(ctx, zoom.UpdateTaskParams{
	TaskID:   "task_exemplo_01",
	Title:    "Enviar ata da reunião",
	Status:   "completed",
	DueDate:  "2026-06-20",
	IsPublic: &publica,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateWhiteboardCollaborator

Altera os papéis de acesso dos colaboradores vinculados a um quadro branco específico.

**Quando usar:** Para ajustar rapidamente quem pode editar ou apenas comentar em um quadro branco compartilhado.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateWhiteboardCollaborator(ctx context.Context, in UpdateWhiteboardCollaboratorParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.WhiteboardID` | `string` | Sim | Identificador único do quadro branco alvo da ação. |
| `in.Collaborators` | `[]json.RawMessage` | Sim | Lista de objetos JSON com e-mails, canais ou usuários e seus respectivos papéis de acesso. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da atualização de permissões no quadro branco e log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.UpdateWhiteboardCollaborator(ctx, zoom.UpdateWhiteboardCollaboratorParams{
	WhiteboardID:  "wb_exemplo_01",
	Collaborators: []json.RawMessage{json.RawMessage(`{"email":"ana@example.com","role":"commenter"}`)},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateWhiteboardShareSettings

Modifica as regras de link público e as políticas avançadas de compartilhamento de um quadro branco.

**Quando usar:** Para restringir um quadro branco apenas à organização ou liberar um link de leitura para apresentação externa.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateWhiteboardShareSettings(ctx context.Context, in UpdateWhiteboardShareSettingsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.WhiteboardID` | `string` | Sim | Identificador único do quadro branco alvo da ação. |
| `in.ShareLinkSetting` | `json.RawMessage` | Não | Objeto JSON que define se o link de compartilhamento do quadro branco fica ativo e com qual permissão. |
| `in.AdvancedShareSetting` | `json.RawMessage` | Não | Objeto JSON com regras avançadas de compartilhamento e restrições de acesso do quadro branco. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação das novas regras de compartilhamento do quadro branco e log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.UpdateWhiteboardShareSettings(ctx, zoom.UpdateWhiteboardShareSettingsParams{
	WhiteboardID:     "wb_exemplo_01",
	ShareLinkSetting: json.RawMessage(`{"share_scope":"organization","share_role":"viewer"}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateZRAConversationComment

Atualiza o texto, as menções ou a marcação de tempo de um comentário já publicado em uma conversa do Zoom Revenue Accelerator.

**Quando usar:** Para corrigir observações de coaching comercial ou ajustar o minuto de referência em uma chamada revisada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateZRAConversationComment(ctx context.Context, in UpdateZRAConversationCommentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.Comment` | `string` | Não | Texto do comentário publicado ou atualizado na conversa. |
| `in.CommentID` | `string` | Sim | Identificador único do comentário dentro da conversa. |
| `in.ConversationID` | `string` | Sim | Identificador único da conversa registrada na plataforma de análise. |
| `in.MentionTeamIDs` | `[]string` | Não | Identificadores de equipes mencionadas no corpo do comentário. |
| `in.MentionUserIDs` | `[]string` | Não | Identificadores de usuários mencionados no corpo do comentário. |
| `in.TimeInRecording` | `string` | Não | Marca de tempo no formato HH:MM:SS em que o comentário fica ancorado na gravação. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Comentário atualizado no Zoom Revenue Accelerator e identificador de log no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.UpdateZRAConversationComment(ctx, zoom.UpdateZRAConversationCommentParams{
	ConversationID:  "conv_zra_01",
	CommentID:       "cmt_zra_01",
	Comment:         "Confirmar próximos passos com o cliente até sexta.",
	TimeInRecording: "00:10:45",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateZRAConversationHost

Altera o anfitrião responsável por uma conversa no Zoom Revenue Accelerator.

**Quando usar:** Ao redistribuir carteiras de clientes e transferir a propriedade das gravações comerciais para o novo executivo responsável.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateZRAConversationHost(ctx context.Context, in UpdateZRAConversationHostParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.ID` | `string` | Sim | Identificador único do recurso alvo na conta Zoom. |
| `in.HostID` | `string` | Sim | Identificador de usuário ou e-mail do anfitrião associado à conversa. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da transferência de anfitrião no Revenue Accelerator e log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.UpdateZRAConversationHost(ctx, zoom.UpdateZRAConversationHostParams{
	ID:     "conv_zra_01",
	HostID: "ana@example.com",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UploadWhiteboardFile

Envia um arquivo para o serviço de quadros brancos do Zoom, disponibilizando um identificador para uso ou importação posterior.

**Quando usar:** Como primeira etapa antes de converter uma imagem, PDF ou diagrama externo em um quadro branco colaborativo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UploadWhiteboardFile(ctx context.Context, in UploadWhiteboardFileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.File` | `json.RawMessage` | Sim | Objeto JSON descrevendo o arquivo a ser enviado para o quadro branco. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Identificador e metadados do arquivo enviado ao Zoom Whiteboards junto ao log do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A gravação chegou ao Composio, mas o retorno veio corrompido ou truncado. Consulte o recurso no Zoom antes de repetir a operação.
- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.UploadWhiteboardFile(ctx, zoom.UploadWhiteboardFileParams{
	File: json.RawMessage(`{"name":"diagrama.pdf","content_type":"application/pdf"}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ValidateMarketplaceAppManifest

Valida a estrutura e os campos de um manifesto de aplicativo do Zoom Marketplace, opcionalmente comparando com um aplicativo já existente.

**Quando usar:** Em esteiras de CI/CD antes de publicar ou atualizar um aplicativo interno no Zoom Marketplace para detectar erros de manifesto cedo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ValidateMarketplaceAppManifest(ctx context.Context, in ValidateMarketplaceAppManifestParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para definir prazos, propagar cancelamentos e controlar o tempo limite da requisição. |
| `in.AppID` | `string` | Não | Identificador opcional de um aplicativo existente no Marketplace para validar o manifesto em relação a ele. |
| `in.Manifest` | `json.RawMessage` | Sim | Objeto JSON completo do manifesto do aplicativo submetido à validação. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Relatório de validação do manifesto devolvido pelo Zoom Marketplace e identificador de log no Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução no Composio, útil para rastrear a chamada no painel ou no suporte. |
| `Data` | `json.RawMessage` | Carga JSON bruta devolvida pela ferramenta do Zoom, pronta para decodificação com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados adicionais de sessão devolvidos pelo Composio junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.ValidateMarketplaceAppManifest(ctx, zoom.ValidateMarketplaceAppManifestParams{
	AppID:    "app_exemplo_01",
	Manifest: json.RawMessage(`{"display_information":{"display_name":"App Exemplo"}}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.Version

Devolve a versão ativa do catálogo Zoom no Composio que o cliente envia em todas as execuções de ferramentas.

**Quando usar:** Para registrar em logs de diagnóstico ou endpoints de saúde qual versão do catálogo do Zoom está em operação.

**Rota da API:** Lê a versão configurada em memória no cliente, sem chamada de rede.

```go
func (c *Client) Version() string
```

**Retorno:** `string`. Texto com a versão do catálogo Zoom atualmente configurada no cliente.

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
versao := client.Version()
fmt.Println(versao)
```

