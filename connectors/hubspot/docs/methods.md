# Referência de métodos do HubSpot SDK para Go

SDK da Promovaweb para você integrar a HubSpot no seu sistema desenvolvido em Go.

## Sumário

- [Associations](#associations)
  - [`Associations.All`](#associationsall): Percorre todas as páginas de associações de um registro de origem para um tipo de objeto destino.
  - [`Associations.BatchArchive`](#associationsbatcharchive): Remove em lote associações entre pares de objetos do CRM em chamada única (não repete em falha).
  - [`Associations.BatchCreate`](#associationsbatchcreate): Cria em lote associações tipadas com rótulos entre objetos do CRM (sem repetição automática em falha).
  - [`Associations.BatchRead`](#associationsbatchread): Lê em lote as associações de vários registros de origem para um tipo destino (somente leitura, com retry automático).
  - [`Associations.Create`](#associationscreate): Cria um ou mais vínculos tipados (com rótulos específicos) entre dois registros do CRM em chamada única.
  - [`Associations.CreateDefault`](#associationscreatedefault): Cria a associação padrão (sem rótulo customizado) entre dois registros do CRM sem repetição automática.
  - [`Associations.Delete`](#associationsdelete): Remove todas as associações existentes entre dois registros do CRM em chamada única não repetida.
  - [`Associations.List`](#associationslist): Lista uma página de registros associados a partir de um objeto de origem.
  - [`Associations.ListLabels`](#associationslistlabels): Lista todas as definições de tipos e rótulos de associação disponíveis entre dois tipos de objeto.
- [Files](#files)
  - [`Files.Delete`](#filesdelete): Exclui um arquivo do File Manager da HubSpot sem repetição automática.
  - [`Files.Get`](#filesget): Consulta os metadados de um arquivo específico no File Manager pelo ID.
  - [`Files.GetSignedURL`](#filesgetsignedurl): Gera uma URL assinada temporária para download de um arquivo privado (encapsulada em Secret para não vazar em logs).
  - [`Files.Search`](#filessearch): Busca arquivos no File Manager por pasta, nome, extensão, tipo ou datas e retorna uma página.
  - [`Files.SearchAll`](#filessearchall): Itera por todas as páginas de arquivos que correspondem aos filtros informados.
  - [`Files.Update`](#filesupdate): Atualiza metadados editáveis de um arquivo (nome, pasta, acesso ou expiração) em chamada única.
  - [`Files.Upload`](#filesupload): Envia um arquivo em streaming via multipart/form-data sem carregar todo o conteúdo em memória (sem retry automático).
- [Notes](#notes)
  - [`Notes.All`](#notesall): Itera por todas as páginas de notas (ou do objeto fixado em Contacts, Companies, Deals e Tickets).
  - [`Notes.Archive`](#notesarchive): Move uma nota (ou registro do atalho tipado) para a lixeira sem repetição automática.
  - [`Notes.BatchArchive`](#notesbatcharchive): Arquiva até 100 notas (ou registros do atalho tipado) em uma chamada sem retry.
  - [`Notes.BatchCreate`](#notesbatchcreate): Cria até 100 notas (ou registros do atalho tipado) em uma única chamada não repetida.
  - [`Notes.BatchRead`](#notesbatchread): Lê até 100 notas (ou registros do atalho tipado) por ID ou propriedade única em uma chamada (com retry automático).
  - [`Notes.BatchUpdate`](#notesbatchupdate): Atualiza até 100 notas (ou registros do atalho tipado) em uma única chamada não repetida.
  - [`Notes.BatchUpsert`](#notesbatchupsert): Cria ou atualiza até 100 registros do atalho tipado por propriedade única em uma chamada sem retry.
  - [`Notes.Create`](#notescreate): Cria uma nova nota (ou registro do atalho tipado) sem repetição automática.
  - [`Notes.GDPRDelete`](#notesgdprdelete): Exclui permanentemente um registro do atalho tipado em conformidade com GDPR/LGPD (irreversível e sem retry).
  - [`Notes.Get`](#notesget): Consulta uma nota (ou registro do atalho tipado) por ID ou propriedade única.
  - [`Notes.List`](#noteslist): Lista uma página de notas (ou registros do atalho tipado) com cursor.
  - [`Notes.Merge`](#notesmerge): Funde dois registros do atalho tipado em um único sobrevivente. Ação irreversível que nunca repete sozinha.
  - [`Notes.Search`](#notessearch): Executa uma busca filtrada no atalho tipado (POST somente leitura, com retry automático).
  - [`Notes.SearchAll`](#notessearchall): Itera por todos os resultados de uma busca no atalho tipado até o limite de 10.000 registros.
  - [`Notes.Update`](#notesupdate): Atualiza propriedades de uma nota (ou registro do atalho tipado) sem repetição automática.
- [OAuth](#oauth)
  - [`OAuth.DeleteRefreshToken`](#oauthdeleterefreshtoken): Revoga permanentemente um refresh token OAuth 2.0 na HubSpot, mascarando o token em logs e erros.
  - [`OAuth.ExchangeToken`](#oauthexchangetoken): Troca um código de autorização OAuth 2.0 de uso único por access token e refresh token. Nunca repete sozinha e oculta credenciais em erros.
  - [`OAuth.GetAccessTokenInfo`](#oauthgetaccesstokeninfo): Consulta metadados, portal (HubID), usuário e escopos de um access token OAuth (o token é mascarado em logs e erros).
  - [`OAuth.GetRefreshTokenInfo`](#oauthgetrefreshtokeninfo): Consulta metadados, portal e escopos de um refresh token OAuth (o token é mascarado em logs e erros).
  - [`OAuth.RefreshToken`](#oauthrefreshtoken): Solicita um novo access token usando um refresh token OAuth 2.0. Nunca repete sozinha e oculta credenciais em erros.
- [Objects](#objects)
  - [`Objects.All`](#objectsall): Percorre todas as páginas de registros de qualquer tipo de objeto do CRM.
  - [`Objects.Archive`](#objectsarchive): Move um registro do CRM para a lixeira (soft delete), sem repetição automática.
  - [`Objects.BatchArchive`](#objectsbatcharchive): Arquiva até 100 registros do CRM na lixeira em uma única chamada não repetida.
  - [`Objects.BatchCreate`](#objectsbatchcreate): Cria até 100 registros do CRM em uma única chamada. Nunca repete sozinha; em HTTP 207 devolve BatchResult e ErrPartialSuccess.
  - [`Objects.BatchRead`](#objectsbatchread): Lê até 100 registros do CRM por ID ou propriedade única em uma única chamada (somente leitura, com retry automático).
  - [`Objects.BatchUpdate`](#objectsbatchupdate): Atualiza propriedades de até 100 registros do CRM em uma chamada. Nunca repete sozinha; em HTTP 207 devolve ErrPartialSuccess.
  - [`Objects.BatchUpsert`](#objectsbatchupsert): Cria ou atualiza até 100 registros do CRM com base em uma propriedade única (como email). Nunca repete sozinha; em HTTP 207 devolve ErrPartialSuccess.
  - [`Objects.Create`](#objectscreate): Cria um novo registro de qualquer tipo de objeto do CRM, opcionalmente já vinculado a outros objetos (sem repetição automática).
  - [`Objects.GDPRDelete`](#objectsgdprdelete): Exclui permanentemente um registro e seus dados em conformidade com GDPR/LGPD (ação irreversível e sem retry).
  - [`Objects.Get`](#objectsget): Consulta um registro do CRM por ID ou propriedade única (quando IDProperty é informado, o valor de id é mascarado em logs e erros).
  - [`Objects.List`](#objectslist): Lista uma página de registros de um tipo de objeto do CRM com cursor.
  - [`Objects.Merge`](#objectsmerge): Funde dois registros do CRM em um único registro principal. Ação irreversível que nunca repete sozinha.
  - [`Objects.Search`](#objectssearch): Executa uma consulta filtrada e ordenada na CRM Search API (POST somente leitura, com retry automático).
  - [`Objects.SearchAll`](#objectssearchall): Itera por todas as páginas de uma busca no CRM até o teto fixo de 10.000 registros (retorna ErrSearchLimitReached se houver mais).
  - [`Objects.Update`](#objectsupdate): Atualiza propriedades de um registro existente do CRM. Nunca repete sozinha; mascara id em logs quando IDProperty é usado.
- [Owners](#owners)
  - [`Owners.All`](#ownersall): Percorre todas as páginas de proprietários (usuários e filas) do CRM.
  - [`Owners.Get`](#ownersget): Consulta um proprietário do CRM pelo owner ID ou pelo user ID (quando IDProperty é "userId").
  - [`Owners.List`](#ownerslist): Lista uma página de proprietários do CRM, com filtro opcional por email ou arquivados.
- [Pipelines](#pipelines)
  - [`Pipelines.Create`](#pipelinescreate): Cria um novo funil (pipeline) com seus estágios iniciais para negócios, tickets ou objeto customizado (sem retry automático).
  - [`Pipelines.CreateStage`](#pipelinescreatestage): Adiciona um novo estágio a um pipeline existente em chamada única.
  - [`Pipelines.Delete`](#pipelinesdelete): Exclui um pipeline do CRM sem repetição automática.
  - [`Pipelines.DeleteStage`](#pipelinesdeletestage): Exclui um estágio de um pipeline do CRM sem repetição automática.
  - [`Pipelines.Get`](#pipelinesget): Consulta os detalhes e a lista ordenada de estágios de um pipeline específico.
  - [`Pipelines.List`](#pipelineslist): Lista todos os pipelines configurados para um tipo de objeto (como "deals" ou "tickets").
  - [`Pipelines.ListStages`](#pipelinesliststages): Lista todos os estágios pertencentes a um pipeline específico.
  - [`Pipelines.Update`](#pipelinesupdate): Atualiza parcialmente nome, ordem de exibição ou arquivamento de um pipeline sem retry.
  - [`Pipelines.UpdateStage`](#pipelinesupdatestage): Atualiza parcialmente rótulo, ordem, metadados ou arquivamento de um estágio de pipeline sem retry.
- [Properties](#properties)
  - [`Properties.Create`](#propertiescreate): Cria uma nova definição de propriedade customizada em um tipo de objeto do CRM. Nunca repete sozinha (o Type é imutável após a criação).
  - [`Properties.Delete`](#propertiesdelete): Arquiva (remove) uma definição de propriedade do CRM sem repetição automática.
  - [`Properties.Get`](#propertiesget): Consulta o esquema completo de uma propriedade do CRM pelo nome interno.
  - [`Properties.List`](#propertieslist): Lista todas as definições de propriedades de um tipo de objeto do CRM.
  - [`Properties.Update`](#propertiesupdate): Atualiza atributos editáveis (rótulo, descrição, opções, grupo ou visibilidade) de uma propriedade existente sem retry.
- [Webhooks](#webhooks)
  - [`Webhooks.CreateSubscription`](#webhookscreatesubscription): Cria uma nova assinatura de evento de webhook em um aplicativo HubSpot sem repetição automática.
  - [`Webhooks.DeleteSubscription`](#webhooksdeletesubscription): Exclui permanentemente uma assinatura de webhook do aplicativo (ação irreversível, sem retry).
  - [`Webhooks.GetSettings`](#webhooksgetsettings): Consulta a URL pública de destino e o limite de concorrência configurados para webhooks de um aplicativo.
  - [`Webhooks.ListSubscriptions`](#webhookslistsubscriptions): Lista todas as assinaturas de eventos de webhook configuradas em um aplicativo HubSpot.
  - [`Webhooks.UpdateSettings`](#webhooksupdatesettings): Atualiza a URL pública HTTPS de destino e o limite de concorrência de entrega de webhooks do aplicativo sem retry.
  - [`Webhooks.UpdateSubscription`](#webhooksupdatesubscription): Ativa ou pausa uma assinatura de webhook existente sem repetição automática.
- [Opções de configuração](#opções-de-configuração)
  - [`WithAPIVersions`](#withapiversions): Sobrescreve os segmentos de versão da API da HubSpot por domínio (numéricos como "v3" ou por data como "2026-03").
  - [`WithAccessToken`](#withaccesstoken): Configura autenticação Bearer com token de Private App, Project App ou OAuth 2.0.
  - [`WithAuth`](#withauth): Define um autenticador customizado aplicado em cada tentativa de requisição HTTP.
  - [`WithBaseURL`](#withbaseurl): Substitui o endereço base da API da HubSpot (exige HTTPS, salvo localhost em testes).
  - [`WithEnvironment`](#withenvironment): Seleciona o ambiente de execução da HubSpot (Production ou Sandbox).
  - [`WithHTTPClient`](#withhttpclient): Fornece um *http.Client base (copiado internamente sem alterar o original) para customizar transporte e TLS.
  - [`WithHeader`](#withheader): Adiciona um cabeçalho HTTP padrão em todas as requisições enviadas pelo cliente.
  - [`WithLogger`](#withlogger): Configura um *slog.Logger para registrar resumos em nível Debug sem expor cabeçalhos, corpos ou query strings.
  - [`WithMaxResponseBytes`](#withmaxresponsebytes): Limita o tamanho máximo em bytes aceito ao ler o corpo de uma resposta HTTP.
  - [`WithRetry`](#withretry): Define a política de novas tentativas para falhas temporárias em operações de leitura.
  - [`WithTimeout`](#withtimeout): Define o tempo máximo por tentativa HTTP (envio da requisição e leitura da resposta).
  - [`WithUserAgent`](#withuseragent): Sobrescreve o cabeçalho User-Agent padrão ("hubspot-sdk-go/<Version>") enviado nas requisições.
- [Webhooks](#webhooks)
  - [`ParseWebhookEvents`](#parsewebhookevents): Valida a assinatura v3 do webhook da HubSpot e decodifica o array JSON de eventos recebidos.
  - [`VerifyWebhookSignatureV2`](#verifywebhooksignaturev2): Valida a assinatura legada X-HubSpot-Signature (v2) em tempo constante usando SHA-256.
  - [`VerifyWebhookSignatureV3`](#verifywebhooksignaturev3): Valida a assinatura X-HubSpot-Signature-v3 (HMAC-SHA256) em tempo constante e rejeita timestamps fora da janela de replay.
  - [`WithWebhookClock`](#withwebhookclock): Injeta uma função de relógio usada na checagem de validade do timestamp do webhook.
  - [`WithWebhookRequestURL`](#withwebhookrequesturl): Sobrescreve a URL pública completa considerada na verificação de assinatura de webhooks.
  - [`WithWebhookTolerance`](#withwebhooktolerance): Ajusta a janela máxima de idade aceita para o timestamp do webhook v3 (padrão de 5 minutos).
- [Funções auxiliares](#funções-auxiliares)
  - [`APIKeyHeader`](#apikeyheader): Cria um autenticador que envia uma chave em um cabeçalho HTTP específico.
  - [`APIKeyQuery`](#apikeyquery): Cria um autenticador que anexa uma chave como parâmetro de query na URL.
  - [`BasicAuth`](#basicauth): Cria um autenticador HTTP Basic para requisições que passam por proxies autenticados.
  - [`BearerAuth`](#bearerauth): Cria um autenticador que envia o cabeçalho Authorization no formato Bearer.
  - [`DefaultAPIVersions`](#defaultapiversions): Retorna a estrutura APIVersions preenchida com as versões estáveis padrão de cada domínio (v3, v4 e v1).
  - [`DefaultRetryPolicy`](#defaultretrypolicy): Retorna a política padrão de novas tentativas (até 3 tentativas com backoff exponencial de 200ms a 5s).
  - [`NewClient`](#newclient): Constrói um cliente HubSpot pronto para uso concorrente a partir das opções informadas.
  - [`NewClientFromEnv`](#newclientfromenv): Constrói um cliente lendo HUBSPOT_ACCESS_TOKEN, HUBSPOT_ENVIRONMENT, HUBSPOT_BASE_URL e HUBSPOT_TIMEOUT.
  - [`NewMemoryTokenStore`](#newmemorytokenstore): Cria um armazenamento em memória seguro para concorrência que guarda o token OAuth atual.
  - [`NewProperties`](#newproperties): Constrói um mapa Properties do CRM a partir de um map[string]string comum.
  - [`NewRefreshTokenSource`](#newrefreshtokensource): Cria uma fonte de tokens OAuth 2.0 segura para concorrência que renova o access token sob demanda com single-flight.
  - [`NewSecret`](#newsecret): Encapsula uma credencial sensível em Secret para impedir vazamento em logs, erros e JSON.
  - [`NoRetry`](#noretry): Retorna uma política que executa apenas uma tentativa por requisição, sem repetições automáticas.
  - [`ParseDecimal`](#parsedecimal): Valida e converte uma string numérica base 10 em Decimal exato (sem imprecisão de float64).
  - [`ParseEnvironment`](#parseenvironment): Normaliza e valida o nome de um ambiente HubSpot ("production" ou "sandbox").
  - [`TokenAuth`](#tokenauth): Cria um autenticador que obtém um Bearer token de um TokenSource a cada requisição e invalida o cache em HTTP 401.
- [Constantes e enums](#constantes-e-enums)
- [Erros exportados](#erros-exportados)

## Associations

Leitura, criação, remoção em lote e listagem de rótulos de vínculos entre objetos do CRM (Associations v4).

### Associations.All

Percorre todas as páginas de associações de um registro de origem para um tipo de objeto destino.

**Quando usar:** Use com for range quando precisar listar todos os vínculos sem controlar paginação manual.

**Rota da API:** Iterador Go que pagina Associations.List automaticamente.

```go
func (s *AssociationsService) All(ctx context.Context, objectType, id, toObjectType string, opts ListOptions) iter.Seq2[AssociationTarget, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `objectType` | `string` | Sim | Tipo do objeto de origem (por exemplo, "contacts" ou "deals"). |
| `id` | `string` | Sim | Identificador do registro de origem. |
| `toObjectType` | `string` | Sim | Tipo do objeto destino vinculado (por exemplo, "companies"). |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (até 100 na maioria das rotas). |
| `opts.After` | `string` | Não | Cursor devolvido em Page.NextCursor na página anterior. |

**Retorno:** `iter.Seq2[AssociationTarget, error]`. Devolve iter.Seq2[AssociationTarget, error] emitindo cada registro associado.

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
for target, err := range client.Associations.All(ctx, "contacts", "101", "companies", hubspot.ListOptions{Limit: 100}) {
	if err != nil {
		return err
	}
	fmt.Println(target.ToObjectID)
}
```

### Associations.BatchArchive

Remove em lote associações entre pares de objetos do CRM em chamada única (não repete em falha).

**Quando usar:** Use para desvincular vários pares de registros de uma vez; trate ErrPartialSuccess em HTTP 207.

**Rota da API:** `POST /crm/v4/associations/{fromType}/{toType}/batch/archive`

```go
func (s *AssociationsService) BatchArchive(ctx context.Context, fromType, toType string, params BatchArchiveAssociationsParams) (BatchResult[json.RawMessage], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `fromType` | `string` | Sim | Tipo do objeto de origem. |
| `toType` | `string` | Sim | Tipo do objeto destino. |
| `params.Inputs.From.ID` | `string` | Sim | Identificador do registro no CRM. |
| `params.Inputs.To.ID` | `string` | Sim | Identificador do registro no CRM. |

**Retorno:** `(BatchResult[json.RawMessage], *Response, error)`. Devolve BatchResult[json.RawMessage] (vazio em HTTP 204 ou com erros parciais em HTTP 207).

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Status` | `string` | Estado final do lote ("COMPLETE", "PENDING", etc.). |
| `Results` | `[]T` | Itens processados com sucesso devolvidos pelo servidor. |
| `NumErrors` | `int` | Quantidade de itens com falha em respostas HTTP 207. |
| `Errors` | `[]BatchError` | Lista de falhas individuais em respostas HTTP 207. |
| `RequestedAt` | `time.Time` | Instante em que o lote foi solicitado. |
| `StartedAt` | `time.Time` | Instante em que a HubSpot iniciou o processamento. |
| `CompletedAt` | `time.Time` | Instante em que a HubSpot concluiu o processamento. |
| `Links` | `map[string]string` | URLs relacionadas retornadas pela HubSpot. |

**Erros para tratar:**

- `ErrPartialSuccess`: Parte dos pares falhou em HTTP 207. Inspecione BatchResult.Errors para reprocessar apenas as falhas.
- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
res, _, err := client.Associations.BatchArchive(ctx, "contacts", "companies", hubspot.BatchArchiveAssociationsParams{
	Inputs: []hubspot.BatchArchiveAssociationInput{
		{From: hubspot.ObjectIDRef{ID: "101"}, To: []hubspot.ObjectIDRef{{ID: "202"}}},
	},
})
if err != nil {
	return err
}
fmt.Println(res.Status)
```

### Associations.BatchCreate

Cria em lote associações tipadas com rótulos entre objetos do CRM (sem repetição automática em falha).

**Quando usar:** Use ao vincular dezenas de contatos a empresas ou negócios em uma única requisição.

**Rota da API:** `POST /crm/v4/associations/{fromType}/{toType}/batch/create`

```go
func (s *AssociationsService) BatchCreate(ctx context.Context, fromType, toType string, params BatchCreateAssociationsParams) (BatchResult[AssociationRecord], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `fromType` | `string` | Sim | Tipo do objeto de origem. |
| `toType` | `string` | Sim | Tipo do objeto destino. |
| `params.Inputs.From.ID` | `string` | Sim | Identificador do registro no CRM. |
| `params.Inputs.To.ID` | `string` | Sim | Identificador do registro no CRM. |
| `params.Inputs.Types.AssociationCategory` | `string` | Sim | Categoria do vínculo ("HUBSPOT_DEFINED", "USER_DEFINED" ou "INTEGRATOR_DEFINED"). |
| `params.Inputs.Types.AssociationTypeID` | `int64` | Sim | Identificador numérico do tipo de associação. |

**Retorno:** `(BatchResult[AssociationRecord], *Response, error)`. Devolve BatchResult[AssociationRecord] com os vínculos criados e eventuais erros parciais.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Status` | `string` | Estado final do lote ("COMPLETE", "PENDING", etc.). |
| `Results` | `[]T` | Itens processados com sucesso devolvidos pelo servidor. |
| `NumErrors` | `int` | Quantidade de itens com falha em respostas HTTP 207. |
| `Errors` | `[]BatchError` | Lista de falhas individuais em respostas HTTP 207. |
| `RequestedAt` | `time.Time` | Instante em que o lote foi solicitado. |
| `StartedAt` | `time.Time` | Instante em que a HubSpot iniciou o processamento. |
| `CompletedAt` | `time.Time` | Instante em que a HubSpot concluiu o processamento. |
| `Links` | `map[string]string` | URLs relacionadas retornadas pela HubSpot. |

**Erros para tratar:**

- `ErrPartialSuccess`: Alguns vínculos do lote falharam em HTTP 207. Leia BatchResult.Errors para identificar os itens rejeitados.
- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
res, _, err := client.Associations.BatchCreate(ctx, "contacts", "companies", hubspot.BatchCreateAssociationsParams{
	Inputs: []hubspot.BatchCreateAssociationInput{
		{
			From:  hubspot.ObjectIDRef{ID: "101"},
			To:    hubspot.ObjectIDRef{ID: "202"},
			Types: []hubspot.AssociationSpec{{AssociationCategory: "HUBSPOT_DEFINED", AssociationTypeID: 1}},
		},
	},
})
if err != nil {
	return err
}
fmt.Println(len(res.Results))
```

### Associations.BatchRead

Lê em lote as associações de vários registros de origem para um tipo destino (somente leitura, com retry automático).

**Quando usar:** Use para buscar de uma só vez os vínculos de vários contatos ou negócios sem fazer uma chamada por ID.

**Rota da API:** `POST /crm/v4/associations/{fromType}/{toType}/batch/read`

```go
func (s *AssociationsService) BatchRead(ctx context.Context, fromType, toType string, params BatchReadAssociationsParams) (BatchResult[BatchReadAssociationResult], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `fromType` | `string` | Sim | Tipo do objeto de origem. |
| `toType` | `string` | Sim | Tipo do objeto destino. |
| `params.Inputs.ID` | `string` | Sim | Identificador do registro de origem no CRM. |
| `params.Inputs.After` | `string` | Não | Cursor de paginação opcional quando o objeto possui muitas associações. |

**Retorno:** `(BatchResult[BatchReadAssociationResult], *Response, error)`. Devolve BatchResult[BatchReadAssociationResult] com os destinos encontrados por registro de origem.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Status` | `string` | Estado final do lote ("COMPLETE", "PENDING", etc.). |
| `Results` | `[]T` | Itens processados com sucesso devolvidos pelo servidor. |
| `NumErrors` | `int` | Quantidade de itens com falha em respostas HTTP 207. |
| `Errors` | `[]BatchError` | Lista de falhas individuais em respostas HTTP 207. |
| `RequestedAt` | `time.Time` | Instante em que o lote foi solicitado. |
| `StartedAt` | `time.Time` | Instante em que a HubSpot iniciou o processamento. |
| `CompletedAt` | `time.Time` | Instante em que a HubSpot concluiu o processamento. |
| `Links` | `map[string]string` | URLs relacionadas retornadas pela HubSpot. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
res, _, err := client.Associations.BatchRead(ctx, "contacts", "companies", hubspot.BatchReadAssociationsParams{
	Inputs: []hubspot.BatchReadAssociationInput{{ID: "101"}, {ID: "102"}},
})
if err != nil {
	return err
}
fmt.Println(len(res.Results))
```

### Associations.Create

Cria um ou mais vínculos tipados (com rótulos específicos) entre dois registros do CRM em chamada única.

**Quando usar:** Use quando o relacionamento exige um rótulo explícito (como "Decisor" ou "Empresa Principal").

**Rota da API:** `PUT /crm/v4/objects/{fromType}/{fromID}/associations/{toType}/{toID}`

```go
func (s *AssociationsService) Create(ctx context.Context, fromType, fromID, toType, toID string, types []AssociationSpec) (AssociationRecord, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `fromType` | `string` | Sim | Tipo do objeto de origem. |
| `fromID` | `string` | Sim | ID do registro de origem. |
| `toType` | `string` | Sim | Tipo do objeto destino. |
| `toID` | `string` | Sim | ID do registro destino. |
| `types.AssociationCategory` | `string` | Sim | Categoria do vínculo ("HUBSPOT_DEFINED", "USER_DEFINED" ou "INTEGRATOR_DEFINED"). |
| `types.AssociationTypeID` | `int64` | Sim | Identificador numérico do tipo de associação. |

**Retorno:** `(AssociationRecord, *Response, error)`. Devolve AssociationRecord com os rótulos aplicados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `FromObjectTypeID` | `string` | Identificador do tipo do objeto de origem. |
| `FromObjectID` | `string` | Identificador do registro de origem. |
| `ToObjectTypeID` | `string` | Identificador do tipo do objeto destino. |
| `ToObjectID` | `string` | Identificador do registro destino. |
| `Labels` | `[]string` | Lista de rótulos aplicados entre os dois registros. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
rec, _, err := client.Associations.Create(ctx, "contacts", "101", "companies", "202", []hubspot.AssociationSpec{
	{AssociationCategory: "HUBSPOT_DEFINED", AssociationTypeID: 1},
})
if err != nil {
	return err
}
fmt.Println(rec.FromObjectID, rec.ToObjectID)
```

### Associations.CreateDefault

Cria a associação padrão (sem rótulo customizado) entre dois registros do CRM sem repetição automática.

**Quando usar:** Use quando basta ligar dois registros sem informar AssociationTypeID manualmente.

**Rota da API:** `PUT /crm/v4/objects/{fromType}/{fromID}/associations/default/{toType}/{toID}`

```go
func (s *AssociationsService) CreateDefault(ctx context.Context, fromType, fromID, toType, toID string) (BatchResult[DefaultAssociationItem], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `fromType` | `string` | Sim | Tipo do objeto de origem. |
| `fromID` | `string` | Sim | ID do registro de origem. |
| `toType` | `string` | Sim | Tipo do objeto destino. |
| `toID` | `string` | Sim | ID do registro destino. |

**Retorno:** `(BatchResult[DefaultAssociationItem], *Response, error)`. Devolve BatchResult[DefaultAssociationItem] confirmando o vínculo padrão criado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Status` | `string` | Estado final do lote ("COMPLETE", "PENDING", etc.). |
| `Results` | `[]T` | Itens processados com sucesso devolvidos pelo servidor. |
| `NumErrors` | `int` | Quantidade de itens com falha em respostas HTTP 207. |
| `Errors` | `[]BatchError` | Lista de falhas individuais em respostas HTTP 207. |
| `RequestedAt` | `time.Time` | Instante em que o lote foi solicitado. |
| `StartedAt` | `time.Time` | Instante em que a HubSpot iniciou o processamento. |
| `CompletedAt` | `time.Time` | Instante em que a HubSpot concluiu o processamento. |
| `Links` | `map[string]string` | URLs relacionadas retornadas pela HubSpot. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
res, _, err := client.Associations.CreateDefault(ctx, "contacts", "101", "companies", "202")
if err != nil {
	return err
}
fmt.Println(res.Status)
```

### Associations.Delete

Remove todas as associações existentes entre dois registros do CRM em chamada única não repetida.

**Quando usar:** Use para desvincular completamente um par de registros.

**Rota da API:** `DELETE /crm/v4/objects/{fromType}/{fromID}/associations/{toType}/{toID}`

```go
func (s *AssociationsService) Delete(ctx context.Context, fromType, fromID, toType, toID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `fromType` | `string` | Sim | Tipo do objeto de origem. |
| `fromID` | `string` | Sim | ID do registro de origem. |
| `toType` | `string` | Sim | Tipo do objeto destino. |
| `toID` | `string` | Sim | ID do registro destino. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando a remoção dos vínculos.

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
if _, err := client.Associations.Delete(ctx, "contacts", "101", "companies", "202"); err != nil {
	return err
}
```

### Associations.List

Lista uma página de registros associados a partir de um objeto de origem.

**Quando usar:** Use para paginação controlada por cursor dos vínculos de um registro.

**Rota da API:** `GET /crm/v4/objects/{objectType}/{id}/associations/{toObjectType}`

```go
func (s *AssociationsService) List(ctx context.Context, objectType, id, toObjectType string, opts ListOptions) (Page[AssociationTarget], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `objectType` | `string` | Sim | Tipo do objeto de origem. |
| `id` | `string` | Sim | ID do registro de origem. |
| `toObjectType` | `string` | Sim | Tipo do objeto destino. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (até 100 na maioria das rotas). |
| `opts.After` | `string` | Não | Cursor devolvido em Page.NextCursor na página anterior. |

**Retorno:** `(Page[AssociationTarget], *Response, error)`. Devolve Page[AssociationTarget] com os destinos e cursor da próxima página.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Results` | `[]T` | Recursos retornados nesta página. |
| `Paging` | `*Paging` | Links e cursores para navegar entre páginas. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
page, _, err := client.Associations.List(ctx, "contacts", "101", "companies", hubspot.ListOptions{Limit: 50})
if err != nil {
	return err
}
fmt.Println(len(page.Results))
```

### Associations.ListLabels

Lista todas as definições de tipos e rótulos de associação disponíveis entre dois tipos de objeto.

**Quando usar:** Use para descobrir os valores válidos de AssociationCategory e AssociationTypeID antes de criar vínculos rotulados.

**Rota da API:** `GET /crm/associations/v4/{fromType}/{toType}/labels`

```go
func (s *AssociationsService) ListLabels(ctx context.Context, fromType, toType string) ([]AssociationType, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `fromType` | `string` | Sim | Tipo do objeto de origem. |
| `toType` | `string` | Sim | Tipo do objeto destino. |

**Retorno:** `([]AssociationType, *Response, error)`. Devolve a lista de AssociationType disponíveis para o par informado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Category` | `string` | Categoria da associação ("HUBSPOT_DEFINED", "USER_DEFINED" ou "INTEGRATOR_DEFINED"). |
| `TypeID` | `int64` | Identificador numérico do tipo de associação. |
| `Label` | `*string` | Rótulo legível opcional (vazio nos vínculos padrão sem rótulo). |
| `FromObjectTypeID` | `string` | Identificador opcional do tipo de objeto de origem. |
| `ToObjectTypeID` | `string` | Identificador opcional do tipo de objeto destino. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
labels, _, err := client.Associations.ListLabels(ctx, "contacts", "companies")
if err != nil {
	return err
}
fmt.Println(len(labels))
```

## Files

Envio em streaming, busca, metadados, atualização, exclusão e geração de URLs assinadas temporárias no File Manager (Files v3).

### Files.Delete

Exclui um arquivo do File Manager da HubSpot sem repetição automática.

**Quando usar:** Use para remover definitivamente um arquivo armazenado que não deve mais ficar disponível.

**Rota da API:** `DELETE /files/v3/files/{id}`

```go
func (s *FilesService) Delete(ctx context.Context, id string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `id` | `string` | Sim | Identificador numérico em texto do arquivo na HubSpot. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando a exclusão do arquivo.

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
if _, err := client.Files.Delete(ctx, "file_exemplo_001"); err != nil {
	return err
}
```

### Files.Get

Consulta os metadados de um arquivo específico no File Manager pelo ID.

**Quando usar:** Use para verificar tamanho, caminho, nível de acesso ou expiração de um arquivo já enviado.

**Rota da API:** `GET /files/v3/files/{id}`

```go
func (s *FilesService) Get(ctx context.Context, id string, params FileGetParams) (File, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `id` | `string` | Sim | Identificador do arquivo na HubSpot. |
| `params.Properties` | `[]string` | Não | Lista de propriedades do arquivo a incluir. |

**Retorno:** `(File, *Response, error)`. Devolve File com os metadados do arquivo.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador numérico em texto do arquivo. |
| `Name` | `string` | Nome do arquivo sem extensão. |
| `Path` | `string` | Caminho completo do arquivo no File Manager. |
| `Size` | `int64` | Tamanho do arquivo em bytes. |
| `Type` | `string` | Categoria do arquivo na HubSpot (como "IMG" ou "DOCUMENT"). |
| `Extension` | `string` | Extensão do arquivo (como "pdf" ou "png"). |
| `DefaultHostingURL` | `string` | URL padrão de hospedagem no CDN. |
| `URL` | `string` | URL principal de acesso ao arquivo. |
| `IsUsableInContent` | `bool` | Indica se o arquivo pode ser embutido em CMS e emails. |
| `AllowsAnonymousAccess` | `bool` | Indica se o arquivo pode ser acessado sem autenticação. |
| `Access` | `string` | Nível de visibilidade do arquivo (PRIVATE, PUBLIC_INDEXABLE, etc.). |
| `ParentFolderID` | `string` | ID da pasta que contém o arquivo. |
| `Encoding` | `string` | Codificação de texto detectada, quando aplicável. |
| `FileMD5` | `string` | Hash MD5 do arquivo reportado pela HubSpot. |
| `SourceGroup` | `string` | Grupo de origem do arquivo. |
| `Width` | `int` | Largura da imagem em pixels, quando aplicável. |
| `Height` | `int` | Altura da imagem em pixels, quando aplicável. |
| `ExpiresAt` | `int64` | Timestamp Unix em milissegundos de expiração do arquivo. |
| `CreatedAt` | `time.Time` | Data e hora de envio do arquivo. |
| `UpdatedAt` | `time.Time` | Data e hora da última atualização. |
| `Archived` | `bool` | Indica se o arquivo está arquivado. |
| `ArchivedAt` | `*time.Time` | Data e hora do arquivamento, quando aplicável. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
f, _, err := client.Files.Get(ctx, "file_exemplo_001", hubspot.FileGetParams{Properties: []string{"name", "path"}})
if err != nil {
	return err
}
fmt.Println(f.Name, f.Access)
```

### Files.GetSignedURL

Gera uma URL assinada temporária para download de um arquivo privado (encapsulada em Secret para não vazar em logs).

**Quando usar:** Use para entregar acesso temporário a anexos privados sem torná-los públicos no File Manager.

**Rota da API:** `GET /files/v3/files/{id}/signed-url`

```go
func (s *FilesService) GetSignedURL(ctx context.Context, id string, params SignedURLParams) (SignedURL, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `id` | `string` | Sim | Identificador do arquivo privado na HubSpot. |
| `params.Size` | `string` | Não | Tamanho opcional de redimensionamento de imagem ("thumb", "medium", "high" ou "preview"). |
| `params.ExpirationSeconds` | `int64` | Não | Tempo de validade do link em segundos. |
| `params.Upscale` | `*bool` | Não | Quando true, permite ampliar imagens menores que o preset escolhido. |

**Retorno:** `(SignedURL, *Response, error)`. Devolve SignedURL contendo a URL protegida em Secret e o horário de expiração.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `URL` | `Secret` | Link temporário de download encapsulado em Secret. |
| `ExpiresAt` | `time.Time` | Data e hora em que o link temporário expira. |
| `Name` | `string` | Nome do arquivo. |
| `Extension` | `string` | Extensão do arquivo. |
| `Type` | `string` | Categoria do arquivo na HubSpot. |
| `Size` | `int64` | Tamanho do arquivo em bytes. |
| `Height` | `int` | Altura da imagem em pixels, quando aplicável. |
| `Width` | `int` | Largura da imagem em pixels, quando aplicável. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
signed, _, err := client.Files.GetSignedURL(ctx, "file_exemplo_001", hubspot.SignedURLParams{ExpirationSeconds: 300})
if err != nil {
	return err
}
fmt.Println(signed.ExpiresAt, signed.URL.String())
```

### Files.Search

Busca arquivos no File Manager por pasta, nome, extensão, tipo ou datas e retorna uma página.

**Quando usar:** Use para localizar arquivos existentes com controle manual de paginação.

**Rota da API:** `GET /files/v3/files/search`

```go
func (s *FilesService) Search(ctx context.Context, params FileSearchParams) (Page[File], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `params.Properties` | `[]string` | Não | Propriedades de arquivo a retornar em cada item. |
| `params.After` | `string` | Não | Cursor para avançar para a próxima página. |
| `params.Before` | `string` | Não | Cursor para voltar à página anterior. |
| `params.Limit` | `int` | Não | Quantidade máxima de arquivos por página (até 100). |
| `params.Sort` | `[]string` | Não | Critérios de ordenação (por exemplo, "-createdAt"). |
| `params.IDs` | `[]string` | Não | Filtra por lista específica de IDs de arquivo. |
| `params.IDGte` | `string` | Não | Filtra arquivos com ID maior ou igual ao informado. |
| `params.IDLte` | `string` | Não | Filtra arquivos com ID menor ou igual ao informado. |
| `params.CreatedAt` | `string` | Não | Filtra pela data exata de criação. |
| `params.CreatedAtLte` | `string` | Não | Filtra arquivos criados até esta data. |
| `params.CreatedAtGte` | `string` | Não | Filtra arquivos criados a partir desta data. |
| `params.UpdatedAt` | `string` | Não | Filtra pela data exata de atualização. |
| `params.UpdatedAtLte` | `string` | Não | Filtra arquivos atualizados até esta data. |
| `params.UpdatedAtGte` | `string` | Não | Filtra arquivos atualizados a partir desta data. |
| `params.Name` | `string` | Não | Filtra pelo nome do arquivo. |
| `params.Path` | `string` | Não | Filtra pelo caminho exato no File Manager. |
| `params.ParentFolderIDs` | `[]string` | Não | Filtra por IDs de pastas contenedoras. |
| `params.Size` | `*int64` | Não | Filtra pelo tamanho exato em bytes. |
| `params.SizeGte` | `*int64` | Não | Filtra arquivos com tamanho maior ou igual em bytes. |
| `params.SizeLte` | `*int64` | Não | Filtra arquivos com tamanho menor ou igual em bytes. |
| `params.Height` | `*int` | Não | Filtra imagens pela altura exata em pixels. |
| `params.HeightGte` | `*int` | Não | Filtra imagens com altura mínima em pixels. |
| `params.HeightLte` | `*int` | Não | Filtra imagens com altura máxima em pixels. |
| `params.Width` | `*int` | Não | Filtra imagens pela largura exata em pixels. |
| `params.WidthGte` | `*int` | Não | Filtra imagens com largura mínima em pixels. |
| `params.WidthLte` | `*int` | Não | Filtra imagens com largura máxima em pixels. |
| `params.Encoding` | `string` | Não | Filtra pela codificação de texto. |
| `params.Type` | `string` | Não | Filtra pela categoria de arquivo na HubSpot. |
| `params.Extension` | `string` | Não | Filtra pela extensão do arquivo. |
| `params.URL` | `string` | Não | Filtra pela URL do arquivo. |
| `params.IsUsableInContent` | `*bool` | Não | Filtra por disponibilidade para uso em CMS e email. |
| `params.AllowsAnonymousAccess` | `*bool` | Não | Filtra por permissão de acesso anônimo. |
| `params.FileMD5` | `string` | Não | Filtra pelo checksum MD5 exato. |
| `params.ExpiresAt` | `string` | Não | Filtra pela data exata de expiração. |
| `params.ExpiresAtGte` | `string` | Não | Filtra arquivos que expiram a partir desta data. |
| `params.ExpiresAtLte` | `string` | Não | Filtra arquivos que expiram até esta data. |

**Retorno:** `(Page[File], *Response, error)`. Devolve Page[File] com os arquivos encontrados e cursor da próxima página.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Results` | `[]T` | Recursos retornados nesta página. |
| `Paging` | `*Paging` | Links e cursores para navegar entre páginas. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
page, _, err := client.Files.Search(ctx, hubspot.FileSearchParams{Extension: "pdf", Limit: 20})
if err != nil {
	return err
}
fmt.Println(len(page.Results))
```

### Files.SearchAll

Itera por todas as páginas de arquivos que correspondem aos filtros informados.

**Quando usar:** Use com for range para percorrer todo o resultado de uma busca no File Manager.

**Rota da API:** Iterador Go que pagina Files.Search automaticamente.

```go
func (s *FilesService) SearchAll(ctx context.Context, params FileSearchParams) iter.Seq2[File, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `params.Properties` | `[]string` | Não | Propriedades de arquivo a retornar em cada item. |
| `params.After` | `string` | Não | Cursor para avançar para a próxima página. |
| `params.Before` | `string` | Não | Cursor para voltar à página anterior. |
| `params.Limit` | `int` | Não | Quantidade máxima de arquivos por página (até 100). |
| `params.Sort` | `[]string` | Não | Critérios de ordenação (por exemplo, "-createdAt"). |
| `params.IDs` | `[]string` | Não | Filtra por lista específica de IDs de arquivo. |
| `params.IDGte` | `string` | Não | Filtra arquivos com ID maior ou igual ao informado. |
| `params.IDLte` | `string` | Não | Filtra arquivos com ID menor ou igual ao informado. |
| `params.CreatedAt` | `string` | Não | Filtra pela data exata de criação. |
| `params.CreatedAtLte` | `string` | Não | Filtra arquivos criados até esta data. |
| `params.CreatedAtGte` | `string` | Não | Filtra arquivos criados a partir desta data. |
| `params.UpdatedAt` | `string` | Não | Filtra pela data exata de atualização. |
| `params.UpdatedAtLte` | `string` | Não | Filtra arquivos atualizados até esta data. |
| `params.UpdatedAtGte` | `string` | Não | Filtra arquivos atualizados a partir desta data. |
| `params.Name` | `string` | Não | Filtra pelo nome do arquivo. |
| `params.Path` | `string` | Não | Filtra pelo caminho exato no File Manager. |
| `params.ParentFolderIDs` | `[]string` | Não | Filtra por IDs de pastas contenedoras. |
| `params.Size` | `*int64` | Não | Filtra pelo tamanho exato em bytes. |
| `params.SizeGte` | `*int64` | Não | Filtra arquivos com tamanho maior ou igual em bytes. |
| `params.SizeLte` | `*int64` | Não | Filtra arquivos com tamanho menor ou igual em bytes. |
| `params.Height` | `*int` | Não | Filtra imagens pela altura exata em pixels. |
| `params.HeightGte` | `*int` | Não | Filtra imagens com altura mínima em pixels. |
| `params.HeightLte` | `*int` | Não | Filtra imagens com altura máxima em pixels. |
| `params.Width` | `*int` | Não | Filtra imagens pela largura exata em pixels. |
| `params.WidthGte` | `*int` | Não | Filtra imagens com largura mínima em pixels. |
| `params.WidthLte` | `*int` | Não | Filtra imagens com largura máxima em pixels. |
| `params.Encoding` | `string` | Não | Filtra pela codificação de texto. |
| `params.Type` | `string` | Não | Filtra pela categoria de arquivo na HubSpot. |
| `params.Extension` | `string` | Não | Filtra pela extensão do arquivo. |
| `params.URL` | `string` | Não | Filtra pela URL do arquivo. |
| `params.IsUsableInContent` | `*bool` | Não | Filtra por disponibilidade para uso em CMS e email. |
| `params.AllowsAnonymousAccess` | `*bool` | Não | Filtra por permissão de acesso anônimo. |
| `params.FileMD5` | `string` | Não | Filtra pelo checksum MD5 exato. |
| `params.ExpiresAt` | `string` | Não | Filtra pela data exata de expiração. |
| `params.ExpiresAtGte` | `string` | Não | Filtra arquivos que expiram a partir desta data. |
| `params.ExpiresAtLte` | `string` | Não | Filtra arquivos que expiram até esta data. |

**Retorno:** `iter.Seq2[File, error]`. Devolve iter.Seq2[File, error] emitindo cada arquivo encontrado.

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
for f, err := range client.Files.SearchAll(ctx, hubspot.FileSearchParams{Extension: "pdf", Limit: 50}) {
	if err != nil {
		return err
	}
	fmt.Println(f.ID, f.Name)
}
```

### Files.Update

Atualiza metadados editáveis de um arquivo (nome, pasta, acesso ou expiração) em chamada única.

**Quando usar:** Use para mover um arquivo de pasta, alterar sua visibilidade ou definir data de expiração.

**Rota da API:** `PATCH /files/v3/files/{id}`

```go
func (s *FilesService) Update(ctx context.Context, id string, params UpdateFileParams) (File, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `id` | `string` | Sim | Identificador do arquivo a atualizar. |
| `params.Name` | `*string` | Não | Novo nome do arquivo. |
| `params.ParentFolderID` | `*string` | Não | Move o arquivo para outra pasta pelo ID. |
| `params.ParentFolderPath` | `*string` | Não | Move o arquivo para outra pasta pelo caminho. |
| `params.Access` | `*string` | Não | Novo nível de visibilidade do arquivo. |
| `params.IsUsableInContent` | `*bool` | Não | Alterna se o arquivo pode ser usado em CMS e email. |
| `params.ExpiresAt` | `*string` | Não | Nova data de expiração em formato ISO-8601. |
| `params.ClearExpires` | `*bool` | Não | Quando true, remove a data de expiração configurada. |

**Retorno:** `(File, *Response, error)`. Devolve File com os metadados atualizados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador numérico em texto do arquivo. |
| `Name` | `string` | Nome do arquivo sem extensão. |
| `Path` | `string` | Caminho completo do arquivo no File Manager. |
| `Size` | `int64` | Tamanho do arquivo em bytes. |
| `Type` | `string` | Categoria do arquivo na HubSpot (como "IMG" ou "DOCUMENT"). |
| `Extension` | `string` | Extensão do arquivo (como "pdf" ou "png"). |
| `DefaultHostingURL` | `string` | URL padrão de hospedagem no CDN. |
| `URL` | `string` | URL principal de acesso ao arquivo. |
| `IsUsableInContent` | `bool` | Indica se o arquivo pode ser embutido em CMS e emails. |
| `AllowsAnonymousAccess` | `bool` | Indica se o arquivo pode ser acessado sem autenticação. |
| `Access` | `string` | Nível de visibilidade do arquivo (PRIVATE, PUBLIC_INDEXABLE, etc.). |
| `ParentFolderID` | `string` | ID da pasta que contém o arquivo. |
| `Encoding` | `string` | Codificação de texto detectada, quando aplicável. |
| `FileMD5` | `string` | Hash MD5 do arquivo reportado pela HubSpot. |
| `SourceGroup` | `string` | Grupo de origem do arquivo. |
| `Width` | `int` | Largura da imagem em pixels, quando aplicável. |
| `Height` | `int` | Altura da imagem em pixels, quando aplicável. |
| `ExpiresAt` | `int64` | Timestamp Unix em milissegundos de expiração do arquivo. |
| `CreatedAt` | `time.Time` | Data e hora de envio do arquivo. |
| `UpdatedAt` | `time.Time` | Data e hora da última atualização. |
| `Archived` | `bool` | Indica se o arquivo está arquivado. |
| `ArchivedAt` | `*time.Time` | Data e hora do arquivamento, quando aplicável. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
access := "PRIVATE"
f, _, err := client.Files.Update(ctx, "file_exemplo_001", hubspot.UpdateFileParams{Access: &access})
if err != nil {
	return err
}
fmt.Println(f.ID, f.Access)
```

### Files.Upload

Envia um arquivo em streaming via multipart/form-data sem carregar todo o conteúdo em memória (sem retry automático).

**Quando usar:** Use para subir PDFs, imagens ou documentos ao File Manager definindo pasta (FolderID ou FolderPath, nunca ambos) e nível de acesso.

**Rota da API:** `POST /files/v3/files`

```go
func (s *FilesService) Upload(ctx context.Context, params UploadFileParams) (File, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `params.Reader` | `io.Reader` | Não | Fluxo io.Reader com o conteúdo do arquivo (não é fechado pelo SDK). |
| `params.FileName` | `string` | Sim | Nome do arquivo enviado no formulário multipart (obrigatório). |
| `params.ContentType` | `string` | Não | Tipo MIME opcional (padrão "application/octet-stream"). |
| `params.FolderID` | `string` | Não | ID da pasta destino (não pode ser usado junto com FolderPath). |
| `params.FolderPath` | `string` | Não | Caminho da pasta destino (não pode ser usado junto com FolderID). |
| `params.CharsetHunch` | `string` | Não | Dica opcional de codificação para arquivos de texto. |
| `params.Options.Access` | `string` | Não | Nível de acesso do arquivo ("PRIVATE", "PUBLIC_INDEXABLE", "PUBLIC_NOT_INDEXABLE", "HIDDEN_PRIVATE", etc.). |
| `params.Options.TTL` | `string` | Não | Tempo de vida opcional em formato ISO-8601 (por exemplo, "P3M"). |
| `params.Options.Overwrite` | `bool` | Não | Quando true, substitui arquivo existente com o mesmo nome. |
| `params.Options.DuplicateValidationStrategy` | `string` | Não | Comportamento ao detectar duplicata ("NONE", "REJECT" ou "RETURN_EXISTING"). |
| `params.Options.DuplicateValidationScope` | `string` | Não | Abrangência da checagem de duplicidade ("EXACT_FOLDER" ou "ENTIRE_PORTAL"). |
| `params.IdleTimeout` | `time.Duration` | Não | Tempo limite de inatividade por trecho durante o envio em streaming. |

**Retorno:** `(File, *Response, error)`. Devolve File com o ID e metadados do arquivo enviado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador numérico em texto do arquivo. |
| `Name` | `string` | Nome do arquivo sem extensão. |
| `Path` | `string` | Caminho completo do arquivo no File Manager. |
| `Size` | `int64` | Tamanho do arquivo em bytes. |
| `Type` | `string` | Categoria do arquivo na HubSpot (como "IMG" ou "DOCUMENT"). |
| `Extension` | `string` | Extensão do arquivo (como "pdf" ou "png"). |
| `DefaultHostingURL` | `string` | URL padrão de hospedagem no CDN. |
| `URL` | `string` | URL principal de acesso ao arquivo. |
| `IsUsableInContent` | `bool` | Indica se o arquivo pode ser embutido em CMS e emails. |
| `AllowsAnonymousAccess` | `bool` | Indica se o arquivo pode ser acessado sem autenticação. |
| `Access` | `string` | Nível de visibilidade do arquivo (PRIVATE, PUBLIC_INDEXABLE, etc.). |
| `ParentFolderID` | `string` | ID da pasta que contém o arquivo. |
| `Encoding` | `string` | Codificação de texto detectada, quando aplicável. |
| `FileMD5` | `string` | Hash MD5 do arquivo reportado pela HubSpot. |
| `SourceGroup` | `string` | Grupo de origem do arquivo. |
| `Width` | `int` | Largura da imagem em pixels, quando aplicável. |
| `Height` | `int` | Altura da imagem em pixels, quando aplicável. |
| `ExpiresAt` | `int64` | Timestamp Unix em milissegundos de expiração do arquivo. |
| `CreatedAt` | `time.Time` | Data e hora de envio do arquivo. |
| `UpdatedAt` | `time.Time` | Data e hora da última atualização. |
| `Archived` | `bool` | Indica se o arquivo está arquivado. |
| `ArchivedAt` | `*time.Time` | Data e hora do arquivamento, quando aplicável. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
f, _, err := client.Files.Upload(ctx, hubspot.UploadFileParams{
	Reader:      strings.NewReader("proposta comercial de exemplo"),
	FileName:    "proposta.txt",
	ContentType: "text/plain",
	FolderPath:  "/propostas",
	Options:     hubspot.FileUploadOptions{Access: "PRIVATE"},
})
if err != nil {
	return err
}
fmt.Println(f.ID, f.Path)
```

## Notes

Atalho tipado (ObjectTypeService) para notas do CRM; a mesma interface também é exposta em client.Contacts, client.Companies, client.Deals e client.Tickets.

### Notes.All

Itera por todas as páginas de notas (ou do objeto fixado em Contacts, Companies, Deals e Tickets).

**Quando usar:** Use com for range quando já estiver operando pelo atalho tipado client.Notes (ou client.Contacts, client.Companies, client.Deals, client.Tickets).

**Rota da API:** Iterador Go que pagina Notes.List automaticamente.

```go
func (s *ObjectTypeService) All(ctx context.Context, params ObjectListParams) iter.Seq2[Object, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `params.Limit` | `int` | Não | Quantidade máxima de registros por página (até 100). |
| `params.After` | `string` | Não | Cursor devolvido na página anterior para avançar. |
| `params.Properties` | `[]string` | Não | Nomes internos das propriedades a retornar em cada registro. |
| `params.PropertiesWithHistory` | `[]string` | Não | Nomes das propriedades cujo histórico deve acompanhar cada registro. |
| `params.Associations` | `[]string` | Não | Tipos de objetos associados a incluir em cada registro. |
| `params.Archived` | `bool` | Não | Quando true, lista apenas registros arquivados na lixeira. |

**Retorno:** `iter.Seq2[Object, error]`. Devolve iter.Seq2[Object, error] emitindo cada registro do tipo.

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
for note, err := range client.Notes.All(ctx, hubspot.ObjectListParams{Limit: 100, Properties: []string{"hs_note_body"}}) {
	if err != nil {
		return err
	}
	fmt.Println(note.ID)
}
```

### Notes.Archive

Move uma nota (ou registro do atalho tipado) para a lixeira sem repetição automática.

**Quando usar:** Use para arquivar um registro sem informar objectType manualmente.

**Rota da API:** `DELETE /crm/v3/objects/{objectType}/{id}`

```go
func (s *ObjectTypeService) Archive(ctx context.Context, id string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `id` | `string` | Sim | Identificador do registro a arquivar. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando que a nota foi movida para a lixeira.

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
if _, err := client.Notes.Archive(ctx, "501"); err != nil {
	return err
}
```

### Notes.BatchArchive

Arquiva até 100 notas (ou registros do atalho tipado) em uma chamada sem retry.

**Quando usar:** Use para arquivar em lote registros acessados via client.Notes, client.Contacts, client.Companies, client.Deals ou client.Tickets.

**Rota da API:** `POST /crm/v3/objects/{objectType}/batch/archive`

```go
func (s *ObjectTypeService) BatchArchive(ctx context.Context, params BatchArchiveObjectsParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `params.Inputs.ID` | `string` | Sim | Identificador do registro no CRM. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando o arquivamento do lote.

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
if _, err := client.Notes.BatchArchive(ctx, hubspot.BatchArchiveObjectsParams{
	Inputs: []hubspot.ObjectIDRef{{ID: "501"}, {ID: "502"}},
}); err != nil {
	return err
}
```

### Notes.BatchCreate

Cria até 100 notas (ou registros do atalho tipado) em uma única chamada não repetida.

**Quando usar:** Use para gravar um lote de registros sem precisar repetir o nome do objeto.

**Rota da API:** `POST /crm/v3/objects/{objectType}/batch/create`

```go
func (s *ObjectTypeService) BatchCreate(ctx context.Context, params BatchCreateObjectsParams) (BatchResult[Object], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `params.Inputs.Properties` | `Properties` | Sim | Propriedades iniciais gravadas no novo registro. |
| `params.Inputs.Associations.To.ID` | `string` | Sim | Identificador do registro no CRM. |
| `params.Inputs.Associations.Types.AssociationCategory` | `string` | Sim | Categoria do vínculo ("HUBSPOT_DEFINED", "USER_DEFINED" ou "INTEGRATOR_DEFINED"). |
| `params.Inputs.Associations.Types.AssociationTypeID` | `int64` | Sim | Identificador numérico do tipo de associação. |
| `params.Inputs.ObjectWriteTraceID` | `string` | Não | Identificador opcional de correlação ecoado na resposta do lote. |

**Retorno:** `(BatchResult[Object], *Response, error)`. Entrega BatchResult[Object] com as notas criadas e o detalhe de falhas quando HTTP 207 ocorre.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Status` | `string` | Estado final do lote ("COMPLETE", "PENDING", etc.). |
| `Results` | `[]T` | Itens processados com sucesso devolvidos pelo servidor. |
| `NumErrors` | `int` | Quantidade de itens com falha em respostas HTTP 207. |
| `Errors` | `[]BatchError` | Lista de falhas individuais em respostas HTTP 207. |
| `RequestedAt` | `time.Time` | Instante em que o lote foi solicitado. |
| `StartedAt` | `time.Time` | Instante em que a HubSpot iniciou o processamento. |
| `CompletedAt` | `time.Time` | Instante em que a HubSpot concluiu o processamento. |
| `Links` | `map[string]string` | URLs relacionadas retornadas pela HubSpot. |

**Erros para tratar:**

- `ErrPartialSuccess`: Alguns itens do lote falharam em HTTP 207. Revise BatchResult.Errors antes de reenviar.
- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
res, _, err := client.Notes.BatchCreate(ctx, hubspot.BatchCreateObjectsParams{
	Inputs: []hubspot.BatchCreateObjectInput{
		{Properties: hubspot.NewProperties(map[string]string{"hs_note_body": "Retorno agendado para sexta."})},
	},
})
if err != nil {
	return err
}
fmt.Println(len(res.Results))
```

### Notes.BatchRead

Lê até 100 notas (ou registros do atalho tipado) por ID ou propriedade única em uma chamada (com retry automático).

**Quando usar:** Use para recuperar vários registros de um mesmo atalho tipado de uma só vez.

**Rota da API:** `POST /crm/v3/objects/{objectType}/batch/read`

```go
func (s *ObjectTypeService) BatchRead(ctx context.Context, params BatchReadObjectsParams) (BatchResult[Object], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `params.Inputs.ID` | `string` | Sim | Identificador do registro no CRM. |
| `params.Properties` | `[]string` | Sim | Nomes internos das propriedades a retornar. |
| `params.PropertiesWithHistory` | `[]string` | Sim | Nomes internos das propriedades cujo histórico deve ser incluído. |
| `params.IDProperty` | `string` | Não | Propriedade única opcional usada em Inputs no lugar do ID numérico. |

**Retorno:** `(BatchResult[Object], *Response, error)`. Devolve BatchResult[Object] com os registros recuperados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Status` | `string` | Estado final do lote ("COMPLETE", "PENDING", etc.). |
| `Results` | `[]T` | Itens processados com sucesso devolvidos pelo servidor. |
| `NumErrors` | `int` | Quantidade de itens com falha em respostas HTTP 207. |
| `Errors` | `[]BatchError` | Lista de falhas individuais em respostas HTTP 207. |
| `RequestedAt` | `time.Time` | Instante em que o lote foi solicitado. |
| `StartedAt` | `time.Time` | Instante em que a HubSpot iniciou o processamento. |
| `CompletedAt` | `time.Time` | Instante em que a HubSpot concluiu o processamento. |
| `Links` | `map[string]string` | URLs relacionadas retornadas pela HubSpot. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
res, _, err := client.Notes.BatchRead(ctx, hubspot.BatchReadObjectsParams{
	Inputs:     []hubspot.ObjectIDRef{{ID: "501"}},
	Properties: []string{"hs_note_body"},
})
if err != nil {
	return err
}
fmt.Println(len(res.Results))
```

### Notes.BatchUpdate

Atualiza até 100 notas (ou registros do atalho tipado) em uma única chamada não repetida.

**Quando usar:** Use para editar propriedades de vários registros existentes pelo atalho tipado.

**Rota da API:** `POST /crm/v3/objects/{objectType}/batch/update`

```go
func (s *ObjectTypeService) BatchUpdate(ctx context.Context, params BatchUpdateObjectsParams) (BatchResult[Object], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `params.Inputs.ID` | `string` | Sim | ID do registro ou valor da propriedade única indicada em IDProperty. |
| `params.Inputs.IDProperty` | `string` | Não | Propriedade única opcional usada para localizar o registro. |
| `params.Inputs.ObjectWriteTraceID` | `string` | Não | Identificador opcional de correlação ecoado na resposta do lote. |
| `params.Inputs.Properties` | `Properties` | Sim | Propriedades a gravar no registro. |

**Retorno:** `(BatchResult[Object], *Response, error)`. Entrega BatchResult[Object] com as notas alteradas e o detalhamento de falhas em HTTP 207.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Status` | `string` | Estado final do lote ("COMPLETE", "PENDING", etc.). |
| `Results` | `[]T` | Itens processados com sucesso devolvidos pelo servidor. |
| `NumErrors` | `int` | Quantidade de itens com falha em respostas HTTP 207. |
| `Errors` | `[]BatchError` | Lista de falhas individuais em respostas HTTP 207. |
| `RequestedAt` | `time.Time` | Instante em que o lote foi solicitado. |
| `StartedAt` | `time.Time` | Instante em que a HubSpot iniciou o processamento. |
| `CompletedAt` | `time.Time` | Instante em que a HubSpot concluiu o processamento. |
| `Links` | `map[string]string` | URLs relacionadas retornadas pela HubSpot. |

**Erros para tratar:**

- `ErrPartialSuccess`: Parte das atualizações falhou em HTTP 207. Inspecione BatchResult.Errors.
- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
res, _, err := client.Notes.BatchUpdate(ctx, hubspot.BatchUpdateObjectsParams{
	Inputs: []hubspot.BatchUpdateObjectInput{
		{ID: "501", Properties: hubspot.NewProperties(map[string]string{"hs_note_body": "Resumo atualizado da reunião."})},
	},
})
if err != nil {
	return err
}
fmt.Println(len(res.Results))
```

### Notes.BatchUpsert

Cria ou atualiza até 100 registros do atalho tipado por propriedade única em uma chamada sem retry.

**Quando usar:** Use para sincronizar lotes via client.Contacts, client.Companies, client.Deals, client.Tickets ou client.Notes.

**Rota da API:** `POST /crm/v3/objects/{objectType}/batch/upsert`

```go
func (s *ObjectTypeService) BatchUpsert(ctx context.Context, params BatchUpsertObjectsParams) (BatchResult[Object], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `params.Inputs.ID` | `string` | Sim | ID do registro ou valor da propriedade única indicada em IDProperty. |
| `params.Inputs.IDProperty` | `string` | Não | Propriedade única opcional usada para localizar o registro. |
| `params.Inputs.ObjectWriteTraceID` | `string` | Não | Identificador opcional de correlação ecoado na resposta do lote. |
| `params.Inputs.Properties` | `Properties` | Sim | Propriedades a gravar no registro. |

**Retorno:** `(BatchResult[Object], *Response, error)`. Devolve BatchResult[Object] com os registros processados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Status` | `string` | Estado final do lote ("COMPLETE", "PENDING", etc.). |
| `Results` | `[]T` | Itens processados com sucesso devolvidos pelo servidor. |
| `NumErrors` | `int` | Quantidade de itens com falha em respostas HTTP 207. |
| `Errors` | `[]BatchError` | Lista de falhas individuais em respostas HTTP 207. |
| `RequestedAt` | `time.Time` | Instante em que o lote foi solicitado. |
| `StartedAt` | `time.Time` | Instante em que a HubSpot iniciou o processamento. |
| `CompletedAt` | `time.Time` | Instante em que a HubSpot concluiu o processamento. |
| `Links` | `map[string]string` | URLs relacionadas retornadas pela HubSpot. |

**Erros para tratar:**

- `ErrPartialSuccess`: Alguns itens falharam em HTTP 207. Verifique BatchResult.Errors.
- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
res, _, err := client.Contacts.BatchUpsert(ctx, hubspot.BatchUpsertObjectsParams{
	Inputs: []hubspot.BatchUpdateObjectInput{
		{ID: "carlos@example.com", IDProperty: "email", Properties: hubspot.NewProperties(map[string]string{"firstname": "Carlos"})},
	},
})
if err != nil {
	return err
}
fmt.Println(len(res.Results))
```

### Notes.Create

Cria uma nova nota (ou registro do atalho tipado) sem repetição automática.

**Quando usar:** Use para registrar uma nota ou criar um contato, empresa, negócio ou ticket pelo atalho dedicado.

**Rota da API:** `POST /crm/v3/objects/{objectType}`

```go
func (s *ObjectTypeService) Create(ctx context.Context, params CreateObjectParams) (Object, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `params.Properties` | `Properties` | Sim | Mapa de propriedades iniciais do novo registro. |
| `params.Associations.To.ID` | `string` | Sim | Identificador do registro no CRM. |
| `params.Associations.Types.AssociationCategory` | `string` | Sim | Categoria do vínculo ("HUBSPOT_DEFINED", "USER_DEFINED" ou "INTEGRATOR_DEFINED"). |
| `params.Associations.Types.AssociationTypeID` | `int64` | Sim | Identificador numérico do tipo de associação. |

**Retorno:** `(Object, *Response, error)`. Devolve o Object criado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador numérico em texto atribuído pela HubSpot. |
| `Properties` | `Properties` | Mapa tipado com os valores das propriedades do registro. |
| `PropertiesWithHistory` | `map[string][]PropertyHistoryEntry` | Histórico de valores por propriedade quando solicitado. |
| `Associations` | `map[string]ObjectAssociationCollection` | Coleções de registros associados quando solicitadas na consulta. |
| `CreatedAt` | `time.Time` | Data e hora de criação do registro. |
| `UpdatedAt` | `time.Time` | Data e hora da última atualização do registro. |
| `Archived` | `bool` | Indica se o registro está na lixeira. |
| `ArchivedAt` | `*time.Time` | Data e hora em que o registro foi arquivado, quando aplicável. |
| `New` | `bool` | Indica em BatchUpsert se o registro foi criado agora em vez de atualizado. |
| `ObjectWriteTraceID` | `string` | Identificador de correlação ecoado em operações de lote. |
| `URL` | `string` | Endereço web opcional do registro na interface da HubSpot. |
| `Warnings` | `[]ObjectWarning` | Avisos não fatais devolvidos junto com o registro. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
note, _, err := client.Notes.Create(ctx, hubspot.CreateObjectParams{
	Properties: hubspot.NewProperties(map[string]string{"hs_note_body": "Cliente aprovou proposta inicial."}),
})
if err != nil {
	return err
}
fmt.Println(note.ID)
```

### Notes.GDPRDelete

Exclui permanentemente um registro do atalho tipado em conformidade com GDPR/LGPD (irreversível e sem retry).

**Quando usar:** Use apenas para atender solicitações definitivas de eliminação de dados.

**Rota da API:** `POST /crm/v3/objects/{objectType}/gdpr-delete`

```go
func (s *ObjectTypeService) GDPRDelete(ctx context.Context, params GDPRDeleteParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `params.ObjectID` | `string` | Sim | ID do registro ou valor da propriedade única quando IDProperty é preenchido. |
| `params.IDProperty` | `string` | Não | Propriedade única opcional (como "email") usada para localizar o registro. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando a eliminação permanente do registro.

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
if _, err := client.Notes.GDPRDelete(ctx, hubspot.GDPRDeleteParams{ObjectID: "501"}); err != nil {
	return err
}
```

### Notes.Get

Consulta uma nota (ou registro do atalho tipado) por ID ou propriedade única.

**Quando usar:** Use para ler os detalhes de um registro específico pelo atalho tipado.

**Rota da API:** `GET /crm/v3/objects/{objectType}/{id}`

```go
func (s *ObjectTypeService) Get(ctx context.Context, id string, params ObjectGetParams) (Object, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `id` | `string` | Sim | ID do registro ou valor da propriedade única em IDProperty. |
| `params.Properties` | `[]string` | Não | Nomes internos das propriedades a incluir. |
| `params.PropertiesWithHistory` | `[]string` | Não | Nomes das propriedades cujo histórico completo deve vir na resposta. |
| `params.Associations` | `[]string` | Não | Tipos de objetos associados a incluir na resposta. |
| `params.Archived` | `bool` | Não | Quando true, permite consultar o registro mesmo arquivado. |
| `params.IDProperty` | `string` | Não | Nome de propriedade única (como "email") usada no lugar do ID numérico. |

**Retorno:** `(Object, *Response, error)`. Devolve o Object encontrado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador numérico em texto atribuído pela HubSpot. |
| `Properties` | `Properties` | Mapa tipado com os valores das propriedades do registro. |
| `PropertiesWithHistory` | `map[string][]PropertyHistoryEntry` | Histórico de valores por propriedade quando solicitado. |
| `Associations` | `map[string]ObjectAssociationCollection` | Coleções de registros associados quando solicitadas na consulta. |
| `CreatedAt` | `time.Time` | Data e hora de criação do registro. |
| `UpdatedAt` | `time.Time` | Data e hora da última atualização do registro. |
| `Archived` | `bool` | Indica se o registro está na lixeira. |
| `ArchivedAt` | `*time.Time` | Data e hora em que o registro foi arquivado, quando aplicável. |
| `New` | `bool` | Indica em BatchUpsert se o registro foi criado agora em vez de atualizado. |
| `ObjectWriteTraceID` | `string` | Identificador de correlação ecoado em operações de lote. |
| `URL` | `string` | Endereço web opcional do registro na interface da HubSpot. |
| `Warnings` | `[]ObjectWarning` | Avisos não fatais devolvidos junto com o registro. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
note, _, err := client.Notes.Get(ctx, "501", hubspot.ObjectGetParams{Properties: []string{"hs_note_body"}})
if err != nil {
	return err
}
fmt.Println(note.Properties.String("hs_note_body"))
```

### Notes.List

Lista uma página de notas (ou registros do atalho tipado) com cursor.

**Quando usar:** Use para paginar registros sob controle manual via client.Notes, client.Contacts, client.Companies, client.Deals ou client.Tickets.

**Rota da API:** `GET /crm/v3/objects/{objectType}`

```go
func (s *ObjectTypeService) List(ctx context.Context, params ObjectListParams) (Page[Object], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `params.Limit` | `int` | Não | Quantidade máxima de registros por página (até 100). |
| `params.After` | `string` | Não | Cursor devolvido na página anterior para avançar. |
| `params.Properties` | `[]string` | Não | Nomes internos das propriedades a retornar em cada registro. |
| `params.PropertiesWithHistory` | `[]string` | Não | Nomes das propriedades cujo histórico deve acompanhar cada registro. |
| `params.Associations` | `[]string` | Não | Tipos de objetos associados a incluir em cada registro. |
| `params.Archived` | `bool` | Não | Quando true, lista apenas registros arquivados na lixeira. |

**Retorno:** `(Page[Object], *Response, error)`. Devolve Page[Object] com os registros e o cursor da próxima página.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Results` | `[]T` | Recursos retornados nesta página. |
| `Paging` | `*Paging` | Links e cursores para navegar entre páginas. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
page, _, err := client.Notes.List(ctx, hubspot.ObjectListParams{Limit: 20, Properties: []string{"hs_note_body"}})
if err != nil {
	return err
}
fmt.Println(len(page.Results))
```

### Notes.Merge

Funde dois registros do atalho tipado em um único sobrevivente. Ação irreversível que nunca repete sozinha.

**Quando usar:** Use para unir duplicatas de contatos, empresas, negócios, tickets ou notas.

**Rota da API:** `POST /crm/v3/objects/{objectType}/merge`

```go
func (s *ObjectTypeService) Merge(ctx context.Context, params MergeObjectsParams) (Object, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `params.PrimaryObjectID` | `string` | Sim | ID do registro principal que permanecerá ativo. |
| `params.ObjectIDToMerge` | `string` | Sim | ID do registro secundário que será incorporado ao principal. |

**Retorno:** `(Object, *Response, error)`. Devolve o Object sobrevivente após a fusão.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador numérico em texto atribuído pela HubSpot. |
| `Properties` | `Properties` | Mapa tipado com os valores das propriedades do registro. |
| `PropertiesWithHistory` | `map[string][]PropertyHistoryEntry` | Histórico de valores por propriedade quando solicitado. |
| `Associations` | `map[string]ObjectAssociationCollection` | Coleções de registros associados quando solicitadas na consulta. |
| `CreatedAt` | `time.Time` | Data e hora de criação do registro. |
| `UpdatedAt` | `time.Time` | Data e hora da última atualização do registro. |
| `Archived` | `bool` | Indica se o registro está na lixeira. |
| `ArchivedAt` | `*time.Time` | Data e hora em que o registro foi arquivado, quando aplicável. |
| `New` | `bool` | Indica em BatchUpsert se o registro foi criado agora em vez de atualizado. |
| `ObjectWriteTraceID` | `string` | Identificador de correlação ecoado em operações de lote. |
| `URL` | `string` | Endereço web opcional do registro na interface da HubSpot. |
| `Warnings` | `[]ObjectWarning` | Avisos não fatais devolvidos junto com o registro. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
merged, _, err := client.Notes.Merge(ctx, hubspot.MergeObjectsParams{
	PrimaryObjectID: "501",
	ObjectIDToMerge: "502",
})
if err != nil {
	return err
}
fmt.Println(merged.ID)
```

### Notes.Search

Executa uma busca filtrada no atalho tipado (POST somente leitura, com retry automático).

**Quando usar:** Use para consultar notas, contatos, empresas, negócios ou tickets com filtros e ordenação.

**Rota da API:** `POST /crm/v3/objects/{objectType}/search`

```go
func (s *ObjectTypeService) Search(ctx context.Context, params SearchObjectsParams) (SearchObjectsResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `params.FilterGroups.Filters.PropertyName` | `string` | Não | Nome interno da propriedade filtrada. |
| `params.FilterGroups.Filters.Operator` | `string` | Não | Operador de comparação da HubSpot (EQ, NEQ, GT, GTE, LT, LTE, BETWEEN, IN, NOT_IN, HAS_PROPERTY, NOT_HAS_PROPERTY, CONTAINS_TOKEN ou NOT_CONTAINS_TOKEN). |
| `params.FilterGroups.Filters.Value` | `string` | Não | Valor de comparação para operadores de valor único. |
| `params.FilterGroups.Filters.HighValue` | `string` | Não | Limite superior usado no operador BETWEEN. |
| `params.FilterGroups.Filters.Values` | `[]string` | Não | Lista de valores usada nos operadores IN e NOT_IN. |
| `params.Sorts` | `[]string` | Sim | Expressões de ordenação por propriedade (por exemplo, "createdate" ou "-amount"). |
| `params.Query` | `string` | Não | Texto livre opcional para busca full-text. |
| `params.Properties` | `[]string` | Sim | Propriedades a retornar em cada objeto encontrado. |
| `params.Limit` | `int` | Não | Quantidade máxima de resultados por página (até 100). |
| `params.After` | `string` | Não | Cursor retornado na página anterior da busca. |

**Retorno:** `(SearchObjectsResult, *Response, error)`. Devolve SearchObjectsResult com total e registros da página.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Total` | `int64` | Total de registros correspondentes reportado pela HubSpot. |
| `Results` | `[]Object` | Lista de objetos retornados nesta página. |
| `Paging` | `*Paging` | Links e cursores para avançar ou voltar na paginação. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
res, _, err := client.Notes.Search(ctx, hubspot.SearchObjectsParams{
	Query:      "proposta",
	Properties: []string{"hs_note_body"},
	Limit:      10,
})
if err != nil {
	return err
}
fmt.Println(res.Total)
```

### Notes.SearchAll

Itera por todos os resultados de uma busca no atalho tipado até o limite de 10.000 registros.

**Quando usar:** Use com for range para percorrer buscas filtradas em client.Notes, client.Contacts, client.Companies, client.Deals ou client.Tickets.

**Rota da API:** Iterador Go que pagina Notes.Search automaticamente até o limite de 10.000 resultados.

```go
func (s *ObjectTypeService) SearchAll(ctx context.Context, params SearchObjectsParams) iter.Seq2[Object, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `params.FilterGroups.Filters.PropertyName` | `string` | Não | Nome interno da propriedade filtrada. |
| `params.FilterGroups.Filters.Operator` | `string` | Não | Operador de comparação da HubSpot (EQ, NEQ, GT, GTE, LT, LTE, BETWEEN, IN, NOT_IN, HAS_PROPERTY, NOT_HAS_PROPERTY, CONTAINS_TOKEN ou NOT_CONTAINS_TOKEN). |
| `params.FilterGroups.Filters.Value` | `string` | Não | Valor de comparação para operadores de valor único. |
| `params.FilterGroups.Filters.HighValue` | `string` | Não | Limite superior usado no operador BETWEEN. |
| `params.FilterGroups.Filters.Values` | `[]string` | Não | Lista de valores usada nos operadores IN e NOT_IN. |
| `params.Sorts` | `[]string` | Sim | Expressões de ordenação por propriedade (por exemplo, "createdate" ou "-amount"). |
| `params.Query` | `string` | Não | Texto livre opcional para busca full-text. |
| `params.Properties` | `[]string` | Sim | Propriedades a retornar em cada objeto encontrado. |
| `params.Limit` | `int` | Não | Quantidade máxima de resultados por página (até 100). |
| `params.After` | `string` | Não | Cursor retornado na página anterior da busca. |

**Retorno:** `iter.Seq2[Object, error]`. Devolve iter.Seq2[Object, error] emitindo cada registro encontrado.

**Erros para tratar:**

- `ErrSearchLimitReached`: Há mais de 10.000 correspondências na HubSpot. Restrinja o filtro por período.
- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
for note, err := range client.Notes.SearchAll(ctx, hubspot.SearchObjectsParams{Query: "proposta", Limit: 50}) {
	if err != nil {
		return err
	}
	fmt.Println(note.ID)
}
```

### Notes.Update

Atualiza propriedades de uma nota (ou registro do atalho tipado) sem repetição automática.

**Quando usar:** Use para alterar o texto de uma nota ou propriedades de um registro pelo atalho tipado.

**Rota da API:** `PATCH /crm/v3/objects/{objectType}/{id}`

```go
func (s *ObjectTypeService) Update(ctx context.Context, id string, params UpdateObjectParams) (Object, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `id` | `string` | Sim | ID do registro ou valor da propriedade única definida em IDProperty. |
| `params.Properties` | `Properties` | Sim | Propriedades e novos valores a gravar no registro. |

**Retorno:** `(Object, *Response, error)`. Devolve o Object atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador numérico em texto atribuído pela HubSpot. |
| `Properties` | `Properties` | Mapa tipado com os valores das propriedades do registro. |
| `PropertiesWithHistory` | `map[string][]PropertyHistoryEntry` | Histórico de valores por propriedade quando solicitado. |
| `Associations` | `map[string]ObjectAssociationCollection` | Coleções de registros associados quando solicitadas na consulta. |
| `CreatedAt` | `time.Time` | Data e hora de criação do registro. |
| `UpdatedAt` | `time.Time` | Data e hora da última atualização do registro. |
| `Archived` | `bool` | Indica se o registro está na lixeira. |
| `ArchivedAt` | `*time.Time` | Data e hora em que o registro foi arquivado, quando aplicável. |
| `New` | `bool` | Indica em BatchUpsert se o registro foi criado agora em vez de atualizado. |
| `ObjectWriteTraceID` | `string` | Identificador de correlação ecoado em operações de lote. |
| `URL` | `string` | Endereço web opcional do registro na interface da HubSpot. |
| `Warnings` | `[]ObjectWarning` | Avisos não fatais devolvidos junto com o registro. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
note, _, err := client.Notes.Update(ctx, "501", hubspot.UpdateObjectParams{
	Properties: hubspot.NewProperties(map[string]string{"hs_note_body": "Proposta revisada e enviada."}),
})
if err != nil {
	return err
}
fmt.Println(note.ID)
```

## OAuth

Troca de código OAuth 2.0, renovação, inspeção de escopos e revogação de refresh tokens (OAuth v1).

### OAuth.DeleteRefreshToken

Revoga permanentemente um refresh token OAuth 2.0 na HubSpot, mascarando o token em logs e erros.

**Quando usar:** Use ao desconectar uma conta HubSpot do seu aplicativo ou encerrar uma instalação.

**Rota da API:** `DELETE /oauth/v1/refresh-tokens/{token}`

```go
func (s *OAuthService) DeleteRefreshToken(ctx context.Context, token Secret) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `token` | `Secret` | Sim | Refresh token a revogar, encapsulado em Secret. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando a revogação do refresh token.

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
if _, err := client.OAuth.DeleteRefreshToken(ctx, hubspot.NewSecret("refresh-token-exemplo")); err != nil {
	return err
}
```

### OAuth.ExchangeToken

Troca um código de autorização OAuth 2.0 de uso único por access token e refresh token. Nunca repete sozinha e oculta credenciais em erros.

**Quando usar:** Use no callback OAuth logo após o usuário autorizar seu aplicativo na HubSpot.

**Rota da API:** `POST /oauth/v1/token`

```go
func (s *OAuthService) ExchangeToken(ctx context.Context, params ExchangeTokenParams) (OAuthTokenResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `params.ClientID` | `string` | Não | Client ID do aplicativo OAuth na HubSpot. |
| `params.ClientSecret` | `Secret` | Não | Client Secret do aplicativo encapsulado em Secret. |
| `params.RedirectURI` | `string` | Não | URI de redirecionamento cadastrada no aplicativo. |
| `params.Code` | `Secret` | Não | Código de autorização de uso único encapsulado em Secret. |
| `params.CodeVerifier` | `Secret` | Não | Verificador PKCE opcional encapsulado em Secret. |
| `params.Scope` | `string` | Não | Escopos solicitados opcionalmente. |

**Retorno:** `(OAuthTokenResult, *Response, error)`. Devolve OAuthTokenResult com os tokens encapsulados em Secret e o tempo de validade.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AccessToken` | `Secret` | Access token OAuth 2.0 encapsulado em Secret. |
| `RefreshToken` | `Secret` | Refresh token OAuth 2.0 encapsulado em Secret. |
| `IDToken` | `Secret` | ID token OpenID Connect opcional encapsulado em Secret. |
| `TokenType` | `string` | Tipo do token (normalmente "bearer"). |
| `TokenUse` | `string` | Classificação de uso do token. |
| `ExpiresIn` | `int64` | Tempo de validade do access token em segundos (normalmente 1800). |
| `HubID` | `int64` | ID do portal HubSpot, quando retornado. |
| `UserID` | `int64` | ID do usuário autorizador, quando retornado. |
| `Scopes` | `[]string` | Lista de escopos concedidos, quando retornada. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
tok, _, err := client.OAuth.ExchangeToken(ctx, hubspot.ExchangeTokenParams{
	ClientID:     "client_exemplo_001",
	ClientSecret: hubspot.NewSecret("segredo_exemplo"),
	RedirectURI:  "https://app.example.com/oauth/callback",
	Code:         hubspot.NewSecret("codigo_exemplo_001"),
})
if err != nil {
	return err
}
fmt.Println(tok.ExpiresIn)
```

### OAuth.GetAccessTokenInfo

Consulta metadados, portal (HubID), usuário e escopos de um access token OAuth (o token é mascarado em logs e erros).

**Quando usar:** Use para verificar a qual conta HubSpot um access token pertence e quais escopos foram concedidos.

**Rota da API:** `GET /oauth/v1/access-tokens/{token}`

```go
func (s *OAuthService) GetAccessTokenInfo(ctx context.Context, token Secret) (AccessTokenInfo, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `token` | `Secret` | Sim | Access token OAuth a inspecionar, encapsulado em Secret. |

**Retorno:** `(AccessTokenInfo, *Response, error)`. Devolve AccessTokenInfo com portal, domínio, usuário e escopos.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Token` | `Secret` | Access token inspecionado, encapsulado em Secret. |
| `TokenType` | `string` | Tipo do token (normalmente "access"). |
| `User` | `string` | Email do usuário autorizador, quando presente. |
| `UserID` | `int64` | ID do usuário HubSpot autorizador. |
| `HubDomain` | `string` | Domínio da conta HubSpot. |
| `HubID` | `int64` | ID numérico do portal HubSpot. |
| `AppID` | `int64` | ID do aplicativo OAuth na HubSpot. |
| `ExpiresIn` | `int64` | Tempo restante de validade em segundos. |
| `Scopes` | `[]string` | Lista de escopos OAuth concedidos. |
| `IsPrivateDistribution` | `bool` | Indica se o aplicativo é de distribuição privada. |
| `SignedAccessToken` | `*SignedAccessToken` | Metadados adicionais do token assinado, quando presentes. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
info, _, err := client.OAuth.GetAccessTokenInfo(ctx, hubspot.NewSecret("access-token-exemplo"))
if err != nil {
	return err
}
fmt.Println(info.HubID, len(info.Scopes))
```

### OAuth.GetRefreshTokenInfo

Consulta metadados, portal e escopos de um refresh token OAuth (o token é mascarado em logs e erros).

**Quando usar:** Use para validar um refresh token armazenado antes de usá-lo ou exibir dados da conta conectada.

**Rota da API:** `GET /oauth/v1/refresh-tokens/{token}`

```go
func (s *OAuthService) GetRefreshTokenInfo(ctx context.Context, token Secret) (RefreshTokenInfo, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `token` | `Secret` | Sim | Refresh token OAuth a inspecionar, encapsulado em Secret. |

**Retorno:** `(RefreshTokenInfo, *Response, error)`. Devolve RefreshTokenInfo com portal, domínio e escopos.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Token` | `Secret` | Refresh token inspecionado, encapsulado em Secret. |
| `TokenType` | `string` | Tipo do token (normalmente "refresh"). |
| `ClientID` | `string` | Client ID do aplicativo OAuth. |
| `User` | `string` | Email do usuário autorizador, quando presente. |
| `UserID` | `int64` | ID do usuário HubSpot autorizador. |
| `HubDomain` | `string` | Domínio da conta HubSpot. |
| `HubID` | `int64` | ID do portal HubSpot. |
| `Scopes` | `[]string` | Lista de escopos concedidos ao refresh token. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
info, _, err := client.OAuth.GetRefreshTokenInfo(ctx, hubspot.NewSecret("refresh-token-exemplo"))
if err != nil {
	return err
}
fmt.Println(info.HubID, info.HubDomain)
```

### OAuth.RefreshToken

Solicita um novo access token usando um refresh token OAuth 2.0. Nunca repete sozinha e oculta credenciais em erros.

**Quando usar:** Use quando quiser renovar manualmente um token; para renovação automática concorrente, prefira NewRefreshTokenSource.

**Rota da API:** `POST /oauth/v1/token`

```go
func (s *OAuthService) RefreshToken(ctx context.Context, params RefreshTokenParams) (OAuthTokenResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `params.ClientID` | `string` | Não | Client ID do aplicativo OAuth. |
| `params.ClientSecret` | `Secret` | Não | Client Secret do aplicativo encapsulado em Secret. |
| `params.RefreshToken` | `Secret` | Não | Refresh token atual encapsulado em Secret. |
| `params.Scope` | `string` | Não | Escopos solicitados opcionalmente na renovação. |

**Retorno:** `(OAuthTokenResult, *Response, error)`. Devolve OAuthTokenResult com o novo access token e prazo de validade.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AccessToken` | `Secret` | Access token OAuth 2.0 encapsulado em Secret. |
| `RefreshToken` | `Secret` | Refresh token OAuth 2.0 encapsulado em Secret. |
| `IDToken` | `Secret` | ID token OpenID Connect opcional encapsulado em Secret. |
| `TokenType` | `string` | Tipo do token (normalmente "bearer"). |
| `TokenUse` | `string` | Classificação de uso do token. |
| `ExpiresIn` | `int64` | Tempo de validade do access token em segundos (normalmente 1800). |
| `HubID` | `int64` | ID do portal HubSpot, quando retornado. |
| `UserID` | `int64` | ID do usuário autorizador, quando retornado. |
| `Scopes` | `[]string` | Lista de escopos concedidos, quando retornada. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
tok, _, err := client.OAuth.RefreshToken(ctx, hubspot.RefreshTokenParams{
	ClientID:     "client_exemplo_001",
	ClientSecret: hubspot.NewSecret("segredo_exemplo"),
	RefreshToken: hubspot.NewSecret("refresh-token-exemplo"),
})
if err != nil {
	return err
}
fmt.Println(tok.ExpiresIn)
```

## Objects

Operações genéricas de CRM Objects v3 para qualquer tipo de objeto (contatos, empresas, negócios, tickets, notas ou objetos customizados).

### Objects.All

Percorre todas as páginas de registros de qualquer tipo de objeto do CRM.

**Quando usar:** Use com for range para sincronizar todos os registros de um objeto padrão ou customizado sem gerenciar cursores.

**Rota da API:** Iterador Go que pagina Objects.List automaticamente.

```go
func (s *ObjectsService) All(ctx context.Context, objectType string, params ObjectListParams) iter.Seq2[Object, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `objectType` | `string` | Sim | Nome interno ou ID do tipo de objeto (por exemplo, "contacts", "deals" ou "2-123456"). |
| `params.Limit` | `int` | Não | Quantidade máxima de registros por página (até 100). |
| `params.After` | `string` | Não | Cursor devolvido na página anterior para avançar. |
| `params.Properties` | `[]string` | Não | Nomes internos das propriedades a retornar em cada registro. |
| `params.PropertiesWithHistory` | `[]string` | Não | Nomes das propriedades cujo histórico deve acompanhar cada registro. |
| `params.Associations` | `[]string` | Não | Tipos de objetos associados a incluir em cada registro. |
| `params.Archived` | `bool` | Não | Quando true, lista apenas registros arquivados na lixeira. |

**Retorno:** `iter.Seq2[Object, error]`. Devolve iter.Seq2[Object, error] emitindo cada registro.

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
for obj, err := range client.Objects.All(ctx, "contacts", hubspot.ObjectListParams{Limit: 100, Properties: []string{"email"}}) {
	if err != nil {
		return err
	}
	fmt.Println(obj.ID)
}
```

### Objects.Archive

Move um registro do CRM para a lixeira (soft delete), sem repetição automática.

**Quando usar:** Use para arquivar um registro mantendo possibilidade de restauração temporária na lixeira da HubSpot.

**Rota da API:** `DELETE /crm/v3/objects/{objectType}/{id}`

```go
func (s *ObjectsService) Archive(ctx context.Context, objectType, id string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `objectType` | `string` | Sim | Tipo do objeto do CRM. |
| `id` | `string` | Sim | Identificador numérico em texto do registro a arquivar. |

**Retorno:** `(*Response, error)`. Confirma o arquivamento retornando o *Response HTTP.

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
if _, err := client.Objects.Archive(ctx, "contacts", "101"); err != nil {
	return err
}
```

### Objects.BatchArchive

Arquiva até 100 registros do CRM na lixeira em uma única chamada não repetida.

**Quando usar:** Use ao arquivar vários registros de uma vez em rotinas de limpeza.

**Rota da API:** `POST /crm/v3/objects/{objectType}/batch/archive`

```go
func (s *ObjectsService) BatchArchive(ctx context.Context, objectType string, params BatchArchiveObjectsParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `objectType` | `string` | Sim | Tipo do objeto do CRM. |
| `params.Inputs.ID` | `string` | Sim | Identificador do registro no CRM. |

**Retorno:** `(*Response, error)`. Confirma o arquivamento em lote retornando o *Response HTTP.

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
if _, err := client.Objects.BatchArchive(ctx, "contacts", hubspot.BatchArchiveObjectsParams{
	Inputs: []hubspot.ObjectIDRef{{ID: "101"}, {ID: "102"}},
}); err != nil {
	return err
}
```

### Objects.BatchCreate

Cria até 100 registros do CRM em uma única chamada. Nunca repete sozinha; em HTTP 207 devolve BatchResult e ErrPartialSuccess.

**Quando usar:** Use para importar lotes de registros reduzindo consumo de limite de requisições.

**Rota da API:** `POST /crm/v3/objects/{objectType}/batch/create`

```go
func (s *ObjectsService) BatchCreate(ctx context.Context, objectType string, params BatchCreateObjectsParams) (BatchResult[Object], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `objectType` | `string` | Sim | Tipo do objeto do CRM. |
| `params.Inputs.Properties` | `Properties` | Sim | Propriedades iniciais gravadas no novo registro. |
| `params.Inputs.Associations.To.ID` | `string` | Sim | Identificador do registro no CRM. |
| `params.Inputs.Associations.Types.AssociationCategory` | `string` | Sim | Categoria do vínculo ("HUBSPOT_DEFINED", "USER_DEFINED" ou "INTEGRATOR_DEFINED"). |
| `params.Inputs.Associations.Types.AssociationTypeID` | `int64` | Sim | Identificador numérico do tipo de associação. |
| `params.Inputs.ObjectWriteTraceID` | `string` | Não | Identificador opcional de correlação ecoado na resposta do lote. |

**Retorno:** `(BatchResult[Object], *Response, error)`. Retorna BatchResult[Object] listando os registros criados e, em HTTP 207, os erros por item.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Status` | `string` | Estado final do lote ("COMPLETE", "PENDING", etc.). |
| `Results` | `[]T` | Itens processados com sucesso devolvidos pelo servidor. |
| `NumErrors` | `int` | Quantidade de itens com falha em respostas HTTP 207. |
| `Errors` | `[]BatchError` | Lista de falhas individuais em respostas HTTP 207. |
| `RequestedAt` | `time.Time` | Instante em que o lote foi solicitado. |
| `StartedAt` | `time.Time` | Instante em que a HubSpot iniciou o processamento. |
| `CompletedAt` | `time.Time` | Instante em que a HubSpot concluiu o processamento. |
| `Links` | `map[string]string` | URLs relacionadas retornadas pela HubSpot. |

**Erros para tratar:**

- `ErrPartialSuccess`: Alguns registros do lote falharam em HTTP 207. Inspecione BatchResult.Errors para corrigir e reenviar apenas os que falharam.
- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
res, _, err := client.Objects.BatchCreate(ctx, "contacts", hubspot.BatchCreateObjectsParams{
	Inputs: []hubspot.BatchCreateObjectInput{
		{Properties: hubspot.NewProperties(map[string]string{"email": "joao@example.com", "firstname": "João"})},
	},
})
if err != nil {
	return err
}
fmt.Println(len(res.Results))
```

### Objects.BatchRead

Lê até 100 registros do CRM por ID ou propriedade única em uma única chamada (somente leitura, com retry automático).

**Quando usar:** Use para buscar vários registros conhecidos de uma vez sem fazer chamadas individuais.

**Rota da API:** `POST /crm/v3/objects/{objectType}/batch/read`

```go
func (s *ObjectsService) BatchRead(ctx context.Context, objectType string, params BatchReadObjectsParams) (BatchResult[Object], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `objectType` | `string` | Sim | Tipo do objeto do CRM. |
| `params.Inputs.ID` | `string` | Sim | Identificador do registro no CRM. |
| `params.Properties` | `[]string` | Sim | Nomes internos das propriedades a retornar. |
| `params.PropertiesWithHistory` | `[]string` | Sim | Nomes internos das propriedades cujo histórico deve ser incluído. |
| `params.IDProperty` | `string` | Não | Propriedade única opcional usada em Inputs no lugar do ID numérico. |

**Retorno:** `(BatchResult[Object], *Response, error)`. Devolve BatchResult[Object] com os registros encontrados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Status` | `string` | Estado final do lote ("COMPLETE", "PENDING", etc.). |
| `Results` | `[]T` | Itens processados com sucesso devolvidos pelo servidor. |
| `NumErrors` | `int` | Quantidade de itens com falha em respostas HTTP 207. |
| `Errors` | `[]BatchError` | Lista de falhas individuais em respostas HTTP 207. |
| `RequestedAt` | `time.Time` | Instante em que o lote foi solicitado. |
| `StartedAt` | `time.Time` | Instante em que a HubSpot iniciou o processamento. |
| `CompletedAt` | `time.Time` | Instante em que a HubSpot concluiu o processamento. |
| `Links` | `map[string]string` | URLs relacionadas retornadas pela HubSpot. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
res, _, err := client.Objects.BatchRead(ctx, "contacts", hubspot.BatchReadObjectsParams{
	Inputs:     []hubspot.ObjectIDRef{{ID: "101"}, {ID: "102"}},
	Properties: []string{"email", "firstname"},
})
if err != nil {
	return err
}
fmt.Println(len(res.Results))
```

### Objects.BatchUpdate

Atualiza propriedades de até 100 registros do CRM em uma chamada. Nunca repete sozinha; em HTTP 207 devolve ErrPartialSuccess.

**Quando usar:** Use para atualizar em lote registros que já existem na HubSpot.

**Rota da API:** `POST /crm/v3/objects/{objectType}/batch/update`

```go
func (s *ObjectsService) BatchUpdate(ctx context.Context, objectType string, params BatchUpdateObjectsParams) (BatchResult[Object], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `objectType` | `string` | Sim | Tipo do objeto do CRM. |
| `params.Inputs.ID` | `string` | Sim | ID do registro ou valor da propriedade única indicada em IDProperty. |
| `params.Inputs.IDProperty` | `string` | Não | Propriedade única opcional usada para localizar o registro. |
| `params.Inputs.ObjectWriteTraceID` | `string` | Não | Identificador opcional de correlação ecoado na resposta do lote. |
| `params.Inputs.Properties` | `Properties` | Sim | Propriedades a gravar no registro. |

**Retorno:** `(BatchResult[Object], *Response, error)`. Retorna BatchResult[Object] trazendo os registros atualizados e falhas individuais em HTTP 207.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Status` | `string` | Estado final do lote ("COMPLETE", "PENDING", etc.). |
| `Results` | `[]T` | Itens processados com sucesso devolvidos pelo servidor. |
| `NumErrors` | `int` | Quantidade de itens com falha em respostas HTTP 207. |
| `Errors` | `[]BatchError` | Lista de falhas individuais em respostas HTTP 207. |
| `RequestedAt` | `time.Time` | Instante em que o lote foi solicitado. |
| `StartedAt` | `time.Time` | Instante em que a HubSpot iniciou o processamento. |
| `CompletedAt` | `time.Time` | Instante em que a HubSpot concluiu o processamento. |
| `Links` | `map[string]string` | URLs relacionadas retornadas pela HubSpot. |

**Erros para tratar:**

- `ErrPartialSuccess`: Parte das atualizações falhou em HTTP 207. Confira BatchResult.Errors para identificar os IDs com erro.
- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
res, _, err := client.Objects.BatchUpdate(ctx, "contacts", hubspot.BatchUpdateObjectsParams{
	Inputs: []hubspot.BatchUpdateObjectInput{
		{ID: "101", Properties: hubspot.NewProperties(map[string]string{"lifecyclestage": "customer"})},
	},
})
if err != nil {
	return err
}
fmt.Println(len(res.Results))
```

### Objects.BatchUpsert

Cria ou atualiza até 100 registros do CRM com base em uma propriedade única (como email). Nunca repete sozinha; em HTTP 207 devolve ErrPartialSuccess.

**Quando usar:** Use em sincronizações idempotentes por chave externa ou email sem precisar checar antes se o registro existe.

**Rota da API:** `POST /crm/v3/objects/{objectType}/batch/upsert`

```go
func (s *ObjectsService) BatchUpsert(ctx context.Context, objectType string, params BatchUpsertObjectsParams) (BatchResult[Object], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `objectType` | `string` | Sim | Tipo do objeto do CRM. |
| `params.Inputs.ID` | `string` | Sim | ID do registro ou valor da propriedade única indicada em IDProperty. |
| `params.Inputs.IDProperty` | `string` | Não | Propriedade única opcional usada para localizar o registro. |
| `params.Inputs.ObjectWriteTraceID` | `string` | Não | Identificador opcional de correlação ecoado na resposta do lote. |
| `params.Inputs.Properties` | `Properties` | Sim | Propriedades a gravar no registro. |

**Retorno:** `(BatchResult[Object], *Response, error)`. Devolve BatchResult[Object] indicando em Object.New quais registros foram criados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Status` | `string` | Estado final do lote ("COMPLETE", "PENDING", etc.). |
| `Results` | `[]T` | Itens processados com sucesso devolvidos pelo servidor. |
| `NumErrors` | `int` | Quantidade de itens com falha em respostas HTTP 207. |
| `Errors` | `[]BatchError` | Lista de falhas individuais em respostas HTTP 207. |
| `RequestedAt` | `time.Time` | Instante em que o lote foi solicitado. |
| `StartedAt` | `time.Time` | Instante em que a HubSpot iniciou o processamento. |
| `CompletedAt` | `time.Time` | Instante em que a HubSpot concluiu o processamento. |
| `Links` | `map[string]string` | URLs relacionadas retornadas pela HubSpot. |

**Erros para tratar:**

- `ErrPartialSuccess`: Parte dos itens do upsert falhou em HTTP 207. Leia BatchResult.Errors para tratar as falhas.
- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
res, _, err := client.Objects.BatchUpsert(ctx, "contacts", hubspot.BatchUpsertObjectsParams{
	Inputs: []hubspot.BatchUpdateObjectInput{
		{ID: "ana@example.com", IDProperty: "email", Properties: hubspot.NewProperties(map[string]string{"firstname": "Ana"})},
	},
})
if err != nil {
	return err
}
fmt.Println(len(res.Results))
```

### Objects.Create

Cria um novo registro de qualquer tipo de objeto do CRM, opcionalmente já vinculado a outros objetos (sem repetição automática).

**Quando usar:** Use para cadastrar um registro novo (como objeto customizado ou objeto padrão pelo nome).

**Rota da API:** `POST /crm/v3/objects/{objectType}`

```go
func (s *ObjectsService) Create(ctx context.Context, objectType string, params CreateObjectParams) (Object, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `objectType` | `string` | Sim | Tipo do objeto do CRM. |
| `params.Properties` | `Properties` | Sim | Mapa de propriedades iniciais do novo registro. |
| `params.Associations.To.ID` | `string` | Sim | Identificador do registro no CRM. |
| `params.Associations.Types.AssociationCategory` | `string` | Sim | Categoria do vínculo ("HUBSPOT_DEFINED", "USER_DEFINED" ou "INTEGRATOR_DEFINED"). |
| `params.Associations.Types.AssociationTypeID` | `int64` | Sim | Identificador numérico do tipo de associação. |

**Retorno:** `(Object, *Response, error)`. Devolve o Object criado com ID atribuído pela HubSpot.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador numérico em texto atribuído pela HubSpot. |
| `Properties` | `Properties` | Mapa tipado com os valores das propriedades do registro. |
| `PropertiesWithHistory` | `map[string][]PropertyHistoryEntry` | Histórico de valores por propriedade quando solicitado. |
| `Associations` | `map[string]ObjectAssociationCollection` | Coleções de registros associados quando solicitadas na consulta. |
| `CreatedAt` | `time.Time` | Data e hora de criação do registro. |
| `UpdatedAt` | `time.Time` | Data e hora da última atualização do registro. |
| `Archived` | `bool` | Indica se o registro está na lixeira. |
| `ArchivedAt` | `*time.Time` | Data e hora em que o registro foi arquivado, quando aplicável. |
| `New` | `bool` | Indica em BatchUpsert se o registro foi criado agora em vez de atualizado. |
| `ObjectWriteTraceID` | `string` | Identificador de correlação ecoado em operações de lote. |
| `URL` | `string` | Endereço web opcional do registro na interface da HubSpot. |
| `Warnings` | `[]ObjectWarning` | Avisos não fatais devolvidos junto com o registro. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
obj, _, err := client.Objects.Create(ctx, "contacts", hubspot.CreateObjectParams{
	Properties: hubspot.NewProperties(map[string]string{"email": "maria@example.com", "firstname": "Maria"}),
})
if err != nil {
	return err
}
fmt.Println(obj.ID)
```

### Objects.GDPRDelete

Exclui permanentemente um registro e seus dados em conformidade com GDPR/LGPD (ação irreversível e sem retry).

**Quando usar:** Use apenas quando houver pedido formal de exclusão definitiva de dados pessoais; o registro não pode ser recuperado.

**Rota da API:** `POST /crm/v3/objects/{objectType}/gdpr-delete`

```go
func (s *ObjectsService) GDPRDelete(ctx context.Context, objectType string, params GDPRDeleteParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `objectType` | `string` | Sim | Tipo do objeto do CRM. |
| `params.ObjectID` | `string` | Sim | ID do registro ou valor da propriedade única quando IDProperty é preenchido. |
| `params.IDProperty` | `string` | Não | Propriedade única opcional (como "email") usada para localizar o registro. |

**Retorno:** `(*Response, error)`. Entrega o *Response HTTP confirmando a exclusão definitiva GDPR.

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
if _, err := client.Objects.GDPRDelete(ctx, "contacts", hubspot.GDPRDeleteParams{
	ObjectID:   "ana@example.com",
	IDProperty: "email",
}); err != nil {
	return err
}
```

### Objects.Get

Consulta um registro do CRM por ID ou propriedade única (quando IDProperty é informado, o valor de id é mascarado em logs e erros).

**Quando usar:** Use para ler propriedades, histórico ou associações de um registro específico.

**Rota da API:** `GET /crm/v3/objects/{objectType}/{id}`

```go
func (s *ObjectsService) Get(ctx context.Context, objectType, id string, params ObjectGetParams) (Object, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `objectType` | `string` | Sim | Tipo do objeto do CRM. |
| `id` | `string` | Sim | ID do registro ou valor da propriedade única definida em IDProperty. |
| `params.Properties` | `[]string` | Não | Nomes internos das propriedades a incluir. |
| `params.PropertiesWithHistory` | `[]string` | Não | Nomes das propriedades cujo histórico completo deve vir na resposta. |
| `params.Associations` | `[]string` | Não | Tipos de objetos associados a incluir na resposta. |
| `params.Archived` | `bool` | Não | Quando true, permite consultar o registro mesmo arquivado. |
| `params.IDProperty` | `string` | Não | Nome de propriedade única (como "email") usada no lugar do ID numérico. |

**Retorno:** `(Object, *Response, error)`. Devolve o Object encontrado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador numérico em texto atribuído pela HubSpot. |
| `Properties` | `Properties` | Mapa tipado com os valores das propriedades do registro. |
| `PropertiesWithHistory` | `map[string][]PropertyHistoryEntry` | Histórico de valores por propriedade quando solicitado. |
| `Associations` | `map[string]ObjectAssociationCollection` | Coleções de registros associados quando solicitadas na consulta. |
| `CreatedAt` | `time.Time` | Data e hora de criação do registro. |
| `UpdatedAt` | `time.Time` | Data e hora da última atualização do registro. |
| `Archived` | `bool` | Indica se o registro está na lixeira. |
| `ArchivedAt` | `*time.Time` | Data e hora em que o registro foi arquivado, quando aplicável. |
| `New` | `bool` | Indica em BatchUpsert se o registro foi criado agora em vez de atualizado. |
| `ObjectWriteTraceID` | `string` | Identificador de correlação ecoado em operações de lote. |
| `URL` | `string` | Endereço web opcional do registro na interface da HubSpot. |
| `Warnings` | `[]ObjectWarning` | Avisos não fatais devolvidos junto com o registro. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
obj, _, err := client.Objects.Get(ctx, "contacts", "101", hubspot.ObjectGetParams{Properties: []string{"email", "firstname"}})
if err != nil {
	return err
}
fmt.Println(obj.Properties.String("email"))
```

### Objects.List

Lista uma página de registros de um tipo de objeto do CRM com cursor.

**Quando usar:** Use para paginar registros sob controle manual escolhendo quais propriedades e associações retornar.

**Rota da API:** `GET /crm/v3/objects/{objectType}`

```go
func (s *ObjectsService) List(ctx context.Context, objectType string, params ObjectListParams) (Page[Object], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `objectType` | `string` | Sim | Tipo do objeto do CRM. |
| `params.Limit` | `int` | Não | Quantidade máxima de registros por página (até 100). |
| `params.After` | `string` | Não | Cursor devolvido na página anterior para avançar. |
| `params.Properties` | `[]string` | Não | Nomes internos das propriedades a retornar em cada registro. |
| `params.PropertiesWithHistory` | `[]string` | Não | Nomes das propriedades cujo histórico deve acompanhar cada registro. |
| `params.Associations` | `[]string` | Não | Tipos de objetos associados a incluir em cada registro. |
| `params.Archived` | `bool` | Não | Quando true, lista apenas registros arquivados na lixeira. |

**Retorno:** `(Page[Object], *Response, error)`. Devolve Page[Object] com os registros da página e cursor.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Results` | `[]T` | Recursos retornados nesta página. |
| `Paging` | `*Paging` | Links e cursores para navegar entre páginas. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
page, _, err := client.Objects.List(ctx, "contacts", hubspot.ObjectListParams{Limit: 25, Properties: []string{"email"}})
if err != nil {
	return err
}
fmt.Println(len(page.Results))
```

### Objects.Merge

Funde dois registros do CRM em um único registro principal. Ação irreversível que nunca repete sozinha.

**Quando usar:** Use para deduplicar registros mantendo PrimaryObjectID como registro sobrevivente.

**Rota da API:** `POST /crm/v3/objects/{objectType}/merge`

```go
func (s *ObjectsService) Merge(ctx context.Context, objectType string, params MergeObjectsParams) (Object, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `objectType` | `string` | Sim | Tipo do objeto do CRM. |
| `params.PrimaryObjectID` | `string` | Sim | ID do registro principal que permanecerá ativo. |
| `params.ObjectIDToMerge` | `string` | Sim | ID do registro secundário que será incorporado ao principal. |

**Retorno:** `(Object, *Response, error)`. Devolve o Object sobrevivente após a fusão.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador numérico em texto atribuído pela HubSpot. |
| `Properties` | `Properties` | Mapa tipado com os valores das propriedades do registro. |
| `PropertiesWithHistory` | `map[string][]PropertyHistoryEntry` | Histórico de valores por propriedade quando solicitado. |
| `Associations` | `map[string]ObjectAssociationCollection` | Coleções de registros associados quando solicitadas na consulta. |
| `CreatedAt` | `time.Time` | Data e hora de criação do registro. |
| `UpdatedAt` | `time.Time` | Data e hora da última atualização do registro. |
| `Archived` | `bool` | Indica se o registro está na lixeira. |
| `ArchivedAt` | `*time.Time` | Data e hora em que o registro foi arquivado, quando aplicável. |
| `New` | `bool` | Indica em BatchUpsert se o registro foi criado agora em vez de atualizado. |
| `ObjectWriteTraceID` | `string` | Identificador de correlação ecoado em operações de lote. |
| `URL` | `string` | Endereço web opcional do registro na interface da HubSpot. |
| `Warnings` | `[]ObjectWarning` | Avisos não fatais devolvidos junto com o registro. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
merged, _, err := client.Objects.Merge(ctx, "contacts", hubspot.MergeObjectsParams{
	PrimaryObjectID: "101",
	ObjectIDToMerge: "102",
})
if err != nil {
	return err
}
fmt.Println(merged.ID)
```

### Objects.Search

Executa uma consulta filtrada e ordenada na CRM Search API (POST somente leitura, com retry automático).

**Quando usar:** Use para localizar registros por combinações de filtros, ordenação ou busca textual, respeitando o limite de 10.000 resultados.

**Rota da API:** `POST /crm/v3/objects/{objectType}/search`

```go
func (s *ObjectsService) Search(ctx context.Context, objectType string, params SearchObjectsParams) (SearchObjectsResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `objectType` | `string` | Sim | Tipo do objeto do CRM. |
| `params.FilterGroups.Filters.PropertyName` | `string` | Não | Nome interno da propriedade filtrada. |
| `params.FilterGroups.Filters.Operator` | `string` | Não | Operador de comparação da HubSpot (EQ, NEQ, GT, GTE, LT, LTE, BETWEEN, IN, NOT_IN, HAS_PROPERTY, NOT_HAS_PROPERTY, CONTAINS_TOKEN ou NOT_CONTAINS_TOKEN). |
| `params.FilterGroups.Filters.Value` | `string` | Não | Valor de comparação para operadores de valor único. |
| `params.FilterGroups.Filters.HighValue` | `string` | Não | Limite superior usado no operador BETWEEN. |
| `params.FilterGroups.Filters.Values` | `[]string` | Não | Lista de valores usada nos operadores IN e NOT_IN. |
| `params.Sorts` | `[]string` | Sim | Expressões de ordenação por propriedade (por exemplo, "createdate" ou "-amount"). |
| `params.Query` | `string` | Não | Texto livre opcional para busca full-text. |
| `params.Properties` | `[]string` | Sim | Propriedades a retornar em cada objeto encontrado. |
| `params.Limit` | `int` | Não | Quantidade máxima de resultados por página (até 100). |
| `params.After` | `string` | Não | Cursor retornado na página anterior da busca. |

**Retorno:** `(SearchObjectsResult, *Response, error)`. Devolve SearchObjectsResult com total de correspondências, página atual e cursor.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Total` | `int64` | Total de registros correspondentes reportado pela HubSpot. |
| `Results` | `[]Object` | Lista de objetos retornados nesta página. |
| `Paging` | `*Paging` | Links e cursores para avançar ou voltar na paginação. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
res, _, err := client.Objects.Search(ctx, "contacts", hubspot.SearchObjectsParams{
	FilterGroups: []hubspot.SearchFilterGroup{{Filters: []hubspot.SearchFilter{{PropertyName: "email", Operator: "EQ", Value: "ana@example.com"}}}},
	Properties:   []string{"email", "firstname"},
	Limit:        10,
})
if err != nil {
	return err
}
fmt.Println(res.Total, len(res.Results))
```

### Objects.SearchAll

Itera por todas as páginas de uma busca no CRM até o teto fixo de 10.000 registros (retorna ErrSearchLimitReached se houver mais).

**Quando usar:** Use com for range para percorrer todos os resultados de uma busca filtrada no CRM.

**Rota da API:** Iterador Go que pagina Objects.Search automaticamente até o limite de 10.000 resultados.

```go
func (s *ObjectsService) SearchAll(ctx context.Context, objectType string, params SearchObjectsParams) iter.Seq2[Object, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `objectType` | `string` | Sim | Tipo do objeto do CRM. |
| `params.FilterGroups.Filters.PropertyName` | `string` | Não | Nome interno da propriedade filtrada. |
| `params.FilterGroups.Filters.Operator` | `string` | Não | Operador de comparação da HubSpot (EQ, NEQ, GT, GTE, LT, LTE, BETWEEN, IN, NOT_IN, HAS_PROPERTY, NOT_HAS_PROPERTY, CONTAINS_TOKEN ou NOT_CONTAINS_TOKEN). |
| `params.FilterGroups.Filters.Value` | `string` | Não | Valor de comparação para operadores de valor único. |
| `params.FilterGroups.Filters.HighValue` | `string` | Não | Limite superior usado no operador BETWEEN. |
| `params.FilterGroups.Filters.Values` | `[]string` | Não | Lista de valores usada nos operadores IN e NOT_IN. |
| `params.Sorts` | `[]string` | Sim | Expressões de ordenação por propriedade (por exemplo, "createdate" ou "-amount"). |
| `params.Query` | `string` | Não | Texto livre opcional para busca full-text. |
| `params.Properties` | `[]string` | Sim | Propriedades a retornar em cada objeto encontrado. |
| `params.Limit` | `int` | Não | Quantidade máxima de resultados por página (até 100). |
| `params.After` | `string` | Não | Cursor retornado na página anterior da busca. |

**Retorno:** `iter.Seq2[Object, error]`. Devolve iter.Seq2[Object, error] emitindo cada registro encontrado.

**Erros para tratar:**

- `ErrSearchLimitReached`: A consulta ultrapassou 10.000 registros na HubSpot. Quebre a busca em janelas menores (por exemplo, faixas de createdate).
- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
for obj, err := range client.Objects.SearchAll(ctx, "deals", hubspot.SearchObjectsParams{
	FilterGroups: []hubspot.SearchFilterGroup{{Filters: []hubspot.SearchFilter{{PropertyName: "dealstage", Operator: "EQ", Value: "closedwon"}}}},
	Limit:        100,
}) {
	if err != nil {
		return err
	}
	fmt.Println(obj.ID)
}
```

### Objects.Update

Atualiza propriedades de um registro existente do CRM. Nunca repete sozinha; mascara id em logs quando IDProperty é usado.

**Quando usar:** Use para alterar uma ou mais propriedades de um registro já cadastrado.

**Rota da API:** `PATCH /crm/v3/objects/{objectType}/{id}`

```go
func (s *ObjectsService) Update(ctx context.Context, objectType, id string, params UpdateObjectParams) (Object, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `objectType` | `string` | Sim | Tipo do objeto do CRM. |
| `id` | `string` | Sim | ID do registro ou valor da propriedade única definida em IDProperty. |
| `params.Properties` | `Properties` | Sim | Propriedades e novos valores a gravar no registro. |

**Retorno:** `(Object, *Response, error)`. Devolve o Object atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador numérico em texto atribuído pela HubSpot. |
| `Properties` | `Properties` | Mapa tipado com os valores das propriedades do registro. |
| `PropertiesWithHistory` | `map[string][]PropertyHistoryEntry` | Histórico de valores por propriedade quando solicitado. |
| `Associations` | `map[string]ObjectAssociationCollection` | Coleções de registros associados quando solicitadas na consulta. |
| `CreatedAt` | `time.Time` | Data e hora de criação do registro. |
| `UpdatedAt` | `time.Time` | Data e hora da última atualização do registro. |
| `Archived` | `bool` | Indica se o registro está na lixeira. |
| `ArchivedAt` | `*time.Time` | Data e hora em que o registro foi arquivado, quando aplicável. |
| `New` | `bool` | Indica em BatchUpsert se o registro foi criado agora em vez de atualizado. |
| `ObjectWriteTraceID` | `string` | Identificador de correlação ecoado em operações de lote. |
| `URL` | `string` | Endereço web opcional do registro na interface da HubSpot. |
| `Warnings` | `[]ObjectWarning` | Avisos não fatais devolvidos junto com o registro. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
obj, _, err := client.Objects.Update(ctx, "contacts", "101", hubspot.UpdateObjectParams{
	Properties: hubspot.NewProperties(map[string]string{"jobtitle": "Diretora Comercial"}),
})
if err != nil {
	return err
}
fmt.Println(obj.ID)
```

## Owners

Consulta de proprietários do CRM (usuários e filas) para atribuição de registros (Owners v3).

### Owners.All

Percorre todas as páginas de proprietários (usuários e filas) do CRM.

**Quando usar:** Use com for range para montar o catálogo completo de responsáveis disponíveis para atribuição.

**Rota da API:** Iterador Go que pagina Owners.List automaticamente.

```go
func (s *OwnersService) All(ctx context.Context, params OwnerListParams) iter.Seq2[Owner, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `params.Email` | `string` | Não | Filtra proprietários por endereço de email exato. |
| `params.After` | `string` | Não | Cursor de paginação da página anterior. |
| `params.Limit` | `int` | Não | Quantidade máxima de proprietários por página (até 500). |
| `params.Archived` | `bool` | Não | Quando true, lista apenas proprietários arquivados. |

**Retorno:** `iter.Seq2[Owner, error]`. Devolve iter.Seq2[Owner, error] emitindo cada proprietário encontrado.

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
for owner, err := range client.Owners.All(ctx, hubspot.OwnerListParams{Limit: 100}) {
	if err != nil {
		return err
	}
	fmt.Println(owner.ID, owner.Email)
}
```

### Owners.Get

Consulta um proprietário do CRM pelo owner ID ou pelo user ID (quando IDProperty é "userId").

**Quando usar:** Use para obter nome, email e times de um responsável específico.

**Rota da API:** `GET /crm/v3/owners/{id}`

```go
func (s *OwnersService) Get(ctx context.Context, id string, params OwnerGetParams) (Owner, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `id` | `string` | Sim | ID do proprietário ou do usuário HubSpot conforme IDProperty. |
| `params.IDProperty` | `string` | Não | Define se o identificador passado é "id" (owner ID) ou "userId". |
| `params.Archived` | `bool` | Não | Quando true, retorna o proprietário mesmo se arquivado. |

**Retorno:** `(Owner, *Response, error)`. Devolve Owner com dados do usuário ou fila e seus times.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador do proprietário na HubSpot. |
| `Email` | `string` | Endereço de email do proprietário, quando disponível. |
| `Type` | `string` | Tipo do proprietário ("PERSON" ou "QUEUE"). |
| `FirstName` | `string` | Primeiro nome do proprietário. |
| `LastName` | `string` | Sobrenome do proprietário. |
| `UserID` | `int64` | Identificador de usuário ativo na HubSpot. |
| `UserIDIncludingInactive` | `int64` | Identificador de usuário incluindo contas desativadas. |
| `CreatedAt` | `time.Time` | Data e hora de criação do proprietário. |
| `UpdatedAt` | `time.Time` | Data e hora da última atualização. |
| `Archived` | `bool` | Indica se o proprietário está arquivado. |
| `Teams` | `[]OwnerTeam` | Times da HubSpot aos quais o proprietário pertence. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
owner, _, err := client.Owners.Get(ctx, "4001", hubspot.OwnerGetParams{IDProperty: "id"})
if err != nil {
	return err
}
fmt.Println(owner.FirstName, owner.LastName)
```

### Owners.List

Lista uma página de proprietários do CRM, com filtro opcional por email ou arquivados.

**Quando usar:** Use para buscar um responsável por email exato ou paginar proprietários sob controle manual.

**Rota da API:** `GET /crm/v3/owners`

```go
func (s *OwnersService) List(ctx context.Context, params OwnerListParams) (Page[Owner], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `params.Email` | `string` | Não | Filtra proprietários por endereço de email exato. |
| `params.After` | `string` | Não | Cursor de paginação da página anterior. |
| `params.Limit` | `int` | Não | Quantidade máxima de proprietários por página (até 500). |
| `params.Archived` | `bool` | Não | Quando true, lista apenas proprietários arquivados. |

**Retorno:** `(Page[Owner], *Response, error)`. Devolve Page[Owner] com os proprietários encontrados e cursor da próxima página.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Results` | `[]T` | Recursos retornados nesta página. |
| `Paging` | `*Paging` | Links e cursores para navegar entre páginas. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
page, _, err := client.Owners.List(ctx, hubspot.OwnerListParams{Email: "vendedor@example.com", Limit: 20})
if err != nil {
	return err
}
fmt.Println(len(page.Results))
```

## Pipelines

Gestão de funis (pipelines) e estágios de negócios, tickets e objetos customizados (Pipelines v3).

### Pipelines.Create

Cria um novo funil (pipeline) com seus estágios iniciais para negócios, tickets ou objeto customizado (sem retry automático).

**Quando usar:** Use ao estruturar um novo funil comercial ou de atendimento na HubSpot.

**Rota da API:** `POST /crm/v3/pipelines/{objectType}`

```go
func (s *PipelinesService) Create(ctx context.Context, objectType string, params CreatePipelineParams) (Pipeline, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `objectType` | `string` | Sim | Tipo do objeto do pipeline (por exemplo, "deals" ou "tickets"). |
| `params.Label` | `string` | Sim | Nome legível do pipeline. |
| `params.DisplayOrder` | `int` | Sim | Posição de exibição do pipeline na interface. |
| `params.Stages.Label` | `string` | Sim | Nome legível do estágio. |
| `params.Stages.DisplayOrder` | `int` | Sim | Posição do estágio dentro do pipeline. |
| `params.Stages.Metadata` | `map[string]string` | Não | Atributos extras do estágio (como probability ou ticketState). |
| `params.Stages.StageID` | `string` | Não | Identificador customizado opcional para o estágio. |
| `params.PipelineID` | `string` | Não | Identificador customizado opcional para o pipeline. |

**Retorno:** `(Pipeline, *Response, error)`. Devolve o Pipeline criado com seus estágios.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador do pipeline. |
| `Label` | `string` | Nome legível do pipeline. |
| `DisplayOrder` | `int` | Ordem de exibição na interface da HubSpot. |
| `Stages` | `[]PipelineStage` | Estágios ordenados pertencentes ao pipeline. |
| `CreatedAt` | `time.Time` | Data e hora de criação do pipeline. |
| `UpdatedAt` | `time.Time` | Data e hora da última atualização. |
| `Archived` | `bool` | Indica se o pipeline está arquivado. |
| `ArchivedAt` | `*time.Time` | Data e hora do arquivamento, quando aplicável. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
p, _, err := client.Pipelines.Create(ctx, "deals", hubspot.CreatePipelineParams{
	Label:        "Vendas B2B",
	DisplayOrder: 1,
	Stages: []hubspot.CreateStageParams{
		{Label: "Qualificação", DisplayOrder: 0, Metadata: map[string]string{"probability": "0.2"}},
	},
})
if err != nil {
	return err
}
fmt.Println(p.ID)
```

### Pipelines.CreateStage

Adiciona um novo estágio a um pipeline existente em chamada única.

**Quando usar:** Use para inserir uma nova etapa no funil de negócios ou tickets.

**Rota da API:** `POST /crm/v3/pipelines/{objectType}/{pipelineID}/stages`

```go
func (s *PipelinesService) CreateStage(ctx context.Context, objectType, pipelineID string, params CreateStageParams) (PipelineStage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `objectType` | `string` | Sim | Tipo do objeto do pipeline. |
| `pipelineID` | `string` | Sim | Identificador do pipeline. |
| `params.Label` | `string` | Sim | Nome legível do estágio. |
| `params.DisplayOrder` | `int` | Sim | Posição do estágio dentro do pipeline. |
| `params.Metadata` | `map[string]string` | Não | Atributos extras do estágio (como probability ou ticketState). |
| `params.StageID` | `string` | Não | Identificador customizado opcional para o estágio. |

**Retorno:** `(PipelineStage, *Response, error)`. Devolve o PipelineStage criado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador do estágio. |
| `Label` | `string` | Nome legível do estágio. |
| `DisplayOrder` | `int` | Posição do estágio no funil. |
| `Metadata` | `map[string]string` | Mapa de atributos do estágio (como probability ou isClosed). |
| `WritePermissions` | `string` | Regra de quem pode mover registros para este estágio. |
| `CreatedAt` | `time.Time` | Data e hora de criação do estágio. |
| `UpdatedAt` | `time.Time` | Data e hora da última atualização. |
| `Archived` | `bool` | Indica se o estágio está arquivado. |
| `ArchivedAt` | `*time.Time` | Data e hora do arquivamento, quando aplicável. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
st, _, err := client.Pipelines.CreateStage(ctx, "deals", "default", hubspot.CreateStageParams{
	Label:        "Negociação",
	DisplayOrder: 3,
	Metadata:     map[string]string{"probability": "0.6"},
})
if err != nil {
	return err
}
fmt.Println(st.ID)
```

### Pipelines.Delete

Exclui um pipeline do CRM sem repetição automática.

**Quando usar:** Use para remover um funil sem registros ativos, ativando validações de referência quando necessário.

**Rota da API:** `DELETE /crm/v3/pipelines/{objectType}/{pipelineID}`

```go
func (s *PipelinesService) Delete(ctx context.Context, objectType, pipelineID string, params DeletePipelineParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `objectType` | `string` | Sim | Tipo do objeto do pipeline. |
| `pipelineID` | `string` | Sim | Identificador do pipeline a excluir. |
| `params.ValidateReferencesBeforeDelete` | `bool` | Não | Quando true, verifica referências antes de permitir a exclusão. |
| `params.ValidateDealStageUsagesBeforeDelete` | `bool` | Não | Quando true, verifica se há negócios usando estágios do funil. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando a exclusão do funil.

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
if _, err := client.Pipelines.Delete(ctx, "deals", "pipe_exemplo_001", hubspot.DeletePipelineParams{
	ValidateReferencesBeforeDelete: true,
}); err != nil {
	return err
}
```

### Pipelines.DeleteStage

Exclui um estágio de um pipeline do CRM sem repetição automática.

**Quando usar:** Use para remover uma etapa obsoleta do funil após mover os registros existentes.

**Rota da API:** `DELETE /crm/v3/pipelines/{objectType}/{pipelineID}/stages/{stageID}`

```go
func (s *PipelinesService) DeleteStage(ctx context.Context, objectType, pipelineID, stageID string, params DeleteStageParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `objectType` | `string` | Sim | Tipo do objeto do pipeline. |
| `pipelineID` | `string` | Sim | Identificador do pipeline. |
| `stageID` | `string` | Sim | Identificador do estágio a excluir. |
| `params.ValidateReferencesBeforeDelete` | `bool` | Não | Quando true, verifica referências antes de excluir o estágio. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando a exclusão do estágio.

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
if _, err := client.Pipelines.DeleteStage(ctx, "deals", "default", "stage_exemplo_001", hubspot.DeleteStageParams{
	ValidateReferencesBeforeDelete: true,
}); err != nil {
	return err
}
```

### Pipelines.Get

Consulta os detalhes e a lista ordenada de estágios de um pipeline específico.

**Quando usar:** Use para inspecionar um funil conhecido pelo ID.

**Rota da API:** `GET /crm/v3/pipelines/{objectType}/{pipelineID}`

```go
func (s *PipelinesService) Get(ctx context.Context, objectType, pipelineID string) (Pipeline, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `objectType` | `string` | Sim | Tipo do objeto do pipeline. |
| `pipelineID` | `string` | Sim | Identificador do pipeline. |

**Retorno:** `(Pipeline, *Response, error)`. Devolve o Pipeline encontrado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador do pipeline. |
| `Label` | `string` | Nome legível do pipeline. |
| `DisplayOrder` | `int` | Ordem de exibição na interface da HubSpot. |
| `Stages` | `[]PipelineStage` | Estágios ordenados pertencentes ao pipeline. |
| `CreatedAt` | `time.Time` | Data e hora de criação do pipeline. |
| `UpdatedAt` | `time.Time` | Data e hora da última atualização. |
| `Archived` | `bool` | Indica se o pipeline está arquivado. |
| `ArchivedAt` | `*time.Time` | Data e hora do arquivamento, quando aplicável. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
p, _, err := client.Pipelines.Get(ctx, "deals", "default")
if err != nil {
	return err
}
fmt.Println(p.Label, len(p.Stages))
```

### Pipelines.List

Lista todos os pipelines configurados para um tipo de objeto (como "deals" ou "tickets").

**Quando usar:** Use para mapear IDs de funis e estágios antes de criar ou mover negócios e tickets.

**Rota da API:** `GET /crm/v3/pipelines/{objectType}`

```go
func (s *PipelinesService) List(ctx context.Context, objectType string) ([]Pipeline, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `objectType` | `string` | Sim | Tipo do objeto do CRM. |

**Retorno:** `([]Pipeline, *Response, error)`. Devolve a lista completa de Pipeline do objeto.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador do pipeline. |
| `Label` | `string` | Nome legível do pipeline. |
| `DisplayOrder` | `int` | Ordem de exibição na interface da HubSpot. |
| `Stages` | `[]PipelineStage` | Estágios ordenados pertencentes ao pipeline. |
| `CreatedAt` | `time.Time` | Data e hora de criação do pipeline. |
| `UpdatedAt` | `time.Time` | Data e hora da última atualização. |
| `Archived` | `bool` | Indica se o pipeline está arquivado. |
| `ArchivedAt` | `*time.Time` | Data e hora do arquivamento, quando aplicável. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
pipes, _, err := client.Pipelines.List(ctx, "deals")
if err != nil {
	return err
}
fmt.Println(len(pipes))
```

### Pipelines.ListStages

Lista todos os estágios pertencentes a um pipeline específico.

**Quando usar:** Use para obter IDs, probabilidades e ordem das etapas de um funil.

**Rota da API:** `GET /crm/v3/pipelines/{objectType}/{pipelineID}/stages`

```go
func (s *PipelinesService) ListStages(ctx context.Context, objectType, pipelineID string) ([]PipelineStage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `objectType` | `string` | Sim | Tipo do objeto do pipeline. |
| `pipelineID` | `string` | Sim | Identificador do pipeline. |

**Retorno:** `([]PipelineStage, *Response, error)`. Devolve a lista de PipelineStage do funil.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador do estágio. |
| `Label` | `string` | Nome legível do estágio. |
| `DisplayOrder` | `int` | Posição do estágio no funil. |
| `Metadata` | `map[string]string` | Mapa de atributos do estágio (como probability ou isClosed). |
| `WritePermissions` | `string` | Regra de quem pode mover registros para este estágio. |
| `CreatedAt` | `time.Time` | Data e hora de criação do estágio. |
| `UpdatedAt` | `time.Time` | Data e hora da última atualização. |
| `Archived` | `bool` | Indica se o estágio está arquivado. |
| `ArchivedAt` | `*time.Time` | Data e hora do arquivamento, quando aplicável. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
stages, _, err := client.Pipelines.ListStages(ctx, "deals", "default")
if err != nil {
	return err
}
fmt.Println(len(stages))
```

### Pipelines.Update

Atualiza parcialmente nome, ordem de exibição ou arquivamento de um pipeline sem retry.

**Quando usar:** Use para renomear ou reordenar um funil existente.

**Rota da API:** `PATCH /crm/v3/pipelines/{objectType}/{pipelineID}`

```go
func (s *PipelinesService) Update(ctx context.Context, objectType, pipelineID string, params UpdatePipelineParams) (Pipeline, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `objectType` | `string` | Sim | Tipo do objeto do pipeline. |
| `pipelineID` | `string` | Sim | Identificador do pipeline a atualizar. |
| `params.Label` | `*string` | Não | Novo nome legível do pipeline. |
| `params.DisplayOrder` | `*int` | Não | Nova posição de exibição na interface. |
| `params.Archived` | `*bool` | Não | Define se o pipeline fica arquivado ou ativo. |

**Retorno:** `(Pipeline, *Response, error)`. Devolve o Pipeline atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador do pipeline. |
| `Label` | `string` | Nome legível do pipeline. |
| `DisplayOrder` | `int` | Ordem de exibição na interface da HubSpot. |
| `Stages` | `[]PipelineStage` | Estágios ordenados pertencentes ao pipeline. |
| `CreatedAt` | `time.Time` | Data e hora de criação do pipeline. |
| `UpdatedAt` | `time.Time` | Data e hora da última atualização. |
| `Archived` | `bool` | Indica se o pipeline está arquivado. |
| `ArchivedAt` | `*time.Time` | Data e hora do arquivamento, quando aplicável. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
label := "Vendas Enterprise"
p, _, err := client.Pipelines.Update(ctx, "deals", "default", hubspot.UpdatePipelineParams{Label: &label})
if err != nil {
	return err
}
fmt.Println(p.Label)
```

### Pipelines.UpdateStage

Atualiza parcialmente rótulo, ordem, metadados ou arquivamento de um estágio de pipeline sem retry.

**Quando usar:** Use para ajustar probabilidade, nome ou posição de uma etapa no funil.

**Rota da API:** `PATCH /crm/v3/pipelines/{objectType}/{pipelineID}/stages/{stageID}`

```go
func (s *PipelinesService) UpdateStage(ctx context.Context, objectType, pipelineID, stageID string, params UpdateStageParams) (PipelineStage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `objectType` | `string` | Sim | Tipo do objeto do pipeline. |
| `pipelineID` | `string` | Sim | Identificador do pipeline. |
| `stageID` | `string` | Sim | Identificador do estágio a atualizar. |
| `params.Label` | `*string` | Não | Novo nome legível do estágio. |
| `params.DisplayOrder` | `*int` | Não | Nova posição do estágio no funil. |
| `params.Archived` | `*bool` | Não | Define se o estágio fica arquivado ou ativo. |
| `params.Metadata` | `map[string]string` | Não | Novo mapa de metadados do estágio. |

**Retorno:** `(PipelineStage, *Response, error)`. Devolve o PipelineStage atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador do estágio. |
| `Label` | `string` | Nome legível do estágio. |
| `DisplayOrder` | `int` | Posição do estágio no funil. |
| `Metadata` | `map[string]string` | Mapa de atributos do estágio (como probability ou isClosed). |
| `WritePermissions` | `string` | Regra de quem pode mover registros para este estágio. |
| `CreatedAt` | `time.Time` | Data e hora de criação do estágio. |
| `UpdatedAt` | `time.Time` | Data e hora da última atualização. |
| `Archived` | `bool` | Indica se o estágio está arquivado. |
| `ArchivedAt` | `*time.Time` | Data e hora do arquivamento, quando aplicável. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
label := "Proposta Enviada"
st, _, err := client.Pipelines.UpdateStage(ctx, "deals", "default", "stage_exemplo_001", hubspot.UpdateStageParams{Label: &label})
if err != nil {
	return err
}
fmt.Println(st.Label)
```

## Properties

Criação, consulta, edição e arquivamento de definições de propriedades do CRM (Properties v3).

### Properties.Create

Cria uma nova definição de propriedade customizada em um tipo de objeto do CRM. Nunca repete sozinha (o Type é imutável após a criação).

**Quando usar:** Use para provisionar campos próprios exigidos pela sua integração antes de sincronizar registros.

**Rota da API:** `POST /crm/v3/properties/{objectType}`

```go
func (s *PropertiesService) Create(ctx context.Context, objectType string, params CreatePropertyParams) (Property, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `objectType` | `string` | Sim | Tipo do objeto onde a propriedade será criada. |
| `params.Name` | `string` | Sim | Nome interno da propriedade (letras minúsculas, dígitos e sublinhado). |
| `params.Label` | `string` | Sim | Rótulo exibido na interface da HubSpot. |
| `params.Type` | `string` | Sim | Tipo de dado da propriedade (imutável após criação). |
| `params.FieldType` | `string` | Sim | Tipo de campo exibido nos formulários e telas. |
| `params.GroupName` | `string` | Sim | Nome interno do grupo onde a propriedade será organizada. |
| `params.Description` | `string` | Não | Texto explicativo opcional sobre o uso da propriedade. |
| `params.DisplayOrder` | `*int` | Não | Posição opcional da propriedade dentro do grupo. |
| `params.Options.Label` | `string` | Sim | Rótulo exibido ao usuário na interface. |
| `params.Options.Value` | `string` | Sim | Valor interno gravado nos registros do CRM. |
| `params.Options.Description` | `string` | Não | Descrição opcional da opção. |
| `params.Options.DisplayOrder` | `int` | Não | Posição da opção na lista suspensa. |
| `params.Options.Hidden` | `bool` | Sim | Quando true, oculta a opção para novas seleções. |
| `params.HasUniqueValue` | `*bool` | Não | Quando true, impede valores duplicados entre registros. |
| `params.Hidden` | `*bool` | Não | Quando true, oculta a propriedade na interface. |
| `params.FormField` | `*bool` | Não | Quando true, permite usar a propriedade em formulários. |
| `params.ExternalOptions` | `*bool` | Não | Quando true, indica que as opções são gerenciadas externamente. |
| `params.CalculationFormula` | `string` | Não | Fórmula usada em propriedades calculadas. |
| `params.CurrencyPropertyName` | `string` | Não | Nome da propriedade de moeda associada. |
| `params.DataSensitivity` | `string` | Não | Classificação de sensibilidade de dados na HubSpot. |
| `params.NumberDisplayHint` | `string` | Não | Formato de exibição de valores numéricos. |
| `params.TextDisplayHint` | `string` | Não | Formato de exibição de valores de texto. |
| `params.ReferencedObjectType` | `string` | Não | Tipo de objeto referenciado em propriedades de referência. |
| `params.ShowCurrencySymbol` | `*bool` | Não | Quando true, exibe o símbolo monetário junto ao número. |

**Retorno:** `(Property, *Response, error)`. Devolve a Property criada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Name` | `string` | Nome interno usado nas requisições da API. |
| `Label` | `string` | Rótulo legível exibido na interface da HubSpot. |
| `Type` | `string` | Tipo de dado ("string", "number", "date", "datetime", "enumeration", "bool", "object_coordinates" ou "json"). |
| `FieldType` | `string` | Controle visual usado para editar a propriedade. |
| `Description` | `string` | Explicação do propósito da propriedade. |
| `GroupName` | `string` | Nome interno do grupo da propriedade. |
| `Options` | `[]PropertyOption` | Opções disponíveis em propriedades do tipo enumeração. |
| `DisplayOrder` | `int` | Posição de exibição dentro do grupo. |
| `Calculated` | `bool` | Indica se a HubSpot calcula o valor automaticamente. |
| `CalculationFormula` | `string` | Fórmula de cálculo quando Calculated é true. |
| `ExternalOptions` | `bool` | Indica se as opções vêm de uma fonte externa. |
| `HasUniqueValue` | `bool` | Indica se os valores precisam ser únicos entre registros. |
| `Hidden` | `bool` | Indica se a propriedade está oculta na interface. |
| `HubSpotDefined` | `bool` | Indica se é uma propriedade nativa da HubSpot. |
| `FormField` | `bool` | Indica se pode ser incluída em formulários. |
| `ShowCurrencySymbol` | `bool` | Indica se exibe símbolo monetário. |
| `CurrencyPropertyName` | `string` | Propriedade de moeda vinculada a este campo. |
| `DataSensitivity` | `string` | Nível de sensibilidade de dados configurado. |
| `SensitiveDataCategories` | `[]string` | Categorias de dados sensíveis marcadas na propriedade. |
| `DateDisplayHint` | `string` | Regra de formatação visual para datas. |
| `NumberDisplayHint` | `string` | Regra de formatação visual para números. |
| `TextDisplayHint` | `string` | Regra de formatação visual para texto. |
| `ReferencedObjectType` | `string` | Tipo de objeto destino em propriedades de referência. |
| `ModificationMetadata` | `*PropertyModificationMetadata` | Regras de imutabilidade e arquivamento da propriedade. |
| `CreatedUserID` | `string` | ID do usuário que criou a propriedade. |
| `UpdatedUserID` | `string` | ID do usuário que alterou a propriedade por último. |
| `CreatedAt` | `*time.Time` | Data e hora de criação da propriedade. |
| `UpdatedAt` | `*time.Time` | Data e hora da última alteração. |
| `Archived` | `bool` | Indica se a propriedade está arquivada. |
| `ArchivedAt` | `*time.Time` | Data e hora do arquivamento, quando aplicável. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
prop, _, err := client.Properties.Create(ctx, "contacts", hubspot.CreatePropertyParams{
	Name:      "codigo_erp",
	Label:     "Código ERP",
	Type:      "string",
	FieldType: "text",
	GroupName: "contactinformation",
})
if err != nil {
	return err
}
fmt.Println(prop.Name)
```

### Properties.Delete

Arquiva (remove) uma definição de propriedade do CRM sem repetição automática.

**Quando usar:** Use para remover propriedades customizadas que não devem mais aparecer nos registros.

**Rota da API:** `DELETE /crm/v3/properties/{objectType}/{propertyName}`

```go
func (s *PropertiesService) Delete(ctx context.Context, objectType, propertyName string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `objectType` | `string` | Sim | Tipo do objeto do CRM. |
| `propertyName` | `string` | Sim | Nome interno da propriedade a arquivar. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando o arquivamento da propriedade.

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
if _, err := client.Properties.Delete(ctx, "contacts", "codigo_erp"); err != nil {
	return err
}
```

### Properties.Get

Consulta o esquema completo de uma propriedade do CRM pelo nome interno.

**Quando usar:** Use para inspecionar tipo, opções de enumeração e restrições de edição de um campo.

**Rota da API:** `GET /crm/v3/properties/{objectType}/{propertyName}`

```go
func (s *PropertiesService) Get(ctx context.Context, objectType, propertyName string, params PropertyGetParams) (Property, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `objectType` | `string` | Sim | Tipo do objeto do CRM. |
| `propertyName` | `string` | Sim | Nome interno da propriedade consultada. |
| `params.Archived` | `bool` | Não | Quando true, retorna a propriedade mesmo arquivada. |
| `params.Properties` | `string` | Não | Filtra quais metadados da definição vêm na resposta. |
| `params.DataSensitivity` | `string` | Não | Filtra pelo nível de sensibilidade de dados. |
| `params.Locale` | `string` | Não | Idioma opcional para rótulos traduzidos. |

**Retorno:** `(Property, *Response, error)`. Devolve a definição de Property encontrada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Name` | `string` | Nome interno usado nas requisições da API. |
| `Label` | `string` | Rótulo legível exibido na interface da HubSpot. |
| `Type` | `string` | Tipo de dado ("string", "number", "date", "datetime", "enumeration", "bool", "object_coordinates" ou "json"). |
| `FieldType` | `string` | Controle visual usado para editar a propriedade. |
| `Description` | `string` | Explicação do propósito da propriedade. |
| `GroupName` | `string` | Nome interno do grupo da propriedade. |
| `Options` | `[]PropertyOption` | Opções disponíveis em propriedades do tipo enumeração. |
| `DisplayOrder` | `int` | Posição de exibição dentro do grupo. |
| `Calculated` | `bool` | Indica se a HubSpot calcula o valor automaticamente. |
| `CalculationFormula` | `string` | Fórmula de cálculo quando Calculated é true. |
| `ExternalOptions` | `bool` | Indica se as opções vêm de uma fonte externa. |
| `HasUniqueValue` | `bool` | Indica se os valores precisam ser únicos entre registros. |
| `Hidden` | `bool` | Indica se a propriedade está oculta na interface. |
| `HubSpotDefined` | `bool` | Indica se é uma propriedade nativa da HubSpot. |
| `FormField` | `bool` | Indica se pode ser incluída em formulários. |
| `ShowCurrencySymbol` | `bool` | Indica se exibe símbolo monetário. |
| `CurrencyPropertyName` | `string` | Propriedade de moeda vinculada a este campo. |
| `DataSensitivity` | `string` | Nível de sensibilidade de dados configurado. |
| `SensitiveDataCategories` | `[]string` | Categorias de dados sensíveis marcadas na propriedade. |
| `DateDisplayHint` | `string` | Regra de formatação visual para datas. |
| `NumberDisplayHint` | `string` | Regra de formatação visual para números. |
| `TextDisplayHint` | `string` | Regra de formatação visual para texto. |
| `ReferencedObjectType` | `string` | Tipo de objeto destino em propriedades de referência. |
| `ModificationMetadata` | `*PropertyModificationMetadata` | Regras de imutabilidade e arquivamento da propriedade. |
| `CreatedUserID` | `string` | ID do usuário que criou a propriedade. |
| `UpdatedUserID` | `string` | ID do usuário que alterou a propriedade por último. |
| `CreatedAt` | `*time.Time` | Data e hora de criação da propriedade. |
| `UpdatedAt` | `*time.Time` | Data e hora da última alteração. |
| `Archived` | `bool` | Indica se a propriedade está arquivada. |
| `ArchivedAt` | `*time.Time` | Data e hora do arquivamento, quando aplicável. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
prop, _, err := client.Properties.Get(ctx, "contacts", "email", hubspot.PropertyGetParams{Locale: "pt-BR"})
if err != nil {
	return err
}
fmt.Println(prop.Label, prop.Type)
```

### Properties.List

Lista todas as definições de propriedades de um tipo de objeto do CRM.

**Quando usar:** Use para descobrir os nomes internos válidos de campos antes de ler ou gravar objetos.

**Rota da API:** `GET /crm/v3/properties/{objectType}`

```go
func (s *PropertiesService) List(ctx context.Context, objectType string, params PropertyListParams) ([]Property, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `objectType` | `string` | Sim | Tipo do objeto do CRM. |
| `params.Archived` | `bool` | Não | Quando true, lista apenas propriedades arquivadas. |
| `params.Properties` | `string` | Não | Filtra quais metadados das definições vêm na resposta. |
| `params.DataSensitivity` | `string` | Não | Filtra pelo nível de sensibilidade de dados. |
| `params.Locale` | `string` | Não | Idioma opcional para rótulos traduzidos. |

**Retorno:** `([]Property, *Response, error)`. Devolve a lista de Property configuradas no objeto.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Name` | `string` | Nome interno usado nas requisições da API. |
| `Label` | `string` | Rótulo legível exibido na interface da HubSpot. |
| `Type` | `string` | Tipo de dado ("string", "number", "date", "datetime", "enumeration", "bool", "object_coordinates" ou "json"). |
| `FieldType` | `string` | Controle visual usado para editar a propriedade. |
| `Description` | `string` | Explicação do propósito da propriedade. |
| `GroupName` | `string` | Nome interno do grupo da propriedade. |
| `Options` | `[]PropertyOption` | Opções disponíveis em propriedades do tipo enumeração. |
| `DisplayOrder` | `int` | Posição de exibição dentro do grupo. |
| `Calculated` | `bool` | Indica se a HubSpot calcula o valor automaticamente. |
| `CalculationFormula` | `string` | Fórmula de cálculo quando Calculated é true. |
| `ExternalOptions` | `bool` | Indica se as opções vêm de uma fonte externa. |
| `HasUniqueValue` | `bool` | Indica se os valores precisam ser únicos entre registros. |
| `Hidden` | `bool` | Indica se a propriedade está oculta na interface. |
| `HubSpotDefined` | `bool` | Indica se é uma propriedade nativa da HubSpot. |
| `FormField` | `bool` | Indica se pode ser incluída em formulários. |
| `ShowCurrencySymbol` | `bool` | Indica se exibe símbolo monetário. |
| `CurrencyPropertyName` | `string` | Propriedade de moeda vinculada a este campo. |
| `DataSensitivity` | `string` | Nível de sensibilidade de dados configurado. |
| `SensitiveDataCategories` | `[]string` | Categorias de dados sensíveis marcadas na propriedade. |
| `DateDisplayHint` | `string` | Regra de formatação visual para datas. |
| `NumberDisplayHint` | `string` | Regra de formatação visual para números. |
| `TextDisplayHint` | `string` | Regra de formatação visual para texto. |
| `ReferencedObjectType` | `string` | Tipo de objeto destino em propriedades de referência. |
| `ModificationMetadata` | `*PropertyModificationMetadata` | Regras de imutabilidade e arquivamento da propriedade. |
| `CreatedUserID` | `string` | ID do usuário que criou a propriedade. |
| `UpdatedUserID` | `string` | ID do usuário que alterou a propriedade por último. |
| `CreatedAt` | `*time.Time` | Data e hora de criação da propriedade. |
| `UpdatedAt` | `*time.Time` | Data e hora da última alteração. |
| `Archived` | `bool` | Indica se a propriedade está arquivada. |
| `ArchivedAt` | `*time.Time` | Data e hora do arquivamento, quando aplicável. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
props, _, err := client.Properties.List(ctx, "contacts", hubspot.PropertyListParams{Locale: "pt-BR"})
if err != nil {
	return err
}
fmt.Println(len(props))
```

### Properties.Update

Atualiza atributos editáveis (rótulo, descrição, opções, grupo ou visibilidade) de uma propriedade existente sem retry.

**Quando usar:** Use para adicionar novas opções a uma enumeração ou ajustar rótulos sem recriar o campo.

**Rota da API:** `PATCH /crm/v3/properties/{objectType}/{propertyName}`

```go
func (s *PropertiesService) Update(ctx context.Context, objectType, propertyName string, params UpdatePropertyParams) (Property, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `objectType` | `string` | Sim | Tipo do objeto do CRM. |
| `propertyName` | `string` | Sim | Nome interno da propriedade a atualizar. |
| `params.Label` | `*string` | Não | Novo rótulo exibido na interface. |
| `params.Type` | `*string` | Não | Tipo de dado informado quando exigido pela API. |
| `params.FieldType` | `*string` | Não | Novo controle visual do campo. |
| `params.GroupName` | `*string` | Não | Novo grupo interno da propriedade. |
| `params.Description` | `*string` | Não | Nova descrição da propriedade. |
| `params.DisplayOrder` | `*int` | Não | Nova ordem de exibição no grupo. |
| `params.Options.Label` | `string` | Sim | Rótulo exibido ao usuário na interface. |
| `params.Options.Value` | `string` | Sim | Valor interno gravado nos registros do CRM. |
| `params.Options.Description` | `string` | Não | Descrição opcional da opção. |
| `params.Options.DisplayOrder` | `int` | Não | Posição da opção na lista suspensa. |
| `params.Options.Hidden` | `bool` | Sim | Quando true, oculta a opção para novas seleções. |
| `params.Hidden` | `*bool` | Não | Alterna a visibilidade do campo na interface. |
| `params.FormField` | `*bool` | Não | Alterna a disponibilidade em formulários. |
| `params.CalculationFormula` | `*string` | Não | Atualiza a fórmula de cálculo. |
| `params.CurrencyPropertyName` | `*string` | Não | Atualiza a propriedade de moeda vinculada. |
| `params.NumberDisplayHint` | `*string` | Não | Atualiza a formatação numérica. |
| `params.TextDisplayHint` | `*string` | Não | Atualiza a formatação de texto. |
| `params.ShowCurrencySymbol` | `*bool` | Não | Alterna a exibição do símbolo monetário. |

**Retorno:** `(Property, *Response, error)`. Devolve a Property atualizada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Name` | `string` | Nome interno usado nas requisições da API. |
| `Label` | `string` | Rótulo legível exibido na interface da HubSpot. |
| `Type` | `string` | Tipo de dado ("string", "number", "date", "datetime", "enumeration", "bool", "object_coordinates" ou "json"). |
| `FieldType` | `string` | Controle visual usado para editar a propriedade. |
| `Description` | `string` | Explicação do propósito da propriedade. |
| `GroupName` | `string` | Nome interno do grupo da propriedade. |
| `Options` | `[]PropertyOption` | Opções disponíveis em propriedades do tipo enumeração. |
| `DisplayOrder` | `int` | Posição de exibição dentro do grupo. |
| `Calculated` | `bool` | Indica se a HubSpot calcula o valor automaticamente. |
| `CalculationFormula` | `string` | Fórmula de cálculo quando Calculated é true. |
| `ExternalOptions` | `bool` | Indica se as opções vêm de uma fonte externa. |
| `HasUniqueValue` | `bool` | Indica se os valores precisam ser únicos entre registros. |
| `Hidden` | `bool` | Indica se a propriedade está oculta na interface. |
| `HubSpotDefined` | `bool` | Indica se é uma propriedade nativa da HubSpot. |
| `FormField` | `bool` | Indica se pode ser incluída em formulários. |
| `ShowCurrencySymbol` | `bool` | Indica se exibe símbolo monetário. |
| `CurrencyPropertyName` | `string` | Propriedade de moeda vinculada a este campo. |
| `DataSensitivity` | `string` | Nível de sensibilidade de dados configurado. |
| `SensitiveDataCategories` | `[]string` | Categorias de dados sensíveis marcadas na propriedade. |
| `DateDisplayHint` | `string` | Regra de formatação visual para datas. |
| `NumberDisplayHint` | `string` | Regra de formatação visual para números. |
| `TextDisplayHint` | `string` | Regra de formatação visual para texto. |
| `ReferencedObjectType` | `string` | Tipo de objeto destino em propriedades de referência. |
| `ModificationMetadata` | `*PropertyModificationMetadata` | Regras de imutabilidade e arquivamento da propriedade. |
| `CreatedUserID` | `string` | ID do usuário que criou a propriedade. |
| `UpdatedUserID` | `string` | ID do usuário que alterou a propriedade por último. |
| `CreatedAt` | `*time.Time` | Data e hora de criação da propriedade. |
| `UpdatedAt` | `*time.Time` | Data e hora da última alteração. |
| `Archived` | `bool` | Indica se a propriedade está arquivada. |
| `ArchivedAt` | `*time.Time` | Data e hora do arquivamento, quando aplicável. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
label := "Código no ERP"
prop, _, err := client.Properties.Update(ctx, "contacts", "codigo_erp", hubspot.UpdatePropertyParams{Label: &label})
if err != nil {
	return err
}
fmt.Println(prop.Label)
```

## Webhooks

Configuração da URL de destino, controle de concorrência e assinaturas de eventos de webhook de um aplicativo HubSpot (Webhooks v3).

### Webhooks.CreateSubscription

Cria uma nova assinatura de evento de webhook em um aplicativo HubSpot sem repetição automática.

**Quando usar:** Use para passar a receber notificações quando contatos, empresas ou negócios forem criados ou alterados.

**Rota da API:** `POST /webhooks/v3/{appID}/subscriptions`

```go
func (s *WebhooksService) CreateSubscription(ctx context.Context, appID string, params CreateWebhookSubscriptionParams) (WebhookSubscription, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `appID` | `string` | Sim | Identificador numérico em texto do aplicativo HubSpot. |
| `params.EventType` | `string` | Sim | Tipo de evento HubSpot a assinar. |
| `params.EventTypeName` | `string` | Não | Nome opcional de tipo de evento customizado. |
| `params.ObjectTypeID` | `string` | Não | ID do tipo de objeto para eventos de objetos customizados. |
| `params.PropertyName` | `string` | Não | Nome interno da propriedade monitorada em assinaturas propertyChange. |
| `params.Active` | `*bool` | Não | Define se a assinatura já nasce ativa (true) ou pausada (false). |

**Retorno:** `(WebhookSubscription, *Response, error)`. Devolve a WebhookSubscription criada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador numérico em texto da assinatura. |
| `EventType` | `string` | Tipo de evento assinado (por exemplo, "contact.propertyChange"). |
| `EventTypeName` | `string` | Nome opcional do tipo de evento customizado. |
| `ObjectTypeID` | `string` | Identificador do tipo de objeto customizado, quando aplicável. |
| `PropertyName` | `string` | Propriedade monitorada em assinaturas propertyChange. |
| `Active` | `bool` | Indica se a assinatura está ativa. |
| `CreatedAt` | `time.Time` | Data e hora de criação da assinatura. |
| `UpdatedAt` | `*time.Time` | Data e hora da última atualização. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
active := true
sub, _, err := client.Webhooks.CreateSubscription(ctx, "12345", hubspot.CreateWebhookSubscriptionParams{
	EventType:    "contact.propertyChange",
	PropertyName: "email",
	Active:       &active,
})
if err != nil {
	return err
}
fmt.Println(sub.ID)
```

### Webhooks.DeleteSubscription

Exclui permanentemente uma assinatura de webhook do aplicativo (ação irreversível, sem retry).

**Quando usar:** Use para cancelar de vez a assinatura de um tipo de evento.

**Rota da API:** `DELETE /webhooks/v3/{appID}/subscriptions/{subscriptionID}`

```go
func (s *WebhooksService) DeleteSubscription(ctx context.Context, appID, subscriptionID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `appID` | `string` | Sim | Identificador do aplicativo HubSpot. |
| `subscriptionID` | `string` | Sim | Identificador da assinatura a remover. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando a exclusão da assinatura.

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
if _, err := client.Webhooks.DeleteSubscription(ctx, "12345", "9001"); err != nil {
	return err
}
```

### Webhooks.GetSettings

Consulta a URL pública de destino e o limite de concorrência configurados para webhooks de um aplicativo.

**Quando usar:** Use para auditar qual endpoint está recebendo eventos da HubSpot e quantas requisições simultâneas estão permitidas.

**Rota da API:** `GET /webhooks/v3/{appID}/settings`

```go
func (s *WebhooksService) GetSettings(ctx context.Context, appID string) (WebhookSettings, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `appID` | `string` | Sim | Identificador do aplicativo HubSpot. |

**Retorno:** `(WebhookSettings, *Response, error)`. Devolve WebhookSettings com TargetURL e Throttling.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `TargetURL` | `string` | Endpoint HTTPS configurado para receber os eventos. |
| `Throttling` | `WebhookThrottling` | Limites de concorrência das entregas. |
| `CreatedAt` | `time.Time` | Data e hora de criação da configuração. |
| `UpdatedAt` | `*time.Time` | Data e hora da última atualização. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
st, _, err := client.Webhooks.GetSettings(ctx, "12345")
if err != nil {
	return err
}
fmt.Println(st.TargetURL, st.Throttling.MaxConcurrentRequests)
```

### Webhooks.ListSubscriptions

Lista todas as assinaturas de eventos de webhook configuradas em um aplicativo HubSpot.

**Quando usar:** Use para conferir quais eventos estão ativos ou pausados antes de alterar assinaturas.

**Rota da API:** `GET /webhooks/v3/{appID}/subscriptions`

```go
func (s *WebhooksService) ListSubscriptions(ctx context.Context, appID string) ([]WebhookSubscription, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `appID` | `string` | Sim | Identificador do aplicativo HubSpot. |

**Retorno:** `([]WebhookSubscription, *Response, error)`. Devolve a lista de WebhookSubscription do aplicativo.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador numérico em texto da assinatura. |
| `EventType` | `string` | Tipo de evento assinado (por exemplo, "contact.propertyChange"). |
| `EventTypeName` | `string` | Nome opcional do tipo de evento customizado. |
| `ObjectTypeID` | `string` | Identificador do tipo de objeto customizado, quando aplicável. |
| `PropertyName` | `string` | Propriedade monitorada em assinaturas propertyChange. |
| `Active` | `bool` | Indica se a assinatura está ativa. |
| `CreatedAt` | `time.Time` | Data e hora de criação da assinatura. |
| `UpdatedAt` | `*time.Time` | Data e hora da última atualização. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
subs, _, err := client.Webhooks.ListSubscriptions(ctx, "12345")
if err != nil {
	return err
}
fmt.Println(len(subs))
```

### Webhooks.UpdateSettings

Atualiza a URL pública HTTPS de destino e o limite de concorrência de entrega de webhooks do aplicativo sem retry.

**Quando usar:** Use para apontar o aplicativo para um novo servidor receptor ou ajustar o limite de entregas simultâneas.

**Rota da API:** `PUT /webhooks/v3/{appID}/settings`

```go
func (s *WebhooksService) UpdateSettings(ctx context.Context, appID string, params UpdateWebhookSettingsParams) (WebhookSettings, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `appID` | `string` | Sim | Identificador do aplicativo HubSpot. |
| `params.TargetURL` | `string` | Sim | URL pública HTTPS que receberá as entregas da HubSpot. |
| `params.Throttling.MaxConcurrentRequests` | `int` | Sim | Número máximo de requisições HTTP simultâneas enviadas pela HubSpot. |

**Retorno:** `(WebhookSettings, *Response, error)`. Devolve WebhookSettings atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `TargetURL` | `string` | Endpoint HTTPS configurado para receber os eventos. |
| `Throttling` | `WebhookThrottling` | Limites de concorrência das entregas. |
| `CreatedAt` | `time.Time` | Data e hora de criação da configuração. |
| `UpdatedAt` | `*time.Time` | Data e hora da última atualização. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
st, _, err := client.Webhooks.UpdateSettings(ctx, "12345", hubspot.UpdateWebhookSettingsParams{
	TargetURL:  "https://app.example.com/webhooks/hubspot",
	Throttling: hubspot.WebhookThrottling{MaxConcurrentRequests: 10},
})
if err != nil {
	return err
}
fmt.Println(st.TargetURL)
```

### Webhooks.UpdateSubscription

Ativa ou pausa uma assinatura de webhook existente sem repetição automática.

**Quando usar:** Use para suspender temporariamente entregas de um evento sem apagar a assinatura.

**Rota da API:** `PATCH /webhooks/v3/{appID}/subscriptions/{subscriptionID}`

```go
func (s *WebhooksService) UpdateSubscription(ctx context.Context, appID, subscriptionID string, params UpdateWebhookSubscriptionParams) (WebhookSubscription, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `appID` | `string` | Sim | Identificador do aplicativo HubSpot. |
| `subscriptionID` | `string` | Sim | Identificador da assinatura a atualizar. |
| `params.Active` | `*bool` | Não | Ativa (true) ou pausa (false) a assinatura. |
| `params.Enabled` | `*bool` | Não | Alias aceito pela HubSpot para alternar o estado da assinatura. |

**Retorno:** `(WebhookSubscription, *Response, error)`. Devolve a WebhookSubscription atualizada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador numérico em texto da assinatura. |
| `EventType` | `string` | Tipo de evento assinado (por exemplo, "contact.propertyChange"). |
| `EventTypeName` | `string` | Nome opcional do tipo de evento customizado. |
| `ObjectTypeID` | `string` | Identificador do tipo de objeto customizado, quando aplicável. |
| `PropertyName` | `string` | Propriedade monitorada em assinaturas propertyChange. |
| `Active` | `bool` | Indica se a assinatura está ativa. |
| `CreatedAt` | `time.Time` | Data e hora de criação da assinatura. |
| `UpdatedAt` | `*time.Time` | Data e hora da última atualização. |

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
active := false
sub, _, err := client.Webhooks.UpdateSubscription(ctx, "12345", "9001", hubspot.UpdateWebhookSubscriptionParams{Active: &active})
if err != nil {
	return err
}
fmt.Println(sub.Active)
```

## Opções de configuração

### WithAPIVersions

Sobrescreve os segmentos de versão da API da HubSpot por domínio (numéricos como "v3" ou por data como "2026-03").

**Quando usar:** Use ao migrar gradualmente um domínio para versões baseadas em data sem mudar chamadas do SDK.

```go
func WithAPIVersions(versions APIVersions) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `versions.Objects` | `string` | Não | Segmento de versão aplicado às rotas de registros do CRM (padrão "v3", ou data como "2026-03"). |
| `versions.Associations` | `string` | Não | Segmento de versão para vínculos entre objetos (padrão "v4"). |
| `versions.Pipelines` | `string` | Não | Versão configurada para funis e estágios de negócios e tickets (padrão "v3"). |
| `versions.Owners` | `string` | Não | Versão adotada ao consultar proprietários e times da conta (padrão "v3"). |
| `versions.Properties` | `string` | Não | Versão aplicada ao catálogo e edição de definições de campos (padrão "v3"). |
| `versions.Files` | `string` | Não | Versão usada nas operações do File Manager (padrão "v3"). |
| `versions.OAuth` | `string` | Não | Versão usada nas rotas de emissão e inspeção OAuth (padrão "v1"). |
| `versions.Webhooks` | `string` | Não | Versão usada na gestão de assinaturas e configurações de webhook (padrão "v3"). |

**Retorno:** `Option`. Configura as versões de API na construção do cliente.

**Exemplo:**

```go
client, err := hubspot.NewClient(
	hubspot.WithAccessToken(hubspot.NewSecret("pat-na1-exemplo-001")),
	hubspot.WithAPIVersions(hubspot.APIVersions{Objects: "2026-03"}),
)
if err != nil {
	return err
}
_ = client
```

### WithAccessToken

Configura autenticação Bearer com token de Private App, Project App ou OAuth 2.0.

**Quando usar:** Use quando sua integração usa um token fixo de Private App ou um access token já emitido.

```go
func WithAccessToken(token Secret) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `token` | `Secret` | Sim | Token de acesso encapsulado em Secret para não vazar em logs. |

**Retorno:** `Option`. Retorna a Option que injeta o token Bearer no cliente.

**Exemplo:**

```go
client, err := hubspot.NewClient(
	hubspot.WithAccessToken(hubspot.NewSecret("pat-na1-exemplo-001")),
)
if err != nil {
	return err
}
_ = client
```

### WithAuth

Define um autenticador customizado aplicado em cada tentativa de requisição HTTP.

**Quando usar:** Use para ligar TokenAuth com renovação automática de OAuth 2.0 ou outro esquema de autenticação.

```go
func WithAuth(auth Authenticator) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `auth` | `Authenticator` | Sim | Implementação de Authenticator aplicada a cada chamada. |

**Retorno:** `Option`. Entrega a Option responsável por registrar o autenticador.

**Exemplo:**

```go
client, err := hubspot.NewClient(
	hubspot.WithAuth(hubspot.BearerAuth(hubspot.NewSecret("pat-na1-exemplo-001"))),
)
if err != nil {
	return err
}
_ = client
```

### WithBaseURL

Substitui o endereço base da API da HubSpot (exige HTTPS, salvo localhost em testes).

**Quando usar:** Use para apontar para um proxy corporativo, região específica ou servidor de testes local.

```go
func WithBaseURL(rawURL string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `rawURL` | `string` | Sim | URL base sem query string nem fragmento. |

**Retorno:** `Option`. Produz a Option que troca o endereço base das chamadas.

**Exemplo:**

```go
client, err := hubspot.NewClient(
	hubspot.WithBaseURL("https://api.hubapi.com"),
	hubspot.WithAccessToken(hubspot.NewSecret("pat-na1-exemplo-001")),
)
if err != nil {
	return err
}
_ = client
```

### WithEnvironment

Seleciona o ambiente de execução da HubSpot (Production ou Sandbox).

**Quando usar:** Use para distinguir explicitamente contas de produção e sandbox quando não informar WithBaseURL.

```go
func WithEnvironment(env Environment) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `env` | `Environment` | Sim | Ambiente alvo (hubspot.Production ou hubspot.Sandbox). |

**Retorno:** `Option`. Fornece a Option que fixa o ambiente de destino.

**Exemplo:**

```go
client, err := hubspot.NewClient(
	hubspot.WithEnvironment(hubspot.Sandbox),
	hubspot.WithAccessToken(hubspot.NewSecret("pat-na1-exemplo-001")),
)
if err != nil {
	return err
}
_ = client
```

### WithHTTPClient

Fornece um *http.Client base (copiado internamente sem alterar o original) para customizar transporte e TLS.

**Quando usar:** Use quando precisar de Transport próprio, proxy HTTP ou pool de conexões ajustado.

```go
func WithHTTPClient(hc *http.Client) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `hc` | `*http.Client` | Não | Cliente HTTP base cujos campos Transport e Jar são reaproveitados. |

**Retorno:** `Option`. Option que substitui o transporte HTTP usado pelo cliente.

**Exemplo:**

```go
hc := &http.Client{Transport: http.DefaultTransport}
client, err := hubspot.NewClient(
	hubspot.WithHTTPClient(hc),
	hubspot.WithAccessToken(hubspot.NewSecret("pat-na1-exemplo-001")),
)
if err != nil {
	return err
}
_ = client
```

### WithHeader

Adiciona um cabeçalho HTTP padrão em todas as requisições enviadas pelo cliente.

**Quando usar:** Use para propagar cabeçalhos de rastreamento ou identificação exigidos pelo seu gateway.

```go
func WithHeader(name, value string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Nome do cabeçalho HTTP (não aceita Authorization, Host nem Content-Length). |
| `value` | `string` | Sim | Valor enviado no cabeçalho. |

**Retorno:** `Option`. Cria a Option que acrescenta o cabeçalho fixo ao cliente.

**Exemplo:**

```go
client, err := hubspot.NewClient(
	hubspot.WithAccessToken(hubspot.NewSecret("pat-na1-exemplo-001")),
	hubspot.WithHeader("X-App-Trace", "crm-sync"),
)
if err != nil {
	return err
}
_ = client
```

### WithLogger

Configura um *slog.Logger para registrar resumos em nível Debug sem expor cabeçalhos, corpos ou query strings.

**Quando usar:** Use para depurar latência e códigos HTTP das chamadas à HubSpot sem vazar dados pessoais ou tokens.

```go
func WithLogger(logger *slog.Logger) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `logger` | `*slog.Logger` | Não | Instância de *slog.Logger usada nos logs de diagnóstico. |

**Retorno:** `Option`. Option que ativa o registro estruturado de depuração.

**Exemplo:**

```go
client, err := hubspot.NewClient(
	hubspot.WithLogger(slog.Default()),
	hubspot.WithAccessToken(hubspot.NewSecret("pat-na1-exemplo-001")),
)
if err != nil {
	return err
}
_ = client
```

### WithMaxResponseBytes

Limita o tamanho máximo em bytes aceito ao ler o corpo de uma resposta HTTP.

**Quando usar:** Use para proteger a memória da aplicação ou elevar o teto em respostas volumosas de lotes.

```go
func WithMaxResponseBytes(n int64) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `n` | `int64` | Sim | Limite máximo em bytes para cada resposta. |

**Retorno:** `Option`. Option que ajusta o teto de leitura de respostas.

**Exemplo:**

```go
client, err := hubspot.NewClient(
	hubspot.WithMaxResponseBytes(4 << 20),
	hubspot.WithAccessToken(hubspot.NewSecret("pat-na1-exemplo-001")),
)
if err != nil {
	return err
}
_ = client
```

### WithRetry

Define a política de novas tentativas para falhas temporárias em operações de leitura.

**Quando usar:** Use para ajustar atrasos de backoff ou desativar repetições com NoRetry.

```go
func WithRetry(policy RetryPolicy) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `policy.MaxAttempts` | `int` | Não | Número total de tentativas incluindo a inicial (1 desativa repetições). |
| `policy.MinDelay` | `time.Duration` | Não | Espera inicial usada no backoff exponencial. |
| `policy.MaxDelay` | `time.Duration` | Não | Teto de espera para backoff e Retry-After. |

**Retorno:** `Option`. Option que aplica a política de repetição escolhida.

**Exemplo:**

```go
client, err := hubspot.NewClient(
	hubspot.WithRetry(hubspot.RetryPolicy{MaxAttempts: 2, MinDelay: 200 * time.Millisecond, MaxDelay: 2 * time.Second}),
	hubspot.WithAccessToken(hubspot.NewSecret("pat-na1-exemplo-001")),
)
if err != nil {
	return err
}
_ = client
```

### WithTimeout

Define o tempo máximo por tentativa HTTP (envio da requisição e leitura da resposta).

**Quando usar:** Use para encurtar ou estender o prazo padrão de cada chamada à API.

```go
func WithTimeout(d time.Duration) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `d` | `time.Duration` | Sim | Duração máxima permitida por tentativa. |

**Retorno:** `Option`. Option que configura o prazo máximo de cada tentativa.

**Exemplo:**

```go
client, err := hubspot.NewClient(
	hubspot.WithTimeout(15 * time.Second),
	hubspot.WithAccessToken(hubspot.NewSecret("pat-na1-exemplo-001")),
)
if err != nil {
	return err
}
_ = client
```

### WithUserAgent

Sobrescreve o cabeçalho User-Agent padrão ("hubspot-sdk-go/<Version>") enviado nas requisições.

**Quando usar:** Use para identificar sua aplicação nos logs de tráfego e auditoria.

```go
func WithUserAgent(ua string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ua` | `string` | Sim | Texto completo enviado no cabeçalho User-Agent. |

**Retorno:** `Option`. Option que define o texto do cabeçalho User-Agent.

**Exemplo:**

```go
client, err := hubspot.NewClient(
	hubspot.WithUserAgent("meu-crm/1.0"),
	hubspot.WithAccessToken(hubspot.NewSecret("pat-na1-exemplo-001")),
)
if err != nil {
	return err
}
_ = client
```

## Webhooks

### ParseWebhookEvents

Valida a assinatura v3 do webhook da HubSpot e decodifica o array JSON de eventos recebidos.

**Quando usar:** Use no handler HTTP do seu endpoint de webhook para autenticar a origem e ler os eventos em um único passo.

```go
func ParseWebhookEvents(
	method string,
	requestURI string,
	payload []byte,
	header http.Header,
	clientSecret Secret,
	opts ...WebhookOption,
) ([]WebhookEvent, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `method` | `string` | Sim | Método HTTP da requisição recebida (normalmente r.Method). |
| `requestURI` | `string` | Sim | URL completa pública chamada pela HubSpot (por exemplo, r.URL.String() ou sobrescrita via WithWebhookRequestURL). |
| `payload` | `[]byte` | Sim | Corpo bruto em bytes lido da requisição antes de qualquer alteração. |
| `header` | `http.Header` | Sim | Cabeçalhos HTTP recebidos (r.Header). |
| `clientSecret` | `Secret` | Sim | Client Secret do aplicativo HubSpot encapsulado em Secret. |
| `opts` | `...WebhookOption` | Não | Opções de paginação ou configuração aceitas pela operação. |

**Retorno:** `([]WebhookEvent, error)`. Devolve a lista de WebhookEvent decodificada ou ErrInvalidSignature se a assinatura ou o timestamp falharem.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `EventID` | `int64` | Identificador numérico único do evento. |
| `SubscriptionID` | `int64` | Identificador da assinatura que disparou o evento. |
| `PortalID` | `int64` | Identificador da conta (portal) HubSpot de origem. |
| `AppID` | `int64` | Identificador do aplicativo HubSpot, quando presente. |
| `OccurredAt` | `int64` | Timestamp Unix em milissegundos do momento do evento. |
| `SubscriptionType` | `string` | Tipo do evento (por exemplo, "contact.propertyChange"). |
| `AttemptNumber` | `int` | Contador da tentativa de entrega começando em 0. |
| `ObjectID` | `int64` | ID do objeto do CRM afetado pelo evento. |
| `PropertyName` | `string` | Nome interno da propriedade alterada em eventos propertyChange. |
| `PropertyValue` | `string` | Novo valor da propriedade em eventos propertyChange. |
| `ChangeSource` | `string` | Origem da alteração que disparou o evento. |
| `ChangeFlag` | `string` | Sinalizador complementar sobre o tipo de mudança. |
| `SourceID` | `string` | Identificador do usuário ou integração que causou a mudança. |

**Erros para tratar:**

- `ErrInvalidSignature`: Assinatura v3 ausente, inválida ou fora da janela de replay. Responda HTTP 401/403 e descarte o payload.
- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
rawBody := []byte(`[{"eventId":1,"subscriptionId":2,"portalId":3,"occurredAt":1700000000000,"subscriptionType":"contact.creation"}]`)
events, err := hubspot.ParseWebhookEvents(
	r.Method,
	r.URL.String(),
	rawBody,
	r.Header,
	hubspot.NewSecret("segredo-app-exemplo"),
	hubspot.WithWebhookRequestURL("https://app.example.com/webhooks/hubspot"),
)
if err != nil {
	return err
}
fmt.Println(len(events))
```

### VerifyWebhookSignatureV2

Valida a assinatura legada X-HubSpot-Signature (v2) em tempo constante usando SHA-256.

**Quando usar:** Use apenas ao manter integrações antigas que ainda recebem assinatura v2; em integrações novas prefira VerifyWebhookSignatureV3.

```go
func VerifyWebhookSignatureV2(
	method string,
	requestURI string,
	payload []byte,
	header http.Header,
	clientSecret Secret,
	opts ...WebhookOption,
) error
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `method` | `string` | Sim | Método HTTP da requisição recebida (r.Method). |
| `requestURI` | `string` | Sim | URL pública usada no cálculo da assinatura. |
| `payload` | `[]byte` | Sim | Corpo bruto da requisição em bytes. |
| `header` | `http.Header` | Sim | Cabeçalhos HTTP da requisição (r.Header). |
| `clientSecret` | `Secret` | Sim | Client Secret do aplicativo HubSpot encapsulado em Secret. |
| `opts` | `...WebhookOption` | Não | Opções de paginação ou configuração aceitas pela operação. |

**Retorno:** `error`. Devolve nil quando a assinatura v2 confere ou ErrInvalidSignature caso contrário.

**Erros para tratar:**

- `ErrInvalidSignature`: Cabeçalho X-HubSpot-Signature ausente ou divergente. Rejeite a requisição.
- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
if err := hubspot.VerifyWebhookSignatureV2(
	r.Method,
	r.URL.String(),
	[]byte("[]"),
	r.Header,
	hubspot.NewSecret("segredo-app-exemplo"),
); err != nil {
	return err
}
```

### VerifyWebhookSignatureV3

Valida a assinatura X-HubSpot-Signature-v3 (HMAC-SHA256) em tempo constante e rejeita timestamps fora da janela de replay.

**Quando usar:** Use quando quiser validar a autenticidade de um webhook v3 antes de decodificar o corpo por conta própria.

```go
func VerifyWebhookSignatureV3(
	method string,
	requestURI string,
	payload []byte,
	header http.Header,
	clientSecret Secret,
	opts ...WebhookOption,
) error
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `method` | `string` | Sim | Método HTTP da requisição recebida (r.Method). |
| `requestURI` | `string` | Sim | URL pública completa chamada pela HubSpot. |
| `payload` | `[]byte` | Sim | Corpo bruto da requisição em bytes. |
| `header` | `http.Header` | Sim | Cabeçalhos HTTP da requisição (r.Header). |
| `clientSecret` | `Secret` | Sim | Client Secret do aplicativo HubSpot encapsulado em Secret. |
| `opts` | `...WebhookOption` | Não | Opções de paginação ou configuração aceitas pela operação. |

**Retorno:** `error`. Devolve nil quando assinatura e timestamp são válidos ou ErrInvalidSignature se falharem.

**Erros para tratar:**

- `ErrInvalidSignature`: Assinatura HMAC-SHA256 inválida ou timestamp vencido. Rejeite a entrega.
- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
if err := hubspot.VerifyWebhookSignatureV3(
	r.Method,
	r.URL.String(),
	[]byte("[]"),
	r.Header,
	hubspot.NewSecret("segredo-app-exemplo"),
); err != nil {
	return err
}
```

### WithWebhookClock

Injeta uma função de relógio usada na checagem de validade do timestamp do webhook.

**Quando usar:** Use em testes automatizados para fixar o instante atual ao validar webhooks v3.

```go
func WithWebhookClock(now func() time.Time) WebhookOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `now` | `func() time.Time` | Sim | Função que retorna o instante atual (time.Time). |

**Retorno:** `WebhookOption`. Devolve uma WebhookOption para uso em VerifyWebhookSignatureV3 ou ParseWebhookEvents.

**Exemplo:**

```go
opt := hubspot.WithWebhookClock(func() time.Time { return time.Unix(1700000000, 0) })
_ = opt
```

### WithWebhookRequestURL

Sobrescreve a URL pública completa considerada na verificação de assinatura de webhooks.

**Quando usar:** Use quando sua aplicação roda atrás de proxy reverso ou load balancer e r.URL não traz o domínio HTTPS externo.

```go
func WithWebhookRequestURL(rawURL string) WebhookOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `rawURL` | `string` | Sim | URL pública exata cadastrada no app da HubSpot. |

**Retorno:** `WebhookOption`. Devolve uma WebhookOption para uso em VerifyWebhookSignatureV3, VerifyWebhookSignatureV2 ou ParseWebhookEvents.

**Exemplo:**

```go
opt := hubspot.WithWebhookRequestURL("https://app.example.com/webhooks/hubspot")
_ = opt
```

### WithWebhookTolerance

Ajusta a janela máxima de idade aceita para o timestamp do webhook v3 (padrão de 5 minutos).

**Quando usar:** Use se precisar tolerar pequenas diferenças de relógio; valores menores ou iguais a zero mantêm o padrão de 5 minutos.

```go
func WithWebhookTolerance(d time.Duration) WebhookOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `d` | `time.Duration` | Sim | Duração máxima aceita para o timestamp do webhook. |

**Retorno:** `WebhookOption`. Devolve uma WebhookOption para uso em VerifyWebhookSignatureV3 ou ParseWebhookEvents.

**Exemplo:**

```go
opt := hubspot.WithWebhookTolerance(3 * time.Minute)
_ = opt
```

## Funções auxiliares

### APIKeyHeader

Cria um autenticador que envia uma chave em um cabeçalho HTTP específico.

**Quando usar:** Use apenas em gateways ou proxies que exijam um cabeçalho personalizado de chave.

```go
func APIKeyHeader(name string, key Secret) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Nome do cabeçalho HTTP. |
| `key` | `Secret` | Sim | Valor da chave encapsulado em Secret. |

**Retorno:** `Authenticator`. Retorna o Authenticator que envia a chave pelo cabeçalho escolhido.

**Exemplo:**

```go
auth := hubspot.APIKeyHeader("X-Gateway-Key", hubspot.NewSecret("chave-exemplo"))
_ = auth
```

### APIKeyQuery

Cria um autenticador que anexa uma chave como parâmetro de query na URL.

**Quando usar:** Use apenas se um proxy intermediário exigir autenticação por parâmetro de URL.

```go
func APIKeyQuery(name string, key Secret) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Nome do parâmetro de query. |
| `key` | `Secret` | Sim | Valor da chave encapsulado em Secret. |

**Retorno:** `Authenticator`. Entrega o Authenticator que anexa a chave na query string.

**Exemplo:**

```go
auth := hubspot.APIKeyQuery("api_key", hubspot.NewSecret("chave-exemplo"))
_ = auth
```

### BasicAuth

Cria um autenticador HTTP Basic para requisições que passam por proxies autenticados.

**Quando usar:** Use quando um intermediário exigir credenciais HTTP Basic.

```go
func BasicAuth(user string, pass Secret) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `user` | `string` | Sim | Nome de usuário HTTP Basic. |
| `pass` | `Secret` | Sim | Senha encapsulada em Secret. |

**Retorno:** `Authenticator`. Retorna o Authenticator que adiciona o cabeçalho Authorization Basic.

**Exemplo:**

```go
auth := hubspot.BasicAuth("usuario-exemplo", hubspot.NewSecret("senha-exemplo"))
_ = auth
```

### BearerAuth

Cria um autenticador que envia o cabeçalho Authorization no formato Bearer.

**Quando usar:** Use para configurar manualmente a autenticação Bearer via WithAuth.

```go
func BearerAuth(token Secret) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `token` | `Secret` | Sim | Token de acesso encapsulado em Secret. |

**Retorno:** `Authenticator`. Fornece o Authenticator que injeta o token Bearer no cabeçalho Authorization.

**Exemplo:**

```go
auth := hubspot.BearerAuth(hubspot.NewSecret("pat-na1-exemplo-001"))
_ = auth
```

### DefaultAPIVersions

Retorna a estrutura APIVersions preenchida com as versões estáveis padrão de cada domínio (v3, v4 e v1).

**Quando usar:** Use como ponto de partida ao ajustar apenas um domínio em WithAPIVersions.

```go
func DefaultAPIVersions() APIVersions
```

**Retorno:** `APIVersions`. Devolve APIVersions com os padrões da biblioteca.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Objects` | `string` | Segmento de versão aplicado às rotas de registros do CRM (padrão "v3", ou data como "2026-03"). |
| `Associations` | `string` | Segmento de versão para vínculos entre objetos (padrão "v4"). |
| `Pipelines` | `string` | Versão configurada para funis e estágios de negócios e tickets (padrão "v3"). |
| `Owners` | `string` | Versão adotada ao consultar proprietários e times da conta (padrão "v3"). |
| `Properties` | `string` | Versão aplicada ao catálogo e edição de definições de campos (padrão "v3"). |
| `Files` | `string` | Versão usada nas operações do File Manager (padrão "v3"). |
| `OAuth` | `string` | Versão usada nas rotas de emissão e inspeção OAuth (padrão "v1"). |
| `Webhooks` | `string` | Versão usada na gestão de assinaturas e configurações de webhook (padrão "v3"). |

**Exemplo:**

```go
vers := hubspot.DefaultAPIVersions()
vers.Objects = "2026-03"
fmt.Println(vers.Objects, vers.Associations)
```

### DefaultRetryPolicy

Retorna a política padrão de novas tentativas (até 3 tentativas com backoff exponencial de 200ms a 5s).

**Quando usar:** Use como base para ajustar um único campo da política padrão antes de chamar WithRetry.

```go
func DefaultRetryPolicy() RetryPolicy
```

**Retorno:** `RetryPolicy`. Devolve RetryPolicy com os valores padrão do cliente.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MaxAttempts` | `int` | Número total de tentativas incluindo a inicial (1 desativa repetições). |
| `MinDelay` | `time.Duration` | Espera inicial usada no backoff exponencial. |
| `MaxDelay` | `time.Duration` | Teto de espera para backoff e Retry-After. |

**Exemplo:**

```go
policy := hubspot.DefaultRetryPolicy()
policy.MaxAttempts = 4
fmt.Println(policy.MaxAttempts)
```

### NewClient

Constrói um cliente HubSpot pronto para uso concorrente a partir das opções informadas.

**Quando usar:** Use quando quiser configurar token, ambiente e opções diretamente no código Go.

```go
func NewClient(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Opções de paginação ou configuração aceitas pela operação. |

**Retorno:** `(*Client, error)`. Devolve *Client configurado ou erro de validação das opções.

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
c, err := hubspot.NewClient(
	hubspot.WithAccessToken(hubspot.NewSecret("pat-na1-exemplo-001")),
)
if err != nil {
	return err
}
_ = c
```

### NewClientFromEnv

Constrói um cliente lendo HUBSPOT_ACCESS_TOKEN, HUBSPOT_ENVIRONMENT, HUBSPOT_BASE_URL e HUBSPOT_TIMEOUT.

**Quando usar:** Use em serviços e workers que carregam credenciais por variáveis de ambiente.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Opções de paginação ou configuração aceitas pela operação. |

**Retorno:** `(*Client, error)`. Devolve *Client configurado ou ErrMissingCredentials se nenhum token for informado.

**Erros para tratar:**

- `ErrMissingCredentials`: HUBSPOT_ACCESS_TOKEN não está definido e nenhuma opção de autenticação foi passada. Configure a variável ou passe WithAccessToken/WithAuth.
- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
c, err := hubspot.NewClientFromEnv(hubspot.WithTimeout(20 * time.Second))
if err != nil {
	return err
}
_ = c
```

### NewMemoryTokenStore

Cria um armazenamento em memória seguro para concorrência que guarda o token OAuth atual.

**Quando usar:** Use em testes ou aplicações de processo único junto com NewRefreshTokenSource.

```go
func NewMemoryTokenStore(initial Token) *MemoryTokenStore
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `initial.AccessToken` | `Secret` | Não | Access token Bearer encapsulado em Secret. |
| `initial.RefreshToken` | `Secret` | Não | Refresh token opcional encapsulado em Secret. |
| `initial.TokenType` | `string` | Não | Tipo do token (normalmente "bearer"). |
| `initial.Expiry` | `time.Time` | Não | Instante a partir do qual o AccessToken deve ser renovado. |

**Retorno:** `*MemoryTokenStore`. Devolve *MemoryTokenStore inicializado com o token fornecido.

**Exemplo:**

```go
store := hubspot.NewMemoryTokenStore(hubspot.Token{
	AccessToken:  hubspot.NewSecret("access-exemplo"),
	RefreshToken: hubspot.NewSecret("refresh-exemplo"),
	TokenType:    "bearer",
})
_ = store
```

### NewProperties

Constrói um mapa Properties do CRM a partir de um map[string]string comum.

**Quando usar:** Use ao montar o payload de criação ou atualização de contatos, empresas, negócios, tickets ou notas.

```go
func NewProperties(values map[string]string) Properties
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `values` | `map[string]string` | Sim | Mapa de nome interno da propriedade para valor em texto. |

**Retorno:** `Properties`. Devolve Properties pronto para uso em CreateObjectParams ou UpdateObjectParams.

**Exemplo:**

```go
props := hubspot.NewProperties(map[string]string{
	"email":     "ana@example.com",
	"firstname": "Ana",
})
fmt.Println(props.String("email"))
```

### NewRefreshTokenSource

Cria uma fonte de tokens OAuth 2.0 segura para concorrência que renova o access token sob demanda com single-flight.

**Quando usar:** Use em aplicativos OAuth da HubSpot para renovar tokens automaticamente antes de vencerem e persistir via TokenStore.

```go
func NewRefreshTokenSource(cfg RefreshTokenConfig) (TokenSource, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `cfg.TokenURL` | `string` | Não | URL do endpoint OAuth de tokens (padrão https://api.hubapi.com/oauth/v1/token). |
| `cfg.ClientID` | `string` | Não | Client ID do aplicativo OAuth. |
| `cfg.ClientSecret` | `Secret` | Não | Client Secret encapsulado em Secret. |
| `cfg.RefreshToken` | `Secret` | Não | Refresh token inicial encapsulado em Secret (opcional se Store já o contiver). |
| `cfg.InitialToken.AccessToken` | `Secret` | Não | Access token Bearer encapsulado em Secret. |
| `cfg.InitialToken.RefreshToken` | `Secret` | Não | Refresh token opcional encapsulado em Secret. |
| `cfg.InitialToken.TokenType` | `string` | Não | Tipo do token (normalmente "bearer"). |
| `cfg.InitialToken.Expiry` | `time.Time` | Não | Instante a partir do qual o AccessToken deve ser renovado. |
| `cfg.Store` | `TokenStore` | Não | Armazenamento persistente opcional para salvar tokens renovados. |
| `cfg.HTTPClient` | `*http.Client` | Não | Cliente HTTP opcional usado nas chamadas ao endpoint de token. |
| `cfg.Timeout` | `time.Duration` | Não | Prazo máximo por chamada de renovação (padrão 30 segundos). |
| `cfg.ExpirySkew` | `time.Duration` | Não | Antecedência de renovação antes do vencimento do token (padrão 30 segundos). |
| `cfg.MaxResponseBytes` | `int64` | Não | Limite de tamanho da resposta do endpoint de token (padrão 1 MiB). |
| `cfg.Now` | `func() time.Time` | Não | Função opcional de relógio para testes (padrão time.Now). |

**Retorno:** `(TokenSource, error)`. Devolve TokenSource para uso com TokenAuth ou erro de configuração.

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
src, err := hubspot.NewRefreshTokenSource(hubspot.RefreshTokenConfig{
	ClientID:     "client_exemplo_001",
	ClientSecret: hubspot.NewSecret("segredo_exemplo"),
	RefreshToken: hubspot.NewSecret("refresh_exemplo"),
})
if err != nil {
	return err
}
_ = hubspot.TokenAuth(src)
```

### NewSecret

Encapsula uma credencial sensível em Secret para impedir vazamento em logs, erros e JSON.

**Quando usar:** Use sempre que precisar passar tokens, client secrets ou códigos OAuth para o SDK.

```go
func NewSecret(value string) Secret
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `value` | `string` | Sim | Texto sensível a proteger contra impressão acidental. |

**Retorno:** `Secret`. Devolve Secret contendo o valor protegido.

**Exemplo:**

```go
sec := hubspot.NewSecret("pat-na1-exemplo-001")
fmt.Println(sec.String())
```

### NoRetry

Retorna uma política que executa apenas uma tentativa por requisição, sem repetições automáticas.

**Quando usar:** Use com WithRetry quando quiser falhar imediatamente em erros temporários de rede ou 429/5xx.

```go
func NoRetry() RetryPolicy
```

**Retorno:** `RetryPolicy`. Devolve RetryPolicy com MaxAttempts igual a 1.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MaxAttempts` | `int` | Número total de tentativas incluindo a inicial (1 desativa repetições). |
| `MinDelay` | `time.Duration` | Espera inicial usada no backoff exponencial. |
| `MaxDelay` | `time.Duration` | Teto de espera para backoff e Retry-After. |

**Exemplo:**

```go
c, err := hubspot.NewClient(
	hubspot.WithAccessToken(hubspot.NewSecret("pat-na1-exemplo-001")),
	hubspot.WithRetry(hubspot.NoRetry()),
)
if err != nil {
	return err
}
_ = c
```

### ParseDecimal

Valida e converte uma string numérica base 10 em Decimal exato (sem imprecisão de float64).

**Quando usar:** Use ao ler ou validar valores monetários e quantidades de negócios do CRM.

```go
func ParseDecimal(s string) (Decimal, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `s` | `string` | Sim | Número decimal em texto (rejeita NaN, Inf e notação científica). |

**Retorno:** `(Decimal, error)`. Devolve Decimal validado ou erro de formato.

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
val, err := hubspot.ParseDecimal("1499.90")
if err != nil {
	return err
}
fmt.Println(val.String())
```

### ParseEnvironment

Normaliza e valida o nome de um ambiente HubSpot ("production" ou "sandbox").

**Quando usar:** Use ao ler o ambiente de arquivos de configuração ou flags de linha de comando.

```go
func ParseEnvironment(raw string) (Environment, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `raw` | `string` | Sim | Texto do ambiente (ignora espaços e maiúsculas/minúsculas). |

**Retorno:** `(Environment, error)`. Devolve Environment validado ou erro listando os valores aceitos.

**Erros para tratar:**

- `ErrBadRequest`: A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo.
- `ErrUnauthorized`: O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN.
- `ErrForbidden`: O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot.
- `ErrNotFound`: O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir.
- `ErrConflict`: Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert.
- `ErrRateLimited`: A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas.
- `ErrServer`: A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade.
- `ErrWriteResponseUnreadable`: A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo.

**Exemplo:**

```go
env, err := hubspot.ParseEnvironment("sandbox")
if err != nil {
	return err
}
fmt.Println(env)
```

### TokenAuth

Cria um autenticador que obtém um Bearer token de um TokenSource a cada requisição e invalida o cache em HTTP 401.

**Quando usar:** Use junto com NewRefreshTokenSource para manter a autenticação OAuth 2.0 sempre válida.

```go
func TokenAuth(source TokenSource) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `source` | `TokenSource` | Sim | Fonte de tokens OAuth (por exemplo, retorno de NewRefreshTokenSource). |

**Retorno:** `Authenticator`. Devolve Authenticator pronto para WithAuth.

**Exemplo:**

```go
src, err := hubspot.NewRefreshTokenSource(hubspot.RefreshTokenConfig{
	ClientID:     "client_exemplo_001",
	ClientSecret: hubspot.NewSecret("segredo_exemplo"),
	RefreshToken: hubspot.NewSecret("refresh_exemplo"),
})
if err != nil {
	return err
}
auth := hubspot.TokenAuth(src)
_ = auth
```

## Constantes e enums

| Constante | Valor | Descrição |
| --- | --- | --- |
| `DefaultWebhookTolerance` | `-` | Janela padrão de 5 minutos usada por VerifyWebhookSignatureV3 para rejeitar webhooks antigos (proteção contra replay). |
| `MaxSearchResults` | `10000` | Limite máximo de 10.000 registros que a API de busca do CRM da HubSpot devolve em uma mesma consulta. |
| `WebhookSignatureV2Header` | `"X-HubSpot-Signature"` | Nome do cabeçalho HTTP ("X-HubSpot-Signature") que carrega a assinatura legada v2 dos webhooks. |
| `WebhookSignatureV3Header` | `"X-HubSpot-Signature-v3"` | Nome do cabeçalho HTTP ("X-HubSpot-Signature-v3") que carrega a assinatura HMAC-SHA256 v3 recomendada. |
| `WebhookTimestampHeader` | `"X-HubSpot-Request-Timestamp"` | Nome do cabeçalho HTTP ("X-HubSpot-Request-Timestamp") com o instante em milissegundos usado na validação v3. |

### Environment

Ambiente alvo da API da HubSpot.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `Production` | `production` | Ambiente de produção da HubSpot. |
| `Sandbox` | `sandbox` | Conta sandbox ou de desenvolvimento da HubSpot. |

## Erros exportados

| Erro | Descrição |
| --- | --- |
| `ErrBadRequest` | A HubSpot recusou o formato ou os valores enviados (HTTP 400). Revise propriedades obrigatórias, nomes internos de campos e operadores antes de tentar de novo. |
| `ErrConflict` | Já existe um registro com o mesmo valor em uma propriedade única ou houve conflito de alteração (HTTP 409). Busque o registro existente ou use BatchUpsert. |
| `ErrForbidden` | O aplicativo não possui o escopo necessário para acessar este recurso do CRM (HTTP 403). Habilite o escopo correspondente no app da HubSpot. |
| `ErrInvalidSignature` | A assinatura ou o timestamp do webhook da HubSpot está ausente, vencido (fora da janela de 5 minutos) ou inválido. Rejeite a requisição HTTP sem processar os eventos. |
| `ErrMissingCredentials` | Nenhuma credencial foi encontrada em NewClientFromEnv. Defina HUBSPOT_ACCESS_TOKEN ou informe WithAccessToken/WithAuth. |
| `ErrNotFound` | O registro, arquivo, pipeline ou assinatura informado não existe ou foi removido (HTTP 404). Confirme o tipo de objeto e o identificador antes de repetir. |
| `ErrPartialSuccess` | A operação em lote retornou HTTP 207 Multi-Status: parte dos itens foi processada e parte falhou. Inspecione BatchResult.Results e BatchResult.Errors para tratar apenas os itens com erro. |
| `ErrRateLimited` | A conta atingiu o limite de requisições por segundo ou diário da HubSpot (HTTP 429). Aguarde o prazo de Retry-After ou reduza o ritmo das chamadas. |
| `ErrRedactedToken` | O TokenStore devolveu o texto "[REDACTED]" no lugar do token real. Salve tok.AccessToken.Reveal() e tok.RefreshToken.Reveal() em cofre seguro e reconstrua com NewSecret ao carregar. |
| `ErrResponseTooLarge` | O corpo da resposta excedeu o limite definido em WithMaxResponseBytes. Aumente o limite apenas se esperar respostas maiores. |
| `ErrSearchLimitReached` | A busca do CRM atingiu o teto fixo de 10.000 resultados da HubSpot e ainda existem mais registros. Divida a consulta por faixas de data ou filtros mais restritos. |
| `ErrServer` | A API da HubSpot respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em criações ou alterações, consulte o CRM antes de reenviar para evitar duplicidade. |
| `ErrUnauthorized` | O token de acesso está ausente, vencido ou inválido (HTTP 401). Renove o token OAuth ou confira o Private App token em HUBSPOT_ACCESS_TOKEN. |
| `ErrWriteResponseUnreadable` | A HubSpot aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite configurado. Confira o registro no CRM antes de enviar de novo. |

