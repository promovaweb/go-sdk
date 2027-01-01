# User (Todoist SDK para Go)

Consulta dados do usuário autenticado, produtividade e preferências da conta.

### User.Get

Consulta o perfil completo da conta autenticada, trazendo nome, e-mail, fuso horário, metas diárias, idioma e assinatura.

**Quando usar:** Útil logo após conectar uma conta para exibir quem está autenticado, descobrir o projeto da caixa de entrada ou ajustar datas pelo fuso horário da pessoa.

**Rota da API:** `GET /api/v1/user`

```go
func (s *UserService) Get(ctx context.Context) (User, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |

**Retorno:** `(User, *Response, error)`. Devolve o perfil da pessoa usuária, os metadados da resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do usuário no Todoist. |
| `Email` | `string` | Endereço de e-mail principal da conta. |
| `FullName` | `string` | Nome de exibição do usuário no Todoist. |
| `Token` | `Secret` | Chave pessoal de API da conta protegida em Secret, quando devolvida pela resposta. |
| `ActivatedUser` | `bool` | Informa se a conta já passou pela ativação. |
| `AutoReminder` | `int` | Antecedência padrão, em minutos, aplicada aos lembretes automáticos. |
| `AvatarSmall` | `string` | URL da foto de perfil em tamanho pequeno. |
| `AvatarMedium` | `string` | URL da foto de perfil em tamanho médio. |
| `AvatarBig` | `string` | URL da foto de perfil em tamanho grande. |
| `AvatarS640` | `string` | URL da foto de perfil em resolução de 640 pixels. |
| `ImageID` | `string` | Identificador interno da imagem de avatar configurada. |
| `BusinessAccountID` | `string` | Identificador legado de conta empresarial vinculada, se existir. |
| `InboxProjectID` | `string` | Identificador do projeto Caixa de Entrada do usuário. |
| `CaptureSessionsUsage` | `CaptureUsage` | Consumo atual da cota de sessões de captura da conta. |
| `CompletedCount` | `int` | Quantidade acumulada de tarefas concluídas pelo usuário. |
| `CompletedToday` | `int` | Número de tarefas concluídas no dia atual. |
| `DailyGoal` | `int` | Meta diária de tarefas concluídas definida para o karma. |
| `WeeklyGoal` | `int` | Meta semanal de tarefas concluídas para o acompanhamento de karma. |
| `DateFormat` | `int` | Formato de data preferido, sendo 0 para DD-MM-YYYY e 1 para MM-DD-YYYY. |
| `TimeFormat` | `*int` | Formato de hora preferido, sendo 0 para 24h e 1 para 12h. |
| `DaysOff` | `[]int` | Dias da semana (1 a 7) desconsiderados na sequência de karma. |
| `DeletedAt` | `string` | Momento da exclusão da conta, quando aplicável. |
| `FeatureIdentifier` | `string` | Chave usada pelo Todoist para segmentação de recursos experimentais. |
| `Features` | `json.RawMessage` | Objeto JSON bruto com sinalizadores de recursos habilitados para a conta. |
| `FreeTrialExpiresAt` | `string` | Data e hora de término do período gratuito de avaliação, se ativo. |
| `GettingStartedGuideProjects` | `[]GettingStartedGuideProject` | Projetos de guia inicial criados durante a introdução à plataforma. |
| `HasAcceptedSupportAssistantTerms` | `*bool` | Registra se o usuário aceitou os termos do assistente de suporte. |
| `HasMagicNumber` | `bool` | Aponta se um número mágico de autenticação está configurado na conta. |
| `HasPassword` | `bool` | Mostra se a conta possui senha própria cadastrada. |
| `HasStartedATrial` | `bool` | Registra se o usuário já iniciou algum período de teste pago. |
| `IsCelebrationsEnabled` | `bool` | Controla se animações de celebração aparecem ao atingir metas. |
| `IsDeleted` | `bool` | Aponta se a conta foi marcada como excluída. |
| `IsOnboarded` | `*bool` | Informa se o fluxo individual de boas-vindas foi concluído. |
| `IsPremium` | `bool` | Mostra se a conta possui assinatura paga ativa. |
| `IsTeamOnboarded` | `*bool` | Informa se o fluxo de introdução em equipe foi concluído. |
| `JoinableWorkspace` | `json.RawMessage` | Metadados opcionais em JSON bruto de um workspace ao qual o usuário pode ingressar. |
| `JoinedAt` | `string` | Data e hora de criação da conta no formato RFC 3339. |
| `Karma` | `Decimal` | Pontuação atual de karma acumulada pelo usuário. |
| `KarmaTrend` | `string` | Tendência recente do karma, podendo ser "up", "down" ou "-". |
| `Lang` | `string` | Código de idioma configurado para a interface, como "pt_BR" ou "en". |
| `MFAEnabled` | `bool` | Mostra se a autenticação em dois fatores está ativada. |
| `NextWeek` | `int` | Dia da semana (1 a 7) usado ao interpretar o atalho "próxima semana". |
| `OnboardedDatedTasksCreated` | `*bool` | Marca o cumprimento da etapa de criar tarefas com data no onboarding. |
| `OnboardedDesktopAccessed` | `*bool` | Marca se o aplicativo desktop foi acessado durante o onboarding. |
| `OnboardedDesktopSkipped` | `*bool` | Marca se o passo do aplicativo desktop foi pulado no onboarding. |
| `OnboardedMobileAccessed` | `*bool` | Marca se o aplicativo móvel foi acessado durante o onboarding. |
| `OnboardedTasksCompleted` | `*bool` | Marca se a etapa de concluir tarefas foi realizada no onboarding. |
| `OnboardingCompleted` | `bool` | Informa se todo o processo inicial de configuração foi finalizado. |
| `OnboardingInitiated` | `bool` | Registra se o processo inicial de configuração chegou a ser disparado. |
| `OnboardingLevel` | `string` | Nível de experiência informado no onboarding: "beginner", "intermediate" ou "pro". |
| `OnboardingPersona` | `string` | Perfil de uso selecionado pelo usuário durante o onboarding. |
| `OnboardingRole` | `string` | Função profissional escolhida durante o onboarding. |
| `OnboardingStarted` | `bool` | Registra se o usuário efetivamente iniciou as etapas de onboarding. |
| `OnboardingTeamMode` | `*bool` | Mostra se o modo de onboarding voltado para equipes foi ativado. |
| `OnboardingUseCases` | `[]string` | Lista de casos de uso marcados pelo usuário no onboarding. |
| `PremiumStatus` | `string` | Situação detalhada do plano pago da conta. |
| `PremiumUntil` | `string` | Data e hora de expiração da assinatura paga, quando definida. |
| `ShareLimit` | `int` | Limite máximo de colaboradores permitidos em projetos compartilhados. |
| `SortOrder` | `int` | Ordenação padrão dos projetos na interface, aceitando 0 ou 1. |
| `StartDay` | `int` | Primeiro dia da semana considerado no calendário (1 a 7). |
| `StartPage` | `string` | Tela inicial aberta automaticamente ao entrar no Todoist. |
| `Status` | `*UserStatus` | Mensagem de status atual e pausas ativas do usuário, se configuradas. |
| `TeamOnboardedProjectCreated` | `*bool` | Registra se o usuário criou um projeto durante o onboarding de equipe. |
| `TeamOnboardedTeammateInvited` | `*bool` | Registra se o usuário convidou colegas durante o onboarding de equipe. |
| `TeamOnboardedTemplateCreated` | `*bool` | Registra se o usuário criou um modelo durante o onboarding de equipe. |
| `TeamOnboardedToolkitAccessed` | `*bool` | Registra se o kit de ferramentas de equipe foi acessado no onboarding. |
| `TeamOnboardedVariant` | `string` | Variante de experimento atribuída ao usuário no onboarding de equipe. |
| `TeamOnboardedWorkspaceID` | `string` | Identificador do workspace associado ao onboarding de equipe. |
| `ThemeAppearance` | `string` | Aparência escolhida para a interface: "light", "dark" ou "system". |
| `ThemeID` | `string` | Identificador do tema visual ativo na conta. |
| `TZInfo` | `TimezoneInfo` | Configuração completa de fuso horário da conta. |
| `UrgentReminderDevice` | `*UrgentReminderDevice` | Aparelho móvel cadastrado para receber lembretes urgentes. |
| `VerificationStatus` | `string` | Estado de verificação da conta: "unverified", "verified", "blocked" ou "legacy". |
| `WebsocketURL` | `string` | Endereço interno usado pelo Todoist para atualizações em tempo real. |
| `WeekendStartDay` | `int` | Dia da semana (1 a 7) que marca o início do fim de semana. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
user, _, err := client.User.Get(ctx)
if err != nil {
	return err
}
fmt.Println(user.FullName, user.Email)
```

### User.ProductivityStats

Retorna o histórico de tarefas concluídas por dia e por semana, além das metas, sequências ativas e pontuação de karma da conta.

**Quando usar:** Adequada para painéis de acompanhamento pessoal ou relatórios semanais de produtividade da equipe.

**Rota da API:** `GET /api/v1/tasks/completed/stats`

```go
func (s *UserService) ProductivityStats(ctx context.Context) (ProductivityStatsResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |

**Retorno:** `(ProductivityStatsResponse, *Response, error)`. Devolve as estatísticas consolidadas de produtividade, os metadados da resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CompletedCount` | `int` | Total acumulado de tarefas concluídas na conta. |
| `DaysItems` | `[]DailyCompletionItem` | Contagem de tarefas concluídas agrupada por dia. |
| `WeekItems` | `[]WeeklyCompletionItem` | Contagem de tarefas concluídas agrupada por semana. |
| `Goals` | `GoalsSettings` | Configurações de metas diárias e semanais junto às sequências. |
| `Karma` | `Decimal` | Pontuação atual de Karma da pessoa. |
| `KarmaLastUpdate` | `Decimal` | Diferença aplicada na atualização mais recente do Karma. |
| `KarmaTrend` | `string` | Tendência recente da pontuação: subindo ("up"), caindo ("down") ou estável ("-"). |
| `KarmaGraphData` | `[]GraphPoint` | Série histórica de pontos usada no gráfico de Karma. |
| `KarmaUpdateReasons` | `[]KarmaUpdateReasonEntry` | Histórico recente com os motivos de ganho ou perda de pontos. |
| `ProjectColors` | `map[string]string` | Mapa que liga cada ID de projeto ao nome da sua cor. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
stats, _, err := client.User.ProductivityStats(ctx)
if err != nil {
	return err
}
fmt.Println(stats.CompletedCount, stats.Karma)
```

### User.UpdateNotificationSetting

Ativa ou silencia um tipo específico de notificação em um canal da conta, como e-mail ou notificação push.

**Quando usar:** Serve para sincronizar preferências de alerta a partir de uma tela de configurações própria sem obrigar a pessoa a abrir o aplicativo do Todoist.

**Rota da API:** `PUT /api/v1/notification_setting`

```go
func (s *UserService) UpdateNotificationSetting(ctx context.Context, params NotificationSettingUpdate) (map[string]map[string]bool, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `params.NotificationType` | `string` | Sim | Nome obrigatório do evento de notificação a configurar. |
| `params.Service` | `ReminderServiceChannel` | Sim | Canal obrigatório onde a preferência vale, como "email" ou "push". |
| `params.DontNotify` | `bool` | Sim | Quando verdadeiro, desativa os alertas para a combinação informada de evento e canal. |

**Retorno:** `(map[string]map[string]bool, *Response, error)`. Devolve o mapa atualizado de preferências por evento e canal, os metadados da resposta HTTP e um eventual erro.

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
prefs, _, err := client.User.UpdateNotificationSetting(ctx, todoist.NotificationSettingUpdate{
	NotificationType: "item_assigned",
	Service:          todoist.ReminderServiceEmail,
	DontNotify:       true,
})
if err != nil {
	return err
}
fmt.Println(len(prefs))
```

