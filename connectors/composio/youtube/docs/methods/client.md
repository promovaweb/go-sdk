# Client (YouTube (Composio) SDK para Go)

Executa ações do YouTube pelo Composio em vídeos, playlists, legendas, miniaturas, comentários, transmissões ao vivo, inscrições e relatórios do canal conectado.

### Client.AddVideoToPlaylist

Insere um vídeo em uma lista de reprodução existente do canal, na posição escolhida ou ao final da lista. Quem tem acesso à lista de reprodução passa a ver o vídeo na nova ordem, conforme a visibilidade configurada (pública, não listada ou privada). A escrita não é repetida automaticamente em caso de falha de leitura da resposta.

**Quando usar:** Logo depois de subir uma nova aula de um curso ou episódio de série, para encaixar o vídeo no ponto certo da playlist no YouTube Studio sem mexer manualmente na lista.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AddVideoToPlaylist(ctx context.Context, in AddVideoToPlaylistParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.VideoID` | `string` | Sim | Código do vídeo no YouTube (em geral com 11 caracteres) a ser inserido. |
| `in.Position` | `*int64` | Não | Posição numérica começando em zero onde o vídeo entra na ordem da playlist. |
| `in.PlaylistID` | `string` | Sim | Código da playlist que vai receber o vídeo. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado com o identificador de registro da execução e os dados JSON do item criado na playlist, a resposta HTTP do Composio e um erro, se houver.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `ErrProviderAPI`: Erro devolvido pelo YouTube, como playlist inexistente, vídeo removido ou falta de permissão na conta.
- `composio.ErrWriteResponseUnreadable`: A resposta da inclusão não pôde ser lida; confira na playlist se o vídeo já entrou antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
pos := int64(0)
res, _, err := client.AddVideoToPlaylist(ctx, youtube.AddVideoToPlaylistParams{
	PlaylistID: "PL_exemplo_curso_01",
	VideoID:    "vid_exemplo_01",
	Position:   &pos,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.BatchGetVideoStats

Consulta em uma única chamada as estatísticas de até 50 vídeos do YouTube, trazendo os blocos de dados solicitados para cada identificador informado.

**Quando usar:** Para atualizar um painel interno com visualizações, curtidas e comentários dos vídeos publicados na última semana sem disparar uma requisição para cada vídeo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) BatchGetVideoStats(ctx context.Context, in BatchGetVideoStatsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `[]string` | Sim | Lista obrigatória com até 50 códigos de vídeos do YouTube para consultar. |
| `in.Part` | `string` | Sim | Seções do recurso de estatísticas pedidas na resposta, separadas por vírgula. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Dono de conteúdo no CMS em nome de quem um parceiro autorizado faz a chamada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado contendo o registro da execução e os dados JSON com as estatísticas dos vídeos consultados, além da resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `ErrProviderAPI`: Falha retornada pelo YouTube, por exemplo cota diária atingida, lista de vídeos inválida ou acesso negado.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.BatchGetVideoStats(ctx, youtube.BatchGetVideoStatsParams{
	ID:   []string{"vid_exemplo_01", "vid_exemplo_02"},
	Part: "statistics",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.BindLiveBroadcast

Associa uma transmissão ao vivo agendada a um fluxo de vídeo configurado, ou remove esse vínculo quando nenhum fluxo é informado. O público só vê a alteração quando a transmissão está visível (pública ou não listada).

**Quando usar:** Antes de abrir o OBS ou o codificador da empresa para uma live de lançamento, conectando o evento agendado ao fluxo de vídeo que vai receber o sinal.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) BindLiveBroadcast(ctx context.Context, in BindLiveBroadcastParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Código único da transmissão ao vivo que terá o vínculo alterado. |
| `in.Part` | `string` | Sim | Blocos de dados da transmissão ao vivo que devem voltar na resposta, separados por vírgula. |
| `in.StreamID` | `string` | Não | Código do fluxo de transmissão ao vivo a conectar; omita para desfazer o vínculo. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Parceiro de conteúdo do CMS representado pelo usuário autenticado. |
| `in.OnBehalfOfContentOwnerChannel` | `string` | Não | Canal vinculado ao parceiro cuja transmissão está sendo associada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Os dados JSON atualizados da transmissão ao vivo com o vínculo aplicado, o identificador do registro, a resposta HTTP do Composio e um possível erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `ErrProviderAPI`: Recusa do YouTube ao vincular a transmissão, como evento encerrado, fluxo incompatível ou conta sem permissão para transmissões ao vivo.
- `composio.ErrWriteResponseUnreadable`: O retorno do vínculo falhou na leitura; confirme o estado da transmissão antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.BindLiveBroadcast(ctx, youtube.BindLiveBroadcastParams{
	ID:       "bc_exemplo_01",
	Part:     "id,contentDetails",
	StreamID: "ls_exemplo_01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateAbuseReport

Envia uma denúncia de abuso ao YouTube sobre um conteúdo ou entidade, registrando o motivo e a descrição do ocorrido. O envio é definitivo e vai direto para a análise da equipe do YouTube, sem aparecer publicamente no canal.

**Quando usar:** A equipe de moderação identifica vídeos ou perfis que violam diretrizes da comunidade ou se passam pela marca e precisa formalizar a denúncia pela integração.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateAbuseReport(ctx context.Context, in CreateAbuseReportParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Part` | `string` | Sim | Propriedades do recurso gravadas e retornadas, informadas em lista separada por vírgula. |
| `in.Subject` | `json.RawMessage` | Não | Alvo principal da denúncia enviada ao YouTube. |
| `in.AbuseTypes` | `[]json.RawMessage` | Não | Categorias de abuso associadas à denúncia. |
| `in.Description` | `string` | Não | Relato descritivo explicando o problema encontrado. |
| `in.RelatedEntities` | `[]json.RawMessage` | Não | Entidades ligadas ao caso reportado na denúncia. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da execução com o JSON da denúncia registrada, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `ErrProviderAPI`: Erro do YouTube ao processar a denúncia, como motivo inválido, recurso não encontrado ou permissão insuficiente.
- `composio.ErrWriteResponseUnreadable`: Não foi possível ler a confirmação da denúncia; verifique se o protocolo já foi criado antes de reenviar.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.CreateAbuseReport(ctx, youtube.CreateAbuseReportParams{
	Part:        "subject,abuseTypes,description",
	Subject:     json.RawMessage(`{"videoId":"vid_exemplo_01"}`),
	AbuseTypes:  []json.RawMessage{json.RawMessage(`{"id":"spam"}`)},
	Description: "Conteúdo repetitivo fora das diretrizes do canal.",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateAnalyticsGroup

Cria um grupo personalizado no relatórios de desempenho do YouTube para reunir vídeos, listas de reprodução ou canais sob um mesmo nome. O grupo fica visível apenas para quem tem acesso interno aos relatórios do canal.

**Quando usar:** No início de uma campanha trimestral, para separar os vídeos patrocinados em um grupo próprio e acompanhar retenção e receita à parte do restante do canal.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateAnalyticsGroup(ctx context.Context, in CreateAnalyticsGroupParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Snippet` | `json.RawMessage` | Sim | Metadados iniciais contendo o nome obrigatório do grupo. |
| `in.ContentDetails` | `json.RawMessage` | Sim | Definição obrigatória do tipo de recurso reunido pelo grupo. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Proprietário de conteúdo no CMS em nome de quem o grupo é criado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado com o registro da chamada e o JSON do grupo recém-criado no Analytics, junto da resposta HTTP do Composio e do erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `ErrProviderAPI`: Erro devolvido pelo YouTube Analytics, como tipo de item inválido ou limite de grupos atingido.
- `composio.ErrWriteResponseUnreadable`: Falha ao ler o corpo da resposta; liste os grupos do Analytics para confirmar se o novo grupo foi salvo.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.CreateAnalyticsGroup(ctx, youtube.CreateAnalyticsGroupParams{
	Snippet:        json.RawMessage(`{"title":"Campanha Primeiro Trimestre"}`),
	ContentDetails: json.RawMessage(`{"itemType":"youtube#video"}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateAnalyticsGroupItem

Adiciona um vídeo, lista de reprodução ou canal a um grupo já criado no relatórios de desempenho do YouTube. A inclusão afeta somente a organização interna dos relatórios da equipe.

**Quando usar:** Assim que um vídeo de uma série entra no ar, para vinculá-lo automaticamente ao grupo de métricas daquela série sem editar o painel na mão.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateAnalyticsGroupItem(ctx context.Context, in CreateAnalyticsGroupItemParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GroupID` | `string` | Sim | Código do grupo de análises que vai receber o novo item. |
| `in.Resource` | `json.RawMessage` | Sim | Objeto do item a incluir no grupo, exigindo o identificador do recurso. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Proprietário de conteúdo no CMS pelo qual o parceiro autenticado atua. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado com o identificador de registro e o JSON do item vinculado ao grupo, além da resposta HTTP do Composio e de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `ErrProviderAPI`: Falha do YouTube Analytics, como grupo inexistente, tipo de recurso incompatível com o grupo ou item duplicado.
- `composio.ErrWriteResponseUnreadable`: A resposta não pôde ser decodificada; consulte os itens do grupo antes de repetir a inclusão.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.CreateAnalyticsGroupItem(ctx, youtube.CreateAnalyticsGroupItemParams{
	GroupID:  "grp_exemplo_01",
	Resource: json.RawMessage(`{"id":"vid_exemplo_01"}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateChannelSection

Cria uma nova prateleira na página inicial do canal, definindo tipo, título, posição e listas de reprodução ou canais exibidos. Assim que salva, a seção passa a aparecer para todos os visitantes da página do canal.

**Quando usar:** Para destacar uma nova série de tutoriais no topo da página inicial do canal durante o lançamento de um produto.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateChannelSection(ctx context.Context, in CreateChannelSectionParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Snippet` | `json.RawMessage` | Sim | Detalhes da seção do canal, como tipo, título e posição na vitrine. |
| `in.ContentDetails` | `json.RawMessage` | Não | Playlists ou canais exibidos dentro da seção criada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado com o registro da execução e os dados JSON da seção criada no canal, acompanhado da resposta HTTP do Composio e do erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `ErrProviderAPI`: Erro do YouTube ao montar a prateleira, como limite máximo de seções atingido ou tipo de seção inválido.
- `composio.ErrWriteResponseUnreadable`: Não foi possível ler o retorno da criação; confira as seções do canal para evitar prateleiras duplicadas.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.CreateChannelSection(ctx, youtube.CreateChannelSectionParams{
	Snippet:        json.RawMessage(`{"type":"singleplaylist","title":"Comece por aqui","position":0}`),
	ContentDetails: json.RawMessage(`{"playlists":["PL_exemplo_curso_01"]}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateComment

Publica um novo comentário de primeiro nível em um vídeo do YouTube usando a conta conectada. O comentário fica visível de imediato para quem acessa o vídeo e a publicação não pode ser desfeita automaticamente.

**Quando usar:** Logo após publicar um vídeo, para fixar o primeiro comentário com o resumo dos capítulos, links de apoio ou uma pergunta para abrir a conversa com a audiência.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateComment(ctx context.Context, in CreateCommentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.VideoID` | `string` | Sim | Código do vídeo que receberá o comentário. |
| `in.ChannelID` | `string` | Sim | Código do canal dono do vídeo onde o comentário será postado. |
| `in.TextOriginal` | `string` | Sim | Mensagem escrita que aparecerá no comentário. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado com o identificador de registro e o JSON do comentário publicado, junto da resposta HTTP do Composio e de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `ErrProviderAPI`: Erro do YouTube ao publicar, como comentários desativados no vídeo, vídeo privado sem acesso ou texto recusado.
- `composio.ErrWriteResponseUnreadable`: A resposta da postagem não pôde ser lida; verifique no vídeo se o comentário já apareceu antes de enviar outro.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.CreateComment(ctx, youtube.CreateCommentParams{
	VideoID:      "vid_exemplo_01",
	ChannelID:    "UC_exemplo_canal_01",
	TextOriginal: "Material complementar disponível em https://example.com/guia",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateCommentReply

Publica uma resposta vinculada a um comentário já existente em um vídeo. A resposta aparece publicamente na conversa para qualquer pessoa que visualize o vídeo e não é desfeita de forma automática.

**Quando usar:** A equipe de atendimento responde dúvidas recorrentes deixadas nos comentários dos vídeos de suporte direto do sistema interno.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateCommentReply(ctx context.Context, in CreateCommentReplyParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ParentID` | `string` | Sim | Código do comentário principal ao qual a resposta será vinculada. |
| `in.TextOriginal` | `string` | Sim | Conteúdo de texto da resposta enviada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado contendo o registro da execução e o JSON da resposta publicada, mais a resposta HTTP do Composio e o erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `ErrProviderAPI`: Falha retornada pelo YouTube, como comentário original removido, comentários bloqueados ou conta sem permissão.
- `composio.ErrWriteResponseUnreadable`: Falha na leitura da resposta; confira a conversa no vídeo para não publicar a mesma resposta duas vezes.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.CreateCommentReply(ctx, youtube.CreateCommentReplyParams{
	ParentID:     "Ugz_exemplo_comentario_01",
	TextOriginal: "Obrigado pela pergunta! O passo a passo está em https://example.com/ajuda",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateLiveBroadcast

Agenda uma nova transmissão ao vivo no canal, definindo título, horário previsto, visibilidade (pública, não listada ou privada) e opções como gravação automática e controles de avanço. Transmissões públicas aparecem no canal como próximas lives; não listadas ficam acessíveis apenas por link e privadas somente para a equipe autorizada.

**Quando usar:** Para programar com antecedência a live semanal de perguntas e respostas ou um webinário de clientes, gerando o endereço da transmissão antes da divulgação.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateLiveBroadcast(ctx context.Context, in CreateLiveBroadcastParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Title` | `string` | Sim | Título exibido na transmissão ao vivo, entre 1 e 100 caracteres. |
| `in.EnableDvr` | `*bool` | Não | Permite que quem assiste volte ou pause a transmissão ao vivo com controles de DVR. |
| `in.CategoryID` | `string` | Não | Código da categoria de vídeo do YouTube atribuída à transmissão. |
| `in.Description` | `string` | Não | Texto descritivo da transmissão ao vivo, com limite de até 5000 caracteres. |
| `in.EnableEmbed` | `*bool` | Não | Autoriza a reprodução da transmissão incorporada em outros sites. |
| `in.PrivacyStatus` | `string` | Sim | Nível de visibilidade da transmissão ao vivo (pública, não listada ou privada). |
| `in.EnableAutoStop` | `*bool` | Não | Define se a transmissão encerra sozinha quando o fluxo vinculado para de enviar sinal. |
| `in.EnableAutoStart` | `*bool` | Não | Define se a transmissão começa sozinha assim que o sinal vinculado fica ativo. |
| `in.RecordFromStart` | `*bool` | Não | Indica se o YouTube grava automaticamente a transmissão desde o início. |
| `in.ScheduledEndTime` | `string` | Não | Data e hora previstas de término em ISO 8601, sempre posteriores ao início. |
| `in.AvailabilityConfig` | `json.RawMessage` | Não | Regras opcionais de bloqueio global ou disponibilidade por região para a transmissão agendada. |
| `in.ScheduledStartTime` | `string` | Sim | Data e hora futuras de início em ISO 8601 com fuso horário obrigatório. |
| `in.EnableMonitorStream` | `*bool` | Não | Ativa o fluxo privado de prévia usado para testar o sinal e aplicar atraso. |
| `in.EnableClosedCaptions` | `*bool` | Não | Habilita o envio de legendas ocultas por HTTP POST durante a transmissão. |
| `in.BroadcastStreamDelayMs` | `*int64` | Não | Atraso aplicado ao fluxo de monitoramento em milissegundos. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Proprietário de conteúdo no CMS em nome de quem a transmissão é criada. |
| `in.SelfDeclaredMadeForKids` | `*bool` | Não | Declaração do dono do canal indicando se a transmissão é voltada para crianças. |
| `in.OnBehalfOfContentOwnerChannel` | `string` | Não | Canal associado ao proprietário de conteúdo informado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado com o registro da chamada e os dados JSON da transmissão criada, incluindo o identificador do evento e do chat ao vivo, além da resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `ErrProviderAPI`: Recusa do YouTube ao agendar, como canal sem habilitação para lives, horário no passado ou configuração inválida.
- `composio.ErrWriteResponseUnreadable`: Não foi possível ler o retorno do agendamento; consulte as transmissões do canal antes de criar outra.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
enableDVR := true
res, _, err := client.CreateLiveBroadcast(ctx, youtube.CreateLiveBroadcastParams{
	Title:              "Live de Perguntas e Respostas",
	Description:        "Encontro semanal com a equipe de produto.",
	PrivacyStatus:      "unlisted",
	ScheduledStartTime: "2027-02-10T19:00:00Z",
	EnableDvr:          &enableDVR,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateLiveChatBan

Aplica um banimento temporário ou permanente a um participante no bate-papo de uma transmissão ao vivo. O participante bloqueado perde de imediato a permissão de enviar mensagens naquele bate-papo; a operação não é revertida automaticamente.

**Quando usar:** Durante uma transmissão ao vivo movimentada, quando um sistema de moderação detecta envio repetido de links indesejados e precisa silenciar a conta na hora.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateLiveChatBan(ctx context.Context, in CreateLiveChatBanParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Part` | `string` | Sim | Bloco do recurso de banimento a gravar e devolver na resposta. |
| `in.Snippet` | `json.RawMessage` | Sim | Configuração com o chat de destino, o usuário punido e o tipo de banimento. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado com o identificador de registro e o JSON do banimento aplicado no chat, além da resposta HTTP do Composio e do erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `ErrProviderAPI`: Erro do YouTube ao moderar o chat, como chat encerrado, canal alvo inválido ou conta sem papel de moderador.
- `composio.ErrWriteResponseUnreadable`: A resposta do banimento não pôde ser lida; confira no chat se o bloqueio entrou em vigor antes de reenviar.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.CreateLiveChatBan(ctx, youtube.CreateLiveChatBanParams{
	Part:    "snippet",
	Snippet: json.RawMessage(`{"liveChatId":"lc_exemplo_01","type":"temporary","banDurationSeconds":300,"bannedUserDetails":{"channelId":"UC_exemplo_usuario_02"}}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateLiveChatMessage

Envia uma mensagem de texto ou enquete para o bate-papo de uma transmissão ao vivo em andamento. Todos os espectadores conectados na transmissão veem a mensagem imediatamente, sem desfazer automático.

**Quando usar:** Para disparar avisos programados no chat durante uma live, como o link do material da aula ou lembretes de encerramento das inscrições.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateLiveChatMessage(ctx context.Context, in CreateLiveChatMessageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Part` | `[]string` | Sim | Lista de seções do recurso gravadas e retornadas pela API. |
| `in.Snippet` | `json.RawMessage` | Sim | Chat de destino junto com o texto da mensagem ou os dados da enquete. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado com o registro da execução e os dados JSON da mensagem entregue ao chat, acompanhado da resposta HTTP do Composio e de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `ErrProviderAPI`: Falha devolvida pelo YouTube, como chat ao vivo fechado, limite de frequência excedido ou mensagem fora das regras.
- `composio.ErrWriteResponseUnreadable`: Falha ao ler a confirmação do envio; cheque o histórico do chat para evitar mensagens repetidas.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.CreateLiveChatMessage(ctx, youtube.CreateLiveChatMessageParams{
	Part:    []string{"snippet"},
	Snippet: json.RawMessage(`{"liveChatId":"lc_exemplo_01","type":"textMessageEvent","textMessageDetails":{"messageText":"Baixe o roteiro em https://example.com/live"}}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateLiveChatModerator

Adiciona um canal do YouTube como moderador padrão do bate-papo de uma transmissão ao vivo. A pessoa indicada passa a ter permissão para apagar mensagens e banir participantes durante a live.

**Quando usar:** Antes de iniciar um evento online com grande audiência, para liberar os membros da equipe de suporte como moderadores do chat.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateLiveChatModerator(ctx context.Context, in CreateLiveChatModeratorParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Part` | `string` | Sim | Seção do recurso de moderação que será escrita e devolvida. |
| `in.ChannelID` | `string` | Sim | Código do canal do usuário que passará a moderar o chat ao vivo. |
| `in.LiveChatID` | `string` | Sim | Código do chat ao vivo obtido nos detalhes da transmissão do canal. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado com o identificador de registro e o JSON do moderador adicionado ao chat, mais a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `ErrProviderAPI`: Erro do YouTube ao conceder moderação, como canal indicado inexistente ou transmissão sem chat ativo.
- `composio.ErrWriteResponseUnreadable`: Não foi possível ler o retorno; liste os moderadores do chat para saber se o convite foi efetivado.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.CreateLiveChatModerator(ctx, youtube.CreateLiveChatModeratorParams{
	Part:       "snippet",
	ChannelID:  "UC_exemplo_moderador_01",
	LiveChatID: "lc_exemplo_01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateLiveStream

Cria um fluxo de envio de vídeo no YouTube com resolução, taxa de quadros e protocolo definidos, pronto para receber o sinal do codificador. A configuração fica restrita ao painel do canal, mas a resposta pode trazer a chave de transmissão e o endereço de envio: trate esses dados como segredo e nunca registre o retorno bruto em logs.

**Quando usar:** Ao preparar um novo estúdio ou uma transmissão recorrente que precisa de uma chave de transmissão dedicada em Full HD a 30 quadros por segundo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateLiveStream(ctx context.Context, in CreateLiveStreamParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Title` | `string` | Sim | Nome identificador do fluxo ao vivo, de 1 a 128 caracteres. |
| `in.FrameRate` | `string` | Sim | Taxa de quadros por segundo do vídeo enviado ao YouTube. |
| `in.Resolution` | `string` | Sim | Resolução de entrada configurada para o vídeo transmitido. |
| `in.Description` | `string` | Não | Texto opcional que descreve o fluxo de transmissão, até 10000 caracteres. |
| `in.IsReusable` | `*bool` | Não | Permite reutilizar o mesmo fluxo em várias transmissões ao vivo. |
| `in.IngestionType` | `string` | Sim | Protocolo usado para transmitir o sinal ao YouTube: rtmp, dash ou hls. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Proprietário de conteúdo do CMS representado ao criar o fluxo. |
| `in.OnBehalfOfContentOwnerChannel` | `string` | Não | Canal ligado ao proprietário de conteúdo informado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado com o registro da chamada e o JSON do fluxo criado (incluindo dados de envio que devem ser guardados com sigilo), a resposta HTTP do Composio e o erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `ErrProviderAPI`: Erro devolvido pelo YouTube, como resolução ou taxa de quadros incompatível com o protocolo escolhido.
- `composio.ErrWriteResponseUnreadable`: A resposta da criação do fluxo não pôde ser lida; consulte os fluxos existentes antes de gerar outra chave.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
reusable := true
res, _, err := client.CreateLiveStream(ctx, youtube.CreateLiveStreamParams{
	Title:         "Estúdio Principal 1080p",
	Description:   "Fluxo fixo para transmissões semanais.",
	FrameRate:     "30fps",
	Resolution:    "1080p",
	IngestionType: "rtmp",
	IsReusable:    &reusable,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreatePlaylist

Cria uma nova lista de reprodução no canal com título, descrição e visibilidade (pública, não listada ou privada). Listas de reprodução públicas aparecem na aba do canal e nas buscas; não listadas abrem só para quem tem o link e privadas ficam visíveis apenas para a conta.

**Quando usar:** Ao lançar uma nova série de aulas ou coletânea temática de vídeos, criando a playlist antes de começar a publicar os episódios.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreatePlaylist(ctx context.Context, in CreatePlaylistParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Title` | `string` | Sim | Nome da playlist que será criada. |
| `in.Description` | `string` | Não | Texto de apresentação exibido na página da playlist. |
| `in.PrivacyStatus` | `string` | Não | Visibilidade da playlist no canal (pública, privada ou não listada). |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado com o identificador de registro e o JSON da playlist recém-criada, junto da resposta HTTP do Composio e de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `ErrProviderAPI`: Falha do YouTube ao criar a playlist, como título inválido, limite de playlists atingido ou permissão negada.
- `composio.ErrWriteResponseUnreadable`: Não foi possível decodificar o retorno; verifique as playlists do canal para confirmar se ela foi criada.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.CreatePlaylist(ctx, youtube.CreatePlaylistParams{
	Title:         "Tutoriais de Integração",
	Description:   "Passo a passo completo para configurar o canal.",
	PrivacyStatus: "public",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreatePlaylistImage

Envia uma imagem quadrada (proporção 1:1, até 50 MiB) para ilustrar uma lista de reprodução existente. Quem acessa a lista de reprodução passa a ver a nova imagem de capa conforme a visibilidade configurada na lista.

**Quando usar:** Para aplicar a arte oficial da campanha na capa de uma playlist recém-criada e manter o padrão visual do canal.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreatePlaylistImage(ctx context.Context, in CreatePlaylistImageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.File` | `json.RawMessage` | Sim | Arquivo de imagem de até 50 MiB em formato quadrado (1:1), com tolerância de 5%. |
| `in.Part` | `string` | Sim | Propriedades da resposta que devem ser retornadas após o envio. |
| `in.Snippet` | `json.RawMessage` | Sim | Dados com o código da playlist e o tipo de imagem enviada. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Código do proprietário de conteúdo para parceiros autorizados do CMS. |
| `in.OnBehalfOfContentOwnerChannel` | `string` | Não | Canal opcional vinculado ao proprietário de conteúdo informado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado contendo o registro da execução e o JSON da imagem associada à playlist, além da resposta HTTP do Composio e do erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `ErrProviderAPI`: Erro do YouTube no envio da imagem, como arquivo fora da proporção quadrada, tamanho acima do limite ou playlist inexistente.
- `composio.ErrWriteResponseUnreadable`: A resposta do envio não pôde ser lida; confira na playlist se a imagem já foi aplicada antes de reenviar.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.CreatePlaylistImage(ctx, youtube.CreatePlaylistImageParams{
	Part:    "id,snippet",
	File:    json.RawMessage(`{"name":"capa-playlist.jpg","mimetype":"image/jpeg","s3key":"uploads/capa-playlist.jpg"}`),
	Snippet: json.RawMessage(`{"playlistId":"PL_exemplo_curso_01","type":"hero"}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreatePost

Publica uma postagem na aba Comunidade do canal de forma pública e imediata para todos os inscritos e visitantes. Recurso restrito a projetos do Google Cloud aprovados no programa piloto de postagens do YouTube e sem desfazer automático.

**Quando usar:** Para avisar os inscritos sobre uma mudança de horário de live ou divulgar um artigo novo na aba Comunidade assim que ele sai no site.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreatePost(ctx context.Context, in CreatePostParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Body` | `json.RawMessage` | Sim | Conteúdo da postagem publicado de forma pública e imediata no canal. |
| `in.Part` | `string` | Sim | Seções obrigatórias separadas por vírgula: snippet, attachments, id ou status. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado com o identificador de registro e o JSON da postagem publicada, acompanhado da resposta HTTP do Composio e de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `ErrProviderAPI`: Recusa do YouTube, comum quando o projeto não está aprovado no piloto de postagens ou o conteúdo descumpre as regras.
- `composio.ErrWriteResponseUnreadable`: Falha ao ler a confirmação da publicação; abra a aba Comunidade do canal antes de publicar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.CreatePost(ctx, youtube.CreatePostParams{
	Part: "id,snippet",
	Body: json.RawMessage(`{"snippet":{"textOriginal":"Novo episódio no ar hoje às 19h!"}}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateReportingJob

Cria uma tarefa agendada na API de Relatórios do YouTube para gerar arquivos periódicos em massa de um tipo de relatório escolhido. A tarefa é de uso interno da equipe de dados e não altera nada visível ao público.

**Quando usar:** Ao montar uma rotina diária de exportação de métricas detalhadas do canal para o data warehouse da empresa.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateReportingJob(ctx context.Context, in CreateReportingJobParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `string` | Sim | Nome legível da tarefa de relatório, com até 100 caracteres. |
| `in.ReportTypeID` | `string` | Sim | Código do tipo de relatório obtido na listagem de tipos disponíveis. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Identificador externo do proprietário de conteúdo representado na chamada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado com o registro da chamada e o JSON da tarefa de relatório criada, junto da resposta HTTP do Composio e do erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `ErrProviderAPI`: Erro devolvido pelo YouTube Reporting, como tipo de relatório inexistente ou tarefa duplicada para o mesmo relatório.
- `composio.ErrWriteResponseUnreadable`: Não foi possível ler o retorno da criação; liste as tarefas de relatório antes de cadastrar outra.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.CreateReportingJob(ctx, youtube.CreateReportingJobParams{
	Name:         "Relatório Diário do Canal",
	ReportTypeID: "channel_basic_a2",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateTestItem

Cria um item de teste no recurso de validação da API do YouTube, sem publicar conteúdo nem alterar dados visíveis do canal.

**Quando usar:** Durante homologação de integrações ou validação de contas de teste com a API do YouTube antes de acionar recursos reais de produção.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateTestItem(ctx context.Context, in CreateTestItemParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Não | Identificador textual opcional do item de teste. |
| `in.ETag` | `string` | Não | Etiqueta de versão (ETag) associada ao recurso enviado. |
| `in.Gaia` | `string` | Não | Valor numérico inteiro em formato de texto enviado no corpo do item. |
| `in.Part` | `[]string` | Sim | Lista obrigatória com pelo menos uma seção solicitada na consulta. |
| `in.Snippet` | `json.RawMessage` | Não | Objeto JSON livre aceito pelo esquema de teste sem campos fixos. |
| `in.FeaturedPart` | `*bool` | Não | Sinalizador booleano enviado no corpo do item de teste. |
| `in.ExternalChannelID` | `string` | Não | Parâmetro textual opcional de consulta para canal externo. |
| `in.OnBehalfOfContentOwnerChannel` | `string` | Não | Parâmetro opcional de consulta indicando o canal do parceiro. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado com o identificador de registro e o JSON do item de teste retornado pela API, além da resposta HTTP do Composio e de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `ErrProviderAPI`: Erro retornado pela API do YouTube ao processar o item de teste ou permissão não autorizada para o recurso.
- `composio.ErrWriteResponseUnreadable`: A resposta não pôde ser lida; confira o registro no Composio antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
featured := true
res, _, err := client.CreateTestItem(ctx, youtube.CreateTestItemParams{
	Part:         []string{"snippet"},
	Snippet:      json.RawMessage(`{}`),
	FeaturedPart: &featured,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateThirdPartyLink

Cria um vínculo entre o canal do YouTube e uma conta ou serviço parceiro externo usando o token de vinculação informado. O vínculo fica associado à conta do canal para integrações autorizadas.

**Quando usar:** Ao conectar o canal a uma plataforma parceira de transmissões, patrocínios ou acompanhamento externo que exige vinculação oficial pelo YouTube.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateThirdPartyLink(ctx context.Context, in CreateThirdPartyLinkParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ETag` | `string` | Não | Tag de versão do recurso quando informada pelo chamador. |
| `in.Kind` | `string` | Não | Tipo do recurso informado no corpo quando aplicável. |
| `in.Part` | `string` | Sim | Seções incluídas na requisição e na resposta: linkingToken, status e snippet. |
| `in.Status` | `json.RawMessage` | Não | Estado atual do vínculo enviado ou retornado. |
| `in.Snippet` | `json.RawMessage` | Não | Informações básicas e dados específicos do tipo de vínculo. |
| `in.LinkingToken` | `string` | Não | Token que identifica a conta e o canal do YouTube a vincular. |
| `in.ExternalChannelID` | `string` | Não | Código do canal que recebe a alteração em cenários de delegação. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado com o registro da execução e os dados JSON do vínculo criado, mais a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `ErrProviderAPI`: Erro do YouTube ao registrar o vínculo, como token expirado, tipo de parceria inválido ou falta de permissão.
- `composio.ErrWriteResponseUnreadable`: Falha na leitura do retorno; liste os vínculos de terceiros do canal para confirmar se já foi salvo.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.CreateThirdPartyLink(ctx, youtube.CreateThirdPartyLinkParams{
	Part:         "linkingToken,snippet,status",
	LinkingToken: "tok_vinculo_exemplo_01",
	Snippet:      json.RawMessage(`{"type":"channelToStoreLink","channelToStoreLink":{"storeName":"Loja Exemplo","storeUrl":"https://example.com/loja"}}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteAnalyticsGroup

Exclui permanentemente um grupo do relatórios de desempenho do YouTube. Os vídeos, listas de reprodução e métricas históricas do canal continuam intactos; apenas o agrupamento salvo desaparece dos relatórios, sem possibilidade de desfazer.

**Quando usar:** Depois de encerrar uma campanha antiga e arquivar os números, para limpar grupos obsoletos no painel do YouTube Analytics.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteAnalyticsGroup(ctx context.Context, in DeleteAnalyticsGroupParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Código do grupo de análises que será removido. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Proprietário de conteúdo no CMS representado pelo usuário autenticado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado com o identificador de registro da exclusão e o retorno JSON da operação, além da resposta HTTP do Composio e de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `ErrProviderAPI`: Erro do YouTube Analytics, como grupo já removido, identificador incorreto ou falta de acesso.
- `composio.ErrWriteResponseUnreadable`: A confirmação da exclusão não pôde ser lida; consulte a lista de grupos antes de tentar apagar de novo.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.DeleteAnalyticsGroup(ctx, youtube.DeleteAnalyticsGroupParams{
	ID: "grp_exemplo_01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteAnalyticsGroupItem

Remove definitivamente um item de um grupo do relatórios de desempenho do YouTube usando o identificador próprio do item no grupo (e não o identificador do vídeo). O vídeo segue publicado normalmente; apenas sai daquele agrupamento de métricas.

**Quando usar:** Um vídeo foi classificado por engano no grupo errado de uma campanha e precisa sair do relatório daquele grupo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteAnalyticsGroupItem(ctx context.Context, in DeleteAnalyticsGroupItemParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Código do item dentro do grupo de análises, diferente do código do grupo ou do vídeo. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Proprietário de conteúdo no CMS em nome de quem o parceiro executa a remoção. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado com o registro da chamada e a confirmação JSON da remoção do item, mais a resposta HTTP do Composio e o erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `ErrProviderAPI`: Falha do YouTube Analytics, como identificador de item inexistente ou permissão insuficiente.
- `composio.ErrWriteResponseUnreadable`: Falha ao ler a resposta da remoção; liste os itens do grupo para confirmar se ele já foi retirado.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.DeleteAnalyticsGroupItem(ctx, youtube.DeleteAnalyticsGroupItemParams{
	ID: "grpi_exemplo_01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteCaptionTrack

Apaga permanentemente uma faixa de legenda de um vídeo do YouTube, exigindo confirmação explícita na chamada. Os espectadores deixam de ver esse idioma nas opções de legenda do vídeo e o arquivo não pode ser recuperado depois.

**Quando usar:** Para descartar uma legenda automática ou uma versão antiga com erros de sincronização antes de subir o arquivo revisado.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteCaptionTrack(ctx context.Context, in DeleteCaptionTrackParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Código único da faixa de legenda a ser removida. |
| `in.ConfirmDelete` | `bool` | Sim | Confirmação explícita exigida para concluir a exclusão definitiva da legenda. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Proprietário de conteúdo em nome do qual a legenda é excluída. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado com o registro da execução e a confirmação JSON da exclusão da legenda, junto da resposta HTTP do Composio e de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `ErrProviderAPI`: Erro do YouTube ao apagar a legenda, como faixa não encontrada, vídeo de outro canal ou permissão negada.
- `composio.ErrWriteResponseUnreadable`: Não foi possível ler o retorno da exclusão; liste as legendas do vídeo para checar se a faixa ainda existe.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.DeleteCaptionTrack(ctx, youtube.DeleteCaptionTrackParams{
	ID:            "cap_exemplo_pt_01",
	ConfirmDelete: true,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteChannelSection

Remove definitivamente uma prateleira da página inicial do canal. Os vídeos e listas de reprodução exibidos nela continuam existindo no canal, mas a seção some da página principal para todos os visitantes e precisa ser recriada caso volte a ser necessária.

**Quando usar:** Ao terminar um evento sazonal ou lançamento, para retirar a prateleira promocional da página inicial do canal.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteChannelSection(ctx context.Context, in DeleteChannelSectionParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Código da seção do canal que será apagada. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Parâmetro restrito a parceiros de conteúdo do YouTube no CMS. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado com o identificador de registro e a confirmação JSON da remoção da seção, além da resposta HTTP do Composio e do erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `ErrProviderAPI`: Erro do YouTube ao remover a seção, como prateleira inexistente ou conta sem permissão para editar o layout do canal.
- `composio.ErrWriteResponseUnreadable`: A confirmação da exclusão falhou na leitura; confira as seções do canal para ver se a prateleira já sumiu.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.DeleteChannelSection(ctx, youtube.DeleteChannelSectionParams{
	ID: "sec_exemplo_01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteComment

Exclui permanentemente um comentário ou resposta de um vídeo do YouTube. O texto desaparece de imediato para todos os visitantes e não há como restaurá-lo após a exclusão.

**Quando usar:** Para remover um comentário ofensivo, spam ou uma resposta publicada pela própria equipe com informação desatualizada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteComment(ctx context.Context, in DeleteCommentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Código do comentário que será removido. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado com o registro da chamada e a confirmação JSON da exclusão do comentário, acompanhado da resposta HTTP do Composio e de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `ErrProviderAPI`: Erro do YouTube ao apagar o comentário, como comentário já excluído ou conta sem permissão sobre o autor ou o canal.
- `composio.ErrWriteResponseUnreadable`: Não foi possível ler o retorno; confira no vídeo se o comentário já foi removido antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.DeleteComment(ctx, youtube.DeleteCommentParams{
	ID: "Ugz_exemplo_comentario_01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteLiveBroadcast

Exclui permanentemente uma transmissão ao vivo agendada ou encerrada do canal.

**Quando usar:** Quando uma transmissão ao vivo criada por engano ou um evento de teste precisa sair da agenda do YouTube Studio antes de ir ao ar.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteLiveBroadcast(ctx context.Context, in DeleteLiveBroadcastParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Código da transmissão ao vivo que será apagada. |
| `in.ConfirmDelete` | `bool` | Sim | Confirmação obrigatória para autorizar a exclusão definitiva da transmissão. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Proprietário de conteúdo do CMS em nome de quem a exclusão ocorre. |
| `in.OnBehalfOfContentOwnerChannel` | `string` | Não | Canal do parceiro cuja transmissão ao vivo será removida. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado bruto da execução da ferramenta com o identificador de registro, a resposta HTTP do Composio e o erro, se houver.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Identificador ausente`: O identificador da transmissão ao vivo é obrigatório e não pode ficar em branco.
- `Resposta ilegível após envio`: Como a exclusão da transmissão não é repetida sozinha, confira no YouTube Studio se o evento já sumiu antes de tentar novamente.
- `Falha da API do YouTube`: Retornado quando o YouTube recusa a exclusão por falta de permissão, ausência de confirmação ou transmissão inexistente.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.DeleteLiveBroadcast(ctx, youtube.DeleteLiveBroadcastParams{
	ID:            "bc_9kL2mNpQrSt",
	ConfirmDelete: true,
})
if err != nil {
	fmt.Println(err)
	return
}
fmt.Println(res.LogID)
```

### Client.DeleteLiveChatBan

Retira um banimento permanente aplicado a um participante no bate-papo de uma transmissão ao vivo.

**Quando usar:** Na revisão de moderação de uma live, se um espectador foi bloqueado de forma definitiva por engano e precisa voltar a comentar no chat.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteLiveChatBan(ctx context.Context, in DeleteLiveChatBanParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Código do banimento retornado na criação, usado para desfazer a punição. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Os dados de confirmação devolvidos pela ferramenta, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Identificador do banimento ausente`: É obrigatório informar o identificador do registro de banimento obtido no momento em que o usuário foi bloqueado.
- `Confirmação incerta`: A remoção não tem nova tentativa automática; se a resposta não puder ser lida, verifique a lista de usuários ocultos do canal.
- `Erro retornado pelo YouTube`: Acontece quando o banimento já expirou, não existe mais ou a conta autenticada não modera o canal.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.DeleteLiveChatBan(ctx, youtube.DeleteLiveChatBanParams{
	ID: "ban_4xT8vWz1aBc",
})
if err != nil {
	fmt.Println(err)
	return
}
fmt.Println(res.String())
```

### Client.DeleteLiveChatMessage

Apaga uma mensagem específica enviada no bate-papo de uma transmissão ao vivo.

**Quando usar:** Durante uma transmissão ao vivo com moderação automatizada para remover spam, links indesejados ou ofensas assim que aparecem no chat.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteLiveChatMessage(ctx context.Context, in DeleteLiveChatMessageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Código da mensagem do chat ao vivo a excluir, não o código do chat inteiro. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O retorno da execução da ferramenta, a resposta HTTP do Composio e o erro caso a exclusão falhe.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Identificador da mensagem vazio`: Informe o identificador da mensagem do chat, e não o identificador da sala de chat ao vivo.
- `Falha na leitura do retorno`: O cliente não repete a chamada em caso de erro de leitura; cheque o histórico do chat para confirmar se a mensagem saiu do ar.
- `Recusa do YouTube`: Ocorre quando a mensagem já foi removida ou o usuário conectado não tem papel de moderador na transmissão.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.DeleteLiveChatMessage(ctx, youtube.DeleteLiveChatMessageParams{
	ID: "LCC.CjgKDQoLVk14YzJhQnM5Z0EqJwoYVUMzZzR2UnpXOGtLOHlQMW5uMm1QZl9REgtWTXhjMmFCczlnQQ",
})
if err != nil {
	fmt.Println(err)
	return
}
fmt.Println(res.LogID)
```

### Client.DeleteLiveChatModerator

Remove a permissão de moderação de um usuário no bate-papo ao vivo do canal.

**Quando usar:** Ao encerrar a participação de um moderador temporário ou reorganizar a equipe que cuida do chat das transmissões ao vivo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteLiveChatModerator(ctx context.Context, in DeleteLiveChatModeratorParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Código do vínculo de moderação que identifica o moderador no chat, distinto do código do canal. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da ferramenta executada, a resposta HTTP recebida do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Identificador do moderador ausente`: É preciso informar o identificador do vínculo de moderação no chat, e não o identificador público do canal da pessoa.
- `Leitura da resposta interrompida`: Sem repetição automática após falha de leitura; consulte a lista de moderadores do canal para confirmar o estado atual.
- `Permissão negada pelo YouTube`: Surge quando a conta autenticada não é proprietária do canal ou o registro de moderador não foi localizado.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.DeleteLiveChatModerator(ctx, youtube.DeleteLiveChatModeratorParams{
	ID: "mod_7pQ3rSt5uVw",
})
if err != nil {
	fmt.Println(err)
	return
}
fmt.Println(res.LogID)
```

### Client.DeleteLiveStream

Exclui uma configuração de fluxo de vídeo usada para enviar sinal de transmissão ao vivo ao YouTube.

**Quando usar:** Para limpar chaves e perfis de entrada de vídeo antigos que não estão mais vinculados a nenhuma transmissão ao vivo no estúdio.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteLiveStream(ctx context.Context, in DeleteLiveStreamParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Código do fluxo ao vivo que será removido. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Proprietário de conteúdo ligado à conta CMS autenticada. |
| `in.OnBehalfOfContentOwnerChannel` | `string` | Não | Canal pertencente ao proprietário de conteúdo informado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Os dados devolvidos pela ferramenta, a resposta HTTP do Composio e o erro em caso de problema.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Identificador do fluxo vazio`: O identificador do fluxo de transmissão ao vivo precisa ser preenchido antes da chamada.
- `Estado incerto após falha de rede`: A operação é definitiva e não roda novamente sozinha; confirme no painel de transmissões se o fluxo foi removido.
- `Fluxo em uso ou inacessível`: O YouTube impede a remoção se o fluxo estiver ativo no momento ou pertencer a outro canal sem delegação válida.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.DeleteLiveStream(ctx, youtube.DeleteLiveStreamParams{
	ID: "ls_8nM4kLp2qRs",
})
if err != nil {
	fmt.Println(err)
	return
}
fmt.Println(res.String())
```

### Client.DeletePlaylist

Apaga uma lista de reprodução inteira do canal sem remover os vídeos individuais que estavam nela.

**Quando usar:** Ao descontinuar uma série de conteúdos ou limpar playlists temporárias de campanhas que já terminaram no YouTube Studio.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeletePlaylist(ctx context.Context, in DeletePlaylistParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Código da playlist do YouTube que será apagada. |
| `in.ConfirmDelete` | `bool` | Sim | Confirmação booleana obrigatória para executar a exclusão da playlist. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Proprietário de conteúdo no CMS representado pelo usuário autenticado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da chamada no Composio, a resposta HTTP associada e um erro caso a exclusão não se complete.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Identificador da playlist obrigatório`: Informe o identificador da playlist que será apagada.
- `Resposta de confirmação perdida`: Como uma playlist excluída não volta e a chamada não se repete automaticamente, verifique o canal antes de reenviar.
- `Erro do YouTube`: Acontece quando a confirmação explícita não foi marcada, a playlist não existe ou a conta não tem permissão sobre ela.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.DeletePlaylist(ctx, youtube.DeletePlaylistParams{
	ID:            "PLx9kL2mNpQrStUvWxYz0123456789abcd",
	ConfirmDelete: true,
})
if err != nil {
	fmt.Println(err)
	return
}
fmt.Println(res.LogID)
```

### Client.DeletePlaylistImage

Remove uma imagem personalizada associada a uma lista de reprodução do canal.

**Quando usar:** Quando a capa especial configurada para uma playlist precisa ser descartada para voltar à miniatura padrão do primeiro vídeo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeletePlaylistImage(ctx context.Context, in DeletePlaylistImageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Código da imagem da playlist obtido na listagem, não o código da playlist. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Proprietário de conteúdo no CMS em nome de quem a imagem é removida. |

**Retorno:** `(ToolResult, *composio.Response, error)`. A estrutura de retorno da ferramenta, a resposta HTTP do Composio e o erro, caso ocorra.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Identificador da imagem ausente`: Passe o identificador próprio da imagem da playlist, e não o identificador da playlist.
- `Falha ao confirmar exclusão`: Não há reenvio automático após erro de leitura; liste as imagens da playlist para saber se a exclusão já aconteceu.
- `Erro da API do YouTube`: Retornado quando a imagem não é encontrada ou a conta não tem acesso de edição à playlist.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.DeletePlaylistImage(ctx, youtube.DeletePlaylistImageParams{
	ID: "pli_5hJ9kLm3nOp",
})
if err != nil {
	fmt.Println(err)
	return
}
fmt.Println(res.LogID)
```

### Client.DeletePlaylistItem

Retira um vídeo de uma lista de reprodução mantendo o vídeo publicado no canal.

**Quando usar:** Ao reorganizar a grade de aulas ou tirar um vídeo desatualizado de uma playlist sem apagar o arquivo original do YouTube.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeletePlaylistItem(ctx context.Context, in DeletePlaylistItemParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Código do item dentro da playlist que será excluído. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O retorno da execução da ferramenta, a resposta HTTP do Composio e o erro se a remoção falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Identificador do item ausente`: É obrigatório informar o identificador do item dentro da playlist, que é diferente do identificador do vídeo.
- `Confirmação não lida`: A retirada do item não é tentada duas vezes automaticamente; confira a playlist se a conexão cair durante a resposta.
- `Item inexistente ou sem permissão`: O YouTube devolve erro quando o item já foi retirado da playlist ou a conta não pode alterá-la.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.DeletePlaylistItem(ctx, youtube.DeletePlaylistItemParams{
	ID: "UEx4OWtMMm1OcFFyU3QuNTZCMDBCMjM2RDU0RkQ0Mg",
})
if err != nil {
	fmt.Println(err)
	return
}
fmt.Println(res.String())
```

### Client.DeletePost

Apaga permanentemente uma publicação da aba de posts do canal.

**Quando usar:** Em canais integrados a um projeto aprovado no piloto de publicações do YouTube, quando um aviso ou enquete precisa ser retirado do ar.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeletePost(ctx context.Context, in DeletePostParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Código obrigatório da postagem do YouTube que será excluída. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Os dados de saída da ferramenta, a resposta HTTP do Composio e o erro, se houver.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Identificador da publicação ausente`: Preencha o identificador da publicação que deseja apagar.
- `Projeto fora do piloto`: Ações de publicações do YouTube funcionam apenas em projetos Google Cloud aprovados no programa piloto.
- `Resposta ilegível`: Como a exclusão do post é definitiva e sem nova tentativa automática, confira a aba de publicações antes de repetir.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.DeletePost(ctx, youtube.DeletePostParams{
	ID: "Ugkx7bN2mPqR8sTuVwXyZ0123456789abcd",
})
if err != nil {
	fmt.Println(err)
	return
}
fmt.Println(res.LogID)
```

### Client.DeleteReportingJob

Encerra e remove uma tarefa agendada de geração de relatórios em lote do YouTube.

**Quando usar:** Quando um pipeline de dados deixa de precisar de exportações diárias de métricas e você quer interromper a criação de novos arquivos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteReportingJob(ctx context.Context, in DeleteReportingJobParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.JobID` | `string` | Sim | Código da tarefa de relatório obtido na listagem de tarefas. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Identificador externo do proprietário de conteúdo representado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da execução da ferramenta, a resposta HTTP do Composio e o erro, se ocorrer.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Identificador da tarefa ausente`: Informe o identificador da tarefa de relatório obtido na listagem de tarefas ativas.
- `Retorno indisponível`: A tarefa apagada não volta automaticamente; se a leitura da resposta falhar, liste as tarefas para validar a exclusão.
- `Erro do YouTube Reporting`: Acontece quando a tarefa não existe mais ou a conta não possui permissão para o proprietário de conteúdo indicado.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.DeleteReportingJob(ctx, youtube.DeleteReportingJobParams{
	JobID: "9b7d2f1a-4c3e-4a8b-9f12-0d1e2f3a4b5c",
})
if err != nil {
	fmt.Println(err)
	return
}
fmt.Println(res.LogID)
```

### Client.DeleteThirdPartyLink

Remove um vínculo de parceiro externo associado ao canal no YouTube.

**Quando usar:** Ao encerrar uma integração com uma plataforma parceira e revogar a ligação vinculada por token ao canal.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteThirdPartyLink(ctx context.Context, in DeleteThirdPartyLinkParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Part` | `[]string` | Não | Campo mantido só por compatibilidade com o provedor; deixe omitido ao excluir. |
| `in.Type` | `string` | Sim | Tipo do vínculo de terceiros que será removido. |
| `in.LinkingToken` | `string` | Sim | Token de vinculação dos links de parceiro que devem ser apagados. |
| `in.ExternalChannelID` | `string` | Não | Código do canal onde a exclusão será aplicada por delegação. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O retorno da ferramenta com o identificador de registro, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Tipo ou token ausente`: Tanto o tipo do vínculo quanto o token de associação do parceiro são obrigatórios para executar a remoção.
- `Falha ao ler a confirmação`: O vínculo não é reenviado sozinho em caso de erro de leitura; verifique os vínculos ativos antes de chamar outra vez.
- `Recusa do YouTube`: Surge quando o token de vínculo não corresponde a um parceiro ativo ou a conta não tem autorização de delegação.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.DeleteThirdPartyLink(ctx, youtube.DeleteThirdPartyLinkParams{
	Type:         "channelToStoreLink",
	LinkingToken: "tok_parceiro_918273645",
})
if err != nil {
	fmt.Println(err)
	return
}
fmt.Println(res.String())
```

### Client.DeleteVideo

Exclui definitivamente um vídeo do canal no YouTube.

**Quando usar:** Para retirar do ar de forma irreversível um vídeo publicado por engano ou substituído por outra versão quando não basta deixá-lo privado.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteVideo(ctx context.Context, in DeleteVideoParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.VideoID` | `string` | Sim | Código do vídeo no YouTube (em geral com 11 caracteres) que será excluído. |
| `in.ConfirmDelete` | `bool` | Sim | Confirmação explícita necessária para apagar o vídeo de forma definitiva. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Proprietário de conteúdo no CMS em nome do qual o parceiro solicita a exclusão. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da execução da ferramenta, a resposta HTTP do Composio e o erro em caso de falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Identificador do vídeo ausente`: Informe o identificador do vídeo do YouTube que será removido.
- `Confirmação incerta na rede`: Um vídeo apagado não pode ser recuperado e a chamada não se repete sozinha; cheque o YouTube Studio se a resposta falhar.
- `Erro do YouTube`: Ocorre quando a confirmação explícita não foi enviada, o vídeo não existe ou a conta não tem permissão para excluí-lo.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.DeleteVideo(ctx, youtube.DeleteVideoParams{
	VideoID:       "dQw4w9WgXcQ",
	ConfirmDelete: true,
})
if err != nil {
	fmt.Println(err)
	return
}
fmt.Println(res.LogID)
```

### Client.DownloadReportingMedia

Baixa o arquivo de dados gerado por uma tarefa de relatórios em lote do YouTube.

**Quando usar:** Depois de consultar um relatório pronto e obter o caminho de mídia, para trazer o arquivo CSV com as métricas detalhadas do canal.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DownloadReportingMedia(ctx context.Context, in DownloadReportingMediaParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Filename` | `string` | Não | Nome sugerido para o arquivo baixado; quando vazio, usa youtube-report.csv. |
| `in.ResourceName` | `string` | Sim | Caminho do recurso de mídia que aparece depois de /v1/media/ na URL de download do relatório. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da ferramenta contendo os dados ou metadados do arquivo baixado, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Nome do recurso ausente`: É obrigatório informar o caminho do recurso de mídia extraído do endereço de download do relatório.
- `Arquivo indisponível`: O YouTube recusa o download quando o relatório expirou, o caminho está incorreto ou a conta não tem acesso ao arquivo.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.DownloadReportingMedia(ctx, youtube.DownloadReportingMediaParams{
	ResourceName: "report/2026-12-01/channel_basic_a2.csv",
	Filename:     "relatorio-dezembro.csv",
})
if err != nil {
	fmt.Println(err)
	return
}
fmt.Println(len(res.Data))
```

### Client.GetChannelActivities

Lista o histórico recente de atividades públicas de um canal, como envios de vídeos e atualizações de listas de reprodução.

**Quando usar:** Para acompanhar automaticamente tudo o que um canal publicou ou organizou dentro de uma janela de datas específica.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetChannelActivities(ctx context.Context, in GetChannelActivitiesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Part` | `string` | Não | Blocos do recurso de atividade incluídos no retorno (como snippet, contentDetails e id). |
| `in.ChannelID` | `string` | Sim | Código do canal cujas atividades serão listadas. |
| `in.PageToken` | `string` | Não | Cursor de paginação devolvido na chamada anterior para buscar a próxima página. |
| `in.MaxResults` | `*int64` | Não | Limite máximo de atividades devolvidas na resposta. |
| `in.PublishedAfter` | `string` | Não | Filtra atividades publicadas após esta data e hora em formato RFC 3339. |
| `in.PublishedBefore` | `string` | Não | Filtra atividades publicadas antes desta data e hora em formato RFC 3339. |

**Retorno:** `(ToolResult, *composio.Response, error)`. A página de atividades em JSON dentro do resultado da ferramenta, a resposta HTTP do Composio e o erro, se houver.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Identificador do canal ausente`: Informe o identificador do canal do qual deseja consultar as atividades.
- `Erro da API do YouTube`: Acontece quando o canal não é encontrado, o formato das datas está inválido ou a cota da API foi atingida.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
limite := int64(20)
res, _, err := client.GetChannelActivities(ctx, youtube.GetChannelActivitiesParams{
	ChannelID:      "UC_x5XG1OV2P6uZZ5FSM9Ttw",
	Part:           "snippet,contentDetails",
	MaxResults:     &limite,
	PublishedAfter: "2026-11-01T00:00:00Z",
})
if err != nil {
	fmt.Println(err)
	return
}
fmt.Println(len(res.Data))
```

### Client.GetChannelIDByHandle

Descobre o identificador interno de um canal a partir do seu arroba público no YouTube.

**Quando usar:** Quando você tem apenas o nome com arroba de um criador ou marca e precisa do identificador do canal para consultar vídeos, playlists ou estatísticas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetChannelIDByHandle(ctx context.Context, in GetChannelIDByHandleParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ChannelHandle` | `string` | Sim | Identificador público do canal no YouTube, com ou sem o símbolo @. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Os dados do canal encontrado no resultado da ferramenta, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Arroba do canal vazio`: Informe o identificador público do canal, com ou sem o símbolo de arroba.
- `Canal não localizado`: O YouTube retorna falha ou resultado vazio quando o arroba não corresponde a nenhum canal ativo.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.GetChannelIDByHandle(ctx, youtube.GetChannelIDByHandleParams{
	ChannelHandle: "@CanalExemploBR",
})
if err != nil {
	fmt.Println(err)
	return
}
fmt.Println(len(res.Data))
```

### Client.GetChannelStatistics

Consulta números de desempenho e informações básicas de um canal, como inscritos, visualizações e quantidade de vídeos.

**Quando usar:** Para alimentar painéis internos de acompanhamento do próprio canal ou coletar métricas públicas de canais monitorados.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetChannelStatistics(ctx context.Context, in GetChannelStatisticsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Não | Códigos de canais do YouTube separados por vírgula. |
| `in.Mine` | `*bool` | Não | Quando verdadeiro, consulta o canal pertencente à conta autenticada. |
| `in.Part` | `string` | Não | Propriedades do recurso de canal solicitadas na resposta, separadas por vírgula. |
| `in.ForHandle` | `string` | Não | Identificador público do canal (handle), com ou sem @. |
| `in.ForUsername` | `string` | Não | Nome de usuário legado usado para localizar o canal. |

**Retorno:** `(ToolResult, *composio.Response, error)`. As estatísticas e partes solicitadas do canal no resultado da ferramenta, a resposta HTTP do Composio e o erro, se houver.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Filtro de canal inválido`: O YouTube exige pelo menos um filtro de busca, como o canal da conta conectada, identificadores, arroba ou nome de usuário.
- `Erro da API do YouTube`: Acontece quando a cota é excedida ou a conta autenticada não possui permissão para consultar o canal próprio.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
meuCanal := true
res, _, err := client.GetChannelStatistics(ctx, youtube.GetChannelStatisticsParams{
	Mine: &meuCanal,
	Part: "snippet,statistics",
})
if err != nil {
	fmt.Println(err)
	return
}
fmt.Println(len(res.Data))
```

### Client.GetJobReport

Busca os detalhes de um relatório específico gerado por uma tarefa de relatórios em lote.

**Quando usar:** Antes de iniciar o download de um arquivo de métricas, para conferir o período coberto e obter o link de mídia do relatório.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetJobReport(ctx context.Context, in GetJobReportParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.JobID` | `string` | Sim | Código da tarefa de relatório que produziu o arquivo. |
| `in.ReportID` | `string` | Sim | Código do relatório gerado cujos metadados serão recuperados. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Identificador do proprietário de conteúdo em nome de quem a consulta é feita. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Os metadados do relatório dentro do resultado da ferramenta, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Identificadores obrigatórios ausentes`: Informe tanto o identificador da tarefa quanto o identificador do relatório gerado.
- `Relatório não encontrado`: Retornado pelo YouTube quando o relatório já expirou ou pertence a outra tarefa ou conta.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.GetJobReport(ctx, youtube.GetJobReportParams{
	JobID:    "9b7d2f1a-4c3e-4a8b-9f12-0d1e2f3a4b5c",
	ReportID: "20261201-report-001",
})
if err != nil {
	fmt.Println(err)
	return
}
fmt.Println(len(res.Data))
```

### Client.GetPlaylistsByID

Recupera título, descrição, miniaturas e status de uma ou mais listas de reprodução a partir dos seus identificadores.

**Quando usar:** Para validar se determinadas playlists estão públicas, atualizar um catálogo local de cursos ou carregar detalhes localizados em outro idioma.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetPlaylistsByID(ctx context.Context, in GetPlaylistsByIDParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Hl` | `string` | Não | Código de idioma usado para retornar títulos e textos localizados das playlists quando disponíveis. |
| `in.ID` | `string` | Sim | Identificadores das playlists separados por vírgula. |
| `in.Part` | `string` | Sim | Blocos de dados da playlist incluídos na resposta, separados por vírgula. |
| `in.PageToken` | `string` | Não | Cursor da página desejada na listagem de playlists. |
| `in.MaxResults` | `*int64` | Não | Quantidade máxima de playlists devolvidas por página, entre 0 e 50. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Identificador do proprietário de conteúdo no CMS para chamadas feitas por parceiros do YouTube. |
| `in.OnBehalfOfContentOwnerChannel` | `string` | Não | Canal vinculado ao proprietário de conteúdo cujas playlists serão consultadas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. A lista de playlists encontradas em JSON no resultado da ferramenta, a resposta HTTP do Composio e o erro, se houver.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Identificador ou seções ausentes`: Informe ao menos um identificador de playlist e quais blocos de dados devem vir na resposta.
- `Erro do YouTube`: Ocorre quando alguma seção informada é inválida ou o acesso a playlists privadas é negado.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
limite := int64(10)
res, _, err := client.GetPlaylistsByID(ctx, youtube.GetPlaylistsByIDParams{
	ID:         "PLx9kL2mNpQrStUvWxYz0123456789abcd",
	Part:       "snippet,status,contentDetails",
	Hl:         "pt-BR",
	MaxResults: &limite,
})
if err != nil {
	fmt.Println(err)
	return
}
fmt.Println(len(res.Data))
```

### Client.GetReportingJob

Consulta a configuração de uma tarefa agendada de relatórios em lote do YouTube.

**Quando usar:** Para conferir o nome, o tipo de relatório e a data de criação de uma tarefa antes de listar seus arquivos ou decidir se ela deve ser encerrada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetReportingJob(ctx context.Context, in GetReportingJobParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.JobID` | `string` | Sim | Identificador da tarefa de relatório obtido previamente na listagem de tarefas. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Identificador externo do proprietário de conteúdo em nome de quem a consulta é feita. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Os dados da tarefa de relatório no resultado da ferramenta, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Identificador da tarefa ausente`: É obrigatório informar o identificador da tarefa que deseja consultar.
- `Tarefa inexistente`: O YouTube devolve erro quando a tarefa já foi excluída ou não pertence à conta autorizada.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.GetReportingJob(ctx, youtube.GetReportingJobParams{
	JobID: "9b7d2f1a-4c3e-4a8b-9f12-0d1e2f3a4b5c",
})
if err != nil {
	fmt.Println(err)
	return
}
fmt.Println(len(res.Data))
```

### Client.GetVideoDetailsBatch

Consulta em lote os metadados, duração e estatísticas de vários vídeos em uma única chamada.

**Quando usar:** Para enriquecer uma lista de vídeos do canal ou de uma playlist sem gastar uma requisição separada para cada vídeo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetVideoDetailsBatch(ctx context.Context, in GetVideoDetailsBatchParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Hl` | `string` | Não | Tag de idioma IETF (como en ou pt-BR) aplicada aos metadados traduzidos dos vídeos. |
| `in.ID` | `[]string` | Sim | Lista com os identificadores dos vídeos do YouTube a consultar. |
| `in.Parts` | `[]string` | Não | Propriedades do recurso de vídeo solicitadas na resposta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Os detalhes consolidados dos vídeos no resultado da ferramenta, a resposta HTTP do Composio e o erro, se houver.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Lista de vídeos vazia`: Passe pelo menos um identificador de vídeo na lista antes de chamar a operação.
- `Erro da API do YouTube`: Acontece quando a quantidade de vídeos passa do limite aceito pela API ou a cota diária se esgota.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.GetVideoDetailsBatch(ctx, youtube.GetVideoDetailsBatchParams{
	ID:    []string{"dQw4w9WgXcQ", "9bZkp7q19f0"},
	Parts: []string{"snippet", "statistics", "contentDetails"},
	Hl:    "pt-BR",
})
if err != nil {
	fmt.Println(err)
	return
}
fmt.Println(len(res.Data))
```

### Client.GetVideoRating

Verifica se a conta autenticada marcou gostei, não gostei ou nenhuma avaliação em um ou mais vídeos.

**Quando usar:** Para checar o estado atual de avaliação antes de exibir um botão de curtida sincronizado ou evitar ações repetidas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetVideoRating(ctx context.Context, in GetVideoRatingParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Identificadores de um ou mais vídeos separados por vírgula para checar a avaliação registrada. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Proprietário de conteúdo usado apenas por parceiros do YouTube. |

**Retorno:** `(ToolResult, *composio.Response, error)`. A avaliação registrada para cada vídeo solicitado no resultado da ferramenta, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Identificador de vídeo ausente`: Informe um ou mais identificadores de vídeo separados por vírgula.
- `Falha de autorização no YouTube`: Ocorre quando a conta conectada não concedeu permissão de leitura sobre avaliações.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.GetVideoRating(ctx, youtube.GetVideoRatingParams{
	ID: "dQw4w9WgXcQ,9bZkp7q19f0",
})
if err != nil {
	fmt.Println(err)
	return
}
fmt.Println(len(res.Data))
```

### Client.GetVideoTrainability

Consulta se um vídeo permite ou restringe o uso do seu conteúdo para treinamento de modelos por terceiros.

**Quando usar:** Em rotinas de governança de acervo no YouTube Studio, para auditar quais vídeos do canal têm permissão de treinamento liberada ou bloqueada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetVideoTrainability(ctx context.Context, in GetVideoTrainabilityParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Identificador do vídeo do YouTube a verificar. |

**Retorno:** `(ToolResult, *composio.Response, error)`. As informações de elegibilidade de treinamento do vídeo no resultado da ferramenta, a resposta HTTP do Composio e o erro, se houver.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Identificador do vídeo ausente`: É obrigatório informar o identificador do vídeo que será consultado.
- `Vídeo inacessível`: O YouTube recusa a consulta se o vídeo não existir ou não puder ser lido pela conta conectada.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.GetVideoTrainability(ctx, youtube.GetVideoTrainabilityParams{
	ID: "dQw4w9WgXcQ",
})
if err != nil {
	fmt.Println(err)
	return
}
fmt.Println(len(res.Data))
```

### Client.InsertLiveBroadcastCuepoint

Insere um ponto de intervalo comercial durante uma transmissão ao vivo que já está no ar.

**Quando usar:** Ao disparar manualmente ou via mesa de corte um intervalo de anúncios no meio de um evento transmitido ao vivo pelo canal.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) InsertLiveBroadcastCuepoint(ctx context.Context, in InsertLiveBroadcastCuepointParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Identificador obrigatório da transmissão ao vivo em andamento onde o intervalo será inserido. |
| `in.Part` | `string` | Não | Seções devolvidas na resposta (id, snippet, contentDetails ou status), separadas por vírgula. |
| `in.Cuepoint` | `json.RawMessage` | Não | Objeto JSON com a configuração do intervalo comercial enviado no corpo da requisição. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Proprietário de conteúdo do parceiro no CMS autorizado, usado junto com o canal vinculado. |
| `in.OnBehalfOfContentOwnerChannel` | `string` | Não | Canal associado ao proprietário de conteúdo responsável pela transmissão ao vivo. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Os dados do ponto de anúncio inserido no resultado da ferramenta, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Identificador da transmissão ausente`: Informe o identificador da transmissão ao vivo que está ativa no momento.
- `Disparo sem confirmação legível`: O intervalo comercial não é repetido automaticamente; confira no painel ao vivo do YouTube Studio se o anúncio entrou no ar.
- `Transmissão fora do ar ou sem monetização`: O YouTube recusa a inserção quando a transmissão não está ativa ou o canal não atende aos requisitos de anúncios ao vivo.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.InsertLiveBroadcastCuepoint(ctx, youtube.InsertLiveBroadcastCuepointParams{
	ID:       "bc_9kL2mNpQrSt",
	Part:     "id,snippet",
	Cuepoint: json.RawMessage(`{"cueType":"cueTypeAd","durationSecs":30}`),
})
if err != nil {
	fmt.Println(err)
	return
}
fmt.Println(res.LogID)
```

### Client.ListAnalyticsGroupItems

Lista os vídeos, listas de reprodução ou canais que fazem parte de um grupo criado no relatórios de desempenho do YouTube.

**Quando usar:** Para conferir quais vídeos estão agrupados em uma campanha ou série antes de comparar retenção e visualizações no Analytics.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListAnalyticsGroupItems(ctx context.Context, in ListAnalyticsGroupItemsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GroupID` | `string` | Sim | Identificador do grupo do YouTube Analytics cujos vídeos, playlists ou canais serão listados. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Identificador do proprietário de conteúdo quando a consulta pertence a um parceiro do YouTube. |

**Retorno:** `(ToolResult, *composio.Response, error)`. A lista de itens do grupo em JSON dentro do resultado da ferramenta, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Identificador do grupo ausente`: Informe o identificador do grupo do YouTube Analytics cujos itens devem ser listados.
- `Grupo inacessível`: Retornado quando o grupo não existe ou a conta autenticada não tem acesso aos dados do YouTube Analytics.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.ListAnalyticsGroupItems(ctx, youtube.ListAnalyticsGroupItemsParams{
	GroupID: "grp_campanha_2026",
})
if err != nil {
	fmt.Println(err)
	return
}
fmt.Println(len(res.Data))
```

### Client.ListAnalyticsGroups

Lista os grupos personalizados de vídeos, listas de reprodução ou canais configurados no relatórios de desempenho do YouTube.

**Quando usar:** Para descobrir os identificadores dos grupos já criados na conta e navegar por todas as páginas de agrupamentos disponíveis.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListAnalyticsGroups(ctx context.Context, in ListAnalyticsGroupsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Não | Identificadores de grupos da conta autenticada separados por vírgula. |
| `in.Mine` | `*bool` | Não | Quando verdadeiro, retorna todos os grupos criados pela conta conectada; deixe vazio ao filtrar por identificadores específicos. |
| `in.PageToken` | `string` | Não | Token da próxima página obtido na resposta anterior para continuar a listagem. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Identificador do proprietário de conteúdo no programa de parceiros do YouTube. |

**Retorno:** `(ToolResult, *composio.Response, error)`. A página de grupos do Analytics no resultado da ferramenta, a resposta HTTP do Composio e o erro, se houver.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Combinação de filtros inválida`: Evite enviar a listagem completa da conta ao mesmo tempo em que filtra por identificadores específicos.
- `Erro do YouTube Analytics`: Ocorre quando faltam escopos de leitura do Analytics ou o token de página informado não é válido.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
meusGrupos := true
res, _, err := client.ListAnalyticsGroups(ctx, youtube.ListAnalyticsGroupsParams{
	Mine: &meusGrupos,
})
if err != nil {
	fmt.Println(err)
	return
}
fmt.Println(len(res.Data))
```

### Client.ListCaptionTracks

Lista as faixas de legenda disponíveis em um vídeo do YouTube.

**Quando usar:** Indicado para conferir em quais idiomas um vídeo já possui legendas publicadas ou automáticas antes de baixar, revisar ou enviar novas faixas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListCaptionTracks(ctx context.Context, in ListCaptionTracksParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Part` | `string` | Não | Partes do recurso de legenda incluídas no retorno, separadas por vírgula. |
| `in.VideoID` | `string` | Sim | Identificador do vídeo do qual serão listadas as faixas de legenda. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado bruto da consulta com as faixas de legenda encontradas, os dados da resposta HTTP da plataforma e um erro caso a chamada falhe.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Vídeo não informado`: Ocorre quando o identificador do vídeo fica vazio ou contém apenas espaços.
- `Falha na API do YouTube`: Retornado quando o vídeo não existe, é privado sem permissão de acesso ou a cota da conta está esgotada.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.ListCaptionTracks(ctx, youtube.ListCaptionTracksParams{
	VideoID: "dQw4w9WgXcQ",
	Part:    "snippet",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListChannelMembers

Consulta a lista de membros pagantes ativos no Clube dos Canais.

**Quando usar:** Ajuda a sincronizar benefícios exclusivos, verificar se determinados inscritos têm assinatura ativa ou filtrar apoiadores por nível mínimo de acesso.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListChannelMembers(ctx context.Context, in ListChannelMembersParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Mode` | `string` | Não | Modo de listagem dos membros; por padrão traz todos os membros atuais dos mais recentes aos mais antigos. |
| `in.Part` | `string` | Sim | Parte do recurso de membro solicitada na resposta. |
| `in.PageToken` | `string` | Não | Cursor retornado em uma chamada anterior feita com o mesmo modo de listagem. |
| `in.MaxResults` | `*int64` | Não | Limite de membros por página, aceitando valores de 0 a 1000. |
| `in.HasAccessToLevel` | `string` | Não | Identificador do nível mínimo de assinatura exigido para incluir o membro na lista. |
| `in.FilterByMemberChannelID` | `string` | Não | Identificadores de até 100 canais separados por vírgula para verificar se são membros. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Traz a página de membros devolvida pelo YouTube, os metadados da resposta HTTP e eventual erro de validação ou execução.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Seção da resposta ausente`: Disparado quando os blocos de dados desejados para cada membro não são especificados.
- `Permissão insuficiente no canal`: Acontece quando o canal autenticado não tem o Clube dos Canais habilitado ou a conta conectada não possui autorização para ver assinantes.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
limit := int64(50)
res, _, err := client.ListChannelMembers(ctx, youtube.ListChannelMembersParams{
	Part:       "snippet",
	Mode:       "all_current",
	MaxResults: &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListChannelSections

Obtém as prateleiras e seções configuradas na página inicial de um canal.

**Quando usar:** Serve para auditar como playlists, vídeos populares e envios recentes estão organizados na vitrine do canal antes de reordenar ou criar novas seções.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListChannelSections(ctx context.Context, in ListChannelSectionsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Hl` | `string` | Não | Parâmetro legado de idioma para textos localizados das seções. |
| `in.ID` | `string` | Não | Identificadores de seções de canal separados por vírgula. |
| `in.Mine` | `*bool` | Não | Quando verdadeiro, lista as seções do canal pertencente à conta autenticada. |
| `in.Part` | `string` | Sim | Propriedades da seção de canal devolvidas na resposta, separadas por vírgula. |
| `in.ChannelID` | `string` | Não | Identificador do canal do YouTube cujas seções serão consultadas. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Proprietário de conteúdo aplicável somente a parceiros do YouTube. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o pacote JSON com as seções encontradas, a resposta HTTP da chamada intermediária e um erro em caso de falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Blocos de resposta não definidos`: A validação local interrompe a chamada se nenhum conjunto de campos da seção for solicitado.
- `Canal inacessível`: Surge quando o identificador informado não corresponde a um canal válido ou o acesso é recusado pelo YouTube.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
mine := true
res, _, err := client.ListChannelSections(ctx, youtube.ListChannelSectionsParams{
	Part: "snippet,contentDetails",
	Mine: &mine,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListChannelVideos

Lista os vídeos publicados em um canal do YouTube com suporte a paginação.

**Quando usar:** Funciona bem para montar um catálogo de publicações do próprio canal ou acompanhar novos envios de um canal específico página por página.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListChannelVideos(ctx context.Context, in ListChannelVideosParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Mine` | `*bool` | Não | Quando verdadeiro, traz os vídeos do canal da própria conta conectada. |
| `in.Part` | `string` | Não | Blocos de informação do item de playlist retornados para cada vídeo. |
| `in.ChannelID` | `string` | Não | Identificador do canal no formato padrão de 24 caracteres iniciado por UC. |
| `in.PageToken` | `string` | Não | Cursor de paginação para avançar com o token da próxima página ou voltar à anterior. |
| `in.MaxResults` | `*int64` | Não | Número máximo de vídeos devolvidos em cada página. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o resultado com os itens de vídeo da página solicitada, o envelope HTTP da requisição e um erro se a operação não completar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Consulta rejeitada pelo YouTube`: Pode acontecer se o identificador do canal estiver fora do formato de vinte e quatro caracteres ou se o token de paginação tiver expirado.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
limit := int64(20)
res, _, err := client.ListChannelVideos(ctx, youtube.ListChannelVideosParams{
	ChannelID:  "UC_x5XG1OV2P6uZZ5FSM9Ttw",
	Part:       "snippet,contentDetails",
	MaxResults: &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListChannels

Busca informações detalhadas de um ou mais canais por identificador, arroba, usuário ou conta conectada.

**Quando usar:** É o caminho direto para descobrir o identificador interno de um canal a partir do arroba público ou ler estatísticas e configurações do canal autenticado.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListChannels(ctx context.Context, in ListChannelsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Hl` | `string` | Não | Código BCP-47 do idioma desejado para os metadados traduzidos do canal. |
| `in.ID` | `string` | Não | Lista de identificadores de canais separados por vírgula. |
| `in.Mine` | `*bool` | Não | Quando verdadeiro, devolve apenas os canais pertencentes ao usuário autenticado. |
| `in.Part` | `string` | Não | Campos do recurso de canal solicitados na resposta, separados por vírgula. |
| `in.ForHandle` | `string` | Não | Identificador público do canal com ou sem arroba, como @Google. |
| `in.PageToken` | `string` | Não | Cursor usado para abrir uma página específica da busca. |
| `in.MaxResults` | `*int64` | Não | Teto de canais exibidos por página. |
| `in.ForUsername` | `string` | Não | Nome de usuário legado usado para localizar o canal. |
| `in.ManagedByMe` | `*bool` | Não | Quando verdadeiro, lista canais administrados pela conta de parceiro conectada. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Identificador de proprietário de conteúdo reservado a parceiros do YouTube. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Fornece os dados dos canais correspondentes em JSON, a resposta HTTP da ponte e um erro quando a consulta falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Erro ao consultar canais`: Retornado quando a combinação de filtros é rejeitada pelo YouTube ou a conta conectada perde validade.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.ListChannels(ctx, youtube.ListChannelsParams{
	ForHandle: "@CanalExemplo",
	Part:      "snippet,statistics",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListCommentReplies

Recupera as respostas enviadas em um comentário principal ou busca comentários específicos por identificador.

**Quando usar:** Útil para carregar toda a conversa abaixo de um comentário em destaque no YouTube Studio e acompanhar interações da audiência.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListCommentReplies(ctx context.Context, in ListCommentRepliesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Não | Identificadores de comentários separados por vírgula. |
| `in.Part` | `string` | Não | Propriedades do comentário incluídas no retorno, separadas por vírgula. |
| `in.ParentID` | `string` | Não | Identificador do comentário principal cujas respostas serão listadas. |
| `in.PageToken` | `string` | Não | Token de paginação devolvido na resposta anterior para buscar o próximo lote. |
| `in.MaxResults` | `*int64` | Não | Limite de comentários retornados por página. |
| `in.TextFormat` | `string` | Não | Formato do texto dos comentários devolvidos, como texto simples ou HTML. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o conjunto de comentários retornados pela API, os detalhes HTTP da chamada e um erro se houver problema na execução.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Comentário indisponível`: Ocorre quando o comentário principal foi removido, está restrito ou o identificador passado não existe.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
limit := int64(25)
res, _, err := client.ListCommentReplies(ctx, youtube.ListCommentRepliesParams{
	ParentID:   "Ugzx9ExampleParent01",
	Part:       "snippet",
	TextFormat: "plainText",
	MaxResults: &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListCommentThreads

Lista conversas de comentários de um vídeo ou canal com filtros de busca, ordenação e moderação.

**Quando usar:** Adequado para monitorar comentários recentes, filtrar mensagens retidas para revisão ou localizar dúvidas por palavra-chave usando a versão atual da ação.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListCommentThreads(ctx context.Context, in ListCommentThreadsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Não | Identificadores específicos de tópicos de comentários separados por vírgula. |
| `in.Part` | `string` | Sim | Propriedades do tópico de comentário que a API deve devolver, separadas por vírgula. |
| `in.Order` | `string` | Não | Ordem de exibição dos tópicos de comentários. |
| `in.VideoID` | `string` | Não | Identificador do vídeo do qual os comentários serão lidos. |
| `in.ChannelID` | `string` | Não | Identificador do canal cujos comentários serão consultados. |
| `in.PageToken` | `string` | Não | Cursor para navegar entre páginas de comentários. |
| `in.MaxResults` | `*int64` | Não | Teto de tópicos devolvidos em uma única página. |
| `in.TextFormat` | `string` | Não | Formato de entrega do texto de cada comentário. |
| `in.SearchTerms` | `string` | Não | Termos de busca para restringir os tópicos retornados. |
| `in.ModerationStatus` | `string` | Não | Estado de moderação usado para filtrar os comentários no YouTube Studio. |
| `in.AllThreadsRelatedToChannelID` | `string` | Não | Identificador do canal para incluir todos os tópicos de comentários associados a ele. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado em JSON com as conversas de comentários da página atual, a resposta HTTP associada e um erro caso a requisição falhe.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Partes da resposta obrigatórias`: Falha antes de sair para a rede quando nenhum bloco de campos das conversas é informado.
- `Comentários desativados ou inacessíveis`: A API do YouTube recusa a leitura quando o vídeo tem comentários desabilitados ou o filtro de moderação exige permissão de proprietário.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
limit := int64(30)
res, _, err := client.ListCommentThreads(ctx, youtube.ListCommentThreadsParams{
	Part:       "snippet,replies",
	VideoID:    "dQw4w9WgXcQ",
	Order:      "time",
	MaxResults: &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListCommentThreadsLegacy

Lista conversas de comentários usando a ação antiga mantida apenas por compatibilidade.

**Quando usar:** Mantenha apenas em integrações antigas que ainda dependem do formato legado; para código novo, prefira a listagem atual de conversas de comentários.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListCommentThreadsLegacy(ctx context.Context, in ListCommentThreadsLegacyParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Não | Identificadores de tópicos de comentários separados por vírgula. |
| `in.Part` | `string` | Não | Partes do recurso de tópico de comentário incluídas na resposta, separadas por vírgula. |
| `in.Order` | `string` | Não | Ordem aplicada aos tópicos de comentários retornados. |
| `in.VideoID` | `string` | Não | Identificador do vídeo cujos tópicos de comentários serão buscados. |
| `in.PageToken` | `string` | Não | Token da página seguinte vindo da resposta anterior. |
| `in.MaxResults` | `*int64` | Não | Quantidade máxima de tópicos de comentários por página. |
| `in.TextFormat` | `string` | Não | Formato desejado para o corpo dos comentários na resposta. |
| `in.SearchTerms` | `string` | Não | Texto usado para filtrar apenas comentários que contenham a expressão informada. |
| `in.AllThreadsRelatedToChannelID` | `string` | Não | Identificador do canal para listar os tópicos de comentários ligados diretamente à página do canal. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Traz o pacote JSON devolvido pela ação legada, a resposta HTTP da chamada e um erro se a execução falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Erro na ação legada`: Pode ocorrer quando o vídeo tem comentários bloqueados, o limite de cota foi atingido ou o provedor recusa os filtros enviados.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
limit := int64(20)
res, _, err := client.ListCommentThreadsLegacy(ctx, youtube.ListCommentThreadsLegacyParams{
	Part:       "snippet",
	VideoID:    "dQw4w9WgXcQ",
	Order:      "relevance",
	MaxResults: &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListComments

Percorre automaticamente uma ou mais páginas de comentários de um vídeo ou canal e devolve os itens já normalizados.

**Quando usar:** Evita controlar paginação manual quando você quer coletar comentários prontos para leitura, limitando a quantidade de páginas ou o total de conversas retornadas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListComments(ctx context.Context, in ListCommentsInput) (ListCommentsResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.VideoID` | `string` | Não | Identificador do vídeo para ler seus comentários; não combine com filtros de canal. |
| `in.ChannelID` | `string` | Não | Identificador do canal para listar tópicos do próprio canal; não combine com filtro por vídeo ou por todos os tópicos do canal. |
| `in.AllThreadsRelatedToChannelID` | `string` | Não | Identificador do canal para percorrer todos os comentários ligados ao canal e aos seus vídeos. |
| `in.Order` | `string` | Não | Ordenação dos comentários por data (time) ou relevância (relevance). |
| `in.SearchTerms` | `string` | Não | Expressão de busca aplicada para filtrar o texto dos comentários. |
| `in.ModerationStatus` | `string` | Não | Filtra os comentários pelo estado de moderação definido no canal. |
| `in.PageToken` | `string` | Não | Cursor inicial opcional para retomar a paginação a partir de um ponto anterior. |
| `in.PageSize` | `int64` | Não | Quantidade opcional de itens pedidos por página, entre 1 e 100. |
| `in.MaxPages` | `int` | Não | Número máximo de páginas consultadas; valores menores ou iguais a zero assumem 1. |
| `in.MaxComments` | `int` | Não | Limite total opcional de tópicos acumulados antes de interromper a leitura. |

**Retorno:** `(ListCommentsResult, error)`. Retorna a lista normalizada de conversas lidas, o cursor da próxima página quando aplicável, a indicação de corte por limite, a contagem de páginas percorridas, os registros de execução e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Comments` | `[]CommentThread` | Lista reunindo todos os tópicos de comentários coletados nas páginas lidas. |
| `NextPageToken` | `string` | Cursor da próxima página quando a leitura parou no fim de uma página inteira; fica vazio se a última página foi cortada pelo limite total. |
| `Truncated` | `bool` | Indica se o limite total cortou a última página no meio, descartando os itens restantes dela. |
| `PagesFetched` | `int` | Total de páginas lidas com sucesso durante a chamada. |
| `LogIDs` | `[]string` | Identificadores de log de execução do Composio correspondentes a cada página consultada. |
| `Raw` | `[]json.RawMessage` | Respostas JSON originais recebidas em cada página requisitada. |

**Erros para tratar:**

- `Seleção de origem inválida`: Retornado quando nenhum destino (vídeo, canal ou todas as conversas do canal) é preenchido ou quando mais de um deles é informado ao mesmo tempo.
- `Limites numéricos negativos`: Acontece se o tamanho de página, o teto de páginas ou o limite máximo de comentários receber valor menor que zero.
- `Cursor de paginação repetido`: Se o YouTube repetir um cursor já visitado, a leitura para imediatamente e devolve os comentários já coletados junto com esse erro.
- `Formato de resposta inesperado`: Sinalizado quando a plataforma responde com sucesso, mas a estrutura dos comentários não pode ser interpretada.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, err := client.ListComments(ctx, youtube.ListCommentsInput{
	VideoID:     "dQw4w9WgXcQ",
	Order:       "time",
	PageSize:    50,
	MaxPages:    2,
	MaxComments: 80,
})
if err != nil {
	return err
}
fmt.Println(len(res.Comments), res.PagesFetched)
```

### Client.ListI18nLanguages

Lista os idiomas suportados pelo YouTube para exibição de textos e metadados localizados.

**Quando usar:** Boa pedida para preencher seletores de idioma na sua interface ou validar códigos de idioma aceitos antes de consultar dados localizados.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListI18nLanguages(ctx context.Context, in ListI18nLanguagesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Hl` | `string` | Não | Idioma no qual os nomes dos idiomas retornados serão exibidos. |
| `in.Part` | `string` | Não | Propriedades do recurso de idioma solicitadas na resposta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o JSON com os idiomas disponíveis, os metadados da resposta HTTP e um erro em caso de falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Falha ao listar idiomas`: Acontece quando o código de localização enviado é inválido ou ocorre indisponibilidade na API do YouTube.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.ListI18nLanguages(ctx, youtube.ListI18nLanguagesParams{
	Part: "snippet",
	Hl:   "pt_BR",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListI18nRegions

Lista os países e regiões reconhecidos pelo YouTube.

**Quando usar:** Ajuda a descobrir os códigos regionais válidos para filtrar vídeos em alta ou adaptar catálogos por país.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListI18nRegions(ctx context.Context, in ListI18nRegionsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Hl` | `string` | Não | Código de idioma usado para traduzir os nomes das regiões na resposta, como pt_BR ou en_US. |
| `in.Part` | `string` | Não | Propriedades do recurso de região devolvidas pela API. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve os dados das regiões suportadas em JSON, a resposta HTTP da chamada e um erro se algo der errado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Falha ao listar regiões`: Surge quando há erro de autenticação, cota excedida ou código de idioma de exibição não reconhecido.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.ListI18nRegions(ctx, youtube.ListI18nRegionsParams{
	Part: "snippet",
	Hl:   "pt_BR",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListJobReports

Lista os relatórios gerados por uma tarefa de exportação de métricas do YouTube.

**Quando usar:** Permite localizar arquivos de relatório recém-gerados em uma janela de datas específica para baixar métricas históricas do canal.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListJobReports(ctx context.Context, in ListJobReportsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.JobID` | `string` | Sim | Identificador da tarefa de relatório cujos arquivos gerados serão listados. |
| `in.PageSize` | `*int64` | Não | Quantidade de relatórios solicitada para esta página. |
| `in.PageToken` | `string` | Não | Cursor vindo da resposta anterior para buscar a página seguinte. |
| `in.CreatedAfter` | `string` | Não | Data e hora UTC no formato RFC 3339 para trazer apenas relatórios gerados após esse instante. |
| `in.StartTimeBefore` | `string` | Não | Instante UTC em RFC 3339 que exige que o período coberto comece antes desse horário. |
| `in.StartTimeAtOrAfter` | `string` | Não | Instante UTC em RFC 3339 que define o início mínimo do período coberto pelo relatório. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Identificador do proprietário de conteúdo em nome de quem a consulta roda. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado em JSON com os relatórios disponíveis para a tarefa, os dados da resposta HTTP e um erro caso a requisição falhe.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Tarefa de relatório ausente`: A chamada é bloqueada localmente quando o identificador da tarefa de relatório está vazio.
- `Relatórios inacessíveis`: Ocorre quando a tarefa não existe, pertence a outro proprietário de conteúdo ou as datas de filtro estão fora do padrão UTC.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
pageSize := int64(10)
res, _, err := client.ListJobReports(ctx, youtube.ListJobReportsParams{
	JobID:              "job-exemplo-01",
	PageSize:           &pageSize,
	StartTimeAtOrAfter: "2026-01-01T00:00:00Z",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListLiveBroadcasts

Lista as transmissões ao vivo associadas ao canal autenticado ou a identificadores específicos.

**Quando usar:** Essencial para acompanhar transmissões agendadas, verificar qual transmissão está no ar agora ou buscar o identificador do bate-papo ao vivo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListLiveBroadcasts(ctx context.Context, in ListLiveBroadcastsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Não | Identificadores de transmissões ao vivo separados por vírgula. |
| `in.Mine` | `*bool` | Não | Quando verdadeiro, lista apenas as transmissões ao vivo pertencentes à conta conectada. |
| `in.Part` | `string` | Sim | Partes do recurso de transmissão ao vivo incluídas no retorno, separadas por vírgula. |
| `in.PageToken` | `string` | Não | Cursor obtido em uma resposta anterior para avançar ou retroceder na lista. |
| `in.MaxResults` | `*int64` | Não | Número máximo de transmissões retornadas por página, de 0 a 50. |
| `in.BroadcastType` | `string` | Não | Filtra pelo tipo de transmissão ao vivo. |
| `in.BroadcastStatus` | `string` | Não | Filtra as transmissões ao vivo pelo estágio do ciclo de vida. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Proprietário de conteúdo no CMS pelo qual o parceiro autorizado atua. |
| `in.OnBehalfOfContentOwnerChannel` | `string` | Não | Canal vinculado ao proprietário de conteúdo dono das transmissões. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Traz os detalhes das transmissões ao vivo em JSON, a resposta HTTP da plataforma e um erro em caso de problema.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Campos da transmissão não informados`: Falha na validação inicial se as partes do recurso a incluir na resposta estiverem em branco.
- `Erro nas transmissões ao vivo`: Retornado quando o canal não tem transmissão ao vivo liberada ou os filtros de estado e proprietário são incompatíveis.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
limit := int64(10)
res, _, err := client.ListLiveBroadcasts(ctx, youtube.ListLiveBroadcastsParams{
	Part:            "snippet,status",
	BroadcastStatus: "upcoming",
	MaxResults:      &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListLiveChatMessages

Lê as mensagens enviadas no bate-papo de uma transmissão ao vivo.

**Quando usar:** Serve para acompanhar perguntas do público em tempo real, registrar Super Chats ou alimentar painéis de moderação durante a transmissão.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListLiveChatMessages(ctx context.Context, in ListLiveChatMessagesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Hl` | `string` | Não | Código de idioma usado para formatar valores de moeda em mensagens de Super Chat. |
| `in.Part` | `string` | Não | Partes do recurso de mensagem do chat ao vivo devolvidas, separadas por vírgula. |
| `in.PageToken` | `string` | Não | Cursor que identifica a página de mensagens a buscar. |
| `in.LiveChatID` | `string` | Sim | Identificador do chat ao vivo do qual as mensagens serão lidas. |
| `in.MaxResults` | `*int64` | Não | Limite de mensagens retornadas nesta consulta. |
| `in.ProfileImageSize` | `*int64` | Não | Tamanho em pixels da foto de perfil dos participantes retornada na resposta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a página de mensagens do bate-papo com metadados de continuação, a resposta HTTP da chamada e um erro se a leitura falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Bate-papo ao vivo não informado`: Ocorre antes do envio quando o identificador do bate-papo da transmissão fica vazio.
- `Bate-papo encerrado ou inválido`: Acontece quando a transmissão já terminou, o bate-papo foi desativado ou o identificador não corresponde a uma sala ativa.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
limit := int64(100)
res, _, err := client.ListLiveChatMessages(ctx, youtube.ListLiveChatMessagesParams{
	LiveChatID: "Cg0KC2V4YW1wbGVDaGF0",
	Part:       "snippet,authorDetails",
	Hl:         "pt-BR",
	MaxResults: &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListLiveChatModerators

Lista os moderadores autorizados no bate-papo de uma transmissão ao vivo.

**Quando usar:** Indicado para conferir quem já tem poderes de moderação antes de adicionar ou remover moderadores no chat da transmissão.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListLiveChatModerators(ctx context.Context, in ListLiveChatModeratorsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Part` | `string` | Sim | Partes do recurso solicitadas na resposta: id, snippet ou ambas separadas por vírgula. |
| `in.PageToken` | `string` | Não | Cursor de página seguinte ou anterior devolvido em uma consulta prévia. |
| `in.LiveChatID` | `string` | Sim | Identificador do chat ao vivo obtido nos dados da transmissão. |
| `in.MaxResults` | `*int64` | Não | Quantidade máxima de moderadores por página, de 0 a 50. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o JSON com os moderadores da sala, os detalhes da resposta HTTP e um erro quando a operação não completa.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Dados obrigatórios ausentes`: Falha localmente se as partes da resposta ou o identificador do bate-papo ao vivo não forem preenchidos.
- `Acesso negado à moderação`: A API do YouTube recusa a consulta quando a conta conectada não é dona da transmissão.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
limit := int64(25)
res, _, err := client.ListLiveChatModerators(ctx, youtube.ListLiveChatModeratorsParams{
	LiveChatID: "Cg0KC2V4YW1wbGVDaGF0",
	Part:       "snippet",
	MaxResults: &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListLiveStreams

Lista os fluxos de vídeo configurados para receber sinal de transmissões ao vivo.

**Quando usar:** Use para conferir a integridade do sinal enviado pelo codificador ou localizar fluxos reutilizáveis do canal. A resposta pode conter chaves de transmissão e endereços de envio; trate esses valores como segredos e nunca grave o retorno bruto em arquivos de registro.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListLiveStreams(ctx context.Context, in ListLiveStreamsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Não | Identificadores dos fluxos ao vivo separados por vírgula. |
| `in.Mine` | `*bool` | Não | Quando verdadeiro, lista os fluxos de transmissão pertencentes à conta autenticada. |
| `in.Part` | `string` | Sim | Blocos de propriedades do fluxo ao vivo incluídos na resposta, separados por vírgula. |
| `in.PageToken` | `string` | Não | Token que aponta para a página desejada da listagem. |
| `in.MaxResults` | `*int64` | Não | Limite de fluxos ao vivo devolvidos por página, entre 0 e 50. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Proprietário de conteúdo do CMS representado por um parceiro do YouTube. |
| `in.OnBehalfOfContentOwnerChannel` | `string` | Não | Canal vinculado ao proprietário de conteúdo cujos fluxos serão consultados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado em JSON com os fluxos de transmissão encontrados, o envelope HTTP da plataforma e um erro caso a consulta falhe.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Partes do fluxo ausentes`: Interrompe a execução localmente quando os blocos de informação do fluxo não são indicados.
- `Erro ao consultar fluxos de transmissão`: Retornado quando a conta não possui permissão para transmissões ao vivo ou os identificadores solicitados não existem.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
mine := true
limit := int64(10)
res, _, err := client.ListLiveStreams(ctx, youtube.ListLiveStreamsParams{
	Part:       "snippet,status",
	Mine:       &mine,
	MaxResults: &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListMembershipLevels

Lista os níveis de assinatura oferecidos no Clube dos Canais da conta autenticada.

**Quando usar:** Útil para mapear os nomes e identificadores de cada faixa de apoio antes de filtrar membros por nível de acesso.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListMembershipLevels(ctx context.Context, in ListMembershipLevelsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Part` | `string` | Sim | Partes do nível de assinatura incluídas no retorno: id, snippet ou ambas separadas por vírgula. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Traz o resultado em JSON com os níveis de assinatura do canal, a resposta HTTP associada e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Campos do nível não especificados`: A validação local exige que as partes desejadas da resposta sejam informadas.
- `Clube dos Canais indisponível`: Acontece quando o canal não participa do programa de membros ou falta escopo de autorização na conta conectada.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.ListMembershipLevels(ctx, youtube.ListMembershipLevelsParams{
	Part: "id,snippet",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListMostPopularVideos

Consulta os vídeos mais populares do YouTube, com filtro opcional por país e categoria.

**Quando usar:** Ajuda a acompanhar tendências de conteúdo em um mercado específico ou pesquisar formatos em alta dentro de uma categoria de vídeo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListMostPopularVideos(ctx context.Context, in ListMostPopularVideosParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Part` | `string` | Não | Partes do recurso de vídeo incluídas na resposta, separadas por vírgula. |
| `in.Chart` | `string` | Não | Ranking consultado, como a lista de vídeos em alta. |
| `in.PageToken` | `string` | Não | Cursor da próxima página retornado na chamada anterior. |
| `in.MaxResults` | `*int64` | Não | Quantidade máxima de vídeos populares devolvidos por página. |
| `in.RegionCode` | `string` | Não | Código de país ISO 3166-1 alpha-2 (como BR ou US) para selecionar o ranking regional. |
| `in.VideoCategoryID` | `string` | Não | Identificador da categoria de vídeo para restringir o ranking a um tema específico. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a página de vídeos em alta em JSON, a resposta HTTP da chamada e um erro se a busca falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Filtro regional ou de categoria inválido`: O YouTube recusa a consulta quando o código de país ou a categoria informada não existe para o gráfico selecionado.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
limit := int64(15)
res, _, err := client.ListMostPopularVideos(ctx, youtube.ListMostPopularVideosParams{
	Part:       "snippet,statistics",
	Chart:      "mostPopular",
	RegionCode: "BR",
	MaxResults: &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListPlaylistImages

Lista as imagens de capa vinculadas a uma lista de reprodução do YouTube.

**Quando usar:** Serve para verificar quais imagens personalizadas já estão associadas a uma playlist antes de substituir ou remover uma capa.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPlaylistImages(ctx context.Context, in ListPlaylistImagesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Não | Identificadores de imagens de playlist separados por vírgula. |
| `in.Part` | `string` | Não | Propriedades da imagem de playlist solicitadas na resposta, separadas por vírgula. |
| `in.Parent` | `string` | Não | Identificador da playlist cujas imagens serão listadas. |
| `in.PageToken` | `string` | Não | Cursor de paginação obtido na resposta anterior. |
| `in.MaxResults` | `*int64` | Não | Limite máximo de imagens devolvidas na página. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Identificador do proprietário de conteúdo para parceiros do YouTube que gerenciam imagens de playlists. |
| `in.OnBehalfOfContentOwnerChannel` | `string` | Não | Canal vinculado ao proprietário de conteúdo para chamadas de parceiros. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna os metadados das imagens de playlist em JSON, a resposta HTTP da plataforma e um erro caso a requisição falhe.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Playlist não encontrada ou sem acesso`: Ocorre quando o identificador da playlist é inválido ou a conta conectada não tem permissão para consultar suas capas.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
limit := int64(10)
res, _, err := client.ListPlaylistImages(ctx, youtube.ListPlaylistImagesParams{
	Parent:     "PLexemplo1234567890",
	Part:       "snippet",
	MaxResults: &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListPlaylistItems

Lista os vídeos contidos em uma lista de reprodução do YouTube.

**Quando usar:** Funciona para ler a ordem dos vídeos de uma série, conferir se um vídeo específico já foi incluído na playlist ou exportar o roteiro de reprodução.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPlaylistItems(ctx context.Context, in ListPlaylistItemsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Part` | `string` | Não | Partes do item de playlist incluídas no retorno, separadas por vírgula. |
| `in.Fields` | `string` | Não | Seletor que restringe quais campos exatos entram em uma resposta parcial. |
| `in.VideoID` | `string` | Não | Filtra a listagem para retornar apenas entradas correspondentes a este vídeo. |
| `in.PageToken` | `string` | Não | Cursor da página de itens a carregar. |
| `in.MaxResults` | `*int64` | Não | Número máximo de itens de playlist retornados por página. |
| `in.PlaylistID` | `string` | Sim | Identificador único da playlist a consultar. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Identificador do proprietário de conteúdo voltado a parceiros do YouTube. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o JSON com os itens da playlist na página solicitada, a resposta HTTP da chamada e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Playlist não informada`: Disparado localmente quando o identificador da playlist fica vazio.
- `Playlist inacessível`: Surge quando a playlist foi apagada, é privada sem autorização ou o seletor parcial de campos está malformado.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
limit := int64(25)
res, _, err := client.ListPlaylistItems(ctx, youtube.ListPlaylistItemsParams{
	PlaylistID: "PLexemplo1234567890",
	Part:       "snippet,contentDetails",
	MaxResults: &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListPosts

Lista publicações da aba Comunidade de um canal ou busca postagens por identificador.

**Quando usar:** Indicado para acompanhar avisos, enquetes e postagens agendadas ou publicadas na aba Comunidade; exige um projeto do Google Cloud aprovado para o programa piloto de publicações.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPosts(ctx context.Context, in ListPostsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Part` | `string` | Sim | Partes obrigatórias da postagem separadas por vírgula: attachments, id, snippet, statistics ou status. |
| `in.PostID` | `string` | Não | Identificadores de postagens separados por vírgula ou em lista. |
| `in.ChannelID` | `string` | Não | Canal cujas postagens serão listadas; informe este campo ou os identificadores de postagem, nunca os dois juntos. |
| `in.PageToken` | `string` | Não | Cursor da página seguinte obtido na resposta anterior; vale apenas quando filtrado por canal. |
| `in.MaxResults` | `*int64` | Não | Tamanho da página ao listar por canal, de 1 a 50 (padrão de 20 no provedor). |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o pacote JSON com as publicações encontradas, os metadados HTTP da execução e um erro em caso de falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Blocos da publicação obrigatórios`: Falha localmente se as partes da publicação a retornar não forem especificadas.
- `Recurso piloto não liberado`: A API do YouTube bloqueia a chamada quando o projeto do Google Cloud não possui aprovação para ações de publicações ou quando canal e identificador de post são combinados incorretamente.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
limit := int64(20)
res, _, err := client.ListPosts(ctx, youtube.ListPostsParams{
	Part:       "id,snippet,status",
	ChannelID:  "UC_x5XG1OV2P6uZZ5FSM9Ttw",
	MaxResults: &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListRatedVideos

Lista os vídeos que a conta autenticada avaliou com gostei ou não gostei.

**Quando usar:** Permite recuperar a lista pessoal de vídeos curtidos para curadoria, backup de referências ou auditoria de avaliações feitas pela conta.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListRatedVideos(ctx context.Context, in ListRatedVideosParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Part` | `string` | Sim | Partes do recurso de vídeo incluídas no retorno, separadas por vírgula. |
| `in.Rating` | `string` | Sim | Tipo de avaliação filtrada na conta conectada: like ou dislike. |
| `in.MaxWidth` | `*int64` | Não | Largura máxima em pixels, entre 72 e 8192, para o player incorporado retornado na parte player. |
| `in.MaxHeight` | `*int64` | Não | Altura máxima em pixels, entre 72 e 8192, para o player incorporado retornado na parte player. |
| `in.PageToken` | `string` | Não | Cursor de página seguinte ou anterior para navegar nos vídeos avaliados. |
| `in.MaxResults` | `*int64` | Não | Quantidade máxima de vídeos devolvidos, entre 1 e 50. |
| `in.ContentOwnerID` | `string` | Não | Identificador do proprietário de conteúdo em nome de quem o parceiro faz a consulta. |
| `in.LocalizationLanguage` | `string` | Não | Código de idioma enviado ao YouTube para localizar textos dos metadados dos vídeos. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna os vídeos avaliados em JSON, a resposta HTTP da ponte e um erro quando a operação não completa.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Parâmetros obrigatórios ausentes`: A validação local falha se as partes da resposta ou o tipo de avaliação (gostei ou não gostei) estiverem vazios.
- `Avaliação inválida ou sem permissão`: Ocorre quando o valor de avaliação não é aceito pelo YouTube ou a conta não autorizou leitura do histórico de avaliações.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
limit := int64(20)
res, _, err := client.ListRatedVideos(ctx, youtube.ListRatedVideosParams{
	Part:                 "snippet,contentDetails",
	Rating:               "like",
	LocalizationLanguage: "pt-BR",
	MaxResults:           &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListReportTypes

Lista os tipos de relatório disponíveis para agendamento na API de relatórios do YouTube.

**Quando usar:** É o primeiro passo antes de criar uma nova tarefa de relatório, mostrando exatamente quais conjuntos de dados podem ser exportados para o canal.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListReportTypes(ctx context.Context, in ListReportTypesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.PageSize` | `*int64` | Não | Quantidade de tipos de relatório pedida nesta página. |
| `in.PageToken` | `string` | Não | Cursor de continuação vindo da resposta anterior. |
| `in.IncludeSystemManaged` | `*bool` | Não | Quando verdadeiro, inclui também tipos de relatório gerenciados automaticamente para proprietários de conteúdo elegíveis. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Identificador do proprietário de conteúdo representado na chamada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Traz o catálogo de tipos de relatório em JSON, a resposta HTTP da chamada e um erro se houver falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Permissão de relatórios ausente`: Retornado quando a conta conectada não possui autorização para consultar relatórios analíticos do YouTube.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
pageSize := int64(20)
includeSystem := false
res, _, err := client.ListReportTypes(ctx, youtube.ListReportTypesParams{
	PageSize:             &pageSize,
	IncludeSystemManaged: &includeSystem,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListReportingJobs

Lista as tarefas de geração periódica de relatórios cadastradas na conta.

**Quando usar:** Ajuda a conferir quais exportações automáticas já estão ativas para evitar criar tarefas duplicadas ou localizar o identificador necessário para baixar relatórios.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListReportingJobs(ctx context.Context, in ListReportingJobsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.PageSize` | `*int64` | Não | Número de tarefas de relatório solicitadas por página. |
| `in.PageToken` | `string` | Não | Token retornado anteriormente para avançar para a página seguinte. |
| `in.IncludeSystemManaged` | `*bool` | Não | Quando verdadeiro, inclui tarefas gerenciadas pelo próprio YouTube que não podem ser editadas nem excluídas. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Identificador externo do proprietário de conteúdo para a consulta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a lista de tarefas de relatório em JSON, o envelope HTTP da resposta e eventual erro de execução.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Erro ao consultar tarefas de relatório`: Acontece quando falta autorização de relatórios na conta conectada ou o proprietário de conteúdo informado não está acessível.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
pageSize := int64(20)
res, _, err := client.ListReportingJobs(ctx, youtube.ListReportingJobsParams{
	PageSize: &pageSize,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListSuperChatEvents

Lista os envios pagos de mensagens destacadas pagas recebidos pelo canal durante transmissões ao vivo.

**Quando usar:** Indicado para conciliar apoios financeiros recebidos em transmissões, exibir agradecimentos após o encerramento ou acompanhar valores na moeda formatada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListSuperChatEvents(ctx context.Context, in ListSuperChatEventsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Hl` | `string` | Não | Código de idioma usado para formatar a string exibida do valor conforme a convenção local. |
| `in.Part` | `string` | Não | Partes do evento de Super Chat incluídas na resposta, separadas por vírgula. |
| `in.PageToken` | `string` | Não | Cursor de paginação para buscar o próximo lote de eventos. |
| `in.MaxResults` | `*int64` | Não | Limite de eventos de Super Chat devolvidos por página. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o JSON com os eventos de Super Chat encontrados, a resposta HTTP da plataforma e um erro em caso de falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Super Chat indisponível`: Ocorre quando o canal não tem monetização de Super Chat habilitada ou a conta não concedeu permissão de leitura financeira.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
limit := int64(25)
res, _, err := client.ListSuperChatEvents(ctx, youtube.ListSuperChatEventsParams{
	Part:       "snippet",
	Hl:         "pt-BR",
	MaxResults: &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListThirdPartyLinks

Lista os vínculos externos associados ao canal no YouTube, como integrações de parceiros e contas conectadas.

**Quando usar:** Ideal para auditar integrações ativas do canal, conferir o estado de um vínculo específico ou validar tokens de associação antes de remover ou atualizar uma ligação externa.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListThirdPartyLinks(ctx context.Context, in ListThirdPartyLinksParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Part` | `string` | Sim | Partes retornadas separadas por vírgula: linkingToken, status e snippet. |
| `in.Type` | `string` | Não | Tipo de vínculo externo usado como filtro na listagem. |
| `in.LinkingToken` | `string` | Não | Token de vinculação usado para filtrar um vínculo específico. |
| `in.ExternalChannelID` | `string` | Não | Identificador do canal utilizado em acessos delegados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado da execução com o identificador de log e os dados em JSON dos vínculos encontrados, junto com a resposta do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Seções obrigatórias ausentes`: Falha imediata antes da chamada quando o campo de seções desejadas da resposta vem vazio.
- `Erro da API do YouTube`: Ocorre se o canal não tiver permissão para consultar vínculos externos ou se os filtros informados forem rejeitados pelo YouTube.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.ListThirdPartyLinks(ctx, youtube.ListThirdPartyLinksParams{
	Part: "snippet,status",
	Type: "channelToStoreLink",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListUserPlaylists

Lista as listas de reprodução criadas pelo canal autenticado, com suporte a paginação e limite de itens por página.

**Quando usar:** Útil para montar catálogos de séries do canal, descobrir identificadores de playlists antes de adicionar vídeos ou acompanhar a organização de cursos no YouTube Studio.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListUserPlaylists(ctx context.Context, in ListUserPlaylistsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Part` | `string` | Não | Propriedades do recurso de playlist incluídas na resposta, separadas por vírgula. |
| `in.PageToken` | `string` | Não | Cursor usado para abrir uma página específica da lista de playlists. |
| `in.MaxResults` | `*int64` | Não | Quantidade máxima de playlists devolvidas na página. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o resultado da execução contendo o identificador de log e a lista de playlists em JSON, acompanhado da resposta do Composio e de um erro caso a leitura falhe.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Erro da API do YouTube`: Acontece quando a conta conectada perde autorização, excede a cota diária ou envia um marcador de página inválido.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
limit := int64(25)
res, _, err := client.ListUserPlaylists(ctx, youtube.ListUserPlaylistsParams{
	Part:       "snippet,contentDetails",
	MaxResults: &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListUserSubscriptions

Lista os canais nos quais a conta conectada está inscrita, retornando os registros em páginas.

**Quando usar:** Serve para acompanhar canais parceiros, verificar se uma inscrição já existe antes de criar outra ou sincronizar a lista de canais seguidos com um painel interno.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListUserSubscriptions(ctx context.Context, in ListUserSubscriptionsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Part` | `string` | Não | Partes do recurso de inscrição retornadas pela API, separadas por vírgula. |
| `in.PageToken` | `string` | Não | Token de página obtido em uma consulta anterior de inscrições. |
| `in.MaxResults` | `*int64` | Não | Limite de inscrições devolvidas por página. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Fornece o resultado da execução com o identificador de log e os dados das inscrições em JSON, além da resposta do Composio e de um erro em caso de falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Erro da API do YouTube`: Retornado quando a permissão de leitura de inscrições foi revogada ou o marcador de paginação expirou.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
limit := int64(20)
res, _, err := client.ListUserSubscriptions(ctx, youtube.ListUserSubscriptionsParams{
	Part:       "snippet,contentDetails",
	MaxResults: &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListVideoAbuseReportReasons

Consulta a tabela oficial de motivos de denúncia de abuso disponíveis no YouTube, localizada no idioma solicitado.

**Quando usar:** Necessário antes de registrar uma denúncia de vídeo, garantindo que os códigos de motivo principal e secundário correspondam exatamente às opções aceitas pelo YouTube.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListVideoAbuseReportReasons(ctx context.Context, in ListVideoAbuseReportReasonsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Hl` | `string` | Não | Código de idioma BCP-47 (como pt_BR ou en_US) para traduzir os rótulos dos motivos de denúncia. |
| `in.Part` | `string` | Não | Partes do recurso de motivo de denúncia incluídas na resposta, separadas por vírgula. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Traz o resultado da execução com o identificador de log e os motivos de denúncia em JSON, junto com a resposta do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Erro da API do YouTube`: Disparado quando o código de idioma não é reconhecido ou há falha de autenticação na conta conectada.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.ListVideoAbuseReportReasons(ctx, youtube.ListVideoAbuseReportReasonsParams{
	Part: "snippet",
	Hl:   "pt_BR",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListVideoCategories

Lista as categorias de vídeo disponíveis no YouTube para uma região ou para identificadores específicos.

**Quando usar:** Bom para descobrir o código numérico da categoria correta (como Educação ou Ciência e Tecnologia) antes de enviar ou editar um vídeo no canal.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListVideoCategories(ctx context.Context, in ListVideoCategoriesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Hl` | `string` | Não | Idioma aplicado aos nomes das categorias devolvidas, como pt_BR ou es_ES. |
| `in.ID` | `string` | Não | Identificadores de categorias de vídeo separados por vírgula. |
| `in.Part` | `string` | Não | Propriedades do recurso de categoria incluídas na resposta. |
| `in.RegionCode` | `string` | Não | Código de país ISO 3166-1 alpha-2 (como BR ou US) para listar categorias disponíveis naquela região. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da execução com o identificador de log e as categorias em JSON, acompanhado da resposta do Composio e de um erro se houver falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Erro da API do YouTube`: Ocorre se o código de país ou os identificadores de categoria informados forem inválidos para o YouTube.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.ListVideoCategories(ctx, youtube.ListVideoCategoriesParams{
	Part:       "snippet",
	RegionCode: "BR",
	Hl:         "pt_BR",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.LoadCaptions

Baixa o conteúdo de uma faixa de legenda já publicada em um vídeo do YouTube, no formato de texto escolhido.

**Quando usar:** Indicado para extrair transcrições revisadas do YouTube Studio, gerar artigos a partir de aulas gravadas ou fazer cópia de segurança das legendas do canal.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) LoadCaptions(ctx context.Context, in LoadCaptionsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Identificador único da faixa de legenda atribuído pelo YouTube. |
| `in.Tfmt` | `string` | Não | Formato de arquivo desejado para exportar a legenda, como srt ou vtt. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado da execução com o identificador de log e o arquivo de legenda na carga JSON, além da resposta do Composio e de um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Identificador da legenda ausente`: Retornado localmente quando o identificador da faixa de legenda não é preenchido.
- `Erro da API do YouTube`: Surge se a faixa não existir, pertencer a outro canal sem permissão ou usar um formato de exportação incompatível.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.LoadCaptions(ctx, youtube.LoadCaptionsParams{
	ID:   "AUieDaZ1234567890abcdef",
	Tfmt: "srt",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.MarkCommentAsSpam

Marca um ou mais comentários como spam no YouTube. Método mantido por compatibilidade e marcado como obsoleto em favor da moderação de comentários.

**Quando usar:** Apenas para manter fluxos legados que ainda separam a marcação de spam da moderação geral. Em integrações novas, prefira alterar o estado de moderação do comentário.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) MarkCommentAsSpam(ctx context.Context, in MarkCommentAsSpamParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Identificadores dos comentários a marcar como spam, separados por vírgula. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da execução com o identificador de log e a confirmação em JSON, a resposta do Composio e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Identificador do comentário ausente`: Rejeita a chamada localmente quando nenhum identificador de comentário é informado.
- `Resposta de gravação ilegível`: Como a marcação de spam não é repetida automaticamente nem desfeita por conta própria, confira no YouTube Studio se os comentários já foram sinalizados antes de tentar de novo.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.MarkCommentAsSpam(ctx, youtube.MarkCommentAsSpamParams{
	ID: "UgzExampleComment01,UgzExampleComment02",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.MultipartUploadVideo

Envia um novo vídeo para o canal junto com título, descrição, categoria, tags e visibilidade em uma única requisição.

**Quando usar:** Adequado para publicar vídeos curtos ou automações de envio direto em que os metadados e a referência do arquivo já estão prontos para ir ao YouTube Studio.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) MultipartUploadVideo(ctx context.Context, in MultipartUploadVideoParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Tags` | `[]string` | Não | Palavras-chave associadas ao vídeo para facilitar a descoberta nas buscas. |
| `in.Title` | `string` | Sim | Título principal exibido para o vídeo no YouTube. |
| `in.VideoFile` | `json.RawMessage` | Sim | Arquivo de vídeo enviado no upload. |
| `in.CategoryID` | `string` | Sim | Identificador numérico da categoria do vídeo no YouTube, como 22 para Pessoas e blogs. |
| `in.Description` | `string` | Sim | Texto descritivo exibido abaixo do vídeo no canal. |
| `in.PrivacyStatus` | `string` | Sim | Visibilidade inicial do vídeo: public (público), private (privado) ou unlisted (não listado). |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o resultado da execução contendo o identificador de log e os dados do vídeo criado em JSON, a resposta do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Campos obrigatórios ausentes`: Falha antes do envio se faltarem título, arquivo de vídeo, categoria, descrição ou estado de privacidade.
- `Resposta de envio incerta`: O envio não tenta de novo sozinho; se a resposta voltar ilegível, verifique na lista de vídeos do canal se o arquivo já foi publicado para evitar duplicidade.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.MultipartUploadVideo(ctx, youtube.MultipartUploadVideoParams{
	Title:         "Como organizar playlists no YouTube Studio",
	Description:   "Guia rápido para estruturar séries de aulas no canal.",
	CategoryID:    "27",
	PrivacyStatus: "unlisted",
	Tags:          []string{"youtube studio", "playlists"},
	VideoFile:     json.RawMessage(`{"name":"aula-01.mp4","mimetype":"video/mp4","s3key":"uploads/aula-01.mp4"}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.QueryAnalytics

Consulta relatórios de desempenho do relatórios de desempenho do YouTube por período, métricas, dimensões e filtros.

**Quando usar:** Para acompanhar visualizações, tempo de exibição, curtidas ou retenção do canal por dia, país ou vídeo específico dentro de relatórios gerenciais.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) QueryAnalytics(ctx context.Context, in QueryAnalyticsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.IDs` | `string` | Sim | Escopo do relatório indicando canal ou proprietário de conteúdo, como channel==MINE ou contentOwner==NOME. |
| `in.Sort` | `string` | Não | Dimensões ou métricas separadas por vírgula que definem a ordenação das linhas. |
| `in.EndDate` | `string` | Sim | Data final do período consultado no formato AAAA-MM-DD. |
| `in.Filters` | `string` | Não | Condições de filtro separadas por ponto e vírgula, como video==VIDEO_ID;country==BR. |
| `in.Metrics` | `string` | Sim | Métricas do YouTube Analytics separadas por vírgula, como views ou likes,dislikes. |
| `in.StartDate` | `string` | Sim | Data inicial do período consultado no formato AAAA-MM-DD. |
| `in.Dimensions` | `string` | Não | Dimensões separadas por vírgula que agrupam as linhas do relatório, como day ou ageGroup,gender. |
| `in.MaxResults` | `*int64` | Não | Limite máximo de linhas devolvidas no relatório. |
| `in.StartIndex` | `*int64` | Não | Posição inicial baseada em 1 da primeira linha devolvida na página. |
| `in.IncludeHistoricalChannelData` | `*bool` | Não | Nos relatórios de proprietário de conteúdo, inclui visualizações e tempo de exibição anteriores à vinculação dos canais. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Traz o resultado da execução com o identificador de log e a tabela de métricas em JSON, além da resposta do Composio e de um erro caso a consulta falhe.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Parâmetros obrigatórios do relatório ausentes`: Validação local exige o identificador do canal ou proprietário, data inicial, data final e pelo menos uma métrica.
- `Erro da API do YouTube`: Acontece quando a combinação de dimensões, filtros ou ordenação não é suportada pelo YouTube Analytics.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
limit := int64(30)
res, _, err := client.QueryAnalytics(ctx, youtube.QueryAnalyticsParams{
	IDs:        "channel==MINE",
	StartDate:  "2026-11-01",
	EndDate:    "2026-11-30",
	Metrics:    "views,estimatedMinutesWatched,likes",
	Dimensions: "day",
	Sort:       "day",
	MaxResults: &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.RateVideo

Aplica ou remove uma avaliação de gostei ou não gostei em um vídeo do YouTube pela conta conectada.

**Quando usar:** Para registrar curtidas programáticas em vídeos de parceiros ou limpar uma avaliação anterior enviando a opção de remoção.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) RateVideo(ctx context.Context, in RateVideoParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Código do vídeo no YouTube que receberá ou perderá a avaliação, normalmente com 11 caracteres. |
| `in.Rating` | `string` | Sim | Nota aplicada ao vídeo, como like, dislike ou none para limpar a marcação. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado da execução com o identificador de log e a confirmação em JSON, a resposta do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Vídeo ou avaliação ausentes`: Exige tanto o identificador do vídeo quanto o tipo de avaliação antes de acionar o Composio.
- `Erro da API do YouTube`: Ocorre se o vídeo estiver indisponível, privado ou se o tipo de avaliação não for reconhecido.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.RateVideo(ctx, youtube.RateVideoParams{
	ID:     "dQw4w9WgXcQ",
	Rating: "like",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ReplyComment

Publica uma resposta direta a um comentário existente no YouTube e devolve o identificador do comentário criado.

**Quando usar:** Ideal para responder dúvidas de inscritos em vídeos do canal por meio de atendimento automatizado ou triagem de comunidade, sem precisar decodificar manualmente a resposta bruta.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ReplyComment(ctx context.Context, in ReplyCommentInput) (ReplyCommentResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ParentID` | `string` | Sim | Código do comentário principal que receberá a resposta (obrigatório). |
| `in.Text` | `string` | Sim | Mensagem da resposta, enviada exatamente como informada, sem remover espaços nas pontas (obrigatório). |

**Retorno:** `(ReplyCommentResult, error)`. Devolve um resumo estruturado contendo o identificador da resposta publicada, o comentário original, o texto enviado, o identificador de log e os dados brutos, além de um erro se falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CommentID` | `string` | Código gerado pelo YouTube para a nova resposta publicada. |
| `ParentID` | `string` | Código do comentário principal ao qual a resposta foi vinculada. |
| `Text` | `string` | Texto final retornado pelo YouTube, ou o texto enviado na entrada quando a API omite o campo. |
| `LogID` | `string` | Referência do registro de execução gerada pelo Composio. |
| `Raw` | `json.RawMessage` | JSON original devolvido pela ferramenta sem alterações. |

**Erros para tratar:**

- `Entrada inválida`: Rejeita a chamada se o identificador do comentário pai estiver vazio, contiver caracteres de controle ou se o texto da resposta estiver em branco.
- `Resposta inesperada ou incompleta`: Se o YouTube devolver um formato fora do esperado ou sem o identificador da resposta, verifique no vídeo se o comentário já apareceu antes de enviar novamente.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, err := client.ReplyComment(ctx, youtube.ReplyCommentInput{
	ParentID: "UgzExampleParentComment99",
	Text:     "Obrigado por assistir! O link do material complementar está na descrição.",
})
if err != nil {
	return err
}
fmt.Println(res.CommentID, res.LogID)
```

### Client.ReportVideoAbuse

Envia uma denúncia formal de conteúdo abusivo para um vídeo do YouTube, usando os códigos oficiais de motivo.

**Quando usar:** Aplicável em rotinas de moderação e proteção de marca quando um vídeo viola diretrizes e precisa ser reportado com justificativa estruturada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ReportVideoAbuse(ctx context.Context, in ReportVideoAbuseParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.VideoID` | `string` | Sim | Código do vídeo denunciado por conteúdo abusivo. |
| `in.Comments` | `string` | Não | Detalhes extras que quem denuncia deseja incluir na ocorrência. |
| `in.Language` | `string` | Não | Código do idioma falado por quem faz a denúncia, como pt, en ou es. |
| `in.ReasonID` | `string` | Sim | Código do motivo principal escolhido para a denúncia do vídeo. |
| `in.SecondaryReasonID` | `string` | Não | Código do motivo secundário que complementa a denúncia, quando aplicável. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado da execução com o identificador de log e os dados da resposta em JSON, junto com a resposta do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Vídeo ou motivo ausentes`: Bloqueia a requisição localmente se faltarem o identificador do vídeo denunciado ou o código do motivo principal.
- `Falha ao confirmar envio`: A denúncia não é repetida automaticamente; caso ocorra erro na leitura da resposta, evite reenviar sem conferir o registro da operação.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.ReportVideoAbuse(ctx, youtube.ReportVideoAbuseParams{
	VideoID:  "abc123XYZ89",
	ReasonID: "S",
	Language: "pt",
	Comments: "Uso indevido de marca e link enganoso na descrição.",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.Search

Pesquisa vídeos, canais e listas de reprodução no YouTube com filtros por termo, canal, período, duração, região e idioma.

**Quando usar:** Útil para monitorar menções a um tema, localizar vídeos recentes de um canal específico ou encontrar transmissões ao vivo em andamento.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) Search(ctx context.Context, in SearchParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Q` | `string` | Sim | Termo ou expressão pesquisada no YouTube. |
| `in.Part` | `string` | Não | Blocos de propriedades do recurso que devem vir preenchidos na resposta. |
| `in.Type` | `string` | Não | Tipos de recurso aceitos na busca (video, channel ou playlist), separados por vírgula. |
| `in.Order` | `string` | Não | Forma de ordenação dos resultados da pesquisa, como relevância, data ou visualizações. |
| `in.ChannelID` | `string` | Não | Restringe a busca aos itens publicados por este canal específico. |
| `in.EventType` | `string` | Não | Filtra transmissões ao vivo conforme o estágio, como ao vivo, agendada ou concluída. |
| `in.PageToken` | `string` | Não | Cursor de paginação obtido de uma resposta anterior para avançar ou voltar de página. |
| `in.MaxResults` | `*int64` | Não | Quantidade máxima de resultados devolvidos por página. |
| `in.RegionCode` | `string` | Não | Código do país para exibir apenas vídeos disponíveis naquela região. |
| `in.VideoDuration` | `string` | Não | Faixa de duração usada para filtrar vídeos curtos, médios ou longos. |
| `in.PublishedAfter` | `string` | Não | Retorna apenas itens criados nessa data e hora ou depois dela. |
| `in.PublishedBefore` | `string` | Não | Retorna apenas itens criados nessa data e hora ou antes dela. |
| `in.VideoCategoryID` | `string` | Não | Filtra os vídeos por uma categoria específica do YouTube. |
| `in.RelevanceLanguage` | `string` | Não | Idioma priorizado para destacar resultados mais relevantes. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o resultado da execução com o identificador de log e os itens encontrados em JSON, além da resposta do Composio e de um erro em caso de falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Termo de busca ausente`: Retorna erro imediato quando o termo de pesquisa não é informado.
- `Erro da API do YouTube`: Pode acontecer por cota esgotada ou combinação inválida de filtros como tipo de recurso e duração.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
limit := int64(10)
res, _, err := client.Search(ctx, youtube.SearchParams{
	Q:                 "automação de fluxo",
	Part:              "snippet",
	Type:              "video",
	Order:             "date",
	RegionCode:        "BR",
	RelevanceLanguage: "pt",
	MaxResults:        &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SetChannelWatermark

Define a imagem de marca d'água exibida nos vídeos do canal e configura o momento em que ela aparece.

**Quando usar:** Para aplicar o logotipo quadrado do canal em todos os vídeos no YouTube Studio, com controle de exibição durante o vídeo inteiro ou apenas no final.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SetChannelWatermark(ctx context.Context, in SetChannelWatermarkParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.File` | `json.RawMessage` | Sim | Imagem JPEG ou PNG quadrada (1:1), de 150x150 até 1920x1920 pixels e limite de 1 MiB. |
| `in.Timing` | `json.RawMessage` | Não | Momento e duração de exibição da marca d'água durante o vídeo. |
| `in.ChannelID` | `string` | Sim | Código do canal no YouTube que receberá a marca d'água. |
| `in.TargetChannelID` | `string` | Não | Canal aberto ao clicar na marca d'água; quando omitido, aponta para o próprio canal. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Proprietário de conteúdo do YouTube CMS em nome de quem a conta autorizada atua. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Fornece o resultado da execução com o identificador de log e a confirmação em JSON, a resposta do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Imagem ou canal ausentes`: Validação local impede a chamada quando o arquivo da imagem ou o identificador do canal não são enviados.
- `Erro da API do YouTube`: Ocorre se a imagem não for quadrada em JPEG ou PNG, ultrapassar 1 MiB ou se a conta não administrar o canal.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.SetChannelWatermark(ctx, youtube.SetChannelWatermarkParams{
	ChannelID: "UC1234567890abcdefghijkl",
	File:      json.RawMessage(`{"name":"marca-canal.png","mimetype":"image/png","s3key":"brand/marca-canal.png"}`),
	Timing:    json.RawMessage(`{"type":"offsetFromStart","offsetMs":15000,"durationMs":0}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SetCommentModerationStatus

Altera o estado de moderação de um ou mais comentários no canal, podendo aprovar, reter para análise, rejeitar ou banir o autor.

**Quando usar:** Para automatizar a fila de moderação do YouTube Studio, liberando comentários retidos ou ocultando mensagens indesejadas com opção de bloquear o remetente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SetCommentModerationStatus(ctx context.Context, in SetCommentModerationStatusParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Lista de códigos de comentários separados por vírgula que terão o estado atualizado. |
| `in.BanAuthor` | `*bool` | Não | Quando verdadeiro, adiciona o autor do comentário à lista de usuários bloqueados do canal. |
| `in.ModerationStatus` | `string` | Sim | Novo estado de moderação aplicado aos comentários informados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da execução com o identificador de log e a resposta em JSON, junto com a resposta do Composio e um erro caso ocorra falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Comentário ou estado ausentes`: Exige a lista de identificadores de comentários e o novo estado de moderação antes de executar.
- `Erro da API do YouTube`: Retornado quando o estado informado é inválido ou a conta não tem permissão de moderação sobre o vídeo.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
ban := false
res, _, err := client.SetCommentModerationStatus(ctx, youtube.SetCommentModerationStatusParams{
	ID:               "UgzExampleComment42",
	ModerationStatus: "published",
	BanAuthor:        &ban,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SetThumbnail

Atualiza a miniatura personalizada de um vídeo a partir de uma imagem pública em HTTPS e devolve os dados confirmados.

**Quando usar:** Prático para trocar capas de vídeos após a publicação ou rodar testes de miniatura no canal sem precisar lidar com a decodificação manual do retorno.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SetThumbnail(ctx context.Context, in SetThumbnailInput) (SetThumbnailResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.VideoID` | `string` | Sim | Código do vídeo no YouTube cuja miniatura será atualizada (obrigatório). |
| `in.ThumbnailURL` | `string` | Não | Endereço HTTPS público da imagem da miniatura em JPG, PNG ou GIF com menos de 2 MiB; HTTP só vale em hosts locais de teste. |

**Retorno:** `(SetThumbnailResult, error)`. Retorna um resumo com o identificador do vídeo, a URL enviada, o bloco de miniaturas devolvido pelo YouTube, o identificador de log e os dados brutos, além de um erro se falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `VideoID` | `string` | Código do vídeo que recebeu a nova miniatura. |
| `ThumbnailURL` | `string` | Endereço da imagem enviado para o YouTube. |
| `Thumbnails` | `json.RawMessage` | Objeto JSON com as variações de miniatura retornadas pelo YouTube, quando presente. |
| `LogID` | `string` | Referência do registro de execução no Composio. |
| `Raw` | `json.RawMessage` | Resposta JSON bruta entregue pela ferramenta. |

**Erros para tratar:**

- `Identificador ou URL de miniatura inválidos`: Falha localmente se o identificador do vídeo for inválido ou se a URL da imagem não usar HTTPS válido.
- `Erro da API do YouTube ou formato inesperado`: Ocorre se o canal não estiver verificado para miniaturas personalizadas, se a imagem exceder 2 MiB ou se a resposta vier fora do formato esperado.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, err := client.SetThumbnail(ctx, youtube.SetThumbnailInput{
	VideoID:      "dQw4w9WgXcQ",
	ThumbnailURL: "https://cdn.exemplo.com/miniaturas/aula-01.jpg",
})
if err != nil {
	return err
}
fmt.Println(res.VideoID, res.LogID)
```

### Client.StreamLiveChatMessages

Coleta lotes de mensagens do bate-papo de uma transmissão ao vivo durante uma janela de tempo configurável.

**Quando usar:** Útil para capturar perguntas da audiência durante uma transmissão ao vivo, alimentar telões de perguntas ou registrar interações do chat em tempo quase real.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) StreamLiveChatMessages(ctx context.Context, in StreamLiveChatMessagesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Hl` | `string` | Não | Idioma de localização retornado por i18nLanguages.list; o padrão do provedor é en-US. |
| `in.Part` | `string` | Sim | Seções obrigatórias do recurso de mensagem: id, snippet e authorDetails. |
| `in.PageToken` | `string` | Não | Cursor da leitura anterior usado para retomar o recebimento contínuo do chat. |
| `in.LiveChatID` | `string` | Sim | Código do chat ao vivo obtido na transmissão ou nos detalhes de streaming do vídeo. |
| `in.MaxBatches` | `*int64` | Não | Teto local de lotes mantidos por completo na coleta, incluindo lotes vazios. |
| `in.MaxResults` | `*int64` | Não | Tamanho do lote pedido ao provedor, de 200 a 2000 mensagens, com padrão de 500. |
| `in.MaxMessages` | `*int64` | Não | Limite local de mensagens acumuladas ao longo dos lotes recebidos. |
| `in.WindowSeconds` | `*float64` | Não | Tempo máximo local da janela de coleta, contando o estabelecimento da conexão. |
| `in.ProfileImageSize` | `*int64` | Não | Medida em pixels da foto quadrada de perfil dos participantes do chat. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o resultado da execução com o identificador de log e os lotes de mensagens do chat em JSON, além da resposta do Composio e de um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Seções ou chat ao vivo ausentes`: Requer as seções da resposta e o identificador do chat da transmissão ao vivo antes de iniciar a coleta.
- `Erro da API do YouTube`: Acontece quando a transmissão já foi encerrada, o chat está desativado ou o identificador informado não existe.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
maxBatches := int64(2)
maxMessages := int64(100)
window := 10.0
res, _, err := client.StreamLiveChatMessages(ctx, youtube.StreamLiveChatMessagesParams{
	LiveChatID:    "Cg0KC2FiYzEyM1hZWjg5KicKGFVDMTIzNDU2Nzg5MGFiY2RlZmdoaWprbBILYWJjMTIzWFlaODk",
	Part:          "id,snippet,authorDetails",
	Hl:            "pt-BR",
	MaxBatches:    &maxBatches,
	MaxMessages:   &maxMessages,
	WindowSeconds: &window,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SubscribeChannel

Inscreve a conta conectada em um canal do YouTube pelo identificador do canal.

**Quando usar:** Para automatizar o acompanhamento de canais parceiros ou da rede da própria organização a partir do identificador do canal.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SubscribeChannel(ctx context.Context, in SubscribeChannelParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ChannelID` | `string` | Sim | Código único do canal no YouTube a ser seguido, geralmente iniciado por UC. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Traz o resultado da execução com o identificador de log e o registro da nova inscrição em JSON, junto com a resposta do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Identificador do canal ausente`: Impede a chamada quando o identificador do canal alvo está vazio.
- `Erro da API do YouTube`: Retornado se a conta já estiver inscrita, se o canal não existir ou se a permissão de escrita de inscrições não foi concedida.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.SubscribeChannel(ctx, youtube.SubscribeChannelParams{
	ChannelID: "UC1234567890abcdefghijkl",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.TransitionLiveBroadcast

Avança o estado de uma transmissão ao vivo no YouTube, como iniciar o teste, colocar no ar ou encerrar o evento.

**Quando usar:** Essencial para orquestrar a entrada ao vivo e o encerramento de transmissões agendadas no YouTube Studio diretamente pelo sistema de produção.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) TransitionLiveBroadcast(ctx context.Context, in TransitionLiveBroadcastParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Código único da transmissão ao vivo que mudará de estágio. |
| `in.Part` | `string` | Sim | Seções do recurso liveBroadcast separadas por vírgula a incluir na resposta. |
| `in.BroadcastStatus` | `string` | Sim | Novo estágio desejado para a transmissão, como testing, live ou complete. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Proprietário de conteúdo do CMS em nome do qual o parceiro do YouTube executa a ação. |
| `in.OnBehalfOfContentOwnerChannel` | `string` | Não | Canal vinculado ao proprietário de conteúdo cuja transmissão será alterada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da execução com o identificador de log e o novo estado da transmissão em JSON, a resposta do Composio e um erro caso a transição falhe.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Dados da transmissão ausentes`: Validação local exige o identificador da transmissão, as seções de retorno e o estado de destino.
- `Transição irreversível ou bloqueada`: Mudanças de fase ao vivo não podem ser desfeitas e exigem que o sinal do codificador esteja ativo antes de ir ao ar; confira o painel do evento se a resposta falhar.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.TransitionLiveBroadcast(ctx, youtube.TransitionLiveBroadcastParams{
	ID:              "liveBroadcast001",
	Part:            "id,status",
	BroadcastStatus: "live",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.TransitionLiveChatMessage

Encerra uma mensagem de enquete ativa no bate-papo de uma transmissão ao vivo.

**Quando usar:** Usado para fechar votações do público durante uma transmissão ao vivo assim que o tempo de resposta termina e exibir o resultado final no chat.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) TransitionLiveChatMessage(ctx context.Context, in TransitionLiveChatMessageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Código da mensagem de enquete ativa no chat que será encerrada. |
| `in.Part` | `string` | Não | Partes retornadas na resposta, separadas por vírgula: id, snippet e authorDetails. |
| `in.Status` | `string` | Sim | Estado final desejado; apenas closed é aceito, e a enquete precisa estar aberta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado da execução com o identificador de log e o estado atualizado da enquete em JSON, acompanhado da resposta do Composio e de um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Identificador ou estado ausentes`: Falha localmente se o identificador da enquete ou o estado de encerramento não forem informados.
- `Erro da API do YouTube`: Ocorre se a enquete já tiver sido fechada, não existir ou se outro estado diferente de encerrada for enviado.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.TransitionLiveChatMessage(ctx, youtube.TransitionLiveChatMessageParams{
	ID:     "LCC.ExamplePollMessage01",
	Part:   "id,snippet",
	Status: "closed",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UnsetChannelWatermark

Remove a marca d'água configurada via API em um canal do YouTube.

**Quando usar:** Indicado quando o canal passa por troca de identidade visual e precisa limpar a marca d'água antiga antes de subir uma nova arte.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UnsetChannelWatermark(ctx context.Context, in UnsetChannelWatermarkParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ChannelID` | `string` | Sim | Código do canal cuja marca d'água definida pela API será removida. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Proprietário de conteúdo do CMS representado pelo usuário autenticado, exclusivo para parceiros. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Fornece o resultado da execução com o identificador de log e a confirmação da remoção em JSON, além da resposta do Composio e de um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Identificador do canal ausente`: Retorna erro local se o identificador do canal não for preenchido.
- `Erro da API do YouTube`: Surge quando a conta não possui permissão administrativa sobre o canal ou não há marca d'água configurada.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.UnsetChannelWatermark(ctx, youtube.UnsetChannelWatermarkParams{
	ChannelID: "UC1234567890abcdefghijkl",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UnsubscribeChannel

Cancela uma inscrição existente da conta conectada usando o identificador do registro de inscrição.

**Quando usar:** Para limpar inscrições antigas ou desativar o acompanhamento de um canal depois de obter o identificador da inscrição na listagem.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UnsubscribeChannel(ctx context.Context, in UnsubscribeChannelParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.SubscriptionID` | `string` | Sim | Código único da inscrição que será removida. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o resultado da execução com o identificador de log e a confirmação em JSON, a resposta do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Identificador da inscrição ausente`: Bloqueia a chamada localmente quando o identificador da inscrição está em branco.
- `Erro da API do YouTube`: Acontece se o registro de inscrição já tiver sido removido ou pertencer a outra conta.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.UnsubscribeChannel(ctx, youtube.UnsubscribeChannelParams{
	SubscriptionID: "sub_9876543210abcdef",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateAnalyticsGroup

Atualiza os metadados, como o título, de um grupo personalizado no relatórios de desempenho do YouTube.

**Quando usar:** Bom para renomear agrupamentos de vídeos ou playlists usados em relatórios comparativos do canal sem precisar recriar o grupo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateAnalyticsGroup(ctx context.Context, in UpdateAnalyticsGroupParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Código do grupo do YouTube Analytics que será atualizado. |
| `in.Snippet` | `json.RawMessage` | Sim | Objeto JSON com os metadados atualizados do grupo. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Proprietário de conteúdo do CMS em nome de quem a conta vinculada atua, apenas para parceiros. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado da execução com o identificador de log e o grupo atualizado em JSON, junto com a resposta do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Identificador ou metadados ausentes`: Exige o identificador do grupo e o bloco JSON de metadados antes de enviar a alteração.
- `Erro da API do YouTube`: Retornado se o grupo não for encontrado ou se os campos enviados nos metadados forem rejeitados.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.UpdateAnalyticsGroup(ctx, youtube.UpdateAnalyticsGroupParams{
	ID:      "grp_2026_lancamentos",
	Snippet: json.RawMessage(`{"title":"Lançamentos 2026"}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateCaption

Atualiza propriedades de uma faixa de legenda já existente em um vídeo, como o estado de rascunho.

**Quando usar:** Útil para tirar uma legenda do modo rascunho no YouTube Studio após revisão editorial ou ajustar atributos da faixa sem subir o arquivo do zero.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateCaption(ctx context.Context, in UpdateCaptionParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Código único atribuído pelo YouTube à faixa de legenda. |
| `in.Snippet` | `json.RawMessage` | Sim | Objeto JSON com as propriedades da legenda que serão modificadas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da execução com o identificador de log e os dados atualizados da legenda em JSON, além da resposta do Composio e de um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Identificador ou dados da legenda ausentes`: Falha localmente se o identificador da faixa de legenda ou o objeto JSON de propriedades estiver vazio.
- `Erro da API do YouTube`: Ocorre quando a faixa de legenda não pertence ao canal autenticado ou as propriedades enviadas são inválidas.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.UpdateCaption(ctx, youtube.UpdateCaptionParams{
	ID:      "AUieDaZ1234567890abcdef",
	Snippet: json.RawMessage(`{"isDraft":false}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateChannel

Atualiza configurações de identidade visual, traduções e promoção de um canal no YouTube.

**Quando usar:** Serve para padronizar descrição, palavras-chave de marca, traduções do canal ou campanhas promocionais diretamente a partir de uma base editorial.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateChannel(ctx context.Context, in UpdateChannelParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Código do canal que será atualizado. |
| `in.Part` | `string` | Não | Lista de seções do canal separadas por vírgula que serão alteradas. |
| `in.Localizations` | `json.RawMessage` | Não | Metadados traduzidos do canal organizados por código de idioma BCP-47, como es ou fr. |
| `in.BrandingSettings` | `json.RawMessage` | Não | Objeto JSON com as configurações de identidade visual do canal. |
| `in.InvideoPromotion` | `json.RawMessage` | Não | Objeto JSON com os dados da campanha promocional exibida nos vídeos do canal. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Proprietário de conteúdo do CMS usado em requisições autorizadas de parceiros. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Traz o resultado da execução com o identificador de log e os dados atualizados do canal em JSON, a resposta do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Identificador do canal ausente`: Impede o envio quando o identificador do canal não é fornecido.
- `Erro da API do YouTube`: Disparado se a conta não tiver permissão para editar o canal ou se a estrutura de marca e traduções for inválida.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.UpdateChannel(ctx, youtube.UpdateChannelParams{
	ID:               "UC1234567890abcdefghijkl",
	Part:             "brandingSettings",
	BrandingSettings: json.RawMessage(`{"channel":{"description":"Tutoriais práticos de automação e infraestrutura."}}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateChannelSection

Altera os dados de uma seção já existente na página inicial do canal.

**Quando usar:** Reorganizar prateleiras de vídeos, playlists em destaque ou canais recomendados na vitrine do canal sem precisar recriar a seção.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateChannelSection(ctx context.Context, in UpdateChannelSectionParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Código único atribuído pelo YouTube à seção do canal. |
| `in.Snippet` | `json.RawMessage` | Não | Objeto JSON com título, tipo e posição da seção do canal. |
| `in.ContentDetails` | `json.RawMessage` | Não | Objeto JSON com os vídeos ou playlists exibidos na seção do canal. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da execução com o identificador de registro e os dados da seção atualizada, a resposta HTTP do Composio e um erro quando a alteração falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Identificador ausente`: Ocorre quando o identificador da seção do canal não é informado.
- `Erro da API do YouTube`: Acontece quando o YouTube recusa a edição, por exemplo por falta de permissão no canal ou seção inexistente.
- `Resposta de escrita ilegível`: Indica queda na leitura da resposta depois do envio; confira no canal se a seção mudou antes de tentar de novo, pois o cliente não repete a chamada.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.UpdateChannelSection(ctx, youtube.UpdateChannelSectionParams{
	ID:      "UC1234567890section01",
	Snippet: json.RawMessage(`{"type":"singlePlaylist","style":"horizontalRow","title":"Aulas recentes","position":1}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateComment

Edita o texto de um comentário publicado em um vídeo ou canal.

**Quando usar:** Corrigir um erro de digitação, atualizar um link fixado na descrição da conversa ou ajustar uma resposta enviada pela conta autenticada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateComment(ctx context.Context, in UpdateCommentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Código único do comentário que será editado. |
| `in.TextOriginal` | `string` | Sim | Novo texto que substituirá o conteúdo atual do comentário. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Os dados devolvidos pelo YouTube sobre o comentário editado junto com o registro da chamada, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Campos obrigatórios vazios`: Retornado se faltar o identificador do comentário ou o novo texto.
- `Erro da API do YouTube`: Ocorre quando o comentário não pertence à conta conectada ou não existe mais.
- `Falha ao ler confirmação`: A gravação não é reenviada sozinha; verifique se o texto novo apareceu no vídeo antes de disparar outra requisição.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.UpdateComment(ctx, youtube.UpdateCommentParams{
	ID:           "Ugz9ExemploComentario01",
	TextOriginal: "Obrigado por assistir! O material de apoio está atualizado no link da descrição.",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateLiveBroadcast

Atualiza título, agenda, privacidade e opções de reprodução de uma transmissão ao vivo do canal.

**Quando usar:** Ajustar o horário de início, trocar a descrição, habilitar ou desabilitar gravação automática e DVR antes ou durante a preparação de uma live.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateLiveBroadcast(ctx context.Context, in UpdateLiveBroadcastParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Title` | `string` | Não | Novo título exibido para a transmissão ao vivo. |
| `in.EnableDvr` | `*bool` | Não | Permite que quem assiste pause ou volte o vídeo durante a transmissão ao vivo. |
| `in.CategoryID` | `string` | Não | Novo código de categoria de vídeo do YouTube para a transmissão. |
| `in.BroadcastID` | `string` | Sim | Código da transmissão ao vivo pertencente ao canal que será alterada. |
| `in.Description` | `string` | Não | Nova descrição da transmissão ao vivo, com limite de 5000 caracteres. |
| `in.EnableEmbed` | `*bool` | Não | Autoriza a reprodução da transmissão em players incorporados fora do YouTube. |
| `in.PrivacyStatus` | `string` | Não | Nova visibilidade da transmissão, como pública, não listada ou privada. |
| `in.EnableAutoStop` | `*bool` | Não | Define se a transmissão encerra sozinha quando o sinal vinculado fica inativo. |
| `in.EnableAutoStart` | `*bool` | Não | Define se a transmissão entra no ar automaticamente quando o sinal vinculado fica ativo. |
| `in.RecordFromStart` | `*bool` | Não | Ativa a gravação automática assim que a transmissão entra no ar. |
| `in.ScheduledEndTime` | `string` | Sim | Novo horário previsto de encerramento em ISO 8601 com fuso horário obrigatório. |
| `in.AvailabilityConfig` | `json.RawMessage` | Não | Regras novas de disponibilidade por região ou exclusões globais da transmissão. |
| `in.ScheduledStartTime` | `string` | Sim | Novo horário previsto de início em ISO 8601 com fuso horário obrigatório. |
| `in.EnableMonitorStream` | `*bool` | Não | Ativa o stream privado de monitoramento antes de levar a transmissão ao público. |
| `in.EnableClosedCaptions` | `*bool` | Não | Habilita o envio de legendas ocultas por HTTP POST durante a transmissão. |
| `in.BroadcastStreamDelayMs` | `*int64` | Não | Atraso configurado no stream de monitoramento, em milissegundos. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Proprietário de conteúdo do CMS em nome do qual o usuário autorizado faz a alteração. |
| `in.OnBehalfOfContentOwnerChannel` | `string` | Não | Canal associado ao proprietário de conteúdo; os dois campos de CMS precisam ser enviados juntos. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O retorno da ferramenta com a transmissão atualizada e o identificador de log, a resposta HTTP do Composio e um erro caso a operação não complete.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Identificador da transmissão vazio`: Disparado quando o código da transmissão ao vivo não é preenchido.
- `Erro da API do YouTube`: Surge quando a transmissão já encerrou, o fuso horário agendado é inválido ou a conta não tem permissão para editar a live.
- `Resposta interrompida na escrita`: Como a operação altera dados no canal, ela não tenta novamente por conta própria; consulte a transmissão no YouTube Studio antes de reenviar.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
enableDvr := true
res, _, err := client.UpdateLiveBroadcast(ctx, youtube.UpdateLiveBroadcastParams{
	BroadcastID:        "liveBroadcast001",
	Title:              "Plantão de Dúvidas ao Vivo",
	Description:        "Sessão semanal aberta para perguntas dos alunos.",
	PrivacyStatus:      "unlisted",
	ScheduledStartTime: "2027-02-10T19:00:00-03:00",
	EnableDvr:          &enableDvr,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateLiveStream

Atualiza as informações descritivas de um fluxo de entrada de transmissão ao vivo.

**Quando usar:** Renomear ou alterar a descrição de uma chave de transmissão cadastrada no YouTube Studio mantendo as configurações fixas do fluxo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateLiveStream(ctx context.Context, in UpdateLiveStreamParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Código do sinal de transmissão ao vivo que será atualizado. |
| `in.Cdn` | `json.RawMessage` | Não | Configurações imutáveis de CDN já existentes; quando informadas, precisam coincidir com o stream. |
| `in.Part` | `string` | Sim | Seções separadas por vírgula aceitas na chamada: cdn, contentDetails, id, snippet e status. |
| `in.Snippet` | `json.RawMessage` | Não | Objeto JSON obrigatório com o título do stream e a nova descrição opcional. |
| `in.ContentDetails` | `json.RawMessage` | Não | Configuração imutável de reutilização já existente; quando informada, precisa coincidir com o stream. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Código do proprietário de conteúdo vinculado à conta CMS autenticada, para parceiros. |
| `in.OnBehalfOfContentOwnerChannel` | `string` | Não | Código do canal de destino ligado ao proprietário de conteúdo informado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado com os dados do fluxo atualizado, a resposta HTTP e um possível erro. Os dados podem conter chaves e endereços de transmissão ao vivo, então nunca registre o corpo bruto em logs.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Parâmetros obrigatórios ausentes`: Ocorre quando faltam o identificador do fluxo, as partes solicitadas ou o bloco com o título.
- `Erro da API do YouTube`: Retornado se configurações imutáveis enviadas não baterem com o fluxo atual ou se a conta não for dona do recurso.
- `Confirmação de escrita perdida`: A chamada não tem nova tentativa automática; cheque o fluxo no painel de lives antes de repetir o envio.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.UpdateLiveStream(ctx, youtube.UpdateLiveStreamParams{
	ID:      "streamKeyExemplo01",
	Part:    "snippet",
	Snippet: json.RawMessage(`{"title":"Estúdio Principal 1080p","description":"Entrada dedicada para as aulas de quarta"}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdatePlaylist

Modifica título, descrição ou visibilidade de uma lista de reprodução do canal.

**Quando usar:** Renomear uma série de vídeos, melhorar o texto de apresentação da playlist ou trocar a privacidade de não listada para pública.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdatePlaylist(ctx context.Context, in UpdatePlaylistParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Código único da playlist no YouTube. |
| `in.Part` | `string` | Não | Lista de seções da playlist separadas por vírgula que a API devolverá na resposta. |
| `in.Status` | `json.RawMessage` | Não | Objeto JSON com a privacidade e o estado de podcast da playlist. |
| `in.Snippet` | `json.RawMessage` | Sim | Objeto JSON com os dados básicos da playlist, como título e descrição. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Proprietário de conteúdo do CMS, exclusivo para parceiros do YouTube. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da execução com os dados atualizados da playlist, a resposta HTTP do Composio e um erro em caso de falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Dados obrigatórios ausentes`: Acontece quando o identificador da playlist ou o bloco de detalhes básicos não é informado.
- `Erro da API do YouTube`: Indica playlist inexistente, falta de permissão na conta ou valor de privacidade rejeitado.
- `Resposta de escrita sem leitura`: Sem repetição automática após o envio; confirme no canal se a playlist foi alterada antes de executar de novo.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.UpdatePlaylist(ctx, youtube.UpdatePlaylistParams{
	ID:      "PLexemplo001",
	Part:    "snippet,status",
	Snippet: json.RawMessage(`{"title":"Curso Completo de Automação","description":"Aulas em ordem do básico ao avançado."}`),
	Status:  json.RawMessage(`{"privacyStatus":"public"}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdatePlaylistImage

Substitui uma imagem personalizada já vinculada a uma lista de reprodução.

**Quando usar:** Trocar a arte de capa quadrada de uma playlist existente usando uma nova imagem em JPEG ou PNG de até 50 MiB.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdatePlaylistImage(ctx context.Context, in UpdatePlaylistImageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Código da imagem de playlist já existente retornado por playlistImages.list ou playlistImages.insert, diferente do código da playlist. |
| `in.File` | `json.RawMessage` | Sim | Nova imagem JPEG ou PNG obrigatória, até 50 MiB e proporção quadrada (1:1) com tolerância de 5%. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Código do proprietário de conteúdo para parceiros autorizados do YouTube CMS. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado com o registro da imagem substituída e o identificador de execução, a resposta HTTP e um erro se o envio falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Identificador ou arquivo ausente`: Retornado quando falta o identificador da imagem da playlist ou a referência do arquivo.
- `Erro da API do YouTube`: Ocorre quando a imagem não respeita a proporção quadrada, passa de 50 MiB ou o identificador informado pertence à playlist em vez da imagem.
- `Escrita sem confirmação legível`: O cliente evita reenvios automáticos; abra a playlist para conferir se a nova capa entrou no ar.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.UpdatePlaylistImage(ctx, youtube.UpdatePlaylistImageParams{
	ID:   "PLimgExemplo01",
	File: json.RawMessage(`{"name":"capa-playlist.jpg","mimetype":"image/jpeg","s3key":"uploads/capa-playlist.jpg"}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdatePlaylistItem

Altera a posição ou as notas de um vídeo dentro de uma lista de reprodução.

**Quando usar:** Reordenar a sequência de aulas em uma playlist ou ajustar propriedades de um item sem remover e reinserir o vídeo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdatePlaylistItem(ctx context.Context, in UpdatePlaylistItemParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Código do item dentro da playlist que será alterado. |
| `in.Part` | `string` | Não | Lista de seções do recurso playlistItem separadas por vírgula a devolver na resposta. |
| `in.Status` | `json.RawMessage` | Não | Objeto JSON usado para modificar a privacidade do item da playlist. |
| `in.Snippet` | `json.RawMessage` | Sim | Objeto JSON com os dados principais alteráveis do item, como vídeo e posição. |
| `in.ContentDetails` | `json.RawMessage` | Não | Objeto JSON com propriedades extras modificáveis do item da playlist. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Proprietário de conteúdo do CMS, restrito a parceiros do YouTube. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Os dados atualizados do item da playlist com o identificador de log, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Identificador ou detalhes ausentes`: Acontece quando o identificador do item ou o bloco de detalhes modificáveis fica vazio.
- `Erro da API do YouTube`: Surge se o item não existir na playlist ou se a posição informada estiver fora dos limites aceitos.
- `Falha ao ler retorno da escrita`: Nenhuma nova tentativa é feita sozinha; confira a ordem da playlist antes de repetir o comando.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.UpdatePlaylistItem(ctx, youtube.UpdatePlaylistItemParams{
	ID:      "UExExemploItem01",
	Part:    "snippet",
	Snippet: json.RawMessage(`{"playlistId":"PLexemplo001","resourceId":{"kind":"youtube#video","videoId":"dQw4Exemplo01"},"position":0}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdatePost

Edita o texto de uma publicação na aba de postagens do canal.

**Quando usar:** Corrigir um aviso já publicado para os inscritos em canais ligados a um projeto Google Cloud aprovado para o programa piloto de postagens.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdatePost(ctx context.Context, in UpdatePostParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Código da publicação do canal que será editada. |
| `in.Part` | `string` | Sim | Partes obrigatórias do recurso separadas por vírgula. |
| `in.Snippet` | `json.RawMessage` | Sim | Objeto JSON obrigatório contendo o novo texto da publicação. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da ferramenta com a postagem atualizada, a resposta HTTP do Composio e um erro quando a edição não concluir.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Campos obrigatórios faltando`: Retornado quando o identificador da postagem, as partes ou o novo texto não são enviados.
- `Acesso piloto ou erro da API`: O YouTube bloqueia a ação se o projeto não estiver liberado no programa piloto de postagens ou se a postagem não for encontrada.
- `Retorno de escrita ilegível`: A requisição não é repetida automaticamente; olhe a aba de postagens do canal antes de reenviar.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.UpdatePost(ctx, youtube.UpdatePostParams{
	ID:      "UgkxExemploPost01",
	Part:    "snippet",
	Snippet: json.RawMessage(`{"text":"Lembrete atualizado: a aula começa hoje às 20h."}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateThirdPartyLink

Atualiza os dados ou o estado de um vínculo entre o canal e uma conta externa.

**Quando usar:** Ajustar o status ou os metadados de uma integração de terceiros já vinculada ao canal, incluindo cenários com delegação.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateThirdPartyLink(ctx context.Context, in UpdateThirdPartyLinkParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ETag` | `string` | Não | Marcador de versão ETag do recurso, quando fornecido. |
| `in.Kind` | `string` | Não | Tipo do recurso informado na requisição, quando presente. |
| `in.Part` | `string` | Sim | Partes da requisição e da resposta separadas por vírgula: linkingToken, status e snippet. |
| `in.Status` | `json.RawMessage` | Não | Estado do vínculo atualizado quando status está incluído. |
| `in.Snippet` | `json.RawMessage` | Não | Detalhes básicos do vínculo atualizados quando snippet está incluído. |
| `in.LinkingToken` | `string` | Não | Token que identifica a conta e o canal do YouTube vinculados. |
| `in.ExternalChannelID` | `string` | Não | Código do canal onde as alterações devem ser aplicadas em chamadas delegadas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da execução com o vínculo atualizado, a resposta HTTP e um erro se o YouTube rejeitar a mudança.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Partes não informadas`: Ocorre quando a lista de partes do vínculo a atualizar fica em branco.
- `Erro da API do YouTube`: Retornado quando o token de vínculo é inválido, expirou ou a conta não tem autorização sobre o canal.
- `Erro na leitura da resposta`: Como modifica um vínculo existente, a chamada não se repete sozinha; confira o estado da integração antes de tentar novamente.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.UpdateThirdPartyLink(ctx, youtube.UpdateThirdPartyLinkParams{
	Part:         "status",
	LinkingToken: "tokenVinculoExemplo01",
	Status:       json.RawMessage(`{"linkStatus":"linked"}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateThumbnail

Define uma nova miniatura para um vídeo a partir de um endereço público de imagem.

**Quando usar:** Trocar a capa de um vídeo já enviado no YouTube Studio apontando diretamente para uma imagem acessível na web.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateThumbnail(ctx context.Context, in UpdateThumbnailParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.VideoID` | `string` | Sim | Código do vídeo no YouTube que terá a miniatura substituída. |
| `in.ThumbnailURL` | `string` | Sim | Endereço público da nova imagem de miniatura. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado contendo as variações de miniatura retornadas pelo YouTube e o identificador de log, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Vídeo ou endereço ausente`: Disparado se faltar o identificador do vídeo ou o endereço da imagem da miniatura.
- `Erro da API do YouTube`: Acontece quando o canal não está verificado para miniaturas personalizadas, a imagem não pode ser baixada ou ultrapassa o tamanho aceito.
- `Confirmação não lida`: Sem nova tentativa automática; verifique no vídeo se a capa nova já aparece antes de enviar outra vez.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.UpdateThumbnail(ctx, youtube.UpdateThumbnailParams{
	VideoID:      "dQw4Exemplo01",
	ThumbnailURL: "https://cdn.exemplo.com.br/miniaturas/aula-01.jpg",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateVideo

Atualiza título, descrição, tags, categoria ou privacidade de um vídeo do canal.

**Quando usar:** Otimizar metadados após a publicação, mudar um vídeo de privado para público ou corrigir a categoria e as palavras-chave no YouTube Studio.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateVideo(ctx context.Context, in UpdateVideoParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Tags` | `[]string` | Não | Nova lista de tags de palavras-chave do vídeo. |
| `in.Title` | `string` | Não | Novo título do vídeo. |
| `in.VideoID` | `string` | Sim | Código único do vídeo no YouTube. |
| `in.CategoryID` | `string` | Não | Novo código de categoria de vídeo do YouTube. |
| `in.Description` | `string` | Não | Nova descrição exibida abaixo do vídeo. |
| `in.PrivacyStatus` | `string` | Não | Novo nível de privacidade do vídeo. |
| `in.ComposioExecutionMessage` | `string` | Não | Campo interno usado pelo Composio para mensagens sobre o processamento da entrada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da ferramenta com os metadados atualizados do vídeo, a resposta HTTP do Composio e um erro caso a atualização falhe.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Identificador do vídeo vazio`: Retornado quando o código do vídeo a editar não é informado.
- `Erro da API do YouTube`: Ocorre se o vídeo não existir, a conta não tiver permissão de edição ou algum campo violar os limites de caracteres do YouTube.
- `Perda da resposta após escrita`: Não há repetição automática; confira os dados do vídeo no YouTube Studio antes de reenviar a atualização.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.UpdateVideo(ctx, youtube.UpdateVideoParams{
	VideoID:       "dQw4Exemplo01",
	Title:         "Como organizar playlists no YouTube Studio",
	Description:   "Guia prático passo a passo para estruturar séries de aulas no canal.",
	CategoryID:    "27",
	PrivacyStatus: "public",
	Tags:          []string{"youtube studio", "playlists", "organização"},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UploadCaption

Envia um arquivo de legenda em fluxo para o armazenamento do Composio e anexa a faixa a um vídeo do canal.

**Quando usar:** Publicar uma legenda em formato SRT ou VTT de até 100 MiB direto de um leitor de bytes, sem precisar subir o arquivo manualmente antes.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UploadCaption(ctx context.Context, in UploadCaptionInput) (UploadCaptionResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.VideoID` | `string` | Sim | Código do vídeo do canal que receberá a nova faixa de legenda (obrigatório). |
| `in.Language` | `string` | Sim | Código de idioma BCP-47 da legenda, como pt-BR ou en (obrigatório). |
| `in.Name` | `string` | Sim | Nome da faixa de legenda exibido ao público, até 150 caracteres e enviado sem remover espaços (obrigatório). |
| `in.FileName` | `string` | Sim | Nome do arquivo enviado ao armazenamento do Composio, como legendas.srt (obrigatório). |
| `in.MIMEType` | `string` | Não | Tipo MIME opcional do arquivo; usa application/octet-stream quando vazio. |
| `in.Body` | `io.Reader` | Não | Fluxo de leitura com os bytes do arquivo de legenda, obrigatório e limitado a MaxCaptionBytes. |
| `in.ContentLength` | `int64` | Não | Tamanho opcional em bytes do conteúdo enviado. |
| `in.MD5` | `string` | Não | Resumo MD5 opcional do conteúdo em formato hexadecimal. |
| `in.IsDraft` | `*bool` | Não | Quando verdadeiro, mantém a faixa de legenda oculta como rascunho para o público. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Proprietário de conteúdo do CMS opcional para parceiros autorizados. |

**Retorno:** `(UploadCaptionResult, error)`. Um resumo da faixa criada com o identificador da legenda, o vídeo, o idioma, o nome visível, a chave de armazenamento e os dados brutos, além de um erro em caso de falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CaptionID` | `string` | Código da nova faixa de legenda gerada pelo YouTube. |
| `VideoID` | `string` | Código do vídeo que recebeu a legenda. |
| `Language` | `string` | Código de idioma BCP-47 registrado na faixa. |
| `Name` | `string` | Nome da faixa de legenda exibido no player. |
| `S3Key` | `string` | Chave atribuída ao arquivo enviado no armazenamento do Composio. |
| `LogID` | `string` | Referência do registro de execução no Composio. |
| `Raw` | `json.RawMessage` | JSON original devolvido pela ferramenta. |

**Erros para tratar:**

- `Campos de entrada inválidos`: Ocorre se faltarem vídeo, idioma, nome da faixa, nome do arquivo ou leitor de conteúdo, ou se houver caracteres de controle nos textos.
- `Legenda acima do limite`: Retornado quando o arquivo de legenda ultrapassa o teto de 100 MiB aceito pelo YouTube.
- `Falha no envio do arquivo`: Indica problema ao reservar o endereço de envio ou transferir os bytes da legenda para o armazenamento do Composio.
- `Resposta fora do formato ou sem identificador`: Sinaliza que o YouTube respondeu em estrutura inesperada ou sem o código da legenda; cheque no vídeo se a faixa já foi criada antes de repetir.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
isDraft := false
res, err := client.UploadCaption(ctx, youtube.UploadCaptionInput{
	VideoID:  "dQw4Exemplo01",
	Language: "pt-BR",
	Name:     "Português (Brasil)",
	FileName: "aula-01.srt",
	MIMEType: "application/x-subrip",
	Body:     strings.NewReader("1\n00:00:01,000 --> 00:00:04,000\nBem-vindos à aula.\n"),
	IsDraft:  &isDraft,
})
if err != nil {
	return err
}
fmt.Println(res.CaptionID, res.S3Key)
```

### Client.UploadCaptionMedia

Substitui o arquivo de texto de uma faixa de legenda já cadastrada em um vídeo.

**Quando usar:** Corrigir a sincronização ou o texto de uma legenda existente usando um arquivo já enviado ao armazenamento do Composio.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UploadCaptionMedia(ctx context.Context, in UploadCaptionMediaParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Código da faixa de legenda no YouTube cujo arquivo será substituído. |
| `in.CaptionFile` | `json.RawMessage` | Sim | Arquivo de legenda para envio, com tamanho máximo de 100 MB. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Proprietário de conteúdo do YouTube em nome de quem a requisição é feita. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da ferramenta com os dados da faixa atualizada e o registro de execução, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Identificador ou arquivo ausente`: Acontece quando falta o código da faixa de legenda ou a referência do novo arquivo.
- `Erro da API do YouTube`: Surge se a faixa não existir, o arquivo passar de 100 MB ou o formato da legenda não for aceito.
- `Resposta de escrita ilegível`: A operação não reenvia automaticamente; verifique a faixa no YouTube Studio antes de tentar outra vez.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.UploadCaptionMedia(ctx, youtube.UploadCaptionMediaParams{
	ID:          "AUieDaExemploLegenda01",
	CaptionFile: json.RawMessage(`{"name":"aula-01-revisada.srt","mimetype":"application/x-subrip","s3key":"uploads/aula-01-revisada.srt"}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UploadCaptionTrack

Cria uma nova faixa de legenda em um vídeo usando um arquivo já presente no armazenamento do Composio.

**Quando usar:** Anexar uma legenda em determinado idioma quando você já tem a referência do arquivo enviado e precisa acionar diretamente a ferramenta do YouTube.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UploadCaptionTrack(ctx context.Context, in UploadCaptionTrackParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.File` | `json.RawMessage` | Sim | Arquivo de legenda enviado, até 100 MB. |
| `in.Name` | `string` | Sim | Nome da faixa exibido aos espectadores, com até 150 caracteres. |
| `in.IsDraft` | `*bool` | Não | Indica se a faixa recém-enviada fica salva como rascunho oculto para o público. |
| `in.VideoID` | `string` | Sim | Código do vídeo do canal que receberá a faixa de legenda. |
| `in.Language` | `string` | Sim | Código de idioma BCP-47 da faixa de legenda, como pt-BR, en ou es. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Proprietário de conteúdo do YouTube em nome de quem o envio é feito. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da execução com a nova faixa de legenda e o identificador de log, a resposta HTTP e um erro se a criação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Campos obrigatórios vazios`: Retornado quando faltam o arquivo de legenda, o nome da faixa, o identificador do vídeo ou o código do idioma.
- `Erro da API do YouTube`: Ocorre se já existir faixa igual no mesmo idioma e nome, ou se o vídeo não pertencer ao canal autenticado.
- `Falha ao ler confirmação`: Sem repetição automática após o envio; confira na aba de legendas do vídeo se a faixa apareceu.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
isDraft := true
res, _, err := client.UploadCaptionTrack(ctx, youtube.UploadCaptionTrackParams{
	VideoID:  "dQw4Exemplo01",
	Language: "en",
	Name:     "English",
	File:     json.RawMessage(`{"name":"aula-01-en.vtt","mimetype":"text/vtt","s3key":"uploads/aula-01-en.vtt"}`),
	IsDraft:  &isDraft,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UploadChannelBanner

Envia uma imagem de banner para ser usada na capa do canal do YouTube.

**Quando usar:** Subir uma nova arte em JPEG ou PNG de até 6 MiB para obter o endereço interno usado ao atualizar a identidade visual do canal.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UploadChannelBanner(ctx context.Context, in UploadChannelBannerParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.BannerFile` | `json.RawMessage` | Sim | Imagem JPEG ou PNG para o banner do canal, com limite de 6 MiB. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Proprietário de conteúdo do YouTube em nome do qual o banner é enviado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado contendo o endereço do banner enviado e o registro de log, a resposta HTTP e um erro quando o envio não for aceito.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Arquivo do banner ausente`: Disparado quando a referência da imagem do banner não é informada.
- `Erro da API do YouTube`: Ocorre quando a imagem ultrapassa 6 MiB, não está em JPEG ou PNG ou não atende às dimensões mínimas do canal.
- `Confirmação perdida na escrita`: O envio não é repetido sozinho; valide se a imagem subiu antes de refazer a chamada.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.UploadChannelBanner(ctx, youtube.UploadChannelBannerParams{
	BannerFile: json.RawMessage(`{"name":"banner-canal.png","mimetype":"image/png","s3key":"uploads/banner-canal.png"}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UploadPostImage

Envia uma imagem para acompanhar uma publicação na aba de postagens do canal.

**Quando usar:** Subir uma foto em JPEG, PNG, GIF ou WebP de até 16 MiB antes de publicar uma postagem em canais liberados no programa piloto do YouTube.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UploadPostImage(ctx context.Context, in UploadPostImageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.File` | `json.RawMessage` | Sim | Imagem JPEG, PNG, GIF ou WebP não vazia, até 16 MiB e proporção entre 2:5 e 5:2. |
| `in.ChannelID` | `string` | Sim | Código do canal que vai publicar o post com esta imagem. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da ferramenta com os dados da imagem hospedada para uso na postagem, a resposta HTTP e um possível erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Arquivo ou canal ausente`: Retornado se faltar a referência da imagem ou o identificador do canal.
- `Acesso piloto ou imagem rejeitada`: O YouTube recusa o envio se o projeto não estiver no programa piloto, se o arquivo passar de 16 MiB ou se a proporção ficar fora de 2:5 a 5:2.
- `Resposta de escrita ilegível`: Não há nova tentativa automática; confira se o ativo foi registrado antes de enviar outra vez.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.UploadPostImage(ctx, youtube.UploadPostImageParams{
	ChannelID: "UC1234567890canal",
	File:      json.RawMessage(`{"name":"aviso-live.webp","mimetype":"image/webp","s3key":"uploads/aviso-live.webp"}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UploadVideo

Publica um vídeo no canal a partir de um arquivo já disponível no armazenamento do Composio.

**Quando usar:** Enviar um vídeo diretamente pela ferramenta de upload quando o arquivo já foi transferido antes e todos os metadados obrigatórios estão definidos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UploadVideo(ctx context.Context, in UploadVideoParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Tags` | `[]string` | Sim | Lista de palavras-chave usadas para ajudar na descoberta do vídeo. |
| `in.Title` | `string` | Sim | Título exibido para o vídeo no YouTube. |
| `in.CategoryID` | `string` | Sim | Código da categoria do vídeo no YouTube, como 22 para Pessoas e blogs. |
| `in.Description` | `string` | Não | Texto descritivo detalhado do vídeo, podendo incluir palavras-chave e contexto. |
| `in.PrivacyStatus` | `string` | Sim | Visibilidade inicial do vídeo após o envio. |
| `in.VideoFilePath` | `json.RawMessage` | Sim | Referência do arquivo de vídeo que será enviado ao YouTube. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da execução com os dados do vídeo criado e o identificador de log, a resposta HTTP e um erro em caso de falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Referência da execução gravada nos logs do Composio. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados da sessão devolvidos junto com o resultado, quando disponíveis. |

**Erros para tratar:**

- `Metadados ou arquivo faltando`: Ocorre quando tags, título, categoria, descrição, privacidade ou referência do arquivo de vídeo não são preenchidos.
- `Erro da API do YouTube`: Indica cota excedida, formato de vídeo recusado ou falta de permissão de publicação no canal.
- `Falha ao ler confirmação do envio`: A ação cria um vídeo real e não pode ser desfeita nem é repetida sozinha; verifique no YouTube Studio se o vídeo apareceu antes de reenviar.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, _, err := client.UploadVideo(ctx, youtube.UploadVideoParams{
	Title:         "Introdução ao módulo de automação",
	Description:   "Primeira aula explicando o fluxo completo de publicação.",
	CategoryID:    "27",
	PrivacyStatus: "private",
	Tags:          []string{"automação", "aulas"},
	VideoFilePath: json.RawMessage(`{"name":"aula-01.mp4","mimetype":"video/mp4","s3key":"uploads/aula-01.mp4"}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UploadVideoStream

Transfere um vídeo em fluxo sem carregar o arquivo inteiro na memória e envia o vídeo para o canal.

**Quando usar:** Subir arquivos de vídeo grandes a partir de um fluxo de leitura com privacidade padrão privada caso você não escolha outra, podendo optar pelo envio em partes.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UploadVideoStream(ctx context.Context, in UploadVideoStreamInput) (UploadVideoStreamResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.FileName` | `string` | Sim | Nome do arquivo enviado ao armazenamento do Composio (obrigatório). |
| `in.MIMEType` | `string` | Sim | Tipo MIME do vídeo, como video/mp4 (obrigatório). |
| `in.Body` | `io.Reader` | Sim | Fluxo de leitura com os bytes do vídeo a enviar em streaming (obrigatório). |
| `in.ContentLength` | `int64` | Não | Tamanho opcional em bytes; se for positivo e divergir do fluxo real, o envio falha antes de subir. |
| `in.MD5` | `string` | Não | Resumo MD5 opcional do fluxo em hexadecimal. |
| `in.Title` | `string` | Sim | Título do vídeo, enviado exatamente como informado, sem remover espaços (obrigatório). |
| `in.Description` | `string` | Não | Descrição do vídeo, enviada exatamente como informada, sem remover espaços. |
| `in.CategoryID` | `string` | Sim | Código da categoria do vídeo no YouTube, como 22 (obrigatório). |
| `in.Tags` | `[]string` | Não | Lista opcional de palavras-chave de descoberta. |
| `in.PrivacyStatus` | `string` | Não | Visibilidade do vídeo (private, unlisted ou public); quando vazio, assume PrivacyPrivate. |
| `in.UseMultipart` | `bool` | Não | Quando verdadeiro, usa o envio em partes (YOUTUBE_MULTIPART_UPLOAD_VIDEO) em vez do envio simples. |

**Retorno:** `(UploadVideoStreamResult, error)`. Os dados consolidados do vídeo enviado, incluindo identificador do vídeo, título, privacidade, chave de armazenamento, registro de execução e carga bruta, além de um erro se falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `VideoID` | `string` | Código do novo vídeo criado no YouTube. |
| `Title` | `string` | Título devolvido pelo YouTube, ou o título informado na entrada quando omitido. |
| `PrivacyStatus` | `string` | Visibilidade confirmada pelo YouTube na resposta da ferramenta, quando presente. |
| `S3Key` | `string` | Chave do arquivo enviado no armazenamento do Composio. |
| `LogID` | `string` | Referência do registro de execução gerada pelo Composio. |
| `Raw` | `json.RawMessage` | JSON original devolvido pela ferramenta. |

**Erros para tratar:**

- `Entrada inválida ou privacidade incorreta`: Ocorre se faltarem arquivo, tipo de mídia, leitor, título, descrição ou categoria, se o tamanho informado não bater ou se a privacidade não for privada, não listada ou pública.
- `Falha na transferência para o armazenamento`: Acontece quando o Composio recusa a reserva de envio ou a gravação do fluxo falha.
- `Resposta fora do esperado ou sem código do vídeo`: Indica que a ferramenta concluiu sem devolver o identificador do vídeo; olhe o YouTube Studio antes de tentar de novo, pois o vídeo pode já estar lá.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
res, err := client.UploadVideoStream(ctx, youtube.UploadVideoStreamInput{
	FileName:      "aula-02.mp4",
	MIMEType:      "video/mp4",
	Body:          bytes.NewReader([]byte("conteudo-ficticio-de-video")),
	Title:         "Aula 02 - Configurando legendas",
	Description:   "Demonstração prática de como subir e revisar legendas no YouTube Studio.",
	CategoryID:    "27",
	Tags:          []string{"legendas", "youtube"},
	PrivacyStatus: youtube.PrivacyUnlisted,
})
if err != nil {
	return err
}
fmt.Println(res.VideoID, res.PrivacyStatus)
```

### Client.Version

Informa a versão fixada do conjunto de ferramentas do YouTube configurada no cliente.

**Quando usar:** Registrar em diagnósticos, métricas ou telas de configuração qual versão das ferramentas do YouTube está ativa nesta instância.

**Rota da API:** Lê a versão configurada em memória no cliente, sem chamada de rede.

```go
func (c *Client) Version() string
```

**Retorno:** `string`. O texto da versão ativa usada pelo cliente nas execuções.

**Erros para tratar:**

- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
versao := client.Version()
fmt.Println(versao)
```

### Client.VideoStats

Busca métricas e dados básicos de qualquer quantidade de vídeos, dividindo automaticamente em lotes de até 50 itens.

**Quando usar:** Consultar visualizações, curtidas, comentários e duração de uma lista grande de vídeos sem se preocupar com o limite por chamada nem com identificadores repetidos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) VideoStats(ctx context.Context, in VideoStatsInput) (VideoStatsResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.VideoIDs` | `[]string` | Sim | Lista obrigatória de códigos de vídeos a consultar; acima de MaxVideoStatsBatchSize (50), é dividida automaticamente em vários lotes. |
| `in.Parts` | `[]string` | Não | Partes do recurso de vídeo solicitadas; quando vazio, consulta id, snippet, statistics e contentDetails. |
| `in.OnBehalfOfContentOwner` | `string` | Não | Proprietário de conteúdo do CMS opcional para consultas em nome de parceiros. |

**Retorno:** `(VideoStatsResult, error)`. A lista consolidada de vídeos com estatísticas, os identificadores não encontrados (como vídeos removidos ou privados), os registros de execução de cada lote e um erro se algum lote falhar, preservando o que já foi coletado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Videos` | `[]VideoStatsItem` | Itens decodificados com as estatísticas dos vídeos na ordem dos lotes. |
| `Missing` | `[]string` | Códigos de vídeos solicitados que o YouTube não devolveu, como removidos ou privados, na ordem da primeira ocorrência. |
| `LogIDs` | `[]string` | Lista com a referência de execução do Composio de cada lote consultado. |
| `Raw` | `[]json.RawMessage` | Lista com o JSON original devolvido em cada chamada de lote. |

**Erros para tratar:**

- `Lista de vídeos vazia ou inválida`: Ocorre quando nenhum identificador é passado ou algum item contém valor vazio ou caracteres de controle.
- `Parte solicitada inválida`: Retornado quando a lista de seções pedidas contém um nome vazio ou malformado.
- `Erro da API do YouTube ou resposta ilegível`: Se um lote posterior falhar, os vídeos já coletados, os ausentes dos lotes anteriores e os registros de execução continuam disponíveis no resultado parcial.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
stats, err := client.VideoStats(ctx, youtube.VideoStatsInput{
	VideoIDs: []string{"dQw4Exemplo01", "abc9Exemplo02"},
	Parts:    []string{"id", "snippet", "statistics"},
})
if err != nil {
	return err
}
fmt.Println(len(stats.Videos), len(stats.Missing))
```

