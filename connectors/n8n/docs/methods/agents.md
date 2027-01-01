# Agents (n8n SDK para Go)

Criação, edição, versionamento, publicação, arquivamento e execução de agentes de IA do n8n (v3+).

### Agents.All

Percorre automaticamente todas as páginas de agentes de IA do n8n (v3+) compatíveis com o filtro.

**Quando usar:** Use para listar todos os agentes da instância ou de um projeto sem controlar cursor.

**Rota da API:** Iterador de paginação que chama repetidamente GET /agents até esgotar os cursores.

```go
func (s *AgentsService) All(ctx context.Context, opts AgentListOptions) iter.Seq2[Agent, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |
| `opts.ProjectID` | `string` | Não | Filtra agentes pertencentes a um projeto específico. |

**Retorno:** `iter.Seq2[Agent, error]`. Devolve um iterador Go (iter.Seq2) que entrega um Agent por vez.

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
for ag, err := range client.Agents.All(ctx, n8n.AgentListOptions{ListOptions: n8n.ListOptions{Limit: 20}}) {
	if err != nil {
		return err
	}
	fmt.Println(ag.ID, ag.Name)
}
```

### Agents.Archive

Arquiva um agente de IA (v3+) retirando-o da lista ativa sem excluir seu histórico.

**Quando usar:** Use quando quiser pausar e guardar um agente sem perdê-lo definitivamente.

**Rota da API:** `POST /agents/{agentID}/archive` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *AgentsService) Archive(ctx context.Context, agentID string, opts ...CallOption) (*Agent, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `agentID` | `string` | Sim | Identificador do agente a arquivar. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Agent, *Response, error)`. Devolve o Agent atualizado com IsArchived verdadeiro e metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do agente. |
| `Name` | `string` | Nome de exibição do agente. |
| `ProjectID` | `string` | Identificador do projeto dono do agente. |
| `ParentFolderID` | `string` | Identificador opcional da pasta pai. |
| `ParentFolder` | `*Folder` | Metadados da pasta pai quando devolvidos pela API. |
| `Project` | `*ProjectSummary` | Resumo do projeto dono quando devolvido pela API. |
| `AvailableInMCP` | `bool` | Quando ligado, expõe o agente como ferramenta via MCP. |
| `IsArchived` | `bool` | Indica se o agente está arquivado. |
| `IsRunnable` | `bool` | Indica se o agente está pronto para ser executado. |
| `Adopted` | `bool` | Indica se o agente foi adotado. |
| `CollectTraces` | `bool` | Controla a coleta de traces de execução do agente. |
| `HasPublishHistory` | `bool` | Indica se o agente já foi publicado anteriormente. |
| `HasVersionHistory` | `bool` | Indica se o agente possui histórico de versões salvas. |
| `VersionID` | `string` | Identificador da versão de rascunho atual. |
| `ActiveVersionID` | `string` | Identificador da versão publicada atualmente ativa. |
| `ActiveVersion` | `*AgentActiveVersion` | Metadados de integrações da versão ativa. |
| `Config` | `json.RawMessage` | Payload JSON de configuração do agente. |
| `ConfigHash` | `string` | Hash de configuração usado para controle otimista de concorrência. |
| `BaseConfigHash` | `string` | Hash anterior esperado ao enviar uma atualização do agente. |
| `Tools` | `json.RawMessage` | Configuração JSON das ferramentas vinculadas ao agente. |
| `Skills` | `json.RawMessage` | Configuração JSON das skills vinculadas ao agente. |
| `SkillHashes` | `json.RawMessage` | Mapa JSON de hashes das skills vinculadas. |
| `SkillVersions` | `json.RawMessage` | Mapeamento JSON de versões das skills vinculadas. |
| `OutdatedSkillIDs` | `[]string` | Lista de IDs de skills que já possuem versão mais nova. |
| `CreatedAt` | `string` | Data e hora de criação do agente. |
| `UpdatedAt` | `string` | Data e hora da última atualização do agente. |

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
ag, _, err := client.Agents.Archive(ctx, "ag_exemplo_001")
if err != nil {
	return err
}
fmt.Println(ag.ID, ag.IsArchived)
```

### Agents.Create

Cria um novo agente de IA na instância n8n (v3+).

**Quando usar:** Use para provisionar agentes programaticamente a partir de templates ou pipelines.

**Rota da API:** `POST /agents` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *AgentsService) Create(ctx context.Context, in AgentCreate, opts ...CallOption) (*Agent, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `in.Name` | `string` | Sim | Nome de exibição do novo agente. |
| `in.ProjectID` | `string` | Não | Identificador do projeto dono do agente. |
| `in.AvailableInMCP` | `*bool` | Não | Expõe o agente via MCP quando ligado. |
| `in.Config` | `json.RawMessage` | Não | Objeto JSON com a configuração inicial do agente. |
| `in.Tools` | `json.RawMessage` | Não | Objeto JSON com as ferramentas iniciais do agente. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Agent, *Response, error)`. Devolve o Agent recém-criado com ID e versão inicial.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do agente. |
| `Name` | `string` | Nome de exibição do agente. |
| `ProjectID` | `string` | Identificador do projeto dono do agente. |
| `ParentFolderID` | `string` | Identificador opcional da pasta pai. |
| `ParentFolder` | `*Folder` | Metadados da pasta pai quando devolvidos pela API. |
| `Project` | `*ProjectSummary` | Resumo do projeto dono quando devolvido pela API. |
| `AvailableInMCP` | `bool` | Quando ligado, expõe o agente como ferramenta via MCP. |
| `IsArchived` | `bool` | Indica se o agente está arquivado. |
| `IsRunnable` | `bool` | Indica se o agente está pronto para ser executado. |
| `Adopted` | `bool` | Indica se o agente foi adotado. |
| `CollectTraces` | `bool` | Controla a coleta de traces de execução do agente. |
| `HasPublishHistory` | `bool` | Indica se o agente já foi publicado anteriormente. |
| `HasVersionHistory` | `bool` | Indica se o agente possui histórico de versões salvas. |
| `VersionID` | `string` | Identificador da versão de rascunho atual. |
| `ActiveVersionID` | `string` | Identificador da versão publicada atualmente ativa. |
| `ActiveVersion` | `*AgentActiveVersion` | Metadados de integrações da versão ativa. |
| `Config` | `json.RawMessage` | Payload JSON de configuração do agente. |
| `ConfigHash` | `string` | Hash de configuração usado para controle otimista de concorrência. |
| `BaseConfigHash` | `string` | Hash anterior esperado ao enviar uma atualização do agente. |
| `Tools` | `json.RawMessage` | Configuração JSON das ferramentas vinculadas ao agente. |
| `Skills` | `json.RawMessage` | Configuração JSON das skills vinculadas ao agente. |
| `SkillHashes` | `json.RawMessage` | Mapa JSON de hashes das skills vinculadas. |
| `SkillVersions` | `json.RawMessage` | Mapeamento JSON de versões das skills vinculadas. |
| `OutdatedSkillIDs` | `[]string` | Lista de IDs de skills que já possuem versão mais nova. |
| `CreatedAt` | `string` | Data e hora de criação do agente. |
| `UpdatedAt` | `string` | Data e hora da última atualização do agente. |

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
ag, _, err := client.Agents.Create(ctx, n8n.AgentCreate{
	Name: "Assistente de Triagem",
})
if err != nil {
	return err
}
fmt.Println(ag.ID, ag.Name)
```

### Agents.Delete

Exclui permanentemente um agente de IA (v3+). Ação irreversível que nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use para remover definitivamente um agente de teste ou descontinuado.

**Rota da API:** `DELETE /agents/{agentID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *AgentsService) Delete(ctx context.Context, agentID string, opts ...CallOption) (*Agent, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `agentID` | `string` | Sim | Identificador do agente a excluir. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Agent, *Response, error)`. Devolve o resumo do Agent excluído e metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do agente. |
| `Name` | `string` | Nome de exibição do agente. |
| `ProjectID` | `string` | Identificador do projeto dono do agente. |
| `ParentFolderID` | `string` | Identificador opcional da pasta pai. |
| `ParentFolder` | `*Folder` | Metadados da pasta pai quando devolvidos pela API. |
| `Project` | `*ProjectSummary` | Resumo do projeto dono quando devolvido pela API. |
| `AvailableInMCP` | `bool` | Quando ligado, expõe o agente como ferramenta via MCP. |
| `IsArchived` | `bool` | Indica se o agente está arquivado. |
| `IsRunnable` | `bool` | Indica se o agente está pronto para ser executado. |
| `Adopted` | `bool` | Indica se o agente foi adotado. |
| `CollectTraces` | `bool` | Controla a coleta de traces de execução do agente. |
| `HasPublishHistory` | `bool` | Indica se o agente já foi publicado anteriormente. |
| `HasVersionHistory` | `bool` | Indica se o agente possui histórico de versões salvas. |
| `VersionID` | `string` | Identificador da versão de rascunho atual. |
| `ActiveVersionID` | `string` | Identificador da versão publicada atualmente ativa. |
| `ActiveVersion` | `*AgentActiveVersion` | Metadados de integrações da versão ativa. |
| `Config` | `json.RawMessage` | Payload JSON de configuração do agente. |
| `ConfigHash` | `string` | Hash de configuração usado para controle otimista de concorrência. |
| `BaseConfigHash` | `string` | Hash anterior esperado ao enviar uma atualização do agente. |
| `Tools` | `json.RawMessage` | Configuração JSON das ferramentas vinculadas ao agente. |
| `Skills` | `json.RawMessage` | Configuração JSON das skills vinculadas ao agente. |
| `SkillHashes` | `json.RawMessage` | Mapa JSON de hashes das skills vinculadas. |
| `SkillVersions` | `json.RawMessage` | Mapeamento JSON de versões das skills vinculadas. |
| `OutdatedSkillIDs` | `[]string` | Lista de IDs de skills que já possuem versão mais nova. |
| `CreatedAt` | `string` | Data e hora de criação do agente. |
| `UpdatedAt` | `string` | Data e hora da última atualização do agente. |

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
ag, _, err := client.Agents.Delete(ctx, "ag_exemplo_001")
if err != nil {
	return err
}
fmt.Println(ag.ID)
```

### Agents.Get

Busca a definição completa, hash de configuração e versão ativa de um agente pelo ID (v3+).

**Quando usar:** Use antes de atualizar um agente para obter o ConfigHash atual.

**Rota da API:** `GET /agents/{agentID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *AgentsService) Get(ctx context.Context, agentID string) (*Agent, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `agentID` | `string` | Sim | Identificador do agente consultado. |

**Retorno:** `(*Agent, *Response, error)`. Devolve o Agent completo e metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do agente. |
| `Name` | `string` | Nome de exibição do agente. |
| `ProjectID` | `string` | Identificador do projeto dono do agente. |
| `ParentFolderID` | `string` | Identificador opcional da pasta pai. |
| `ParentFolder` | `*Folder` | Metadados da pasta pai quando devolvidos pela API. |
| `Project` | `*ProjectSummary` | Resumo do projeto dono quando devolvido pela API. |
| `AvailableInMCP` | `bool` | Quando ligado, expõe o agente como ferramenta via MCP. |
| `IsArchived` | `bool` | Indica se o agente está arquivado. |
| `IsRunnable` | `bool` | Indica se o agente está pronto para ser executado. |
| `Adopted` | `bool` | Indica se o agente foi adotado. |
| `CollectTraces` | `bool` | Controla a coleta de traces de execução do agente. |
| `HasPublishHistory` | `bool` | Indica se o agente já foi publicado anteriormente. |
| `HasVersionHistory` | `bool` | Indica se o agente possui histórico de versões salvas. |
| `VersionID` | `string` | Identificador da versão de rascunho atual. |
| `ActiveVersionID` | `string` | Identificador da versão publicada atualmente ativa. |
| `ActiveVersion` | `*AgentActiveVersion` | Metadados de integrações da versão ativa. |
| `Config` | `json.RawMessage` | Payload JSON de configuração do agente. |
| `ConfigHash` | `string` | Hash de configuração usado para controle otimista de concorrência. |
| `BaseConfigHash` | `string` | Hash anterior esperado ao enviar uma atualização do agente. |
| `Tools` | `json.RawMessage` | Configuração JSON das ferramentas vinculadas ao agente. |
| `Skills` | `json.RawMessage` | Configuração JSON das skills vinculadas ao agente. |
| `SkillHashes` | `json.RawMessage` | Mapa JSON de hashes das skills vinculadas. |
| `SkillVersions` | `json.RawMessage` | Mapeamento JSON de versões das skills vinculadas. |
| `OutdatedSkillIDs` | `[]string` | Lista de IDs de skills que já possuem versão mais nova. |
| `CreatedAt` | `string` | Data e hora de criação do agente. |
| `UpdatedAt` | `string` | Data e hora da última atualização do agente. |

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
ag, _, err := client.Agents.Get(ctx, "ag_exemplo_001")
if err != nil {
	return err
}
fmt.Println(ag.Name, ag.ConfigHash)
```

### Agents.GetVersion

Recupera o snapshot completo (configuração, ferramentas e skills) de uma versão salva do agente (v3+).

**Quando usar:** Use para auditar ou comparar uma versão específica de um agente.

**Rota da API:** `GET /agents/{agentID}/versions/{versionID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *AgentsService) GetVersion(ctx context.Context, agentID, versionID string) (*AgentVersion, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `agentID` | `string` | Sim | Identificador do agente. |
| `versionID` | `string` | Sim | Identificador da versão salva do agente. |

**Retorno:** `(*AgentVersion, *Response, error)`. Devolve o AgentVersion com configuração, ferramentas e skills da versão.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AgentID` | `string` | Identificador do agente dono desta versão. |
| `VersionID` | `string` | Identificador único da versão. |
| `Name` | `string` | Nome opcional da versão. |
| `Description` | `string` | Descrição opcional da versão. |
| `Author` | `string` | Autor que salvou esta versão. |
| `IsActive` | `bool` | Indica se esta versão está publicada atualmente. |
| `IsCurrent` | `bool` | Indica se esta versão é o rascunho atual. |
| `LastPublished` | `*AgentVersionPublishInfo` | Metadados da última publicação desta versão. |
| `Config` | `json.RawMessage` | Configuração JSON do agente nesta versão. |
| `Tools` | `json.RawMessage` | Ferramentas JSON do agente nesta versão. |
| `Skills` | `json.RawMessage` | Skills JSON vinculadas nesta versão. |
| `CreatedAt` | `string` | Data e hora de criação da versão. |
| `UpdatedAt` | `string` | Data e hora da última atualização da versão. |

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
ver, _, err := client.Agents.GetVersion(ctx, "ag_exemplo_001", "ver_exemplo_001")
if err != nil {
	return err
}
fmt.Println(ver.VersionID, ver.IsActive)
```

### Agents.List

Lista uma página de agentes de IA da instância ou de um projeto específico (v3+).

**Quando usar:** Use em telas paginadas ou buscas filtradas por projeto.

**Rota da API:** `GET /agents` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *AgentsService) List(ctx context.Context, opts AgentListOptions) (Page[Agent], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |
| `opts.ProjectID` | `string` | Não | Filtra agentes pertencentes a um projeto específico. |

**Retorno:** `(Page[Agent], *Response, error)`. Devolve Page[Agent] com os agentes da página e NextCursor.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `[]T` | Lista de recursos devolvidos nesta página. |
| `NextCursor` | `string` | Marcador para pedir a próxima página, ou vazio ao final. |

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
page, _, err := client.Agents.List(ctx, n8n.AgentListOptions{ListOptions: n8n.ListOptions{Limit: 20}})
if err != nil {
	return err
}
fmt.Println(len(page.Data))
```

### Agents.ListExecutions

Lista uma página de execuções realizadas por um agente específico, com filtros de sessão e status (v3+).

**Quando usar:** Use para acompanhar histórico de respostas, erros ou sessões de conversa de um agente.

**Rota da API:** `GET /agents/{agentID}/executions` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *AgentsService) ListExecutions(ctx context.Context, agentID string, opts AgentExecutionListOptions) (Page[AgentExecution], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `agentID` | `string` | Sim | Identificador do agente consultado. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |
| `opts.SessionID` | `string` | Não | Filtra execuções por identificador de sessão de conversa. |
| `opts.Status` | `string` | Não | Filtra execuções por estado ("running", "success", "error", "cancelled", "interrupted" ou "awaiting"). |

**Retorno:** `(Page[AgentExecution], *Response, error)`. Devolve Page[AgentExecution] com as execuções da página.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `[]T` | Lista de recursos devolvidos nesta página. |
| `NextCursor` | `string` | Marcador para pedir a próxima página, ou vazio ao final. |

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
page, _, err := client.Agents.ListExecutions(ctx, "ag_exemplo_001", n8n.AgentExecutionListOptions{Status: "error"})
if err != nil {
	return err
}
fmt.Println(len(page.Data))
```

### Agents.ListVersions

Lista uma página com o histórico de versões salvas de um agente (v3+).

**Quando usar:** Use para descobrir qual versão está publicada ou escolher uma versão anterior para publicar.

**Rota da API:** `GET /agents/{agentID}/versions` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *AgentsService) ListVersions(ctx context.Context, agentID string, opts ListOptions) (Page[AgentVersion], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `agentID` | `string` | Sim | Identificador do agente. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |

**Retorno:** `(Page[AgentVersion], *Response, error)`. Devolve Page[AgentVersion] com as versões salvas.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `[]T` | Lista de recursos devolvidos nesta página. |
| `NextCursor` | `string` | Marcador para pedir a próxima página, ou vazio ao final. |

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
page, _, err := client.Agents.ListVersions(ctx, "ag_exemplo_001", n8n.ListOptions{Limit: 10})
if err != nil {
	return err
}
fmt.Println(len(page.Data))
```

### Agents.Publish

Publica uma versão do agente tornando-a ativa para execução (v3+). Nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use após testar um rascunho de agente para colocá-lo em produção.

**Rota da API:** `POST /agents/{agentID}/publish` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *AgentsService) Publish(ctx context.Context, agentID string, in *AgentPublishRequest, opts ...CallOption) (*Agent, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `agentID` | `string` | Sim | Identificador do agente a publicar. |
| `in.VersionID` | `string` | Não | Identificador da versão do agente a publicar. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Agent, *Response, error)`. Devolve o Agent atualizado com ActiveVersionID preenchido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do agente. |
| `Name` | `string` | Nome de exibição do agente. |
| `ProjectID` | `string` | Identificador do projeto dono do agente. |
| `ParentFolderID` | `string` | Identificador opcional da pasta pai. |
| `ParentFolder` | `*Folder` | Metadados da pasta pai quando devolvidos pela API. |
| `Project` | `*ProjectSummary` | Resumo do projeto dono quando devolvido pela API. |
| `AvailableInMCP` | `bool` | Quando ligado, expõe o agente como ferramenta via MCP. |
| `IsArchived` | `bool` | Indica se o agente está arquivado. |
| `IsRunnable` | `bool` | Indica se o agente está pronto para ser executado. |
| `Adopted` | `bool` | Indica se o agente foi adotado. |
| `CollectTraces` | `bool` | Controla a coleta de traces de execução do agente. |
| `HasPublishHistory` | `bool` | Indica se o agente já foi publicado anteriormente. |
| `HasVersionHistory` | `bool` | Indica se o agente possui histórico de versões salvas. |
| `VersionID` | `string` | Identificador da versão de rascunho atual. |
| `ActiveVersionID` | `string` | Identificador da versão publicada atualmente ativa. |
| `ActiveVersion` | `*AgentActiveVersion` | Metadados de integrações da versão ativa. |
| `Config` | `json.RawMessage` | Payload JSON de configuração do agente. |
| `ConfigHash` | `string` | Hash de configuração usado para controle otimista de concorrência. |
| `BaseConfigHash` | `string` | Hash anterior esperado ao enviar uma atualização do agente. |
| `Tools` | `json.RawMessage` | Configuração JSON das ferramentas vinculadas ao agente. |
| `Skills` | `json.RawMessage` | Configuração JSON das skills vinculadas ao agente. |
| `SkillHashes` | `json.RawMessage` | Mapa JSON de hashes das skills vinculadas. |
| `SkillVersions` | `json.RawMessage` | Mapeamento JSON de versões das skills vinculadas. |
| `OutdatedSkillIDs` | `[]string` | Lista de IDs de skills que já possuem versão mais nova. |
| `CreatedAt` | `string` | Data e hora de criação do agente. |
| `UpdatedAt` | `string` | Data e hora da última atualização do agente. |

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
ag, _, err := client.Agents.Publish(ctx, "ag_exemplo_001", &n8n.AgentPublishRequest{VersionID: "ver_exemplo_001"})
if err != nil {
	return err
}
fmt.Println(ag.ActiveVersionID)
```

### Agents.Run

Executa um agente de IA enviando uma mensagem de entrada (v3+). Atenção: o agente pode acionar ferramentas com efeitos externos; nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use para conversar com um agente publicado a partir do seu backend.

**Rota da API:** `POST /agents/{agentID}/run` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *AgentsService) Run(ctx context.Context, agentID string, in AgentRunRequest, opts ...CallOption) (*AgentRunResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `agentID` | `string` | Sim | Identificador do agente a executar. |
| `in.Message` | `string` | Sim | Texto ou instrução enviada ao agente. |
| `in.SessionID` | `string` | Não | Identificador opcional para continuar uma sessão de conversa existente. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*AgentRunResponse, *Response, error)`. Devolve AgentRunResponse com texto da resposta, ID de execução, sessão e consumo de tokens.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ExecutionID` | `string` | Identificador único da execução do agente. |
| `SessionID` | `string` | Identificador da sessão de conversa. |
| `Status` | `string` | Estado resultante ("running", "success", "error", "cancelled", "interrupted" ou "awaiting"). |
| `Response` | `string` | Texto de resposta produzido pelo agente. |
| `Error` | `string` | Mensagem de erro quando Status é "error". |
| `Usage` | `*AgentUsage` | Consumo de tokens e custo estimado da execução. |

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
res, _, err := client.Agents.Run(ctx, "ag_exemplo_001", n8n.AgentRunRequest{
	Message: "Resuma os pedidos pendentes de hoje.",
})
if err != nil {
	return err
}
fmt.Println(res.ExecutionID, res.Response)
```

### Agents.StopExecution

Interrompe uma execução de agente em andamento (v3+). Nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use para cancelar uma execução de agente travada ou disparada por engano.

**Rota da API:** `POST /agents/{agentID}/executions/{executionID}/stop` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *AgentsService) StopExecution(ctx context.Context, agentID, executionID string, opts ...CallOption) (*AgentStopExecutionResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `agentID` | `string` | Sim | Identificador do agente. |
| `executionID` | `string` | Sim | Identificador da execução em andamento. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*AgentStopExecutionResponse, *Response, error)`. Devolve AgentStopExecutionResponse com o status resultante (como cancel_requested).

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ExecutionID` | `string` | Identificador da execução interrompida. |
| `Status` | `string` | Estado resultante após o pedido de parada (incluindo "cancel_requested"). |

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
res, _, err := client.Agents.StopExecution(ctx, "ag_exemplo_001", "exec_exemplo_001")
if err != nil {
	return err
}
fmt.Println(res.Status)
```

### Agents.Unarchive

Restaura um agente arquivado de volta para a lista ativa (v3+).

**Quando usar:** Use quando quiser reativar um agente que havia sido arquivado.

**Rota da API:** `POST /agents/{agentID}/unarchive` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *AgentsService) Unarchive(ctx context.Context, agentID string, opts ...CallOption) (*Agent, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `agentID` | `string` | Sim | Identificador do agente a desarquivar. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Agent, *Response, error)`. Devolve o Agent atualizado com IsArchived falso.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do agente. |
| `Name` | `string` | Nome de exibição do agente. |
| `ProjectID` | `string` | Identificador do projeto dono do agente. |
| `ParentFolderID` | `string` | Identificador opcional da pasta pai. |
| `ParentFolder` | `*Folder` | Metadados da pasta pai quando devolvidos pela API. |
| `Project` | `*ProjectSummary` | Resumo do projeto dono quando devolvido pela API. |
| `AvailableInMCP` | `bool` | Quando ligado, expõe o agente como ferramenta via MCP. |
| `IsArchived` | `bool` | Indica se o agente está arquivado. |
| `IsRunnable` | `bool` | Indica se o agente está pronto para ser executado. |
| `Adopted` | `bool` | Indica se o agente foi adotado. |
| `CollectTraces` | `bool` | Controla a coleta de traces de execução do agente. |
| `HasPublishHistory` | `bool` | Indica se o agente já foi publicado anteriormente. |
| `HasVersionHistory` | `bool` | Indica se o agente possui histórico de versões salvas. |
| `VersionID` | `string` | Identificador da versão de rascunho atual. |
| `ActiveVersionID` | `string` | Identificador da versão publicada atualmente ativa. |
| `ActiveVersion` | `*AgentActiveVersion` | Metadados de integrações da versão ativa. |
| `Config` | `json.RawMessage` | Payload JSON de configuração do agente. |
| `ConfigHash` | `string` | Hash de configuração usado para controle otimista de concorrência. |
| `BaseConfigHash` | `string` | Hash anterior esperado ao enviar uma atualização do agente. |
| `Tools` | `json.RawMessage` | Configuração JSON das ferramentas vinculadas ao agente. |
| `Skills` | `json.RawMessage` | Configuração JSON das skills vinculadas ao agente. |
| `SkillHashes` | `json.RawMessage` | Mapa JSON de hashes das skills vinculadas. |
| `SkillVersions` | `json.RawMessage` | Mapeamento JSON de versões das skills vinculadas. |
| `OutdatedSkillIDs` | `[]string` | Lista de IDs de skills que já possuem versão mais nova. |
| `CreatedAt` | `string` | Data e hora de criação do agente. |
| `UpdatedAt` | `string` | Data e hora da última atualização do agente. |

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
ag, _, err := client.Agents.Unarchive(ctx, "ag_exemplo_001")
if err != nil {
	return err
}
fmt.Println(ag.ID, ag.IsArchived)
```

### Agents.Unpublish

Despublica um agente retirando-o de execução ativa (v3+).

**Quando usar:** Use para tirar um agente do ar temporariamente sem apagá-lo.

**Rota da API:** `POST /agents/{agentID}/unpublish` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *AgentsService) Unpublish(ctx context.Context, agentID string, opts ...CallOption) (*Agent, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `agentID` | `string` | Sim | Identificador do agente a despublicar. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Agent, *Response, error)`. Devolve o Agent atualizado sem versão ativa.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do agente. |
| `Name` | `string` | Nome de exibição do agente. |
| `ProjectID` | `string` | Identificador do projeto dono do agente. |
| `ParentFolderID` | `string` | Identificador opcional da pasta pai. |
| `ParentFolder` | `*Folder` | Metadados da pasta pai quando devolvidos pela API. |
| `Project` | `*ProjectSummary` | Resumo do projeto dono quando devolvido pela API. |
| `AvailableInMCP` | `bool` | Quando ligado, expõe o agente como ferramenta via MCP. |
| `IsArchived` | `bool` | Indica se o agente está arquivado. |
| `IsRunnable` | `bool` | Indica se o agente está pronto para ser executado. |
| `Adopted` | `bool` | Indica se o agente foi adotado. |
| `CollectTraces` | `bool` | Controla a coleta de traces de execução do agente. |
| `HasPublishHistory` | `bool` | Indica se o agente já foi publicado anteriormente. |
| `HasVersionHistory` | `bool` | Indica se o agente possui histórico de versões salvas. |
| `VersionID` | `string` | Identificador da versão de rascunho atual. |
| `ActiveVersionID` | `string` | Identificador da versão publicada atualmente ativa. |
| `ActiveVersion` | `*AgentActiveVersion` | Metadados de integrações da versão ativa. |
| `Config` | `json.RawMessage` | Payload JSON de configuração do agente. |
| `ConfigHash` | `string` | Hash de configuração usado para controle otimista de concorrência. |
| `BaseConfigHash` | `string` | Hash anterior esperado ao enviar uma atualização do agente. |
| `Tools` | `json.RawMessage` | Configuração JSON das ferramentas vinculadas ao agente. |
| `Skills` | `json.RawMessage` | Configuração JSON das skills vinculadas ao agente. |
| `SkillHashes` | `json.RawMessage` | Mapa JSON de hashes das skills vinculadas. |
| `SkillVersions` | `json.RawMessage` | Mapeamento JSON de versões das skills vinculadas. |
| `OutdatedSkillIDs` | `[]string` | Lista de IDs de skills que já possuem versão mais nova. |
| `CreatedAt` | `string` | Data e hora de criação do agente. |
| `UpdatedAt` | `string` | Data e hora da última atualização do agente. |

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
ag, _, err := client.Agents.Unpublish(ctx, "ag_exemplo_001")
if err != nil {
	return err
}
fmt.Println(ag.ID, ag.ActiveVersionID)
```

### Agents.Update

Substitui a definição de um agente existente (v3+), omitindo automaticamente campos Extra na raiz exigidos pelo schema.

**Quando usar:** Use após ler o agente com Agents.Get para salvar alterações de nome, configuração ou ferramentas.

**Rota da API:** `PUT /agents/{agentID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *AgentsService) Update(ctx context.Context, agentID string, in Agent, opts ...CallOption) (*Agent, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `agentID` | `string` | Sim | Identificador do agente a atualizar. |
| `in.ID` | `string` | Não | Identificador único do agente. |
| `in.Name` | `string` | Sim | Nome de exibição do agente. |
| `in.ProjectID` | `string` | Não | Identificador do projeto dono do agente. |
| `in.ParentFolderID` | `string` | Não | Identificador opcional da pasta pai. |
| `in.ParentFolder.ID` | `string` | Sim | Identificador único da pasta. |
| `in.ParentFolder.Name` | `string` | Sim | Nome de exibição da pasta. |
| `in.ParentFolder.ParentFolderID` | `string` | Não | Identificador da pasta pai, se aninhada. |
| `in.ParentFolder.ParentFolder.ID` | `string` | Sim | Identificador da pasta pai. |
| `in.ParentFolder.ParentFolder.Name` | `string` | Não | Nome da pasta pai. |
| `in.ParentFolder.ParentFolder.ParentFolderID` | `string` | Não | Identificador da pasta avó, se existir. |
| `in.ParentFolder.HomeProject.ID` | `string` | Sim | Identificador do projeto. |
| `in.ParentFolder.HomeProject.Name` | `string` | Sim | Nome do projeto. |
| `in.ParentFolder.HomeProject.Type` | `string` | Sim | Tipo do projeto ("personal" ou "team"). |
| `in.ParentFolder.HomeProject.Icon.Type` | `string` | Sim | Tipo do ícone ("emoji" ou "icon"). |
| `in.ParentFolder.HomeProject.Icon.Value` | `string` | Sim | Caractere emoji ou nome do ícone. |
| `in.ParentFolder.HomeProject.Icon.Color` | `string` | Não | Cor opcional do ícone. |
| `in.ParentFolder.Path` | `[]string` | Não | Caminho de segmentos desde a raiz do projeto. |
| `in.ParentFolder.Tags.ID` | `string` | Não | Identificador único da tag. |
| `in.ParentFolder.Tags.Name` | `string` | Sim | Nome de exibição da tag. |
| `in.ParentFolder.Tags.CreatedAt` | `*time.Time` | Não | Data e hora de criação. |
| `in.ParentFolder.Tags.UpdatedAt` | `*time.Time` | Não | Data e hora da última alteração. |
| `in.ParentFolder.SubFolderCount` | `int` | Não | Quantidade de subpastas diretas na listagem. |
| `in.ParentFolder.WorkflowCount` | `int` | Não | Quantidade de workflows na listagem. |
| `in.ParentFolder.TotalSubFolders` | `int` | Não | Total de subpastas devolvido em GetFolder. |
| `in.ParentFolder.TotalWorkflows` | `int` | Não | Total de workflows devolvido em GetFolder. |
| `in.ParentFolder.CreatedAt` | `*time.Time` | Não | Data e hora de criação da pasta. |
| `in.ParentFolder.UpdatedAt` | `*time.Time` | Não | Data e hora da última alteração. |
| `in.Project.ID` | `string` | Sim | Identificador do projeto. |
| `in.Project.Name` | `string` | Sim | Nome de exibição do projeto. |
| `in.Project.Type` | `string` | Sim | Tipo ("personal" ou "team"). |
| `in.Project.Description` | `string` | Não | Descrição opcional. |
| `in.Project.CreatorID` | `string` | Não | Identificador do criador. |
| `in.Project.Icon.Type` | `string` | Não | Tipo ("emoji" ou "icon"). |
| `in.Project.Icon.Value` | `string` | Não | Emoji ou nome do ícone. |
| `in.Project.CustomTelemetryTags` | `json.RawMessage` | Não | Tags JSON de telemetria. |
| `in.Project.CreatedAt` | `*time.Time` | Não | Data e hora de criação. |
| `in.Project.UpdatedAt` | `*time.Time` | Não | Data e hora da última alteração. |
| `in.AvailableInMCP` | `bool` | Não | Quando ligado, expõe o agente como ferramenta via MCP. |
| `in.IsArchived` | `bool` | Não | Indica se o agente está arquivado. |
| `in.IsRunnable` | `bool` | Não | Indica se o agente está pronto para ser executado. |
| `in.Adopted` | `bool` | Não | Indica se o agente foi adotado. |
| `in.CollectTraces` | `bool` | Não | Controla a coleta de traces de execução do agente. |
| `in.HasPublishHistory` | `bool` | Não | Indica se o agente já foi publicado anteriormente. |
| `in.HasVersionHistory` | `bool` | Não | Indica se o agente possui histórico de versões salvas. |
| `in.VersionID` | `string` | Não | Identificador da versão de rascunho atual. |
| `in.ActiveVersionID` | `string` | Não | Identificador da versão publicada atualmente ativa. |
| `in.ActiveVersion.VersionID` | `string` | Sim | Identificador da versão publicada. |
| `in.ActiveVersion.Integrations.Type` | `string` | Sim | Identificador do tipo de integração. |
| `in.ActiveVersion.Integrations.CredentialID` | `string` | Não | Identificador da credencial associada à integração. |
| `in.ActiveVersion.Integrations.Settings` | `json.RawMessage` | Não | Configurações JSON específicas da integração. |
| `in.ActiveVersion.Integrations.Approval` | `json.RawMessage` | Não | Regras JSON de aprovação humana (human-in-the-loop). |
| `in.Config` | `json.RawMessage` | Não | Payload JSON de configuração do agente. |
| `in.ConfigHash` | `string` | Não | Hash de configuração usado para controle otimista de concorrência. |
| `in.BaseConfigHash` | `string` | Não | Hash anterior esperado ao enviar uma atualização do agente. |
| `in.Tools` | `json.RawMessage` | Não | Configuração JSON das ferramentas vinculadas ao agente. |
| `in.Skills` | `json.RawMessage` | Não | Configuração JSON das skills vinculadas ao agente. |
| `in.SkillHashes` | `json.RawMessage` | Não | Mapa JSON de hashes das skills vinculadas. |
| `in.SkillVersions` | `json.RawMessage` | Não | Mapeamento JSON de versões das skills vinculadas. |
| `in.OutdatedSkillIDs` | `[]string` | Não | Lista de IDs de skills que já possuem versão mais nova. |
| `in.CreatedAt` | `string` | Não | Data e hora de criação do agente. |
| `in.UpdatedAt` | `string` | Não | Data e hora da última atualização do agente. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Agent, *Response, error)`. Devolve o Agent atualizado com novo ConfigHash.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do agente. |
| `Name` | `string` | Nome de exibição do agente. |
| `ProjectID` | `string` | Identificador do projeto dono do agente. |
| `ParentFolderID` | `string` | Identificador opcional da pasta pai. |
| `ParentFolder` | `*Folder` | Metadados da pasta pai quando devolvidos pela API. |
| `Project` | `*ProjectSummary` | Resumo do projeto dono quando devolvido pela API. |
| `AvailableInMCP` | `bool` | Quando ligado, expõe o agente como ferramenta via MCP. |
| `IsArchived` | `bool` | Indica se o agente está arquivado. |
| `IsRunnable` | `bool` | Indica se o agente está pronto para ser executado. |
| `Adopted` | `bool` | Indica se o agente foi adotado. |
| `CollectTraces` | `bool` | Controla a coleta de traces de execução do agente. |
| `HasPublishHistory` | `bool` | Indica se o agente já foi publicado anteriormente. |
| `HasVersionHistory` | `bool` | Indica se o agente possui histórico de versões salvas. |
| `VersionID` | `string` | Identificador da versão de rascunho atual. |
| `ActiveVersionID` | `string` | Identificador da versão publicada atualmente ativa. |
| `ActiveVersion` | `*AgentActiveVersion` | Metadados de integrações da versão ativa. |
| `Config` | `json.RawMessage` | Payload JSON de configuração do agente. |
| `ConfigHash` | `string` | Hash de configuração usado para controle otimista de concorrência. |
| `BaseConfigHash` | `string` | Hash anterior esperado ao enviar uma atualização do agente. |
| `Tools` | `json.RawMessage` | Configuração JSON das ferramentas vinculadas ao agente. |
| `Skills` | `json.RawMessage` | Configuração JSON das skills vinculadas ao agente. |
| `SkillHashes` | `json.RawMessage` | Mapa JSON de hashes das skills vinculadas. |
| `SkillVersions` | `json.RawMessage` | Mapeamento JSON de versões das skills vinculadas. |
| `OutdatedSkillIDs` | `[]string` | Lista de IDs de skills que já possuem versão mais nova. |
| `CreatedAt` | `string` | Data e hora de criação do agente. |
| `UpdatedAt` | `string` | Data e hora da última atualização do agente. |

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
ag, _, err := client.Agents.Update(ctx, "ag_exemplo_001", n8n.Agent{
	Name:           "Assistente Comercial",
	BaseConfigHash: "hash_exemplo_001",
})
if err != nil {
	return err
}
fmt.Println(ag.Name)
```

