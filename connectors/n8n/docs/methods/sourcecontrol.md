# SourceControl (n8n SDK para Go)

Consulta de pendências, pull e push de recursos entre a instância n8n e o repositório Git configurado (Enterprise).

### SourceControl.Pull

Puxa mudanças do repositório Git configurado para dentro da instância n8n (Enterprise). Atenção: pode sobrescrever workflows locais e publicar gatilhos; nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use em pipelines de deploy contínuo para atualizar a instância a partir do Git.

**Rota da API:** `POST /source-control/pull` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *SourceControlService) Pull(ctx context.Context, in *SourceControlPullRequest, opts ...CallOption) ([]SourceControlFileStatus, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `in.Force` | `*bool` | Não | Quando ligado, sobrescreve mudanças locais conflitantes. |
| `in.AutoPublish` | `string` | Não | Controla publicação automática pós-pull ("none", "all" ou "published"). |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `([]SourceControlFileStatus, *Response, error)`. Devolve a lista de SourceControlFileStatus com os arquivos aplicados e eventuais conflitos.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador do recurso. |
| `Name` | `string` | Nome de exibição do recurso. |
| `File` | `string` | Caminho do arquivo no repositório Git. |
| `Type` | `string` | Tipo do recurso. |
| `Status` | `string` | Estado Git ("new", "modified", "deleted", entre outros). |
| `Location` | `string` | Onde está a mudança ("local" ou "remote"). |
| `Conflict` | `bool` | Indica se existe conflito de merge. |
| `Pushed` | `bool` | Indica se o arquivo foi enviado no push. |
| `IsLocalPublished` | `bool` | Indica se o workflow local está publicado. |
| `IsRemoteArchived` | `bool` | Indica se o workflow remoto está arquivado. |
| `Owner` | `*SourceControlOwner` | Projeto dono do recurso. |
| `ParentFolderID` | `string` | Pasta pai do recurso. |
| `FolderPath` | `[]string` | Caminho de pastas local. |
| `RemoteFolderPath` | `[]string` | Caminho de pastas remoto. |
| `TransferTo` | `string` | ID do projeto destino se há transferência pendente. |
| `PublishingError` | `string` | Mensagem de erro se a publicação automática falhou. |
| `PublishingErrorDetails` | `*SourceControlPublishingErrorDetails` | Detalhes estruturados da falha de publicação. |
| `ContentImportPolicy` | `*ContentImportPolicyResult` | Resultado das políticas de governança. |
| `UpdatedAt` | `string` | Data e hora da última alteração. |

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
force := false
files, _, err := client.SourceControl.Pull(ctx, &n8n.SourceControlPullRequest{
	Force:       &force,
	AutoPublish: "published",
})
if err != nil {
	return err
}
fmt.Println(len(files))
```

### SourceControl.Push

Faz commit e envia recursos locais selecionados para o repositório Git configurado (Enterprise).

**Quando usar:** Use para versionar no Git workflows, tags, variáveis ou pastas alteradas na instância.

**Rota da API:** `POST /source-control/push` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *SourceControlService) Push(ctx context.Context, in SourceControlPushRequest, opts ...CallOption) (*SourceControlStatusResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `in.CommitMessage` | `string` | Sim | Mensagem do commit Git. |
| `in.FileNames.ID` | `string` | Sim | Identificador do recurso. |
| `in.FileNames.Type` | `string` | Sim | Tipo ("credential", "workflow", "tags", "variables", "file", "folders", "project" ou "datatable"). |
| `in.Force` | `*bool` | Não | Força o envio quando ligado. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*SourceControlStatusResponse, *Response, error)`. Devolve SourceControlStatusResponse com o status dos arquivos enviados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `[]SourceControlFileStatus` | Arquivos com mudanças pendentes ou enviadas. |

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.SourceControl.Push(ctx, n8n.SourceControlPushRequest{
	CommitMessage: "Atualizar fluxo de pedidos",
	FileNames:     []n8n.SourceControlPushFile{{ID: "wf_exemplo_001", Type: "workflow"}},
})
if err != nil {
	return err
}
fmt.Println(len(res.Data))
```

### SourceControl.Status

Lista arquivos pendentes de sincronização entre a instância e o Git na direção "push" ou "pull" (Enterprise).

**Quando usar:** Use antes de Pull ou Push para inspecionar diferenças e detectar conflitos.

**Rota da API:** `GET /source-control/status` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *SourceControlService) Status(ctx context.Context, direction string) (*SourceControlStatusResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `direction` | `string` | Sim | Direção consultada ("push" para mudanças locais ou "pull" para remotas). |

**Retorno:** `(*SourceControlStatusResponse, *Response, error)`. Devolve SourceControlStatusResponse com os arquivos pendentes.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `[]SourceControlFileStatus` | Arquivos com mudanças pendentes ou enviadas. |

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
st, _, err := client.SourceControl.Status(ctx, "pull")
if err != nil {
	return err
}
fmt.Println(len(st.Data))
```

