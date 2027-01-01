# Client (Slack (Composio) SDK para Go)

Executa ações do Slack pelo Composio em canais, mensagens diretas, threads, arquivos, usuários, reações, lembretes e fluxos do workspace conectado.

### Client.APITest

Envia uma chamada de verificação para a API do Slack através do Composio e devolve o eco dos parâmetros de teste, sem alterar nada no espaço de trabalho.

**Quando usar:** Ao validar se a integração com o Slack está respondendo logo após configurar o cliente ou durante um diagnóstico de conectividade em produção.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) APITest(ctx context.Context, in APITestParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Foo` | `string` | Não | Valor de exemplo retornado no corpo da resposta para conferir se a chamada funcionou. |
| `in.Error` | `string` | Não | Texto de erro que a API do Slack deve devolver para testar o tratamento de falhas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado bruto retornado pelo Slack com os dados de eco e o identificador de log no Composio, além da resposta HTTP da chamada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack retornou um erro simulado (quando o campo Error é preenchido) ou rejeitou a requisição. Confira os parâmetros de teste enviados e o status da plataforma Slack.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.APITest(ctx, slack.APITestParams{
	Foo: "ok",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.AddCallParticipants

Registra novos participantes em uma chamada já aberta no Slack, atualizando a lista de quem participa da reunião visível no cartão da chamada.

**Quando usar:** Quando um sistema de videoconferência integrado ao Slack recebe novos convidados durante a reunião e precisa manter o cartão da chamada sincronizado.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AddCallParticipants(ctx context.Context, in AddCallParticipantsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Identificador da chamada retornado ao cadastrá-la no Slack. |
| `in.Users` | `string` | Sim | Lista de pessoas a incluir na chamada, informada como texto no formato esperado pela API do Slack. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a confirmação do Slack com o identificador de log no Composio e a resposta HTTP da operação.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A chamada não foi encontrada, já foi encerrada ou o formato da lista de participantes foi rejeitado pelo Slack. Verifique o ID da chamada e os dados dos usuários.
- `composio.ErrWriteResponseUnreadable`: A requisição foi enviada, mas a resposta voltou ilegível. Consulte os detalhes da chamada no Slack antes de repetir a inclusão.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.AddCallParticipants(ctx, slack.AddCallParticipantsParams{
	ID:    "R01EXEMPLO",
	Users: `[{"slack_id":"U01EXEMPLO"}]`,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.AddChannelBookmark

Adiciona um link favorito na barra superior de um canal do Slack, ficando visível para todas as pessoas que participam daquele canal público ou privado.

**Quando usar:** Ao abrir o canal de um novo cliente ou projeto e fixar automaticamente o link do painel de acompanhamento, do contrato ou da documentação principal.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AddChannelBookmark(ctx context.Context, in AddChannelBookmarkParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Link` | `string` | Sim | Endereço HTTP ou HTTPS que será aberto quando alguém clicar no marcador. |
| `in.Emoji` | `string` | Não | Ícone opcional do Slack exibido ao lado do marcador, escrito entre dois-pontos. |
| `in.Title` | `string` | Sim | Rótulo visível para os membros do canal na barra de marcadores. |
| `in.ParentID` | `string` | Não | Identificador opcional da pasta ou marcador pai onde este item será agrupado. |
| `in.ChannelID` | `string` | Sim | Código do canal onde o marcador ficará salvo. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve os dados do favorito criado (incluindo o ID atribuído pelo Slack), o identificador de log no Composio e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O canal não existe, a conta não tem permissão para gerenciar favoritos ou o link informado é inválido. Confira o ID do canal, a URL e os escopos da conexão.
- `composio.ErrWriteResponseUnreadable`: A resposta da criação do favorito não pôde ser lida. Liste os favoritos do canal antes de tentar cadastrar o mesmo link outra vez.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.AddChannelBookmark(ctx, slack.AddChannelBookmarkParams{
	ChannelID: "C01EXEMPLO",
	Title:     "Painel de entregas",
	Link:      "https://example.com/entregas",
	Emoji:     ":bookmark:",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.AddEmoji

Cadastra um novo emoji personalizado no espaço de trabalho a partir da URL de uma imagem, deixando o símbolo disponível para todos os membros em mensagens e reações.

**Quando usar:** Ao padronizar emojis internos de status (como selos de aprovação ou marcas de produtos novos) a partir de um fluxo administrativo da empresa.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AddEmoji(ctx context.Context, in AddEmojiParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.URL` | `string` | Sim | Endereço da imagem que dará origem ao emoji personalizado. |
| `in.Name` | `string` | Sim | Nome curto usado para digitar e exibir o novo emoji no workspace. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o retorno do Slack confirmando o cadastro do emoji, o identificador de log no Composio e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: Já existe um emoji com esse nome, a imagem na URL não pôde ser carregada ou a conta não tem permissão administrativa de emojis. Revise o nome, a imagem e os privilégios da conta.
- `composio.ErrWriteResponseUnreadable`: O envio foi concluído sem resposta legível. Confira a lista de emojis do workspace antes de reenviar o cadastro.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.AddEmoji(ctx, slack.AddEmojiParams{
	Name: "deploy_ok",
	URL:  "https://example.com/assets/deploy-ok.png",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.AddEmojiAlias

Cria um apelido alternativo apontando para um emoji personalizado já existente no espaço de trabalho, visível e utilizável por todos os membros.

**Quando usar:** Quando a equipe conhece o mesmo selo por outro nome ou muda a nomenclatura interna e quer manter o atalho antigo funcionando sem subir outra imagem.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AddEmojiAlias(ctx context.Context, in AddEmojiAliasParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `string` | Sim | Novo apelido que passará a funcionar como atalho para o emoji escolhido. |
| `in.AliasFor` | `string` | Sim | Nome original do emoji personalizado ao qual o apelido será associado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a confirmação do Slack para o apelido criado, acompanhada do identificador de log no Composio e da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O emoji original não existe, o novo apelido já está em uso ou a conta não possui permissão de administração de emojis. Valide os dois nomes e o perfil da conta conectada.
- `composio.ErrWriteResponseUnreadable`: Não foi possível ler a confirmação da criação do apelido. Verifique os emojis cadastrados no workspace antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.AddEmojiAlias(ctx, slack.AddEmojiAliasParams{
	Name:     "aprovado",
	AliasFor: "deploy_ok",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.AddEnterpriseUserToWorkspace

Adiciona um usuário da organização Slack organização corporativa a um espaço de trabalho específico, podendo já incluí-lo em canais ou defini-lo como convidado.

**Quando usar:** Durante a transferência de um colaborador para outra unidade de negócio ou ao liberar acesso temporário de um especialista em um segundo workspace da organização.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AddEnterpriseUserToWorkspace(ctx context.Context, in AddEnterpriseUserToWorkspaceParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.TeamID` | `string` | Sim | Identificador do workspace de destino dentro da organização Enterprise. |
| `in.UserID` | `string` | Sim | Identificador do usuário que será adicionado ao workspace. |
| `in.ChannelIDs` | `string` | Não | Códigos dos canais separados por vírgula nos quais a pessoa entrará automaticamente. |
| `in.IsRestricted` | `*bool` | Não | Define se a pessoa entra como convidada multicanal com permissões reduzidas. |
| `in.IsUltraRestricted` | `*bool` | Não | Define se a pessoa entra como convidada restrita a um único canal. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a confirmação do Slack sobre a inclusão do usuário no workspace, o identificador de log no Composio e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O workspace ou usuário não existe, o plano não é Enterprise Grid ou a conta não tem permissão de administração da organização. Confira os IDs e os escopos administrativos.
- `composio.ErrWriteResponseUnreadable`: A resposta da inclusão ficou ilegível. Confirme na lista de membros do workspace se o usuário já foi adicionado antes de tentar de novo.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.AddEnterpriseUserToWorkspace(ctx, slack.AddEnterpriseUserToWorkspaceParams{
	TeamID:     "T01EXEMPLO",
	UserID:     "U01EXEMPLO",
	ChannelIDs: "C01EXEMPLO",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.AddReaction

Adiciona uma reação de emoji a uma mensagem específica em um canal público, canal privado ou mensagem direta, visível para todos que têm acesso à conversa.

**Quando usar:** Para sinalizar visualmente que um pedido de suporte foi capturado por uma automação ou que uma solicitação em canal foi aprovada sem poluir o chat com novas mensagens.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AddReaction(ctx context.Context, in AddReactionParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `string` | Sim | Nome do emoji da reação, sem os dois-pontos ao redor. |
| `in.Channel` | `string` | Sim | Código do canal onde a mensagem original foi enviada. |
| `in.Timestamp` | `string` | Sim | Marca temporal que identifica de forma única a mensagem que receberá a reação. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a confirmação do Slack de que a reação foi registrada, junto com o identificador de log no Composio e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A mensagem não foi encontrada, a reação já foi aplicada pela mesma conta ou o emoji não existe. Confira o canal, o timestamp da mensagem e o nome do emoji sem dois-pontos.
- `composio.ErrWriteResponseUnreadable`: O resultado da reação não pôde ser lido. Verifique as reações da mensagem antes de enviar a mesma reação novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.AddReaction(ctx, slack.AddReactionParams{
	Channel:   "C01EXEMPLO",
	Timestamp: "1710000000.000100",
	Name:      "white_check_mark",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.AddRemoteFile

Registra no Slack a referência de um arquivo hospedado em um sistema externo, sem enviar o arquivo em si, deixando-o pronto para busca e compartilhamento em canais ou DMs.

**Quando usar:** Quando documentos ficam guardados no Google Drive, no ERP ou em um repositório interno e a equipe precisa encontrá-los pela busca do Slack e compartilhá-los com prévia.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AddRemoteFile(ctx context.Context, in AddRemoteFileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Title` | `string` | Sim | Nome de exibição do arquivo remoto para os participantes do workspace. |
| `in.Filetype` | `string` | Não | Extensão ou formato do arquivo, como pdf ou png, usado para escolher o ícone e a prévia. |
| `in.ExternalID` | `string` | Sim | Identificador único definido pela aplicação externa para atualizar ou remover o registro depois. |
| `in.ExternalURL` | `string` | Sim | Endereço público ou autenticado onde o arquivo remoto está hospedado. |
| `in.PreviewImage` | `string` | Não | Imagem em Base64 exibida como miniatura do arquivo dentro das conversas. |
| `in.IndexableFileContents` | `string` | Não | Texto puro extraído do arquivo para que ele apareça nas buscas do Slack. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve os metadados do arquivo remoto cadastrado pelo Slack (como o ID interno do arquivo), além do identificador de log no Composio e da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O identificador externo já foi usado, a URL é inválida ou faltam permissões de arquivos remotos no app. Verifique o ExternalID, a URL e os escopos da conexão.
- `composio.ErrWriteResponseUnreadable`: A resposta do cadastro remoto voltou ilegível. Consulte o arquivo remoto pelo ExternalID antes de cadastrar de novo.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.AddRemoteFile(ctx, slack.AddRemoteFileParams{
	Title:       "Proposta Comercial Q2.pdf",
	ExternalID:  "doc-2026-042",
	ExternalURL: "https://example.com/arquivos/proposta-q2.pdf",
	Filetype:    "pdf",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.AddStar

Marca uma mensagem, canal, arquivo ou comentário de arquivo com estrela na conta autenticada, guardando o item na lista pessoal de salvos sem notificar outras pessoas.

**Quando usar:** Quando uma automação pessoal destaca mensagens prioritárias de clientes ou aprovações pendentes para revisão posterior na lista de itens salvos do usuário.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AddStar(ctx context.Context, in AddStarParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.File` | `string` | Não | Identificador do arquivo que será salvo nos favoritos. |
| `in.Channel` | `string` | Não | Código do canal a favoritar ou onde está a mensagem escolhida. |
| `in.Timestamp` | `string` | Não | Marca temporal da mensagem específica a favoritar dentro do canal informado. |
| `in.FileComment` | `string` | Não | Identificador do comentário em arquivo que receberá a estrela. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a confirmação do Slack de que o item recebeu a estrela, o identificador de log no Composio e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O item não foi encontrado, já está marcado com estrela ou nenhum identificador válido foi informado. Confirme se o canal, timestamp ou arquivo ainda existem.
- `composio.ErrWriteResponseUnreadable`: A resposta não pôde ser lida após o envio. Confira os itens com estrela da conta antes de repetir a marcação.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.AddStar(ctx, slack.AddStarParams{
	Channel:   "C01EXEMPLO",
	Timestamp: "1710000000.000100",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ArchiveConversation

Arquiva um canal público ou privado no Slack, bloqueando novas mensagens e removendo-o da lista ativa, enquanto preserva o histórico para consulta de quem tinha acesso.

**Quando usar:** Ao encerrar um projeto, campanha ou sala de incidente depois que a entrega foi concluída e o histórico precisa ficar somente leitura para consulta futura.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ArchiveConversation(ctx context.Context, in ArchiveConversationParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Channel` | `string` | Não | Código do canal ou conversa que será arquivada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a confirmação do Slack de que a conversa foi arquivada, o identificador de log no Composio e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O canal já está arquivado, é o canal geral do workspace ou a conta não tem permissão para arquivá-lo. Verifique o ID do canal e o papel da conta.
- `composio.ErrWriteResponseUnreadable`: A resposta do arquivamento ficou ilegível. Consulte as informações do canal para confirmar se ele já aparece como arquivado antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.ArchiveConversation(ctx, slack.ArchiveConversationParams{
	Channel: "C01EXEMPLO",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CloseDM

Fecha uma conversa direta individual ou em grupo na barra lateral da conta autenticada, sem apagar o histórico nem fechar a conversa para os demais participantes.

**Quando usar:** Para limpar a barra lateral de uma conta de atendimento ou automação depois de concluir conversas diretas pontuais com colaboradores.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CloseDM(ctx context.Context, in CloseDMParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Channel` | `string` | Sim | Identificador da conversa direta ou multipessoa que será fechada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o status retornado pelo Slack indicando se a conversa foi fechada ou já estava fechada, além do identificador de log no Composio e da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O ID informado não corresponde a uma conversa direta acessível pela conta ou o canal não existe. Confirme se o ID começa com D ou G e pertence a uma DM.
- `composio.ErrWriteResponseUnreadable`: Não foi possível ler a resposta do fechamento da DM. Verifique a lista de conversas abertas antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.CloseDM(ctx, slack.CloseDMParams{
	Channel: "D01EXEMPLO",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CompleteExternalFileUpload

Conclui o envio de um ou mais arquivos previamente reservados e os publica no canal, mensagem direta ou thread informados (ou mantém o arquivo privado se nenhum destino for passado); a publicação não pode ser desfeita automaticamente.

**Quando usar:** Na etapa final de um envio externo de arquivo, logo depois de transferir os bytes para a URL reservada, para tornar o relatório ou anexo visível na conversa escolhida.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CompleteExternalFileUpload(ctx context.Context, in CompleteExternalFileUploadParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Files` | `[]json.RawMessage` | Não | Lista com os identificadores reservados dos arquivos e seus títulos opcionais. |
| `in.Blocks` | `[]json.RawMessage` | Não | Blocos estruturados do Block Kit usados na mensagem de compartilhamento quando não há comentário simples. |
| `in.Channels` | `string` | Não | Lista separada por vírgula com até cem códigos de canais ou usuários para compartilhar os arquivos. |
| `in.ThreadTs` | `string` | Não | Marca temporal da mensagem pai quando os arquivos devem sair como resposta em uma thread. |
| `in.ChannelID` | `string` | Não | Canal único onde os arquivos serão publicados; se omitido, eles permanecem privados. |
| `in.InitialComment` | `string` | Não | Mensagem introdutória publicada junto com os arquivos compartilhados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve os dados dos arquivos finalizados no Slack, o identificador de log no Composio e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: Algum ID de arquivo reservado expirou, o upload dos bytes não foi concluído ou a conta não pode publicar no canal de destino. Verifique a reserva do arquivo e o acesso ao canal.
- `composio.ErrWriteResponseUnreadable`: A confirmação da publicação do arquivo não pôde ser lida. Como o envio pode já ter aparecido no canal, confira a conversa no Slack antes de finalizar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.CompleteExternalFileUpload(ctx, slack.CompleteExternalFileUploadParams{
	Files: []json.RawMessage{
		json.RawMessage(`{"id":"F01EXEMPLO","title":"Fechamento.pdf"}`),
	},
	ChannelID:      "C01EXEMPLO",
	InitialComment: "Segue o fechamento mensal.",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.ConvertChannelToPrivate

Transforma um canal público em canal privado de forma irreversível; os membros atuais continuam com acesso ao histórico e às mensagens, mas novas entradas passam a exigir convite.

**Quando usar:** Quando um canal criado como público passa a tratar de dados sensíveis de cliente, jurídico ou folha de pagamento e precisa restringir o acesso imediatamente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ConvertChannelToPrivate(ctx context.Context, in ConvertChannelToPrivateParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `string` | Não | Nome opcional atribuído durante a conversão do canal. |
| `in.ChannelID` | `string` | Sim | Código do canal público que passará a ser privado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a confirmação do Slack sobre a conversão do canal, o identificador de log no Composio e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O canal já é privado, não foi encontrado ou a conta não tem privilégio administrativo para alterar a visibilidade. Confira o tipo atual do canal e os escopos da conta.
- `composio.ErrWriteResponseUnreadable`: A resposta da conversão voltou ilegível. Consulte o canal no Slack para checar se ele já passou a privado antes de acionar outra tentativa.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.ConvertChannelToPrivate(ctx, slack.ConvertChannelToPrivateParams{
	ChannelID: "C01EXEMPLO",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateCanvas

Cria um novo Documento colaborativo independente no Slack com título e conteúdo inicial; se associado a um canal, fica visível aos membros dele, e sem canal nasce restrito à conta criadora até ser compartilhado.

**Quando usar:** Ao gerar automaticamente atas de reunião, checklists de onboarding ou resumos semanais estruturados para consulta da equipe dentro do Slack.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateCanvas(ctx context.Context, in CreateCanvasParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Title` | `string` | Não | Título exibido no topo do canvas criado. |
| `in.ChannelID` | `string` | Não | Código opcional do canal associado ao novo canvas. |
| `in.DocumentContent` | `json.RawMessage` | Não | Conteúdo inicial do canvas no formato de documento estruturado do Slack. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o identificador do novo Canvas criado pelo Slack, o identificador de log no Composio e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O formato do conteúdo do documento é inválido ou a conta não tem permissão para criar Canvas no workspace. Revise a estrutura do JSON de conteúdo e os escopos do app.
- `composio.ErrWriteResponseUnreadable`: A resposta da criação do Canvas não pôde ser lida. Confira se o documento já foi criado na conta antes de disparar uma duplicata.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.CreateCanvas(ctx, slack.CreateCanvasParams{
	Title:           "Checklist de onboarding",
	DocumentContent: json.RawMessage(`{"type":"markdown","markdown":"# Primeiros passos\n- Configurar acessos"}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.CreateChannel

Cria um novo canal no espaço de trabalho do Slack, público para toda a equipe por padrão ou privado quando configurado, colocando a conta criadora como primeiro membro.

**Quando usar:** No provisionamento automático de um canal dedicado assim que um novo cliente fecha contrato ou um incidente operacional é aberto.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateChannel(ctx context.Context, in CreateChannelParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `string` | Sim | Nome único do canal em letras minúsculas, sem espaços ou pontos e com até 80 caracteres. |
| `in.TeamID` | `string` | Não | Identificador do workspace onde o canal será criado. |
| `in.IsPrivate` | `*bool` | Não | Indica se o novo canal deve nascer privado em vez de público. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve os dados do canal recém-criado (incluindo o ID do canal), o identificador de log no Composio e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: Já existe um canal com esse nome, o nome contém caracteres não permitidos ou a conta não pode criar canais. Use letras minúsculas, números ou hífens e confira as permissões.
- `composio.ErrWriteResponseUnreadable`: O canal pode ter sido criado sem retorno legível. Pesquise o nome do canal no workspace antes de tentar criar outro.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
privado := true
res, _, err := client.CreateChannel(ctx, slack.CreateChannelParams{
	Name:      "projeto-apollo",
	IsPrivate: &privado,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.CreateChannelCanvas

Cria o Documento colaborativo principal vinculado a um canal específico do Slack, ficando disponível na aba de Documento colaborativo para todos os membros daquele canal público ou privado.

**Quando usar:** Logo após criar o canal de um squad ou cliente, para deixar fixado um guia de boas-vindas com contatos, links e combinados do time.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateChannelCanvas(ctx context.Context, in CreateChannelCanvasParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Title` | `string` | Não | Título opcional exibido no cabeçalho do canvas do canal. |
| `in.ChannelID` | `string` | Sim | Código do canal que será dono do canvas e o exibirá na aba dedicada. |
| `in.DocumentContent` | `json.RawMessage` | Não | Conteúdo inicial em Markdown para preencher o canvas do canal. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o identificador do Canvas do canal criado no Slack, o identificador de log no Composio e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O canal já possui um Canvas principal, o ID do canal é inválido ou faltam permissões de escrita. Confira se o canal já tem Canvas e se a conta participa dele.
- `composio.ErrWriteResponseUnreadable`: Não foi possível ler a resposta da criação do Canvas do canal. Verifique a aba de Canvas do canal antes de repetir a operação.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.CreateChannelCanvas(ctx, slack.CreateChannelCanvasParams{
	ChannelID:       "C01EXEMPLO",
	Title:           "Guia do canal",
	DocumentContent: json.RawMessage(`{"type":"markdown","markdown":"## Combinados da equipe"}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.CreateEnterpriseChannel

Cria um canal pela camada administrativa do Slack organização corporativa, podendo vinculá-lo a um espaço de trabalho específico ou disponibilizá-lo para toda a organização, como público ou privado.

**Quando usar:** Quando a equipe de TI ou governança cria canais corporativos oficiais que precisam aparecer em múltiplos workspaces de uma organização Enterprise Grid.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateEnterpriseChannel(ctx context.Context, in CreateEnterpriseChannelParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `string` | Sim | Nome escolhido para identificar o novo canal. |
| `in.TeamID` | `string` | Não | Código do workspace onde o canal será hospedado. |
| `in.OrgWide` | `*bool` | Não | Permite disponibilizar o canal para toda a organização Enterprise quando verdadeiro. |
| `in.IsPrivate` | `bool` | Sim | Define se o canal será privado (verdadeiro) ou público (falso). |
| `in.Description` | `string` | Não | Resumo opcional explicando o propósito do canal. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o identificador e os dados do canal Enterprise criado, o identificador de log no Composio e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O nome do canal já está em uso, o TeamID é obrigatório quando o canal não é org-wide ou a conta não tem privilégios de administração Enterprise. Ajuste os parâmetros e valide as permissões.
- `composio.ErrWriteResponseUnreadable`: A resposta da criação administrativa voltou ilegível. Busque o canal na organização Enterprise antes de reenviar a criação.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.CreateEnterpriseChannel(ctx, slack.CreateEnterpriseChannelParams{
	Name:        "comunicados-gerais",
	TeamID:      "T01EXEMPLO",
	IsPrivate:   false,
	Description: "Avisos oficiais da diretoria",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.CreateEnterpriseTeam

Cria um novo espaço de trabalho dentro de uma organização Slack organização corporativa, configurando nome, domínio próprio, descrição e política de descoberta pelos colaboradores.

**Quando usar:** Ao abrir uma nova filial, marca ou departamento independente dentro da estrutura Enterprise Grid da empresa com governança centralizada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateEnterpriseTeam(ctx context.Context, in CreateEnterpriseTeamParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.TeamName` | `string` | Sim | Nome de exibição do novo workspace no Slack. |
| `in.TeamDomain` | `string` | Sim | Subdomínio exclusivo usado no endereço web do workspace. |
| `in.TeamDescription` | `string` | Não | Descrição curta sobre o objetivo ou a equipe do novo workspace. |
| `in.TeamDiscoverability` | `string` | Não | Regra de visibilidade que controla quem pode encontrar e solicitar entrada no workspace. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o ID do novo workspace criado na organização, o identificador de log no Composio e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O domínio escolhido já está em uso, a opção de descoberta é inválida ou a conta não é administradora da organização Enterprise. Revise o subdomínio e o perfil administrativo.
- `composio.ErrWriteResponseUnreadable`: Não houve resposta legível após o pedido de criação do workspace. Liste os workspaces da organização antes de tentar criar o domínio novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.CreateEnterpriseTeam(ctx, slack.CreateEnterpriseTeamParams{
	TeamName:        "Operacoes Sul",
	TeamDomain:      "operacoes-sul",
	TeamDescription: "Workspace da equipe regional",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.CreateReminder

Agenda um lembrete disparado pelo Slackbot no momento especificado para o usuário autenticado ou para outro membro indicado, visível apenas para o destinatário.

**Quando usar:** Para avisar automaticamente um vendedor ou analista sobre o prazo de retorno de uma proposta ou acompanhamento de tarefa pendente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateReminder(ctx context.Context, in CreateReminderParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Text` | `string` | Sim | Mensagem que o Slack exibirá quando o lembrete disparar. |
| `in.Time` | `string` | Sim | Data, hora ou expressão temporal indicando quando o lembrete deve ocorrer. |
| `in.User` | `string` | Não | Identificador da pessoa que receberá a notificação do lembrete. |
| `in.TeamID` | `string` | Não | Código do workspace onde o lembrete será registrado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve os dados do lembrete agendado (como ID e horário previsto), o identificador de log no Composio e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O formato de horário não foi entendido pelo Slack, a data está no passado ou o usuário destinatário não existe. Ajuste o campo Time e confirme o ID do usuário.
- `composio.ErrWriteResponseUnreadable`: A confirmação do agendamento voltou ilegível. Consulte os lembretes ativos da conta antes de criar outro aviso igual.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.CreateReminder(ctx, slack.CreateReminderParams{
	Text: "Revisar contrato de Ana",
	Time: "in 30 minutes",
	User: "U01EXEMPLO",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.CreateSlackList

Cria uma nova Slack List estruturada no espaço de trabalho, do zero, em modo de tarefas ou clonando a estrutura de uma lista existente, acessível conforme as permissões configuradas depois.

**Quando usar:** Ao iniciar um ciclo de trabalho ou lançamento de produto e montar uma tabela de controle de tarefas diretamente no Slack para o time acompanhar.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateSlackList(ctx context.Context, in CreateSlackListParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `string` | Sim | Título principal da nova Slack List. |
| `in.Schema` | `[]json.RawMessage` | Não | Definições das colunas e tipos de campo que compõem a lista. |
| `in.TodoMode` | `*bool` | Não | Ativa o modo de tarefas com colunas prontas de responsável, prazo e conclusão. |
| `in.CopyFromListID` | `string` | Não | Código de uma lista existente usada como modelo de estrutura. |
| `in.DescriptionBlocks` | `json.RawMessage` | Não | Texto formatado exibido logo abaixo do título para explicar o uso da lista. |
| `in.IncludeCopiedListRecords` | `*bool` | Não | Quando verdadeiro junto com a cópia de outra lista, traz também os itens já cadastrados nela. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve os metadados e o identificador da Slack List criada, além do identificador de log no Composio e da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A definição de colunas tem erro de formato, a lista de origem para cópia não existe ou a conta não tem permissão para criar Slack Lists. Revise o esquema e os escopos.
- `composio.ErrWriteResponseUnreadable`: A resposta da criação da lista não pôde ser lida. Confirme no Slack se a lista já aparece antes de disparar outra criação.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
modoTarefas := true
res, _, err := client.CreateSlackList(ctx, slack.CreateSlackListParams{
	Name:     "Entregas da semana",
	TodoMode: &modoTarefas,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.CreateSlackListItem

Insere um novo item (ou subtarefa ligada a um item existente) em uma Slack List, ficando visível para todas as pessoas e canais que têm acesso àquela lista.

**Quando usar:** Quando um formulário interno ou alerta operacional cria uma nova demanda e precisa registrar a linha automaticamente no quadro de acompanhamento da equipe no Slack.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateSlackListItem(ctx context.Context, in CreateSlackListItemParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ListID` | `string` | Sim | Código da Slack List onde o novo item será inserido. |
| `in.InitialFields` | `[]json.RawMessage` | Não | Valores iniciais das colunas preenchidos na nova linha da lista. |
| `in.ParentItemID` | `string` | Não | Identificador de uma linha existente para cadastrar o novo item como subtarefa dela. |
| `in.DuplicatedItemID` | `string` | Não | Identificador de um item existente na mesma lista cujos dados serão copiados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve os dados do item recém-criado na lista (com seu ID e campos preenchidos), o identificador de log no Composio e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A lista não foi encontrada, algum campo inicial não corresponde às colunas da lista ou faltam permissões de escrita. Conferir o ListID e os identificadores de coluna.
- `composio.ErrWriteResponseUnreadable`: A resposta da inclusão do item ficou ilegível. Liste os itens da Slack List antes de cadastrar a mesma linha novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.CreateSlackListItem(ctx, slack.CreateSlackListItemParams{
	ListID: "F01LISTAEXEMPLO",
	InitialFields: []json.RawMessage{
		json.RawMessage(`{"column_id":"Col01","rich_text":[{"type":"rich_text","elements":[{"type":"rich_text_section","elements":[{"type":"text","text":"Revisar proposta"}]}]}]}`),
	},
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.CreateUserGroup

Cria um grupo de usuários no espaço de trabalho com apelido de menção (como @plantao), permitindo notificar vários membros ao mesmo tempo e associar canais padrão ao grupo.

**Quando usar:** Ao estruturar uma nova equipe de plantão, comitê ou squad para que qualquer pessoa possa mencionar o grupo inteiro em canais sem listar cada membro individualmente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateUserGroup(ctx context.Context, in CreateUserGroupParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `string` | Sim | Nome único exibido para identificar o grupo de usuários. |
| `in.Handle` | `string` | Não | Identificador único usado nas menções com arroba dentro das mensagens. |
| `in.TeamID` | `string` | Não | Código do workspace onde o grupo será criado. |
| `in.Channels` | `string` | Não | Códigos de canais padrão separados por vírgula sugeridos ao mencionar ou convidar o grupo. |
| `in.Description` | `string` | Não | Texto curto explicando quem faz parte do grupo ou qual função ele desempenha. |
| `in.IncludeCount` | `*bool` | Não | Quando verdadeiro, inclui na resposta a quantidade total de pessoas no grupo. |
| `in.EnableSection` | `*bool` | Não | Configura o grupo para aparecer como uma seção própria na barra lateral dos membros. |
| `in.AdditionalChannels` | `string` | Não | Códigos de canais separados por vírgula aos quais o grupo pode adicionar membros sob demanda. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve os dados do grupo de usuários criado (incluindo o ID do grupo), o identificador de log no Composio e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O nome ou o apelido de menção já está em uso, ou o plano e as permissões da conta não permitem criar grupos de usuários. Escolha outro identificador e verifique os escopos.
- `composio.ErrWriteResponseUnreadable`: Não foi possível ler a confirmação da criação do grupo. Consulte os grupos de usuários do workspace antes de tentar criar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.CreateUserGroup(ctx, slack.CreateUserGroupParams{
	Name:        "Plantao Infra",
	Handle:      "plantao-infra",
	Description: "Equipe de resposta a incidentes",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.CustomizeURLUnfurl

Substitui ou enriquece o cartão de pré-visualização de links compartilhados em uma mensagem (visível para quem lê a conversa) ou exibe um convite efêmero de autenticação visível só para quem colou o link.

**Quando usar:** Quando um colaborador cola no Slack o link de um chamado, contrato ou pedido interno e o app exibe automaticamente status, responsável e resumo direto na conversa.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CustomizeURLUnfurl(ctx context.Context, in CustomizeURLUnfurlParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Ts` | `string` | Não | Marca temporal da mensagem que contém os links a expandir. |
| `in.Source` | `string` | Não | Origem do link, podendo ser o campo de digitação (composer) ou o histórico da conversa. |
| `in.Channel` | `string` | Não | Código do canal, grupo privado ou conversa direta onde o link apareceu. |
| `in.Unfurls` | `string` | Não | Mapa em JSON ligando cada URL ao conteúdo personalizado de blocos ou anexos. |
| `in.Metadata` | `string` | Não | Objeto JSON com entidades estruturadas de Work Objects associadas ao link. |
| `in.UnfurlID` | `string` | Não | Identificador interno do evento de pré-visualização gerado pelo Slack. |
| `in.UserAuthURL` | `string` | Não | Endereço codificado em URL para onde a pessoa é enviada ao autenticar o aplicativo. |
| `in.UserAuthBlocks` | `string` | Não | Array JSON codificado em URL com blocos efêmeros convidando a pessoa a autenticar o aplicativo. |
| `in.UserAuthMessage` | `string` | Não | Texto efêmero exibido para orientar a autenticação do usuário antes de mostrar a prévia. |
| `in.UserAuthRequired` | `*bool` | Sim | Sinaliza que o domínio exige autenticação prévia do usuário no aplicativo para exibir o cartão. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a confirmação do Slack de que o cartão personalizado foi aplicado à mensagem, além do identificador de log no Composio e da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A mensagem não foi encontrada, o JSON do campo Unfurls está malformado ou o domínio do link não está habilitado para unfurl no app. Verifique o canal, o timestamp e o JSON enviado.
- `composio.ErrWriteResponseUnreadable`: A resposta da personalização do link voltou ilegível. Olhe a mensagem no Slack para ver se o cartão já foi exibido antes de reenviar.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.CustomizeURLUnfurl(ctx, slack.CustomizeURLUnfurlParams{
	Channel: "C01EXEMPLO",
	Ts:      "1710000000.000100",
	Unfurls: `{"https://example.com/chamado/42":{"text":"Chamado #42 em atendimento"}}`,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteCanvas

Exclui permanentemente um Documento colaborativo do Slack, removendo o documento e todo o seu conteúdo para todos os colaboradores que tinham acesso, sem possibilidade de recuperação.

**Quando usar:** Ao descartar um rascunho obsoleto ou remover um documento temporário que não deve mais ficar acessível nem pesquisável no workspace.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteCanvas(ctx context.Context, in DeleteCanvasParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.CanvasID` | `string` | Sim | Identificador único do canvas que será removido. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a confirmação do Slack de que o Canvas foi removido, o identificador de log no Composio e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Canvas não existe, já foi excluído ou a conta não tem permissão para apagá-lo. Confirme o CanvasID e se a conta é proprietária ou administradora.
- `composio.ErrWriteResponseUnreadable`: A confirmação da exclusão ficou ilegível. Consulte se o Canvas ainda abre no Slack antes de acionar nova tentativa.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.DeleteCanvas(ctx, slack.DeleteCanvasParams{
	CanvasID: "F01CANVASEXEMPLO",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteChannel

Apaga de vez um canal público ou privado do espaço de trabalho, removendo o histórico inteiro para todos os participantes sem possibilidade de recuperação.

**Quando usar:** Indicado ao encerrar de forma definitiva um canal temporário de teste ou de incidente que não deve permanecer nem arquivado no histórico da empresa.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteChannel(ctx context.Context, in DeleteChannelParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ChannelID` | `string` | Sim | Código do canal que será apagado definitivamente. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado retornado pela execução no Composio com a confirmação do Slack, os metadados da resposta HTTP e um possível erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.DeleteChannel(ctx, slack.DeleteChannelParams{
	ChannelID: "C01EXEMPLO99",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.DeleteFile

Exclui permanentemente um arquivo armazenado no espaço de trabalho; depois da remoção, nenhum membro do Slack consegue mais abrir ou baixar esse anexo.

**Quando usar:** Útil em rotinas de limpeza de documentos antigos ou quando um anexo sigiloso foi enviado por engano e precisa sair do ambiente imediatamente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteFile(ctx context.Context, in DeleteFileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.File` | `string` | Sim | Identificador do arquivo que será apagado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve os dados de confirmação devolvidos pelo Slack, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.DeleteFile(ctx, slack.DeleteFileParams{
	File: "F01EXEMPLO99",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.DeleteFileComment

Remove em definitivo um comentário específico publicado em um arquivo do Slack, retirando o texto da visualização de quem acessa o documento.

**Quando usar:** Serve para apagar anotações desatualizadas ou comentários postados por automações que não fazem mais sentido no arquivo compartilhado.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteFileComment(ctx context.Context, in DeleteFileCommentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Identificador único do comentário a remover. |
| `in.File` | `string` | Sim | Identificador do arquivo que contém o comentário. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o retorno estruturado da execução com a confirmação da exclusão, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.DeleteFileComment(ctx, slack.DeleteFileCommentParams{
	ID:   "Fc01EXEMPLO9",
	File: "F01EXEMPLO99",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.DeleteMessage

Apaga permanentemente uma mensagem de um canal público, grupo privado ou conversa direta; ela some para todos os participantes da conversa.

**Quando usar:** Use para retirar alertas duplicados, corrigir avisos enviados com dados errados ou limpar postagens temporárias de bots em um canal.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteMessage(ctx context.Context, in DeleteMessageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Ts` | `string` | Não | Marca temporal exata da mensagem que será removida. |
| `in.AsUser` | `*bool` | Não | Opção legada de aplicativos clássicos para executar a exclusão em nome do usuário autenticado. |
| `in.Channel` | `string` | Não | Código do canal, grupo privado ou conversa direta onde a mensagem está. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da ferramenta com a confirmação do canal e da marca temporal removida, a resposta HTTP do Composio e um possível erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.DeleteMessage(ctx, slack.DeleteMessageParams{
	Channel: "C01EXEMPLO99",
	Ts:      "1700000000.000100",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.DeleteMultipleSlackListItems

Exclui várias linhas de uma lista do Slack em uma única chamada, removendo definitivamente esses registros para todos que têm acesso à lista.

**Quando usar:** Recomendado ao limpar em lote tarefas concluídas, itens importados em duplicidade ou registros expirados de um quadro mantido no Slack.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteMultipleSlackListItems(ctx context.Context, in DeleteMultipleSlackListItemsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.IDs` | `[]string` | Sim | Lista com os identificadores das linhas que serão removidas. |
| `in.ListID` | `string` | Sim | Código da Slack List que contém os itens escolhidos. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da execução em lote vindo do Slack, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.DeleteMultipleSlackListItems(ctx, slack.DeleteMultipleSlackListItemsParams{
	ListID: "F01LISTA999",
	IDs:    []string{"Rec01EXEMPLO1", "Rec01EXEMPLO2"},
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.DeleteReminder

Remove definitivamente um lembrete cadastrado no Slack, impedindo que a notificação seja disparada para o destinatário configurado.

**Quando usar:** Chame quando uma tarefa já foi resolvida antes do prazo ou um agendamento de acompanhamento deixou de ser necessário.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteReminder(ctx context.Context, in DeleteReminderParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.TeamID` | `string` | Não | Código do workspace ao qual o lembrete pertence. |
| `in.Reminder` | `string` | Sim | Identificador único do lembrete a excluir. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a confirmação retornada pela execução da ferramenta, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.DeleteReminder(ctx, slack.DeleteReminderParams{
	Reminder: "Rm01EXEMPLO9",
	TeamID:   "T01EXEMPLO99",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.DeleteScheduledMessage

Cancela definitivamente uma mensagem agendada antes do horário de envio, evitando que ela seja publicada no canal ou na conversa direta.

**Quando usar:** Ideal para abortar comunicados programados quando houve mudança de plano, adiamento de lançamento ou correção no conteúdo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteScheduledMessage(ctx context.Context, in DeleteScheduledMessageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.AsUser` | `*bool` | Não | Quando verdadeiro, exclui o agendamento como o usuário autenticado usando o escopo correspondente. |
| `in.Channel` | `string` | Sim | Código do canal ou conversa direta onde a mensagem estava programada. |
| `in.ScheduledMessageID` | `string` | Sim | Identificador único devolvido no momento em que a mensagem foi agendada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado retornado pelo Composio confirmando o cancelamento, a resposta HTTP e um possível erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.DeleteScheduledMessage(ctx, slack.DeleteScheduledMessageParams{
	Channel:            "C01EXEMPLO99",
	ScheduledMessageID: "Q01AGENDADO9",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.DeleteSlackListAccess

Revoga a permissão de compartilhamento de uma lista do Slack para os usuários ou canais informados, retirando o acesso deles ao conteúdo.

**Quando usar:** Apropriado ao encerrar a participação de pessoas ou equipes em um projeto e restringir quem continua enxergando a lista.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteSlackListAccess(ctx context.Context, in DeleteSlackListAccessParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ListID` | `string` | Sim | Código da Slack List cujas permissões serão retiradas. |
| `in.UserIDs` | `[]string` | Não | Lista de identificadores dos usuários que deixarão de ter acesso à lista. |
| `in.ChannelIDs` | `[]string` | Não | Lista de códigos dos canais que perderão acesso à lista. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o retorno da execução confirmando a retirada de acesso, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.DeleteSlackListAccess(ctx, slack.DeleteSlackListAccessParams{
	ListID:     "F01LISTA999",
	UserIDs:    []string{"U01EXEMPLO1"},
	ChannelIDs: []string{"C01EXEMPLO99"},
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.DeleteSlackListItem

Exclui uma única linha de uma lista do Slack de forma permanente, removendo o registro da visualização de todos os colaboradores com acesso.

**Quando usar:** Use ao descartar um cartão, pedido ou pendência isolada diretamente a partir de uma automação ligada ao seu fluxo interno.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteSlackListItem(ctx context.Context, in DeleteSlackListItemParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Identificador da linha que será removida. |
| `in.ListID` | `string` | Sim | Código da Slack List que guarda o item. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da ferramenta com a confirmação da remoção, a resposta HTTP do Composio e um possível erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.DeleteSlackListItem(ctx, slack.DeleteSlackListItemParams{
	ListID: "F01LISTA999",
	ID:     "Rec01EXEMPLO1",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.DeleteUserProfilePhoto

Remove em definitivo a foto de perfil da conta autenticada no Slack, fazendo o avatar voltar ao padrão para todos no espaço de trabalho.

**Quando usar:** Útil ao resetar a imagem de uma conta conectada antes de aplicar uma nova identidade visual ou desativar um perfil de integração.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteUserProfilePhoto(ctx context.Context, in DeleteUserProfilePhotoParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in` | `DeleteUserProfilePhotoParams` | Sim | Estrutura de entrada sem campos obrigatórios, enviada vazia para acionar a remoção da foto do usuário autenticado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da execução confirmando a remoção da foto, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.DeleteUserProfilePhoto(ctx, slack.DeleteUserProfilePhotoParams{})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.DisableUserGroup

Desativa um grupo de usuários no espaço de trabalho, removendo o atalho de menção coletiva até que o grupo seja reativado novamente.

**Quando usar:** Aplique quando uma frente de trabalho ou escala de plantão termina e você quer impedir menções ao grupo sem apagar o cadastro dele.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DisableUserGroup(ctx context.Context, in DisableUserGroupParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.TeamID` | `string` | Não | Código do workspace onde o grupo está cadastrado. |
| `in.Usergroup` | `string` | Sim | Identificador único do grupo de usuários que será desativado. |
| `in.IncludeCount` | `*bool` | Não | Quando verdadeiro, devolve a contagem de membros do grupo na resposta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve os dados atualizados do grupo desativado no resultado da ferramenta, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
includeCount := true
res, _, err := client.DisableUserGroup(ctx, slack.DisableUserGroupParams{
	Usergroup:    "S01GRUPO999",
	IncludeCount: &includeCount,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.DownloadFile

Aciona a ferramenta de download do Slack pelo Composio e gera um endereço público temporário para obter o arquivo; qualquer pessoa com esse link pode visualizar o conteúdo até a revogação.

**Quando usar:** Use apenas quando precisar inspecionar os metadados brutos do arquivo e a URL de transferência diretamente, ciente da exposição temporária gerada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DownloadFile(ctx context.Context, in DownloadFileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.File` | `string` | Sim | Identificador do arquivo do Slack que será baixado. |
| `in.Page` | `*int64` | Não | Número da página de comentários solicitada. |
| `in.Count` | `*int64` | Não | Quantidade de comentários retornados por página na consulta do arquivo. |
| `in.Limit` | `*int64` | Não | Número máximo de comentários incluídos na resposta. |
| `in.Cursor` | `string` | Não | Marcador de paginação usado para buscar a próxima página de comentários. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado bruto contendo os metadados do arquivo e o endereço de download, a resposta HTTP do Composio e um possível erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
limit := int64(20)
res, _, err := client.DownloadFile(ctx, slack.DownloadFileParams{
	File:  "F01EXEMPLO99",
	Limit: &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.DownloadTo

Baixa um arquivo do Slack em fluxo contínuo para o destino informado; a operação cria um link público temporário no Slack, exige confirmação explícita dessa exposição e recomenda revogar o compartilhamento público ao terminar.

**Quando usar:** Preferível ao download bruto quando você quer gravar os bytes diretamente em um arquivo local ou buffer em memória com controle de tempo limite de inatividade.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DownloadTo(ctx context.Context, req DownloadFileRequest, dst io.Writer) (DownloadFileResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.FileID` | `string` | Não | Identificador do arquivo no Slack que deve ser transferido. |
| `req.AllowPublicURL` | `bool` | Não | Confirmação explícita obrigatória de que o arquivo receberá uma URL pública temporária durante o download. |
| `dst` | `io.Writer` | Sim | Escritor de destino onde os bytes do arquivo baixado serão gravados em fluxo. |

**Retorno:** `(DownloadFileResult, error)`. Devolve os metadados do arquivo baixado (identificador, nome, tipo de mídia, quantidade exata de bytes gravados e registro bruto) e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `FileID` | `string` | Identificador do arquivo do Slack que foi baixado. |
| `Filename` | `string` | Nome original do arquivo informado pelo Slack, quando disponível. |
| `Mimetype` | `string` | Tipo MIME do arquivo informado pelo Slack, quando presente. |
| `BytesWritten` | `int64` | Quantidade exata de bytes gravados no destino de saída. |
| `LogID` | `string` | Identificador do registro de execução gerado pelo Composio. |
| `Raw` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta de download do Slack. |

**Erros para tratar:**

- `ErrPublicExposureRequired`: A permissão explícita para gerar endereço público temporário não foi marcada como verdadeira antes de iniciar a transferência.
- `ErrUnrecognizedResponse`: A resposta do Slack chegou em formato inesperado ou sem endereço de download válido para buscar o conteúdo.
- `ErrIncompleteDownload`: A transferência terminou com menos bytes do que o tamanho anunciado pelo servidor; descarte o conteúdo parcial e tente de novo.
- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
var buf bytes.Buffer
res, err := client.DownloadTo(ctx, slack.DownloadFileRequest{
	FileID:         "F01EXEMPLO99",
	AllowPublicURL: true,
}, &buf)
if err != nil {
	return err
}
fmt.Println(res.FileID, res.BytesWritten, buf.Len())
```

### Client.EditCanvas

Altera o título ou o conteúdo de um documento colaborativo do Slack, atualizando o documento colaborativo para todas as pessoas e canais que têm acesso a ele.

**Quando usar:** Indicado para manter notas de reunião, runbooks ou painéis de status sincronizados automaticamente com dados do seu sistema.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) EditCanvas(ctx context.Context, in EditCanvasParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.CanvasID` | `string` | Sim | Identificador único do canvas que será editado. |
| `in.Operation` | `string` | Não | Tipo de alteração aplicada ao canvas, como substituir todo o texto ou inserir após uma seção. |
| `in.SectionID` | `string` | Não | Identificador da seção específica usada como alvo em edições parciais. |
| `in.TitleContent` | `json.RawMessage` | Não | Novo título do canvas enviado em formato Markdown. |
| `in.DocumentContent` | `json.RawMessage` | Não | Conteúdo no formato de documento do Slack a inserir ou substituir no canvas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a confirmação da edição no resultado da execução, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.EditCanvas(ctx, slack.EditCanvasParams{
	CanvasID:        "F01CANVAS99",
	Operation:       "replace",
	DocumentContent: json.RawMessage(`{"type":"markdown","markdown":"# Pauta atualizada\nResumo da semana."}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.EnableFilePublicSharing

Ativa o compartilhamento externo de um arquivo do Slack e gera um endereço público acessível por qualquer pessoa fora do espaço de trabalho que receber o link.

**Quando usar:** Use quando precisar distribuir um relatório, comprovante ou material do Slack para clientes ou sistemas externos sem exigir login no workspace.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) EnableFilePublicSharing(ctx context.Context, in EnableFilePublicSharingParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.File` | `string` | Sim | Identificador do arquivo que terá o acesso público habilitado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve os dados do arquivo com o endereço público gerado, a resposta HTTP do Composio e um possível erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.EnableFilePublicSharing(ctx, slack.EnableFilePublicSharingParams{
	File: "F01EXEMPLO99",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.EnableUserGroup

Reativa um grupo de usuários que estava desabilitado no espaço de trabalho, devolvendo a possibilidade de mencionar todos os integrantes pelo atalho do grupo.

**Quando usar:** Serve para recolocar em operação uma equipe sazonal, um comitê ou uma escala de atendimento que voltou a ficar ativa.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) EnableUserGroup(ctx context.Context, in EnableUserGroupParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.TeamID` | `string` | Não | Código do workspace onde o grupo existe. |
| `in.Usergroup` | `string` | Sim | Identificador único do grupo de usuários que voltará a ficar ativo. |
| `in.IncludeCount` | `*bool` | Não | Quando verdadeiro, retorna também a quantidade atual de membros do grupo. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve os detalhes do grupo reativado no resultado da ferramenta, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
includeCount := true
res, _, err := client.EnableUserGroup(ctx, slack.EnableUserGroupParams{
	Usergroup:    "S01GRUPO999",
	IncludeCount: &includeCount,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.EndCall

Encerra definitivamente uma chamada registrada no Slack, atualizando o status dela no canal para todos os participantes e registrando a duração informada.

**Quando usar:** Chame assim que a reunião externa terminar para fechar o cartão da chamada no Slack e manter o histórico preciso.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) EndCall(ctx context.Context, in EndCallParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Identificador único da chamada devolvido quando ela foi iniciada. |
| `in.Duration` | `*int64` | Não | Tempo total da chamada em segundos, informado opcionalmente no encerramento. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a confirmação de encerramento retornada pelo Slack, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
duration := int64(1800)
res, _, err := client.EndCall(ctx, slack.EndCallParams{
	ID:       "R01CHAMADA9",
	Duration: &duration,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.EndDND

Encerra imediatamente o modo não perturbe da conta autenticada, voltando a liberar alertas e notificações no Slack.

**Quando usar:** Útil ao automatizar a retomada do expediente ou encerrar uma janela de foco programada antes do horário previsto.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) EndDND(ctx context.Context, in EndDNDParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in` | `EndDNDParams` | Sim | Estrutura de entrada sem campos, usada apenas para disparar o encerramento do modo não perturbe da conta conectada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a confirmação de encerramento do modo silencioso, a resposta HTTP do Composio e um possível erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.EndDND(ctx, slack.EndDNDParams{})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.EndSnooze

Cancela a pausa temporária de notificações da conta autenticada, restaurando a entrega normal de avisos do Slack no ato.

**Quando usar:** Indicado quando o usuário volta mais cedo de um período de foco ou uma integração precisa reativar alertas imediatamente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) EndSnooze(ctx context.Context, in EndSnoozeParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in` | `EndSnoozeParams` | Sim | Estrutura de entrada sem campos, enviada vazia para encerrar a soneca ativa da conta autenticada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o estado atualizado das notificações no resultado da execução, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.EndSnooze(ctx, slack.EndSnoozeParams{})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.FetchConversationHistory

Lê uma página do histórico de mensagens de um canal público, canal privado ou conversa direta acessível à conta autenticada, sem modificar nada na conversa.

**Quando usar:** Bom para coletar mensagens recentes dentro de uma janela de tempo, auditar alertas publicados ou alimentar relatórios internos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) FetchConversationHistory(ctx context.Context, in FetchConversationHistoryParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de mensagens solicitadas em uma chamada, entre 1 e 1000. |
| `in.Cursor` | `string` | Não | Marcador de paginação obtido na resposta anterior para continuar a leitura. |
| `in.Latest` | `string` | Não | Limite superior de data e hora das mensagens retornadas. |
| `in.Oldest` | `string` | Não | Limite inferior de data e hora das mensagens retornadas. |
| `in.Channel` | `string` | Sim | Código do canal público, privado ou conversa direta cujo histórico será lido. |
| `in.Inclusive` | `*bool` | Não | Quando verdadeiro, inclui mensagens que tenham exatamente a marca temporal inicial ou final. |
| `in.IncludeAllMetadata` | `*bool` | Não | Quando verdadeiro, devolve todos os metadados anexados às mensagens da conversa. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a página de mensagens e o cursor de continuação no resultado retornado, junto com a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
limit := int64(50)
inclusive := true
res, _, err := client.FetchConversationHistory(ctx, slack.FetchConversationHistoryParams{
	Channel:   "C01EXEMPLO99",
	Limit:     &limit,
	Inclusive: &inclusive,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.FetchItemReactions

Consulta todas as reações de emoji registradas em uma mensagem, arquivo ou comentário de arquivo acessível no espaço de trabalho, sem alterar nenhum item.

**Quando usar:** Serve para apurar votações rápidas em emoji, confirmar quem aprovou um aviso ou acompanhar marcações de atendimento em um canal.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) FetchItemReactions(ctx context.Context, in FetchItemReactionsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.File` | `string` | Não | Identificador do arquivo consultado, usado no lugar de canal e marca temporal. |
| `in.Full` | `*bool` | Não | Quando verdadeiro, traz a lista completa de pessoas que reagiram com cada emoji. |
| `in.Channel` | `string` | Não | Código do canal onde a mensagem foi publicada, obrigatório quando se informa a marca temporal. |
| `in.Timestamp` | `string` | Não | Marca temporal da mensagem cujas reações serão listadas. |
| `in.FileComment` | `string` | Não | Identificador do comentário em arquivo consultado, usado como alternativa a mensagem ou arquivo. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a lista de reações e os usuários associados no resultado da execução, a resposta HTTP do Composio e um possível erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
full := true
res, _, err := client.FetchItemReactions(ctx, slack.FetchItemReactionsParams{
	Channel:   "C01EXEMPLO99",
	Timestamp: "1700000000.000100",
	Full:      &full,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.FetchTeamInfo

Obtém os dados cadastrais do espaço de trabalho do Slack conectado, como nome, domínio e identificadores da organização, apenas em modo de leitura.

**Quando usar:** Use durante a configuração inicial de uma integração para exibir qual workspace está conectado ou validar o domínio da equipe.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) FetchTeamInfo(ctx context.Context, in FetchTeamInfoParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Team` | `string` | Não | Identificador do workspace cujas informações serão recuperadas. |
| `in.Domain` | `string` | Não | Domínio do workspace usado na consulta quando o código do time não é informado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve os atributos do workspace no resultado da ferramenta, acompanhados da resposta HTTP do Composio e de um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.FetchTeamInfo(ctx, slack.FetchTeamInfoParams{
	Team: "T01EXEMPLO99",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.FetchThreadReplies

Recupera uma página com a mensagem principal e todas as respostas de uma thread específica em um canal ou conversa direta acessível, somente para leitura.

**Quando usar:** Útil para consolidar discussões técnicas, acompanhar o andamento de um chamado aberto em thread ou resumir o que ficou combinado em um tópico.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) FetchThreadReplies(ctx context.Context, in FetchThreadRepliesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Ts` | `string` | Sim | Marca temporal da mensagem pai que abriu a thread. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de mensagens devolvidas por chamada. |
| `in.Cursor` | `string` | Não | Marcador de paginação retornado anteriormente para buscar as páginas seguintes de respostas. |
| `in.Latest` | `string` | Não | Marca temporal limite mais recente considerada na busca das respostas. |
| `in.Oldest` | `string` | Não | Marca temporal limite mais antiga considerada na busca das respostas. |
| `in.Channel` | `string` | Sim | Código da conversa onde a thread foi iniciada. |
| `in.Inclusive` | `*bool` | Não | Define se mensagens nas marcas temporais exatas de início e fim entram no resultado. |
| `in.IncludeAllMetadata` | `*bool` | Não | Quando verdadeiro, inclui todos os metadados associados às mensagens da thread. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve as mensagens da thread e os dados de paginação no resultado da execução, a resposta HTTP do Composio e um possível erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
limit := int64(50)
res, _, err := client.FetchThreadReplies(ctx, slack.FetchThreadRepliesParams{
	Channel: "C01EXEMPLO99",
	Ts:      "1700000000.000100",
	Limit:   &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.FindChannels

Busca canais do espaço de trabalho visíveis para a conta autenticada usando um termo de pesquisa, com filtros por tipo, participação e status de arquivamento.

**Quando usar:** Prático para descobrir o código de um canal pelo nome antes de enviar uma mensagem ou listar apenas os canais ativos de uma área.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) FindChannels(ctx context.Context, in FindChannelsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de conversas pedidas ao Slack nesta página antes do filtro local (entre 1 e 999). |
| `in.Query` | `string` | Sim | Termo usado para localizar canais pelo nome ou assunto. |
| `in.Types` | `string` | Não | Lista separada por vírgulas com os tipos de conversa incluídos: public_channel, private_channel, mpim ou im. |
| `in.Cursor` | `string` | Não | Token de continuação vindo de response_metadata.next_cursor para carregar a página seguinte de canais. |
| `in.TeamID` | `string` | Não | Identificador do workspace (team) no Slack onde a busca deve rodar. |
| `in.ExactMatch` | `*bool` | Não | Quando verdadeiro, devolve apenas canais cujo nome bate exatamente com o termo buscado, ignorando maiúsculas e minúsculas. |
| `in.MemberOnly` | `*bool` | Não | Restringe o resultado aos canais dos quais o usuário autenticado já participa. |
| `in.ExcludeArchived` | `*bool` | Não | Quando ativo, deixa de fora da busca os canais arquivados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve os canais encontrados e o cursor para páginas seguintes no resultado da execução, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
limit := int64(100)
excludeArchived := true
res, _, err := client.FindChannels(ctx, slack.FindChannelsParams{
	Query:           "suporte",
	Types:           "public_channel,private_channel",
	ExcludeArchived: &excludeArchived,
	Limit:           &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.FindMessages

Pesquisa mensagens no espaço de trabalho do Slack com suporte a filtros nativos de busca e paginação automática por cursor. A consulta alcança apenas conversas e canais visíveis para a conta conectada e não altera nada no Slack.

**Quando usar:** Indicado quando você precisa localizar mensagens por palavras-chave, canal ou autor e percorrer várias páginas de resultados já decodificados em vez de interpretar o retorno bruto.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) FindMessages(ctx context.Context, req FindMessagesRequest) (SearchMessagesResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Query` | `string` | Sim | Expressão de pesquisa do Slack, com suporte a filtros como "in:#general from:@user", enviada exatamente como informada. |
| `req.Sort` | `string` | Não | Critério de ordenação dos resultados: "score" (relevância) ou "timestamp" (data). |
| `req.SortDir` | `string` | Não | Sentido da ordenação aplicada às mensagens: "asc" ou "desc". |
| `req.Count` | `int64` | Não | Quantidade de mensagens retornadas por página (de 1 a 100; padrão 20). |
| `req.Cursor` | `string` | Não | Marcador inicial de paginação; aceita "*" para abrir na primeira página ou vazio. |
| `req.MaxPages` | `int` | Não | Limite de páginas consultadas na mesma chamada (padrão 1; não aceita valor negativo). |
| `req.Highlight` | `*bool` | Não | Quando preenchido, controla se os termos encontrados vêm destacados no texto. |
| `req.TeamID` | `string` | Não | Workspace específico onde pesquisar quando o token pertence a uma organização Enterprise Grid. |

**Retorno:** `(SearchMessagesResult, error)`. Devolve a lista de mensagens encontradas com canal, autor, texto e link permanente, além do total informado, número de páginas lidas, cursor seguinte, indicador de limite atingido e os dados originais de cada página, junto com eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Query` | `string` | Texto exato da consulta executada no Slack. |
| `Total` | `*int64` | Quantidade geral de ocorrências informada pelo Slack, ou nulo quando não vier na resposta. |
| `Matches` | `[]SearchMatch` | Mensagens decodificadas ao longo de todas as páginas lidas. |
| `PagesRead` | `int` | Quantidade de páginas de resultados efetivamente consultadas na API. |
| `NextCursor` | `string` | Cursor para continuar a leitura quando ainda houver resultados além do limite lido. |
| `Truncated` | `bool` | Indica se sobraram páginas sem ler após atingir o limite máximo configurado. |
| `LogIDs` | `[]string` | Lista dos identificadores de log do Composio gerados em cada página consultada. |
| `Raw` | `json.RawMessage` | Payload JSON bruto da última página recebida. |
| `Raws` | `[]json.RawMessage` | Payloads JSON brutos de todas as páginas buscadas, na ordem da leitura. |

**Erros para tratar:**

- `ErrUnrecognizedResponse`: A ferramenta retornou sucesso em um formato inesperado sem a lista de mensagens reconhecível. Consulte os dados brutos e o identificador de log no resultado para inspecionar a resposta original.
- `ErrRepeatedCursor`: O Slack devolveu um cursor de paginação já utilizado na mesma busca. Encerre o laço de leitura e registre a ocorrência antes de tentar novamente.
- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, err := client.FindMessages(ctx, slack.FindMessagesRequest{
	Query:    "in:#suporte incidente",
	Sort:     "timestamp",
	SortDir:  "desc",
	Count:    20,
	MaxPages: 2,
})
if err != nil {
	return err
}
fmt.Println(len(res.Matches), res.NextCursor)
```

### Client.FindUserByEmail

Localiza um membro do espaço de trabalho do Slack pelo endereço de e-mail exato. A chamada faz apenas leitura do cadastro visível à conta conectada, sem notificar a pessoa nem modificar o perfil.

**Quando usar:** Útil ao integrar sistemas externos identificados por e-mail, como CRM ou central de chamados, para descobrir o identificador correspondente do usuário no Slack.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) FindUserByEmail(ctx context.Context, in FindUserByEmailParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Email` | `string` | Sim | Endereço de e-mail cadastrado na conta do usuário que você quer localizar. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado bruto da ferramenta com os dados do usuário encontrado, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.FindUserByEmail(ctx, slack.FindUserByEmailParams{
	Email: "camila.souza@example.com",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.FindUsers

Busca membros do espaço de trabalho por e-mail ou termo livre, com filtros opcionais para correspondência exata, bots, contas desativadas, convidados e idioma. Faz somente leitura e respeita o que a conta conectada pode visualizar.

**Quando usar:** Recomendado quando você não tem o e-mail exato da pessoa ou quer filtrar diretórios grandes de usuários por nome, tipo de conta ou página.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) FindUsers(ctx context.Context, in FindUsersParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Email` | `string` | Não | E-mail usado para filtrar contas correspondentes no workspace. |
| `in.Limit` | `*int64` | Não | Teto de usuários trazidos do Slack nesta página antes da filtragem local (1 a 1000). |
| `in.Cursor` | `string` | Não | Marcador retornado em response_metadata.next_cursor para avançar na listagem de usuários. |
| `in.TeamID` | `string` | Não | Código do workspace do Slack consultado na busca. |
| `in.ExactMatch` | `*bool` | Não | Se verdadeiro, mantém apenas quem coincide exatamente em nome, nome de exibição, nome real, primeiro ou último nome ou e-mail. |
| `in.IncludeBots` | `*bool` | Não | Define se contas de bots entram no resultado da busca. |
| `in.SearchQuery` | `string` | Não | Texto livre para procurar pessoas por nome, apelido ou dados do perfil. |
| `in.IncludeLocale` | `*bool` | Não | Solicita o envio do idioma/região (campo locale) de cada pessoa encontrada. |
| `in.IncludeDeleted` | `*bool` | Não | Quando marcado, inclui também usuários desativados ou removidos do workspace. |
| `in.IncludeRestricted` | `*bool` | Não | Permite incluir contas de convidados (usuários restritos) na resposta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado bruto contendo a lista de usuários compatíveis e metadados de paginação, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
limit := int64(50)
includeBots := false
res, _, err := client.FindUsers(ctx, slack.FindUsersParams{
	SearchQuery: "Rafael",
	Limit:       &limit,
	IncludeBots: &includeBots,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetAppPermissionScopes

Consulta os escopos de permissão concedidos ao token conectado do Slack e permite compará-los com uma lista de escopos desejados. Ação marcada como obsoleta na documentação do pacote no Composio; para integrações novas, prefira a verificação de autenticação.

**Quando usar:** Mantido apenas para compatibilidade com fluxos antigos que conferem escopos por essa rota específica antes de migrar para o teste de autenticação.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetAppPermissionScopes(ctx context.Context, in GetAppPermissionScopesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.RequiredScopes` | `[]string` | Não | Lista opcional de escopos OAuth que você deseja comparar com as permissões realmente liberadas para o app. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado bruto com os escopos encontrados e eventuais faltas, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.GetAppPermissionScopes(ctx, slack.GetAppPermissionScopesParams{
	RequiredScopes: []string{"channels:read", "users:read"},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetAuditActionTypes

Lista os tipos de ação aceitos pela API de registros de auditoria do Slack em ambientes corporativos. Realiza somente leitura do catálogo oficial de eventos.

**Quando usar:** Apropriado ao montar filtros de auditoria ou validar quais códigos de evento existem antes de consultar o histórico de atividades da organização.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetAuditActionTypes(ctx context.Context, in GetAuditActionTypesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in` | `GetAuditActionTypesParams` | Sim | Estrutura vazia exigida pela assinatura do método, sem filtros configuráveis. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado bruto com o catálogo de ações de auditoria, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.GetAuditActionTypes(ctx, slack.GetAuditActionTypesParams{})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetAuditSchemas

Obtém as definições de esquema que descrevem o formato dos eventos e entidades registrados na auditoria do Slack. Operação exclusivamente de leitura.

**Quando usar:** Serve para inspecionar a estrutura esperada dos registros de auditoria ao criar coletores, validações ou rotinas de exportação para segurança.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetAuditSchemas(ctx context.Context, in GetAuditSchemasParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in` | `GetAuditSchemasParams` | Sim | Parâmetro vazio mantido pela assinatura padrão, pois a consulta de esquemas não aceita filtros. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado bruto com os esquemas de auditoria, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.GetAuditSchemas(ctx, slack.GetAuditSchemasParams{})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetBotUser

Consulta os detalhes de um usuário bot no espaço de trabalho do Slack, como nome, identificador do aplicativo vinculado e ícones. Apenas lê informações cadastrais do bot.

**Quando usar:** Ajudará quando uma mensagem trouxer apenas o identificador de bot e você precisar resolver o nome amigável ou o aplicativo responsável pelo envio.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetBotUser(ctx context.Context, in GetBotUserParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Bot` | `string` | Não | Identificador do bot cujos detalhes serão consultados. |
| `in.TeamID` | `string` | Não | Workspace onde o bot está registrado, útil em ambientes com múltiplos times. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado bruto com o perfil do bot consultado, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.GetBotUser(ctx, slack.GetBotUserParams{
	Bot:    "B0123456789",
	TeamID: "T0123456789",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetCallInfo

Recupera os dados de uma chamada registrada no Slack pelo identificador, incluindo título, link de entrada, participantes e estado atual. Faz apenas leitura sem interferir na chamada.

**Quando usar:** Bom para conferir o andamento ou os participantes de uma chamada já criada antes de atualizar metadados ou registrar o encerramento.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetCallInfo(ctx context.Context, in GetCallInfoParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Código único da chamada no Slack que será consultada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado bruto com as informações completas da chamada, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.GetCallInfo(ctx, slack.GetCallInfoParams{
	ID: "R0123456789",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetCanvasContent

Lê o conteúdo de um Documento colaborativo do Slack acessível à conta conectada, permitindo escolher o formato de saída desejado. Apenas lê o documento, sem editar nem mudar quem tem acesso.

**Quando usar:** Escolha esta chamada ao extrair notas, documentação interna ou checklists mantidos em um Canvas para processamento ou arquivamento.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetCanvasContent(ctx context.Context, in GetCanvasContentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.CanvasID` | `string` | Sim | Identificador codificado do Canvas que será lido. |
| `in.ContentType` | `string` | Não | Formato desejado para o conteúdo devolvido do Canvas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado bruto com o conteúdo do Canvas no formato pedido, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.GetCanvasContent(ctx, slack.GetCanvasContentParams{
	CanvasID:    "F0123456789",
	ContentType: "markdown",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetCanvasLegacy

Recupera um Documento colaborativo do Slack e seus comentários paginados pela ação anterior do conector, limitado aos documentos que o aplicativo pode abrir. Descontinuada no Composio; prefira a leitura atual de conteúdo de Documento colaborativo em código novo.

**Quando usar:** Reserve para integrações legadas que dependem do formato antigo de resposta ou da paginação de comentários dessa ação específica.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetCanvasLegacy(ctx context.Context, in GetCanvasLegacyParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Page` | `*int64` | Não | Número da página de comentários desejada, começando em 1 até o limite de 100. |
| `in.Count` | `*int64` | Não | Teto de comentários devolvidos por página (de 1 a 1000). |
| `in.Limit` | `*int64` | Não | Alternativa ao contador por página para definir quantos comentários buscar de uma vez. |
| `in.Cursor` | `string` | Não | Token de paginação para continuar a leitura dos comentários do Canvas. |
| `in.CanvasID` | `string` | Sim | Identificador único do Canvas acessível pelo aplicativo (Canvas privados sem permissão não são retornados). |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado bruto com os dados do Canvas e comentários paginados, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
limit := int64(20)
res, _, err := client.GetCanvasLegacy(ctx, slack.GetCanvasLegacyParams{
	CanvasID: "F0123456789",
	Limit:    &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetChannelPreferences

Consulta as preferências administrativas de conversa configuradas para um canal, como regras de publicação e uso de threads visíveis ao administrador autorizado. Não altera nenhuma configuração do canal.

**Quando usar:** Útil em auditorias de governança para verificar quem pode publicar ou responder em um canal antes de aplicar mudanças nas políticas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetChannelPreferences(ctx context.Context, in GetChannelPreferencesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ChannelID` | `string` | Sim | Identificador do canal cujas preferências de conversa serão consultadas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado bruto com as preferências do canal, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.GetChannelPreferences(ctx, slack.GetChannelPreferencesParams{
	ChannelID: "C0123456789",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetChannelWorkspaceConnections

Lista os espaços de trabalho conectados a um canal compartilhado dentro da organização, com suporte a paginação por cursor. Executa apenas leitura das conexões existentes.

**Quando usar:** Necessário ao auditar em quais workspaces um canal corporativo aparece antes de ajustar permissões ou desconectar um ambiente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetChannelWorkspaceConnections(ctx context.Context, in GetChannelWorkspaceConnectionsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Limit` | `*int64` | Não | Número máximo de conexões retornadas em uma página. |
| `in.Cursor` | `string` | Não | Valor de next_cursor recebido na resposta anterior para buscar o próximo bloco. |
| `in.ChannelID` | `string` | Sim | Código do canal compartilhado cujas conexões com workspaces serão listadas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado bruto com os workspaces vinculados e cursor de continuação, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
limit := int64(25)
res, _, err := client.GetChannelWorkspaceConnections(ctx, slack.GetChannelWorkspaceConnectionsParams{
	ChannelID: "C0123456789",
	Limit:     &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetConversationInfo

Obtém os metadados de um canal público, canal privado, mensagem direta ou conversa em grupo acessível à conta conectada, com opção de incluir idioma e contagem de membros. Não envia mensagens nem modifica a conversa.

**Quando usar:** Prático para conferir nome, tópico, finalidade, estado de arquivamento e número de participantes de uma conversa a partir do identificador.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetConversationInfo(ctx context.Context, in GetConversationInfoParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Channel` | `string` | Não | Código da conversa (canal público, privado, DM ou grupo) sobre a qual buscar detalhes. |
| `in.IncludeLocale` | `*bool` | Não | Quando verdadeiro, inclui a configuração de idioma/região associada à conversa. |
| `in.IncludeNumMembers` | `*bool` | Não | Quando verdadeiro, acrescenta na resposta a contagem total de participantes da conversa. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado bruto com os detalhes da conversa consultada, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
includeMembers := true
res, _, err := client.GetConversationInfo(ctx, slack.GetConversationInfoParams{
	Channel:           "C0123456789",
	IncludeNumMembers: &includeMembers,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetFileInfo

Consulta metadados detalhados e comentários paginados de um arquivo hospedado no Slack que a conta conectada tem permissão para ver. Não baixa o conteúdo binário nem altera o compartilhamento do arquivo.

**Quando usar:** Indicado para verificar nome, tipo, tamanho, canais onde o arquivo foi compartilhado e comentários antes de decidir por um download.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetFileInfo(ctx context.Context, in GetFileInfoParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.File` | `string` | Sim | Identificador do arquivo no Slack cujas informações serão obtidas. |
| `in.Page` | `*int64` | Não | Página específica de comentários solicitada na leitura. |
| `in.Count` | `*int64` | Não | Quantidade de comentários do arquivo devolvidos por página. |
| `in.Limit` | `*int64` | Não | Limite máximo de comentários trazidos na consulta. |
| `in.Cursor` | `string` | Não | Marcador de paginação usado para avançar na lista de comentários. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado bruto com os metadados do arquivo e os comentários da página solicitada, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
limit := int64(15)
res, _, err := client.GetFileInfo(ctx, slack.GetFileInfoParams{
	File:  "F0123456789",
	Limit: &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetMessagePermalink

Obtém o endereço permanente de uma mensagem específica dentro de um canal ou conversa do Slack. O link gerado continua respeitando as regras de visibilidade do canal para quem tentar abri-lo.

**Quando usar:** Conveniente para anexar a referência direta de uma mensagem do Slack em tarefas, chamados, relatórios ou notificações externas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetMessagePermalink(ctx context.Context, in GetMessagePermalinkParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Channel` | `string` | Sim | Identificador do canal ou conversa onde a mensagem foi publicada. |
| `in.MessageTs` | `string` | Sim | Timestamp (ts) que identifica exatamente aquela mensagem dentro do canal. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado bruto contendo a URL permanente da mensagem, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.GetMessagePermalink(ctx, slack.GetMessagePermalinkParams{
	Channel:   "C0123456789",
	MessageTs: "1735689600.000200",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetReminder

Consulta os detalhes de um lembrete existente no Slack pelo identificador, incluindo texto, horário programado, autor e estado de conclusão. Apenas lê o registro sem alterá-lo.

**Quando usar:** Útil para confirmar se um lembrete agendado por automação ainda está pendente, já foi concluído ou precisa ser removido.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetReminder(ctx context.Context, in GetReminderParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.TeamID` | `string` | Não | Código do workspace ao qual o lembrete pertence. |
| `in.Reminder` | `string` | Sim | Identificador único do lembrete a ser recuperado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado bruto com os dados do lembrete, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.GetReminder(ctx, slack.GetReminderParams{
	Reminder: "Rm0123456789",
	TeamID:   "T0123456789",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetRemoteFile

Recupera os metadados de um arquivo remoto cadastrado no Slack usando o identificador interno do Slack ou o identificador externo definido na criação. Somente leitura, sem alterar os canais onde o arquivo aparece.

**Quando usar:** Adequado para conferir o título, a URL externa ou o estado de um documento hospedado fora do Slack que foi indexado no workspace.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetRemoteFile(ctx context.Context, in GetRemoteFileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.File` | `string` | Não | Código interno gerado pelo Slack para o arquivo remoto. |
| `in.ExternalID` | `string` | Não | Identificador externo definido pelo criador no sistema de origem do arquivo. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado bruto com os metadados do arquivo remoto, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.GetRemoteFile(ctx, slack.GetRemoteFileParams{
	ExternalID: "relatorio-trimestral-2026-q4",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetSCIMConfig

Consulta a configuração do provedor SCIM exposta pela organização no Slack, detalhando recursos de provisionamento e métodos de autenticação suportados. Não modifica contas nem grupos.

**Quando usar:** Serve para diagnosticar integrações de provisionamento corporativo e descobrir quais recursos de sincronização de identidade estão habilitados.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetSCIMConfig(ctx context.Context, in GetSCIMConfigParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in` | `GetSCIMConfigParams` | Sim | Estrutura sem campos usada apenas para manter a assinatura uniforme na consulta de configuração SCIM. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado bruto com o documento de configuração SCIM, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.GetSCIMConfig(ctx, slack.GetSCIMConfigParams{})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetSearchCapabilities

Verifica quais recursos de busca de assistente estão disponíveis para o espaço de trabalho e para o token conectado. Realiza apenas uma checagem de capacidade sem executar pesquisas.

**Quando usar:** Recomendado antes de acionar fluxos de busca assistida para saber se a conta conectada tem acesso ao recurso no plano atual.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetSearchCapabilities(ctx context.Context, in GetSearchCapabilitiesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in` | `GetSearchCapabilitiesParams` | Sim | Entrada vazia exigida pela assinatura, sem parâmetros adicionais para consultar os recursos de busca. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado bruto com as capacidades de busca habilitadas, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.GetSearchCapabilities(ctx, slack.GetSearchCapabilitiesParams{})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetSlackListItem

Busca uma linha específica de uma lista do Slack acessível à conta conectada, podendo informar se o usuário autenticado acompanha atualizações daquele item. Faz somente leitura sem alterar campos da lista.

**Quando usar:** Ideal para ler o estado atual e os campos preenchidos de um item de lista do Slack antes de decidir uma atualização ou sincronização.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetSlackListItem(ctx context.Context, in GetSlackListItemParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Identificador do item (linha) que será recuperado da lista. |
| `in.ListID` | `string` | Sim | Código da Slack List onde o item está armazenado. |
| `in.IncludeIsSubscribed` | `*bool` | Não | Se verdadeiro, inclui no registro o indicador is_subscribed informando se o usuário atual acompanha o item. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado bruto com o registro completo do item da lista, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
includeSub := true
res, _, err := client.GetSlackListItem(ctx, slack.GetSlackListItemParams{
	ListID:              "F0123456789",
	ID:                  "Rec0123456789",
	IncludeIsSubscribed: &includeSub,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetTeamProfile

Obtém a definição dos campos personalizados de perfil configurados no espaço de trabalho do Slack, com filtro opcional de visibilidade. Apenas consulta o esquema de perfil da equipe.

**Quando usar:** Útil ao mapear campos customizados como cargo, departamento ou unidade antes de ler ou sincronizar perfis de colaboradores.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetTeamProfile(ctx context.Context, in GetTeamProfileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.TeamID` | `string` | Não | Identificador do workspace do Slack cujo perfil de equipe será lido. |
| `in.Visibility` | `string` | Não | Filtro de visibilidade aplicado aos campos de perfil retornados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado bruto com os campos de perfil configurados no workspace, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.GetTeamProfile(ctx, slack.GetTeamProfileParams{
	TeamID:     "T0123456789",
	Visibility: "all",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetUnreadMessagesFromUser

Lê as mensagens diretas ainda não lidas enviadas por um usuário específico para a conta conectada, respeitando o limite opcional informado. Acessa apenas a conversa privada com essa pessoa e não envia respostas.

**Quando usar:** Prático para montar caixas de pendências ou alertas internos sobre mensagens diretas que ainda aguardam leitura de um remetente específico.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetUnreadMessagesFromUser(ctx context.Context, in GetUnreadMessagesFromUserParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de mensagens não lidas que devem ser devolvidas. |
| `in.UserID` | `string` | Sim | Código do usuário remetente das mensagens diretas não lidas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado bruto com as mensagens diretas não lidas desse usuário, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
limit := int64(10)
res, _, err := client.GetUnreadMessagesFromUser(ctx, slack.GetUnreadMessagesFromUserParams{
	UserID: "U0123456789",
	Limit:  &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetUserDNDStatus

Consulta o estado de Não Perturbe do usuário autenticado ou de outro membro do espaço de trabalho, incluindo janela ativa e pausa temporária de notificações. Somente leitura, sem modificar preferências de aviso.

**Quando usar:** Bom para checar se alguém está com notificações silenciadas antes de disparar alertas não urgentes ou escalar um atendimento.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetUserDNDStatus(ctx context.Context, in GetUserDNDStatusParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.User` | `string` | Não | Identificador da pessoa cujo estado de Não Perturbe será verificado. |
| `in.TeamID` | `string` | Não | Workspace onde consultar o status de silenciamento do usuário. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado bruto com os detalhes do estado de Não Perturbe, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.GetUserDNDStatus(ctx, slack.GetUserDNDStatusParams{
	User:   "U0123456789",
	TeamID: "T0123456789",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetUserIdentity

Obtém os dados básicos de identidade do usuário dono do token conectado no Slack, como nome, e-mail, foto e espaço de trabalho. Operação exclusivamente de leitura.

**Quando usar:** Indicado logo após concluir a conexão da conta no Composio para confirmar qual usuário do Slack ficou autenticado na sessão.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetUserIdentity(ctx context.Context, in GetUserIdentityParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in` | `GetUserIdentityParams` | Sim | Estrutura vazia usada apenas para cumprir a assinatura, já que o Slack identifica a conta diretamente pelo token. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado bruto com as informações de identidade do usuário conectado, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.GetUserIdentity(ctx, slack.GetUserIdentityParams{})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetUserInfo

Consulta os dados cadastrais completos de uma conta do Slack, incluindo nome, fuso horário, situação de administrador e, se pedido, o idioma configurado.

**Quando usar:** Ideal para enriquecer registros internos com dados de um membro identificado apenas pelo código de usuário em mensagens ou eventos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetUserInfo(ctx context.Context, in GetUserInfoParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.User` | `string` | Não | Identificador do usuário cujos dados detalhados serão consultados. |
| `in.IncludeLocale` | `*bool` | Não | Quando verdadeiro, inclui o código de idioma e região do usuário (como pt-BR ou en-US). |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da consulta com o registro completo do usuário em JSON e o identificador de execução, a resposta HTTP do Composio e um erro caso a busca falhe.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
includeLocale := true
res, _, err := client.GetUserInfo(ctx, slack.GetUserInfoParams{
	User:          "U07EXEMPLO1",
	IncludeLocale: &includeLocale,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.GetUserPresence

Verifica se um usuário do espaço de trabalho está ativo ou ausente no Slack no momento da chamada, além de indicar se a presença foi definida manualmente.

**Quando usar:** Útil antes de encaminhar um chamado urgente ou distribuir atendimento para alguém que precisa estar online agora.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetUserPresence(ctx context.Context, in GetUserPresenceParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.User` | `string` | Não | Código do usuário cuja presença online será consultada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado com o estado atual de presença do usuário e o código do log de execução, a resposta HTTP do Composio e um erro em caso de falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.GetUserPresence(ctx, slack.GetUserPresenceParams{
	User: "U07EXEMPLO2",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.GetUserProfile

Obtém as informações de perfil de um usuário, como nome de exibição, cargo, foto, status atual e campos personalizados do espaço de trabalho; sem informar um usuário, lê o perfil da própria conta conectada.

**Quando usar:** Serve para exibir cargo, foto e campos customizados de um integrante em painéis internos ou conferir o status definido por ele no Slack.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetUserProfile(ctx context.Context, in GetUserProfileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.User` | `string` | Não | Código da pessoa cujo perfil será lido; se omitido, consulta o próprio usuário autenticado. |
| `in.IncludeLabels` | `*bool` | Não | Quando ativo, acrescenta os rótulos legíveis dos campos personalizados do perfil. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve os dados do perfil retornados pelo Slack junto ao identificador de log, os metadados da resposta HTTP do Composio e um erro se a leitura falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
includeLabels := true
res, _, err := client.GetUserProfile(ctx, slack.GetUserProfileParams{
	User:          "U07EXEMPLO3",
	IncludeLabels: &includeLabels,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.GetUsersDNDStatus

Consulta em lote a situação do modo Não Perturbe para uma lista de usuários do espaço de trabalho, informando se cada pessoa está com notificações pausadas e até quando.

**Quando usar:** Ajuda sistemas de alerta ou escala de plantão a evitar disparos fora de hora para membros com notificações silenciadas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetUsersDNDStatus(ctx context.Context, in GetUsersDNDStatusParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Users` | `string` | Sim | Lista separada por vírgulas com os códigos dos usuários que terão o status verificado. |
| `in.TeamID` | `string` | Não | Identificador do workspace ao qual os usuários pertencem. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado com o mapa de estado de Não Perturbe por usuário e o identificador do log, a resposta HTTP do Composio e um erro caso a consulta seja recusada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `validacao_local`: Falha antes da chamada externa se a lista de usuários vier vazia ou só com espaços.
- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.GetUsersDNDStatus(ctx, slack.GetUsersDNDStatusParams{
	Users:  "U07EXEMPLO1,U07EXEMPLO2",
	TeamID: "T07TIME001",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.GetWorkspaceSettings

Lê as configurações administrativas de um espaço de trabalho do Slack, incluindo políticas de acesso, preferências da equipe e restrições aplicadas ao ambiente.

**Quando usar:** Recomendado para auditorias de governança em Enterprise Grid ou conferência periódica das políticas ativas de um workspace.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetWorkspaceSettings(ctx context.Context, in GetWorkspaceSettingsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.TeamID` | `string` | Sim | Identificador único do workspace cujas configurações serão obtidas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve os dados de configuração do workspace com o identificador de execução, a resposta HTTP do Composio e um erro se a leitura não for permitida.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `validacao_local`: Rejeita a chamada localmente quando o identificador do workspace não é informado.
- `ErrProviderAPI`: O Slack recusa a consulta se a conta conectada não tiver permissão administrativa no workspace solicitado.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.GetWorkspaceSettings(ctx, slack.GetWorkspaceSettingsParams{
	TeamID: "T07TIME001",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.InviteUserToWorkspace

Envia um convite por e-mail para uma pessoa ingressar no espaço de trabalho do Slack já associada aos canais escolhidos, podendo configurar acesso de convidado e prazo de expiração. O envio do convite não pode ser desfeito por esta chamada.

**Quando usar:** Apropriado para automatizar a entrada de novos colaboradores ou parceiros externos durante o fluxo de admissão em ambientes Enterprise Grid.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) InviteUserToWorkspace(ctx context.Context, in InviteUserToWorkspaceParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Email` | `string` | Sim | Endereço de e-mail da pessoa que receberá o convite para o workspace. |
| `in.Resend` | `*bool` | Não | Permite reenviar o convite caso a pessoa ainda não tenha concluído o cadastro. |
| `in.TeamID` | `string` | Sim | Código do workspace (por exemplo, T123ABCDEFG) para o qual o convite será disparado. |
| `in.RealName` | `string` | Não | Nome completo preenchido previamente para o convidado. |
| `in.ChannelIDs` | `string` | Sim | Códigos de canais separados por vírgula nos quais a pessoa entrará automaticamente ao aceitar o convite. |
| `in.IsRestricted` | `*bool` | Não | Define se a pessoa entra como convidado multicanal, com acesso limitado aos canais indicados. |
| `in.CustomMessage` | `string` | Não | Texto personalizado incluído no e-mail de convite enviado pelo Slack. |
| `in.GuestExpirationTs` | `string` | Não | Data de expiração da conta de convidado em timestamp Unix no formato de 10 dígitos de segundos e 6 de microssegundos (XXXXXXXXXX.XXXXXX). |
| `in.IsUltraRestricted` | `*bool` | Não | Define se a pessoa entra como convidado de canal único (acesso restrito a apenas um canal). |
| `in.EmailPasswordPolicyEnabled` | `*bool` | Não | Autoriza o convidado a fazer login com e-mail e senha no workspace. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a confirmação do convite gerado pelo Slack com o identificador de log, a resposta HTTP do Composio e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `validacao_local`: Interrompe antes do envio se faltarem o e-mail da pessoa convidada, o código do workspace ou a lista de canais.
- `composio.ErrWriteResponseUnreadable`: O convite pode já ter sido disparado mesmo com a resposta ilegível; confira os convites pendentes no painel administrativo do Slack antes de reenviar.
- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
isRestricted := true
res, _, err := client.InviteUserToWorkspace(ctx, slack.InviteUserToWorkspaceParams{
	Email:         "camila.souza@example.com",
	TeamID:        "T07TIME001",
	ChannelIDs:    "C07CANAL01,C07CANAL02",
	RealName:      "Camila Souza",
	CustomMessage: "Bem-vinda ao workspace da equipe.",
	IsRestricted:  &isRestricted,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.InviteUsersToChannel

Adiciona um ou mais usuários a um canal público ou privado existente no Slack. Quem é convidado passa a ler o histórico e participar do canal, e os membros atuais veem o aviso de entrada na conversa.

**Quando usar:** Indicado para incluir participantes automaticamente ao abrir uma sala de projeto, incidente ou atendimento por cliente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) InviteUsersToChannel(ctx context.Context, in InviteUsersToChannelParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Force` | `*bool` | Não | Quando verdadeiro com vários usuários, continua convidando os códigos válidos mesmo que algum identificador da lista seja inválido. |
| `in.Users` | `string` | Não | Códigos de usuários do Slack separados por vírgula para convidar ao canal. |
| `in.Channel` | `string` | Não | Código do canal público ou privado que receberá os novos participantes. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o estado atualizado do canal retornado pelo Slack com o identificador de log, a resposta HTTP do Composio e um erro em caso de recusa.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A inclusão não é repetida automaticamente quando a resposta falha; liste os membros do canal no Slack para confirmar quem já entrou.
- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
force := true
res, _, err := client.InviteUsersToChannel(ctx, slack.InviteUsersToChannelParams{
	Channel: "C07CANAL01",
	Users:   "U07EXEMPLO1,U07EXEMPLO2",
	Force:   &force,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.InviteUsersToEnterpriseChannel

Inclui usuários em um canal público ou privado usando a operação administrativa de convite para canais em organização corporativa. Os convidados ganham acesso imediato às mensagens e os participantes atuais recebem o registro de entrada.

**Quando usar:** Necessário quando um administrador de organização Enterprise Grid precisa adicionar pessoas a canais sem depender de a conta já participar da conversa.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) InviteUsersToEnterpriseChannel(ctx context.Context, in InviteUsersToEnterpriseChannelParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.UserIDs` | `string` | Sim | Lista separada por vírgulas com os códigos das pessoas que entrarão no canal. |
| `in.ChannelID` | `string` | Sim | Identificador do canal público ou privado de destino. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da ação administrativa com o identificador de execução, a resposta HTTP do Composio e um erro caso o Slack negue o convite.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `validacao_local`: Exige tanto a lista de usuários quanto o identificador do canal antes de disparar a requisição.
- `composio.ErrWriteResponseUnreadable`: Sem nova tentativa automática em resposta incompleta; consulte os integrantes do canal antes de repetir o convite administrativo.
- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.InviteUsersToEnterpriseChannel(ctx, slack.InviteUsersToEnterpriseChannelParams{
	ChannelID: "C07CANAL01",
	UserIDs:   "U07EXEMPLO1,U07EXEMPLO3",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.JoinConversation

Faz a conta conectada ingressar em um canal existente do Slack. A conta passa a visualizar o histórico e enviar mensagens no local, e o Slack registra a entrada de forma visível para os participantes da conversa.

**Quando usar:** Essencial antes de um bot ou integração começar a publicar avisos ou ler mensagens em um canal público onde ainda não está presente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) JoinConversation(ctx context.Context, in JoinConversationParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Channel` | `string` | Sim | Código do canal público, canal privado ou grupo no qual o usuário autenticado vai ingressar. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve os dados da conversa ingressada com o identificador de log, os metadados da resposta HTTP do Composio e um erro se a entrada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `validacao_local`: Falha localmente se o identificador do canal não for preenchido.
- `composio.ErrWriteResponseUnreadable`: A entrada no canal não é reenviada sozinha; confira se a conta já figura entre os membros da conversa antes de chamar outra vez.
- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.JoinConversation(ctx, slack.JoinConversationParams{
	Channel: "C07CANAL01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.LeaveConversation

Remove a conta conectada de uma conversa do Slack. A partir da saída, a conta deixa de receber novas mensagens daquele canal e os demais integrantes veem o aviso de saída no histórico.

**Quando usar:** Útil ao encerrar a atuação de uma automação em um canal temporário ou limpar a participação da conta em salas que não precisam mais ser monitoradas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) LeaveConversation(ctx context.Context, in LeaveConversationParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Channel` | `string` | Sim | Código do canal ou conversa (por exemplo, C1234567890) da qual sair. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a confirmação da saída retornada pelo Slack junto ao identificador de log, a resposta HTTP do Composio e um erro se a remoção falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `validacao_local`: Retorna erro imediatamente quando o código do canal está ausente.
- `composio.ErrWriteResponseUnreadable`: Não há nova tentativa automática; verifique se a conta ainda participa do canal antes de solicitar a saída novamente.
- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.LeaveConversation(ctx, slack.LeaveConversationParams{
	Channel: "C07CANAL01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.LeaveConversationLegacy

Retira a conta conectada de um canal ou conversa por meio da ação legada correspondente. Encerra a participação da conta e exibe o registro de saída aos participantes; em código novo, prefira o método principal de saída de conversa.

**Quando usar:** Mantido apenas para compatibilidade com fluxos existentes que já dependem da ação legada no catálogo do Composio.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) LeaveConversationLegacy(ctx context.Context, in LeaveConversationLegacyParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Channel` | `string` | Sim | Identificador da conversa (como C1234567890) que a conta conectada deixará. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da saída retornado pelo Slack com o código de log, a resposta HTTP do Composio e um erro caso o pedido falhe.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `validacao_local`: Bloqueia a requisição se o identificador da conversa não for informado.
- `composio.ErrWriteResponseUnreadable`: Operação de escrita sem repetição automática; confira no Slack se a conta já deixou a conversa antes de insistir.
- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.LeaveConversationLegacy(ctx, slack.LeaveConversationLegacyParams{
	Channel: "C07CANAL01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.ListAdminAppRequests

Lista as solicitações pendentes de instalação de aplicativos em um espaço de trabalho ou organização organização corporativa, com suporte a paginação por cursor e filtro por aplicativos certificados.

**Quando usar:** Prático para montar filas de aprovação de segurança ou revisar diariamente quais aplicativos os membros pediram para instalar.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListAdminAppRequests(ctx context.Context, in ListAdminAppRequestsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de solicitações retornadas por página. |
| `in.Cursor` | `string` | Não | Token de paginação para continuar a leitura dos pedidos seguintes. |
| `in.TeamID` | `string` | Não | Código do workspace específico cujos pedidos de aplicativos serão listados. |
| `in.Certified` | `*bool` | Não | Quando verdadeiro, mostra somente pedidos referentes a aplicativos certificados. |
| `in.EnterpriseID` | `string` | Não | Código da organização Enterprise Grid onde buscar as solicitações de apps. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a página de pedidos de aplicativos com o cursor da próxima página no JSON de resposta e o identificador de log, além da resposta HTTP do Composio e de um possível erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusa a listagem caso a conta conectada não possua escopos administrativos de gerenciamento de aplicativos.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
limit := int64(25)
certified := true
res, _, err := client.ListAdminAppRequests(ctx, slack.ListAdminAppRequestsParams{
	TeamID:    "T07TIME001",
	Limit:     &limit,
	Certified: &certified,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.ListAdminEmojis

Retorna a lista administrativa paginada de emojis personalizados cadastrados na organização, incluindo metadados úteis para auditoria e gestão do catálogo.

**Quando usar:** Serve para catalogar ou revisar periodicamente todos os emojis customizados criados pelos times em um ambiente Enterprise Grid.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListAdminEmojis(ctx context.Context, in ListAdminEmojisParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de emojis devolvidos em uma única resposta. |
| `in.Cursor` | `string` | Não | Marcador de response_metadata.next_cursor usado para carregar a próxima página de emojis. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a página de emojis personalizados e o cursor seguinte no corpo JSON junto ao identificador de log, a resposta HTTP do Composio e um erro em caso de falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: Requer permissão administrativa de emojis no Slack; contas comuns recebem erro de autorização do provedor.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
limit := int64(100)
res, _, err := client.ListAdminEmojis(ctx, slack.ListAdminEmojisParams{
	Limit: &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.ListAllChannels

Lista os canais do espaço de trabalho visíveis à conta conectada, permitindo filtrar por tipo de conversa, ocultar canais arquivados e avançar página a página por cursor.

**Quando usar:** Base comum para descobrir o código de um canal pelo nome, preencher seletores de destino ou mapear os canais ativos de um workspace.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListAllChannels(ctx context.Context, in ListAllChannelsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Limit` | `*int64` | Não | Limite de canais retornados por página, entre 1 e 1000. |
| `in.Types` | `string` | Não | Tipos de conversa incluídos, separados por vírgula (como public_channel, private_channel, mpim e im). |
| `in.Cursor` | `string` | Não | Token vindo de next_cursor na chamada anterior para buscar mais canais. |
| `in.TeamID` | `string` | Não | Identificador do workspace do qual listar as conversas. |
| `in.ExcludeArchived` | `*bool` | Não | Quando verdadeiro, omite os canais arquivados da listagem. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a página de canais encontrados com metadados de paginação e identificador de execução, a resposta HTTP do Composio e um erro se a leitura falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
limit := int64(100)
excludeArchived := true
res, _, err := client.ListAllChannels(ctx, slack.ListAllChannelsParams{
	Types:           "public_channel,private_channel",
	Limit:           &limit,
	ExcludeArchived: &excludeArchived,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.ListAllUsers

Percorre a lista de usuários cadastrados no espaço de trabalho do Slack, incluindo contas ativas, desativadas e bots, com paginação por cursor e opção de trazer o idioma de cada pessoa.

**Quando usar:** Bom ponto de partida para sincronizar o diretório de pessoas da empresa com o Slack ou cruzar e-mails e nomes com códigos de usuário.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListAllUsers(ctx context.Context, in ListAllUsersParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Limit` | `*int64` | Não | Número máximo de contas retornadas por página. |
| `in.Cursor` | `string` | Não | Marcador de paginação para avançar para os próximos usuários da lista. |
| `in.TeamID` | `string` | Não | Código do workspace consultado para montar a lista de membros. |
| `in.IncludeLocale` | `*bool` | Não | Quando ativo, devolve o idioma e a região configurados em cada usuário. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o lote de usuários retornados pelo Slack junto ao identificador de log, a resposta HTTP do Composio e um erro em caso de falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
limit := int64(100)
includeLocale := true
res, _, err := client.ListAllUsers(ctx, slack.ListAllUsersParams{
	Limit:         &limit,
	IncludeLocale: &includeLocale,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.ListApprovedAdminApps

Lista os aplicativos já aprovados pelos administradores em um espaço de trabalho ou organização organização corporativa, com opção de restringir a aplicativos certificados e paginar os resultados.

**Quando usar:** Útil para manter o catálogo interno de integrações autorizadas atualizado ou conferir se um app já recebeu liberação antes de abrir novo pedido.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListApprovedAdminApps(ctx context.Context, in ListApprovedAdminAppsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de aplicativos retornados por requisição. |
| `in.Cursor` | `string` | Não | Token de continuação para ler a página seguinte de apps aprovados. |
| `in.TeamID` | `string` | Não | Identificador do workspace cujos apps aprovados serão consultados. |
| `in.Certified` | `*bool` | Não | Restringe a lista apenas a aplicativos certificados pelo Slack. |
| `in.EnterpriseID` | `string` | Não | Identificador da organização Enterprise Grid filtrada na consulta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a relação paginada de aplicativos aprovados com o código de log da execução, os metadados HTTP do Composio e um erro se a consulta falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: Exige privilégios administrativos de gerenciamento de aplicativos no Slack.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
limit := int64(50)
res, _, err := client.ListApprovedAdminApps(ctx, slack.ListApprovedAdminAppsParams{
	TeamID: "T07TIME001",
	Limit:  &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.ListApprovedInviteRequests

Retorna os pedidos de convite para o espaço de trabalho que já foram aprovados pela administração, com suporte a paginação por cursor.

**Quando usar:** Ajuda equipes de TI e segurança a auditar quem teve o ingresso aprovado recentemente em workspaces gerenciados no Enterprise Grid.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListApprovedInviteRequests(ctx context.Context, in ListApprovedInviteRequestsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Limit` | `*int64` | Não | Quantidade de solicitações aprovadas devolvidas em cada chamada. |
| `in.Cursor` | `string` | Não | Valor de next_cursor da resposta anterior para prosseguir na paginação. |
| `in.TeamID` | `string` | Não | Código do workspace onde os pedidos de convite foram registrados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a página de solicitações de convite aprovadas e o identificador de execução, a resposta HTTP do Composio e um erro caso a busca seja negada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack bloqueia a leitura se a conta conectada não tiver permissão administrativa para pedidos de convite.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
limit := int64(50)
res, _, err := client.ListApprovedInviteRequests(ctx, slack.ListApprovedInviteRequestsParams{
	TeamID: "T07TIME001",
	Limit:  &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.ListAuthTeams

Lista os espaços de trabalho do Slack aos quais o token conectado tem autorização de acesso, com opção de incluir os endereços dos ícones de cada equipe.

**Quando usar:** Indispensável em organizações com vários workspaces para descobrir quais códigos de equipe podem ser passados nas chamadas seguintes.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListAuthTeams(ctx context.Context, in ListAuthTeamsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Limit` | `*int64` | Não | Número máximo de workspaces retornados por página. |
| `in.Cursor` | `string` | Não | Token obtido em next_cursor de uma resposta anterior para paginar os workspaces. |
| `in.IncludeIcon` | `*bool` | Não | Quando verdadeiro, inclui na resposta as URLs dos ícones de cada workspace. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a página de workspaces autorizados com o identificador de log, a resposta HTTP do Composio e um erro se a verificação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
limit := int64(50)
includeIcon := true
res, _, err := client.ListAuthTeams(ctx, slack.ListAuthTeamsParams{
	Limit:       &limit,
	IncludeIcon: &includeIcon,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.ListAvailableWorkspaces

Identifica os espaços de trabalho do organização corporativa em que o usuário informado participa e nos quais o bot conectado também está autorizado a atuar.

**Quando usar:** Ajuda a escolher o workspace correto para interagir com uma pessoa específica quando a organização opera com múltiplos workspaces.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListAvailableWorkspaces(ctx context.Context, in ListAvailableWorkspacesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.User` | `string` | Sim | Código do usuário (como U0123456789) cujas associações a workspaces serão comparadas. |
| `in.Cursor` | `string` | Não | Marcador de response_metadata.next_cursor para buscar a página seguinte. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a lista paginada de workspaces em comum com o código de log da execução, a resposta HTTP do Composio e um erro em caso de falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `validacao_local`: Retorna erro antes de chamar o Composio quando o identificador do usuário está vazio.
- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.ListAvailableWorkspaces(ctx, slack.ListAvailableWorkspacesParams{
	User: "U07EXEMPLO1",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.ListCanvasesLegacy

Lista documentos colaborativos do Slack filtrando por usuário, canal, espaço de trabalho ou intervalo de criação. Esta ação está marcada como obsoleta na documentação do catálogo do Slack no Composio; prefira a ação substituta atual sempre que disponível.

**Quando usar:** Use somente durante a manutenção de integrações antigas que ainda dependem da listagem legada de canvases antes da migração.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListCanvasesLegacy(ctx context.Context, in ListCanvasesLegacyParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Page` | `*int64` | Não | Número da página de resultados solicitada, iniciando em 1. |
| `in.User` | `string` | Não | Código opcional do autor para listar apenas Canvas criados por essa pessoa. |
| `in.Count` | `*int64` | Não | Quantidade máxima de Canvas retornados por página (de 1 a 1000). |
| `in.TsTo` | `*int64` | Não | Filtra Canvas criados até este timestamp Unix (inclusivo). |
| `in.Channel` | `string` | Não | Código opcional de canal (como C1234567890) para limitar a lista aos Canvas vinculados a ele. |
| `in.TeamID` | `string` | Não | Identificador do workspace onde consultar os Canvas. |
| `in.TsFrom` | `*int64` | Não | Filtra Canvas criados a partir deste timestamp Unix (inclusivo). |
| `in.ShowFilesHiddenByLimit` | `*bool` | Não | Quando verdadeiro, exibe metadados resumidos de arquivos mais antigos ocultos pelo limite de armazenamento do workspace. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a página de canvases encontrados no JSON bruto junto ao identificador de log, a resposta HTTP do Composio e um erro se a consulta falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
page := int64(1)
count := int64(20)
res, _, err := client.ListCanvasesLegacy(ctx, slack.ListCanvasesLegacyParams{
	Channel: "C07CANAL01",
	Page:    &page,
	Count:   &count,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.ListChannelBookmarks

Consulta os favoritos fixados na barra superior de um canal do Slack, trazendo títulos, links e pastas visíveis aos participantes daquele canal.

**Quando usar:** Prático para conferir se um link importante já está fixado no topo do canal antes de criar um favorito novo ou auditar recursos de referência.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListChannelBookmarks(ctx context.Context, in ListChannelBookmarksParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ChannelID` | `string` | Sim | Identificador do canal cujos favoritos serão listados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a lista de favoritos do canal e o identificador de execução, a resposta HTTP do Composio e um erro se a leitura não for autorizada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `validacao_local`: Impede a chamada quando o identificador do canal não é preenchido.
- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.ListChannelBookmarks(ctx, slack.ListChannelBookmarksParams{
	ChannelID: "C07CANAL01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.ListChannelIDPGroups

Lista os grupos do provedor de identidade corporativo vinculados a um canal específico do Slack para controle automático de membros.

**Quando usar:** Necessário ao auditar quais grupos de SSO controlam o acesso a um canal em ambientes Enterprise Grid antes de alterar vínculos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListChannelIDPGroups(ctx context.Context, in ListChannelIDPGroupsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.TeamID` | `string` | Não | Identificador do workspace onde o canal está localizado. |
| `in.ChannelID` | `string` | Sim | Código do canal cujos grupos de IDP associados serão consultados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve os grupos de identidade associados ao canal com o identificador de log, a resposta HTTP do Composio e um erro se a consulta falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `validacao_local`: Falha localmente se o código do canal vier vazio.
- `ErrProviderAPI`: Requer escopos administrativos de Enterprise Grid para consultar vínculos de grupos de identidade.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.ListChannelIDPGroups(ctx, slack.ListChannelIDPGroupsParams{
	TeamID:    "T07TIME001",
	ChannelID: "C07CANAL01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.ListConversationMembers

Obtém a relação paginada dos códigos de usuários que participam de um canal público, canal privado ou mensagem direta em grupo no Slack.

**Quando usar:** Serve para verificar se uma pessoa específica já está em um canal antes de convidá-la ou para calcular quem será alcançado por um comunicado.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListConversationMembers(ctx context.Context, in ListConversationMembersParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de códigos de usuário devolvidos por página. |
| `in.Cursor` | `string` | Não | Token de paginação para buscar o próximo lote de participantes. |
| `in.Channel` | `string` | Não | Código do canal público, privado, DM ou grupo cujos participantes serão listados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a página com os identificadores dos membros e o cursor da próxima página junto ao código de log, a resposta HTTP do Composio e um erro em caso de falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
limit := int64(100)
res, _, err := client.ListConversationMembers(ctx, slack.ListConversationMembersParams{
	Channel: "C07CANAL01",
	Limit:   &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.ListConversations

Lista as conversas de um usuário específico ou da própria conta conectada, abrangendo canais públicos, privados e mensagens diretas conforme o filtro de tipos escolhido.

**Quando usar:** Indicado quando você quer saber exatamente em quais canais e conversas um determinado usuário participa, sem listar todo o workspace.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListConversations(ctx context.Context, in ListConversationsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.User` | `string` | Não | Identificador do usuário cujas conversas devem ser consultadas. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de conversas retornadas em uma página. |
| `in.Types` | `string` | Não | Lista separada por vírgulas com os tipos de conversa desejados, como public_channel, private_channel, mpim ou im. |
| `in.Cursor` | `string` | Não | Token de paginação recebido na consulta anterior para buscar o lote seguinte de conversas. |
| `in.TeamID` | `string` | Não | Identificador do workspace do Slack onde a listagem será feita. |
| `in.ExcludeArchived` | `*bool` | Não | Quando verdadeiro, deixa canais arquivados fora da listagem. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a página de conversas encontradas com o cursor seguinte e o identificador de log, além da resposta HTTP do Composio e de um erro caso a consulta falhe.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
limit := int64(50)
excludeArchived := true
res, _, err := client.ListConversations(ctx, slack.ListConversationsParams{
	User:            "U07EXEMPLO1",
	Types:           "public_channel,private_channel",
	Limit:           &limit,
	ExcludeArchived: &excludeArchived,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.ListCustomEmojis

Lista todos os emojis personalizados cadastrados no espaço de trabalho do Slack e, se solicitado, traz também as categorias de emojis padrão. É uma leitura que não altera nada nem notifica membros.

**Quando usar:** Para montar um seletor de reações próprio, auditar os nomes de emojis internos do time ou validar se um atalho personalizado existe antes de reagir a uma mensagem.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListCustomEmojis(ctx context.Context, in ListCustomEmojisParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.IncludeCategories` | `*bool` | Não | Quando verdadeiro, inclui também as categorias dos emojis Unicode padrão junto com os personalizados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da ferramenta com o mapa de emojis personalizados e seus endereços de imagem em JSON, o identificador de registro da execução, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
includeCategories := true
res, resp, err := client.ListCustomEmojis(context.Background(), slack.ListCustomEmojisParams{
	IncludeCategories: &includeCategories,
})
if err != nil {
	return err
}

var payload map[string]any
if err := res.Decode(&payload); err != nil {
	return err
}
fmt.Printf("status=%d log=%s chaves=%d\n", resp.StatusCode, res.LogID, len(payload))
```

### Client.ListDeniedInviteRequests

Consulta os pedidos de convite ao espaço de trabalho que foram recusados pela administração, com suporte a paginação por cursor. Somente leitura, visível apenas para quem tem permissão administrativa.

**Quando usar:** Em auditorias de segurança ou suporte interno, quando é preciso confirmar se a solicitação de entrada de uma pessoa foi negada anteriormente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListDeniedInviteRequests(ctx context.Context, in ListDeniedInviteRequestsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Limit` | `*int64` | Não | Número máximo de convites recusados trazidos por requisição. |
| `in.Cursor` | `string` | Não | Valor de next_cursor devolvido pela chamada anterior para avançar na paginação. |
| `in.TeamID` | `string` | Não | Código do workspace onde os pedidos de convite foram registrados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da ferramenta com a lista de pedidos negados e o cursor para a próxima página em JSON, o identificador de registro da execução, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusa a consulta se a conta conectada não tiver permissão de administração de convites no workspace informado.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
limit := int64(25)
res, resp, err := client.ListDeniedInviteRequests(context.Background(), slack.ListDeniedInviteRequestsParams{
	TeamID: "T0123456789",
	Limit:  &limit,
})
if err != nil {
	return err
}

fmt.Printf("status=%d log=%s bytes=%d\n", resp.StatusCode, res.LogID, len(res.Data))
```

### Client.ListEnterpriseTeams

Lista os espaços de trabalho vinculados a uma organização Slack organização corporativa, com paginação por cursor e limite por página. Consulta somente leitura, sem efeito nos espaços de trabalho.

**Quando usar:** Ao mapear todos os workspaces da organização antes de sincronizar políticas, usuários ou integrações administrativas em escala corporativa.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListEnterpriseTeams(ctx context.Context, in ListEnterpriseTeamsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Limit` | `*int64` | Não | Teto de workspaces retornados por chamada. |
| `in.Cursor` | `string` | Não | Marcador de página obtido na resposta anterior para continuar a leitura dos workspaces. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Os dados em JSON com os workspaces da organização e o cursor de paginação, junto do identificador de log, da resposta HTTP do Composio e de um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: Falha quando a conta conectada não pertence a um plano Enterprise Grid ou não possui escopo administrativo para listar equipes.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
limit := int64(50)
res, resp, err := client.ListEnterpriseTeams(context.Background(), slack.ListEnterpriseTeamsParams{
	Limit: &limit,
})
if err != nil {
	return err
}

fmt.Printf("status=%d log=%s bytes=%d\n", resp.StatusCode, res.LogID, len(res.Data))
```

### Client.ListFiles

Lista arquivos compartilhados no Slack que a conta conectada tem permissão para ver, filtrando por canal, autor, tipo de arquivo e intervalo de datas. Não modifica nem baixa os arquivos.

**Quando usar:** Para localizar documentos enviados em um canal específico durante determinado período ou conferir anexos publicados por um integrante da equipe.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListFiles(ctx context.Context, in ListFilesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Page` | `string` | Não | Número da página desejada na listagem paginada. |
| `in.User` | `string` | Não | Filtra somente arquivos enviados pelo usuário informado. |
| `in.Count` | `string` | Não | Quantidade de arquivos exibida por página de resultados. |
| `in.TsTo` | `*int64` | Não | Carimbo Unix (inclusive) que limita a listagem a arquivos criados até esse momento. |
| `in.Types` | `string` | Não | Tipos de arquivo aceitos, separados por vírgula (por exemplo, images, pdfs ou snippets). |
| `in.Channel` | `string` | Não | Restringe a busca aos arquivos compartilhados em um canal específico, informado pelo ID do canal. |
| `in.TeamID` | `string` | Não | Código do workspace do Slack onde os arquivos serão consultados. |
| `in.TsFrom` | `*int64` | Não | Carimbo Unix (inclusive) que filtra apenas arquivos criados a partir desse instante. |
| `in.ShowFilesHiddenByLimit` | `*bool` | Não | Quando ativo, exibe metadados resumidos de arquivos ocultos por antiguidade ou por excesso de cota de armazenamento do workspace. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado em JSON com os metadados dos arquivos encontrados e dados de paginação, além do identificador de registro da execução, da resposta HTTP do Composio e de um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
tsFrom := int64(1735689600)
showHidden := false
res, resp, err := client.ListFiles(context.Background(), slack.ListFilesParams{
	Channel:                "C0123456789",
	Types:                  "pdfs,images",
	Count:                  "20",
	Page:                   "1",
	TsFrom:                 &tsFrom,
	ShowFilesHiddenByLimit: &showHidden,
})
if err != nil {
	return err
}

fmt.Printf("status=%d log=%s bytes=%d\n", resp.StatusCode, res.LogID, len(res.Data))
```

### Client.ListPendingInviteRequests

Recupera os pedidos de convite ao espaço de trabalho que ainda aguardam aprovação administrativa, com paginação por cursor. Apenas consulta a fila atual sem aprovar nem recusar solicitações.

**Quando usar:** Para exibir uma fila de aprovação interna ou acompanhar quantas pessoas aguardam liberação de acesso ao workspace.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPendingInviteRequests(ctx context.Context, in ListPendingInviteRequestsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Limit` | `*int64` | Não | Limite de solicitações pendentes retornadas por chamada. |
| `in.Cursor` | `string` | Não | Indicador de continuação retirado do campo next_cursor da página anterior. |
| `in.TeamID` | `string` | Não | Identificador do workspace ao qual os pedidos de convite pertencem. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON retornado pelo Slack contendo os pedidos pendentes e o próximo cursor de paginação, acompanhado do identificador de log, da resposta HTTP do Composio e de um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack retorna erro quando a conta não tem permissão administrativa sobre convites ou o identificador do workspace é inválido.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
limit := int64(20)
res, resp, err := client.ListPendingInviteRequests(context.Background(), slack.ListPendingInviteRequestsParams{
	TeamID: "T0123456789",
	Limit:  &limit,
})
if err != nil {
	return err
}

fmt.Printf("status=%d log=%s bytes=%d\n", resp.StatusCode, res.LogID, len(res.Data))
```

### Client.ListPinnedItems

Lista todas as mensagens e arquivos fixados em um canal específico do Slack, refletindo exatamente os itens fixados visíveis aos participantes daquele canal. Somente leitura.

**Quando usar:** Para consultar avisos importantes, links de referência ou comunicados que o time deixou fixados no topo de um canal.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPinnedItems(ctx context.Context, in ListPinnedItemsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Channel` | `string` | Sim | Identificador do canal de onde os itens fixados serão lidos. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON com os itens fixados do canal, o identificador de registro da execução no Composio, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: Ocorre quando o canal informado não existe ou a conta conectada não tem acesso a ele.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, resp, err := client.ListPinnedItems(context.Background(), slack.ListPinnedItemsParams{
	Channel: "C0123456789",
})
if err != nil {
	return err
}

fmt.Printf("status=%d log=%s bytes=%d\n", resp.StatusCode, res.LogID, len(res.Data))
```

### Client.ListReminders

Retorna os lembretes criados pelo usuário autenticado ou destinados a ele no espaço de trabalho conectado. É uma consulta privada que lê apenas os lembretes acessíveis à conta autenticada.

**Quando usar:** Antes de criar um novo lembrete duplicado ou para montar um resumo diário de pendências agendadas no Slack.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListReminders(ctx context.Context, in ListRemindersParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.TeamID` | `string` | Não | Identificador do workspace do Slack quando o token precisa escolher o time de destino. |

**Retorno:** `(ToolResult, *composio.Response, error)`. A lista de lembretes em JSON com horários e status de conclusão, o identificador de log da execução, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, resp, err := client.ListReminders(context.Background(), slack.ListRemindersParams{
	TeamID: "T0123456789",
})
if err != nil {
	return err
}

fmt.Printf("status=%d log=%s bytes=%d\n", resp.StatusCode, res.LogID, len(res.Data))
```

### Client.ListRemoteFiles

Lista arquivos remotos cadastrados no Slack que a conta conectada pode visualizar, com filtros opcionais por canal e intervalo de criação. Somente leitura, sem alterar nem remover registros.

**Quando usar:** Para conferir quais documentos hospedados fora do Slack já foram indexados em um canal ou sincronizar identificadores externos com o seu sistema.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListRemoteFiles(ctx context.Context, in ListRemoteFilesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Limit` | `*int64` | Não | Máximo de arquivos remotos devolvidos por página. |
| `in.TsTo` | `*float64` | Não | Timestamp final (inclusive) para encerrar a janela de criação dos arquivos. |
| `in.Cursor` | `string` | Não | Marcador de paginação devolvido pela requisição anterior para carregar mais registros. |
| `in.Channel` | `string` | Não | Filtra arquivos remotos compartilhados no canal informado pelo seu ID. |
| `in.TsFrom` | `*float64` | Não | Timestamp inicial (inclusive) para trazer arquivos criados a partir dessa data. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Os metadados dos arquivos remotos e o cursor de paginação em JSON, além do identificador de registro da execução, da resposta HTTP do Composio e de um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
limit := int64(30)
tsFrom := float64(1735689600)
res, resp, err := client.ListRemoteFiles(context.Background(), slack.ListRemoteFilesParams{
	Channel: "C0123456789",
	Limit:   &limit,
	TsFrom:  &tsFrom,
})
if err != nil {
	return err
}

fmt.Printf("status=%d log=%s bytes=%d\n", resp.StatusCode, res.LogID, len(res.Data))
```

### Client.ListRestrictedAdminApps

Lista os aplicativos marcados como restritos pela administração em um espaço de trabalho ou organização organização corporativa, permitindo filtrar apenas aplicativos certificados. Somente leitura.

**Quando usar:** Para revisar a política de bloqueio de integrações da empresa ou verificar se um aplicativo está impedido de ser instalado pelos colaboradores.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListRestrictedAdminApps(ctx context.Context, in ListRestrictedAdminAppsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Limit` | `*int64` | Não | Total máximo de aplicativos devolvidos em cada consulta. |
| `in.Cursor` | `string` | Não | Ponteiro de paginação obtido em response_metadata.next_cursor para buscar o próximo bloco. |
| `in.TeamID` | `string` | Não | Identificador do workspace do qual se deseja listar os aplicativos restritos. |
| `in.Certified` | `*bool` | Não | Quando marcado como verdadeiro, restringe a saída apenas a aplicativos certificados. |
| `in.EnterpriseID` | `string` | Não | Identificador da organização Enterprise Grid onde os aplicativos restritos serão consultados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON com os aplicativos restritos e o cursor da próxima página, o identificador de registro da execução, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: Recusado pelo Slack se a conta conectada não tiver permissão administrativa para consultar aplicativos restritos.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
limit := int64(25)
certified := true
res, resp, err := client.ListRestrictedAdminApps(context.Background(), slack.ListRestrictedAdminAppsParams{
	TeamID:    "T0123456789",
	Limit:     &limit,
	Certified: &certified,
})
if err != nil {
	return err
}

fmt.Printf("status=%d log=%s bytes=%d\n", resp.StatusCode, res.LogID, len(res.Data))
```

### Client.ListScheduledMessages

Consulta mensagens que ainda estão na fila de envio agendado da conta conectada, podendo filtrar por canal e janela de horário. Nenhum participante do canal é notificado e nada é enviado.

**Quando usar:** Para revisar comunicados programados antes da publicação ou obter o identificador de uma mensagem agendada que precisa ser cancelada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListScheduledMessages(ctx context.Context, in ListScheduledMessagesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Limit` | `*int64` | Não | Número máximo de mensagens agendadas por página, entre 1 e 1000. |
| `in.Cursor` | `string` | Não | Marcador de paginação extraído de response_metadata.next_cursor para continuar a listagem. |
| `in.Latest` | `string` | Não | Timestamp Unix exclusivo que define o limite superior do horário de envio. |
| `in.Oldest` | `string` | Não | Timestamp Unix inclusivo que marca o início do intervalo de horários consultado. |
| `in.Channel` | `string` | Não | ID ou nome do canal, grupo privado ou mensagem direta cujos agendamentos serão listados. |
| `in.TeamID` | `string` | Não | Código do workspace do Slack onde os agendamentos estão registrados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado em JSON com as mensagens pendentes de envio e dados de paginação, o identificador de registro da execução, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
limit := int64(50)
res, resp, err := client.ListScheduledMessages(context.Background(), slack.ListScheduledMessagesParams{
	Channel: "C0123456789",
	Limit:   &limit,
})
if err != nil {
	return err
}

fmt.Printf("status=%d log=%s bytes=%d\n", resp.StatusCode, res.LogID, len(res.Data))
```

### Client.ListSlackListItems

Lê as linhas de uma Slack List informada, trazendo itens ativos por padrão ou itens arquivados quando solicitado, respeitando a visibilidade da conta conectada. Operação somente leitura.

**Quando usar:** Para sincronizar tarefas, solicitações ou registros mantidos em uma Slack List com outro sistema ou gerar relatórios de acompanhamento.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListSlackListItems(ctx context.Context, in ListSlackListItemsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Limit` | `*int64` | Não | Máximo de linhas retornadas por página; pode vir menos ao chegar ao final da lista. |
| `in.Cursor` | `string` | Não | Marcador de paginação usado para avançar para os próximos itens da lista. |
| `in.ListID` | `string` | Sim | Identificador da Slack List cujas linhas serão consultadas. |
| `in.Archived` | `*bool` | Não | Quando verdadeiro, traz os itens arquivados da lista em vez dos itens ativos. |

**Retorno:** `(ToolResult, *composio.Response, error)`. As linhas da lista e o cursor para páginas seguintes em JSON, além do identificador de log, da resposta HTTP do Composio e de um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack falha a consulta quando o identificador da lista não existe ou a conta conectada não tem acesso de leitura.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
limit := int64(50)
archived := false
res, resp, err := client.ListSlackListItems(context.Background(), slack.ListSlackListItemsParams{
	ListID:   "F0123456789",
	Limit:    &limit,
	Archived: &archived,
})
if err != nil {
	return err
}

fmt.Printf("status=%d log=%s bytes=%d\n", resp.StatusCode, res.LogID, len(res.Data))
```

### Client.ListStarredItems

Lista mensagens, arquivos e canais marcados com estrela pela conta autenticada no Slack. É uma leitura particular que não altera os favoritos nem aparece para outros usuários.

**Quando usar:** Para exportar itens salvos como favoritos pela pessoa conectada ou reunir referências marcadas durante o dia de trabalho.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListStarredItems(ctx context.Context, in ListStarredItemsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Page` | `*int64` | Não | Número da página de resultados desejada. |
| `in.Count` | `*int64` | Não | Quantidade de itens retornada em cada página no modo de paginação por número. |
| `in.Limit` | `*int64` | Não | Limite máximo de itens favoritados por chamada. |
| `in.Cursor` | `string` | Não | Token de paginação baseado em cursor para avançar pelos itens salvos. |
| `in.TeamID` | `string` | Não | Identificador do workspace do Slack onde os itens com estrela serão lidos. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON com os itens favoritados e informações de paginação, junto do identificador de log da execução, da resposta HTTP do Composio e de um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
limit := int64(25)
res, resp, err := client.ListStarredItems(context.Background(), slack.ListStarredItemsParams{
	TeamID: "T0123456789",
	Limit:  &limit,
})
if err != nil {
	return err
}

fmt.Printf("status=%d log=%s bytes=%d\n", resp.StatusCode, res.LogID, len(res.Data))
```

### Client.ListUnreadChannelMessages

Busca as mensagens ainda não lidas pela conta conectada em um canal específico, com opção de incluir metadados completos. Apenas lê o histórico recente sem marcar as mensagens como lidas.

**Quando usar:** Para montar um resumo de novidades pendentes em um canal movimentado ou acionar triagens automáticas só sobre o que chegou depois da última leitura.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListUnreadChannelMessages(ctx context.Context, in ListUnreadChannelMessagesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de mensagens não lidas devolvidas por página, de 1 a 1000. |
| `in.Cursor` | `string` | Não | Valor de next_cursor de uma resposta anterior para seguir lendo páginas seguintes. |
| `in.Channel` | `string` | Sim | Identificador do canal cujas mensagens não lidas serão recuperadas. |
| `in.IncludeAllMetadata` | `*bool` | Não | Quando verdadeiro, inclui todos os blocos de metadados associados a cada mensagem. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON com as mensagens não lidas do canal e o cursor de paginação, acompanhado do identificador de log, da resposta HTTP do Composio e de um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack retorna erro se o canal não for encontrado ou se a conta conectada não for membro de um canal privado.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
limit := int64(50)
includeMeta := true
res, resp, err := client.ListUnreadChannelMessages(context.Background(), slack.ListUnreadChannelMessagesParams{
	Channel:            "C0123456789",
	Limit:              &limit,
	IncludeAllMetadata: &includeMeta,
})
if err != nil {
	return err
}

fmt.Printf("status=%d log=%s bytes=%d\n", resp.StatusCode, res.LogID, len(res.Data))
```

### Client.ListUserGroupMembers

Retorna os identificadores de todos os usuários que fazem parte de um grupo de usuários do Slack, com opção de consultar também grupos desativados. Operação somente leitura.

**Quando usar:** Para verificar quem receberia uma menção a um grupo de plantão ou sincronizar membros de um time do Slack com permissões em outra ferramenta.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListUserGroupMembers(ctx context.Context, in ListUserGroupMembersParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.TeamID` | `string` | Não | Identificador do workspace do Slack ao qual o grupo pertence. |
| `in.Usergroup` | `string` | Sim | Código do grupo de usuários do qual se deseja listar os integrantes. |
| `in.IncludeDisabled` | `*bool` | Não | Quando verdadeiro, permite consultar membros mesmo se o grupo estiver desativado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON com a lista de identificadores dos integrantes do grupo, o identificador de registro da execução, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: Ocorre se o grupo informado não existir, estiver desativado sem permissão de inclusão ou a conta não tiver escopo de leitura de grupos.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
includeDisabled := false
res, resp, err := client.ListUserGroupMembers(context.Background(), slack.ListUserGroupMembersParams{
	Usergroup:       "S0123456789",
	IncludeDisabled: &includeDisabled,
})
if err != nil {
	return err
}

fmt.Printf("status=%d log=%s bytes=%d\n", resp.StatusCode, res.LogID, len(res.Data))
```

### Client.ListUserGroups

Lista os grupos de usuários cadastrados no espaço de trabalho, podendo trazer a contagem de membros, os identificadores de cada integrante e grupos desativados. Não altera nenhum grupo.

**Quando usar:** Para descobrir o identificador de um grupo pelo seu nome antes de atualizar integrantes ou mapear todos os grupos de menção ativos na empresa.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListUserGroups(ctx context.Context, in ListUserGroupsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.TeamID` | `string` | Não | Identificador do workspace do Slack onde os grupos serão listados. |
| `in.IncludeCount` | `*bool` | Não | Quando verdadeiro, inclui a contagem total de membros em cada grupo. |
| `in.IncludeUsers` | `*bool` | Não | Quando verdadeiro, devolve a lista de IDs de usuários pertencentes a cada grupo. |
| `in.IncludeDisabled` | `*bool` | Não | Quando verdadeiro, traz também grupos de usuários desativados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Os dados dos grupos de usuários em JSON, o identificador de log da execução, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
includeCount := true
includeUsers := true
res, resp, err := client.ListUserGroups(context.Background(), slack.ListUserGroupsParams{
	TeamID:       "T0123456789",
	IncludeCount: &includeCount,
	IncludeUsers: &includeUsers,
})
if err != nil {
	return err
}

fmt.Printf("status=%d log=%s bytes=%d\n", resp.StatusCode, res.LogID, len(res.Data))
```

### Client.ListUserReactions

Lista os itens aos quais um usuário específico reagiu com emoji no Slack, respeitando os canais que a conta conectada pode enxergar. Leitura pura, sem alterar reações existentes.

**Quando usar:** Para acompanhar aprovações feitas por emoji em canais de operação ou recuperar mensagens que uma pessoa marcou com uma reação específica.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListUserReactions(ctx context.Context, in ListUserReactionsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Full` | `*bool` | Não | Quando verdadeiro, traz a lista completa de reações, podendo incluir itens que já foram apagados. |
| `in.Page` | `*int64` | Não | Número da página de resultados a ser carregada. |
| `in.User` | `string` | Não | Identificador do usuário cujas reações devem ser listadas. |
| `in.Count` | `*int64` | Não | Quantidade de itens com reação retornada por página. |
| `in.Limit` | `*int64` | Não | Número máximo de registros por página; a resposta pode trazer menos itens. |
| `in.Cursor` | `string` | Não | Marcador de paginação para continuar buscando reações nas chamadas seguintes. |
| `in.TeamID` | `string` | Não | Código do workspace do Slack onde as reações serão consultadas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON com as mensagens e arquivos reagidos e os dados de paginação, o identificador de log da execução, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
full := true
limit := int64(25)
res, resp, err := client.ListUserReactions(context.Background(), slack.ListUserReactionsParams{
	User:  "U0123456789",
	Full:  &full,
	Limit: &limit,
})
if err != nil {
	return err
}

fmt.Printf("status=%d log=%s bytes=%d\n", resp.StatusCode, res.LogID, len(res.Data))
```

### Client.ListWorkspaceAdmins

Lista os administradores de um espaço de trabalho específico do Slack, com suporte a paginação por cursor. Consulta administrativa somente leitura.

**Quando usar:** Em rotinas de revisão de acessos privilegiados ou para identificar quem tem permissão de administração em um workspace antes de escalar um chamado.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListWorkspaceAdmins(ctx context.Context, in ListWorkspaceAdminsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Limit` | `*int64` | Não | Máximo de administradores retornados por página. |
| `in.Cursor` | `string` | Não | Marcador de paginação para recuperar páginas adicionais de administradores. |
| `in.TeamID` | `string` | Sim | Identificador do workspace cujos administradores serão consultados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON com os identificadores dos administradores e o próximo cursor de paginação, acompanhado do identificador de log, da resposta HTTP do Composio e de um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack rejeita a chamada se a conta conectada não tiver permissão administrativa sobre o workspace indicado.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
limit := int64(50)
res, resp, err := client.ListWorkspaceAdmins(context.Background(), slack.ListWorkspaceAdminsParams{
	TeamID: "T0123456789",
	Limit:  &limit,
})
if err != nil {
	return err
}

fmt.Printf("status=%d log=%s bytes=%d\n", resp.StatusCode, res.LogID, len(res.Data))
```

### Client.ListWorkspaceOwners

Lista os proprietários de um espaço de trabalho do Slack, com paginação por cursor e limite configurável. Apenas consulta os papéis atuais sem alterar permissões.

**Quando usar:** Para auditorias de governança que precisam confirmar quem detém o papel de proprietário em cada workspace da organização.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListWorkspaceOwners(ctx context.Context, in ListWorkspaceOwnersParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de proprietários devolvida na resposta. |
| `in.Cursor` | `string` | Não | Valor de next_cursor obtido na chamada anterior para buscar a próxima página. |
| `in.TeamID` | `string` | Sim | Identificador do workspace onde os proprietários serão listados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON com os identificadores dos proprietários e o cursor de continuação, além do identificador de registro da execução, da resposta HTTP do Composio e de um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: Falha quando a conta não possui escopo administrativo exigido pelo Slack ou o identificador do workspace não é reconhecido.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
limit := int64(50)
res, resp, err := client.ListWorkspaceOwners(context.Background(), slack.ListWorkspaceOwnersParams{
	TeamID: "T0123456789",
	Limit:  &limit,
})
if err != nil {
	return err
}

fmt.Printf("status=%d log=%s bytes=%d\n", resp.StatusCode, res.LogID, len(res.Data))
```

### Client.ListWorkspaceUsers

Lista usuários de um espaço de trabalho pela interface administrativa do Slack, com filtros opcionais para contas ativas, convidados e espaços de trabalho de contas desativadas. Operação somente leitura.

**Quando usar:** Para auditar contas de convidados com data de expiração ou levantar usuários ativos e inativos em um ambiente corporativo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListWorkspaceUsers(ctx context.Context, in ListWorkspaceUsersParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Limit` | `*int64` | Não | Limite máximo de contas devolvidas por página. |
| `in.Cursor` | `string` | Não | Token de paginação para carregar a próxima página de usuários. |
| `in.TeamID` | `string` | Não | Identificador do workspace do Slack (como T123456789) de onde os usuários serão listados. |
| `in.IsActive` | `*bool` | Não | Filtra os usuários conforme estejam ativos ou inativos no workspace. |
| `in.OnlyGuests` | `*bool` | Não | Quando verdadeiro, retorna somente contas de convidados e suas datas de expiração no workspace. |
| `in.IncludeDeactivatedUserWorkspaces` | `*bool` | Não | Aplicável apenas com tokens de organização, incluindo informações de workspaces de contas desativadas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Os registros de usuários e o cursor de paginação em JSON, o identificador de registro da execução, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusa a consulta quando a conta conectada não tem permissão administrativa para listar usuários do workspace.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
limit := int64(50)
isActive := true
onlyGuests := false
res, resp, err := client.ListWorkspaceUsers(context.Background(), slack.ListWorkspaceUsersParams{
	TeamID:     "T0123456789",
	Limit:      &limit,
	IsActive:   &isActive,
	OnlyGuests: &onlyGuests,
})
if err != nil {
	return err
}

fmt.Printf("status=%d log=%s bytes=%d\n", resp.StatusCode, res.LogID, len(res.Data))
```

### Client.LookupCanvasSections

Localiza seções dentro de um documento colaborativo do Slack que correspondem a critérios de busca em JSON, retornando seus identificadores para leitura ou edição posterior. Não altera o conteúdo do documento colaborativo.

**Quando usar:** Antes de atualizar um trecho específico de um documento colaborativo no Slack, quando é preciso descobrir o identificador exato da seção pelo texto ou tipo de bloco.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) LookupCanvasSections(ctx context.Context, in LookupCanvasSectionsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Criteria` | `json.RawMessage` | Sim | Objeto JSON com os filtros de busca usados para encontrar as seções desejadas no documento. |
| `in.CanvasID` | `string` | Sim | Identificador único do Canvas onde as seções serão procuradas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON com as seções encontradas no canvas, o identificador de log da execução, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: Ocorre quando o canvas informado não existe, os critérios enviados são rejeitados pelo Slack ou a conta não tem acesso ao documento.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
criteria := json.RawMessage(`{"section_types":["any_header"],"contains_text":"Resumo"}`)
res, resp, err := client.LookupCanvasSections(context.Background(), slack.LookupCanvasSectionsParams{
	CanvasID: "F0123456789",
	Criteria: criteria,
})
if err != nil {
	return err
}

fmt.Printf("status=%d log=%s bytes=%d\n", resp.StatusCode, res.LogID, len(res.Data))
```

### Client.OpenDM

Abre ou retoma uma conversa direta individual ou em grupo entre a conta conectada e os usuários indicados, criando o canal privado visível apenas aos participantes caso ainda não exista (a menos que a criação seja bloqueada). Esta ação de escrita nunca é repetida automaticamente.

**Quando usar:** Antes de enviar uma mensagem direta a uma pessoa ou a um pequeno grupo, para obter o identificador da conversa onde a mensagem será postada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) OpenDM(ctx context.Context, in OpenDMParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Users` | `string` | Não | IDs de usuários separados por vírgula (1 para DM individual ou de 2 a 8 para grupo direto). |
| `in.Channel` | `string` | Não | ID ou nome de uma conversa direta ou em grupo já existente para reabrir. |
| `in.ReturnIm` | `*bool` | Não | Quando verdadeiro, devolve o objeto completo do canal de mensagem direta na resposta. |
| `in.PreventCreation` | `*bool` | Não | Quando verdadeiro, impede a criação de uma nova conversa caso ela ainda não exista. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON com o identificador e, se solicitado, o objeto completo da conversa aberta, junto do identificador de log, da resposta HTTP do Composio e de um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A abertura pode ter sido concluída no Slack, mas a resposta voltou ilegível. Consulte as conversas existentes antes de tentar abrir novamente.
- `ErrProviderAPI`: O Slack recusa a abertura se algum usuário for inválido, estiver desativado ou exceder o limite de participantes de uma conversa direta em grupo.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
returnIM := true
res, resp, err := client.OpenDM(context.Background(), slack.OpenDMParams{
	Users:    "U0123456789",
	ReturnIm: &returnIM,
})
if errors.Is(err, composio.ErrWriteResponseUnreadable) {
	log.Printf("verifique no Slack se a conversa direta foi aberta: %v", err)
	return
}
if err != nil {
	return err
}

fmt.Printf("status=%d log=%s bytes=%d\n", resp.StatusCode, res.LogID, len(res.Data))
```

### Client.PinItem

Fixa uma mensagem existente na lista de itens fixados do canal indicado, deixando o destaque visível para todos os membros com acesso ao canal e registrando a ação no histórico. Por ser uma operação de escrita, não há repetição automática em caso de falha.

**Quando usar:** Logo após publicar um comunicado de incidente, uma pauta semanal ou um link de referência que precisa ficar fácil de encontrar no topo do canal.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) PinItem(ctx context.Context, in PinItemParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Channel` | `string` | Sim | Identificador do canal onde a mensagem ficará fixada. |
| `in.Timestamp` | `string` | Sim | Identificador temporal da mensagem no formato do Slack (segundos.microssegundos, como 1624464000.000200). |

**Retorno:** `(ToolResult, *composio.Response, error)`. A confirmação da operação em JSON, o identificador de registro da execução no Composio, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A fixação pode já ter sido aplicada no canal, mas a resposta não pôde ser lida. Confira os itens fixados do canal antes de repetir.
- `ErrProviderAPI`: O Slack recusa quando a mensagem já está fixada, o carimbo de data e hora não corresponde a nenhuma mensagem ou a conta não pode fixar itens no canal.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, resp, err := client.PinItem(context.Background(), slack.PinItemParams{
	Channel:   "C0123456789",
	Timestamp: "1735689600.000200",
})
if errors.Is(err, composio.ErrWriteResponseUnreadable) {
	log.Printf("confira os itens fixados do canal antes de repetir: %v", err)
	return
}
if err != nil {
	return err
}

fmt.Printf("status=%d log=%s bytes=%d\n", resp.StatusCode, res.LogID, len(res.Data))
```

### Client.RTMConnect

Inicia uma sessão da API de mensagens em tempo real do Slack e devolve o endereço de WebSocket junto com dados básicos do espaço de trabalho e da conta conectada, sem enviar mensagens nem alterar canais.

**Quando usar:** Para obter a URL de conexão em tempo real de forma leve, trazendo apenas as informações essenciais para abrir o fluxo de eventos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) RTMConnect(ctx context.Context, in RTMConnectParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.PresenceSub` | `*bool` | Não | Quando verdadeiro, entrega eventos de presença somente para os usuários assinados explicitamente. |
| `in.BatchPresenceAware` | `*bool` | Não | Quando verdadeiro, agrupa entregas de eventos de presença enviados por assinatura. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON com o endereço WebSocket da sessão e metadados resumidos do workspace, além do identificador de log, da resposta HTTP do Composio e de um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
presenceSub := true
batchPresence := true
res, resp, err := client.RTMConnect(context.Background(), slack.RTMConnectParams{
	PresenceSub:        &presenceSub,
	BatchPresenceAware: &batchPresence,
})
if err != nil {
	return err
}

fmt.Printf("status=%d log=%s bytes=%d\n", resp.StatusCode, res.LogID, len(res.Data))
```

### Client.RTMStartLegacy

Inicia uma sessão legada de mensagens em tempo real do Slack retornando o endereço de WebSocket e o estado inicial completo do espaço de trabalho. Marcado como descontinuado na documentação do pacote; prefira a conexão em tempo real mais enxuta para novas integrações.

**Quando usar:** Somente ao manter código antigo que ainda depende do carregamento completo inicial de canais, usuários e contadores de não lidas na abertura da sessão.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) RTMStartLegacy(ctx context.Context, in RTMStartLegacyParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.NoLatest` | `*bool` | Não | Quando verdadeiro, omite os timestamps da última mensagem de canais, grupos e DMs. |
| `in.MpimAware` | `*bool` | Não | Quando verdadeiro, retorna conversas diretas em grupo (MPIMs) separadamente na carga inicial. |
| `in.NoUnreads` | `*bool` | Não | Quando verdadeiro, deixa de calcular e retornar a contagem de mensagens não lidas por canal. |
| `in.PresenceSub` | `*bool` | Não | Restringe eventos de presença apenas aos usuários inscritos pelo cliente. |
| `in.SimpleLatest` | `*bool` | Não | Quando verdadeiro, envia somente o timestamp da mensagem mais recente de cada canal em vez do objeto completo. |
| `in.IncludeLocale` | `*bool` | Não | Quando verdadeiro, inclui a configuração de idioma de usuários e canais na resposta inicial. |
| `in.BatchPresenceAware` | `*bool` | Não | Agrupa notificações de presença recebidas por assinatura. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON com a URL de WebSocket e o estado inicial do workspace, o identificador de log da execução, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack pode rejeitar aplicativos mais novos que não têm suporte à abertura legada de sessão em tempo real.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
mpimAware := true
noUnreads := true
res, resp, err := client.RTMStartLegacy(context.Background(), slack.RTMStartLegacyParams{
	MpimAware: &mpimAware,
	NoUnreads: &noUnreads,
})
if err != nil {
	return err
}

fmt.Printf("status=%d log=%s bytes=%d\n", resp.StatusCode, res.LogID, len(res.Data))
```

### Client.ReadAuditLogs

Consulta o registro de auditoria da organização no Slack, visível apenas para administradores com permissão de auditoria, permitindo filtrar eventos por autor, tipo de ação, recurso afetado e intervalo de datas.

**Quando usar:** Ideal para rotinas de conformidade, investigação de incidentes de segurança ou exportação periódica de trilhas administrativas no Enterprise Grid.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ReadAuditLogs(ctx context.Context, in ReadAuditLogsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Actor` | `string` | Não | ID do usuário que executou as ações registradas. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de entradas de auditoria retornadas por página (até 9999). |
| `in.Action` | `string` | Não | Lista separada por vírgulas com até 30 tipos de ação para filtrar nos logs. |
| `in.Cursor` | `string` | Não | Token de paginação vindo de response_metadata.next_cursor para avançar no histórico. |
| `in.Entity` | `string` | Não | Identificador do recurso (como canal, usuário ou app) afetado pelas ações. |
| `in.Latest` | `*int64` | Não | Timestamp Unix inclusivo do registro mais recente a incluir na consulta. |
| `in.Oldest` | `*int64` | Não | Timestamp Unix inclusivo do registro mais antigo a incluir na consulta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da execução com o identificador do registro e os dados brutos da página de eventos em JSON, a resposta HTTP do Composio e um erro caso a consulta falhe.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
limit := int64(50)
oldest := int64(1735689600)
res, resp, err := client.ReadAuditLogs(context.Background(), slack.ReadAuditLogsParams{
	Action: "user_login,channel_created",
	Oldest: &oldest,
	Limit:  &limit,
})
if err != nil {
	return err
}

fmt.Println(res.LogID, resp.StatusCode, len(res.Data))
```

### Client.ReadThread

Percorre todas as páginas de uma conversa em tópico no Slack e devolve as mensagens visíveis à conta conectada naquele canal ou mensagem direta, já ordenadas da mais antiga para a mais recente.

**Quando usar:** Serve para montar resumos de discussões longas, sincronizar histórico de atendimento ou recuperar todo o contexto antes de responder a um tópico.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ReadThread(ctx context.Context, req ReadThreadRequest) (ThreadResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Channel` | `string` | Sim | ID do canal ou da mensagem direta onde a thread está localizada (obrigatório). |
| `req.ThreadTS` | `string` | Sim | Timestamp da mensagem principal que deu origem à thread, no formato do Slack (obrigatório). |
| `req.PageSize` | `int64` | Não | Sobrescreve opcionalmente a quantidade de mensagens pedida ao Slack por página (maior que zero). |
| `req.MaxPages` | `int` | Não | Teto de páginas consultadas na paginação automática (padrão 50; não aceita valor negativo). |
| `req.MaxMessages` | `int` | Não | Limite opcional para o total de mensagens acumuladas na resposta (deve ser maior que zero). |
| `req.Oldest` | `string` | Não | Timestamp limite inferior para trazer apenas mensagens a partir desse ponto. |
| `req.Latest` | `string` | Não | Timestamp limite superior para trazer apenas mensagens até esse ponto. |
| `req.Inclusive` | `*bool` | Não | Inclui as mensagens exatamente nos limites de Oldest ou Latest; informar este campo sem um dos dois limites é recusado antes do envio. |
| `req.IncludeAllMetadata` | `bool` | Não | Quando verdadeiro, solicita ao Slack os metadados completos de cada mensagem da thread. |

**Retorno:** `(ThreadResult, error)`. Devolve a estrutura do tópico contendo a mensagem raiz, a lista ordenada de mensagens, indicadores de paginação e truncamento, os registros de execução acumulados e um erro se a leitura for interrompida.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Channel` | `string` | Identificador do canal onde a thread está localizada. |
| `ThreadTS` | `string` | Timestamp da mensagem raiz que identifica a thread consultada. |
| `Parent` | `*ThreadMessage` | Ponteiro para a mensagem raiz da thread quando encontrada na leitura. |
| `Messages` | `[]ThreadMessage` | Mensagens lidas da thread, já ordenadas cronologicamente pelo timestamp. |
| `ExpectedReplyCount` | `*int64` | Quantidade de respostas esperada segundo o contador da mensagem raiz, quando disponível. |
| `PagesRead` | `int` | Total de páginas consultadas na API do Slack. |
| `NextCursor` | `string` | Cursor para retomar a leitura caso a parada tenha ocorrido por limite de páginas; omitido quando cortado por limite de mensagens. |
| `Truncated` | `bool` | Verdadeiro quando ainda havia mensagens além dos limites de páginas ou quantidade configurados. |
| `LogIDs` | `[]string` | Identificadores de log do Composio referentes a cada página consultada. |
| `Raw` | `json.RawMessage` | Payload JSON bruto da última página retornada. |
| `Raws` | `[]json.RawMessage` | Lista com os payloads JSON brutos de todas as páginas lidas. |

**Erros para tratar:**

- `ErrRepeatedCursor`: Retornado quando o Slack devolve um cursor de paginação já visitado na mesma leitura; as mensagens coletadas até o momento ainda vêm preenchidas no resultado.
- `ErrUnrecognizedResponse`: Retornado quando a resposta do Composio não traz o objeto esperado com a lista de mensagens do tópico.
- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
thread, err := client.ReadThread(context.Background(), slack.ReadThreadRequest{
	Channel:     "C01DEMO1234",
	ThreadTS:    "1735700000.000100",
	PageSize:    50,
	MaxPages:    5,
	MaxMessages: 100,
})
if err != nil {
	return err
}

fmt.Printf("Mensagens lidas: %d (truncado=%t)\n", len(thread.Messages), thread.Truncated)
```

### Client.RemoveCallParticipants

Retira participantes registrados de uma chamada externa criada no Slack, atualizando a lista de presença exibida no cartão da chamada dentro dos canais onde ela foi compartilhada.

**Quando usar:** Aplique quando uma integração de videoconferência detecta que pessoas saíram da sala e precisa manter o cartão da chamada sincronizado no Slack.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) RemoveCallParticipants(ctx context.Context, in RemoveCallParticipantsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Identificador da chamada retornado ao cadastrá-la no Slack. |
| `in.Users` | `string` | Sim | Lista de participantes que devem ser removidos da chamada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da chamada com o identificador de execução e o JSON retornado, a resposta HTTP do Composio e um erro se a remoção falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, resp, err := client.RemoveCallParticipants(context.Background(), slack.RemoveCallParticipantsParams{
	ID:    "R01CALL9876",
	Users: `[{"slack_id":"U01DEMO1111"}]`,
})
if err != nil {
	return err
}

fmt.Println(res.LogID, resp.StatusCode, len(res.Data))
```

### Client.RemoveEmoji

Exclui permanentemente um emoji personalizado do espaço de trabalho, removendo-o do seletor de todos os membros; a exclusão não pode ser desfeita e não é repetida automaticamente em caso de falha de leitura.

**Quando usar:** Necessário na limpeza de catálogo de emojis internos, retirada de marcas antigas ou moderação administrativa do workspace.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) RemoveEmoji(ctx context.Context, in RemoveEmojiParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `string` | Sim | Nome do emoji personalizado que será removido. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da operação com identificador de registro e carga JSON, a resposta HTTP do Composio e um erro caso o nome esteja vazio ou o Slack recuse a exclusão.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, resp, err := client.RemoveEmoji(context.Background(), slack.RemoveEmojiParams{
	Name: "selo_antigo_2025",
})
if err != nil {
	return err
}

fmt.Println(res.LogID, resp.StatusCode, len(res.Data))
```

### Client.RemoveReaction

Retira uma reação de emoji adicionada pela conta autenticada em uma mensagem, arquivo ou comentário, atualizando a contagem visível para quem acessa a conversa.

**Quando usar:** Útil em robôs de triagem que trocam um emoji de andamento por outro de conclusão assim que uma tarefa termina.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) RemoveReaction(ctx context.Context, in RemoveReactionParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.File` | `string` | Não | ID do arquivo do qual a reação será retirada. |
| `in.Name` | `string` | Sim | Nome do emoji da reação a remover, sem dois-pontos (por exemplo, thumbsup). |
| `in.Channel` | `string` | Não | ID do canal onde está a mensagem da qual a reação será removida. |
| `in.Timestamp` | `string` | Não | Marca temporal da mensagem de onde a reação será retirada. |
| `in.FileComment` | `string` | Não | ID do comentário de arquivo alvo da remoção da reação. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da execução com o identificador de registro e os dados JSON, a resposta HTTP do Composio e um erro se a remoção não for aceita.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, resp, err := client.RemoveReaction(context.Background(), slack.RemoveReactionParams{
	Channel:   "C01DEMO1234",
	Timestamp: "1735700000.000100",
	Name:      "hourglass_flowing_sand",
})
if err != nil {
	return err
}

fmt.Println(res.LogID, resp.StatusCode, len(res.Data))
```

### Client.RemoveRemoteFile

Apaga de forma definitiva o registro de um arquivo remoto no Slack, fazendo com que ele deixe de aparecer nos canais e buscas para todos os usuários; o arquivo original no provedor externo permanece intacto.

**Quando usar:** Indicado quando um documento hospedado fora do Slack foi revogado ou removido na origem e precisa desaparecer das pré-visualizações do workspace.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) RemoveRemoteFile(ctx context.Context, in RemoveRemoteFileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.File` | `string` | Não | Identificador interno do arquivo atribuído pelo Slack. |
| `in.Token` | `string` | Não | Credencial de autenticação opcional repassada à ferramenta quando exigida. |
| `in.ExternalID` | `string` | Não | Identificador único definido pelo criador no sistema externo para localizar o arquivo. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da execução com identificador de registro e payload JSON, a resposta HTTP do Composio e um erro caso a exclusão falhe.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, resp, err := client.RemoveRemoteFile(context.Background(), slack.RemoveRemoteFileParams{
	ExternalID: "doc-relatorio-2026-01",
})
if err != nil {
	return err
}

fmt.Println(res.LogID, resp.StatusCode, len(res.Data))
```

### Client.RemoveStar

Desmarca a estrela pessoal de uma mensagem, canal, arquivo ou comentário na conta conectada, afetando apenas a lista de itens salvos desse usuário.

**Quando usar:** Prático para limpar automaticamente itens já tratados na lista pessoal de favoritos depois que um fluxo de acompanhamento é concluído.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) RemoveStar(ctx context.Context, in RemoveStarParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.File` | `string` | Não | ID do arquivo do qual a estrela será removida. |
| `in.Channel` | `string` | Não | ID do canal, grupo privado ou DM a desmarcar, ou o canal da mensagem quando usado junto com Timestamp. |
| `in.Timestamp` | `string` | Não | Marca temporal da mensagem a desmarcar; exige que o canal também seja informado. |
| `in.FileComment` | `string` | Não | ID do comentário de arquivo que deixará de ficar marcado com estrela. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da operação com o identificador de registro e a resposta em JSON, a resposta HTTP do Composio e um erro em caso de falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, resp, err := client.RemoveStar(context.Background(), slack.RemoveStarParams{
	Channel:   "C01DEMO1234",
	Timestamp: "1735700000.000100",
})
if err != nil {
	return err
}

fmt.Println(res.LogID, resp.StatusCode, len(res.Data))
```

### Client.RemoveUserFromConversation

Retira um usuário de um canal público ou privado, revogando o acesso dele às novas mensagens da conversa e registrando a saída no histórico visível aos membros do canal.

**Quando usar:** Apropriado ao encerrar a participação de alguém em um projeto temporário, revogar acesso a um canal restrito ou sincronizar membros com grupos internos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) RemoveUserFromConversation(ctx context.Context, in RemoveUserFromConversationParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.User` | `string` | Não | Identificador do usuário que será retirado da conversa. |
| `in.Channel` | `string` | Não | Identificador da conversa da qual o integrante será removido. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da execução com identificador de registro e dados brutos, a resposta HTTP do Composio e um erro se o Slack negar a remoção.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, resp, err := client.RemoveUserFromConversation(context.Background(), slack.RemoveUserFromConversationParams{
	Channel: "C01DEMO1234",
	User:    "U01DEMO2222",
})
if err != nil {
	return err
}

fmt.Println(res.LogID, resp.StatusCode, len(res.Data))
```

### Client.RemoveUserFromWorkspace

Remove definitivamente a conta de um usuário do espaço de trabalho informado, encerrando o acesso dele a todos os canais, mensagens e arquivos daquele espaço de trabalho; a ação é irreversível por esta chamada.

**Quando usar:** Usado em processos automatizados de desligamento de colaboradores ou revogação imediata de acesso em ambientes Enterprise Grid.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) RemoveUserFromWorkspace(ctx context.Context, in RemoveUserFromWorkspaceParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.TeamID` | `string` | Sim | Identificador do workspace (como T1234567890) de onde a conta será removida. |
| `in.UserID` | `string` | Sim | Identificador do usuário que será removido do workspace. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da chamada com o identificador de registro e o corpo JSON retornado, a resposta HTTP do Composio e um erro caso os identificadores estejam ausentes ou a permissão seja insuficiente.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, resp, err := client.RemoveUserFromWorkspace(context.Background(), slack.RemoveUserFromWorkspaceParams{
	TeamID: "T01DEMO9999",
	UserID: "U01DEMO2222",
})
if err != nil {
	return err
}

fmt.Println(res.LogID, resp.StatusCode, len(res.Data))
```

### Client.RenameConversation

Altera o nome de um canal público ou privado no Slack, atualizando o título exibido na barra lateral para todos os membros e publicando um aviso de renomeação na linha do tempo do canal.

**Quando usar:** Indicado ao padronizar prefixos de canais de projeto, refletir a mudança de nome de um cliente ou organizar canais de incidentes encerrados.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) RenameConversation(ctx context.Context, in RenameConversationParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `string` | Não | Novo nome a ser aplicado à conversa. |
| `in.Channel` | `string` | Não | Identificador da conversa que terá o nome alterado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da execução com o identificador de registro e os dados atualizados do canal em JSON, a resposta HTTP do Composio e um erro em caso de recusa.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, resp, err := client.RenameConversation(context.Background(), slack.RenameConversationParams{
	Channel: "C01DEMO1234",
	Name:    "proj-migracao-2026",
})
if err != nil {
	return err
}

fmt.Println(res.LogID, resp.StatusCode, len(res.Data))
```

### Client.RenameEmoji

Troca o código de um emoji personalizado existente no espaço de trabalho para um novo nome, passando a valer para todos os membros em novas mensagens e reações.

**Quando usar:** Adequado para corrigir erros de digitação em emojis recém-criados ou adotar convenções de nomenclatura sem precisar reenviar a imagem.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) RenameEmoji(ctx context.Context, in RenameEmojiParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `string` | Sim | Nome atual do emoji personalizado. |
| `in.NewName` | `string` | Sim | Novo nome desejado para o emoji. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da operação com o identificador de registro e o JSON retornado, a resposta HTTP do Composio e um erro caso falte o nome atual ou o novo.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, resp, err := client.RenameEmoji(context.Background(), slack.RenameEmojiParams{
	Name:    "aprovdo",
	NewName: "aprovado_time",
})
if err != nil {
	return err
}

fmt.Println(res.LogID, resp.StatusCode, len(res.Data))
```

### Client.ReplyThread

Publica uma resposta em Markdown dentro de um tópico existente em um canal, grupo privado ou mensagem direta; todos os participantes do tópico veem a resposta e, se a divulgação ao canal estiver ativa, ela também aparece no fluxo principal.

**Quando usar:** Escolha este atalho para responder alertas, atualizações de chamados ou perguntas dentro do mesmo tópico sem poluir o canal principal, inclusive abrindo a conversa direta automaticamente a partir dos destinatários.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ReplyThread(ctx context.Context, req ReplyThreadRequest) (WriteMessageResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Channel` | `string` | Não | ID ou nome do canal de destino; não pode ser usado ao mesmo tempo que UserIDs. |
| `req.UserIDs` | `[]string` | Não | Abre ou retoma uma DM ou conversa em grupo com estes usuários antes de responder; não pode ser combinado com Channel. |
| `req.ThreadTS` | `string` | Sim | Timestamp da mensagem pai que identifica a thread no Slack (obrigatório). |
| `req.Markdown` | `string` | Sim | Texto da resposta enviado via markdown_text exatamente como recebido, sem remover espaços (obrigatório). |
| `req.BroadcastToChannel` | `bool` | Não | Quando verdadeiro, publica a resposta da thread também no fluxo principal do canal. |
| `req.UnfurlLinks` | `*bool` | Não | Quando definido, controla se o Slack gera pré-visualização para links no texto. |
| `req.UnfurlMedia` | `*bool` | Não | Quando definido, controla se o Slack expande pré-visualizações de mídia. |
| `req.AllowBroadcastMentions` | `bool` | Não | Precisa estar verdadeiro para autorizar menções em massa como <!channel>, <!here>, <!everyone> ou <!subteam^ID>. |

**Retorno:** `(WriteMessageResult, error)`. Devolve o resultado da publicação com o identificador do canal, o carimbo de tempo da resposta e do tópico, os identificadores de registro e os payloads JSON acumulados, além de um erro se o envio falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Channel` | `string` | Identificador do canal de destino, incluindo o canal aberto por UserIDs mesmo se o envio posterior falhar. |
| `TS` | `string` | Timestamp da mensagem publicada no Slack. |
| `ThreadTS` | `string` | Timestamp da mensagem raiz quando a operação respondeu a uma thread. |
| `LogID` | `string` | Identificador de log do Composio da última chamada executada. |
| `LogIDs` | `[]string` | Todos os identificadores de log do Composio gerados na operação. |
| `Raw` | `json.RawMessage` | Payload JSON bruto da última ferramenta chamada. |
| `Raws` | `[]json.RawMessage` | Lista com os payloads JSON brutos de cada ferramenta executada. |

**Erros para tratar:**

- `ErrBroadcastMentionNotAllowed`: Retornado quando o texto inclui menções em massa ou de grupos de usuários sem liberação explícita no pedido.
- `ErrMessageResultUncertain`: Retornado quando o envio concluiu sem o carimbo de tempo da mensagem; confira o tópico no Slack antes de tentar novamente.
- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, err := client.ReplyThread(context.Background(), slack.ReplyThreadRequest{
	Channel:  "C01DEMO1234",
	ThreadTS: "1735700000.000100",
	Markdown: "Correção aplicada no ambiente de homologação.",
})
if err != nil {
	return err
}

fmt.Println(res.Channel, res.TS, res.LogID)
```

### Client.ReserveFileUpload

Reserva um endereço temporário de envio e um identificador de arquivo no Slack para receber o conteúdo binário em etapas; o arquivo só fica visível em algum canal após concluir o envio e o compartilhamento.

**Quando usar:** Empregado por integrações que controlam manualmente o fluxo de upload externo em várias etapas em vez de usar o envio direto de alto nível.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ReserveFileUpload(ctx context.Context, in ReserveFileUploadParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Length` | `int64` | Sim | Tamanho exato do arquivo em bytes; precisa ser maior que zero. |
| `in.AltTxt` | `string` | Não | Descrição alternativa opcional de imagem para leitores de tela, com até 1000 caracteres. |
| `in.Filename` | `string` | Sim | Nome do arquivo que será enviado ao Slack. |
| `in.SnippetType` | `string` | Não | Tipo de sintaxe opcional do Slack quando o envio for um trecho de código ou texto. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da reserva com o identificador de registro e o JSON contendo o endereço de upload e o identificador do arquivo, a resposta HTTP do Composio e um erro em caso de falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, resp, err := client.ReserveFileUpload(context.Background(), slack.ReserveFileUploadParams{
	Filename: "relatorio-mensal.pdf",
	Length:   24576,
	AltTxt:   "Relatório mensal de operações",
})
if err != nil {
	return err
}

fmt.Println(res.LogID, resp.StatusCode, len(res.Data))
```

### Client.ResetUserSessions

Encerra imediatamente as sessões ativas de um usuário no Slack (web, celular ou ambas), obrigando uma nova autenticação na próxima abertura; o desligamento das sessões ocorre na hora e não pode ser revertido.

**Quando usar:** Acionado em resposta a perda de dispositivo, suspeita de comprometimento de credenciais ou rotação forçada de acesso administrativo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ResetUserSessions(ctx context.Context, in ResetUserSessionsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.UserID` | `string` | Sim | Identificador do usuário cujas sessões serão revogadas (por exemplo, U1234567890). |
| `in.WebOnly` | `*bool` | Não | Quando verdadeiro, encerra apenas as sessões abertas no navegador. |
| `in.MobileOnly` | `*bool` | Não | Quando verdadeiro, encerra apenas as sessões em aplicativos móveis. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da operação com identificador de registro e carga JSON, a resposta HTTP do Composio e um erro se o usuário não for informado ou a ação for recusada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
mobileOnly := true
res, resp, err := client.ResetUserSessions(context.Background(), slack.ResetUserSessionsParams{
	UserID:     "U01DEMO2222",
	MobileOnly: &mobileOnly,
})
if err != nil {
	return err
}

fmt.Println(res.LogID, resp.StatusCode, len(res.Data))
```

### Client.RestrictAppInstallation

Impede a instalação ou recusa a solicitação de um aplicativo no espaço de trabalho ou na organização organização corporativa, evitando que membros instalem o aplicativo sem aprovação administrativa.

**Quando usar:** Indicado para governança de segurança quando um aplicativo externo não atende às políticas internas e precisa ser barrado pela equipe de administração.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) RestrictAppInstallation(ctx context.Context, in RestrictAppInstallationParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.AppID` | `string` | Não | Identificador do aplicativo que será restrito (como A08U8HZHY0Y). |
| `in.TeamID` | `string` | Não | Identificador do workspace onde a instalação do aplicativo ficará restrita. |
| `in.RequestID` | `string` | Não | Identificador do pedido de instalação de aplicativo que será recusado ou restrito. |
| `in.EnterpriseID` | `string` | Não | Identificador da organização Enterprise Grid onde a restrição será aplicada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da execução com o identificador de registro e os dados JSON, a resposta HTTP do Composio e um erro caso a restrição falhe.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, resp, err := client.RestrictAppInstallation(context.Background(), slack.RestrictAppInstallationParams{
	AppID:  "A01DEMO5555",
	TeamID: "T01DEMO9999",
})
if err != nil {
	return err
}

fmt.Println(res.LogID, resp.StatusCode, len(res.Data))
```

### Client.RevokeFilePublicSharing

Desativa o link público externo de um arquivo no Slack, cortando o acesso anônimo fora do espaço de trabalho enquanto mantém o arquivo acessível normalmente para quem já tem permissão interna.

**Quando usar:** Útil logo após compartilhar um anexo temporariamente com terceiros ou em rotinas de auditoria que fecham links públicos expostos sem necessidade.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) RevokeFilePublicSharing(ctx context.Context, in RevokeFilePublicSharingParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.File` | `string` | Sim | Identificador do arquivo cuja URL pública deve ser desativada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da chamada com identificador de registro e metadados atualizados do arquivo em JSON, a resposta HTTP do Composio e um erro se o identificador do arquivo estiver ausente ou inválido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, resp, err := client.RevokeFilePublicSharing(context.Background(), slack.RevokeFilePublicSharingParams{
	File: "F01DEMO7777",
})
if err != nil {
	return err
}

fmt.Println(res.LogID, resp.StatusCode, len(res.Data))
```

### Client.ScheduleMessage

Agenda uma mensagem no Slack para entrega futura em canal, grupo privado ou mensagem direta usando os parâmetros diretos da ferramenta; ela fica oculta na fila do remetente até o horário marcado, quando passa a ser vista pelos membros do destino.

**Quando usar:** Apropriado quando você precisa enviar campos avançados ou legados do Slack no agendamento e prefere controlar diretamente o carimbo de tempo Unix.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ScheduleMessage(ctx context.Context, in ScheduleMessageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Text` | `string` | Não | Texto simples da mensagem sem formatação Markdown. |
| `in.Parse` | `string` | Não | Modo de interpretação do texto pelo Slack: full para formatação especial ou none (padrão). |
| `in.Blocks` | `string` | Não | Campo em desuso para blocos do Block Kit; prefira enviar o conteúdo formatado em MarkdownText. |
| `in.Channel` | `string` | Não | ID (como C1234567890) ou nome (como #general) do canal, grupo privado ou DM de destino. |
| `in.PostAt` | `string` | Não | Timestamp Unix em segundos inteiros (UTC) indicando o momento futuro do envio. |
| `in.ThreadTs` | `string` | Não | Timestamp da mensagem pai caso a mensagem agendada seja uma resposta em thread. |
| `in.LinkNames` | `*bool` | Não | Quando verdadeiro, transforma automaticamente nomes de canais (#general) e usuários (@usuario) em links. |
| `in.Attachments` | `string` | Não | JSON legado de anexos secundários do Slack para barras laterais coloridas e campos estruturados. |
| `in.UnfurlLinks` | `*bool` | Não | Defina como falso para desativar a expansão automática de pré-visualizações de links. |
| `in.UnfurlMedia` | `*bool` | Não | Defina como falso para impedir a pré-visualização automática de mídias. |
| `in.MarkdownText` | `string` | Não | Conteúdo da mensagem agendada em Markdown, formato preferencial para exibição formatada. |
| `in.ReplyBroadcast` | `*bool` | Não | Usado com ThreadTs para exibir a resposta agendada também no canal principal. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da execução com o identificador de registro e o JSON contendo o identificador do agendamento, a resposta HTTP do Composio e um erro caso o agendamento falhe.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
postAt := strconv.FormatInt(time.Now().UTC().Add(2*time.Hour).Unix(), 10)
res, resp, err := client.ScheduleMessage(context.Background(), slack.ScheduleMessageParams{
	Channel:      "C01DEMO1234",
	PostAt:       postAt,
	MarkdownText: "*Aviso:* a janela de manutenção começa em 30 minutos.",
})
if err != nil {
	return err
}

fmt.Println(res.LogID, resp.StatusCode, len(res.Data))
```

### Client.SchedulePost

Agenda uma mensagem em Markdown para envio futuro em até 120 dias, validando o horário em UTC e recusando menções em massa por padrão; a mensagem só fica visível aos membros do canal ou conversa direta no instante agendado.

**Quando usar:** Recomendado para programar lembretes de equipe, comunicados fora do expediente ou respostas futuras em tópicos com validação de data e suporte a abertura automática de mensagem direta.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SchedulePost(ctx context.Context, req SchedulePostRequest) (SchedulePostResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Channel` | `string` | Não | ID ou nome do canal de destino; mutuamente exclusivo com UserIDs. |
| `req.UserIDs` | `[]string` | Não | Abre ou retoma uma DM ou grupo direto com os usuários indicados antes de agendar; mutuamente exclusivo com Channel. |
| `req.PostAt` | `time.Time` | Sim | Data e hora futura de envio em UTC, estritamente posterior ao instante atual e com no máximo 120 dias de antecedência (obrigatório). |
| `req.Markdown` | `string` | Sim | Texto em Markdown a ser agendado, preservado sem cortar espaços (obrigatório). |
| `req.ThreadTS` | `string` | Não | Timestamp opcional da mensagem pai para agendar o envio como resposta em uma thread. |
| `req.BroadcastToChannel` | `bool` | Não | Publica a resposta agendada da thread também no canal principal; exige ThreadTS preenchido. |
| `req.UnfurlLinks` | `*bool` | Não | Controla a pré-visualização de links quando informado; a API chat.scheduleMessage do Slack pode ignorar esta opção em alguns envios agendados. |
| `req.UnfurlMedia` | `*bool` | Não | Controla a pré-visualização de mídia quando informado; a API chat.scheduleMessage do Slack pode ignorar esta opção em alguns envios agendados. |
| `req.AllowBroadcastMentions` | `bool` | Não | Precisa ser verdadeiro para permitir agendar menções em massa (<!channel>, <!here>, <!everyone> ou <!subteam^ID>). |

**Retorno:** `(SchedulePostResult, error)`. Devolve o resultado do agendamento com o identificador para cancelamento, o canal de destino, o horário confirmado em UTC, os registros de execução e um erro se a programação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ScheduledMessageID` | `string` | Identificador scheduled_message_id retornado pelo Slack, usado para cancelar o envio pendente com Client.DeleteScheduledMessage. |
| `Channel` | `string` | ID do canal de destino usado no agendamento, preservado mesmo quando uma DM aberta por UserIDs falha na etapa seguinte. |
| `PostAt` | `time.Time` | Instante agendado para o envio da mensagem, em UTC. |
| `LogID` | `string` | Identificador do log de execução no Composio da última ferramenta chamada. |
| `LogIDs` | `[]string` | Lista com os identificadores de log do Composio de todas as chamadas executadas pelo atalho. |
| `Raw` | `json.RawMessage` | Payload JSON bruto retornado pela última chamada de ferramenta. |
| `Raws` | `[]json.RawMessage` | Lista com os payloads JSON brutos de cada chamada executada durante o agendamento. |

**Erros para tratar:**

- `ErrBroadcastMentionNotAllowed`: Retornado quando o texto inclui menções em massa ou de grupos de usuários sem liberação explícita no pedido.
- `ErrMessageResultUncertain`: Retornado quando o agendamento terminou sem devolver o identificador da mensagem agendada; verifique a fila de agendamentos no Slack antes de repetir.
- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, err := client.SchedulePost(context.Background(), slack.SchedulePostRequest{
	Channel:  "C01DEMO1234",
	PostAt:   time.Now().UTC().Add(24 * time.Hour),
	Markdown: "**Lembrete:** envie o resumo semanal antes das 16h.",
})
if err != nil {
	return err
}

fmt.Println(res.ScheduledMessageID, res.Channel, res.PostAt.Format(time.RFC3339))
```

### Client.SearchAll

Pesquisa simultaneamente mensagens e arquivos do espaço de trabalho que a conta conectada tem permissão para visualizar, aceitando modificadores de busca do Slack e ordenação por relevância ou data.

**Quando usar:** Prático para localizar tanto conversas quanto documentos relacionados a um mesmo código de projeto ou incidente em uma única chamada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SearchAll(ctx context.Context, in SearchAllParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Page` | `*int64` | Não | Número da página de resultados a buscar (padrão 1). |
| `in.Sort` | `string` | Não | Modo de ordenação dos resultados: score (relevância) ou timestamp (ordem cronológica). |
| `in.Count` | `*int64` | Não | Quantidade de resultados por página (padrão 20, máximo 100). |
| `in.Query` | `string` | Sim | Consulta de busca, com suporte a operadores booleanos e modificadores do Slack. |
| `in.TeamID` | `string` | Não | Identificador do workspace do Slack onde a pesquisa será realizada. |
| `in.SortDir` | `string` | Não | Sentido da ordenação: asc (crescente) ou desc (decrescente). |
| `in.Highlight` | `*bool` | Não | Quando verdadeiro, envolve os termos encontrados com marcadores para destaque na interface. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da consulta com o identificador de registro e os blocos de mensagens e arquivos encontrados em JSON, a resposta HTTP do Composio e um erro caso a busca falhe.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
count := int64(20)
res, resp, err := client.SearchAll(context.Background(), slack.SearchAllParams{
	Query: "fatura trimestral",
	Sort:  "timestamp",
	Count: &count,
})
if err != nil {
	return err
}

fmt.Println(res.LogID, resp.StatusCode, len(res.Data))
```

### Client.SearchContext

Executa busca contextual em tempo real por palavras-chave ou linguagem natural sobre mensagens, arquivos, canais e usuários acessíveis à conta conectada, podendo incluir mensagens vizinhas para preservar o contexto.

**Quando usar:** Indicado para assistentes de IA e painéis internos que precisam responder perguntas com base em discussões recentes do Slack sem montar consultas complexas manualmente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SearchContext(ctx context.Context, in SearchContextParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Sort` | `string` | Não | Ordena os resultados por score (relevância) ou timestamp (ordem cronológica). |
| `in.After` | `*int64` | Não | Timestamp Unix para restringir os resultados apenas ao que foi criado após essa data. |
| `in.Limit` | `*int64` | Não | Número máximo de resultados devolvidos por página. |
| `in.Query` | `string` | Sim | Texto pesquisado, aceitando tanto palavras-chave quanto perguntas em linguagem natural. |
| `in.Before` | `*int64` | Não | Timestamp Unix para retornar somente resultados anteriores a essa data. |
| `in.Cursor` | `string` | Não | Valor de next_cursor da página anterior para continuar paginando os resultados. |
| `in.SortDir` | `string` | Não | Direção da ordenação: asc (crescente) ou desc (decrescente). |
| `in.Highlight` | `*bool` | Não | Destaca os termos correspondentes nos trechos devolvidos. |
| `in.Modifiers` | `string` | Não | Modificadores extras de busca no formato modificador:valor. |
| `in.ActionToken` | `string` | Não | Token de ação extraído de um payload de evento do Slack. |
| `in.IncludeBots` | `*bool` | Não | Permite incluir mensagens enviadas por bots nos resultados. |
| `in.TermClauses` | `[]string` | Não | Lista de cláusulas de busca combinadas em conjunto para refinar a correspondência. |
| `in.ChannelTypes` | `string` | Não | Tipos de canal incluídos na busca, separados por vírgula: public_channel, private_channel, mpim e im. |
| `in.ContentTypes` | `string` | Não | Tipos de conteúdo pesquisados, separados por vírgula: messages, files, channels e users. |
| `in.ContextChannelID` | `string` | Não | ID de um canal usado como referência de contexto para melhorar a relevância da busca. |
| `in.IncludeDeletedUsers` | `*bool` | Não | Inclui na busca conteúdos associados a usuários desativados ou excluídos. |
| `in.IncludeMessageBlocks` | `*bool` | Não | Retorna a estrutura de blocos (Block Kit) das mensagens encontradas. |
| `in.DisableSemanticSearch` | `*bool` | Não | Quando verdadeiro, força busca apenas por palavras-chave mesmo em workspaces com busca semântica por IA ativa. |
| `in.IncludeContextMessages` | `*bool` | Não | Traz mensagens imediatamente anteriores e posteriores a cada resultado para preservar o contexto da conversa. |
| `in.IncludeArchivedChannels` | `*bool` | Não | Inclui resultados provenientes de canais arquivados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da pesquisa com o identificador de registro e os trechos retornados em JSON, a resposta HTTP do Composio e um erro em caso de falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
limit := int64(10)
includeContext := true
res, resp, err := client.SearchContext(context.Background(), slack.SearchContextParams{
	Query:                  "qual o prazo da migração de banco",
	ContentTypes:           "messages,files",
	Limit:                  &limit,
	IncludeContextMessages: &includeContext,
})
if err != nil {
	return err
}

fmt.Println(res.LogID, resp.StatusCode, len(res.Data))
```

### Client.SearchEnterpriseChannels

Busca canais administrativos em toda a organização organização corporativa com filtros por nome, espaços de trabalho, organizações conectadas e tipo de canal, respeitando o escopo administrativo da conta conectada.

**Quando usar:** Útil para governança corporativa ao localizar canais órfãos, auditar canais externos compartilhados ou levantar a contagem total de canais por workspace.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SearchEnterpriseChannels(ctx context.Context, in SearchEnterpriseChannelsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Sort` | `string` | Não | Método de ordenação aplicado aos canais encontrados. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de canais retornados por requisição. |
| `in.Query` | `string` | Não | Nome ou trecho do nome do canal procurado. |
| `in.Cursor` | `string` | Não | Valor de next_cursor da chamada anterior para buscar a próxima página de canais. |
| `in.SortDir` | `string` | Não | Sentido da ordenação dos canais retornados. |
| `in.TeamIDs` | `string` | Não | IDs de workspaces internos separados por vírgula onde a busca será executada. |
| `in.TotalCountOnly` | `*bool` | Não | Quando verdadeiro, devolve apenas o contador total_count sem a lista completa de canais. |
| `in.ConnectedTeamIDs` | `string` | Não | IDs codificados de organizações externas, separados por vírgula, para filtrar canais compartilhados. |
| `in.SearchChannelTypes` | `string` | Não | Tipos de canal a incluir ou excluir na pesquisa administrativa. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da busca com o identificador de registro e a lista de canais ou contagem total em JSON, a resposta HTTP do Composio e um erro se a consulta falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
limit := int64(25)
res, resp, err := client.SearchEnterpriseChannels(context.Background(), slack.SearchEnterpriseChannelsParams{
	Query:   "operacoes",
	TeamIDs: "T01DEMO9999",
	Limit:   &limit,
})
if err != nil {
	return err
}

fmt.Println(res.LogID, resp.StatusCode, len(res.Data))
```

### Client.SearchFiles

Pesquisa arquivos compartilhados no espaço de trabalho que estão acessíveis à conta conectada, filtrando por termos e modificadores de busca do Slack com paginação e ordenação configuráveis.

**Quando usar:** Serve para encontrar planilhas, contratos, capturas de tela ou PDFs enviados anteriormente em canais antes de baixar ou revisar o conteúdo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SearchFiles(ctx context.Context, in SearchFilesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Page` | `*int64` | Não | Número da página desejada, entre 1 e 100. |
| `in.Sort` | `string` | Não | Ordenação dos arquivos encontrados por relevância (score) ou data (timestamp). |
| `in.Count` | `*int64` | Não | Quantidade de arquivos retornada por página, de 1 a 100. |
| `in.Query` | `string` | Sim | Consulta de pesquisa de arquivos, aceitando modificadores nativos do Slack. |
| `in.TeamID` | `string` | Não | ID do workspace exigido para tokens de organização Enterprise Grid; omita ao usar token de workspace. |
| `in.SortDir` | `string` | Não | Sentido da ordenação: ascendente ou descendente. |
| `in.Highlight` | `*bool` | Não | Quando verdadeiro, marca os termos encontrados com delimitadores de destaque do Slack. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da pesquisa com o identificador de registro e os metadados dos arquivos encontrados em JSON, a resposta HTTP do Composio e um erro caso a busca falhe.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
count := int64(15)
res, resp, err := client.SearchFiles(context.Background(), slack.SearchFilesParams{
	Query:   "arquitetura type:pdf",
	Sort:    "timestamp",
	SortDir: "desc",
	Count:   &count,
})
if err != nil {
	return err
}

fmt.Println(res.LogID, resp.StatusCode, len(res.Data))
```

### Client.SearchMessages

Pesquisa mensagens nos canais e conversas visíveis à conta conectada, com suporte a filtros do Slack por canal, autor ou período e controle de paginação manual ou automática.

**Quando usar:** Adequado para rastrear menções a um cliente, localizar combinados antigos em canais específicos ou alimentar relatórios de suporte.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SearchMessages(ctx context.Context, in SearchMessagesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Page` | `*int64` | Não | Número da página desejada quando a paginação é controlada manualmente. |
| `in.Sort` | `string` | Não | Ordem de classificação dos resultados: score por relevância ou timestamp por ordem cronológica. |
| `in.Count` | `*int64` | Não | Quantidade de mensagens retornadas por página na busca manual (padrão 20, máximo 100). |
| `in.Query` | `string` | Sim | Expressão de busca aceita pelo Slack, compatível com filtros como in:#canal ou from:@usuario. |
| `in.Cursor` | `string` | Não | Marcador de posição usado para avançar na paginação por cursor. |
| `in.TeamID` | `string` | Não | Identificador do workspace do Slack onde a pesquisa será executada. |
| `in.SortDir` | `string` | Não | Sentido da ordenação aplicada aos resultados: asc para crescente ou desc para decrescente. |
| `in.Highlight` | `*bool` | Não | Ativa o destaque visual dos termos pesquisados nos trechos retornados. |
| `in.AutoPaginate` | `*bool` | Não | Quando ativado, faz com que o limite informado passe a representar o total desejado de mensagens em vez do tamanho de cada página. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da busca com o identificador de registro e as mensagens correspondentes em JSON, a resposta HTTP do Composio e um erro caso a consulta seja recusada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
count := int64(25)
res, resp, err := client.SearchMessages(context.Background(), slack.SearchMessagesParams{
	Query:   "in:#operacoes incidente",
	Sort:    "timestamp",
	SortDir: "desc",
	Count:   &count,
})
if err != nil {
	return err
}

fmt.Println(res.LogID, resp.StatusCode, len(res.Data))
```

### Client.SendEphemeralMessage

Envia uma mensagem temporária em um canal ou tópico que aparece apenas para o usuário informado, sem ser exibida aos demais membros nem salva no histórico permanente do Slack.

**Quando usar:** Ideal para retornar erros de comando, confirmações individuais ou instruções particulares dentro de um canal compartilhado sem gerar ruído para o restante da equipe.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SendEphemeralMessage(ctx context.Context, in SendEphemeralMessageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Text` | `string` | Não | Corpo textual simples exibido para o destinatário. |
| `in.User` | `string` | Sim | Identificador do usuário que verá a mensagem efêmera. |
| `in.Parse` | `string` | Não | Define como o Slack interpreta links e formatações no texto enviado. |
| `in.Blocks` | `string` | Não | Lista de blocos estruturados do Block Kit serializada como texto JSON. |
| `in.AsUser` | `*bool` | Não | Opção legada para publicar a mensagem em nome do usuário autenticado. |
| `in.Channel` | `string` | Sim | Canal público, grupo privado ou conversa direta onde a mensagem efêmera será exibida. |
| `in.IconURL` | `string` | Não | Endereço de uma imagem usada como ícone do remetente. |
| `in.Username` | `string` | Não | Nome personalizado exibido para o bot ao enviar o aviso. |
| `in.ThreadTs` | `string` | Não | Timestamp de uma mensagem existente para mostrar o aviso efêmero dentro daquela thread. |
| `in.IconEmoji` | `string` | Não | Emoji escolhido para aparecer como avatar temporário da mensagem. |
| `in.LinkNames` | `*bool` | Não | Converte automaticamente menções de canais e usuários em links clicáveis. |
| `in.Attachments` | `string` | Não | Estrutura legada de anexos secundários para exibir barras coloridas e campos extras. |
| `in.MarkdownText` | `string` | Não | Texto em Markdown preferencial para formatar a mensagem efêmera. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado do envio com o identificador de registro e os dados retornados em JSON, a resposta HTTP do Composio e um erro caso o destinatário ou o canal não sejam informados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, resp, err := client.SendEphemeralMessage(context.Background(), slack.SendEphemeralMessageParams{
	Channel:      "C01DEMO1234",
	User:         "U01DEMO2222",
	MarkdownText: "Seu relatório foi gerado e enviado para o seu e-mail corporativo.",
})
if err != nil {
	return err
}

fmt.Println(res.LogID, resp.StatusCode, len(res.Data))
```

### Client.SendMeMessage

Publica uma mensagem em terceira pessoa, no estilo de ação do usuário, dentro de um canal público, grupo privado ou conversa direta. Todos os participantes do destino enxergam a ação no histórico na hora, e o envio não pode ser revertido nem reenviado automaticamente.

**Quando usar:** Indicado para avisos curtos de atividade em primeira linha, como registrar início de plantão ou mudança de estado de uma rotina acompanhada pela equipe.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SendMeMessage(ctx context.Context, in SendMeMessageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Text` | `string` | Não | Ação exibida em terceira pessoa ao lado do nome do autor no canal. |
| `in.Channel` | `string` | Não | Canal público, grupo privado, conversa direta ou nome (como #geral) de destino. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o envelope de resultado da execução contendo o identificador do log e os dados JSON da mensagem criada pelo Slack, junto da resposta HTTP do Composio e de um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a publicação porque o canal não existe, está arquivado ou a conta conectada não participa dele.
- `composio.ErrWriteResponseUnreadable`: O pedido de envio terminou com código de sucesso, mas o corpo da resposta não pôde ser lido; abra o canal no Slack para checar se a linha de ação já apareceu antes de reenviar.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.SendMeMessage(ctx, slack.SendMeMessageParams{
	Channel: "C01EXEMPLO1",
	Text:    "assumiu o plantão da tarde",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SendMessage

Envia uma mensagem formatada em Markdown ou em blocos interativos para um canal público, canal privado ou conversa direta, com opção de responder em uma thread e replicar a resposta no fluxo principal. Todo integrante da conversa vê o conteúdo imediatamente, sem desfazimento nem retentativa automática.

**Quando usar:** Prefira esta chamada para postar notificações, alertas operacionais ou respostas em threads quando precisar controlar diretamente os campos da ferramenta de envio.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SendMessage(ctx context.Context, in SendMessageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Blocks` | `[]json.RawMessage` | Não | Blocos do Slack Block Kit usados apenas quando há elementos que Markdown não cobre, como botões. |
| `in.Channel` | `string` | Sim | Identificador ou nome do canal, grupo privado ou conversa direta de destino. |
| `in.ThreadTs` | `string` | Não | Timestamp da mensagem original para responder dentro da mesma thread. |
| `in.UnfurlLinks` | `*bool` | Não | Controla se links de texto geram cartões de pré-visualização. |
| `in.UnfurlMedia` | `*bool` | Não | Controla se endereços de imagem ou vídeo expandem mídia diretamente no canal. |
| `in.FallbackText` | `string` | Não | Texto alternativo exibido em notificações quando a mensagem usa blocos estruturados. |
| `in.MarkdownText` | `string` | Não | Conteúdo da mensagem em Markdown, opção padrão para envios comuns. |
| `in.ReplyBroadcast` | `*bool` | Não | Quando ativo em uma resposta de thread, também mostra a resposta no feed do canal. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da ferramenta com o registro da execução e o JSON retornado pelo Slack contendo canal e carimbo de data da mensagem, além da resposta HTTP do Composio e do erro, se houver.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack rejeitou o envio por canal inválido, falta de permissão de escrita ou blocos malformados.
- `composio.ErrWriteResponseUnreadable`: A requisição recebeu confirmação HTTP positiva sem corpo legível; consulte o histórico do canal antes de disparar de novo para não duplicar o recado.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
unfurl := false
res, _, err := client.SendMessage(ctx, slack.SendMessageParams{
	Channel:      "C01EXEMPLO1",
	MarkdownText: "Publicação da versão 2.4 concluída sem alertas.",
	UnfurlLinks:  &unfurl,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SendMessageLegacy

Publica uma mensagem em canal público, privado ou conversa direta pela rota antiga de envio, que ainda aceita anexos secundários legados e ajustes manuais de interpretação de texto. Quem faz parte do destino visualiza o texto imediatamente; o recurso está marcado como descontinuado e deve ser substituído pelo método atual de envio em códigos novos.

**Quando usar:** Mantido apenas para compatibilidade com integrações antigas que ainda dependem de anexos secundários ou da formatação clássica do Slack.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SendMessageLegacy(ctx context.Context, in SendMessageLegacyParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Text` | `string` | Não | Texto puro em desuso; mantido apenas por compatibilidade com chamadas antigas. |
| `in.Parse` | `string` | Não | Modo de interpretação automática do texto aplicado pelo Slack. |
| `in.Blocks` | `json.RawMessage` | Não | Blocos em JSON do formato antigo; prefira usar MarkdownText quando não precisar de componentes interativos. |
| `in.Mrkdwn` | `*bool` | Não | Ativa ou desativa a sintaxe mrkdwn do Slack somente para o campo de texto principal. |
| `in.Channel` | `string` | Sim | Identificador ou nome do canal, grupo privado ou DM que receberá a publicação. |
| `in.ThreadTs` | `string` | Não | Timestamp da mensagem raiz para publicar este conteúdo como resposta na thread. |
| `in.LinkNames` | `*bool` | Não | Transforma nomes de canais (#canal) e usuários (@usuario) em menções clicáveis. |
| `in.Attachments` | `string` | Não | Anexos secundários legados em formato texto para compor cartões com barra lateral e campos. |
| `in.UnfurlLinks` | `*bool` | Não | Habilita a exibição de prévias para links de texto encontrados na mensagem. |
| `in.UnfurlMedia` | `*bool` | Não | Habilita prévias automáticas de imagens e vídeos a partir de URLs. |
| `in.MarkdownText` | `string` | Não | Conteúdo em Markdown recomendado para formatar a mensagem de forma limpa. |
| `in.ReplyBroadcast` | `*bool` | Não | Quando verdadeiro em uma resposta de thread, replica a mensagem também no canal principal. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o resultado da execução com o identificador de log e a carga JSON devolvida pelo Slack sobre a mensagem postada, acompanhado da resposta HTTP do Composio e de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Slack bloqueou a postagem por permissão insuficiente, canal inexistente ou payload legado inválido.
- `composio.ErrWriteResponseUnreadable`: A entrega retornou sucesso HTTP mas a leitura do corpo falhou; confira a conversa no Slack antes de repetir a postagem.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.SendMessageLegacy(ctx, slack.SendMessageLegacyParams{
	Channel:      "C01EXEMPLO1",
	MarkdownText: "Resumo diário enviado pelo conector legado.",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SetAdminUser

Promove um membro comum a administrador de um espaço de trabalho dentro de uma organização organização corporativa. A conta indicada recebe privilégios administrativos sobre canais, usuários e ajustes daquele espaço de trabalho, em uma alteração que não é desfeita de forma automática.

**Quando usar:** Apropriado para automações de governança corporativa que delegam gestão local de um workspace após aprovação interna.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SetAdminUser(ctx context.Context, in SetAdminUserParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.TeamID` | `string` | Sim | Identificador do workspace (como T1234567890) onde o privilégio será concedido. |
| `in.UserID` | `string` | Sim | Identificador da conta do usuário (como U1234567890) que passará a ser administrador. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado da chamada com o código de log e o JSON de confirmação do Slack, a resposta HTTP do Composio e um possível erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack negou a promoção porque a conta conectada não possui escopo administrativo de Enterprise Grid ou porque o usuário ou workspace informado não existe.
- `composio.ErrWriteResponseUnreadable`: A alteração de privilégio teve retorno HTTP positivo, porém ilegível; verifique o papel atual do usuário no painel do workspace antes de repetir.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.SetAdminUser(ctx, slack.SetAdminUserParams{
	TeamID: "T01EXEMPLO1",
	UserID: "U01EXEMPLO1",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SetCanvasAccess

Define o nível de permissão de acesso em um documento colaborativo do Slack para até vinte usuários e até vinte canais de uma vez. As pessoas e os integrantes dos canais incluídos passam a visualizar ou editar o documento conforme o nível escolhido.

**Quando usar:** Útil ao publicar documentação viva, atas ou planos de projeto em um canvas e liberar leitura ou edição automática para o time responsável.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SetCanvasAccess(ctx context.Context, in SetCanvasAccessParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.UserIDs` | `[]string` | Não | Lista com 1 a 20 usuários que passarão a ter esse nível de acesso. |
| `in.CanvasID` | `string` | Sim | Identificador codificado do Canvas que terá as permissões alteradas. |
| `in.ChannelIDs` | `[]string` | Não | Lista com 1 a 20 canais comuns que receberão o acesso configurado. |
| `in.AccessLevel` | `string` | Sim | Nível de permissão atribuído no Canvas, como leitura ou edição. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da execução com o identificador de registro e o retorno JSON do Slack confirmando a atualização de acesso, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a mudança de permissão por canvas inexistente, nível de acesso não aceito ou limite de destinatários excedido.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.SetCanvasAccess(ctx, slack.SetCanvasAccessParams{
	CanvasID:    "F01CANVAS01",
	AccessLevel: "write",
	ChannelIDs:  []string{"C01EXEMPLO1"},
	UserIDs:     []string{"U01EXEMPLO1"},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SetChannelWorkspaces

Configura em quais espaços de trabalho de uma organização organização corporativa um canal fica compartilhado, podendo também convertê-lo em canal aberto a toda a organização. Membros dos espaços de trabalho adicionados passam a ver e acessar o canal, enquanto os removidos deixam de visualizá-lo.

**Quando usar:** Empregado na administração de organizações com múltiplos workspaces quando um canal precisa passar a ser compartilhado entre áreas ou restrito a unidades específicas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SetChannelWorkspaces(ctx context.Context, in SetChannelWorkspacesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.TeamID` | `string` | Não | Workspace de origem ao qual o canal pertence. |
| `in.ChannelID` | `string` | Sim | Identificador codificado do canal que será compartilhado ou ajustado. |
| `in.OrgChannel` | `*bool` | Não | Quando verdadeiro, converte o canal para um canal compartilhado com toda a organização. |
| `in.TargetTeamIDs` | `string` | Não | Lista de IDs de workspaces separados por vírgula que terão acesso ao canal. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Fornece o resultado da ferramenta contendo o identificador de log e o JSON devolvido pelo Slack, além da resposta HTTP do Composio e do erro, caso ocorra.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack rejeitou a operação por falta de privilégios de administração no Enterprise Grid ou por identificador inválido de canal ou workspace.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
orgWide := false
res, _, err := client.SetChannelWorkspaces(ctx, slack.SetChannelWorkspacesParams{
	ChannelID:     "C01EXEMPLO1",
	TeamID:        "T01EXEMPLO1",
	OrgChannel:    &orgWide,
	TargetTeamIDs: "T01EXEMPLO1,T02EXEMPLO2",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SetConversationPrefs

Grava as preferências administrativas de um canal no organização corporativa, como regras de quem pode publicar mensagens ou responder em threads, a partir de um objeto JSON serializado. As novas regras passam a valer na hora para todos os membros do canal.

**Quando usar:** Serve para transformar canais de anúncios em espaços somente leitura para a maioria dos membros ou padronizar regras de postagem em canais corporativos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SetConversationPrefs(ctx context.Context, in SetConversationPrefsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Prefs` | `string` | Sim | Objeto JSON serializado como texto contendo as preferências do canal. |
| `in.ChannelID` | `string` | Sim | Identificador do canal que receberá as novas regras. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado da execução com o identificador de log e a carga JSON de resposta do Slack, junto da resposta HTTP do Composio e de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack não aceitou as preferências enviadas por JSON inválido, canal fora do escopo administrativo ou permissão insuficiente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.SetConversationPrefs(ctx, slack.SetConversationPrefsParams{
	ChannelID: "C01EXEMPLO1",
	Prefs:     `{"who_can_post":"type:admin,user:U01EXEMPLO1"}`,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SetConversationPurpose

Substitui o texto de propósito exibido nos detalhes de um canal público, privado ou conversa em grupo. Todos os participantes passam a ver a nova descrição ao consultar as informações da conversa, e o Slack registra a alteração no histórico.

**Quando usar:** Bom para atualizar automaticamente o objetivo de um canal de incidente, projeto ou atendimento assim que o escopo muda.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SetConversationPurpose(ctx context.Context, in SetConversationPurposeParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Channel` | `string` | Não | Identificador do canal, DM ou grupo que terá o propósito atualizado. |
| `in.Purpose` | `string` | Não | Novo texto de propósito que explica para que a conversa existe. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da ferramenta com o código do log e o JSON contendo o propósito atualizado pelo Slack, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack impediu a alteração porque o canal está arquivado, não foi encontrado ou a conta não tem permissão para editar os detalhes da conversa.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.SetConversationPurpose(ctx, slack.SetConversationPurposeParams{
	Channel: "C01EXEMPLO1",
	Purpose: "Coordenação de janelas de manutenção e respostas a incidentes.",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SetConversationTopic

Atualiza o tópico exibido no cabeçalho de um canal público, privado ou conversa direta. O novo texto aparece imediatamente no topo da janela para todos os integrantes da conversa e deixa um registro da mudança no histórico.

**Quando usar:** Prático para manter no cabeçalho do canal o responsável pelo plantão da semana, o link do painel de monitoramento ou a versão em homologação.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SetConversationTopic(ctx context.Context, in SetConversationTopicParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Topic` | `string` | Não | Novo assunto curto exibido no topo da conversa. |
| `in.Channel` | `string` | Não | Identificador do canal público, privado, DM ou grupo de destino. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o resultado da execução com o identificador de registro e o JSON do Slack trazendo o tópico gravado, além da resposta HTTP do Composio e de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack rejeitou a atualização do tópico por conversa inexistente, arquivada ou sem permissão de edição.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.SetConversationTopic(ctx, slack.SetConversationTopicParams{
	Channel: "C01EXEMPLO1",
	Topic:   "Plantão semanal: equipe de plataforma",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SetDNDDuration

Ativa o modo Não Perturbe da conta autenticada pelo total de minutos especificado a partir de agora. As notificações ficam pausadas durante esse período e o ícone de silêncio fica visível para os demais membros do espaço de trabalho.

**Quando usar:** Adequado para integrar agendas ou blocos de foco que silenciam alertas do Slack automaticamente durante reuniões ou janelas de trabalho profundo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SetDNDDuration(ctx context.Context, in SetDNDDurationParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.NumMinutes` | `string` | Sim | Quantidade de minutos, a partir de agora, durante os quais as notificações ficarão pausadas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado da ferramenta com o registro da chamada e o JSON do Slack informando o horário previsto para o fim da pausa, mais a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou o tempo informado por valor inválido de minutos ou ausência do escopo de controle de notificações na conta conectada.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.SetDNDDuration(ctx, slack.SetDNDDurationParams{
	NumMinutes: "60",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SetDefaultChannels

Redefine a lista de canais padrão nos quais novos membros são inseridos automaticamente ao entrar em um espaço de trabalho do organização corporativa. A configuração passa a valer imediatamente para todo novo usuário adicionado àquele espaço de trabalho.

**Quando usar:** Necessário ao reestruturar o onboarding de um workspace corporativo e trocar os canais obrigatórios de boas-vindas e comunicados.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SetDefaultChannels(ctx context.Context, in SetDefaultChannelsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.TeamID` | `string` | Sim | Identificador do workspace onde esses canais padrão serão configurados. |
| `in.ChannelIDs` | `json.RawMessage` | Sim | Lista em JSON com os identificadores dos canais definidos como padrão. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da execução com o identificador de log e a confirmação JSON do Slack, acompanhado da resposta HTTP do Composio e de um possível erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack negou a mudança por falta de escopo administrativo no Enterprise Grid ou porque algum canal listado não pertence ao workspace.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.SetDefaultChannels(ctx, slack.SetDefaultChannelsParams{
	TeamID:     "T01EXEMPLO1",
	ChannelIDs: json.RawMessage(`["C01EXEMPLO1","C02EXEMPLO2"]`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SetProfilePhoto

Substitui a foto de perfil da conta autenticada no Slack a partir da referência de imagem enviada, permitindo definir um recorte quadrado com coordenadas e dimensão. A nova foto fica visível imediatamente para todos os colegas do espaço de trabalho.

**Quando usar:** Útil em fluxos de sincronização de avatar corporativo que replicam a foto do diretório de identidade para o perfil no Slack.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SetProfilePhoto(ctx context.Context, in SetProfilePhotoParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Image` | `json.RawMessage` | Sim | Arquivo de imagem enviado para substituir a foto de perfil. |
| `in.CropW` | `*int64` | Não | Largura e altura, em pixels, do recorte quadrado aplicado sobre a imagem. |
| `in.CropX` | `*int64` | Não | Coordenada horizontal do canto superior esquerdo da área de recorte. |
| `in.CropY` | `*int64` | Não | Coordenada vertical do canto superior esquerdo da área de recorte. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado da chamada com o identificador do log e o JSON devolvido pelo Slack contendo as URLs da imagem processada, além da resposta HTTP do Composio e do erro, se existir.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack rejeitou o envio por formato de imagem não suportado, dimensões fora do limite ou coordenadas de recorte inválidas.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
cropW := int64(512)
cropX := int64(0)
cropY := int64(0)
res, _, err := client.SetProfilePhoto(ctx, slack.SetProfilePhotoParams{
	Image: json.RawMessage(`{"name":"avatar.png","mimetype":"image/png","s3key":"uploads/avatar-exemplo.png"}`),
	CropW: &cropW,
	CropX: &cropX,
	CropY: &cropY,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SetReadCursor

Move o cursor de leitura da conta autenticada em um canal público, privado ou conversa direta até o instante da mensagem informada. Mensagens anteriores deixam de aparecer como não lidas para esse usuário, sem alterar o estado de leitura dos demais participantes.

**Quando usar:** Indicado para bots ou assistentes pessoais que processam mensagens em lote e precisam limpar o contador de não lidas até o último item tratado.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SetReadCursor(ctx context.Context, in SetReadCursorParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Ts` | `string` | Não | Timestamp da mensagem que passará a marcar o ponto mais recente lido. |
| `in.Channel` | `string` | Não | Identificador do canal público, privado ou DM cujo cursor de leitura será ajustado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Fornece o resultado da execução com o código do registro e o JSON de confirmação do Slack, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a marcação porque o canal não foi encontrado, o carimbo de data não existe na conversa ou falta permissão de escrita de marcação.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.SetReadCursor(ctx, slack.SetReadCursorParams{
	Channel: "C01EXEMPLO1",
	Ts:      "1710000000.000100",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SetSlackListAccess

Define o nível de compartilhamento de uma lista do Slack para usuários e canais específicos. As contas indicadas e os membros dos canais informados passam a consultar ou editar os itens da lista segundo a permissão atribuída.

**Quando usar:** Útil quando uma automação cria uma lista de tarefas ou acompanhamento e precisa liberar acesso para o time ou canal envolvido.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SetSlackListAccess(ctx context.Context, in SetSlackListAccessParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ListID` | `string` | Sim | Identificador da Slack List cujo compartilhamento será configurado. |
| `in.UserIDs` | `[]string` | Não | Identificadores dos usuários que receberão permissão na lista. |
| `in.ChannelIDs` | `[]string` | Não | Identificadores dos canais que passarão a acessar a lista. |
| `in.AccessLevel` | `string` | Sim | Nível de permissão concedido sobre a lista, como visualização ou edição. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da ferramenta com o identificador de log e o JSON retornado pelo Slack, junto da resposta HTTP do Composio e de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a alteração de acesso por lista inexistente, nível de permissão inválido ou conta sem autorização sobre a lista.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.SetSlackListAccess(ctx, slack.SetSlackListAccessParams{
	ListID:      "F01LISTA001",
	AccessLevel: "write",
	UserIDs:     []string{"U01EXEMPLO1"},
	ChannelIDs:  []string{"C01EXEMPLO1"},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SetStatusLegacy

Atualiza campos do perfil de um usuário, incluindo texto e emoji de status, pela rota legada de edição de perfil. As alterações ficam visíveis imediatamente no perfil visto pelos colegas do espaço de trabalho; em novas implementações, prefira o método atual de atualização de perfil de usuário.

**Quando usar:** Mantido para preservar integrações já existentes que atualizam o status do Slack por esta ferramenta antiga.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SetStatusLegacy(ctx context.Context, in SetStatusLegacyParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `string` | Não | Chave de um único campo de perfil quando a atualização é individual. |
| `in.User` | `string` | Não | Identificador do usuário alvo; se omitido, altera o perfil do usuário autenticado. |
| `in.Value` | `string` | Não | Valor gravado no campo único escolhido em Name. |
| `in.Profile` | `string` | Não | JSON em texto com pares chave e valor para alterar vários campos do perfil de uma vez (até 50 campos). |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o resultado da execução com o identificador do log e o JSON do perfil atualizado devolvido pelo Slack, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack rejeitou a atualização por campo de perfil desconhecido, JSON malformado ou ausência de permissão para editar o usuário alvo.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.SetStatusLegacy(ctx, slack.SetStatusLegacyParams{
	Profile: `{"status_text":"Em reunião","status_emoji":":calendar:"}`,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SetUserActiveLegacy

Marca a conta autenticada como ativa no Slack, atualizando o indicador de disponibilidade exibido para todo o espaço de trabalho. Esta operação está descontinuada na documentação do Composio e deve ser trocada pelo método atual de definição de presença.

**Quando usar:** Reservado somente a rotinas legadas que ainda precisam sinalizar atividade manual sem migrar para o controle atual de presença.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SetUserActiveLegacy(ctx context.Context, in SetUserActiveLegacyParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in` | `SetUserActiveLegacyParams` | Sim | Estrutura vazia exigida pela assinatura do método, sem campos configuráveis. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado da chamada com o registro de log e a confirmação JSON do Slack, acompanhado da resposta HTTP do Composio e de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a marcação por token sem escopo de escrita de presença ou por conta desconectada.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.SetUserActiveLegacy(ctx, slack.SetUserActiveLegacyParams{})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SetUserPresence

Define manualmente o estado de presença do usuário autenticado, alternando entre modo automático e ausente. A mudança reflete na hora no indicador de disponibilidade visto por todos os integrantes do espaço de trabalho.

**Quando usar:** Ideal para sincronizar pausas, viagens ou fim de expediente com o indicador de presença no Slack.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SetUserPresence(ctx context.Context, in SetUserPresenceParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Presence` | `string` | Sim | Presença aplicada ao usuário, normalmente auto para disponível ou away para ausente. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da ferramenta contendo o identificador de log e o JSON de confirmação do Slack, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack rejeitou o valor de presença enviado ou a conta conectada não tem permissão para alterar a própria presença.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.SetUserPresence(ctx, slack.SetUserPresenceParams{
	Presence: "away",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SetUserPresenceLegacy

Altera manualmente a presença do usuário autenticado por meio da ferramenta legada de presença do Slack, atualizando o sinal de disponibilidade exibido ao espaço de trabalho. Em código novo, prefira o método principal de definição de presença.

**Quando usar:** Utilizado apenas quando uma automação existente já aponta para a ferramenta antiga de presença e ainda não foi migrada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SetUserPresenceLegacy(ctx context.Context, in SetUserPresenceLegacyParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Presence` | `string` | Sim | Estado de presença desejado para a conta, como auto ou away. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Fornece o resultado da execução com o código do registro e o JSON devolvido pelo Slack, junto da resposta HTTP do Composio e de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack não aceitou o estado informado ou bloqueou a escrita de presença por escopo insuficiente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.SetUserPresenceLegacy(ctx, slack.SetUserPresenceLegacyParams{
	Presence: "auto",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SetUserProfile

Grava alterações em um ou mais campos do perfil de um usuário, atualizando por padrão a conta autenticada ou outro membro quando houver permissão administrativa. Os novos dados, como cargo, status ou campos personalizados, passam a aparecer no diretório para todo o espaço de trabalho.

**Quando usar:** Indicado para manter cargos, setores e mensagens de status alinhados automaticamente com sistemas de RH ou calendários corporativos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SetUserProfile(ctx context.Context, in SetUserProfileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `string` | Não | Nome de um campo específico do perfil para alteração pontual. |
| `in.User` | `string` | Não | Identificador do usuário cujo perfil será editado; sem esse valor, usa a conta autenticada. |
| `in.Value` | `string` | Não | Novo conteúdo atribuído ao campo informado em Name. |
| `in.Profile` | `string` | Não | String JSON com pares chave e valor dos campos a atualizar (máximo de 50 campos). |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado da chamada com o identificador de log e o JSON do perfil atualizado pelo Slack, a resposta HTTP do Composio e um possível erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a gravação por campo inválido, limite de campos excedido ou falta de permissão para alterar o perfil escolhido.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.SetUserProfile(ctx, slack.SetUserProfileParams{
	Profile: `{"title":"Engenharia de Plataforma","status_text":"Em foco até 17h"}`,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SetWorkspaceDescription

Substitui a descrição institucional de um espaço de trabalho em uma organização organização corporativa. O texto gravado passa a ser exibido a todos os membros e administradores nas telas de informação e diretório de espaços de trabalho.

**Quando usar:** Útil ao padronizar descrições de múltiplos workspaces durante uma reorganização interna ou mudança de escopo de área.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SetWorkspaceDescription(ctx context.Context, in SetWorkspaceDescriptionParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.TeamID` | `string` | Sim | Identificador do workspace que terá a descrição modificada. |
| `in.Description` | `string` | Sim | Nova descrição institucional exibida para o workspace. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o resultado da execução com o código de log e o JSON de confirmação do Slack, mais a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a alteração por workspace inexistente ou ausência de permissão administrativa de Enterprise Grid.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.SetWorkspaceDescription(ctx, slack.SetWorkspaceDescriptionParams{
	TeamID:      "T01EXEMPLO1",
	Description: "Workspace das equipes de produto, dados e operações.",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SetWorkspaceIcon

Troca o ícone de um espaço de trabalho do organização corporativa usando uma imagem hospedada em endereço acessível publicamente. O novo ícone substitui o anterior na barra lateral e nos cabeçalhos exibidos a todos os membros do espaço de trabalho.

**Quando usar:** Prático para atualizar a identidade visual de vários workspaces corporativos ao mesmo tempo após uma mudança de marca.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SetWorkspaceIcon(ctx context.Context, in SetWorkspaceIconParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.TeamID` | `string` | Sim | Identificador do workspace que receberá o novo ícone. |
| `in.ImageURL` | `string` | Sim | URL pública da imagem que será aplicada como ícone do workspace. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da ferramenta com o identificador de log e o JSON devolvido pelo Slack, além da resposta HTTP do Composio e de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack não conseguiu aplicar o ícone porque a URL não está acessível, a imagem é inválida ou falta permissão administrativa.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.SetWorkspaceIcon(ctx, slack.SetWorkspaceIconParams{
	TeamID:   "T01EXEMPLO1",
	ImageURL: "https://exemplo.com/imagens/icone-workspace.png",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SetWorkspaceName

Renomeia um espaço de trabalho dentro de uma organização organização corporativa. O novo nome passa a aparecer na barra lateral, nos convites e nas configurações visíveis para todos os integrantes.

**Quando usar:** Empregado em processos de reestruturação de áreas ou unificação de marcas que exigem renomear workspaces sem intervenção manual.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SetWorkspaceName(ctx context.Context, in SetWorkspaceNameParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `string` | Sim | Novo nome exibido para o workspace. |
| `in.TeamID` | `string` | Sim | Identificador do workspace que será renomeado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado da execução com o identificador de registro e o JSON de confirmação do Slack, acompanhado da resposta HTTP do Composio e de um possível erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack rejeitou o novo nome por violação de regras de nomenclatura, workspace inexistente ou falta de permissão administrativa.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.SetWorkspaceName(ctx, slack.SetWorkspaceNameParams{
	TeamID: "T01EXEMPLO1",
	Name:   "Operações Brasil",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SetWorkspaceOwner

Promove um usuário ao papel de proprietário de um espaço de trabalho no organização corporativa. A conta indicada passa a ter controle total sobre segurança, integrações, cobrança e administradores daquele espaço de trabalho, e a ação não pode ser desfeita automaticamente.

**Quando usar:** Reservado a fluxos controlados de sucessão administrativa ou provisionamento de novos workspaces em organizações Enterprise Grid.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SetWorkspaceOwner(ctx context.Context, in SetWorkspaceOwnerParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.TeamID` | `string` | Sim | Identificador do workspace ou organização (como T1234567890). |
| `in.UserID` | `string` | Sim | Identificador do usuário (como U1234567890) que assumirá o papel de proprietário. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Fornece o resultado da ferramenta contendo o identificador do log e o JSON de confirmação do Slack, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack impediu a promoção porque a conta conectada não tem privilégio de proprietário de organização ou o usuário informado não pertence ao workspace.
- `composio.ErrWriteResponseUnreadable`: O servidor respondeu com sucesso HTTP mas o retorno veio corrompido; cheque a lista de proprietários do workspace antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.SetWorkspaceOwner(ctx, slack.SetWorkspaceOwnerParams{
	TeamID: "T01EXEMPLO1",
	UserID: "U01EXEMPLO1",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ShareRemoteFile

Compartilha um arquivo remoto previamente registrado no Slack nos canais informados em lista separada por vírgulas, usando o identificador do arquivo no Slack ou o identificador externo da aplicação. Todos os membros desses canais passam a enxergar o cartão e o link do arquivo, sem desfazimento nem retentativa automática.

**Quando usar:** Indicado depois de cadastrar um documento hospedado em armazenamento externo quando você quer distribuí-lo de uma vez em um ou mais canais do time.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ShareRemoteFile(ctx context.Context, in ShareRemoteFileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.File` | `string` | Não | Identificador interno atribuído pelo Slack ao arquivo remoto. |
| `in.Channels` | `string` | Sim | Identificadores de canais separados por vírgula onde o arquivo será publicado. |
| `in.ExternalID` | `string` | Não | Identificador único global (GUID) definido pelo sistema externo ao cadastrar o arquivo. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da execução com o identificador de log e o JSON do arquivo remoto retornado pelo Slack, além da resposta HTTP do Composio e de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou o compartilhamento porque o arquivo remoto não foi localizado, algum canal está inacessível ou falta escopo de arquivos remotos.
- `composio.ErrWriteResponseUnreadable`: A chamada terminou com HTTP de sucesso sem resposta legível; verifique os canais de destino no Slack antes de compartilhar outra vez.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.ShareRemoteFile(ctx, slack.ShareRemoteFileParams{
	Channels: "C01EXEMPLO1,C02EXEMPLO2",
	File:     "F01REMOTO01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.StartCall

Registra o início de uma chamada externa no Slack com link de entrada e identificador único do provedor.

**Quando usar:** Indicado quando uma integração de videoconferência precisa anunciar uma reunião ativa no workspace para que a equipe entre com um clique.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) StartCall(ctx context.Context, in StartCallParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Title` | `string` | Não | Título exibido no cartão da chamada dentro do Slack. |
| `in.Users` | `string` | Não | Array em formato JSON com os objetos dos participantes registrados na chamada. |
| `in.JoinURL` | `string` | Sim | Endereço web usado pelos participantes para entrar na chamada. |
| `in.CreatedBy` | `string` | Não | ID do usuário criador no Slack; opcional com token de usuário e obrigatório com token de bot. |
| `in.DateStart` | `*int64` | Não | Horário de início da chamada em timestamp UNIX UTC em segundos. |
| `in.ExternalUniqueID` | `string` | Sim | Identificador único da chamada gerado pelo provedor de videoconferência. |
| `in.ExternalDisplayID` | `string` | Não | Código legível fornecido pelo serviço externo para identificar a chamada para humanos. |
| `in.DesktopAppJoinURL` | `string` | Não | Link opcional para abrir diretamente o aplicativo desktop do provedor de chamadas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado bruto da execução com o identificador da chamada criada e o registro de log no Composio, acompanhado da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: O Slack aceitou a criação da chamada, mas o corpo da resposta chegou ilegível. Confira no workspace se a reunião já foi aberta antes de reenviar.
- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.StartCall(ctx, slack.StartCallParams{
	Title:            "Alinhamento semanal de produto",
	JoinURL:          "https://meet.exemplo.com/sala-produto",
	ExternalUniqueID: "call-2027-01-01-001",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.TestAuth

Verifica se as credenciais da conta conectada do Slack continuam válidas e prontas para uso.

**Quando usar:** Bom para checagens de saúde na inicialização do serviço ou antes de disparar uma rotina em lote no workspace.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) TestAuth(ctx context.Context, in TestAuthParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in` | `TestAuthParams` | Sim | Estrutura de entrada sem campos obrigatórios, mantida por consistência com as demais ações do cliente. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Os dados de autenticação devolvidos pelo Slack, como equipe e usuário reconhecidos, junto ao identificador de log e à resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.TestAuth(ctx, slack.TestAuthParams{})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UnarchiveChannel

Reativa um canal arquivado no Slack para que volte a receber mensagens e interações.

**Quando usar:** Útil ao retomar um projeto pausado ou reabrir um canal de incidente sem precisar criar uma nova conversa do zero.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UnarchiveChannel(ctx context.Context, in UnarchiveChannelParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Channel` | `string` | Sim | Identificador da conversa arquivada que voltará a ficar ativa. |

**Retorno:** `(ToolResult, *composio.Response, error)`. A confirmação devolvida pela ferramenta do Slack, o identificador de execução no Composio e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A solicitação foi recebida com sucesso, porém a resposta não pôde ser lida. Verifique o estado do canal antes de tentar desarquivá-lo de novo.
- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.UnarchiveChannel(ctx, slack.UnarchiveChannelParams{
	Channel: "C0123456789",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UnpinItem

Remove a fixação de uma mensagem destacada em um canal público, privado ou conversa direta.

**Quando usar:** Serve para limpar avisos expirados ou procedimentos antigos da lista de itens fixados assim que deixam de valer.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UnpinItem(ctx context.Context, in UnpinItemParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Channel` | `string` | Sim | Identificador do canal público, privado ou DM onde o item está fixado. |
| `in.Timestamp` | `string` | Sim | Marcação temporal exata da mensagem que será removida dos itens fixados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O retorno bruto da confirmação de remoção do destaque, o identificador de log do Composio e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A remoção do destaque pode ter sido concluída sem resposta legível. Inspecione os itens fixados do canal antes de repetir.
- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.UnpinItem(ctx, slack.UnpinItemParams{
	Channel:   "C0123456789",
	Timestamp: "1735750000.000100",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateCallInfo

Altera o título ou os links de acesso de uma chamada externa já cadastrada no Slack.

**Quando usar:** Adequado quando o link da sala muda de última hora ou o título da reunião precisa ser ajustado sem abrir outra chamada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateCallInfo(ctx context.Context, in UpdateCallInfoParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Identificador único da chamada obtido quando ela foi criada no Slack. |
| `in.Title` | `string` | Não | Novo título exibido para a chamada no Slack. |
| `in.JoinURL` | `string` | Não | Novo link web para os participantes acessarem a chamada. |
| `in.DesktopAppJoinURL` | `string` | Não | Novo endereço para abrir o aplicativo desktop do provedor da chamada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Os dados atualizados da chamada no formato bruto do Slack, o identificador de log e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A atualização foi aceita pelo servidor, mas a leitura da resposta falhou. Consulte a chamada no Slack para confirmar os novos dados.
- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.UpdateCallInfo(ctx, slack.UpdateCallInfoParams{
	ID:      "R0123456789",
	Title:   "Alinhamento semanal de produto (sala atualizada)",
	JoinURL: "https://meet.exemplo.com/sala-produto-v2",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateMessage

Substitui o texto, os blocos ou os anexos de uma mensagem já enviada em um canal ou conversa.

**Quando usar:** Ideal para atualizar status de deploys, corrigir informações em avisos publicados ou refletir o andamento de uma tarefa na mesma mensagem.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateMessage(ctx context.Context, in UpdateMessageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Ts` | `string` | Sim | Timestamp da mensagem original que será editada (como 1234567890.123456). |
| `in.Blocks` | `[]json.RawMessage` | Não | Blocos do Block Kit usados na atualização quando Markdown não atende elementos interativos. |
| `in.AsUser` | `*bool` | Não | Quando verdadeiro, realiza a edição como o usuário autenticado (válido também para bots). |
| `in.Channel` | `string` | Sim | Identificador ou nome do canal, grupo privado ou DM onde está a mensagem. |
| `in.FileIDs` | `[]string` | Não | Lista de identificadores de arquivos anexados à versão atualizada da mensagem. |
| `in.Metadata` | `json.RawMessage` | Não | Objeto JSON com event_type e event_payload para anexar metadados personalizados. |
| `in.FallbackText` | `string` | Não | Texto de apoio opcional exibido em notificações quando a edição usa blocos. |
| `in.MarkdownText` | `string` | Não | Novo conteúdo da mensagem escrito em Markdown. |
| `in.ReplyBroadcast` | `*bool` | Não | Quando verdadeiro em uma resposta de thread, divulga a mensagem atualizada também no canal. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O payload retornado pelo Slack com os detalhes da mensagem editada, o identificador de log no Composio e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A edição da mensagem terminou sem corpo legível. Abra o canal para confirmar se o novo texto já está visível antes de reenviar.
- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.UpdateMessage(ctx, slack.UpdateMessageParams{
	Channel:      "C0123456789",
	Ts:           "1735750000.000200",
	MarkdownText: "Deploy da versão 2.4 concluído com sucesso.",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateRemoteFile

Atualiza os metadados de um arquivo remoto registrado no Slack, como título, endereço externo e texto indexável.

**Quando usar:** Necessário quando um documento hospedado fora do Slack muda de título, link ou prévia e o cartão compartilhado precisa acompanhar essa mudança.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateRemoteFile(ctx context.Context, in UpdateRemoteFileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.File` | `string` | Não | Identificador interno do arquivo remoto no Slack (como F12345678). |
| `in.Title` | `string` | Não | Novo título apresentado ao listar ou compartilhar o arquivo. |
| `in.Token` | `string` | Não | Credencial de autenticação usada para autorizar a chamada à API do Slack. |
| `in.Filetype` | `string` | Não | Novo tipo de arquivo associado ao documento remoto. |
| `in.ExternalID` | `string` | Não | Identificador único global (GUID) definido pelo criador para o arquivo remoto. |
| `in.ExternalURL` | `string` | Não | Nova URL pública onde o arquivo remoto pode ser aberto. |
| `in.PreviewImage` | `string` | Não | Referência à nova imagem de pré-visualização exibida para o arquivo. |
| `in.IndexableFileContents` | `string` | Não | Texto puro extraído do documento para melhorar a busca interna do Slack. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Os dados atualizados do arquivo remoto devolvidos pelo Slack, junto ao identificador de log e à resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: O pedido de alteração foi aceito, mas o retorno veio corrompido ou vazio. Verifique o arquivo remoto no Slack antes de repetir a atualização.
- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.UpdateRemoteFile(ctx, slack.UpdateRemoteFileParams{
	File:        "F0123456789",
	Title:       "Relatório financeiro Q1 revisado",
	ExternalURL: "https://docs.exemplo.com/relatorio-q1-v2",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateSlackList

Modifica o nome, a descrição ou o modo de lista de tarefas de uma lista nativa do Slack.

**Quando usar:** Ajuda a renomear quadros de acompanhamento ou ativar o comportamento de itens marcáveis em uma lista existente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateSlackList(ctx context.Context, in UpdateSlackListParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ID` | `string` | Sim | Identificador da Slack List que será atualizada. |
| `in.Name` | `string` | Não | Novo título exibido para a lista. |
| `in.TodoMode` | `*bool` | Não | Define se a lista opera no modo de tarefas marcáveis. |
| `in.DescriptionBlocks` | `json.RawMessage` | Não | Blocos em JSON com a nova descrição da lista. |

**Retorno:** `(ToolResult, *composio.Response, error)`. A representação atualizada da lista devolvida pelo Slack, o identificador de execução no Composio e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A modificação da lista pode ter sido gravada sem confirmação legível. Confira o título e as opções da lista no Slack antes de tentar novamente.
- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
modoTarefas := true
res, _, err := client.UpdateSlackList(ctx, slack.UpdateSlackListParams{
	ID:       "F0987654321",
	Name:     "Pendências da entrega de janeiro",
	TodoMode: &modoTarefas,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateSlackListItem

Grava novos valores em células de um ou mais itens pertencentes a uma lista do Slack.

**Quando usar:** Prático para sincronizar colunas de status, responsáveis ou prazos a partir de um sistema externo diretamente nas linhas da lista.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateSlackListItem(ctx context.Context, in UpdateSlackListItemParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Cells` | `[]json.RawMessage` | Sim | Conjunto de objetos JSON descrevendo as células e valores a gravar. |
| `in.ListID` | `string` | Sim | Identificador da Slack List que contém as linhas a alterar. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado bruto da atualização das células, o identificador de log no Composio e os metadados HTTP da resposta.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: As células podem ter sido atualizadas mesmo com falha na leitura da resposta. Confira a linha na lista do Slack antes de reenviar os dados.
- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.UpdateSlackListItem(ctx, slack.UpdateSlackListItemParams{
	ListID: "F0987654321",
	Cells: []json.RawMessage{
		json.RawMessage(`{"row_id":"Rec01","column_id":"ColStatus","select":["Concluido"]}`),
	},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateUserGroup

Altera nome, identificador de menção, descrição e canais padrão de um grupo de usuários no Slack.

**Quando usar:** Convém em rotinas de gestão de equipes quando um time muda de nome, ajusta o apelido de menção ou passa a acompanhar novos canais.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateUserGroup(ctx context.Context, in UpdateUserGroupParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `string` | Não | Novo nome de exibição do grupo de usuários. |
| `in.Handle` | `string` | Não | Novo identificador curto usado para mencionar o grupo com arroba. |
| `in.TeamID` | `string` | Não | Identificador do workspace onde o grupo existe. |
| `in.Channels` | `string` | Não | IDs de canais separados por vírgula definidos como canais padrão do grupo. |
| `in.Usergroup` | `string` | Sim | Identificador codificado do grupo de usuários a atualizar. |
| `in.Description` | `string` | Não | Nova descrição curta do papel do grupo no workspace. |
| `in.IncludeCount` | `*bool` | Não | Inclui o total de integrantes do grupo na resposta da operação. |
| `in.EnableSection` | `*bool` | Não | Ativa a exibição do grupo como uma seção própria na barra lateral dos membros. |
| `in.AdditionalChannels` | `string` | Não | IDs de canais separados por vírgula onde o grupo pode adicionar seus integrantes. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Os dados atualizados do grupo de usuários no formato bruto do Slack, acompanhados do identificador de log e da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A alteração do grupo foi aceita sem resposta legível. Verifique as configurações do grupo no Slack antes de repetir a chamada.
- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.UpdateUserGroup(ctx, slack.UpdateUserGroupParams{
	Usergroup:   "S0123456789",
	Name:        "Engenharia de Plataforma",
	Handle:      "plataforma",
	Description: "Time responsável por infraestrutura e observabilidade",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateUserGroupMembers

Substitui por completo a lista de integrantes de um grupo de usuários do Slack.

**Quando usar:** Usado ao espelhar a composição de um time a partir do RH ou de escalas de plantão, sobrescrevendo todos os membros anteriores de uma só vez.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateUserGroupMembers(ctx context.Context, in UpdateUserGroupMembersParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Users` | `string` | Sim | IDs de usuários separados por vírgula formando a nova composição completa do grupo. |
| `in.TeamID` | `string` | Não | Identificador do workspace ao qual o grupo pertence. |
| `in.Usergroup` | `string` | Sim | Identificador codificado do grupo de usuários que terá os membros alterados. |
| `in.IncludeCount` | `*bool` | Não | Quando ativo, inclui a contagem atualizada de usuários e canais no objeto retornado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O objeto do grupo com a nova composição de integrantes, o identificador de log no Composio e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A troca de integrantes pode ter sido aplicada mesmo sem resposta legível. Consulte os membros atuais do grupo antes de reenviar.
- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.UpdateUserGroupMembers(ctx, slack.UpdateUserGroupMembersParams{
	Usergroup: "S0123456789",
	Users:     "U0123456789,U0987654321",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UploadFile

Envia ou cria um arquivo diretamente no Slack, podendo compartilhá-lo em um canal ou thread específica.

**Quando usar:** Atende casos simples em que o conteúdo textual ou o arquivo já está pronto em memória e basta uma única chamada para publicá-lo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UploadFile(ctx context.Context, in UploadFileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.File` | `json.RawMessage` | Não | Arquivo ou arquivos enviados para upload no Slack. |
| `in.Title` | `string` | Não | Título amigável mostrado acima do arquivo no Slack. |
| `in.Token` | `string` | Não | Credencial de autorização que exige o escopo files:write. |
| `in.Blocks` | `[]json.RawMessage` | Não | Blocos do Block Kit usados na mensagem que acompanha o compartilhamento do arquivo. |
| `in.Content` | `string` | Não | Conteúdo em texto puro usado para criar arquivos textuais diretamente. |
| `in.Channels` | `string` | Não | Identificador do canal onde o arquivo será compartilhado; sem ele, fica privado ao autor. |
| `in.Filename` | `string` | Não | Nome do arquivo exibido aos membros no Slack. |
| `in.Filetype` | `string` | Não | Campo em desuso, pois o Slack detecta o tipo do arquivo automaticamente. |
| `in.ThreadTs` | `string` | Não | Timestamp da mensagem raiz para enviar o arquivo como resposta dentro da thread. |
| `in.InitialComment` | `string` | Não | Mensagem introdutória opcional publicada junto com o arquivo nos canais escolhidos. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Os metadados do arquivo criado no Slack, o identificador de log no Composio e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: O envio não pode ser desfeito e a resposta veio ilegível. Confira se o arquivo já apareceu no canal antes de subir novamente.
- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.UploadFile(ctx, slack.UploadFileParams{
	Channels:       "C0123456789",
	Filename:       "resumo-diario.txt",
	Title:          "Resumo diário da operação",
	Content:        "Todos os serviços responderam normalmente hoje.",
	InitialComment: "Segue o resumo automático do dia.",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UploadStream

Transfere um arquivo em fluxo contínuo usando a reserva de endereço temporário do Slack e conclui o compartilhamento nos canais informados.

**Quando usar:** Preferível para arquivos maiores ou lidos direto de disco e rede, mantendo a URL temporária de envio oculta de logs e mensagens de erro.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UploadStream(ctx context.Context, req UploadStreamRequest) (UploadStreamResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Filename` | `string` | Sim | Nome obrigatório com o qual o arquivo aparecerá no Slack. |
| `req.Body` | `io.Reader` | Sim | Fluxo de leitura (io.Reader) que fornece os bytes do arquivo a enviar. |
| `req.ContentLength` | `int64` | Não | Tamanho opcional em bytes do fluxo; se informado e divergir do tamanho lido, o envio falha antes de chamar o Slack. |
| `req.Title` | `string` | Não | Título opcional exibido para o arquivo no Slack. |
| `req.SnippetType` | `string` | Não | Identificador opcional de sintaxe para destacar trechos de texto ou código. |
| `req.AltText` | `string` | Não | Descrição alternativa opcional da imagem para leitores de tela, com limite de 1000 caracteres. |
| `req.Channels` | `[]string` | Não | Até 100 identificadores de canais ou usuários para compartilhar o arquivo; vazio mantém o arquivo privado. |
| `req.ThreadTS` | `string` | Não | Timestamp da thread onde o arquivo será anexado; exige ao menos um destino em Channels. |
| `req.InitialComment` | `string` | Não | Mensagem opcional que apresenta o arquivo, preservada exatamente como escrita. |
| `req.AllowBroadcastMentions` | `bool` | Não | Precisa estar verdadeiro quando o comentário inicial usar menções em massa como <!channel>, <!here>, <!everyone> ou <!subteam^ID>. |

**Retorno:** `(UploadStreamResult, error)`. O resumo do arquivo enviado com identificador, título, canais de destino, todos os identificadores de log das etapas executadas e os payloads brutos.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `FileID` | `string` | Identificador atribuído pelo Slack ao arquivo recém-enviado. |
| `Title` | `string` | Título de exibição registrado para o arquivo no Slack. |
| `Channels` | `[]string` | Lista dos canais solicitados para o compartilhamento do arquivo. |
| `LogIDs` | `[]string` | Identificadores de log do Composio de todas as chamadas executadas durante o upload. |
| `Raw` | `json.RawMessage` | Payload JSON bruto da última chamada realizada. |
| `Raws` | `[]json.RawMessage` | Payloads JSON brutos de cada etapa executada no upload. |

**Erros para tratar:**

- `ErrBroadcastMentionNotAllowed`: O comentário inicial contém menção em massa para canal, equipe ou grupo sem autorização explícita. Remova a menção ou habilite a permissão antes de enviar.
- `ErrUnrecognizedResponse`: A etapa de reserva do envio devolveu um formato inesperado sem o identificador ou o endereço temporário do arquivo.
- `ErrUploadResultUncertain`: A finalização do envio terminou sem confirmar o identificador do arquivo. Verifique os canais de destino no Slack antes de repetir a operação.
- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, err := client.UploadStream(ctx, slack.UploadStreamRequest{
	Filename:       "relatorio.csv",
	Body:           strings.NewReader("servico,status\napi,ok\n"),
	Title:          "Relatório de disponibilidade",
	Channels:       []string{"C0123456789"},
	InitialComment: "Planilha consolidada da última hora.",
})
if err != nil {
	return err
}
fmt.Println(res.FileID, res.Title)
```

### Client.Version

Informa a versão do conjunto de ferramentas do Slack atualmente fixada nesta instância do cliente.

**Quando usar:** Útil para registrar em logs de diagnóstico ou métricas qual versão da integração está ativa em tempo de execução.

**Rota da API:** Lê a versão configurada em memória no cliente, sem chamada de rede.

```go
func (c *Client) Version() string
```

**Retorno:** `string`. A string com o identificador da versão configurada no cliente.

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
version := client.Version()
fmt.Println(version)
```

### Client.WhoAmI

Consulta os dados de identidade da conta do Slack associada à conexão atual no Composio.

**Quando usar:** Ajuda a descobrir qual usuário ou bot executa as ações do cliente antes de filtrar mensagens próprias ou auditar permissões.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) WhoAmI(ctx context.Context, in WhoAmIParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in` | `WhoAmIParams` | Sim | Estrutura vazia exigida pela assinatura padrão das chamadas do cliente. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O retorno bruto com as informações de identidade da conta conectada, o identificador de log no Composio e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log atribuído pelo Composio para rastrear a chamada. |
| `Data` | `json.RawMessage` | Conteúdo JSON bruto retornado pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto com a execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, _, err := client.WhoAmI(ctx, slack.WhoAmIParams{})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.WriteMessage

Publica uma mensagem formatada em Markdown em um canal, grupo privado ou conversa direta, abrindo a conversa automaticamente quando recebe destinatários individuais.

**Quando usar:** A escolha mais direta para enviar notificações e respostas em texto rico com proteção contra menções em massa acidentais.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) WriteMessage(ctx context.Context, req WriteMessageRequest) (WriteMessageResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Channel` | `string` | Não | Identificador ou nome do canal de destino; não pode ser combinado com UserIDs. |
| `req.UserIDs` | `[]string` | Não | Lista de 1 usuário para DM ou de 2 a 8 usuários para grupo direto aberto antes do envio; mutuamente exclusivo com Channel. |
| `req.Markdown` | `string` | Sim | Texto obrigatório em Markdown enviado pelo campo nativo markdown_text, preservando espaços originais. |
| `req.UnfurlLinks` | `*bool` | Não | Define se links de texto devem gerar cartões de prévia quando informado. |
| `req.UnfurlMedia` | `*bool` | Não | Define se links de mídia expandem prévias; como o Slack ativa por padrão, passe false para desabilitar. |
| `req.AllowBroadcastMentions` | `bool` | Não | Deve ficar verdadeiro para autorizar menções em massa (<!channel>, <!here>, <!everyone> ou <!subteam^ID>). |

**Retorno:** `(WriteMessageResult, error)`. O resultado consolidado do envio contendo o canal final, o carimbo de tempo da mensagem publicada, os identificadores de log e os payloads brutos das etapas.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Channel` | `string` | Identificador do canal de destino, incluindo o canal aberto por UserIDs mesmo se o envio posterior falhar. |
| `TS` | `string` | Timestamp da mensagem publicada no Slack. |
| `ThreadTS` | `string` | Timestamp da mensagem raiz quando a operação respondeu a uma thread. |
| `LogID` | `string` | Identificador de log do Composio da última chamada executada. |
| `LogIDs` | `[]string` | Todos os identificadores de log do Composio gerados na operação. |
| `Raw` | `json.RawMessage` | Payload JSON bruto da última ferramenta chamada. |
| `Raws` | `[]json.RawMessage` | Lista com os payloads JSON brutos de cada ferramenta executada. |

**Erros para tratar:**

- `ErrBroadcastMentionNotAllowed`: A mensagem tenta notificar todo o canal ou um grupo de usuários sem permissão explícita. Retire a menção coletiva ou ative a permissão correspondente.
- `ErrMessageResultUncertain`: O envio foi concluído sem devolver o carimbo de tempo da mensagem. Confira o destino no Slack antes de tentar enviar outra vez.
- `ErrUnrecognizedResponse`: A abertura prévia de conversa direta retornou um payload em formato não reconhecido.
- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
res, err := client.WriteMessage(ctx, slack.WriteMessageRequest{
	Channel:  "C0123456789",
	Markdown: "**Aviso:** a janela de manutenção começa às 22h.",
})
if err != nil {
	return err
}
fmt.Println(res.Channel, res.TS)
```

