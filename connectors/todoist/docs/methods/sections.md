# Sections (Todoist SDK para Go)

Cria, lista, consulta, arquiva, reordena e remove seções dentro de projetos.

### Sections.All

Itera por todas as seções ativas que atendem aos filtros informados, avançando automaticamente pelas páginas.

**Quando usar:** Conveniente para sincronizar ou inspecionar toda a estrutura de colunas de um projeto ou espaço de trabalho sem lidar com cursores.

**Rota da API:** Iterador de alto nível que consome internamente as páginas da rota de listagem de seções (GET /api/v1/sections).

```go
func (s *SectionsService) All(ctx context.Context, opts SectionListOptions) iter.Seq2[Section, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `int` | Não | Máximo de itens desejados por página, entre 1 e 200; quando zero, usa o padrão de 50. |
| `opts.Cursor` | `string` | Não | Token opaco recebido no campo NextCursor da página anterior para buscar o próximo lote. |
| `opts.ProjectID` | `string` | Não | Limita a listagem às seções de um projeto específico. |
| `opts.WorkspaceID` | `*int64` | Não | Restringe o retorno às seções pertencentes a um workspace. |
| `opts.PublicKey` | `string` | Não | Chave de compartilhamento usada para acessar seções de um projeto público. |

**Retorno:** `iter.Seq2[Section, error]`. Sequência iterável que fornece cada seção ativa encontrada e eventual erro ocorrido durante a paginação.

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
for secao, err := range client.Sections.All(ctx, todoist.SectionListOptions{
	ProjectID: "6c9r4m2k8p1x",
}) {
	if err != nil {
		return err
	}
	fmt.Printf("Seção %s: %s\n", secao.ID, secao.Name)
}
```

### Sections.Archive

Arquiva uma seção de projeto, tirando-a da visualização ativa sem excluir seu histórico.

**Quando usar:** Útil ao concluir uma etapa de um quadro ou sprint e querer limpar o projeto preservando o registro da seção.

**Rota da API:** `POST /api/v1/sections/{section_id}/archive`

```go
func (s *SectionsService) Archive(ctx context.Context, sectionID string) (Section, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `sectionID` | `string` | Sim | Identificador da seção que será arquivada. |

**Retorno:** `(Section, *Response, error)`. Seção atualizada com a marcação de arquivamento, metadados HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código único da seção em base32 gerado pelo Todoist. |
| `UserID` | `string` | Código da conta proprietária da seção. |
| `ProjectID` | `string` | Código do projeto ao qual a seção pertence. |
| `Name` | `string` | Título visível da seção dentro do projeto. |
| `Description` | `string` | Texto descritivo opcional exibido junto à seção. |
| `SectionOrder` | `int` | Posição numérica retornada por visões de sincronização e importação. |
| `OrderKey` | `string` | Chave de ordenação fracionária usada para posicionar a seção. |
| `IsArchived` | `bool` | Mostra se a seção foi movida para o arquivo do projeto. |
| `IsCollapsed` | `bool` | Aponta se as tarefas da seção aparecem recolhidas na interface. |
| `IsDeleted` | `bool` | Informa se a seção foi marcada como excluída. |
| `AddedAt` | `string` | Momento de criação da seção no formato RFC 3339. |
| `UpdatedAt` | `string` | Última data de modificação da seção no padrão RFC 3339. |
| `ArchivedAt` | `string` | Data e hora do arquivamento no padrão RFC 3339, presente apenas quando arquivada. |

**Erros para tratar:**

- `ErrNotFound`: A seção informada não foi encontrada ou não está acessível.
- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
secao, _, err := client.Sections.Archive(ctx, "4k8m2p6r9w3n")
if err != nil {
	return err
}
fmt.Printf("Seção arquivada: %s (arquivada=%v)\n", secao.Name, secao.IsArchived)
```

### Sections.Create

Cria uma nova seção dentro de um projeto, com nome obrigatório e descrição ou ordenação opcionais.

**Quando usar:** Empregue para montar fases, colunas de quadro ou agrupamentos de tarefas ao estruturar um projeto.

**Rota da API:** `POST /api/v1/sections`

```go
func (s *SectionsService) Create(ctx context.Context, params SectionCreate) (Section, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `params.Name` | `string` | Sim | Título obrigatório da seção. |
| `params.ProjectID` | `string` | Sim | Código obrigatório do projeto onde a seção será adicionada. |
| `params.Description` | `string` | Não | Texto opcional que detalha o propósito da nova seção. |
| `params.OrderKey` | `string` | Não | Chave opcional de ordenação fracionária para definir a posição inicial. |

**Retorno:** `(Section, *Response, error)`. Seção recém-criada com identificador e datas preenchidas, resposta HTTP e possível erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código único da seção em base32 gerado pelo Todoist. |
| `UserID` | `string` | Código da conta proprietária da seção. |
| `ProjectID` | `string` | Código do projeto ao qual a seção pertence. |
| `Name` | `string` | Título visível da seção dentro do projeto. |
| `Description` | `string` | Texto descritivo opcional exibido junto à seção. |
| `SectionOrder` | `int` | Posição numérica retornada por visões de sincronização e importação. |
| `OrderKey` | `string` | Chave de ordenação fracionária usada para posicionar a seção. |
| `IsArchived` | `bool` | Mostra se a seção foi movida para o arquivo do projeto. |
| `IsCollapsed` | `bool` | Aponta se as tarefas da seção aparecem recolhidas na interface. |
| `IsDeleted` | `bool` | Informa se a seção foi marcada como excluída. |
| `AddedAt` | `string` | Momento de criação da seção no formato RFC 3339. |
| `UpdatedAt` | `string` | Última data de modificação da seção no padrão RFC 3339. |
| `ArchivedAt` | `string` | Data e hora do arquivamento no padrão RFC 3339, presente apenas quando arquivada. |

**Erros para tratar:**

- `ErrBadRequest`: O nome da seção ou o identificador do projeto está vazio ou inválido.
- `ErrNotFound`: O projeto informado para receber a seção não existe.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
secao, _, err := client.Sections.Create(ctx, todoist.SectionCreate{
	Name:        "Revisão técnica",
	ProjectID:   "6c9r4m2k8p1x",
	Description: "Tarefas aguardando conferência final",
})
if err != nil {
	return err
}
fmt.Printf("Seção criada: %s (%s)\n", secao.Name, secao.ID)
```

### Sections.Delete

Exclui permanentemente uma seção e todas as tarefas contidas nela.

**Quando usar:** Reserve para situações em que tanto o agrupamento quanto as tarefas internas devem ser apagados em definitivo, sem possibilidade de restauração.

**Rota da API:** `DELETE /api/v1/sections/{section_id}`

```go
func (s *SectionsService) Delete(ctx context.Context, sectionID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `sectionID` | `string` | Sim | Identificador da seção que será removida junto com suas tarefas. |

**Retorno:** `(*Response, error)`. Metadados da resposta HTTP confirmando a exclusão e possível erro.

**Erros para tratar:**

- `ErrNotFound`: A seção solicitada não existe ou já foi apagada.
- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
resp, err := client.Sections.Delete(ctx, "4k8m2p6r9w3n")
if err != nil {
	return err
}
fmt.Println("Seção removida com status HTTP:", resp.StatusCode)
```

### Sections.Get

Obtém os dados de uma seção específica pelo identificador, aceitando chave pública opcional para projetos abertos.

**Quando usar:** Serve para consultar nome, descrição e estado de arquivamento de uma seção isolada sem listar todo o projeto.

**Rota da API:** `GET /api/v1/sections/{section_id}`

```go
func (s *SectionsService) Get(ctx context.Context, sectionID string, opts ...SectionGetOptions) (Section, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `sectionID` | `string` | Sim | Identificador da seção a ser consultada. |
| `opts.PublicKey` | `string` | Não | Chave pública opcional necessária para ler seções de projetos compartilhados publicamente. |

**Retorno:** `(Section, *Response, error)`. Estrutura da seção encontrada, resposta HTTP e possível erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código único da seção em base32 gerado pelo Todoist. |
| `UserID` | `string` | Código da conta proprietária da seção. |
| `ProjectID` | `string` | Código do projeto ao qual a seção pertence. |
| `Name` | `string` | Título visível da seção dentro do projeto. |
| `Description` | `string` | Texto descritivo opcional exibido junto à seção. |
| `SectionOrder` | `int` | Posição numérica retornada por visões de sincronização e importação. |
| `OrderKey` | `string` | Chave de ordenação fracionária usada para posicionar a seção. |
| `IsArchived` | `bool` | Mostra se a seção foi movida para o arquivo do projeto. |
| `IsCollapsed` | `bool` | Aponta se as tarefas da seção aparecem recolhidas na interface. |
| `IsDeleted` | `bool` | Informa se a seção foi marcada como excluída. |
| `AddedAt` | `string` | Momento de criação da seção no formato RFC 3339. |
| `UpdatedAt` | `string` | Última data de modificação da seção no padrão RFC 3339. |
| `ArchivedAt` | `string` | Data e hora do arquivamento no padrão RFC 3339, presente apenas quando arquivada. |

**Erros para tratar:**

- `ErrNotFound`: A seção não foi encontrada ou exige chave pública válida para leitura.
- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
secao, _, err := client.Sections.Get(ctx, "4k8m2p6r9w3n")
if err != nil {
	return err
}
fmt.Printf("Seção %s no projeto %s\n", secao.Name, secao.ProjectID)
```

### Sections.List

Busca uma página de seções ativas, podendo filtrar por projeto ou espaço de trabalho.

**Quando usar:** Ideal para exibir as divisões de um projeto específico ou controlar a navegação página por página com cursor.

**Rota da API:** `GET /api/v1/sections`

```go
func (s *SectionsService) List(ctx context.Context, opts SectionListOptions) (Page[Section], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `int` | Não | Máximo de itens desejados por página, entre 1 e 200; quando zero, usa o padrão de 50. |
| `opts.Cursor` | `string` | Não | Token opaco recebido no campo NextCursor da página anterior para buscar o próximo lote. |
| `opts.ProjectID` | `string` | Não | Limita a listagem às seções de um projeto específico. |
| `opts.WorkspaceID` | `*int64` | Não | Restringe o retorno às seções pertencentes a um workspace. |
| `opts.PublicKey` | `string` | Não | Chave de compartilhamento usada para acessar seções de um projeto público. |

**Retorno:** `(Page[Section], *Response, error)`. Uma página com a lista de seções ativas e o cursor para continuar a leitura, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Results` | `[]T` | Itens retornados na página atual. |
| `NextCursor` | `string` | Cursor opaco para solicitar a página seguinte, vazio quando não há mais itens. |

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
page, _, err := client.Sections.List(ctx, todoist.SectionListOptions{
	ListOptions: todoist.ListOptions{Limit: 25},
	ProjectID:   "6c8g9h2k4m",
})
if err != nil {
	return err
}
for _, sec := range page.Results {
	fmt.Println(sec.ID, sec.Name)
}
```

### Sections.ListArchived

Lista as seções arquivadas de um projeto junto da contagem de tarefas concluídas em cada uma.

**Quando usar:** Útil para auditar etapas antigas de um projeto ou permitir que a pessoa recupere colunas arquivadas anteriormente.

**Rota da API:** `GET /api/v1/sections/archived`

```go
func (s *SectionsService) ListArchived(ctx context.Context, opts SectionArchivedOptions) (SectionArchivedResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `int` | Não | Máximo de itens desejados por página, entre 1 e 200; quando zero, usa o padrão de 50. |
| `opts.Cursor` | `string` | Não | Token opaco recebido no campo NextCursor da página anterior para buscar o próximo lote. |
| `opts.ProjectID` | `string` | Sim | Código obrigatório do projeto cujas seções arquivadas serão listadas. |
| `opts.LastSeenID` | `string` | Não | Marcador opcional da página anterior para continuar a paginação. |

**Retorno:** `(SectionArchivedResponse, *Response, error)`. A resposta paginada contendo as seções arquivadas, o resumo de tarefas concluídas, o total e o cursor da próxima página, além da resposta HTTP e de um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Sections` | `[]Section` | Lista de seções arquivadas devolvidas nesta página. |
| `CompletedInfo` | `[]SectionCompletedInfo` | Contagem de tarefas concluídas associada a cada seção arquivada. |
| `HasMore` | `bool` | Sinaliza se ainda existem outras páginas de seções arquivadas. |
| `NextCursor` | `string` | Cursor opaco usado para buscar o próximo lote de resultados. |
| `Total` | `int` | Quantidade geral de seções arquivadas encontradas no projeto. |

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
archived, _, err := client.Sections.ListArchived(ctx, todoist.SectionArchivedOptions{
	ListOptions: todoist.ListOptions{Limit: 20},
	ProjectID:   "6c8g9h2k4m",
})
if err != nil {
	return err
}
fmt.Printf("Total arquivado: %d (%d nesta página)\n", archived.Total, len(archived.Sections))
```

### Sections.Search

Pesquisa seções pelo nome em toda a conta ou dentro de um projeto ou espaço de trabalho.

**Quando usar:** Ajuda a localizar rapidamente uma coluna pelo título sem precisar percorrer toda a árvore de projetos.

**Rota da API:** `GET /api/v1/sections/search`

```go
func (s *SectionsService) Search(ctx context.Context, opts SectionSearchOptions) (Page[Section], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `int` | Não | Máximo de itens desejados por página, entre 1 e 200; quando zero, usa o padrão de 50. |
| `opts.Cursor` | `string` | Não | Token opaco recebido no campo NextCursor da página anterior para buscar o próximo lote. |
| `opts.Query` | `string` | Sim | Termo de busca obrigatório usado para encontrar seções correspondentes. |
| `opts.ProjectID` | `string` | Não | Limita a pesquisa às seções de um único projeto. |
| `opts.WorkspaceID` | `*int64` | Não | Restringe a busca às seções de um workspace específico. |

**Retorno:** `(Page[Section], *Response, error)`. Uma página com as seções encontradas e o cursor seguinte, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Results` | `[]T` | Itens retornados na página atual. |
| `NextCursor` | `string` | Cursor opaco para solicitar a página seguinte, vazio quando não há mais itens. |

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
page, _, err := client.Sections.Search(ctx, todoist.SectionSearchOptions{
	ListOptions: todoist.ListOptions{Limit: 10},
	Query:       "Revisão",
	ProjectID:   "6c8g9h2k4m",
})
if err != nil {
	return err
}
for _, sec := range page.Results {
	fmt.Println(sec.ID, sec.Name)
}
```

### Sections.Unarchive

Restaura uma seção arquivada para o estado ativo no projeto.

**Quando usar:** Serve para reabrir uma fase de trabalho que havia sido arquivada e voltar a exibir suas tarefas no quadro principal.

**Rota da API:** `POST /api/v1/sections/{section_id}/unarchive`

```go
func (s *SectionsService) Unarchive(ctx context.Context, sectionID string) (Section, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `sectionID` | `string` | Sim | Identificador da seção arquivada que será restaurada. |

**Retorno:** `(Section, *Response, error)`. Os dados atualizados da seção restaurada, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código único da seção em base32 gerado pelo Todoist. |
| `UserID` | `string` | Código da conta proprietária da seção. |
| `ProjectID` | `string` | Código do projeto ao qual a seção pertence. |
| `Name` | `string` | Título visível da seção dentro do projeto. |
| `Description` | `string` | Texto descritivo opcional exibido junto à seção. |
| `SectionOrder` | `int` | Posição numérica retornada por visões de sincronização e importação. |
| `OrderKey` | `string` | Chave de ordenação fracionária usada para posicionar a seção. |
| `IsArchived` | `bool` | Mostra se a seção foi movida para o arquivo do projeto. |
| `IsCollapsed` | `bool` | Aponta se as tarefas da seção aparecem recolhidas na interface. |
| `IsDeleted` | `bool` | Informa se a seção foi marcada como excluída. |
| `AddedAt` | `string` | Momento de criação da seção no formato RFC 3339. |
| `UpdatedAt` | `string` | Última data de modificação da seção no padrão RFC 3339. |
| `ArchivedAt` | `string` | Data e hora do arquivamento no padrão RFC 3339, presente apenas quando arquivada. |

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
section, _, err := client.Sections.Unarchive(ctx, "7f3a2b9c1d")
if err != nil {
	return err
}
fmt.Println("Seção restaurada:", section.Name, section.IsArchived)
```

### Sections.Update

Altera propriedades de uma seção existente, como nome, descrição, ordem ou estado recolhido.

**Quando usar:** Aplicável ao renomear uma etapa do fluxo, ajustar a descrição ou recolher a coluna na visualização do projeto.

**Rota da API:** `POST /api/v1/sections/{section_id}`

```go
func (s *SectionsService) Update(ctx context.Context, sectionID string, params SectionUpdate) (Section, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `sectionID` | `string` | Sim | Identificador da seção que receberá as alterações. |
| `params.Name` | `Optional[string]` | Não | Novo título aplicado à seção. |
| `params.Description` | `Optional[string]` | Não | Substitui ou limpa o texto descritivo da seção. |
| `params.IsCollapsed` | `Optional[bool]` | Não | Altera se a seção aparece expandida ou recolhida na tela. |
| `params.OrderKey` | `Optional[string]` | Não | Nova chave de ordenação fracionária para reposicionar a seção. |

**Retorno:** `(Section, *Response, error)`. A seção já modificada, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código único da seção em base32 gerado pelo Todoist. |
| `UserID` | `string` | Código da conta proprietária da seção. |
| `ProjectID` | `string` | Código do projeto ao qual a seção pertence. |
| `Name` | `string` | Título visível da seção dentro do projeto. |
| `Description` | `string` | Texto descritivo opcional exibido junto à seção. |
| `SectionOrder` | `int` | Posição numérica retornada por visões de sincronização e importação. |
| `OrderKey` | `string` | Chave de ordenação fracionária usada para posicionar a seção. |
| `IsArchived` | `bool` | Mostra se a seção foi movida para o arquivo do projeto. |
| `IsCollapsed` | `bool` | Aponta se as tarefas da seção aparecem recolhidas na interface. |
| `IsDeleted` | `bool` | Informa se a seção foi marcada como excluída. |
| `AddedAt` | `string` | Momento de criação da seção no formato RFC 3339. |
| `UpdatedAt` | `string` | Última data de modificação da seção no padrão RFC 3339. |
| `ArchivedAt` | `string` | Data e hora do arquivamento no padrão RFC 3339, presente apenas quando arquivada. |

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
section, _, err := client.Sections.Update(ctx, "7f3a2b9c1d", todoist.SectionUpdate{
	Name:        todoist.Some("Em validação"),
	Description: todoist.Some("Itens prontos para conferência final"),
	IsCollapsed: todoist.Some(false),
})
if err != nil {
	return err
}
fmt.Println("Seção atualizada:", section.ID, section.Name)
```

